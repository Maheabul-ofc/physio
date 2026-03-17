CREATE TYPE treatment_plan_status AS ENUM ('ACTIVE', 'PAUSED', 'COMPLETED', 'CANCELLED');

CREATE TABLE IF NOT EXISTS treatment_plans (
    id                      UUID                  PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_request_id      UUID                  NOT NULL REFERENCES booking_requests(id),
    patient_id              UUID                  NOT NULL REFERENCES users(id),
    therapist_id            UUID                  NOT NULL REFERENCES users(id),
    therapy_type            TEXT                  NOT NULL,

    -- Session planning (NULL until first extension request is approved)
    total_sessions          INT,                            -- how many sessions in total
    sessions_completed      INT                   NOT NULL DEFAULT 0,
    frequency_interval_days INT,                            -- gap between sessions: 1=daily, 7=weekly, 14=biweekly, 30=monthly

    -- Schedule
    start_date              DATE                  NOT NULL,
    end_date                DATE,                           -- projected, set after extension approved

    -- Status
    status                  treatment_plan_status NOT NULL DEFAULT 'ACTIVE',
    paused_at               TIMESTAMPTZ,                    -- when plan was paused
    pause_until             TIMESTAMPTZ,                    -- auto-resume at this time

    created_at              TIMESTAMPTZ           NOT NULL DEFAULT NOW()
);

-- patient views their treatment plan (from matched booking card)
CREATE INDEX IF NOT EXISTS idx_treatment_plans_patient_id
    ON treatment_plans(patient_id);

-- therapist views their active plans
CREATE INDEX IF NOT EXISTS idx_treatment_plans_therapist_id
    ON treatment_plans(therapist_id);

-- system finds plans that should auto-resume from pause
CREATE INDEX IF NOT EXISTS idx_treatment_plans_paused_resume
    ON treatment_plans(pause_until)
    WHERE status = 'PAUSED';
