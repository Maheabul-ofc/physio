-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_therapy_types (
    id UUID CONSTRAINT pk_therapist_therapy_types PRIMARY KEY DEFAULT gen_random_uuid(),

    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    therapy_type_code VARCHAR(50) NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_therapist_therapy_type
ON therapist_therapy_types(therapist_profile_id, therapy_type_code);

CREATE INDEX idx_therapist_therapy_types_code
ON therapist_therapy_types(therapy_type_code, is_active);

CREATE TRIGGER trg_therapist_therapy_types_set_updated_at
BEFORE UPDATE ON therapist_therapy_types
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_therapy_types_set_updated_at ON therapist_therapy_types;
DROP TABLE IF EXISTS therapist_therapy_types;

-- +goose StatementEnd
