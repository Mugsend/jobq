package job

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type Queue interface {
	Enqueue(ctx context.Context, jobId string) error
}

type Handler struct {
	repo  *Repository
	queue Queue
}

func NewHandler(
	repo *Repository,
	queue Queue,
) *Handler {
	return &Handler{
		repo:  repo,
		queue: queue,
	}
}

func (h *Handler) CreateJob(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req CreateJobRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(
			w,
			"invalid request",
			http.StatusBadRequest,
		)
		return

	}

	job := Job{
		ID:     uuid.NewString(),
		Type:   req.Type,
		Status: StatusPending,
	}

	err = h.repo.Create(
		r.Context(),
		job,
		req.Payload,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	err = h.queue.Enqueue(
		r.Context(),
		job.ID,
	)

	if err != nil {
		http.Error(
			w,
			err.Error(),
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		map[string]string{
			"id": job.ID,
		},
	)
}
