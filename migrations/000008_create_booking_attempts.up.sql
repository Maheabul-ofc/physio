CREATE TYPE booking_attempt_status AS ENUM ('SENT', 'ACCEPTED', 'REJECTED', 'TIMEOUT', 'CANCELLED');

CREATE TABLE IF NOT EXISTS booking_attempts (
    id                 UUID                   PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_request_id UUID                   NOT NULL REFERENCES booking_requests(id) ON DELETE CASCADE,
    therapist_id       UUID                   NOT NULL REFERENCES users(id),
    attempt_number     INT                    NOT NULL,  -- 1, 2, 3... per booking request
    status             booking_attempt_status NOT NULL DEFAULT 'SENT',
    attempted_at       TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    expires_at         TIMESTAMPTZ            NOT NULL,  -- matching service uses this to detect timeout
    responded_at       TIMESTAMPTZ,                      -- when therapist replied or timeout was processed
    rejection_reason   TEXT                              -- optional, populated on REJECTED
);

-- fast lookup of all attempts for a booking request
CREATE INDEX IF NOT EXISTS idx_booking_attempts_booking_request_id
    ON booking_attempts(booking_request_id);

-- prevent re-offering / query history per therapist
CREATE INDEX IF NOT EXISTS idx_booking_attempts_therapist_id
    ON booking_attempts(therapist_id);

-- matching service polls: find SENT attempts whose deadline has passed
CREATE INDEX IF NOT EXISTS idx_booking_attempts_sent_expires
    ON booking_attempts(expires_at)
    WHERE status = 'SENT';
