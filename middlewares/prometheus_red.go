package middlewares

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
)

type statusCapturingResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCapturingResponseWriter) WriteHeader(statusCode int) {
	w.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

var (
	redRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"route", "method", "status"},
	)

	redErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP requests that resulted in 5xx responses.",
		},
		[]string{"route", "method", "status"},
	)

	redDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"route", "method", "status"},
	)
)

func init() {
	prometheus.MustRegister(redRequestsTotal)
	prometheus.MustRegister(redErrorsTotal)
	prometheus.MustRegister(redDurationSeconds)
}

func PrometheusRED(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		sw := &statusCapturingResponseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(sw, r)

		route := ""
		if currentRoute := mux.CurrentRoute(r); currentRoute != nil {
			if tpl, err := currentRoute.GetPathTemplate(); err == nil {
				route = tpl
			}
		}
		if route == "" {
			route = r.URL.Path
		}

		status := strconv.Itoa(sw.status)
		labels := prometheus.Labels{
			"route":  route,
			"method": r.Method,
			"status": status,
		}

		redRequestsTotal.With(labels).Inc()
		redDurationSeconds.With(labels).Observe(time.Since(start).Seconds())
		if sw.status >= 500 {
			redErrorsTotal.With(labels).Inc()
		}
	})
}
