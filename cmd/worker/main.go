package main

import (
	"context"
	"log"

	"github.com/mugsend/jobq/internal/config"
	"github.com/mugsend/jobq/internal/job"
	"github.com/mugsend/jobq/internal/queue"
	"github.com/mugsend/jobq/internal/storage"
	workerSvc "github.com/mugsend/jobq/internal/worker"
)

func main() {

	cfg := config.Load()

	db, err := storage.Connect(
		cfg.DBURL,
	)

	if err != nil {
		log.Fatal(err)
	}

	redisClient := queue.Connect(
		cfg.RedisURL,
	)

	queueService := queue.NewService(
		redisClient,
	)

	repo := job.NewRepository(
		db,
	)

	worker := workerSvc.NewService(
		repo,
		queueService,
	)

	log.Println("worker started")

	worker.Start(
		context.Background(),
	)
}
