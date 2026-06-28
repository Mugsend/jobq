package worker

import (
	"context"
	"errors"
	"log"
	"math/rand"
)

func (s *Service) processJob(
	ctx context.Context,
	jobID string,
) error {
	jobData, err := s.repo.GetByID(
		ctx,
		jobID,
	)

	if err != nil {
		log.Println(err)
		return err
	}

	err = s.repo.MarkProcessing(
		ctx,
		jobID,
	)

	if err != nil {
		log.Println(err)
		return err
	}

	log.Printf(
		"processing %s (%s)",
		jobData.ID,
		jobData.Type,
	)

	for i := 1; i <= 5; i++ {

		log.Printf(
			"job %s progress %d/5",
			jobID,
			i,
		)

		if rand.Intn(4) == 0 {
			return errors.New("simulated failure")
		}
	}

	err = s.repo.MarkCompleted(
		ctx,
		jobID,
	)

	if err != nil {
		log.Println(err)
		return err
	}

	log.Printf(
		"completed %s",
		jobID,
	)

	return err
}
