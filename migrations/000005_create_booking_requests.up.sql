CREATE TYPE booking_status AS ENUM ('PENDING', 'ASSIGNED', 'COMPLETED', 'CANCELLED');

CREATE TABLE IF NOT EXISTS booking_requests (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_id           UUID        NOT NULL REFERENCES users(id),
    address_id           UUID        NOT NULL REFERENCES patient_saved_addresses(id),
    therapy_type         TEXT        NOT NULL,
    patient_gender       TEXT        NOT NULL,
    allow_male_therapist BOOLEAN,              -- NULL = no preference
    preferred_date       DATE        NOT NULL,
    time_slot            TEXT        NOT NULL, -- start time e.g. "09:00"
    symptoms             TEXT,
    status               booking_status NOT NULL DEFAULT 'PENDING',
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_booking_requests_patient_id
    ON booking_requests(patient_id);
