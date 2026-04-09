package scheduler

import (
	"context"

	"go-task-queue/internal/jobs"
	"go-task-queue/internal/queue"

	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	queue *queue.RedisQueue
	cron  *cron.Cron
}

func NewScheduler(q *queue.RedisQueue) *Scheduler {

	return &Scheduler{
		queue: q,
		cron:  cron.New(),
	}
}

func (s *Scheduler) Add(spec string, job jobs.Job) {

	s.cron.AddFunc(spec, func() {

		s.queue.Push(context.Background(), job)

	})
}

func (s *Scheduler) Start() {

	s.cron.Start()
}
