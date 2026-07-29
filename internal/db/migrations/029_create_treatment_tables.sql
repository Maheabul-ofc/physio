-- +goose Up
-- +goose StatementBegin

CREATE TABLE IF NOT EXISTS treatment_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_code VARCHAR(40) NOT NULL UNIQUE,
    booking_request_id UUID NOT NULL REFERENCES booking_requests(id),
    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    therapy_type_code VARCHAR(50) NOT NULL,
    therapy_fee_amount NUMERIC(10,2) NOT NULL,
    frequency VARCHAR(40) NOT NULL,
    preferred_start_time TIME NOT NULL,
    standard_session_duration_minutes INTEGER NOT NULL DEFAULT 60,
    planned_session_count INTEGER NOT NULL,
    completed_session_count INTEGER NOT NULL DEFAULT 0,
    cancelled_session_count INTEGER NOT NULL DEFAULT 0,
    not_fulfilled_session_count INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(40) NOT NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    current_pause_started_at TIMESTAMPTZ,
    pause_until_date DATE,
    created_by_user_id UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_treatment_plans_booking ON treatment_plans(booking_request_id);
CREATE INDEX IF NOT EXISTS idx_treatment_plans_patient ON treatment_plans(patient_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_treatment_plans_therapist ON treatment_plans(therapist_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_treatment_plans_status ON treatment_plans(status, created_at DESC);

CREATE TABLE IF NOT EXISTS treatment_plan_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    old_status VARCHAR(40),
    new_status VARCHAR(40) NOT NULL,
    changed_by_user_id UUID REFERENCES users(id),
    change_source VARCHAR(40) NOT NULL,
    reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_plan_status_history_plan ON treatment_plan_status_history(treatment_plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_plan_status_history_status ON treatment_plan_status_history(new_status, created_at DESC);

CREATE TABLE IF NOT EXISTS treatment_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_code VARCHAR(40) NOT NULL UNIQUE,
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    booking_request_id UUID REFERENCES booking_requests(id),
    extension_request_id UUID,
    session_number INTEGER NOT NULL,
    scheduled_date DATE NOT NULL,
    scheduled_start_time TIME NOT NULL,
    scheduled_end_time TIME NOT NULL,
    duration_minutes INTEGER NOT NULL DEFAULT 60,
    is_first_session BOOLEAN NOT NULL,
    status VARCHAR(40) NOT NULL,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    not_fulfilled_at TIMESTAMPTZ,
    not_fulfilled_reason_code VARCHAR(80),
    not_fulfilled_note TEXT,
    is_therapist_fault BOOLEAN,
    cancelled_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(treatment_plan_id, session_number)
);

CREATE INDEX IF NOT EXISTS idx_sessions_plan ON treatment_sessions(treatment_plan_id, session_number);
CREATE INDEX IF NOT EXISTS idx_sessions_patient ON treatment_sessions(patient_profile_id, scheduled_date DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_therapist_schedule ON treatment_sessions(therapist_profile_id, scheduled_date, scheduled_start_time);
CREATE INDEX IF NOT EXISTS idx_sessions_status ON treatment_sessions(status, scheduled_date);

CREATE TABLE IF NOT EXISTS session_otps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_session_id UUID NOT NULL REFERENCES treatment_sessions(id),
    otp_type VARCHAR(20) NOT NULL,
    otp_hash TEXT NOT NULL,
    visible_from TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ,
    verified_at TIMESTAMPTZ,
    verified_by_user_id UUID REFERENCES users(id),
    verify_attempt_count INTEGER NOT NULL DEFAULT 0,
    max_verify_attempts INTEGER NOT NULL DEFAULT 5,
    status VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(treatment_session_id, otp_type)
);

CREATE INDEX IF NOT EXISTS idx_session_otps_session ON session_otps(treatment_session_id);
CREATE INDEX IF NOT EXISTS idx_session_otps_status ON session_otps(status, expires_at);

CREATE TABLE IF NOT EXISTS session_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_session_id UUID NOT NULL REFERENCES treatment_sessions(id),
    old_status VARCHAR(40),
    new_status VARCHAR(40) NOT NULL,
    changed_by_user_id UUID REFERENCES users(id),
    change_source VARCHAR(40) NOT NULL,
    reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_session_status_history_session ON session_status_history(treatment_session_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_session_status_history_status ON session_status_history(new_status, created_at DESC);

CREATE TABLE IF NOT EXISTS first_session_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    treatment_session_id UUID NOT NULL REFERENCES treatment_sessions(id) UNIQUE,
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),
    condition_summary TEXT NOT NULL,
    pain_or_problem_area TEXT NOT NULL,
    initial_assessment_notes TEXT NOT NULL,
    recommended_session_count INTEGER NOT NULL,
    recommended_frequency VARCHAR(40) NOT NULL,
    exercise_or_advice_notes TEXT,
    additional_instructions TEXT,
    submitted_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_first_assessment_plan ON first_session_assessments(treatment_plan_id);
CREATE INDEX IF NOT EXISTS idx_first_assessment_therapist ON first_session_assessments(therapist_profile_id, created_at DESC);

CREATE TABLE IF NOT EXISTS treatment_extension_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    extension_code VARCHAR(40) NOT NULL UNIQUE,
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    patient_profile_id UUID NOT NULL REFERENCES patient_profiles(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    source VARCHAR(50) NOT NULL,
    first_session_assessment_id UUID REFERENCES first_session_assessments(id),
    requested_session_count INTEGER NOT NULL,
    requested_frequency VARCHAR(40) NOT NULL,
    preferred_start_date DATE NOT NULL,
    patient_note TEXT,
    status VARCHAR(50) NOT NULL,
    therapist_response_reason TEXT,
    requested_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    responded_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_extension_plan ON treatment_extension_requests(treatment_plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_extension_therapist_status ON treatment_extension_requests(therapist_profile_id, status);
CREATE INDEX IF NOT EXISTS idx_extension_patient ON treatment_extension_requests(patient_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_extension_expiry ON treatment_extension_requests(status, expires_at);

CREATE TABLE IF NOT EXISTS treatment_extension_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    extension_request_id UUID NOT NULL REFERENCES treatment_extension_requests(id),
    old_status VARCHAR(50),
    new_status VARCHAR(50) NOT NULL,
    changed_by_user_id UUID REFERENCES users(id),
    change_source VARCHAR(40) NOT NULL,
    reason TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_extension_status_history_request ON treatment_extension_status_history(extension_request_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_extension_status_history_status ON treatment_extension_status_history(new_status, created_at DESC);

CREATE TABLE IF NOT EXISTS treatment_pause_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    paused_by_user_id UUID NOT NULL REFERENCES users(id),
    pause_source VARCHAR(40) NOT NULL,
    pause_reason TEXT,
    paused_at TIMESTAMPTZ NOT NULL,
    pause_until_date DATE NOT NULL,
    seventh_day_notified_at TIMESTAMPTZ,
    resumed_by_user_id UUID REFERENCES users(id),
    resumed_at TIMESTAMPTZ,
    resume_note TEXT,
    auto_cancel_job_id UUID REFERENCES background_jobs(id),
    status VARCHAR(40) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pause_history_plan ON treatment_pause_history(treatment_plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pause_history_status ON treatment_pause_history(status, pause_until_date);

CREATE TABLE IF NOT EXISTS session_reschedule_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_session_id UUID NOT NULL REFERENCES treatment_sessions(id),
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    old_scheduled_date DATE NOT NULL,
    old_scheduled_start_time TIME NOT NULL,
    old_scheduled_end_time TIME NOT NULL,
    new_scheduled_date DATE NOT NULL,
    new_scheduled_start_time TIME NOT NULL,
    new_scheduled_end_time TIME NOT NULL,
    reschedule_reason TEXT,
    reschedule_source VARCHAR(40) NOT NULL,
    rescheduled_by_user_id UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reschedule_history_session ON session_reschedule_history(treatment_session_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_reschedule_history_plan ON session_reschedule_history(treatment_plan_id, created_at DESC);

CREATE TABLE IF NOT EXISTS treatment_cancellation_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    cancelled_by_user_id UUID REFERENCES users(id),
    cancel_source VARCHAR(40) NOT NULL,
    cancellation_reason_code VARCHAR(80),
    cancellation_reason_text TEXT,
    patient_unhappy_with_therapist BOOLEAN,
    remaining_sessions_cancelled_count INTEGER NOT NULL,
    completed_sessions_count_at_cancel INTEGER NOT NULL,
    commission_reversal_required BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cancellation_logs_plan ON treatment_cancellation_logs(treatment_plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_cancellation_logs_source ON treatment_cancellation_logs(cancel_source, created_at DESC);

CREATE TABLE IF NOT EXISTS therapist_treatment_support_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_code VARCHAR(40) NOT NULL UNIQUE,
    treatment_plan_id UUID NOT NULL REFERENCES treatment_plans(id),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    request_type VARCHAR(60) NOT NULL,
    treatment_session_id UUID REFERENCES treatment_sessions(id),
    reason TEXT NOT NULL,
    status VARCHAR(40) NOT NULL,
    reviewed_by_user_id UUID REFERENCES users(id),
    review_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_therapist_support_plan ON therapist_treatment_support_requests(treatment_plan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_therapist_support_therapist ON therapist_treatment_support_requests(therapist_profile_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_therapist_support_status ON therapist_treatment_support_requests(status, created_at DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS therapist_treatment_support_requests;
DROP TABLE IF EXISTS treatment_cancellation_logs;
DROP TABLE IF EXISTS session_reschedule_history;
DROP TABLE IF EXISTS treatment_pause_history;
DROP TABLE IF EXISTS treatment_extension_status_history;
DROP TABLE IF EXISTS treatment_extension_requests;
DROP TABLE IF EXISTS first_session_assessments;
DROP TABLE IF EXISTS session_status_history;
DROP TABLE IF EXISTS session_otps;
DROP TABLE IF EXISTS treatment_sessions;
DROP TABLE IF EXISTS treatment_plan_status_history;
DROP TABLE IF EXISTS treatment_plans;

-- +goose StatementEnd
