-- +goose Up
-- +goose StatementBegin

CREATE TABLE patient_locations (
    id UUID CONSTRAINT pk_patient_locations PRIMARY KEY DEFAULT gen_random_uuid(),

    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),

    label VARCHAR(80) NULL,
    contact_person_name VARCHAR(150) NULL,
    contact_phone_e164 VARCHAR(24) NULL,

    address_line1 TEXT NOT NULL,
    address_line2 TEXT NULL,
    city VARCHAR(100) NULL,
    state VARCHAR(100) NULL,
    pincode VARCHAR(20) NULL,

    latitude DECIMAL(10,7) NOT NULL,
    longitude DECIMAL(10,7) NOT NULL,

    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    last_used_at TIMESTAMPTZ NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_patient_locations_latitude CHECK (
        latitude >= -90 AND latitude <= 90
    ),

    CONSTRAINT chk_patient_locations_longitude CHECK (
        longitude >= -180 AND longitude <= 180
    )
);

CREATE INDEX idx_patient_locations_patient
ON patient_locations(patient_profile_id, is_active);

CREATE INDEX idx_patient_locations_last_used
ON patient_locations(patient_profile_id, last_used_at DESC);

CREATE INDEX idx_patient_locations_geo
ON patient_locations(latitude, longitude);

CREATE TRIGGER trg_patient_locations_set_updated_at
BEFORE UPDATE ON patient_locations
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_patient_locations_set_updated_at ON patient_locations;
DROP TABLE IF EXISTS patient_locations;

-- +goose StatementEnd
