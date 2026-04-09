package queue

import (
	"context"
	"encoding/json"

	"go-task-queue/internal/jobs"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client    *redis.Client
	mainQueue string
	deadQueue string
}

func NewRedisQueue(addr, name string) *RedisQueue {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &RedisQueue{
		client:    rdb,
		mainQueue: name,
		deadQueue: name + ":dead",
	}
}

func (q *RedisQueue) Push(ctx context.Context, job jobs.Job) error {
	data, _ := json.Marshal(job)
	return q.client.LPush(ctx, q.mainQueue, data).Err()

}

func (q *RedisQueue) PushDead(ctx context.Context, job jobs.Job) error {

	data, _ := json.Marshal(job)

	return q.client.LPush(ctx, q.deadQueue, data).Err()
}

func (q *RedisQueue) Pop(ctx context.Context) (*jobs.Job, error) {

	res, err := q.client.BRPop(ctx, 0, q.mainQueue).Result()

	if err != nil {
		return nil, err
	}

	var job jobs.Job

	err = json.Unmarshal([]byte(res[1]), &job)

	return &job, err
}
