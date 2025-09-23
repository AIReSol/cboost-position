package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds all Prometheus metrics
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal    *prometheus.CounterVec   // Total number of HTTP requests
	HTTPRequestDuration  *prometheus.HistogramVec // HTTP request duration in seconds
	HTTPRequestsInFlight prometheus.Gauge         // Number of HTTP requests currently being processed

	// Database metrics
	DBConnectionsOpen prometheus.Gauge         // Number of open database connections
	DBConnectionsIdle prometheus.Gauge         // Number of idle database connections
	DBQueriesTotal    *prometheus.CounterVec   // Total number of database queries
	DBQueryDuration   *prometheus.HistogramVec // Database query duration in seconds

	// Application metrics
	UsersTotal       prometheus.Gauge // Total number of users in the system
	ActiveUsersTotal prometheus.Gauge // Total number of active users in the system
}

// Global metrics instance
var AppMetrics *Metrics

// Init initializes Prometheus metrics
func Init() {
	AppMetrics = &Metrics{ // a new Metrics struct instance
		// HTTP metrics
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "path", "status_code"},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path", "status_code"},
		),
		HTTPRequestsInFlight: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "Number of HTTP requests currently being processed",
			},
		),

		// Database metrics
		DBConnectionsOpen: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_open",
				Help: "Number of open database connections",
			},
		),
		DBConnectionsIdle: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "db_connections_idle",
				Help: "Number of idle database connections",
			},
		),
		DBQueriesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "db_queries_total",
				Help: "Total number of database queries",
			},
			[]string{"operation", "table"},
		),
		DBQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "db_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"operation", "table"},
		),

		// Application metrics
		UsersTotal: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "users_total",
				Help: "Total number of users in the system",
			},
		),
		ActiveUsersTotal: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_users_total",
				Help: "Total number of active users in the system",
			},
		),
	}
}

// RecordHTTPRequest records HTTP request metrics
func RecordHTTPRequest(method, path, statusCode string, duration float64) {
	if AppMetrics != nil {
		AppMetrics.HTTPRequestsTotal.
			WithLabelValues(method, path, statusCode).Inc()
		AppMetrics.HTTPRequestDuration.
			WithLabelValues(method, path, statusCode).Observe(duration)
	}
}

// IncHTTPRequestsInFlight increments in-flight HTTP requests
func IncHTTPRequestsInFlight() {
	if AppMetrics != nil {
		AppMetrics.HTTPRequestsInFlight.Inc()
	}
}

// DecHTTPRequestsInFlight decrements in-flight HTTP requests
func DecHTTPRequestsInFlight() {
	if AppMetrics != nil {
		AppMetrics.HTTPRequestsInFlight.Dec()
	}
}

// RecordDBQuery records database query metrics
func RecordDBQuery(operation, table string, duration float64) {
	if AppMetrics != nil {
		AppMetrics.DBQueriesTotal.
			WithLabelValues(operation, table).Inc()
		AppMetrics.DBQueryDuration.
			WithLabelValues(operation, table).Observe(duration)
	}
}

// UpdateDBConnections updates database connection metrics
func UpdateDBConnections(open, idle int) {
	if AppMetrics != nil {
		AppMetrics.DBConnectionsOpen.Set(float64(open))
		AppMetrics.DBConnectionsIdle.Set(float64(idle))
	}
}

// UpdateUserCounts updates user count metrics
func UpdateUserCounts(total, active int) {
	if AppMetrics != nil {
		AppMetrics.UsersTotal.Set(float64(total))
		AppMetrics.ActiveUsersTotal.Set(float64(active))
	}
}
