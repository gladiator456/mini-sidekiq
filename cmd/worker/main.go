package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	minisidekiq "github.com/gladiator456/mini-sidekiq"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := minisidekiq.NewServer(minisidekiq.Config{
		RedisAddr:   "localhost:6379",
		Concurrency: 5,
	})

	srv.Register("send_email", func(ctx context.Context, j *minisidekiq.Job) error {
		var p struct {
			To string `json:"to"`
		}
		if err := json.Unmarshal(j.Payload, &p); err != nil {
			return err
		}
		time.Sleep(time.Second) // pretend kaam
		fmt.Println("email sent to", p.To)
		return nil
	})

	srv.Run(ctx)
}