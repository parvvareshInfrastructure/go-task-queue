package main

import (
	"context"
	"errors"

	"go-task-queue/internal/jobs"
	"go-task-queue/internal/metrics"
	"go-task-queue/internal/queue"
	"go-task-queue/internal/results"
	"go-task-queue/internal/worker"
)

func emailHandler(job jobs.Job) (string, error) {

	return "", errors.New("failed email")
}

func main() {

	ctx := context.Background()

	metrics.Init()

	q := queue.NewRedisQueue("redis:6379", "jobs")

	r := results.NewResultBackend("redis:6379")

	w := worker.NewWorker(q, r, 5)

	w.Register("email", emailHandler)

	w.Start(ctx)

	select {}
}
