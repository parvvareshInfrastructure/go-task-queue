package dashboard

import (
	"context"
	"net/http"

	"github.com/redis/go-redis/v9"
)

func Start(addr string, rdb *redis.Client) {

	http.HandleFunc("/queues", func(w http.ResponseWriter, r *http.Request) {

		ctx := context.Background()

		jobs, _ := rdb.LRange(ctx, "jobs", 0, 50).Result()

		dead, _ := rdb.LRange(ctx, "jobs:dead", 0, 50).Result()

		w.Write([]byte("Jobs Queue\n"))

		for _, j := range jobs {
			w.Write([]byte(j + "\n"))
		}

		w.Write([]byte("\nDead Queue\n"))

		for _, j := range dead {
			w.Write([]byte(j + "\n"))
		}

	})

	http.ListenAndServe(addr, nil)
}
