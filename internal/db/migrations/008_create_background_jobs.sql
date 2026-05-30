-- +goose Up
-- +goose StatementBegin

CREATE TABLE background_jobs (
    id UUID CONSTRAINT pk_background_jobs PRIMARY KEY DEFAULT gen_random_uuid(),

    job_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,

    status VARCHAR(32) NOT NULL,
    priority INTEGER NOT NULL DEFAULT 100,

    attempt_count INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,

    run_after TIMESTAMPTZ NOT NULL,

    locked_at TIMESTAMPTZ NULL,
    locked_by VARCHAR(100) NULL,

    last_error TEXT NULL,
    completed_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_background_jobs_status CHECK (
        status IN ('pending', 'running', 'completed', 'failed', 'cancelled')
    ),

    CONSTRAINT chk_background_jobs_priority CHECK (
        priority >= 0
    ),

    CONSTRAINT chk_background_jobs_max_attempts CHECK (
        max_attempts >= 1
    )
);

CREATE INDEX idx_background_jobs_pickup
ON background_jobs(status, run_after, priority);

CREATE INDEX idx_background_jobs_type
ON background_jobs(job_type, created_at DESC);

CREATE INDEX idx_background_jobs_locked
ON background_jobs(locked_at);

CREATE TRIGGER trg_background_jobs_set_updated_at
BEFORE UPDATE ON background_jobs
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_background_jobs_set_updated_at ON background_jobs;
DROP TABLE IF EXISTS background_jobs;

-- +goose StatementEnd
