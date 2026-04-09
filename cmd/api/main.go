package main

import (
	"context"
	"encoding/json"
	"net/http"

	"go-task-queue/internal/jobs"
	"go-task-queue/internal/queue"

	"github.com/google/uuid"
)

func main() {

	q := queue.NewRedisQueue("redis:6379", "jobs")

	http.HandleFunc("/enqueue", func(w http.ResponseWriter, r *http.Request) {

		var payload map[string]any

		json.NewDecoder(r.Body).Decode(&payload)

		data, _ := json.Marshal(payload)

		job := jobs.Job{
			ID:         uuid.New().String(),
			Type:       "email",
			Payload:    data,
			MaxRetries: 3,
		}

		q.Push(context.Background(), job)

		w.Write([]byte(job.ID))
	})

	http.ListenAndServe(":8080", nil)
}
