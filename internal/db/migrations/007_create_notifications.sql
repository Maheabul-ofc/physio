-- +goose Up
-- +goose StatementBegin

CREATE TABLE notifications (
    id UUID CONSTRAINT pk_notifications PRIMARY KEY DEFAULT gen_random_uuid(),

    recipient_user_id UUID NULL REFERENCES users(id),
    recipient_role_code VARCHAR(64) NULL,

    notification_type VARCHAR(100) NOT NULL,
    channel VARCHAR(32) NOT NULL,

    title VARCHAR(200) NOT NULL,
    body TEXT NULL,
    data JSONB NULL,

    priority VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL,

    read_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_notifications_channel CHECK (
        channel IN ('in_app', 'push', 'dashboard')
    ),

    CONSTRAINT chk_notifications_priority CHECK (
        priority IN ('low', 'normal', 'high')
    ),

    CONSTRAINT chk_notifications_status CHECK (
        status IN ('created', 'sent', 'read', 'failed')
    )
);

CREATE INDEX idx_notifications_recipient
ON notifications(recipient_user_id, created_at DESC);

CREATE INDEX idx_notifications_role
ON notifications(recipient_role_code, created_at DESC);

CREATE INDEX idx_notifications_status
ON notifications(status);

CREATE INDEX idx_notifications_type
ON notifications(notification_type);

CREATE TRIGGER trg_notifications_set_updated_at
BEFORE UPDATE ON notifications
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE notification_delivery_attempts (
    id UUID CONSTRAINT pk_notification_delivery_attempts PRIMARY KEY DEFAULT gen_random_uuid(),

    notification_id UUID NOT NULL REFERENCES notifications(id),

    channel VARCHAR(32) NOT NULL,
    provider VARCHAR(64) NULL,
    provider_message_id VARCHAR(150) NULL,

    status VARCHAR(32) NOT NULL,
    attempt_count INTEGER NOT NULL DEFAULT 0,
    last_attempt_at TIMESTAMPTZ NULL,

    error_message TEXT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_notification_delivery_channel CHECK (
        channel IN ('push', 'in_app', 'dashboard')
    ),

    CONSTRAINT chk_notification_delivery_status CHECK (
        status IN ('pending', 'sent', 'failed')
    )
);

CREATE INDEX idx_notification_delivery_notification
ON notification_delivery_attempts(notification_id);

CREATE INDEX idx_notification_delivery_status
ON notification_delivery_attempts(status, created_at DESC);

CREATE TRIGGER trg_notification_delivery_set_updated_at
BEFORE UPDATE ON notification_delivery_attempts
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_notification_delivery_set_updated_at ON notification_delivery_attempts;
DROP TABLE IF EXISTS notification_delivery_attempts;

DROP TRIGGER IF EXISTS trg_notifications_set_updated_at ON notifications;
DROP TABLE IF EXISTS notifications;

-- +goose StatementEnd
