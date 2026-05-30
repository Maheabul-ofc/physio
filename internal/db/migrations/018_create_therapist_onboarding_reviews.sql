-- +goose Up
-- +goose StatementBegin

CREATE TABLE therapist_onboarding_reviews (
    id UUID CONSTRAINT pk_therapist_onboarding_reviews PRIMARY KEY DEFAULT gen_random_uuid(),

    therapist_profile_id UUID NOT NULL REFERENCES therapist_profiles(id),

    review_type VARCHAR(40) NOT NULL,
    status VARCHAR(40) NOT NULL,

    submitted_at TIMESTAMPTZ NOT NULL,

    reviewed_by_user_id UUID NULL REFERENCES users(id),
    reviewed_at TIMESTAMPTZ NULL,
    review_note TEXT NULL,
    rejection_reason TEXT NULL,

    profile_snapshot JSONB NULL,
    document_snapshot JSONB NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_therapist_reviews_review_type CHECK (
        review_type IN ('initial_review', 're_review')
    ),

    CONSTRAINT chk_therapist_reviews_status CHECK (
        status IN ('pending', 'approved', 'rejected', 'resubmission_requested')
    )
);

CREATE INDEX idx_therapist_reviews_profile
ON therapist_onboarding_reviews(therapist_profile_id, created_at DESC);

CREATE INDEX idx_therapist_reviews_status
ON therapist_onboarding_reviews(status);

CREATE INDEX idx_therapist_reviews_reviewer
ON therapist_onboarding_reviews(reviewed_by_user_id);

CREATE TRIGGER trg_therapist_onboarding_reviews_set_updated_at
BEFORE UPDATE ON therapist_onboarding_reviews
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_onboarding_reviews_set_updated_at ON therapist_onboarding_reviews;
DROP TABLE IF EXISTS therapist_onboarding_reviews;

-- +goose StatementEnd
