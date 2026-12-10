package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	minisidekiq "github.com/gladiator456/mini-sidekiq"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	for i := 1; i <= 5; i++ {
		payload, _ := json.Marshal(map[string]string{
			"to": fmt.Sprintf("user%d@example.com", i),
		})

		job := &minisidekiq.Job{
			ID:         uuid.NewString(),
			Type:       "send_email",
			Payload:    payload,
			EnqueuedAt: time.Now().UTC(),
		}

		data, err := job.Marshal()
		if err != nil {
			panic(err)
		}

		rdb.LPush(ctx, "myqueue", data)
		fmt.Println("pushed:", job.ID, job.Type)
	}
}