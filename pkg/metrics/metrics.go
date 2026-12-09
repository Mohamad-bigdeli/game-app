package metrics

import (
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type metrics struct {
	HealthCheckCounter prometheus.Counter
}

var Metrics metrics
var PromHandler echo.HandlerFunc

func init() {
	reg := prometheus.NewRegistry()
	m := newMetrics(reg)
	h := PromHandlerConstructor(reg)
	PromHandler = h
	Metrics = *m
}

func newMetrics(reg prometheus.Registerer) *metrics {
	m := &metrics{
		HealthCheckCounter: promauto.With(reg).NewCounter(prometheus.CounterOpts{
			Name: "health_check_processed_total",
			Help: "The total number of processed health check endpoint",
		}),
	}
	return m
}

func PromHandlerConstructor(reg prometheus.Gatherer) echo.HandlerFunc {
	handler := promhttp.HandlerFor(reg, promhttp.HandlerOpts{})

	return func(c echo.Context) error {
		handler.ServeHTTP(c.Response(), c.Request())
		return nil
	}
}
