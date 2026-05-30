-- +goose Up
-- +goose StatementBegin

CREATE TABLE uploaded_files (
    id UUID CONSTRAINT pk_uploaded_files PRIMARY KEY DEFAULT gen_random_uuid(),

    uploaded_by_user_id UUID NULL REFERENCES users(id),
    owner_user_id UUID NULL REFERENCES users(id),

    file_category VARCHAR(80) NOT NULL,
    storage_provider VARCHAR(32) NOT NULL,
    bucket_name VARCHAR(150) NOT NULL,
    object_key TEXT NOT NULL,

    original_filename VARCHAR(255) NOT NULL,
    mime_type VARCHAR(120) NOT NULL,
    size_bytes BIGINT NOT NULL,
    checksum VARCHAR(128) NULL,

    access_scope VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,

    metadata JSONB NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_uploaded_files_access_scope CHECK (
        access_scope IN ('private', 'admin_only', 'public')
    ),

    CONSTRAINT chk_uploaded_files_status CHECK (
        status IN ('uploaded', 'verified', 'rejected', 'deleted')
    ),

    CONSTRAINT chk_uploaded_files_size CHECK (
        size_bytes > 0
    )
);

CREATE INDEX idx_uploaded_files_uploaded_by
ON uploaded_files(uploaded_by_user_id, created_at DESC);

CREATE INDEX idx_uploaded_files_owner
ON uploaded_files(owner_user_id, created_at DESC);

CREATE INDEX idx_uploaded_files_category
ON uploaded_files(file_category);

CREATE INDEX idx_uploaded_files_status
ON uploaded_files(status);

CREATE TRIGGER trg_uploaded_files_set_updated_at
BEFORE UPDATE ON uploaded_files
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE file_attachments (
    id UUID CONSTRAINT pk_file_attachments PRIMARY KEY DEFAULT gen_random_uuid(),

    file_id UUID NOT NULL REFERENCES uploaded_files(id),

    subject_type VARCHAR(80) NOT NULL,
    subject_id UUID NOT NULL,
    attachment_type VARCHAR(80) NOT NULL,

    created_by_user_id UUID NULL REFERENCES users(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_file_attachments_subject
ON file_attachments(subject_type, subject_id);

CREATE INDEX idx_file_attachments_file_id
ON file_attachments(file_id);

CREATE INDEX idx_file_attachments_type
ON file_attachments(attachment_type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS file_attachments;

DROP TRIGGER IF EXISTS trg_uploaded_files_set_updated_at ON uploaded_files;
DROP TABLE IF EXISTS uploaded_files;

-- +goose StatementEnd
