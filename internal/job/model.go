package job

import "time"

type Job struct {
	ID          string
	Type        string
	Payload     []byte
	Status      string
	RetryCount  int
	MaxRetries  int
	LastError   *string
	CreatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
}
