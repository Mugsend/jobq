package queue

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	JobQueue     = "jobs_queue"
	DelayedQueue = "delayed_jobs"
	DLQQueue     = "jobs_dlq"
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

func (s *Service) Schedule(
	ctx context.Context,
	jobID string,
	delay time.Duration,
) error {

	executeAt := time.Now().
		Add(delay).
		Unix()

	return s.client.ZAdd(
		ctx,
		DelayedQueue,
		redis.Z{
			Score:  float64(executeAt),
			Member: jobID,
		},
	).Err()
}

func (s *Service) ProcessDelayedJobs(
	ctx context.Context,
) {

	now := time.Now().Unix()

	jobs, err := s.client.ZRangeByScore(
		ctx,
		DelayedQueue,
		&redis.ZRangeBy{
			Min: "-inf",
			Max: strconv.FormatInt(
				now,
				10,
			),
		},
	).Result()

	if err != nil {
		return
	}

	for _, jobID := range jobs {

		s.client.ZRem(
			ctx,
			DelayedQueue,
			jobID,
		)

		s.Enqueue(
			ctx,
			jobID,
		)
	}
}
