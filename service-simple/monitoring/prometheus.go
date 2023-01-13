package monitoring

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type metricsType struct {
	TotalAggrTime prometheus.Counter
	AggrOpCount   prometheus.Counter
}

var registry *prometheus.Registry
var metrics metricsType

func init() {
	registry = prometheus.NewRegistry()
	metrics = metricsType{

		TotalAggrTime: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "aggreation_total_time_seconds",
			ConstLabels: prometheus.Labels{"pid": fmt.Sprintf("%d", os.Getpid())},
		}),

		AggrOpCount: prometheus.NewCounter(prometheus.CounterOpts{
			Name:        "aggreation_count",
			ConstLabels: prometheus.Labels{"pid": fmt.Sprintf("%d", os.Getpid())},
		}),
	}

	registry.MustRegister(metrics.TotalAggrTime)
	registry.MustRegister(metrics.AggrOpCount)
}

func IncAggrTime(d time.Duration) {
	metrics.TotalAggrTime.Add(d.Seconds())
}

func IncAggrOpCount() {
	metrics.AggrOpCount.Inc()
}

func GetPrometehusHttpHandler() http.Handler {
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry})
}
