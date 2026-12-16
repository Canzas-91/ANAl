package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type telemetry struct {
	handler          http.Handler
	requests         *prometheus.CounterVec
	duration         *prometheus.HistogramVec
	writeErrors      prometheus.Counter
	analysisInflight prometheus.Gauge
}

func newTelemetry() telemetry {
	registry := prometheus.NewRegistry()
	t := telemetry{
		handler: promhttp.HandlerFor(registry, promhttp.HandlerOpts{MaxRequestsInFlight: 2, Timeout: 3 * time.Second}),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "autoeda_http_requests_total", Help: "Completed API requests by route and response status.",
		}, []string{"route", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "autoeda_http_request_duration_seconds", Help: "API request duration including response writing.",
			Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10, 25, 45},
		}, []string{"route"}),
		writeErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "autoeda_http_write_errors_total", Help: "Errors writing HTTP response bodies.",
		}),
		analysisInflight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "autoeda_analysis_inflight", Help: "CSV analysis slots currently in use.",
		}),
	}
	registry.MustRegister(t.requests, t.duration, t.writeErrors, t.analysisInflight, collectors.NewGoCollector())
	return t
}

func (t telemetry) observe(route string, status int, duration time.Duration) {
	if route == "" {
		route = "unmatched"
	}
	t.requests.WithLabelValues(route, strconv.Itoa(status)).Inc()
	t.duration.WithLabelValues(route).Observe(duration.Seconds())
}
