package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	minisidekiq "github.com/gladiator456/mini-sidekiq"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	fmt.Println("worker started, waiting for jobs...")

	for {
		res, err := rdb.BRPop(ctx, 0, "myqueue").Result()
		if err != nil {
			fmt.Println("error:", err)
			time.Sleep(time.Second)
			continue
		}

		job, err := minisidekiq.UnmarshalJob([]byte(res[1]))
		if err != nil {
			fmt.Println("bad job:", err)
			continue
		}

		var p struct {
			To string `json:"to"`
		}
		json.Unmarshal(job.Payload, &p)

		fmt.Printf("processing %s (%s) -> %s\n", job.ID, job.Type, p.To)
		time.Sleep(time.Second) // pretend kaam ho raha hai
		fmt.Println("done:", job.ID)
	}
}