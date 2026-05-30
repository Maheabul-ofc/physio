-- +goose Up
-- +goose StatementBegin

CREATE TABLE user_device_tokens (
    id UUID CONSTRAINT pk_user_device_tokens PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    device_id VARCHAR(150) NULL,
    platform VARCHAR(40) NOT NULL,
    push_provider VARCHAR(40) NOT NULL,
    device_token TEXT NOT NULL,

    app_version VARCHAR(50) NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_device_tokens_platform CHECK (
        platform IN ('android', 'ios', 'web')
    ),

    CONSTRAINT chk_device_tokens_push_provider CHECK (
        push_provider IN ('fcm', 'apns')
    )
);

CREATE INDEX idx_device_tokens_user
ON user_device_tokens(user_id, is_active);

CREATE INDEX idx_device_tokens_platform
ON user_device_tokens(platform);

CREATE INDEX idx_device_tokens_last_seen
ON user_device_tokens(last_seen_at DESC);

CREATE TRIGGER trg_user_device_tokens_set_updated_at
BEFORE UPDATE ON user_device_tokens
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_user_device_tokens_set_updated_at ON user_device_tokens;
DROP TABLE IF EXISTS user_device_tokens;

-- +goose StatementEnd
