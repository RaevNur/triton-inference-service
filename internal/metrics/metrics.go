package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	InferenceDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "inference_duration_seconds",
		Help: "Time taken for inference requests",
	}, []string{"model", "status"})

	InferenceRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "inference_requests_total",
		Help: "Total number of inference requests",
	}, []string{"model", "status"})
)
