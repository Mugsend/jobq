package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mugsend/jobq/internal/config"
	"github.com/mugsend/jobq/internal/job"
	"github.com/mugsend/jobq/internal/queue"
	"github.com/mugsend/jobq/internal/storage"
)

func main() {

	cfg := config.Load()
	db, err := storage.Connect(cfg.DBURL)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	redisClient := queue.Connect(
		cfg.RedisURL,
	)

	queueService := queue.NewService(
		redisClient,
	)
	repo := job.NewRepository(db)

	handler := job.NewHandler(
		repo,
		queueService,
	)

	r := chi.NewRouter()

	r.Get("/health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Write([]byte("OK"))
	})

	r.Post("/jobs", handler.CreateJob)

	log.Println("API listening on :8080")

	log.Fatal(
		http.ListenAndServe(":8080", r),
	)
}
