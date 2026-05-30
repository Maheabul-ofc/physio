-- +goose Up
-- +goose StatementBegin

CREATE TABLE idempotency_keys (
    id UUID CONSTRAINT pk_idempotency_keys PRIMARY KEY DEFAULT gen_random_uuid(),

    idempotency_key VARCHAR(150) NOT NULL,
    scope VARCHAR(100) NOT NULL,

    request_hash VARCHAR(128) NULL,

    status VARCHAR(32) NOT NULL,
    response_code INTEGER NULL,
    response_body JSONB NULL,

    locked_until TIMESTAMPTZ NULL,

    created_by_user_id UUID NULL REFERENCES users(id),

    expires_at TIMESTAMPTZ NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_idempotency_keys_status CHECK (
        status IN ('processing', 'completed', 'failed')
    )
);

CREATE UNIQUE INDEX uq_idempotency_scope_key
ON idempotency_keys(scope, idempotency_key);

CREATE INDEX idx_idempotency_expires_at
ON idempotency_keys(expires_at);

CREATE TRIGGER trg_idempotency_keys_set_updated_at
BEFORE UPDATE ON idempotency_keys
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_idempotency_keys_set_updated_at ON idempotency_keys;
DROP TABLE IF EXISTS idempotency_keys;

-- +goose StatementEnd
