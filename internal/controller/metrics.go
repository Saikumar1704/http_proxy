package controller

type Metrics interface {
	IncRequesTotal(label string)
	IncHTTPStatusCodeCounter(service, label string)
	RecordRequestDuration(t float64)
	RecordRedisCheckDuration(t float64)
	IncTotalError(lablel string)
	CountRedisPoolConnections(state string, c float64)
}
