-- 000021_create_uploaded_files_and_attachments.up.sql
-- Creates the uploaded_files and file_attachments foundation tables per the
-- system foundation schema design. Also adds uploaded_file_id to therapist_documents.

-- ─── uploaded_files ───────────────────────────────────────────────────────────
-- Stores metadata for files uploaded to object storage (S3/MinIO).
-- The actual file bytes live in storage; this table holds only the reference.

CREATE TABLE IF NOT EXISTS uploaded_files (
    id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    uploaded_by_user_id  UUID         REFERENCES users(id),
    owner_user_id        UUID         REFERENCES users(id),
    file_category        VARCHAR(80)  NOT NULL,
    storage_provider     VARCHAR(32)  NOT NULL DEFAULT 's3',
    bucket_name          VARCHAR(150) NOT NULL,
    object_key           TEXT         NOT NULL,
    original_filename    VARCHAR(255) NOT NULL,
    mime_type            VARCHAR(120) NOT NULL,
    size_bytes           BIGINT       NOT NULL CHECK (size_bytes > 0),
    checksum             VARCHAR(128),
    access_scope         VARCHAR(32)  NOT NULL DEFAULT 'private',
    status               VARCHAR(32)  NOT NULL DEFAULT 'uploaded',
    metadata             JSONB,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_uploaded_files_uploaded_by   ON uploaded_files(uploaded_by_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_uploaded_files_owner         ON uploaded_files(owner_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_uploaded_files_category      ON uploaded_files(file_category);
CREATE INDEX IF NOT EXISTS idx_uploaded_files_status        ON uploaded_files(status);

-- ─── file_attachments ─────────────────────────────────────────────────────────
-- Generic mapping table: attach an uploaded_file to any business entity.
-- Examples:
--   subject_type='therapist_profile', attachment_type='government_id'
--   subject_type='therapist_profile', attachment_type='qualification_certificate'

CREATE TABLE IF NOT EXISTS file_attachments (
    id                   UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id              UUID         NOT NULL REFERENCES uploaded_files(id),
    subject_type         VARCHAR(80)  NOT NULL,
    subject_id           UUID         NOT NULL,
    attachment_type      VARCHAR(80)  NOT NULL,
    created_by_user_id   UUID         REFERENCES users(id),
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_file_attachments_subject  ON file_attachments(subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_file_attachments_file_id  ON file_attachments(file_id);
CREATE INDEX IF NOT EXISTS idx_file_attachments_type     ON file_attachments(attachment_type);

-- ─── therapist_documents: add uploaded_file_id column ─────────────────────────
-- Link therapist_documents to the new uploaded_files table.
-- Nullable initially to not break existing rows.

ALTER TABLE therapist_documents
    ADD COLUMN IF NOT EXISTS uploaded_file_id UUID REFERENCES uploaded_files(id),
    ADD COLUMN IF NOT EXISTS document_number   VARCHAR(100),
    ADD COLUMN IF NOT EXISTS issuing_authority VARCHAR(200),
    ADD COLUMN IF NOT EXISTS issued_date       DATE,
    ADD COLUMN IF NOT EXISTS expiry_date       DATE;

-- Set status column default to 'submitted' if not already set
ALTER TABLE therapist_documents
    ALTER COLUMN verification_status SET DEFAULT 'submitted';
