# JobQ

A distributed job queue system built in Go using PostgreSQL and Redis.

JobQ allows clients to submit background jobs through an API while worker processes consume and execute jobs asynchronously. The system supports concurrent workers, retry policies, delayed retries with exponential backoff, and dead-letter queue handling.

## Features

* REST API for job creation
* PostgreSQL job persistence
* Redis-backed queue
* Worker pool with goroutines
* Concurrent job processing
* Retry mechanism
* Exponential backoff
* Dead Letter Queue (DLQ)
* Delayed job scheduling
* Structured job lifecycle management

## Architecture

```text
                 API
                  │
                  ▼
            PostgreSQL
                  │
                  ▼
             Redis Queue
                  │
                  ▼
             Dispatcher
                  │
      ┌───────────┼───────────┐
      ▼           ▼           ▼
   Worker 1    Worker 2    Worker N
      │           │           │
      └───────┬───┴───────────┘
              │
         Job Result
              │
     ┌────────┴────────┐
     ▼                 ▼
 Success           Failure
     │                 │
     ▼                 ▼
Completed      Retry / Backoff
                         │
                         ▼
                  Delayed Queue
                         │
                         ▼
                    Scheduler
                         │
                         ▼
                    Main Queue
                         │
                         ▼
                        DLQ
```

## Job Lifecycle

```text
PENDING
   │
   ▼
PROCESSING
   │
   ├──► COMPLETED
   │
   └──► FAILED
            │
            ▼
       RETRYING
            │
            ▼
     DEAD_LETTER
```

## Tech Stack

* Go
* PostgreSQL
* Redis
* Chi Router
* pgx / pgxpool
* Docker Compose

## Running Locally

Start infrastructure:

```bash
docker compose up -d
```

Run API:

```bash
go run ./cmd/api
```

Run Worker:

```bash
go run ./cmd/worker
```

Run Scheduler:

```bash
go run ./cmd/scheduler
```

## API

### Create Job

POST /jobs

Request

```json
{
  "type": "email",
  "payload": {
    "to": "user@example.com"
  }
}
```

Response

```json
{
  "id": "job-uuid"
}
```

## Reliability Features

### Worker Pool

Multiple goroutines consume jobs concurrently to increase throughput.

### Retry Handling

Failed jobs are automatically retried.

### Exponential Backoff

Retry delays grow exponentially:

```text
1s
2s
4s
8s
16s
```

This prevents retry storms during outages.

### Dead Letter Queue

Jobs exceeding maximum retry attempts are moved to a DLQ for later inspection.

## Future Improvements

* Job priorities
* Rate limiting
* Job cancellation
* Cron scheduling
* Prometheus metrics
* Grafana dashboards
* Distributed locking
* Kubernetes deployment
* Horizontal worker scaling
* OpenTelemetry tracing
* Admin dashboard

## Learning Goals

This project explores:

* Distributed systems fundamentals
* Concurrent programming in Go
* Queue-based architectures
* Reliability engineering
* Failure handling patterns
* Worker orchestration
* Infrastructure design
