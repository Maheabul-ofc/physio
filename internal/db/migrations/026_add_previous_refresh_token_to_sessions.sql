-- +goose Up
ALTER TABLE user_sessions ADD COLUMN previous_refresh_token_hash VARCHAR(255);

-- +goose Down
ALTER TABLE user_sessions DROP COLUMN previous_refresh_token_hash;
