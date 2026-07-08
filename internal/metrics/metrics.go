package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	RequestTotal               *prometheus.CounterVec
	RequestDuration            prometheus.Histogram
	RedisCheckDuration         prometheus.Histogram
	TotalErrors                *prometheus.CounterVec
	ActiveRedisPoolConnections prometheus.Gauge
}

func NewMetrics(namespace, instanceID string) *Metrics {
	requestTotal := promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace:   namespace,
		Name:        "requests_total",
		Help:        "total numnber of request received",
		ConstLabels: prometheus.Labels{"instance_id": instanceID},
	}, []string{"route"})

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

	activeRedisConnection := promauto.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   namespace,
			Name:        "active_redis_connections",
			Help:        "active redis connections",
			ConstLabels: prometheus.Labels{"instance_id": instanceID},
		},
	)

	return &Metrics{
		RequestTotal:               requestTotal,
		RequestDuration:            requstsDuration,
		RedisCheckDuration:         redisCheckDuration,
		TotalErrors:                totalErrors,
		ActiveRedisPoolConnections: activeRedisConnection,
	}
}

func (m *Metrics) IncRequesTotal(label string) {
	m.RequestTotal.WithLabelValues(label).Inc()
}

func (m *Metrics) RecordRequestDuration(t float64) {
	m.RequestDuration.Observe(t)
}

func (m *Metrics) RecordRedisCheckDuration(t float64) {
	m.RedisCheckDuration.Observe(t)
}

func (m *Metrics) IncTotalError(lablel string) {
	m.TotalErrors.WithLabelValues(lablel).Inc()
}

func (m *Metrics) CountRedisActiveConnections(c float64) {
	m.ActiveRedisPoolConnections.Set(c)
}
