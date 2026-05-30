-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_documents (
    id UUID CONSTRAINT pk_therapist_documents PRIMARY KEY DEFAULT gen_random_uuid(),

    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),
    uploaded_file_id UUID NOT NULL REFERENCES uploaded_files(id),

    document_type VARCHAR(80) NOT NULL,
    document_number VARCHAR(150) NULL,
    issuing_authority VARCHAR(150) NULL,
    issued_date DATE NULL,
    expiry_date DATE NULL,

    status VARCHAR(40) NOT NULL,

    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapist_documents_type CHECK (
        document_type IN (
            'government_id',
            'qualification_certificate',
            'professional_registration_certificate',
            'profile_photo',
            'experience_certificate',
            'specialization_certificate',
            'other'
        )
    ),

    CONSTRAINT chk_therapist_documents_status CHECK (
        status IN ('submitted', 'replaced', 'removed')
    )
);

CREATE INDEX idx_therapist_documents_profile
ON therapist_documents(therapist_profile_id);

CREATE INDEX idx_therapist_documents_type
ON therapist_documents(document_type);

CREATE INDEX idx_therapist_documents_status
ON therapist_documents(status);

CREATE TRIGGER trg_therapist_documents_set_updated_at
BEFORE UPDATE ON therapist_documents
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_documents_set_updated_at ON therapist_documents;
DROP TABLE IF EXISTS therapist_documents;

-- +goose StatementEnd
