-- 000018_update_therapist_profile_schema.down.sql

DROP TABLE IF EXISTS therapist_availability_templates;
DROP TABLE IF EXISTS therapist_service_areas;

ALTER TABLE therapist_profiles RENAME COLUMN years_of_experience TO experience_years;
ALTER TABLE therapist_profiles RENAME COLUMN specializations TO specialization;

-- Attempting to restore specialization type (this might fail if data is complex)
ALTER TABLE therapist_profiles ALTER COLUMN specialization TYPE TEXT USING specialization->>0;

ALTER TABLE therapist_profiles 
    DROP COLUMN IF EXISTS registration_number,
    DROP COLUMN IF EXISTS qualification_level,
    DROP COLUMN IF EXISTS languages_spoken,
    DROP COLUMN IF EXISTS consultation_mode,
    DROP COLUMN IF EXISTS default_service_radius_km,
    DROP COLUMN IF EXISTS approval_status,
    DROP COLUMN IF EXISTS is_visible_for_matching,
    DROP COLUMN IF EXISTS is_accepting_new_patients,
    DROP COLUMN IF EXISTS approved_at,
    DROP COLUMN IF EXISTS approved_by,
    DROP COLUMN IF EXISTS rejection_reason,
    DROP COLUMN IF EXISTS internal_notes,
    DROP COLUMN IF EXISTS updated_at;

-- We don't necessarily need to swap PK back for a simple down migration unless specified, 
-- but we should remove the 'id' column added.
ALTER TABLE therapist_profiles DROP COLUMN IF EXISTS id;
-- Changing PK back to user_id
ALTER TABLE therapist_profiles DROP CONSTRAINT IF EXISTS therapist_profiles_pkey;
ALTER TABLE therapist_profiles ADD PRIMARY KEY (user_id);
