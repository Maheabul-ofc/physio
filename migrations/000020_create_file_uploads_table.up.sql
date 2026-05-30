-- 000020_create_file_uploads_table.up.sql

CREATE TABLE file_uploads (
    id UUID PRIMARY KEY,
    owner_user_id UUID NOT NULL REFERENCES users(id),
    entity_type VARCHAR(64) NOT NULL,
    entity_id UUID NULL,
    file_category VARCHAR(64) NOT NULL,
    original_file_name VARCHAR(255) NOT NULL,
    stored_file_name VARCHAR(255) NOT NULL,
    storage_provider VARCHAR(32) NOT NULL DEFAULT 'S3',
    bucket_name VARCHAR(255) NOT NULL,
    storage_key TEXT NOT NULL UNIQUE,
    mime_type VARCHAR(128) NOT NULL,
    file_extension VARCHAR(16) NOT NULL,
    size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
    checksum_sha256 VARCHAR(128) NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'ACTIVE',
    uploaded_by UUID NOT NULL REFERENCES users(id),
    deleted_by UUID NULL REFERENCES users(id),
    replaced_by_file_id UUID NULL REFERENCES file_uploads(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX idx_file_uploads_owner_user_id ON file_uploads(owner_user_id);
CREATE INDEX idx_file_uploads_entity ON file_uploads(entity_type, entity_id);
CREATE INDEX idx_file_uploads_category ON file_uploads(file_category);
CREATE INDEX idx_file_uploads_status ON file_uploads(status);
