package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	fmt.Println("worker started, waiting for jobs...")

	for {
		// BRPOP: job aane tak wait karta hai (0 = hamesha)
		res, err := rdb.BRPop(ctx, 0, "myqueue").Result()
		if err != nil {
			fmt.Println("error:", err)
			time.Sleep(time.Second)
			continue
		}
		// res[0] = queue ka naam, res[1] = job
		fmt.Println("processing:", res[1])
		time.Sleep(time.Second) // pretend kaam ho raha hai
		fmt.Println("done:", res[1])
	}
}