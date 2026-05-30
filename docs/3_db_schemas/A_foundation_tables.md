# Part A - Foundation Tables

## 1. Foundation Table Groups

For this project, foundation tables should be divided into these groups:

| Group | Tables |
|---|---|
| Identity & Access | `users`, `roles`, `permissions`, `user_roles`, `role_permissions` |
| Auth Runtime | `password_credentials`, `otp_attempts`, `auth_challenges`, `user_sessions` |
| System Foundation | `app_configs`, `audit_logs`, `uploaded_files`, `file_attachments` |
| Notification Foundation | `notifications`, `notification_delivery_attempts` |
| Worker / Reliability | `background_jobs`, `idempotency_keys` |

Some auth tables may already be designed. We can reuse them instead of redesigning from scratch.

---

# 2. General DB Rules

Use these rules across all tables:

```text
Database: PostgreSQL
Primary key: UUID
Timestamp type: timestamptz
Naming: snake_case
Enum style: varchar + Go constants, not PostgreSQL enum for MVP
Delete strategy: avoid hard delete for important business records
```

Common columns for most mutable tables:

```text
id uuid primary key
created_at timestamptz not null default now()
updated_at timestamptz not null default now()
```

For audit-heavy records, prefer:

```text
created_by_user_id uuid nullable
updated_by_user_id uuid nullable
```

But do not add these everywhere blindly. Use only where useful.

---

# 3. Identity & Access Tables

## 3.1 `users`

### Purpose

Root identity table for all actors:

- Patient
- Therapist
- Admin
- Super Admin

This table should only contain **common identity/account fields**, not patient profile or therapist profile details.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `phone_country_code` | varchar(8) | No | Example: `+91` |
| `phone_number` | varchar(20) | No | Local phone number |
| `phone_e164` | varchar(24) | No | Canonical phone, unique |
| `email` | varchar(150) | Yes | Required mainly for admin login |
| `primary_role` | varchar(32) | No | `patient`, `therapist`, `admin`, `super_admin` |
| `is_active` | boolean | No | Account-level active/inactive |
| `is_phone_verified` | boolean | No | True after OTP verification |
| `is_email_verified` | boolean | No | Useful for admin accounts |
| `last_login_at` | timestamptz | Yes | Last successful login |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_users` | `id` | Primary key |
| `uq_users_phone_e164` | `phone_e164` | Unique |
| `uq_users_email_lower` | `lower(email)` | Unique partial where email is not null |
| `idx_users_primary_role` | `primary_role` | Index |
| `idx_users_is_active` | `is_active` | Index |

### Notes

`primary_role` is only for quick routing/display. Actual authorization should come from RBAC tables.

---

## 3.2 `roles`

### Purpose

Master list of roles.

### Initial Roles

```text
patient
therapist
admin
super_admin
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `code` | varchar(64) | No | Unique role code |
| `name` | varchar(100) | No | Display name |
| `description` | text | Yes | Role description |
| `is_system_role` | boolean | No | True for seeded roles |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_roles` | `id` | Primary key |
| `uq_roles_code` | `code` | Unique |

---

## 3.3 `permissions`

### Purpose

Master list of backend permissions.

For MVP, permissions should be seeded through migrations. No permission management UI is required.

### Example Permission Codes

```text
account.read.own
account.update.own
session.read.own
therapist.review
therapist.approve
therapist.reject
booking.read.all
booking.assign
treatment.cancel
commission.adjust
config.update
audit.read
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `code` | varchar(120) | No | Unique permission code |
| `name` | varchar(150) | No | Display name |
| `description` | text | Yes | Permission meaning |
| `module` | varchar(64) | Yes | Example: `booking`, `session`, `admin` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_permissions` | `id` | Primary key |
| `uq_permissions_code` | `code` | Unique |
| `idx_permissions_module` | `module` | Index |

---

## 3.4 `user_roles`

### Purpose

Maps users to roles.

A user may technically have multiple roles, but for MVP most users will have one main role.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `user_id` | uuid | No | FK to `users.id` |
| `role_id` | uuid | No | FK to `roles.id` |
| `created_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_user_roles` | `user_id`, `role_id` | Composite primary key |
| `idx_user_roles_role_id` | `role_id` | Index |

---

## 3.5 `role_permissions`

### Purpose

Maps roles to permissions.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `role_id` | uuid | No | FK to `roles.id` |
| `permission_id` | uuid | No | FK to `permissions.id` |
| `created_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_role_permissions` | `role_id`, `permission_id` | Composite primary key |
| `idx_role_permissions_permission_id` | `permission_id` | Index |

---

# 4. Auth Runtime Tables

These are mostly from the already-designed Auth module. Keep them as foundation because every app surface depends on them.

---

## 4.1 `password_credentials`

### Purpose

Stores password credentials for admin and super admin users.

Patients and therapists do not use password login.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id`, unique |
| `password_hash` | text | No | Hashed password only |
| `password_changed_at` | timestamptz | No | Default now |
| `password_reset_required` | boolean | No | Default false |
| `failed_attempt_count` | integer | No | Default 0 |
| `locked_until` | timestamptz | Yes | Temporary lock |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_password_credentials` | `id` | Primary key |
| `uq_password_credentials_user_id` | `user_id` | Unique |

---

## 4.2 `otp_attempts`

### Purpose

Tracks OTP send and verify attempts for patients, therapists, and admin second-factor verification.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | Yes | FK to `users.id`, nullable before user creation |
| `phone_e164` | varchar(24) | No | Phone where OTP was sent |
| `purpose` | varchar(64) | No | `login`, `admin_2fa`, etc. |
| `provider` | varchar(64) | No | `msg91` |
| `provider_request_id` | varchar(150) | Yes | Vendor reference |
| `otp_hash` | text | Yes | Store hash if OTP is verified internally |
| `status` | varchar(32) | No | `sent`, `verified`, `failed`, `expired` |
| `send_attempt_count` | integer | No | Default 1 |
| `verify_attempt_count` | integer | No | Default 0 |
| `expires_at` | timestamptz | No | OTP expiry |
| `verified_at` | timestamptz | Yes | Verification time |
| `ip_address` | inet | Yes | Request IP |
| `user_agent` | text | Yes | Device/browser |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_otp_attempts_phone_created` | `phone_e164`, `created_at desc` |
| `idx_otp_attempts_user_created` | `user_id`, `created_at desc` |
| `idx_otp_attempts_status` | `status` |
| `idx_otp_attempts_expires_at` | `expires_at` |

---

## 4.3 `auth_challenges`

### Purpose

Tracks multi-step auth flows, mainly admin login:

```text
password verified → OTP sent → OTP verified → completed
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id` |
| `challenge_type` | varchar(64) | No | Example: `admin_login_2fa` |
| `status` | varchar(32) | No | Current challenge status |
| `otp_attempt_id` | uuid | Yes | FK to `otp_attempts.id` |
| `ip_address` | inet | Yes | Request IP |
| `device_id` | varchar(128) | Yes | App/browser device ID |
| `user_agent` | text | Yes | User agent |
| `expires_at` | timestamptz | No | Challenge expiry |
| `completed_at` | timestamptz | Yes | Completion time |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_auth_challenges_user_created` | `user_id`, `created_at desc` |
| `idx_auth_challenges_status` | `status` |
| `idx_auth_challenges_expires_at` | `expires_at` |

---

## 4.4 `user_sessions`

### Purpose

Stores refresh-token-backed login sessions/devices.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id` |
| `refresh_token_hash` | text | No | Never expose in API |
| `platform` | varchar(32) | Yes | `android`, `ios`, `web` |
| `device_id` | varchar(128) | Yes | Device identifier |
| `device_name` | varchar(150) | Yes | Display name |
| `ip_address` | inet | Yes | Last known IP |
| `user_agent` | text | Yes | User agent |
| `expires_at` | timestamptz | No | Refresh token/session expiry |
| `last_used_at` | timestamptz | Yes | Updated on refresh |
| `revoked_at` | timestamptz | Yes | Set on logout/revoke |
| `revoked_reason` | varchar(120) | Yes | Logout, logout all, admin revoke |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_user_sessions_user_id` | `user_id`, `created_at desc` |
| `idx_user_sessions_expires_at` | `expires_at` |
| `idx_user_sessions_revoked_at` | `revoked_at` |

---

# 5. System Foundation Tables

## 5.1 `app_configs`

### Purpose

Stores global configurable values.

Examples:

```text
therapist_alert_timeout_seconds = 20
standard_session_duration_minutes = 60
otp_visible_before_session_minutes = 30
minimum_recharge_amount = 500
low_balance_warning_threshold = 200
minimum_active_balance_threshold = 100
negative_balance_limit = -500
extension_request_expiry_hours = 12
max_pause_days = 7
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `config_key` | varchar(120) | No | Unique key |
| `config_value` | jsonb | No | Value as JSON |
| `value_type` | varchar(32) | No | `string`, `number`, `boolean`, `json` |
| `category` | varchar(64) | No | `matching`, `payment`, `session`, etc. |
| `description` | text | Yes | Meaning of config |
| `is_sensitive` | boolean | No | Default false |
| `is_editable` | boolean | No | Default true |
| `updated_by_user_id` | uuid | Yes | FK to `users.id` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_app_configs` | `id` | Primary key |
| `uq_app_configs_key` | `config_key` | Unique |
| `idx_app_configs_category` | `category` | Index |

### Note

Every config update by Super Admin should also create an `audit_logs` entry.

---

## 5.2 `audit_logs`

### Purpose

Immutable log for sensitive admin/system actions.

This is very important for:

- Balance adjustment
- Therapist approval/rejection
- Therapist suspension
- Session override
- Treatment reassignment
- Config changes
- Commission profile changes

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `actor_user_id` | uuid | Yes | FK to `users.id`; null for system |
| `actor_role_code` | varchar(64) | Yes | Role at time of action |
| `action_code` | varchar(120) | No | Example: `therapist.approve` |
| `action_summary` | text | No | Human-readable summary |
| `subject_type` | varchar(80) | No | Example: `therapist_profile`, `session` |
| `subject_id` | uuid | Yes | ID of affected entity |
| `reason` | text | Yes | Mandatory for sensitive admin actions |
| `old_values` | jsonb | Yes | Previous values |
| `new_values` | jsonb | Yes | New values |
| `metadata` | jsonb | Yes | Extra context |
| `ip_address` | inet | Yes | Actor IP |
| `user_agent` | text | Yes | Actor user agent |
| `created_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_audit_logs_actor` | `actor_user_id`, `created_at desc` |
| `idx_audit_logs_subject` | `subject_type`, `subject_id` |
| `idx_audit_logs_action` | `action_code`, `created_at desc` |
| `idx_audit_logs_created_at` | `created_at desc` |

### Important Rule

Do not update or delete audit log rows from application code.

---

## 5.3 `uploaded_files`

### Purpose

Stores metadata for files uploaded to object storage.

Used later for:

- Therapist profile photo
- Therapist documents
- First-session assessment attachments
- Optional medical/supporting documents

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `uploaded_by_user_id` | uuid | Yes | FK to `users.id` |
| `owner_user_id` | uuid | Yes | User who owns the file |
| `file_category` | varchar(80) | No | `profile_photo`, `therapist_document`, etc. |
| `storage_provider` | varchar(32) | No | `s3`, `minio`, etc. |
| `bucket_name` | varchar(150) | No | Storage bucket |
| `object_key` | text | No | Storage path/key |
| `original_filename` | varchar(255) | No | Original file name |
| `mime_type` | varchar(120) | No | File MIME type |
| `size_bytes` | bigint | No | File size |
| `checksum` | varchar(128) | Yes | Optional checksum |
| `access_scope` | varchar(32) | No | `private`, `admin_only`, etc. |
| `status` | varchar(32) | No | `uploaded`, `verified`, `rejected`, `deleted` |
| `metadata` | jsonb | Yes | Extra file details |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_uploaded_files_uploaded_by` | `uploaded_by_user_id`, `created_at desc` |
| `idx_uploaded_files_owner` | `owner_user_id`, `created_at desc` |
| `idx_uploaded_files_category` | `file_category` |
| `idx_uploaded_files_status` | `status` |

### Note

The actual file is stored in S3/MinIO/object storage. Database stores only metadata and reference.

---

## 5.4 `file_attachments`

### Purpose

Generic mapping table to attach uploaded files to any business entity.

Example:

- Attach file to therapist profile
- Attach file to first-session assessment
- Attach file to admin review record

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `file_id` | uuid | No | FK to `uploaded_files.id` |
| `subject_type` | varchar(80) | No | Example: `therapist_profile`, `first_session_assessment` |
| `subject_id` | uuid | No | ID of related entity |
| `attachment_type` | varchar(80) | No | Example: `government_id`, `qualification_certificate` |
| `created_by_user_id` | uuid | Yes | FK to `users.id` |
| `created_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_file_attachments_subject` | `subject_type`, `subject_id` |
| `idx_file_attachments_file_id` | `file_id` |
| `idx_file_attachments_type` | `attachment_type` |

---

# 6. Notification Foundation Tables

## 6.1 `notifications`

### Purpose

Stores in-app notifications and admin dashboard indicators.

This table does not guarantee push delivery. It represents the notification event/inbox item.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `recipient_user_id` | uuid | Yes | FK to `users.id`; nullable for role/dashboard alerts |
| `recipient_role_code` | varchar(64) | Yes | Example: `admin`, `super_admin` |
| `notification_type` | varchar(100) | No | Example: `booking_assigned` |
| `channel` | varchar(32) | No | `in_app`, `push`, `dashboard` |
| `title` | varchar(200) | No | Notification title |
| `body` | text | Yes | Notification body |
| `data` | jsonb | Yes | Deep link / entity IDs |
| `priority` | varchar(32) | No | `low`, `normal`, `high` |
| `status` | varchar(32) | No | `created`, `sent`, `read`, `failed` |
| `read_at` | timestamptz | Yes | Read timestamp |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_notifications_recipient` | `recipient_user_id`, `created_at desc` |
| `idx_notifications_role` | `recipient_role_code`, `created_at desc` |
| `idx_notifications_status` | `status` |
| `idx_notifications_type` | `notification_type` |

### Notes

For MVP:

- Patient and therapist notifications use `recipient_user_id`.
- Admin dashboard indicators may use `recipient_role_code = admin` or `super_admin`.

---

## 6.2 `notification_delivery_attempts`

### Purpose

Tracks push notification delivery attempts.

Useful for debugging failed push notifications.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `notification_id` | uuid | No | FK to `notifications.id` |
| `channel` | varchar(32) | No | `push`, `in_app`, `dashboard` |
| `provider` | varchar(64) | Yes | Example: `fcm` |
| `provider_message_id` | varchar(150) | Yes | External provider ID |
| `status` | varchar(32) | No | `pending`, `sent`, `failed` |
| `attempt_count` | integer | No | Default 0 |
| `last_attempt_at` | timestamptz | Yes | Last attempt |
| `error_message` | text | Yes | Failure reason |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_notification_delivery_notification` | `notification_id` |
| `idx_notification_delivery_status` | `status`, `created_at desc` |

---

# 7. Worker / Reliability Tables

## 7.1 `background_jobs`

### Purpose

Simple Postgres-backed job table for MVP background tasks.

Used for:

- Matching workflow trigger
- Therapist request timeout handling
- Notification sending
- Session not-fulfilled checks
- Pause expiry auto-cancel
- Payment reconciliation support

This avoids requiring a complex queue system on day one.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `job_type` | varchar(100) | No | Example: `booking_matching`, `send_notification` |
| `payload` | jsonb | No | Job input data |
| `status` | varchar(32) | No | `pending`, `running`, `completed`, `failed`, `cancelled` |
| `priority` | integer | No | Default 100 |
| `attempt_count` | integer | No | Default 0 |
| `max_attempts` | integer | No | Default 3 |
| `run_after` | timestamptz | No | When job can run |
| `locked_at` | timestamptz | Yes | Worker lock time |
| `locked_by` | varchar(100) | Yes | Worker identifier |
| `last_error` | text | Yes | Last failure |
| `completed_at` | timestamptz | Yes | Completion time |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Indexes

| Name | Columns |
|---|---|
| `idx_background_jobs_pickup` | `status`, `run_after`, `priority` |
| `idx_background_jobs_type` | `job_type`, `created_at desc` |
| `idx_background_jobs_locked` | `locked_at` |

### Note

Later, this can be replaced with Redis Queue, RabbitMQ, Kafka, etc. But for MVP, this is enough.

---

## 7.2 `idempotency_keys`

### Purpose

Prevents duplicate processing for sensitive APIs.

Useful for:

- Recharge creation
- Razorpay webhook processing
- Session completion
- Commission deduction
- Manual balance adjustment

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `idempotency_key` | varchar(150) | No | Client/server-provided key |
| `scope` | varchar(100) | No | Example: `session_complete`, `recharge_webhook` |
| `request_hash` | varchar(128) | Yes | Hash of request body |
| `status` | varchar(32) | No | `processing`, `completed`, `failed` |
| `response_code` | integer | Yes | Stored response code |
| `response_body` | jsonb | Yes | Stored response |
| `locked_until` | timestamptz | Yes | Prevent concurrent processing |
| `created_by_user_id` | uuid | Yes | FK to `users.id` |
| `expires_at` | timestamptz | No | Cleanup after expiry |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `uq_idempotency_scope_key` | `scope`, `idempotency_key` | Unique |
| `idx_idempotency_expires_at` | `expires_at` | Index |

---

# 8. Recommended Migration Order

Use this order when creating Goose migrations:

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
010_seed_roles_permissions.sql
011_seed_default_app_configs.sql
```

This order works because most tables depend on `users`.

---

# 9. Initial Seed Data

## 9.1 Roles

Seed these roles:

```text
patient
therapist
admin
super_admin
```

## 9.2 Default Configs

Seed these configs:

| Config Key | Default |
|---|---:|
| `therapist_alert_timeout_seconds` | `20` |
| `matching_retry_rounds` | `2` |
| `matching_radius_km_list` | `[5, 6, 7]` |
| `standard_session_duration_minutes` | `60` |
| `otp_visible_before_session_minutes` | `30` |
| `minimum_recharge_amount` | `500` |
| `low_balance_warning_threshold` | `200` |
| `minimum_active_balance_threshold` | `100` |
| `negative_balance_limit` | `-500` |
| `extension_request_expiry_hours` | `12` |
| `max_pause_days` | `7` |
| `auto_cancel_after_pause_days` | `8` |

---

# 10. What We Are Not Designing in 3C.1

These will come in later DB design steps:

```text
patient_profiles
patient_locations
therapist_profiles
therapist_documents
therapist_availability
booking_requests
booking_matching_attempts
treatment_plans
treatment_sessions
session_otps
first_session_assessments
extension_requests
therapist_commission_balances
therapist_recharges
commission_deductions
commission_profiles
commission_slabs
balance_adjustments
```

---

# 11. My Recommendation

For your MVP, these foundation tables are enough:

### Must-have from day one

```text
users
roles
permissions
user_roles
role_permissions
password_credentials
otp_attempts
auth_challenges
user_sessions
app_configs
audit_logs
uploaded_files
file_attachments
notifications
notification_delivery_attempts
background_jobs
idempotency_keys
```

Do not skip `audit_logs`, `background_jobs`, or `idempotency_keys`.

They may look slightly extra, but they will save you from serious issues later in:

- commission deduction
- webhook duplication
- admin overrides
- therapist matching timeout
- notification retries
- session completion double-submit

Next, we can proceed with **Step 3C.2 - Patient, Therapist Profile, Therapist Onboarding, and Availability Tables**.