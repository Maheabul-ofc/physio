-- +goose Up
-- +goose StatementBegin
ALTER TABLE otp_attempts ADD COLUMN device_id VARCHAR(128) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE otp_attempts DROP COLUMN device_id;
-- +goose StatementEnd
