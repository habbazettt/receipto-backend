package metrics

import (
	"strconv"
	"time"

	"github.com/gofiber/adaptor/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics names:
// - receipto_http_requests_total (counter, labeled by method, path, status)
// - receipto_http_request_duration_seconds (histogram, labeled by method, path)
var (
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "receipto_http_requests_total",
			Help: "Total HTTP requests processed, labeled by method, path and status.",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "receipto_http_request_duration_seconds",
			Help:    "HTTP request durations in seconds.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

func init() {
	// register metrics (must be idempotent across package init)
	prometheus.MustRegister(HTTPRequestsTotal, HTTPRequestDuration)
}

// RegisterMetricsEndpoint registers /metrics handler (Fiber)
func RegisterMetricsEndpoint(app *fiber.App) {
	// adapt the standard promhttp handler
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
}

// MetricsMiddleware returns a Fiber middleware that observes requests.
func MetricsMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start).Seconds()

		method := c.Method()

		// try to get route pattern; fallback to actual path
		var path string
		if r := c.Route(); r != nil {
			path = r.Path
		}
		if path == "" {
			path = c.Path()
		}

		status := c.Response().StatusCode()
		statusStr := strconv.Itoa(status)

		HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
		HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()

		// preserve existing error return
		return err
	}
}
