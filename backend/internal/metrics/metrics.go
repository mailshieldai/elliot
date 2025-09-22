package metrics

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Prometheus metrics used across API and worker services.
var (
	// API
	apiRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "eliot",
		Subsystem: "api",
		Name:      "request_duration_seconds",
		Help:      "HTTP request duration in seconds.",
		Buckets:   []float64{0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"method", "route", "status"})

	apiRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "eliot",
		Subsystem: "api",
		Name:      "requests_total",
		Help:      "Total number of HTTP requests processed.",
	}, []string{"method", "route", "status"})

	// Scans
	scanDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "eliot",
		Subsystem: "scan",
		Name:      "duration_seconds",
		Help:      "End-to-end scan duration in seconds.",
		Buckets:   []float64{1, 5, 10, 30, 60, 120, 300, 600, 900, 1800},
	}, []string{"status"})

	scansTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "eliot",
		Subsystem: "scan",
		Name:      "total",
		Help:      "Total scans by final status.",
	}, []string{"status"})

	// Queue depth per priority
	queueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "eliot",
		Subsystem: "queue",
		Name:      "depth",
		Help:      "Pending jobs in queue by priority.",
	}, []string{"priority"})

	// Active containers managed by orchestrator
	containerCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "eliot",
		Subsystem: "orchestrator",
		Name:      "active_containers",
		Help:      "Number of active Kali containers managed by the orchestrator.",
	})

	// Error counters by type
	errorCount = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "eliot",
		Name:      "errors_total",
		Help:      "Total errors by type.",
	}, []string{"type"})
)

// ObserveAPI records one HTTP observation.
func ObserveAPI(method, route string, status int, d time.Duration) {
	if route == "" {
		route = "/unknown"
	}
	s := strconv.Itoa(status)
	apiRequestDuration.WithLabelValues(method, route, s).Observe(d.Seconds())
	apiRequestsTotal.WithLabelValues(method, route, s).Inc()
}

// ObserveScan records a completed scan duration and status.
func ObserveScan(d time.Duration, success bool) {
	status := "success"
	if !success {
		status = "failed"
	}
	scanDuration.WithLabelValues(status).Observe(d.Seconds())
	scansTotal.WithLabelValues(status).Inc()
}

// SetQueueDepth sets the depth gauge for a given priority.
func SetQueueDepth(priority string, depth int) {
	if priority == "" {
		priority = "medium"
	}
	queueDepth.WithLabelValues(priority).Set(float64(depth))
}

// IncContainer increments active container gauge.
func IncContainer() { containerCount.Inc() }

// DecContainer decrements active container gauge.
func DecContainer() { containerCount.Dec() }

// IncError increments error counter for a given type.
func IncError(t string) { errorCount.WithLabelValues(t).Inc() }

// Handler returns a Fiber handler exposing Prometheus metrics at /metrics.
func Handler() fiber.Handler {
	h := promhttp.Handler()
	return func(c *fiber.Ctx) error {
		// Use adaptor to bridge Fiber with standard HTTP handler
		return adaptor.HTTPHandler(h)(c)
	}
}

// LoggingAndMetrics is a middleware that adds a request id, records
// metrics, and leaves structured logging to the caller route handlers.
func LoggingAndMetrics() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Correlation ID: honor incoming or generate.
		rid := string(c.Request().Header.Peek("X-Request-ID"))
		if rid == "" {
			rid = strconv.FormatInt(time.Now().UnixNano(), 36)
			c.Set("X-Request-ID", rid)
		}
		c.Locals("request_id", rid)

		// Next
		err := c.Next()

		// Best-effort route template; fallback to path
		route := ""
		if r := c.Route(); r != nil {
			// fiber v3 Route has Path field
			route = r.Path
		}
		if route == "" {
			route = string(c.Path())
		}
		// Normalize noisy ids
		route = redactIDs(route)

		// Record metrics
		status := c.Response().StatusCode()
		ObserveAPI(string(c.Method()), route, status, time.Since(start))

		return err
	}
}

// redactIDs replaces UUID-like segments with :id to reduce cardinality.
func redactIDs(p string) string {
	parts := strings.Split(p, "/")
	for i, s := range parts {
		if len(s) >= 8 && (strings.Count(s, "-") == 4 || strings.Count(s, ".") >= 3) {
			parts[i] = ":id"
		}
	}
	return strings.Join(parts, "/")
}

// MetricsAddr loads metrics listen address from env or returns default.
// For API we expose via Fiber; for worker we may start a stdlib server.
func MetricsAddr(defaultAddr string) string {
	if v := os.Getenv("METRICS_ADDR"); v != "" {
		return v
	}
	return defaultAddr
}
