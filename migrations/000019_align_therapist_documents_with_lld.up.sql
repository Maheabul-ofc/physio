-- 000019_align_therapist_documents_with_lld.up.sql

-- 1. Update therapist_documents table
ALTER TABLE therapist_documents RENAME COLUMN therapist_id TO temp_user_id;

-- Add therapist_profile_id column
ALTER TABLE therapist_documents ADD COLUMN therapist_profile_id UUID REFERENCES therapist_profiles(id) ON DELETE CASCADE;

-- Migrate data (link therapist_id/user_id to the new profile id)
UPDATE therapist_documents d
SET therapist_profile_id = p.id
FROM therapist_profiles p
WHERE d.temp_user_id = p.user_id;

-- Make it NOT NULL after migration
ALTER TABLE therapist_documents ALTER COLUMN therapist_profile_id SET NOT NULL;

-- Remove old column
ALTER TABLE therapist_documents DROP COLUMN temp_user_id;

-- Add LLD fields
ALTER TABLE therapist_documents 
    RENAME COLUMN verified TO temp_verified;

ALTER TABLE therapist_documents 
    ADD COLUMN verification_status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    ADD COLUMN verified_at TIMESTAMPTZ,
    ADD COLUMN verified_by UUID REFERENCES users(id),
    ADD COLUMN rejection_reason TEXT,
    ADD COLUMN is_active BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN updated_at TIMESTAMPTZ DEFAULT NOW();

-- Migrate verified status to status enum
UPDATE therapist_documents SET verification_status = 'VERIFIED' WHERE temp_verified = TRUE;
ALTER TABLE therapist_documents DROP COLUMN temp_verified;
