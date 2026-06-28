package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const (
	JobQueue = "jobs_queue"
	DLQQueue = "jobs_dlq"
)

type Service struct {
	client *redis.Client
}

func NewService(client *redis.Client) *Service {
	return &Service{
		client: client,
	}
}

func (s *Service) Enqueue(
	ctx context.Context,
	jobID string,
) error {

	return s.client.LPush(
		ctx,
		JobQueue,
		jobID,
	).Err()
}

func (s *Service) Dequeue(
	ctx context.Context,
) (string, error) {

	result, err := s.client.BRPop(
		ctx,
		0,
		JobQueue,
	).Result()

	if err != nil {
		return "", err
	}

	return result[1], nil
}

func (s *Service) EnqueueDLQ(
	ctx context.Context,
	jobID string,
) error {

	return s.client.LPush(
		ctx,
		DLQQueue,
		jobID,
	).Err()
}
