package worker

import (
	"context"
	"log"

	"github.com/mugsend/jobq/internal/job"
	"github.com/mugsend/jobq/internal/queue"
)

type Service struct {
	repo  *job.Repository
	queue *queue.Service
}

func NewService(
	repo *job.Repository,
	queue *queue.Service,
) *Service {
	return &Service{
		repo:  repo,
		queue: queue,
	}
}

func (s *Service) Start(
	ctx context.Context,
) {

	jobChan := make(chan string, 100)

	for i := 1; i <= WorkerCount; i++ {

		go func(workerID int) {
			log.Printf(
				"worker-%d started",
				workerID,
			)

			for jobID := range jobChan {
				log.Printf(
					"worker-%d received %s",
					workerID,
					jobID,
				)

				err := s.processJob(
					ctx,
					jobID,
				)

				if err != nil {

					log.Printf(
						"job %s failed: %v",
						jobID,
						err,
					)

					jobData, _ := s.repo.GetByID(
						ctx,
						jobID,
					)

					s.repo.IncrementRetry(
						ctx,
						jobID,
						err.Error(),
					)

					if jobData.RetryCount+1 >= jobData.MaxRetries {

						log.Printf(
							"job %s moved to DLQ",
							jobID,
						)

						s.repo.MarkDeadLetter(
							ctx,
							jobID,
						)

						s.queue.EnqueueDLQ(
							ctx,
							jobID,
						)

					} else {

						delay := calculateBackoff(
							jobData.RetryCount,
						)
						log.Printf(
							"retrying %s after %v",
							jobID,
							delay,
						)
						s.queue.Schedule(
							ctx,
							jobID,
							delay,
						)

					}
				}

			}
		}(i)
	}

	for {

		jobID, err := s.queue.Dequeue(
			ctx,
		)

		if err != nil {
			log.Println(err)
			continue
		}

		jobChan <- jobID
	}

}
