-- +goose Up
-- +goose StatementBegin

CREATE TABLE app_configs (
    id UUID CONSTRAINT pk_app_configs PRIMARY KEY DEFAULT gen_random_uuid(),

    config_key VARCHAR(120) NOT NULL,
    config_value JSONB NOT NULL,
    value_type VARCHAR(32) NOT NULL,
    category VARCHAR(64) NOT NULL,

    description TEXT NULL,

    is_sensitive BOOLEAN NOT NULL DEFAULT FALSE,
    is_editable BOOLEAN NOT NULL DEFAULT TRUE,

    updated_by_user_id UUID NULL REFERENCES users(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_app_configs_value_type CHECK (
        value_type IN ('string', 'number', 'boolean', 'json')
    ),

    CONSTRAINT chk_app_configs_category CHECK (
        category ~ '^[a-z][a-z0-9_]*$'
    )
);

CREATE UNIQUE INDEX uq_app_configs_key
ON app_configs(config_key);

CREATE INDEX idx_app_configs_category
ON app_configs(category);

CREATE TRIGGER trg_app_configs_set_updated_at
BEFORE UPDATE ON app_configs
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_app_configs_set_updated_at ON app_configs;
DROP TABLE IF EXISTS app_configs;

-- +goose StatementEnd
