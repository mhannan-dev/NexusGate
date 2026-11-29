// Package telemetry owns the gateway's isolated Prometheus registry.
package telemetry

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics contains only gateway metrics and explicitly registered runtime collectors.
type Metrics struct {
	registry       *prometheus.Registry
	requests       *prometheus.CounterVec
	duration       *prometheus.HistogramVec
	inFlight       prometheus.Gauge
	upstreamErrors *prometheus.CounterVec
}

// New creates an independent registry; it never registers with the global default.
func New() *Metrics {
	labels := []string{"route", "method", "status_class"}
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "nexusgate_requests_total", Help: "Completed gateway requests."}, labels),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "nexusgate_request_duration_seconds", Help: "Whole gateway request duration, including streaming.",
			Buckets: []float64{.001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}, labels),
		inFlight:       prometheus.NewGauge(prometheus.GaugeOpts{Name: "nexusgate_requests_in_flight", Help: "Gateway requests currently in progress."}),
		upstreamErrors: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "nexusgate_upstream_errors_total", Help: "Upstream failures by route and kind."}, []string{"route", "kind"}),
	}
	m.registry.MustRegister(m.requests, m.duration, m.inFlight, m.upstreamErrors,
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return m
}

// Handler exposes this registry on the admin listener.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}
