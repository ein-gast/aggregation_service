package main

import (
	"context"
	"expero_service/configs"
	"expero_service/container"
	"expero_service/database/support"
	"expero_service/routes"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	flag.Usage = usage

	flag.Parse()
	app := container.CreateDefault()

	switch flag.Arg(0) {
	case "wait-sql":
		app.DBService().WaitSQL()
	case "migrate":
		support.Migrate(app.DBService())
	case "fresh":
		support.Fresh(app.DBService())
	case "seed":
		support.Seed(app)
	case "serve":
		app.ServiceStatus().SetLivez(true)
		serve(app)
	case "wait-and-serve":
		app.DBService().WaitSQL()
		app.ServiceStatus().SetLivez(true)
		serve(app)
	default:
		flag.Usage()
		os.Exit(1)
	}
}

func serve(app container.AppInterface) {
	log.Println("Регистрируем обработчик сигнала")
	ctx, cancel := context.WithCancel(context.Background())
	go setSignalHandler(cancel)

	app.DBService().Open()

	server := routes.NewChiRoutes(ctx, app)
	log.Println("Запускаем веб-сервер на " + extURL(app.Config()))
	app.ServiceStatus().SetReadyz(true)
	err := http.ListenAndServe(bindAddr(app.Config()), server)
	log.Fatal(err)
}

func usage() {
	fmt.Fprintln(flag.CommandLine.Output(), "Приложение для нагрузочного тестирования сервиса агрегации.")
	fmt.Fprintln(flag.CommandLine.Output(), `
Изпользование:	aggregation_service <команда>

Команды:
	wait-sql        Ожидать появления соединения с SQL-сервером
	migrate         Создать таблицы в БД
	fresh           Пересоздать таблицы в БД
	seed            Заполнить справочник продуктов
	serve           Запустить сервер
	wait-and-serve  wait-sql + serve
	`)
}

func bindAddr(params configs.Params) string {
	return params.BIND_ADDR + ":" + params.BIND_PORT
}

func extURL(params configs.Params) string {
	if params.BIND_ADDR == "" || params.BIND_ADDR == "0.0.0.0" {
		return "http://127.0.0.1:" + params.BIND_PORT
	} else {
		return "http://" + bindAddr(params)
	}
}

func setSignalHandler(cancelFunc context.CancelFunc) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	signal := <-c
	log.Println("Остановка по сигналу:", signal)
	cancelFunc()
	time.Sleep(time.Second / 4)
	os.Exit(1)
}
