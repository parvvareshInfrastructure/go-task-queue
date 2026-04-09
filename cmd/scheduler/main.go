package main

import (
	"go-task-queue/internal/jobs"
	"go-task-queue/internal/queue"
	"go-task-queue/internal/scheduler"

	"github.com/google/uuid"
)

func main() {
	q := queue.NewRedisQueue("redis:6379", "jobs")
	s := scheduler.NewScheduler(q)

	job := jobs.Job{
		ID:         uuid.New().String(),
		Type:       "email",
		MaxRetries: 3,
	}

	s.Add("@every 30s", job)

	s.Start()

	select {}
}
