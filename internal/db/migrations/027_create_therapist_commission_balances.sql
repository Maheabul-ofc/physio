-- +goose Up
-- +goose StatementBegin

-- C-1 Fix: Create the therapist_commission_balances table that AdminApproveByProfileID
-- requires. Without this migration, every therapist approval returns 500 because the
-- INSERT INTO therapist_commission_balances in repository.go references a non-existent table.
-- See: docs/bug_reports/BUG-001-missing-commission-balances-migration.md

CREATE TABLE therapist_commission_balances (
    id                   UUID        CONSTRAINT pk_therapist_commission_balances PRIMARY KEY DEFAULT gen_random_uuid(),
    therapist_profile_id UUID        NOT NULL REFERENCES therapist_profiles(id) ON DELETE CASCADE,
    balance              NUMERIC(12, 2) NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_therapist_commission_balances_profile UNIQUE (therapist_profile_id),
    CONSTRAINT chk_therapist_commission_balances_balance CHECK (balance >= 0)
);

CREATE INDEX idx_therapist_commission_balances_profile
ON therapist_commission_balances(therapist_profile_id);

CREATE TRIGGER trg_therapist_commission_balances_set_updated_at
BEFORE UPDATE ON therapist_commission_balances
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_therapist_commission_balances_set_updated_at ON therapist_commission_balances;
DROP TABLE IF EXISTS therapist_commission_balances;

-- +goose StatementEnd
