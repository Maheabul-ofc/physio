-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapy_type_fee_history (
    id UUID CONSTRAINT pk_therapy_type_fee_history PRIMARY KEY DEFAULT gen_random_uuid(),

    therapy_type_id UUID NOT NULL REFERENCES therapy_types(id),

    old_fee_amount NUMERIC(10,2) NULL,
    new_fee_amount NUMERIC(10,2) NOT NULL,
    currency VARCHAR(10) NOT NULL,

    effective_from TIMESTAMPTZ NOT NULL,

    changed_by_user_id UUID NOT NULL REFERENCES users(id),
    change_reason TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapy_fee_history_new_fee CHECK (
        new_fee_amount >= 0
    )
);

CREATE INDEX idx_therapy_fee_history_type
ON therapy_type_fee_history(therapy_type_id, created_at DESC);

CREATE INDEX idx_therapy_fee_history_effective
ON therapy_type_fee_history(effective_from);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS therapy_type_fee_history;

-- +goose StatementEnd
