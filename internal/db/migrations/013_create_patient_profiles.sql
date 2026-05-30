-- +goose Up
-- +goose StatementBegin

CREATE TABLE patient_profiles (
    id UUID CONSTRAINT pk_patient_profiles PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    full_name VARCHAR(150) NULL,
    gender VARCHAR(20) NULL,
    date_of_birth DATE NULL,

    profile_photo_file_id UUID NULL REFERENCES uploaded_files(id),

    emergency_contact_name VARCHAR(150) NULL,
    emergency_contact_phone VARCHAR(24) NULL,

    status VARCHAR(32) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_patient_profiles_gender CHECK (
        gender IS NULL OR gender IN ('male', 'female', 'other')
    ),

    CONSTRAINT chk_patient_profiles_status CHECK (
        status IN ('active', 'inactive', 'blocked')
    )
);

CREATE UNIQUE INDEX uq_patient_profiles_user_id
ON patient_profiles(user_id);

CREATE INDEX idx_patient_profiles_status
ON patient_profiles(status);

CREATE TRIGGER trg_patient_profiles_set_updated_at
BEFORE UPDATE ON patient_profiles
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_patient_profiles_set_updated_at ON patient_profiles;
DROP TABLE IF EXISTS patient_profiles;

-- +goose StatementEnd
