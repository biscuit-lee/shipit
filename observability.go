package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type telemetry struct {
	logger                  *slog.Logger
	requests, attempts      *prometheus.CounterVec
	duration, latency, wait *prometheus.HistogramVec
	active, outbound        *prometheus.GaugeVec
}

func registerTelemetry(mux *http.ServeMux, logger *slog.Logger) *telemetry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	mux.Handle("GET /metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	f := promauto.With(reg)
	return &telemetry{
		logger:   logger,
		requests: f.NewCounterVec(prometheus.CounterOpts{Name: "shipit_http_requests_total", Help: "API requests by final outcome, including admission rejections."}, []string{"route", "status", "outcome"}),
		duration: f.NewHistogramVec(prometheus.HistogramOpts{Name: "shipit_http_request_duration_seconds", Help: "Time until the API handler returned."}, []string{"route"}),
		active:   f.NewGaugeVec(prometheus.GaugeOpts{Name: "shipit_requests_in_flight", Help: "Admitted requests currently executing."}, []string{"route"}),
		attempts: f.NewCounterVec(prometheus.CounterOpts{Name: "shipit_carrier_requests_total", Help: "Carrier operations including failures while waiting for capacity."}, []string{"carrier", "operation", "outcome"}),
		latency:  f.NewHistogramVec(prometheus.HistogramOpts{Name: "shipit_carrier_request_duration_seconds", Help: "Carrier operation time including queueing and validation."}, []string{"carrier", "operation"}),
		wait:     f.NewHistogramVec(prometheus.HistogramOpts{Name: "shipit_carrier_wait_duration_seconds", Help: "Time waiting for a carrier slot, including interrupted waits."}, []string{"carrier"}),
		outbound: f.NewGaugeVec(prometheus.GaugeOpts{Name: "shipit_carrier_in_flight", Help: "Active outbound calls excluding waiting requests."}, []string{"carrier"}),
	}
}

type observationKey struct{}
type observation struct {
	id      string
	metrics *telemetry
	log     *slog.Logger
	// Only the handler goroutine reads or writes the following fields.
	outcome                      string
	packages, parcels, available int
}

func observe(ctx context.Context) *observation {
	o, _ := ctx.Value(observationKey{}).(*observation)
	return o
}

func markOutcome(ctx context.Context, outcome string) {
	if o := observe(ctx); o != nil {
		o.outcome = outcome
	}
}

type apiWriter struct {
	http.ResponseWriter
	status int
}

func (w *apiWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *apiWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(p)
}

func (w *apiWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (m *telemetry) track(route string, next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		id := rand.Text()
		w.Header().Set("X-Request-ID", id)
		logger := m.logger.With("request_id", id, "route", route)
		if route != "/packing" {
			logger = logger.With("simulated", true)
		}
		obs := &observation{id: id, metrics: m, log: logger}
		writer := &apiWriter{ResponseWriter: w}
		next.ServeHTTP(writer, r.WithContext(context.WithValue(r.Context(), observationKey{}, obs)))
		elapsed := time.Since(start)
		status := strconv.Itoa(writer.status)
		if writer.status == 0 {
			status = "none"
		}
		outcome := obs.outcome
		switch {
		case errors.Is(r.Context().Err(), context.Canceled):
			outcome = "canceled"
		case writer.status == 503:
			outcome = "rejected"
		case writer.status == 504:
			outcome = "deadline"
		case outcome != "": // Preserve the more specific handler outcome.
		case writer.status >= 500:
			outcome = "failed"
		case writer.status >= 400:
			outcome = "invalid"
		default:
			outcome = "complete"
		}
		m.requests.WithLabelValues(route, status, outcome).Inc()
		m.duration.WithLabelValues(route).Observe(elapsed.Seconds())
		if obs.packages > 0 {
			logger = logger.With("package_count", obs.packages, "parcel_count", obs.parcels, "carriers_available", obs.available)
		}
		logger.Info("request completed", "status", status, "outcome", outcome, "duration_ms", elapsed.Milliseconds())
	}
}

func (m *telemetry) admitted(route string, next http.Handler) http.HandlerFunc {
	gauge := m.active.WithLabelValues(route)
	return func(w http.ResponseWriter, r *http.Request) {
		gauge.Inc()
		defer gauge.Dec()
		next.ServeHTTP(w, r)
	}
}

func (o *observation) carrierResult(ctx context.Context, carrier, op string, elapsed time.Duration, err error) {
	outcome := "success"
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			outcome = "canceled"
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			outcome = "deadline"
		case errors.Is(err, context.DeadlineExceeded):
			outcome = "timeout"
		default:
			outcome = "failed"
		}
		o.log.Warn("carrier unavailable", "carrier", carrier, "operation", op, "outcome", outcome, "duration_ms", elapsed.Milliseconds())
	}
	o.metrics.attempts.WithLabelValues(carrier, op, outcome).Inc()
	o.metrics.latency.WithLabelValues(carrier, op).Observe(elapsed.Seconds())
}
