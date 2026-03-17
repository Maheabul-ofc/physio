CREATE TYPE session_status AS ENUM (
    'SCHEDULED',
    'IN_PROGRESS',
    'COMPLETED',
    'CANCELLED',
    'RESCHEDULED',
    'MISSED'
);

CREATE TABLE IF NOT EXISTS sessions (
    id                          UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id           UUID           NOT NULL REFERENCES treatment_plans(id),
    patient_id                  UUID           NOT NULL REFERENCES users(id),
    therapist_id                UUID           NOT NULL REFERENCES users(id),

    session_number              INT            NOT NULL,
    is_first_session            BOOLEAN        NOT NULL DEFAULT FALSE,
    status                      session_status NOT NULL DEFAULT 'SCHEDULED',

    -- Schedule (encodes both date and time — derive display values in app layer)
    scheduled_at                TIMESTAMPTZ    NOT NULL,

    -- OTP verification
    start_otp                   VARCHAR(6),                    -- shown to patient, entered by therapist to start
    end_otp                     VARCHAR(6),                    -- shown to patient, entered by therapist to complete
    otp_verified_start_at       TIMESTAMPTZ,                   -- when start OTP was verified
    otp_verified_end_at         TIMESTAMPTZ,                   -- when end OTP was verified

    -- Actual timing (set by OTP verification)
    started_at                  TIMESTAMPTZ,
    completed_at                TIMESTAMPTZ,

    -- Post-session
    therapist_notes             TEXT,                          -- filled by therapist on completion
    cancellation_reason         TEXT,                          -- filled if CANCELLED

    -- Reschedule trail
    rescheduled_from_session_id UUID REFERENCES sessions(id),  -- null if not a rescheduled session

    created_at                  TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

-- therapist's upcoming / past sessions list
CREATE INDEX IF NOT EXISTS idx_sessions_therapist_id
    ON sessions(therapist_id);

-- patient's session history
CREATE INDEX IF NOT EXISTS idx_sessions_patient_id
    ON sessions(patient_id);

-- all sessions for a treatment plan (plan detail page)
CREATE INDEX IF NOT EXISTS idx_sessions_treatment_plan_id
    ON sessions(treatment_plan_id);

-- system job: detect SCHEDULED sessions past their time → mark MISSED
CREATE INDEX IF NOT EXISTS idx_sessions_scheduled_status
    ON sessions(scheduled_at)
    WHERE status = 'SCHEDULED';
