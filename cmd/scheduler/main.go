package main

import (
	"context"
	"log"
	"time"

	"github.com/mugsend/jobq/internal/config"
	"github.com/mugsend/jobq/internal/queue"
)

func main() {

	cfg := config.Load()

	redisClient := queue.Connect(
		cfg.RedisURL,
	)

	q := queue.NewService(
		redisClient,
	)

	log.Println("scheduler started")

	for {

		q.ProcessDelayedJobs(
			context.Background(),
		)

		time.Sleep(time.Second)
	}
}
