-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_availability_windows (
    id UUID CONSTRAINT pk_therapist_availability_windows PRIMARY KEY DEFAULT gen_random_uuid(),

    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),

    day_of_week SMALLINT NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_availability_day_of_week CHECK (
        day_of_week >= 0 AND day_of_week <= 6
    ),

    CONSTRAINT chk_availability_time_range CHECK (
        start_time < end_time
    )
);

CREATE INDEX idx_therapist_availability_profile
ON therapist_availability_windows(therapist_profile_id, day_of_week, is_active);

CREATE TRIGGER trg_therapist_availability_set_updated_at
BEFORE UPDATE ON therapist_availability_windows
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_availability_set_updated_at ON therapist_availability_windows;
DROP TABLE IF EXISTS therapist_availability_windows;

-- +goose StatementEnd
