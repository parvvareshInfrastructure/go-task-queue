package results

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type ResultBackend struct {
	client *redis.Client
}

func NewResultBackend(addr string) *ResultBackend {

	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &ResultBackend{client: rdb}
}

func (r *ResultBackend) Set(ctx context.Context, id string, value string) {

	r.client.Set(ctx, "result:"+id, value, 0)
}

func (r *ResultBackend) Get(ctx context.Context, id string) (string, error) {

	return r.client.Get(ctx, "result:"+id).Result()
}
