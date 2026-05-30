-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapy_types (
    id UUID CONSTRAINT pk_therapy_types PRIMARY KEY DEFAULT gen_random_uuid(),

    code VARCHAR(50) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,

    current_fee_amount NUMERIC(10,2) NOT NULL,
    currency VARCHAR(10) NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    display_order INTEGER NOT NULL DEFAULT 0,

    created_by_user_id UUID NULL REFERENCES users(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapy_types_code CHECK (
        code ~ '^[a-z][a-z0-9_]*$'
    ),

    CONSTRAINT chk_therapy_types_fee CHECK (
        current_fee_amount >= 0
    ),

    CONSTRAINT chk_therapy_types_display_order CHECK (
        display_order >= 0
    )
);

CREATE UNIQUE INDEX uq_therapy_types_code
ON therapy_types(code);

CREATE INDEX idx_therapy_types_active
ON therapy_types(is_active, display_order);

CREATE TRIGGER trg_therapy_types_set_updated_at
BEFORE UPDATE ON therapy_types
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapy_types_set_updated_at ON therapy_types;
DROP TABLE IF EXISTS therapy_types;

-- +goose StatementEnd
