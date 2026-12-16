
-- +goose Up

CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    job_type TEXT NOT NULL,
    payload JSONB NOT NULL,

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'running',
            'retry_wait',
            'completed',
            'dead'
        )),

    priority INTEGER NOT NULL DEFAULT 0,

    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 5,

    scheduled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    worker_id TEXT,
    lease_expires_at TIMESTAMPTZ,
    lease_generation BIGINT NOT NULL DEFAULT 0,

    idempotency_key TEXT,
    last_error TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (attempts >= 0),
    CHECK (max_attempts > 0),
    CHECK (lease_generation >= 0)
);

CREATE INDEX idx_jobs_pending
    ON jobs (priority DESC, scheduled_at ASC, created_at ASC)
    WHERE status IN ('pending', 'retry_wait');

CREATE INDEX idx_jobs_running_lease
    ON jobs (lease_expires_at)
    WHERE status = 'running';

CREATE UNIQUE INDEX idx_jobs_idempotency
    ON jobs (idempotency_key)
    WHERE idempotency_key IS NOT NULL;


-- +goose Down

DROP TABLE jobs;