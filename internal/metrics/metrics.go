package metrics

import "github.com/prometheus/client_golang/prometheus"

var JobsProcessed = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "jobs_processed_total",
		Help: "Total processed jobs",
	},
)

var JobsFailed = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "jobs_failed_total",
		Help: "Total failed jobs",
	},
)

func Init() {

	prometheus.MustRegister(JobsProcessed)
	prometheus.MustRegister(JobsFailed)
}
