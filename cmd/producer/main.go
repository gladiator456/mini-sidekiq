package main

import (
	"context"
	"fmt"

	minisidekiq "github.com/gladiator456/mini-sidekiq"
)

func main() {
	c := minisidekiq.NewClient("localhost:6379")
	defer c.Close()

	for i := 1; i <= 20; i++ {
		id, err := c.Enqueue(context.Background(), "send_email",
			map[string]string{"to": fmt.Sprintf("user%d@example.com", i)})
		if err != nil {
			panic(err)
		}
		fmt.Println("enqueued", id)
	}
}