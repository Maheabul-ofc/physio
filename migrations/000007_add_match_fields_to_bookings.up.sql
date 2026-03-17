ALTER TABLE booking_requests
    ADD COLUMN IF NOT EXISTS matched_therapist_id UUID        REFERENCES users(id),
    ADD COLUMN IF NOT EXISTS treatment_plan_id    UUID,
    ADD COLUMN IF NOT EXISTS matched_at           TIMESTAMPTZ;
