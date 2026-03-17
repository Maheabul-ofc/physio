ALTER TABLE booking_requests
    DROP COLUMN IF EXISTS matched_therapist_id,
    DROP COLUMN IF EXISTS treatment_plan_id,
    DROP COLUMN IF EXISTS matched_at;
