package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	minisidekiq "github.com/gladiator456/mini-sidekiq"
)

const concurrency = 5

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	fmt.Printf("starting %d workers...\n", concurrency)

	var wg sync.WaitGroup
	for i := 1; i <= concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			workerLoop(ctx, rdb, id)
		}(i)
	}

	wg.Wait()
	fmt.Println("all workers stopped, bye")
}

func workerLoop(ctx context.Context, rdb *redis.Client, id int) {
	for {
		// shutdown aaya? to naya job mat uthao
		if ctx.Err() != nil {
			fmt.Printf("[worker %d] stopping\n", id)
			return
		}

		res, err := rdb.BRPop(ctx, time.Second, "myqueue").Result()
		if err == redis.Nil {
			continue // 1 second mein koi job nahi aayi, dobara check karo
		}
		if err != nil {
			if ctx.Err() != nil {
				continue // shutdown ki wajah se error, upar check pakad lega
			}
			fmt.Printf("[worker %d] error: %v\n", id, err)
			time.Sleep(time.Second)
			continue
		}

		job, err := minisidekiq.UnmarshalJob([]byte(res[1]))
		if err != nil {
			fmt.Printf("[worker %d] bad job: %v\n", id, err)
			continue
		}

		var p struct {
			To string `json:"to"`
		}
		json.Unmarshal(job.Payload, &p)

		fmt.Printf("[worker %d] processing %s -> %s\n", id, job.ID, p.To)
		time.Sleep(time.Second) // pretend kaam ho raha hai
		fmt.Printf("[worker %d] done %s\n", id, job.ID)
	}
}