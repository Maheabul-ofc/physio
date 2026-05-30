-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_profiles (
    id UUID CONSTRAINT pk_therapist_profiles PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    full_name VARCHAR(150) NOT NULL,
    gender VARCHAR(20) NOT NULL,
    date_of_birth DATE NOT NULL,
    email VARCHAR(150) NULL,

    profile_photo_file_id UUID NULL REFERENCES uploaded_files(id),

    qualification VARCHAR(80) NOT NULL,
    years_of_experience INTEGER NOT NULL,
    registration_number VARCHAR(120) NULL,

    bio TEXT NULL,
    languages_known JSONB NULL,

    current_address_line1 TEXT NOT NULL,
    current_address_line2 TEXT NULL,
    city VARCHAR(100) NULL,
    state VARCHAR(100) NULL,
    pincode VARCHAR(20) NULL,

    base_location_address TEXT NOT NULL,
    base_latitude DECIMAL(10,7) NOT NULL,
    base_longitude DECIMAL(10,7) NOT NULL,
    preferred_service_radius_km INTEGER NOT NULL,

    onboarding_status VARCHAR(40) NOT NULL,
    operational_status VARCHAR(40) NOT NULL,

    is_profile_complete BOOLEAN NOT NULL DEFAULT FALSE,

    approved_at TIMESTAMPTZ NULL,
    approved_by_user_id UUID NULL REFERENCES users(id),
    rejected_at TIMESTAMPTZ NULL,
    rejection_reason TEXT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapist_profiles_gender CHECK (
        gender IN ('male', 'female', 'other')
    ),

    CONSTRAINT chk_therapist_profiles_years_exp CHECK (
        years_of_experience >= 0
    ),

    CONSTRAINT chk_therapist_profiles_base_latitude CHECK (
        base_latitude >= -90 AND base_latitude <= 90
    ),

    CONSTRAINT chk_therapist_profiles_base_longitude CHECK (
        base_longitude >= -180 AND base_longitude <= 180
    ),

    CONSTRAINT chk_therapist_profiles_service_radius CHECK (
        preferred_service_radius_km > 0
    ),

    CONSTRAINT chk_therapist_profiles_onboarding_status CHECK (
        onboarding_status IN ('profile_incomplete', 'pending_review', 'approved', 'rejected', 'pending_re_review')
    ),

    CONSTRAINT chk_therapist_profiles_operational_status CHECK (
        operational_status IN ('active', 'inactive', 'suspended')
    )
);

CREATE UNIQUE INDEX uq_therapist_profiles_user_id
ON therapist_profiles(user_id);

CREATE INDEX idx_therapist_profiles_onboarding_status
ON therapist_profiles(onboarding_status);

CREATE INDEX idx_therapist_profiles_operational_status
ON therapist_profiles(operational_status);

CREATE INDEX idx_therapist_profiles_gender
ON therapist_profiles(gender);

CREATE INDEX idx_therapist_profiles_location
ON therapist_profiles(base_latitude, base_longitude);

CREATE TRIGGER trg_therapist_profiles_set_updated_at
BEFORE UPDATE ON therapist_profiles
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_profiles_set_updated_at ON therapist_profiles;
DROP TABLE IF EXISTS therapist_profiles;

-- +goose StatementEnd
