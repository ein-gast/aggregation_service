package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// На входе:
// n - количество потоков, генерирующих запросы
// c - количество сгенерированных коробок
// t - таймаут между запросами в миллисекундах
// gtins - список gtin разделенных через запятую, для которых создавать коробки

// На выходе:
// количество успешно обработанных запросов
// количество каждого error_code, для отказов по некорректным данным
// количество необработанных запросов из-за недоступности сервиса
// среднее время одной агрегации
// общее время выполнения теста

var n_threads uint
var max_boxes_count uint
var packs_in_box uint
var request_interval time.Duration
var gtin_list []string

var query_count int64 = 0
var sscc_offset uint64 = uint64(time.Now().Unix())
var sgtin_offset uint64 = uint64(time.Now().Unix())

var result_mutex = sync.Mutex{}
var results = struct {
	count_ok              uint64
	sum_ok_time           time.Duration
	count_app_mutex       sync.Mutex
	count_app_error_codes map[int]uint64
	count_net_errors      uint64
	count_parse_errors    uint64
}{
	count_ok:              0,
	sum_ok_time:           0,
	count_app_error_codes: map[int]uint64{},
	count_net_errors:      0,
	count_parse_errors:    0,
}

type ServiceResponse struct {
	Ok        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	ErrorCode int    `json:"error_code,omitempty"`
}

func init() {
	var c, n, p, t uint
	var gtins string

	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Приложение для нагрузочного тестирования сервиса агрегации.")
		fmt.Fprintln(flag.CommandLine.Output(), "Использование:")
		fmt.Fprintln(flag.CommandLine.Output(), " benchmark [options] <AGGREGATE_ACTION_URL>")
		flag.PrintDefaults()
	}
	flag.UintVar(&c, "c", uint(runtime.NumCPU()), "количество потоков, генерирующих запросы")
	flag.UintVar(&n, "n", 1000, "количество сгенерированных коробок")
	flag.UintVar(&p, "p", 48, "количество пачек в коробке")
	flag.UintVar(&t, "t", 10, "таймаут между запросами в миллисекундах")
	flag.StringVar(&gtins, "gtins", "04603988000002", "список gtin разделенных через запятую, для которых создавать коробки")
	flag.Parse()

	n_threads = c
	max_boxes_count = n
	packs_in_box = p
	request_interval = time.Microsecond * time.Duration(t)
	gtin_list = strings.Split(gtins, ",")

	// нет смысла запускать потоков больше, чем мы хотим сделать запросов
	if n_threads > max_boxes_count {
		n_threads = max_boxes_count
	}

	reg := regexp.MustCompile(`^\d{14}$`)

	for _, gtin := range gtin_list {
		if !reg.Match([]byte(gtin)) {
			log.Fatalf("входное занчение [%s] не похоже на GTIN ([0-9]{14})", gtin)
		}
	}
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	param := flag.Arg(0)

	switch {
	case param == "-h" || param == "--help":
		flag.Usage()
	case len(param) > 0:
		runCtx, cancel := context.WithCancel(context.Background())
		fmt.Println("Запускаем тест для ", param)
		startProgressbar(runCtx)
		start := time.Now()
		startBenchmark(runCtx, param).Wait()
		cancel()
		printResults(time.Now().Sub(start))
	default:
		flag.Usage()
		os.Exit(1)
	}
}

func startProgressbar(ctx context.Context) {
	go func() {
		var count int64
		for {
			select {
			case <-ctx.Done():
				return
			default:
				count = atomic.LoadInt64(&query_count)
				fmt.Printf("[% 3d%%] (осталось %d)      \r", 100*count/int64(max_boxes_count), max_boxes_count-uint(count))
				if count == 0 {
					break
				}
				time.Sleep(time.Second / 2)
			}
		}
	}()
}

func startBenchmark(ctx context.Context, actionURL string) *sync.WaitGroup {
	wg := sync.WaitGroup{}
	for i := uint(0); i < n_threads; i++ {
		wg.Add(1)
		go func() {
			requestLoop(ctx, actionURL)
			wg.Done()
		}()
	}
	return &wg
}

func printResults(runtime time.Duration) {
	fmt.Println()
	fmt.Println("Сводка")
	fmt.Println("успешно обработанных запросов:", results.count_ok)
	fmt.Println("недоступность сервиса:", results.count_net_errors)
	fmt.Println("неожиданный ответ сервиса:", results.count_parse_errors)
	for code, count := range results.count_app_error_codes {
		fmt.Println(" код [", code, "], число ошибок:", count)
	}
	if results.count_ok > 0 {
		fmt.Printf("среднее время одной агрегации: %d миллисек.", uint64(results.sum_ok_time/time.Millisecond)/results.count_ok)
		fmt.Println()
	}
	fmt.Println("время выполнения теста:", float64(runtime/time.Second), " сек.")
}

func requestLoop(ctx context.Context, actionURL string) {
	var resp ServiceResponse
	var start time.Time
loop:
	for {
		select {
		case <-ctx.Done():
			return
		default:
			if atomic.AddInt64(&query_count, 1) > int64(max_boxes_count) {
				return
			}

			start = time.Now()
			data := strings.NewReader(createPayload(getRandomGTIN()))

			request, err := http.NewRequestWithContext(ctx, http.MethodPost, actionURL, data)
			if err != nil {
				continue loop
			}
			request.Header.Add("content-type", "application/json")

			res, err := http.DefaultClient.Do(request)
			if err != nil {
				incStatNetErr()
				continue loop
			} else {
				data, err := ioutil.ReadAll(res.Body)
				if err != nil {
					incStatParseErr()
					continue loop
				}
				err = json.Unmarshal(data, &resp)
				if err != nil {
					incStatParseErr()
					continue loop
				}
				if resp.Ok {
					incStatOk()
					incStatDuration(time.Now().Sub(start))
				} else {
					incStatAppErr(resp.ErrorCode)
				}
			}
			time.Sleep(request_interval)
		}
	}
}

func getRandomGTIN() string {
	return gtin_list[rand.Intn(len(gtin_list))]
}

func createPayload(gtin string) string {
	return fmt.Sprintf(
		`{"sscc": "%s", "created": "%s", "sgtins": [%s]}`,
		createUniqSSCC(),
		time.Now().Format(time.RFC3339),
		createUniqSGTINs(gtin, packs_in_box),
	)
}

var uniq_sgtin uint64
var uniq_sscc uint64

func createUniqSGTINs(gtin string, count uint) string {
	sgtins := make([]string, 0, count)
	for i := uint(0); i < count; i++ {
		sgtins = append(sgtins, fmt.Sprintf(`"%s%013x"`, gtin, sgtin_offset+atomic.AddUint64(&uniq_sgtin, 1)))
	}
	return strings.Join(sgtins, ",")
}

func createUniqSSCC() string {
	return fmt.Sprintf("%018d", sscc_offset+atomic.AddUint64(&uniq_sscc, 1))
}

func incStatOk() {
	result_mutex.Lock()
	results.count_ok += 1
	result_mutex.Unlock()
}

func incStatNetErr() {
	result_mutex.Lock()
	results.count_net_errors += 1
	result_mutex.Unlock()
}

func incStatParseErr() {
	result_mutex.Lock()
	results.count_parse_errors += 1
	result_mutex.Unlock()
}

func incStatDuration(d time.Duration) {
	result_mutex.Lock()
	results.sum_ok_time += d
	result_mutex.Unlock()
}

func incStatAppErr(erro_code int) {
	result_mutex.Lock()
	if _, ok := results.count_app_error_codes[erro_code]; !ok {
		results.count_app_error_codes[erro_code] = 0
	}
	results.count_app_error_codes[erro_code] += 1
	result_mutex.Unlock()
}
