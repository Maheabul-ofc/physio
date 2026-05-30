# Step 3C.6 - Admin, Configuration, Notification Support, and Final DB Schema Review

This is the final part of the database schema design.

We already designed many support tables earlier:

```text
app_configs
audit_logs
notifications
notification_delivery_attempts
uploaded_files
file_attachments
background_jobs
idempotency_keys
```

So in this step, we should **not duplicate** them. We only need to add missing support tables and review the full schema.

---

# 1. Tables in This Step

Recommended final support tables:

```text
admin_profiles
therapy_types
therapy_type_fee_history
user_device_tokens
```

Optional later:

```text
user_notification_preferences
admin_dashboard_alerts
service_areas
```

For MVP, I recommend building:

```text
admin_profiles
therapy_types
therapy_type_fee_history
user_device_tokens
```

Skip the optional ones for now.

---

# 2. `admin_profiles`

## Purpose

Stores admin-specific profile information.

Admin login identity remains in `users`. This table stores admin display/profile details.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id`, unique |
| `full_name` | varchar(150) | No | Admin name |
| `designation` | varchar(100) | Yes | Example: Operations Manager |
| `department` | varchar(100) | Yes | Example: Operations, Finance |
| `status` | varchar(40) | No | `active`, `inactive` |
| `created_by_user_id` | uuid | Yes | Super Admin who created admin |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Statuses

```text
active
inactive
```

## Indexes

| Name | Columns |
|---|---|
| `uq_admin_profiles_user_id` | `user_id` |
| `idx_admin_profiles_status` | `status` |

## Notes

Admin and Super Admin role should still come from:

```text
users
user_roles
roles
permissions
```

`admin_profiles` is not for authorization. It is only for profile/display/operations.

---

# 3. `therapy_types`

## Purpose

Stores therapy types shown to patients and used in matching, fee calculation, and therapist specialization.

Examples:

```text
BPT
MPT
PhD
Pediatric
```

Even though we used `therapy_type_code` in previous tables, this table should be the master source.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `code` | varchar(50) | No | `bpt`, `mpt`, `phd`, `pediatric` |
| `name` | varchar(100) | No | Display name |
| `description` | text | Yes | Optional description |
| `current_fee_amount` | numeric(10,2) | No | Current patient-facing session fee |
| `currency` | varchar(10) | No | `INR` |
| `is_active` | boolean | No | Whether selectable |
| `display_order` | integer | No | UI ordering |
| `created_by_user_id` | uuid | Yes | Admin/Super Admin |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `uq_therapy_types_code` | `code` |
| `idx_therapy_types_active` | `is_active`, `display_order` |

## Seed Data

| Code | Name | Fee |
|---|---|---:|
| `bpt` | BPT | ₹600 |
| `mpt` | MPT | ₹900 |
| `phd` | PhD | ₹1,200 |
| `pediatric` | Pediatric | ₹700 |

## Important Rule

When a patient creates a booking, copy the current fee into:

```text
booking_requests.therapy_fee_amount
treatment_plans.therapy_fee_amount
```

Do not depend on `therapy_types.current_fee_amount` for historical records.

---

# 4. `therapy_type_fee_history`

## Purpose

Tracks therapy fee changes over time.

This is useful because Super Admin can change session fees later, but old bookings and treatment plans must not be affected.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapy_type_id` | uuid | No | FK to `therapy_types.id` |
| `old_fee_amount` | numeric(10,2) | Yes | Previous fee |
| `new_fee_amount` | numeric(10,2) | No | New fee |
| `currency` | varchar(10) | No | `INR` |
| `effective_from` | timestamptz | No | When new fee starts |
| `changed_by_user_id` | uuid | No | Super Admin/Admin |
| `change_reason` | text | No | Mandatory |
| `created_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_therapy_fee_history_type` | `therapy_type_id`, `created_at desc` |
| `idx_therapy_fee_history_effective` | `effective_from` |

## Important Rule

Every therapy fee change should create:

```text
therapy_type_fee_history row
audit_logs row
```

---

# 5. `user_device_tokens`

## Purpose

Stores device tokens for push notifications.

Without this table, the notification module cannot send push notifications to patient/therapist mobile apps.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id` |
| `device_id` | varchar(150) | Yes | App-generated device ID |
| `platform` | varchar(40) | No | `android`, `ios`, `web` |
| `push_provider` | varchar(40) | No | `fcm`, `apns` |
| `device_token` | text | No | Push token |
| `app_version` | varchar(50) | Yes | Optional |
| `is_active` | boolean | No | Default true |
| `last_seen_at` | timestamptz | Yes | Updated when app opens |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_device_tokens_user` | `user_id`, `is_active` |
| `idx_device_tokens_platform` | `platform` |
| `idx_device_tokens_last_seen` | `last_seen_at desc` |

## Important Rule

When user logs out from a device, mark that device token inactive.

```text
is_active = false
```

---

# 6. Optional Tables Not Needed in MVP

## 6.1 `user_notification_preferences`

Can be added later if users can control which notifications they receive.

Not needed in MVP because important operational notifications should not be disabled.

## 6.2 `admin_dashboard_alerts`

Not needed if we use:

```text
notifications.recipient_role_code = 'admin'
notifications.channel = 'dashboard'
```

The existing `notifications` table is enough for MVP dashboard indicators.

## 6.3 `service_areas`

Not needed in MVP because we are not doing zone-based fallback.

For MVP, matching uses:

```text
patient booking latitude/longitude
therapist base latitude/longitude
radius: 5 km, 6 km, 7 km
```

---

# 7. Configuration Strategy Review

We now have two types of configuration.

## 7.1 Generic Config

Use `app_configs` for simple global values:

```text
therapist_alert_timeout_seconds = 20
matching_retry_rounds = 2
matching_radius_km_list = [5, 6, 7]
standard_session_duration_minutes = 60
otp_visible_before_session_minutes = 30
minimum_recharge_amount = 500
low_balance_warning_threshold = 200
minimum_active_balance_threshold = 100
negative_balance_limit = -500
extension_request_expiry_hours = 12
max_pause_days = 7
auto_cancel_after_pause_days = 8
```

## 7.2 Domain Config

Use dedicated tables for important business entities:

```text
therapy_types
commission_profiles
commission_slabs
```

This is better than storing everything in `app_configs`.

---

# 8. Final DB Schema Review

At this point, the MVP schema is divided into these groups.

---

## 8.1 Foundation / Auth / RBAC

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
```

Purpose:

```text
Login, identity, JWT/refresh sessions, OTP, admin password login, simple RBAC.
```

---

## 8.2 System Foundation

```text
app_configs
audit_logs
uploaded_files
file_attachments
background_jobs
idempotency_keys
```

Purpose:

```text
Configuration, auditability, file storage references, background workflows, duplicate request protection.
```

---

## 8.3 Notification Foundation

```text
notifications
notification_delivery_attempts
user_device_tokens
```

Purpose:

```text
In-app notifications, push notifications, admin dashboard indicators, delivery tracking.
```

---

## 8.4 Admin

```text
admin_profiles
```

Purpose:

```text
Admin display/profile details.
```

Authorization still comes from RBAC tables.

---

## 8.5 Patient

```text
patient_profiles
patient_locations
```

Purpose:

```text
Patient profile and saved booking locations.
```

---

## 8.6 Therapist Onboarding and Availability

```text
therapist_profiles
therapist_therapy_types
therapist_documents
therapist_onboarding_reviews
therapist_availability_windows
therapist_status_history
```

Purpose:

```text
Therapist profile, document submission, admin approval, eligibility, availability, operational status.
```

---

## 8.7 Booking and Matching

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
booking_request_status_history
```

Purpose:

```text
Patient booking request, async matching, 20-second therapist response, 2N retry, admin fallback.
```

---

## 8.8 Treatment Plan and Session

```text
treatment_plans
treatment_plan_status_history
treatment_sessions
session_otps
session_status_history
first_session_assessments
treatment_extension_requests
treatment_extension_status_history
treatment_pause_history
session_reschedule_history
treatment_cancellation_logs
therapist_treatment_support_requests
```

Purpose:

```text
Treatment plan lifecycle, individual sessions, OTP verification, first-session assessment, extension, pause, cancellation, therapist support request.
```

---

## 8.9 Payment / Commission

```text
therapist_commission_balances
therapist_recharges
payment_gateway_events
commission_profiles
commission_slabs
therapist_commission_profile_history
commission_deductions
commission_ledger_entries
balance_adjustments
```

Purpose:

```text
Therapist recharge, commission balance, Razorpay events, commission slabs, session-wise deductions, ledger, manual adjustments.
```

---

## 8.10 Therapy Type Configuration

```text
therapy_types
therapy_type_fee_history
```

Purpose:

```text
Therapy types, current fee, fee history.
```

---

# 9. Final Recommended Migration Order

A clean migration order would be:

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

039_create_therapist_commission_balances.sql
040_create_therapist_recharges.sql
041_create_payment_gateway_events.sql
042_create_commission_profiles.sql
043_create_commission_slabs.sql
044_create_therapist_commission_profile_history.sql
045_create_commission_deductions.sql
046_create_commission_ledger_entries.sql
047_create_balance_adjustments.sql

048_seed_roles_permissions.sql
049_seed_default_app_configs.sql
050_seed_therapy_types.sql
051_seed_commission_profiles_and_slabs.sql
```

---

# 10. Seed Data Required

## 10.1 Roles

```text
patient
therapist
admin
super_admin
```

---

## 10.2 Therapy Types

```text
bpt        ₹600
mpt        ₹900
phd        ₹1200
pediatric  ₹700
```

---

## 10.3 Commission Profiles

```text
regular
gold
```

---

## 10.4 Commission Slabs

### Regular

| Sessions | Commission |
|---|---:|
| 1-15 | 12% |
| 16-30 | 8% |
| 31+ | 5% |

### Gold

| Sessions | Commission |
|---|---:|
| 1-15 | 9% |
| 16-30 | 7% |
| 31+ | 5% |

---

## 10.5 App Configs

```text
therapist_alert_timeout_seconds = 20
matching_retry_rounds = 2
matching_radius_km_list = [5, 6, 7]
standard_session_duration_minutes = 60
otp_visible_before_session_minutes = 30
minimum_recharge_amount = 500
low_balance_warning_threshold = 200
minimum_active_balance_threshold = 100
negative_balance_limit = -500
extension_request_expiry_hours = 12
max_pause_days = 7
auto_cancel_after_pause_days = 8
```

---

# 11. Important Cross-Table Rules

## 11.1 Booking Eligibility Rule

A therapist can receive booking requests only if:

```text
therapist_profiles.onboarding_status = approved
therapist_profiles.operational_status = active
therapist has at least one active availability window
therapist supports requested therapy type
therapist commission balance >= minimum active threshold
therapist is not suspended
therapist matches gender, distance, and time rules
```

---

## 11.2 Session Completion Rule

A session can be completed only if:

```text
session status = started
valid End OTP is provided
End OTP belongs to same session
End OTP is not already used
if first session, first_session_assessment exists
```

After completion:

```text
update session status
update plan completed_session_count
deduct commission
create ledger entry
send notifications
```

---

## 11.3 Commission Rule

Commission is deducted only when:

```text
treatment_sessions.status = completed
```

Never deduct commission for:

```text
not_fulfilled
cancelled
rescheduled
```

---

## 11.4 Recharge Rule

Therapist recharge balance is credited only after:

```text
Razorpay payment is successful
webhook/signature is verified
recharge is not already credited
ledger entry is created
balance is updated transactionally
```

---

## 11.5 Audit Rule

Mandatory audit log for:

```text
therapist onboarding rejection
therapist suspension/reactivation
manual balance credit/debit
commission slab/profile change
treatment plan cancellation
treatment plan reassignment
session status manual override
patient deactivation
therapy fee change
global config change
```

---

# 12. Tables We Are Intentionally Not Creating

Do not create these for MVP:

```text
patient_payments
therapist_payouts
withdrawal_requests
refunds
invoices
wallet_transfers
whatsapp_templates
email_templates
route_optimization_tables
service_area_zone_fallback_rules
document_level_approval_tables
patient_session_reschedule_requests
therapist_direct_cancellation_tables
```

Reason:

```text
They are outside MVP scope and will increase build complexity.
```

---

# 13. Final MVP Schema Health Check

## Good things about this schema

```text
Booking, treatment plan, and session are separate.
Therapist onboarding is clearly separated from auth login.
Matching attempts are auditable.
OTP lifecycle is isolated and secure.
Commission balance is ledger-backed.
Razorpay webhook handling is idempotent.
Admin actions are auditable.
Notifications support in-app, push, and dashboard indicators.
Future expansion is possible without redesigning everything.
```

---

## Potential complexity to watch

```text
Pause/resume can become complex during implementation.
Matching workflow requires careful background job handling.
Commission deduction must be transaction-safe.
Session completion API must be idempotent.
Therapist active/inactive status should not be overwritten blindly by low-balance logic.
```

---

# 14. Final Recommendation

The database schema is now good enough to move forward.

But before writing migrations, I recommend one small consolidation step:

```text
Step 3C.7 - Final Entity Relationship Summary + Module Ownership Mapping
```

This does not need to be a big design. It should simply map:

```text
which module owns which tables
which module can read/write which tables
which tables require transactions
which tables require audit logs
```

After that, we can move to:

```text
Step 3D - Module-wise LLD + API Design
```

My recommended next module after DB schema:

```text
Therapist Onboarding Module LLD + APIs
```

Because it is the first major business flow before therapists can receive bookings.