ALTER TABLE patient_saved_addresses
    DROP COLUMN IF EXISTS lat,
    DROP COLUMN IF EXISTS lng;
