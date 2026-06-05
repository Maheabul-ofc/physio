-- 000021_create_uploaded_files_and_attachments.down.sql

-- Remove columns added to therapist_documents
ALTER TABLE therapist_documents
    DROP COLUMN IF EXISTS uploaded_file_id,
    DROP COLUMN IF EXISTS document_number,
    DROP COLUMN IF EXISTS issuing_authority,
    DROP COLUMN IF EXISTS issued_date,
    DROP COLUMN IF EXISTS expiry_date;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS file_attachments;
DROP TABLE IF EXISTS uploaded_files;
