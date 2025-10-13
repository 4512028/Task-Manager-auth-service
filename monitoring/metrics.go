package monitoring

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Define all metrics globally
var (
	// RequestCount tracks total requests by path, method, and status code.
	RequestCount = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests processed by path and status code.",
		},
		[]string{"path", "method", "code"},
	)

	// RequestDuration tracks the latency of requests.
	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: []float64{0.005, 0.01, 0.05, 0.1, 0.5, 1, 5}, // Example buckets
		},
		[]string{"path", "method"},
	)
)

// InstrumentHandler is a middleware to record Prometheus metrics.
func InstrumentHandler(handler http.Handler, path string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Use the existing responseWriter wrapper from your logging middleware
		// (assuming it's available or re-defined here)
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		handler.ServeHTTP(rw, r)

		duration := time.Since(start).Seconds()
		statusCode := strconv.Itoa(rw.statusCode)

		// 1. Record total request count
		RequestCount.WithLabelValues(path, r.Method, statusCode).Inc()

		// 2. Record request duration (latency)
		RequestDuration.WithLabelValues(path, r.Method).Observe(duration)
	})
}

// responseWriter is a wrapper to capture the status code. This must be available
// in this package or shared from the middleware package.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	if rw.statusCode == 0 {
		rw.statusCode = http.StatusOK
	}
	return rw.ResponseWriter.Write(p)
}
