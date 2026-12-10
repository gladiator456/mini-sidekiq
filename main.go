package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// 1. Ping
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("Redis says:", pong)

	// 2. Queue mein job daalo
	rdb.LPush(ctx, "myqueue", "hello job")

	// 3. Queue se job nikalo
	val, err := rdb.RPop(ctx, "myqueue").Result()
	if err != nil {
		panic(err)
	}
	fmt.Println("Got job:", val)
}