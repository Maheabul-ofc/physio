ALTER TABLE booking_requests
    ADD COLUMN IF NOT EXISTS patient_name TEXT NOT NULL DEFAULT '';
