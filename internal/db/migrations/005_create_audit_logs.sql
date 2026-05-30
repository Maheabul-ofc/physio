-- +goose Up
-- +goose StatementBegin

CREATE TABLE audit_logs (
    id UUID CONSTRAINT pk_audit_logs PRIMARY KEY DEFAULT gen_random_uuid(),

    actor_user_id UUID NULL REFERENCES users(id),
    actor_role_code VARCHAR(64) NULL,

    action_code VARCHAR(120) NOT NULL,
    action_summary TEXT NOT NULL,

    subject_type VARCHAR(80) NOT NULL,
    subject_id UUID NULL,

    reason TEXT NULL,

    old_values JSONB NULL,
    new_values JSONB NULL,
    metadata JSONB NULL,

    ip_address INET NULL,
    user_agent TEXT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_logs_actor
ON audit_logs(actor_user_id, created_at DESC);

CREATE INDEX idx_audit_logs_subject
ON audit_logs(subject_type, subject_id);

CREATE INDEX idx_audit_logs_action
ON audit_logs(action_code, created_at DESC);

CREATE INDEX idx_audit_logs_created_at
ON audit_logs(created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS audit_logs;

-- +goose StatementEnd
