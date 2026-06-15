-- +goose Up
-- +goose StatementBegin

-- Seed system roles used by the auth module.
-- 'code' is the canonical machine-readable identifier queried by the app (must match auth.Role* constants).
-- 'name' is a human-readable display label only.

INSERT INTO roles (code, name, description, is_system_role)
VALUES
    ('patient',      'Patient',      'End-user patient role',                    TRUE),
    ('therapist',    'Therapist',    'Therapist / practitioner role',            TRUE),
    ('admin',        'Admin',        'Platform administrator role',              TRUE),
    ('super_admin',  'Super Admin',  'Super administrator with full privileges', TRUE)
ON CONFLICT (code) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM roles WHERE code IN ('patient', 'therapist', 'admin', 'super_admin');

-- +goose StatementEnd
