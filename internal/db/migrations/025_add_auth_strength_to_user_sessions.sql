-- +goose Up
-- +goose StatementBegin
ALTER TABLE user_sessions ADD COLUMN auth_strength VARCHAR(64) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE user_sessions DROP COLUMN auth_strength;
-- +goose StatementEnd
