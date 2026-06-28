CREATE TABLE jobs (
    id UUID PRIMARY KEY,

    type TEXT NOT NULL,

    payload JSONB NOT NULL,

    status TEXT NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    started_at TIMESTAMP,

    completed_at TIMESTAMP
)