package worker

import (
	"context"
	"time"

	"go-task-queue/internal/jobs"
	"go-task-queue/internal/metrics"
	"go-task-queue/internal/queue"
	"go-task-queue/internal/results"
)

type JobHandler func(job jobs.Job) (string, error)

type Worker struct {
	queue    *queue.RedisQueue
	results  *results.ResultBackend
	handlers map[string]JobHandler
	workers  int
}

func NewWorker(q *queue.RedisQueue, r *results.ResultBackend, workers int) *Worker {

	return &Worker{
		queue:    q,
		results:  r,
		workers:  workers,
		handlers: map[string]JobHandler{},
	}
}

func (w *Worker) Register(name string, handler JobHandler) {

	w.handlers[name] = handler
}

func (w *Worker) Start(ctx context.Context) {

	for i := 0; i < w.workers; i++ {
		go w.run(ctx)
	}
}

func (w *Worker) run(ctx context.Context) {

	for {

		job, err := w.queue.Pop(ctx)

		if err != nil {
			continue
		}

		handler := w.handlers[job.Type]

		result, err := handler(*job)

		if err != nil {

			metrics.JobsFailed.Inc()

			job.Retries++

			if job.Retries > job.MaxRetries {

				w.queue.PushDead(ctx, *job)

				continue
			}

			backoff := time.Duration(1<<job.Retries) * time.Second

			go func() {

				time.Sleep(backoff)

				w.queue.Push(ctx, *job)

			}()

			continue
		}

		metrics.JobsProcessed.Inc()

		w.results.Set(ctx, job.ID, result)
	}
}
