package apiserver

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

// Prometheus metrics exposed by the API extension. All metrics are registered
// with the controller-runtime metrics registry, so they are served by the
// metrics endpoint configured in cmd/main.go (--metrics-bind-address).
//
// Every metric is documented in docs/metrics.md. Keep that file in sync when
// adding, renaming, or removing metrics.
var (
	// requestsTotal counts completed API extension requests.
	// Labels: kind (count|transaction|query|decision), operation (HTTP verb
	// semantics of the handler), result (success|error).
	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_extension_requests_total",
			Help: "Total number of API extension requests partitioned by kind, operation, and result.",
		},
		[]string{"kind", "operation", "result"},
	)

	// requestDurationSeconds measures wall-clock latency of API extension
	// handlers from request entry to response. Labels mirror requestsTotal.
	requestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "api_extension_request_duration_seconds",
			Help:    "Latency of API extension requests in seconds partitioned by kind, operation, and result.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"kind", "operation", "result"},
	)

	// errorsTotal counts failed requests by kind, operation, and HTTP status
	// code. It is a superset view of the result=error series of requestsTotal
	// that keeps the HTTP status code for alerting on specific failure modes.
	errorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_extension_errors_total",
			Help: "Total number of failed API extension requests partitioned by kind, operation, and HTTP status code.",
		},
		[]string{"kind", "operation", "code"},
	)

	// backendRequestsTotal counts outbound calls to the HariKube backend
	// (etcd) and to the decision maker sidecar.
	// Labels: backend (harikube|decision_maker), operation (count|commit|put|invoke),
	// result (success|error).
	backendRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_extension_backend_requests_total",
			Help: "Total number of outbound backend calls (HariKube backend, decision maker) partitioned by backend, operation, and result.",
		},
		[]string{"backend", "operation", "result"},
	)

	// backendRequestDurationSeconds measures latency of outbound backend calls.
	// Labels mirror backendRequestsTotal.
	backendRequestDurationSeconds = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "api_extension_backend_request_duration_seconds",
			Help:    "Latency of outbound backend calls in seconds partitioned by backend, operation, and result.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"backend", "operation", "result"},
	)
)

const (
	metricResultSuccess = "success"
	metricResultError   = "error"
)

func init() {
	metrics.Registry.MustRegister(
		requestsTotal,
		requestDurationSeconds,
		errorsTotal,
		backendRequestsTotal,
		backendRequestDurationSeconds,
	)
}

// metricResult converts an HTTP status code into the "success"/"error" result
// label value used by the request metrics.
func metricResult(statusCode int) string {
	if statusCode >= 200 && statusCode < 400 {
		return metricResultSuccess
	}

	return metricResultError
}

// observeRequest records a completed API extension request. statusCode is the
// HTTP status written to the client (defaulting to 200 if unset), start the
// time the handler began processing.
func observeRequest(kind, operation string, statusCode int, start time.Time) {
	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	result := metricResult(statusCode)
	requestsTotal.WithLabelValues(kind, operation, result).Inc()
	requestDurationSeconds.WithLabelValues(kind, operation, result).Observe(time.Since(start).Seconds())

	if result == "error" {
		errorsTotal.WithLabelValues(kind, operation, strconv.Itoa(statusCode)).Inc()
	}
}

// observeBackend records a completed outbound backend call.
func observeBackend(backend, operation string, err error, start time.Time) {
	result := metricResultSuccess
	if err != nil {
		result = metricResultError
	}

	backendRequestsTotal.WithLabelValues(backend, operation, result).Inc()
	backendRequestDurationSeconds.WithLabelValues(backend, operation, result).Observe(time.Since(start).Seconds())
}
