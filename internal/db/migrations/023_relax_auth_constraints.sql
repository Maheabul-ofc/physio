-- +goose Up
-- +goose StatementBegin
ALTER TABLE otp_attempts DROP CONSTRAINT chk_otp_attempts_status;
ALTER TABLE otp_attempts ADD CONSTRAINT chk_otp_attempts_status CHECK (
    LOWER(status) IN ('sent', 'verified', 'failed', 'expired')
);

ALTER TABLE otp_attempts DROP CONSTRAINT chk_otp_attempts_purpose;
ALTER TABLE otp_attempts ADD CONSTRAINT chk_otp_attempts_purpose CHECK (
    LOWER(purpose) ~ '^[a-z][a-z0-9_]*$'
);

ALTER TABLE auth_challenges DROP CONSTRAINT chk_auth_challenges_status;
ALTER TABLE auth_challenges ADD CONSTRAINT chk_auth_challenges_status CHECK (
    LOWER(status) IN ('pending', 'otp_sent', 'completed', 'expired', 'failed')
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE auth_challenges DROP CONSTRAINT chk_auth_challenges_status;
ALTER TABLE auth_challenges ADD CONSTRAINT chk_auth_challenges_status CHECK (
    status IN ('pending', 'otp_sent', 'completed', 'expired', 'failed')
);

ALTER TABLE otp_attempts DROP CONSTRAINT chk_otp_attempts_purpose;
ALTER TABLE otp_attempts ADD CONSTRAINT chk_otp_attempts_purpose CHECK (
    purpose ~ '^[a-z][a-z0-9_]*$'
);

ALTER TABLE otp_attempts DROP CONSTRAINT chk_otp_attempts_status;
ALTER TABLE otp_attempts ADD CONSTRAINT chk_otp_attempts_status CHECK (
    status IN ('sent', 'verified', 'failed', 'expired')
);
-- +goose StatementEnd
