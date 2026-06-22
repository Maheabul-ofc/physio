-- +goose Up
-- +goose StatementBegin

-- Creates file_uploads table used by the filemedia repository
-- (filemedia/repository.go inserts here after every file upload).
-- Also adds a trigger to mirror each insert into uploaded_files so that
-- the therapist repository's ValidateUploadedFileOwnership check
-- (which queries uploaded_files) can find the newly uploaded file.

CREATE TABLE IF NOT EXISTS file_uploads (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id       UUID         REFERENCES users(id),
    entity_type         VARCHAR(64)  NOT NULL,
    entity_id           UUID,
    file_category       VARCHAR(64)  NOT NULL,
    original_file_name  VARCHAR(255) NOT NULL,
    stored_file_name    VARCHAR(255) NOT NULL,
    storage_provider    VARCHAR(32)  NOT NULL DEFAULT 'local',
    bucket_name         VARCHAR(255) NOT NULL DEFAULT '',
    storage_key         TEXT         NOT NULL DEFAULT '',
    mime_type           VARCHAR(128) NOT NULL,
    file_extension      VARCHAR(16)  NOT NULL,
    size_bytes          BIGINT       NOT NULL CHECK (size_bytes > 0),
    checksum_sha256     VARCHAR(128),
    visibility          VARCHAR(32)  NOT NULL DEFAULT 'PRIVATE',
    status              VARCHAR(32)  NOT NULL DEFAULT 'ACTIVE',
    uploaded_by         UUID         NOT NULL REFERENCES users(id),
    deleted_by          UUID         REFERENCES users(id),
    replaced_by_file_id UUID         REFERENCES file_uploads(id),
    download_count      BIGINT       NOT NULL DEFAULT 0,
    last_accessed_at    TIMESTAMPTZ,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at          TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_file_uploads_owner       ON file_uploads(owner_user_id);
CREATE INDEX IF NOT EXISTS idx_file_uploads_entity      ON file_uploads(entity_type, entity_id);
CREATE INDEX IF NOT EXISTS idx_file_uploads_category    ON file_uploads(file_category);
CREATE INDEX IF NOT EXISTS idx_file_uploads_status      ON file_uploads(status);
CREATE INDEX IF NOT EXISTS idx_file_uploads_uploaded_by ON file_uploads(uploaded_by);

-- Mirror inserts from file_uploads → uploaded_files so that
-- ValidateUploadedFileOwnership (queries uploaded_files) can see the file.
CREATE OR REPLACE FUNCTION sync_file_upload_to_uploaded_files()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO uploaded_files (
        id,
        uploaded_by_user_id,
        owner_user_id,
        file_category,
        storage_provider,
        bucket_name,
        object_key,
        original_filename,
        mime_type,
        size_bytes,
        access_scope,
        status,
        created_at,
        updated_at
    ) VALUES (
        NEW.id,
        NEW.uploaded_by,
        NEW.owner_user_id,
        NEW.file_category,
        NEW.storage_provider,
        NEW.bucket_name,
        NEW.storage_key,
        NEW.original_file_name,
        NEW.mime_type,
        NEW.size_bytes,
        'private',
        'uploaded',
        NEW.created_at,
        NEW.updated_at
    )
    ON CONFLICT (id) DO NOTHING;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_sync_file_upload_to_uploaded_files
AFTER INSERT ON file_uploads
FOR EACH ROW EXECUTE FUNCTION sync_file_upload_to_uploaded_files();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_sync_file_upload_to_uploaded_files ON file_uploads;
DROP FUNCTION IF EXISTS sync_file_upload_to_uploaded_files();
DROP TABLE IF EXISTS file_uploads;

-- +goose StatementEnd