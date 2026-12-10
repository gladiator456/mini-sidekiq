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
	ctx := context.Background()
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
	wg.Wait() // yeh hamesha ruka rahega, kyunki loops kabhi khatam nahi hote
}

func workerLoop(ctx context.Context, rdb *redis.Client, id int) {
	for {
		res, err := rdb.BRPop(ctx, 0, "myqueue").Result()
		if err != nil {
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