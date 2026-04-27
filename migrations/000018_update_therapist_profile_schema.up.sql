-- 000018_update_therapist_profile_schema.up.sql

-- 1. Update therapist_profiles table
ALTER TABLE therapist_profiles 
    ADD COLUMN IF NOT EXISTS id UUID DEFAULT gen_random_uuid(),
    ADD COLUMN IF NOT EXISTS registration_number VARCHAR(100),
    ADD COLUMN IF NOT EXISTS qualification_level VARCHAR(32),
    ADD COLUMN IF NOT EXISTS languages_spoken JSONB DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS consultation_mode VARCHAR(32) NOT NULL DEFAULT 'HOME_VISIT',
    ADD COLUMN IF NOT EXISTS default_service_radius_km NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS approval_status VARCHAR(32) NOT NULL DEFAULT 'DRAFT',
    ADD COLUMN IF NOT EXISTS is_visible_for_matching BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_accepting_new_patients BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS approved_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS approved_by UUID REFERENCES users(id),
    ADD COLUMN IF NOT EXISTS rejection_reason TEXT,
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT NOW();

-- We need to change the PK of therapist_profiles to the new 'id' column to follow LLD
-- But users(id) is currently the PK (user_id).
-- The LLD says: id (PK), user_id (FK, UK).
-- To do this safely for an existing table:
-- a) Drop current PK constraint
-- b) Add new PK on 'id'
-- c) Add unique constraint on 'user_id'

-- First, let's ensure 'id' is not null for existing rows
UPDATE therapist_profiles SET id = gen_random_uuid() WHERE id IS NULL;
ALTER TABLE therapist_profiles ALTER COLUMN id SET NOT NULL;

-- Drop existing PK on user_id and set 'id' as the new PK
ALTER TABLE therapist_profiles DROP CONSTRAINT therapist_profiles_pkey;
ALTER TABLE therapist_profiles ADD PRIMARY KEY (id);
ALTER TABLE therapist_profiles ADD CONSTRAINT therapist_profiles_user_id_key UNIQUE (user_id);

-- Change specialization to JSONB to match LLD (converting existing text)
-- We'll assume the text was a single value and wrap it in an array
ALTER TABLE therapist_profiles 
    ALTER COLUMN specialization TYPE JSONB 
    USING jsonb_build_array(specialization);

-- Rename specialization to specializations to match LLD
ALTER TABLE therapist_profiles RENAME COLUMN specialization TO specializations;
ALTER TABLE therapist_profiles RENAME COLUMN experience_years TO years_of_experience;

-- 2. Create therapist_service_areas table
CREATE TABLE IF NOT EXISTS therapist_service_areas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id) ON DELETE CASCADE,
    city VARCHAR(100) NOT NULL,
    locality VARCHAR(100),
    postal_code VARCHAR(20),
    address_label VARCHAR(120),
    latitude NUMERIC(9,6),
    longitude NUMERIC(9,6),
    radius_km NUMERIC(5,2) NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_therapist_service_areas_profile ON therapist_service_areas(therapist_profile_id);
CREATE INDEX IF NOT EXISTS idx_therapist_service_areas_city ON therapist_service_areas(city);

-- 3. Create therapist_availability_templates table
CREATE TABLE IF NOT EXISTS therapist_availability_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id) ON DELETE CASCADE,
    day_of_week SMALLINT NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_therapist_availability_profile ON therapist_availability_templates(therapist_profile_id);
CREATE INDEX IF NOT EXISTS idx_therapist_availability_day ON therapist_availability_templates(day_of_week);

-- 4. Add Indexes to therapist_profiles
CREATE UNIQUE INDEX IF NOT EXISTS idx_therapist_profiles_reg_num ON therapist_profiles(registration_number);
CREATE INDEX IF NOT EXISTS idx_therapist_profiles_approval_status ON therapist_profiles(approval_status);
CREATE INDEX IF NOT EXISTS idx_therapist_profiles_visibility ON therapist_profiles(is_verified, is_visible_for_matching, is_accepting_new_patients);
