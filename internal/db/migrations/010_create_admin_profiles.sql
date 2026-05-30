-- +goose Up
-- +goose StatementBegin

CREATE TABLE admin_profiles (
    id UUID CONSTRAINT pk_admin_profiles PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    full_name VARCHAR(150) NOT NULL,
    designation VARCHAR(100) NULL,
    department VARCHAR(100) NULL,

    status VARCHAR(40) NOT NULL,

    created_by_user_id UUID NULL REFERENCES users(id),

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_admin_profiles_status CHECK (
        status IN ('active', 'inactive')
    )
);

CREATE UNIQUE INDEX uq_admin_profiles_user_id
ON admin_profiles(user_id);

CREATE INDEX idx_admin_profiles_status
ON admin_profiles(status);

CREATE TRIGGER trg_admin_profiles_set_updated_at
BEFORE UPDATE ON admin_profiles
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_admin_profiles_set_updated_at ON admin_profiles;
DROP TABLE IF EXISTS admin_profiles;

-- +goose StatementEnd
