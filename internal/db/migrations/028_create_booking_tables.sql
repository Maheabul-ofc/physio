-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS booking_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_code VARCHAR(40) NOT NULL UNIQUE,
    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),
    patient_location_id UUID REFERENCES patient_locations(id),
    therapy_type_code VARCHAR(50) NOT NULL,
    therapy_fee_amount NUMERIC(10,2) NOT NULL,
    patient_gender VARCHAR(20) NOT NULL,
    therapist_gender_preference VARCHAR(40) NOT NULL,
    preferred_session_date DATE NOT NULL,
    preferred_start_time TIME NOT NULL,
    symptoms TEXT,
    location_address_snapshot TEXT NOT NULL,
    location_latitude DECIMAL(10,7) NOT NULL,
    location_longitude DECIMAL(10,7) NOT NULL,
    status VARCHAR(50) NOT NULL,
    assigned_therapist_profile_id UUID REFERENCES therapist_profiles(id),
    assigned_by_user_id UUID REFERENCES users(id),
    assignment_source VARCHAR(40),
    assigned_at TIMESTAMPTZ,
    admin_intervention_reason TEXT,
    cancelled_by_user_id UUID REFERENCES users(id),
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_booking_requests_patient ON booking_requests(patient_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_booking_requests_status ON booking_requests(status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_booking_requests_therapist ON booking_requests(assigned_therapist_profile_id);
CREATE INDEX IF NOT EXISTS idx_booking_requests_date_time ON booking_requests(preferred_session_date, preferred_start_time);
CREATE INDEX IF NOT EXISTS idx_booking_requests_location ON booking_requests(location_latitude, location_longitude);

CREATE TABLE IF NOT EXISTS booking_matching_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_request_id UUID NOT NULL REFERENCES booking_requests(id),
    run_number INTEGER NOT NULL,
    status VARCHAR(40) NOT NULL,
    matched_therapist_count INTEGER NOT NULL,
    max_rounds INTEGER NOT NULL DEFAULT 2,
    current_round INTEGER NOT NULL,
    current_radius_km NUMERIC(5,2),
    radius_sequence JSONB NOT NULL,
    matching_criteria_snapshot JSONB NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    failure_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_matching_runs_booking ON booking_matching_runs(booking_request_id, run_number DESC);
CREATE INDEX IF NOT EXISTS idx_matching_runs_status ON booking_matching_runs(status, created_at DESC);

CREATE TABLE IF NOT EXISTS booking_matching_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_matching_run_id UUID NOT NULL REFERENCES booking_matching_runs(id),
    booking_request_id UUID NOT NULL REFERENCES booking_requests(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    attempt_round INTEGER NOT NULL,
    attempt_sequence INTEGER NOT NULL,
    radius_km NUMERIC(5,2) NOT NULL,
    distance_km NUMERIC(8,3),
    sort_score NUMERIC(10,4),
    eligibility_snapshot JSONB,
    status VARCHAR(40) NOT NULL,
    notified_at TIMESTAMPTZ,
    response_deadline_at TIMESTAMPTZ,
    responded_at TIMESTAMPTZ,
    response_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(booking_matching_run_id, therapist_profile_id, attempt_round)
);

CREATE INDEX IF NOT EXISTS idx_attempts_run_sequence ON booking_matching_attempts(booking_matching_run_id, attempt_round, attempt_sequence);
CREATE INDEX IF NOT EXISTS idx_attempts_booking ON booking_matching_attempts(booking_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_attempts_therapist ON booking_matching_attempts(therapist_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_attempts_status_deadline ON booking_matching_attempts(status, response_deadline_at);

CREATE TABLE IF NOT EXISTS booking_assignment_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_request_id UUID NOT NULL REFERENCES booking_requests(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    assignment_type VARCHAR(50) NOT NULL,
    matching_attempt_id UUID REFERENCES booking_matching_attempts(id),
    assigned_by_user_id UUID REFERENCES users(id),
    reason TEXT,
    status VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_assignment_booking ON booking_assignment_history(booking_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_assignment_therapist ON booking_assignment_history(therapist_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_assignment_status ON booking_assignment_history(status);
CREATE UNIQUE INDEX IF NOT EXISTS uq_booking_req_active_assignment ON booking_assignment_history(booking_request_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS booking_request_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_request_id UUID NOT NULL REFERENCES booking_requests(id),
    old_status VARCHAR(50),
    new_status VARCHAR(50) NOT NULL,
    changed_by_user_id UUID REFERENCES users(id),
    change_source VARCHAR(40) NOT NULL,
    reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_booking_status_history_status ON booking_request_status_history(new_status, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS booking_request_status_history;
DROP TABLE IF EXISTS booking_assignment_history;
DROP TABLE IF EXISTS booking_matching_attempts;
DROP TABLE IF EXISTS booking_matching_runs;
DROP TABLE IF EXISTS booking_requests;

-- +goose StatementEnd
