package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	RequestTotal           *prometheus.CounterVec
	HTTPStatusCodesCounter *prometheus.CounterVec
	RequestDuration        prometheus.Histogram
	RedisCheckDuration     prometheus.Histogram
	TotalErrors            *prometheus.CounterVec
	RedisPoolConnections   *prometheus.GaugeVec
}

func NewMetrics(namespace, instanceID string) *Metrics {
	requestTotal := promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   namespace,
		Name:        "requests_total",
		Help:        "total numnber of request received",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
	}, []string{"route"})

	httpStatusCodesCounter := promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   namespace,
		Name:        "http_status_cdoes_counter",
		Help:        "status codes counter by rate limit api",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
	}, []string{"service", "status_code"})

	requstsDuration := promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace:   namespace,
		Name:        "request_duration",
		Help:        "time taken for the request",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
		Buckets:     prometheus.DefBuckets,
	})

	redisCheckDuration := promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace:   namespace,
		Name:        "redis_check_duration",
		Help:        "time taken by redis for look ups",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
		Buckets:     prometheus.DefBuckets,
	})

	totalErrors := promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   namespace,
		Name:        "total_errors",
		Help:        "total number of errors",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
	}, []string{"error"})

	activeRedisConnection := promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace:   namespace,
			Name:        "redis_pool_connections",
			Help:        "redis pool connections",
			ConstLabels: prometheus.Labels{"instance_id": instanceID},
		}, []string{"state"},
	)

	return &Metrics{
		RequestTotal:           requestTotal,
		HTTPStatusCodesCounter: httpStatusCodesCounter,
		RequestDuration:        requstsDuration,
		RedisCheckDuration:     redisCheckDuration,
		TotalErrors:            totalErrors,
		RedisPoolConnections:   activeRedisConnection,
	}
}

func (m *Metrics) IncRequesTotal(routeName string) {
	m.RequestTotal.WithLabelValues(routeName).Inc()
}

func (m *Metrics) IncHTTPStatusCodeCounter(service, statusCode string) {
	m.HTTPStatusCodesCounter.WithLabelValues(service, statusCode).Inc()
}

func (m *Metrics) RecordRequestDuration(t float64) {
	m.RequestDuration.Observe(t)
}

func (m *Metrics) RecordRedisCheckDuration(t float64) {
	m.RedisCheckDuration.Observe(t)
}

func (m *Metrics) IncTotalError(errorType string) {
	m.TotalErrors.WithLabelValues(errorType).Inc()
}

func (m *Metrics) CountRedisPoolConnections(state string, c float64) {
	m.RedisPoolConnections.WithLabelValues(state).Set(c)
}
