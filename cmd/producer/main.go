package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	for i := 1; i <= 5; i++ {
		job := fmt.Sprintf("job-%d", i)
		rdb.LPush(ctx, "myqueue", job)
		fmt.Println("pushed:", job)
	}
}