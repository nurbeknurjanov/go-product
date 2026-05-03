package metrics

import (
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/pkg/types"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	RequestCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "myapp",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of requests processed by the MyApp web server.",
		},
		[]string{"path", "statusText", "statusCode"},
	)

	ErrorCount = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "myapp",
			Subsystem: "http",
			Name:      "requests_errors_total",
			Help:      "Total number of error requests processed by the MyApp web server.",
		},
		[]string{"path", "statusCode", "statusText"},
	)

	HttpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "myapp",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request latency",
			// Бакеты — самое важное в histogram
			Buckets: []float64{0.05, 0.1, 0.2, 0.3, 0.5, 1, 2, 5},
		},
		[]string{"method", "path"},
	)
)

func PrometheusInit() {
	prometheus.MustRegister(RequestCount)
	prometheus.MustRegister(ErrorCount)
	prometheus.MustRegister(HttpDuration)
}

func TrackMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("METRICS_ENABLE") != "true" {
			next.ServeHTTP(w, r)
			return
		}

		// response writer wrapper, чтобы получить статус
		wrapperWriter := &types.ResponseWriterExtended{ResponseWriter: w}

		start := time.Now()
		next.ServeHTTP(wrapperWriter, r) //от след хандлера получаем статус код

		path := chi.RouteContext(r.Context()).RoutePattern()
		if path == "" {
			path = "unknown"
		}

		statusText := http.StatusText(wrapperWriter.Status)
		statusCode := strconv.Itoa(wrapperWriter.Status)
		// записываем длительность
		HttpDuration.WithLabelValues(
			r.Method,
			path,
		).Observe(time.Since(start).Seconds())

		RequestCount.WithLabelValues(path, statusText, statusCode).Inc()

		if wrapperWriter.Status >= 400 {
			ErrorCount.WithLabelValues(path, statusText, statusCode).Inc()
		}
	})
}
