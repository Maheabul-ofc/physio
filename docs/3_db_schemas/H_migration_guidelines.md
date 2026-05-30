# Database Migration Guidelines

## Project

Home Visit Physiotherapy Backend

## Migration Tool

We will use **Goose** for database migrations.

Migration files will be stored inside:

```text
db/migrations/
```

Example:

```text
db/migrations/
  001_create_users.sql
  002_create_roles_permissions.sql
  003_create_auth_runtime_tables.sql
```

---

# 1. Purpose of This Document

This document defines the rules and standards to be followed while creating database migrations for the Home Visit Physiotherapy backend.

The goal is to keep all migrations:

- Consistent
- Safe to run
- Easy to rollback during development
- Easy to understand by any developer
- Suitable for MVP and future scaling

All developers must follow this guideline before creating or modifying migration files.

---

# 2. Migration Naming Convention

Each migration file must follow this pattern:

```text
<sequence_number>_<action>_<table_or_feature>.sql
```

Examples:

```text
001_create_users.sql
002_create_roles_permissions.sql
003_create_auth_runtime_tables.sql
048_seed_roles_permissions.sql
```

Rules:

- Use 3-digit sequence numbers.
- Use lowercase file names.
- Use snake_case.
- Use clear table or feature names.
- Do not rename a migration after it has been pushed/shared.
- Do not modify an already-applied migration in shared environments.

Good examples:

```text
013_create_patient_profiles.sql
027_create_treatment_plans.sql
046_create_commission_ledger_entries.sql
```

Bad examples:

```text
create_user.sql
1_users.sql
new_table.sql
final_migration.sql
```

---

# 3. Goose Migration Format

Every migration must contain both `Up` and `Down` sections.

Standard format:

```sql
-- +goose Up
-- +goose StatementBegin

CREATE TABLE example_table (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS example_table;

-- +goose StatementEnd
```

Rules:

- Always include `-- +goose Up`.
- Always include `-- +goose Down`.
- Use `StatementBegin` and `StatementEnd` for multi-statement migrations.
- `Down` migration should reverse the `Up` migration safely.
- Drop child/dependent tables before parent tables in rollback.

---

# 4. PostgreSQL Extensions

The first migration should enable required PostgreSQL extensions.

Required extension:

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
```

This is needed for:

```sql
gen_random_uuid()
```

Recommended location:

```text
001_create_users.sql
```

Example:

```sql
-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid()
);

-- +goose StatementEnd
```

---

# 5. Primary Key Standard

All major tables must use UUID primary keys.

Standard:

```sql
id UUID PRIMARY KEY DEFAULT gen_random_uuid()
```

Do not use auto-increment integer IDs for main business tables.

Reason:

- UUIDs are safer for public APIs.
- UUIDs are better for future distributed systems.
- UUIDs avoid predictable IDs.

---

# 6. Common Timestamp Columns

Most tables should include:

```sql
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
```

Use `TIMESTAMPTZ`, not `TIMESTAMP`.

Reason:

- The app may have users/admins in different time zones.
- `TIMESTAMPTZ` stores time safely with timezone awareness.

Tables that usually need timestamps:

```text
users
patient_profiles
therapist_profiles
booking_requests
treatment_plans
treatment_sessions
therapist_recharges
commission_deductions
```

Some append-only log/history tables may not require `updated_at`, but should still have `created_at`.

Examples:

```text
audit_logs
status_history tables
payment_gateway_events
commission_ledger_entries
```

---

# 7. Soft Delete Rule

Use soft delete only where records may need to be hidden but retained.

Standard column:

```sql
deleted_at TIMESTAMPTZ NULL
```

Good candidates for soft delete:

```text
users
admin_profiles
patient_profiles
patient_locations
therapist_profiles
therapy_types
uploaded_files
user_device_tokens
```

Do not use soft delete for immutable/event/history tables.

Avoid soft delete for:

```text
audit_logs
status_history tables
session_otps
payment_gateway_events
commission_ledger_entries
booking_matching_attempts
commission_deductions
```

---

# 8. Foreign Key Rules

Use foreign keys for important relationships.

Example:

```sql
user_id UUID NOT NULL REFERENCES users(id)
```

For optional relationships:

```sql
reviewed_by_admin_id UUID NULL REFERENCES users(id)
```

Rules:

- Parent tables must be created before child tables.
- Avoid circular foreign key dependencies.
- Use `NOT NULL` when the relationship is mandatory.
- Use `NULL` only when the relationship is genuinely optional.
- Be careful with `ON DELETE CASCADE`.

Default recommendation:

```sql
REFERENCES parent_table(id)
```

Use `ON DELETE CASCADE` only for dependent child records that should not exist without the parent.

Possible cascade candidates:

```text
therapist_therapy_types -> therapist_profiles
patient_locations -> patient_profiles
session_otps -> treatment_sessions
```

Avoid cascade for financial/audit tables:

```text
commission_ledger_entries
payment_gateway_events
audit_logs
commission_deductions
```

---

# 9. Status Column Rule

Avoid PostgreSQL ENUMs for MVP.

Use `TEXT` with `CHECK` constraints.

Example:

```sql
status TEXT NOT NULL CHECK (
    status IN ('PENDING', 'ACCEPTED', 'REJECTED', 'CANCELLED')
)
```

Reason:

- MVP statuses may change frequently.
- PostgreSQL enums are harder to modify.
- Text with check constraints is easier to maintain.

For important entities, keep both:

```text
current status column in main table
status history table for timeline
```

Example:

```text
booking_requests.status
booking_request_status_history
```

---

# 10. Status History Rule

For important business entities, status changes must be recorded in history tables.

Entities that need status history:

```text
booking_requests
treatment_plans
treatment_sessions
treatment_extension_requests
therapist_profiles / therapist status
```

A status history table should usually contain:

```sql
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
entity_id UUID NOT NULL REFERENCES entity_table(id),
old_status TEXT NULL,
new_status TEXT NOT NULL,
reason TEXT NULL,
changed_by_user_id UUID NULL REFERENCES users(id),
created_at TIMESTAMPTZ NOT NULL DEFAULT now()
```

Rules:

- Do not update old status history rows.
- Insert a new row for each status change.
- Keep status history append-only.

---

# 11. Money Amount Rule

All money values must be stored in paise, not rupees.

Use:

```sql
amount_paise BIGINT NOT NULL
```

Examples:

```text
therapy_fee_paise
recharge_amount_paise
commission_amount_paise
balance_paise
```

Do not use:

```sql
amount FLOAT
amount DOUBLE PRECISION
```

Reason:

- Floating-point numbers can cause rounding issues.
- Financial values must be exact.

---

# 12. Percentage Rule

Commission percentages should be stored as basis points.

Example:

```text
15% = 1500 basis points
8% = 800 basis points
5% = 500 basis points
```

Column:

```sql
commission_bps INTEGER NOT NULL
```

Add constraint:

```sql
CHECK (commission_bps >= 0 AND commission_bps <= 10000)
```

Reason:

- Avoid floating point.
- Easier and safer calculation.
- 10000 basis points = 100%.

---

# 13. Location Rule

For patient and therapist locations, store latitude and longitude using numeric precision.

Recommended:

```sql
latitude DECIMAL(10, 7) NOT NULL,
longitude DECIMAL(10, 7) NOT NULL
```

Add constraints:

```sql
CHECK (latitude >= -90 AND latitude <= 90),
CHECK (longitude >= -180 AND longitude <= 180)
```

For MVP, this is enough.

PostGIS can be added later if advanced geo queries are needed.

---

# 14. JSONB Usage Rule

Use `JSONB` only when the structure is flexible or provider-specific.

Good use cases:

```text
payment gateway raw event payload
notification metadata
audit log metadata
file metadata
admin config metadata
```

Example:

```sql
metadata JSONB NULL
```

Avoid using `JSONB` for fields that need filtering, joining, or reporting.

Bad use cases:

```text
patient profile details
therapist profile details
booking core fields
commission slabs
session details
```

---

# 15. Indexing Rules

Add indexes for:

- Foreign keys
- Frequently searched columns
- Status columns used in admin filters
- Created date for list APIs
- Unique business identifiers

Example:

```sql
CREATE INDEX idx_patient_profiles_user_id ON patient_profiles(user_id);
CREATE INDEX idx_booking_requests_status ON booking_requests(status);
CREATE INDEX idx_booking_requests_created_at ON booking_requests(created_at);
```

For unique fields:

```sql
CREATE UNIQUE INDEX uq_users_phone_number ON users(phone_number);
```

For soft-deleted tables, prefer partial unique indexes.

Example:

```sql
CREATE UNIQUE INDEX uq_users_phone_number_active
ON users(phone_number)
WHERE deleted_at IS NULL;
```

---

# 16. Unique Constraint Rules

Use unique constraints for natural business uniqueness.

Examples:

```text
users.phone_number
roles.code
permissions.code
therapy_types.code
app_configs.config_key
patient_profiles.user_id
therapist_profiles.user_id
therapist_commission_balances.therapist_id
```

For mapping tables, use composite unique indexes.

Example:

```sql
CREATE UNIQUE INDEX uq_therapist_therapy_type
ON therapist_therapy_types(therapist_id, therapy_type_id);
```

---

# 17. Audit Columns Rule

For tables changed by admins or internal users, add:

```sql
created_by_user_id UUID NULL REFERENCES users(id),
updated_by_user_id UUID NULL REFERENCES users(id)
```

Good candidates:

```text
therapy_types
app_configs
therapist_onboarding_reviews
commission_profiles
commission_slabs
balance_adjustments
```

Do not add these columns to every table blindly.

For system-generated records, these columns may remain `NULL`.

---

# 18. Audit Logs Rule

Use `audit_logs` for important admin/system actions.

Examples:

```text
admin approves therapist
admin rejects therapist
admin changes commission profile
admin adjusts therapist balance
admin cancels booking
admin blocks therapist
```

Audit logs should be append-only.

Do not update or delete audit logs.

---

# 19. OTP Storage Rule

Never store plain OTP values in the database.

For `session_otps`, store:

```text
otp_hash
otp_type
expires_at
verified_at
attempt_count
max_attempts
status
```

Example OTP types:

```text
START
END
```

Example statuses:

```text
ACTIVE
VERIFIED
EXPIRED
FAILED
```

Rules:

- OTP must expire.
- OTP verification attempts must be limited.
- OTP should be hashed before storing.
- OTP should not be logged.

---

# 20. Ledger Rule

Commission ledger entries must be append-only.

Do not update existing ledger entries except for rare internal correction cases.

Ledger entry types may include:

```text
RECHARGE_SUCCESS
COMMISSION_DEDUCTED
ADMIN_ADJUSTMENT_CREDIT
ADMIN_ADJUSTMENT_DEBIT
REFUND
```

The balance table stores current balance.

The ledger table explains why the balance changed.

Important:

```text
therapist_commission_balances = current state
commission_ledger_entries = source of truth for movement history
```

---

# 21. Payment Gateway Event Rule

Payment gateway events should be stored separately.

For example:

```text
payment_gateway_events
```

This table should store:

```text
gateway name
gateway event id
event type
raw payload
processing status
processed_at
created_at
```

The raw payload should be stored in `JSONB`.

This helps with:

- Webhook debugging
- Duplicate webhook handling
- Payment reconciliation
- Future dispute handling

---

# 22. Idempotency Rule

For important APIs, use idempotency keys.

Examples:

```text
create booking request
start recharge
process payment webhook
mark session complete
deduct commission
```

The `idempotency_keys` table should help prevent duplicate processing.

Important fields:

```text
idempotency_key
user_id
request_hash
response_body
status
expires_at
created_at
```

---

# 23. Seed Migration Rule

Seed migrations must be idempotent.

Use:

```sql
ON CONFLICT DO NOTHING
```

or:

```sql
ON CONFLICT DO UPDATE
```

Example:

```sql
INSERT INTO roles (code, name)
VALUES ('SUPER_ADMIN', 'Super Admin')
ON CONFLICT (code) DO UPDATE
SET name = EXCLUDED.name;
```

Seed migrations should be used for:

```text
roles
permissions
default app configs
therapy types
commission profiles
commission slabs
super admin user
```

Do not insert duplicate seed data.

---

# 24. Rollback Rule

Every migration must have a valid `Down` migration.

For create table migrations:

```sql
DROP TABLE IF EXISTS table_name;
```

For seed migrations, rollback should remove only the seeded rows.

Example:

```sql
DELETE FROM roles WHERE code IN ('SUPER_ADMIN', 'ADMIN', 'PATIENT', 'THERAPIST');
```

Rules:

- Rollback child tables before parent tables.
- Rollback indexes before tables only if needed.
- Be careful when deleting seed data that may be referenced by other records.
- In production, rollback strategy should be reviewed before execution.

---

# 25. Migration Execution Commands

Run all migrations:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up
```

Check migration status:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" status
```

Rollback one migration:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" down
```

Rollback to a specific version:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" down-to 10
```

Run up to a specific version:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up-to 10
```

---

# 26. Local Testing Rule

After every migration batch, test:

```bash
goose -dir db/migrations postgres "$DATABASE_URL" up
goose -dir db/migrations postgres "$DATABASE_URL" status
goose -dir db/migrations postgres "$DATABASE_URL" down
goose -dir db/migrations postgres "$DATABASE_URL" up
```

Do not proceed to the next batch until the current batch runs cleanly.

---

# 27. Batch Implementation Rule

Do not write all migrations at once.

Implement in batches:

```text
Batch 1 - Foundation
Batch 2 - Admin, Config, Patient, Therapist
Batch 3 - Booking & Treatment
Batch 4 - Commission
Batch 5 - Seed Data
```

After every batch:

```text
1. Run migrations up
2. Run migrations down
3. Run migrations up again
4. Insert simple test data
5. Verify foreign keys and indexes
6. Review schema
```

---

# 28. Recommended Migration Order

## Batch 1 - Foundation

```text
001_create_users.sql
002_create_roles_permissions.sql
003_create_auth_runtime_tables.sql
004_create_app_configs.sql
005_create_audit_logs.sql
006_create_uploaded_files.sql
007_create_notifications.sql
008_create_background_jobs.sql
009_create_idempotency_keys.sql
```

## Batch 2 - Admin, Config, Patient, Therapist

```text
010_create_admin_profiles.sql
011_create_therapy_types.sql
012_create_therapy_type_fee_history.sql
013_create_patient_profiles.sql
014_create_patient_locations.sql
015_create_therapist_profiles.sql
016_create_therapist_therapy_types.sql
017_create_therapist_documents.sql
018_create_therapist_onboarding_reviews.sql
019_create_therapist_availability_windows.sql
020_create_therapist_status_history.sql
021_create_user_device_tokens.sql
```

## Batch 3 - Booking & Treatment

```text
022_create_booking_requests.sql
023_create_booking_matching_runs.sql
024_create_booking_matching_attempts.sql
025_create_booking_assignment_history.sql
026_create_booking_request_status_history.sql
027_create_treatment_plans.sql
028_create_treatment_plan_status_history.sql
029_create_treatment_sessions.sql
030_create_session_otps.sql
031_create_session_status_history.sql
032_create_first_session_assessments.sql
033_create_treatment_extension_requests.sql
034_create_treatment_extension_status_history.sql
035_create_treatment_pause_history.sql
036_create_session_reschedule_history.sql
037_create_treatment_cancellation_logs.sql
038_create_therapist_treatment_support_requests.sql
```

## Batch 4 - Commission

```text
039_create_commission_profiles.sql
040_create_commission_slabs.sql
041_create_therapist_commission_balances.sql
042_create_therapist_commission_profile_history.sql
043_create_therapist_recharges.sql
044_create_payment_gateway_events.sql
045_create_commission_deductions.sql
046_create_commission_ledger_entries.sql
047_create_balance_adjustments.sql
```

## Batch 5 - Seed Data

```text
048_seed_roles_permissions.sql
049_seed_default_app_configs.sql
050_seed_therapy_types.sql
051_seed_commission_profiles_and_slabs.sql
052_seed_super_admin.sql
```

---

# 29. Review Checklist Before Merging Migration

Before merging any migration, check:

```text
[ ] File name follows migration naming convention
[ ] Goose Up section exists
[ ] Goose Down section exists
[ ] Table has UUID primary key
[ ] Required timestamps are added
[ ] Foreign keys are correct
[ ] Indexes are added for foreign keys
[ ] Unique constraints are added where needed
[ ] Status fields have CHECK constraints
[ ] Money fields use BIGINT paise
[ ] Percentage fields use basis points
[ ] JSONB is used only where suitable
[ ] Soft delete is used only where needed
[ ] Seed migration is idempotent
[ ] Rollback works
[ ] Migration runs cleanly on fresh database
[ ] Migration runs cleanly after rollback
```

---

# 30. General Rules

- Do not edit old migrations after they are shared.
- Create a new migration for schema changes.
- Keep migrations small and focused.
- Do not mix unrelated changes in one migration.
- Use clear table and column names.
- Avoid abbreviations unless they are widely understood.
- Prefer explicit constraints.
- Prefer database-level data protection where possible.
- Keep financial and audit records append-only.
- Keep seed data predictable and idempotent.

---

# 31. Final Guideline

The database is one of the most important parts of this project.

For this MVP, migrations should be treated as production-quality work from day one.

A good migration should answer:

```text
What table is being created?
Why does it exist?
What does it depend on?
Can it rollback safely?
Can future developers understand it quickly?
```

If the answer is not clear, improve the migration before merging.


Next, you can create this file in your repo:

```text
docs/database/migration_guidelines.md
```

After this, the next step should be **Batch 1 migrations: `001` to `009`**, starting with `001_create_users.sql`.