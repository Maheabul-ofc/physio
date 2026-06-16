-- +goose Up
-- +goose StatementBegin
ALTER TABLE otp_attempts  ADD COLUMN IF NOT EXISTS device_id                   VARCHAR(128) NULL;
ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS auth_strength               VARCHAR(64)  NULL;
ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS previous_refresh_token_hash VARCHAR(255) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE otp_attempts  DROP COLUMN IF EXISTS device_id;
ALTER TABLE user_sessions DROP COLUMN IF EXISTS auth_strength;
ALTER TABLE user_sessions DROP COLUMN IF EXISTS previous_refresh_token_hash;
-- +goose StatementEnd
