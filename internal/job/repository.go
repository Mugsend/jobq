package job

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(
	db *pgxpool.Pool,
) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(
	ctx context.Context,
	job Job,
	payload map[string]interface{},
) error {

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = r.db.Exec(
		ctx,
		`
		INSERT INTO jobs(
			id,
			type,
			payload,
			status
		)
		VALUES($1,$2,$3,$4)
		`,
		job.ID,
		job.Type,
		payloadBytes,
		job.Status,
	)
	return err
}

func (r *Repository) GetByID(
	ctx context.Context,
	id string,
) (*Job, error) {
	var job Job

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			id,
			type,
			payload,
			status,
			created_at,
			started_at,
			completed_at
		FROM jobs
		WHERE id = $1
		`,
		id,
	).Scan(
		&job.ID,
		&job.Type,
		&job.Payload,
		&job.Status,
		&job.CreatedAt,
		&job.StartedAt,
		&job.CompletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &job, nil
}

func (r *Repository) MarkProcessing(
	ctx context.Context,
	id string,
) error {

	_, err := r.db.Exec(
		ctx,
		`
		UPDATE jobs
		SET
			status = $1,
			started_at = NOW()
		Where id = $2
		`,
		StatusProcessing,
		id,
	)
	return err
}

func (r *Repository) MarkCompleted(
	ctx context.Context,
	id string,
) error {

	_, err := r.db.Exec(
		ctx,
		`
		UPDATE jobs
		SET
			status = $1,
			completed_at = NOW()
		Where id = $2
		`,
		StatusCompleted,
		id,
	)
	return err
}

func (r *Repository) IncrementRetry(
	ctx context.Context,
	id string,
	errMsg string,
) error {

	_, err := r.db.Exec(
		ctx,
		`
		UPDATE jobs
		SET
			retry_count = retry_count + 1,
			last_error = $1,
		WHERE id = $2
		`,
		errMsg,
		id,
	)

	return err
}

func (r *Repository) MarkDeadLetter(
	ctx context.Context,
	id string,
) error {

	_, err := r.db.Exec(
		ctx,
		`
		UPDATE jobs
		SET status = $1
		WHERE id = $2
		`,
		StatusDeadLetter,
		id,
	)

	return err
}
