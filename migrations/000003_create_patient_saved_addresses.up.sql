CREATE TABLE IF NOT EXISTS patient_saved_addresses (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    patient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    line1      TEXT NOT NULL,          -- street / building
    line2      TEXT,                   -- apartment, floor (optional)
    city       TEXT NOT NULL,
    state      TEXT NOT NULL,
    pincode    VARCHAR(10) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_saved_addresses_patient_id
    ON patient_saved_addresses(patient_id);
