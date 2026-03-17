CREATE TYPE extension_request_type   AS ENUM ('THERAPIST_RECOMMENDED', 'PATIENT_INITIATED');
CREATE TYPE extension_request_status AS ENUM ('PENDING', 'APPROVED', 'DENIED');

CREATE TABLE IF NOT EXISTS extension_requests (
    id                             UUID                     PRIMARY KEY DEFAULT gen_random_uuid(),
    treatment_plan_id              UUID                     NOT NULL REFERENCES treatment_plans(id),
    type                           extension_request_type   NOT NULL,
    status                         extension_request_status NOT NULL DEFAULT 'PENDING',

    -- Sessions & schedule (required for both types, entered by therapist or patient)
    requested_sessions             INT                      NOT NULL,
    frequency_interval_days        INT                      NOT NULL, -- 1=daily, 7=weekly, 14=biweekly, 30=monthly
    first_session_start_date       DATE                     NOT NULL,

    -- Therapist context (only for THERAPIST_RECOMMENDED)
    therapist_recommended_sessions INT,                               -- reference: what therapist originally suggested

    -- Patient context (only for PATIENT_INITIATED)
    reason                         TEXT,

    -- Review trail
    reviewed_by                    UUID REFERENCES users(id),         -- admin/therapist who approved or denied
    reviewed_at                    TIMESTAMPTZ,
    denial_reason                  TEXT,                              -- shown to patient if DENIED

    created_at                     TIMESTAMPTZ              NOT NULL DEFAULT NOW()
);

-- look up all extension requests for a treatment plan
CREATE INDEX IF NOT EXISTS idx_extension_requests_treatment_plan_id
    ON extension_requests(treatment_plan_id);

-- find pending requests for admin/therapist review queue
CREATE INDEX IF NOT EXISTS idx_extension_requests_status
    ON extension_requests(status)
    WHERE status = 'PENDING';
