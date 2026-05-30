-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_status_history (
    id UUID CONSTRAINT pk_therapist_status_history PRIMARY KEY DEFAULT gen_random_uuid(),

    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),

    old_status VARCHAR(40) NULL,
    new_status VARCHAR(40) NOT NULL,

    reason TEXT NULL,

    changed_by_user_id UUID NULL REFERENCES users(id),
    change_source VARCHAR(40) NOT NULL,

    metadata JSONB NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapist_status_history_source CHECK (
        change_source IN ('admin', 'super_admin', 'system')
    )
);

CREATE INDEX idx_therapist_status_history_profile
ON therapist_status_history(therapist_profile_id, created_at DESC);

CREATE INDEX idx_therapist_status_history_new_status
ON therapist_status_history(new_status);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS therapist_status_history;

-- +goose StatementEnd
