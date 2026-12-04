// Package jobmetrics names the metrics of a background job, so every service reports jobs the same way.
package jobmetrics

import (
	"errors"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Job records the runs of one task, such as "grafana_poll". It is safe for concurrent use.
type Job struct {
	success, failure prometheus.Counter
	duration         prometheus.Observer
	lastSuccess      prometheus.Gauge
}

// New registers <namespace>_job_runs_total{task,result}, <namespace>_job_duration_seconds{task}
// and <namespace>_job_last_success_timestamp_seconds{task} on reg, and returns the series of task.
// result is "success" or "error". Calls with one namespace and different tasks share the vectors.
// The label is task, not job, because Prometheus renames an app label job to exported_job.
func New(reg prometheus.Registerer, namespace, task string) *Job {
	runs := register(reg, prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: namespace,
		Name:      "job_runs_total",
		Help:      "Runs of a background job by result: success or error.",
	}, []string{"task", "result"}))
	duration := register(reg, prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: namespace,
		Name:      "job_duration_seconds",
		Help:      "Duration of a background job run.",
		Buckets:   prometheus.ExponentialBuckets(0.1, 4, 8),
	}, []string{"task"}))
	lastSuccess := register(reg, prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: namespace,
		Name:      "job_last_success_timestamp_seconds",
		Help:      "Unix time of the last successful run of a background job.",
	}, []string{"task"}))
	return &Job{
		success:     runs.WithLabelValues(task, "success"),
		failure:     runs.WithLabelValues(task, "error"),
		duration:    duration.WithLabelValues(task),
		lastSuccess: lastSuccess.WithLabelValues(task),
	}
}

// Observe records one run that began at start and ended with err.
func (j *Job) Observe(start time.Time, err error) {
	j.duration.Observe(time.Since(start).Seconds())
	if err != nil {
		j.failure.Inc()
		return
	}
	j.success.Inc()
	j.lastSuccess.SetToCurrentTime()
}

func register[C prometheus.Collector](reg prometheus.Registerer, c C) C {
	if err := reg.Register(c); err != nil {
		if are, ok := errors.AsType[prometheus.AlreadyRegisteredError](err); ok {
			if existing, ok := are.ExistingCollector.(C); ok {
				return existing
			}
		}
		panic(err)
	}
	return c
}
