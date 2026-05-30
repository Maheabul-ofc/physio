-- +goose Up
-- +goose StatementBegin

CREATE TABLE roles (
    id UUID CONSTRAINT pk_roles PRIMARY KEY DEFAULT gen_random_uuid(),

    code VARCHAR(64) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,

    is_system_role BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_roles_code CHECK (
        code ~ '^[a-z][a-z0-9_]*$'
    )
);

CREATE UNIQUE INDEX uq_roles_code
ON roles(code);

CREATE TRIGGER trg_roles_set_updated_at
BEFORE UPDATE ON roles
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE permissions (
    id UUID CONSTRAINT pk_permissions PRIMARY KEY DEFAULT gen_random_uuid(),

    code VARCHAR(120) NOT NULL,
    name VARCHAR(150) NOT NULL,
    description TEXT NULL,
    module VARCHAR(64) NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_permissions_code CHECK (
        code ~ '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$'
    ),

    CONSTRAINT chk_permissions_module CHECK (
        module IS NULL OR module ~ '^[a-z][a-z0-9_]*$'
    )
);

CREATE UNIQUE INDEX uq_permissions_code
ON permissions(code);

CREATE INDEX idx_permissions_module
ON permissions(module);

CREATE TRIGGER trg_permissions_set_updated_at
BEFORE UPDATE ON permissions
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT pk_user_roles PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_role_id
ON user_roles(role_id);


CREATE TABLE role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT pk_role_permissions PRIMARY KEY (role_id, permission_id)
);

CREATE INDEX idx_role_permissions_permission_id
ON role_permissions(permission_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS role_permissions;

DROP TABLE IF EXISTS user_roles;

DROP TRIGGER IF EXISTS trg_permissions_set_updated_at ON permissions;
DROP TABLE IF EXISTS permissions;

DROP TRIGGER IF EXISTS trg_roles_set_updated_at ON roles;
DROP TABLE IF EXISTS roles;

-- +goose StatementEnd