# Step 3C.7 - Final Entity Relationship Summary + Module Ownership Mapping

This step finalizes **who owns which tables**, **how major entities connect**, and **where transactions/audit logs are required**.

The purpose is to prevent confusion during implementation.

---

# 1. High-Level Entity Relationship Summary

At a high level, the system looks like this:

```text
users
 ├── patient_profiles
 │    └── patient_locations
 │         └── booking_requests
 │              ├── booking_matching_runs
 │              │    └── booking_matching_attempts
 │              ├── booking_assignment_history
 │              └── treatment_plans
 │                   ├── treatment_sessions
 │                   │    ├── session_otps
 │                   │    ├── session_status_history
 │                   │    └── session_reschedule_history
 │                   ├── first_session_assessments
 │                   ├── treatment_extension_requests
 │                   ├── treatment_pause_history
 │                   └── treatment_cancellation_logs
 │
 └── therapist_profiles
      ├── therapist_therapy_types
      ├── therapist_documents
      ├── therapist_onboarding_reviews
      ├── therapist_availability_windows
      ├── therapist_status_history
      ├── booking_matching_attempts
      ├── treatment_plans
      ├── treatment_sessions
      ├── therapist_commission_balances
      ├── therapist_recharges
      ├── commission_deductions
      ├── commission_ledger_entries
      └── balance_adjustments
```

---

# 2. Core Entity Relationship Rules

## 2.1 User → Profile

```text
users.id
 ├── patient_profiles.user_id
 ├── therapist_profiles.user_id
 └── admin_profiles.user_id
```

Rules:

- `users` is the login identity.
- Patient, therapist, and admin profile data should not be stored directly in `users`.
- Auth module owns `users`.
- Profile modules own patient/therapist/admin profile tables.

---

## 2.2 Patient → Booking

```text
patient_profiles.id
 └── booking_requests.patient_profile_id
```

Rules:

- A patient can create multiple booking requests.
- A booking request belongs to one patient.
- Booking request stores address and fee snapshot.

---

## 2.3 Booking → Matching

```text
booking_requests.id
 ├── booking_matching_runs.booking_request_id
 ├── booking_matching_attempts.booking_request_id
 ├── booking_assignment_history.booking_request_id
 └── booking_request_status_history.booking_request_id
```

Rules:

- One booking can have one or more matching runs.
- One matching run can have many therapist attempts.
- Each attempt belongs to one therapist.
- Therapist rejection/timeout belongs to attempt, not entire booking.

---

## 2.4 Booking → Treatment Plan

```text
booking_requests.id
 └── treatment_plans.booking_request_id
```

Rules:

- A treatment plan is created only after therapist acceptance or admin assignment.
- One accepted booking creates one treatment plan.
- Booking request is not the same as treatment plan.

---

## 2.5 Treatment Plan → Sessions

```text
treatment_plans.id
 └── treatment_sessions.treatment_plan_id
```

Rules:

- One treatment plan can have many sessions.
- First booking creates only one initial session.
- Extension appends more sessions to the same treatment plan.

---

## 2.6 Session → OTP

```text
treatment_sessions.id
 └── session_otps.treatment_session_id
```

Rules:

- Each session should have one Start OTP and one End OTP.
- OTPs are stored separately from session.
- OTPs must be stored as hashes, not plain text.

---

## 2.7 Session → Commission

```text
treatment_sessions.id
 └── commission_deductions.treatment_session_id
      └── commission_ledger_entries.reference_id
```

Rules:

- Only completed sessions create commission deductions.
- One session can have only one commission deduction.
- Every deduction must create a ledger entry.

---

## 2.8 Therapist → Commission Balance

```text
therapist_profiles.id
 ├── therapist_commission_balances.therapist_profile_id
 ├── therapist_recharges.therapist_profile_id
 ├── commission_deductions.therapist_profile_id
 ├── commission_ledger_entries.therapist_profile_id
 └── balance_adjustments.therapist_profile_id
```

Rules:

- One therapist has one current commission balance row.
- Balance can become negative.
- Ledger is the source of truth for balance movement history.
- Balance table is the current summary.

---

# 3. Module Ownership Mapping

## 3.1 Auth & RBAC Module

### Owns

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

### Responsibilities

- OTP login for patient and therapist.
- Admin email/password + OTP login.
- Token/session lifecycle.
- Role/permission checks.
- Logout/session revocation.

### Can read

```text
patient_profiles
therapist_profiles
admin_profiles
```

Only for post-login routing/profile completion checks.

---

## 3.2 Patient Profile Module

### Owns

```text
patient_profiles
patient_locations
```

### Responsibilities

- Patient profile creation/update.
- Saved booking locations.
- Last-used booking location.
- Booking location selection.

### Can read

```text
users
booking_requests
treatment_plans
treatment_sessions
```

### Should not write

```text
booking_matching_attempts
treatment_sessions.status
commission tables
```

---

## 3.3 Therapist Onboarding Module

### Owns

```text
therapist_profiles
therapist_therapy_types
therapist_documents
therapist_onboarding_reviews
therapist_status_history
```

### Responsibilities

- Therapist profile completion.
- Document upload metadata linking.
- Submit for admin review.
- Admin approve/reject.
- Therapist operational status updates.
- Eligibility status for matching.

### Can read

```text
users
uploaded_files
file_attachments
therapist_commission_balances
therapist_availability_windows
```

### Should create audit logs for

```text
therapist onboarding rejection
therapist approval
therapist suspension/reactivation
critical profile re-review
```

---

## 3.4 Therapist Availability Module

### Owns

```text
therapist_availability_windows
```

### Responsibilities

- Add/update weekly availability windows.
- Validate non-overlapping availability windows.
- Provide availability data to matching module.

### Can read

```text
treatment_sessions
```

For conflict checks.

### Should not write

```text
booking_matching_attempts
treatment_sessions
```

Availability module provides data; matching/session modules act on it.

---

## 3.5 Booking & Matching Module

### Owns

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
booking_request_status_history
```

### Responsibilities

- Create booking request.
- Run async therapist matching.
- Notify therapists one at a time.
- Handle accept/reject/timeout.
- Move to admin intervention if matching fails.
- Admin manual assignment.

### Can read

```text
patient_profiles
patient_locations
therapist_profiles
therapist_therapy_types
therapist_availability_windows
therapist_commission_balances
treatment_sessions
app_configs
```

### Can trigger writes to

```text
notifications
background_jobs
audit_logs
```

### Should not directly own

```text
treatment_plans
treatment_sessions
```

Instead, after acceptance/assignment, it should trigger treatment plan creation workflow.

---

## 3.6 Treatment Plan Module

### Owns

```text
treatment_plans
treatment_plan_status_history
```

### Responsibilities

- Create treatment plan from accepted booking.
- Track plan status.
- Update planned/completed/cancelled session counts.
- Complete/cancel/pause/resume plan.

### Can read

```text
booking_requests
patient_profiles
therapist_profiles
treatment_sessions
```

### Can write

```text
notifications
audit_logs
background_jobs
```

For lifecycle events.

---

## 3.7 Session Management Module

### Owns

```text
treatment_sessions
session_otps
session_status_history
session_reschedule_history
```

### Responsibilities

- Create sessions under treatment plan.
- Generate Start OTP and End OTP.
- Validate OTP.
- Start session.
- Complete session.
- Mark not fulfilled.
- Reschedule sessions due to pause/admin action.

### Can read

```text
treatment_plans
first_session_assessments
app_configs
therapist_profiles
```

### Can trigger

```text
commission_deductions
notifications
audit_logs
```

### Important boundary

Session module can trigger commission deduction after session completion, but payment/commission module should own the actual deduction logic.

---

## 3.8 First Session Assessment Module

### Owns

```text
first_session_assessments
```

### Responsibilities

- Store therapist first-session assessment.
- Store recommended session count/frequency.
- Support continuation prompt.
- Link optional documents through `file_attachments`.

### Can read

```text
treatment_sessions
treatment_plans
uploaded_files
file_attachments
```

### Rule

For first session completion:

```text
first_session_assessment must exist before End OTP completion succeeds.
```

---

## 3.9 Extension Module

### Owns

```text
treatment_extension_requests
treatment_extension_status_history
```

### Responsibilities

- Create extension request.
- Send request to same therapist.
- Handle accept/reject/expiry.
- Append sessions after acceptance.
- Mark request expired if therapist does not respond.

### Can read

```text
treatment_plans
treatment_sessions
first_session_assessments
therapist_commission_balances
app_configs
```

### Can write

```text
treatment_sessions
session_otps
notifications
background_jobs
```

When extension is accepted.

---

## 3.10 Pause / Cancellation Module

### Owns

```text
treatment_pause_history
treatment_cancellation_logs
```

### Responsibilities

- Pause treatment plan.
- Resume treatment plan.
- Auto-cancel after pause expiry.
- Cancel full treatment plan.
- Cancel remaining sessions.
- Track cancellation reasons.

### Can write

```text
treatment_plans
treatment_sessions
session_status_history
session_reschedule_history
notifications
audit_logs
background_jobs
```

### Rule

Patient can cancel full treatment plan, not individual sessions.

---

## 3.11 Therapist Support Request Module

### Owns

```text
therapist_treatment_support_requests
```

### Responsibilities

- Therapist can request admin help.
- Therapist can request cancellation/rescheduling support.
- Admin reviews and decides.

### Can read

```text
treatment_plans
treatment_sessions
therapist_profiles
```

### Can trigger

```text
notifications
audit_logs
```

---

## 3.12 Payment / Recharge Module

### Owns

```text
therapist_recharges
payment_gateway_events
```

### Responsibilities

- Create Razorpay recharge order.
- Receive Razorpay webhook.
- Validate webhook signature.
- Mark recharge success/failure.
- Trigger balance credit.

### Can write

```text
commission_ledger_entries
therapist_commission_balances
notifications
idempotency_keys
```

### Should not own

```text
commission_deductions
```

Commission deduction belongs to Commission Module, not recharge module.

---

## 3.13 Commission Module

### Owns

```text
therapist_commission_balances
commission_profiles
commission_slabs
therapist_commission_profile_history
commission_deductions
commission_ledger_entries
balance_adjustments
```

### Responsibilities

- Maintain therapist balance.
- Maintain commission profile/slabs.
- Deduct commission after completed sessions.
- Maintain ledger.
- Manual credit/debit by Super Admin.
- Low balance and inactive eligibility checks.

### Can read

```text
treatment_sessions
treatment_plans
therapist_profiles
app_configs
```

### Can write

```text
therapist_status_history
notifications
audit_logs
```

For low balance or manual finance actions.

---

## 3.14 Notification Module

### Owns

```text
notifications
notification_delivery_attempts
user_device_tokens
```

### Responsibilities

- Create in-app notifications.
- Send push notifications.
- Store admin dashboard indicators.
- Track delivery attempts.
- Mark notification read.

### Can read

```text
users
patient_profiles
therapist_profiles
admin_profiles
```

### Should not own business state

Notifications should not decide whether a booking/session/payment succeeds. It only reacts to events.

---

## 3.15 Admin Management Module

### Owns

```text
admin_profiles
```

### Uses heavily

```text
audit_logs
app_configs
therapy_types
therapy_type_fee_history
commission_profiles
commission_slabs
```

### Responsibilities

- Admin profile management.
- Operational admin dashboard.
- Therapist review actions.
- Booking fallback assignment.
- Session override.
- Plan cancellation/reassignment.
- Finance visibility.
- Super Admin sensitive actions.

### Important rule

Admin module is mostly an orchestrator. It should call domain services instead of directly updating random tables.

Example:

```text
Admin cancels plan
→ Admin API calls TreatmentPlanService.CancelPlan()
→ Service updates treatment_plans, sessions, cancellation_logs, audit_logs
```

---

## 3.16 Configuration Module

### Owns

```text
app_configs
therapy_types
therapy_type_fee_history
```

### Responsibilities

- Global matching/session/payment thresholds.
- Therapy type fee management.
- Therapy type activation/deactivation.
- Config audit logging.

### Can write

```text
audit_logs
```

---

## 3.17 File / Media Module

### Owns

```text
uploaded_files
file_attachments
```

### Responsibilities

- Store uploaded file metadata.
- Link files to therapist documents.
- Link files to first-session assessment.
- Generate upload URLs if needed.
- Control file access scope.

### Can read

```text
users
therapist_profiles
first_session_assessments
```

---

## 3.18 Audit Module

### Owns

```text
audit_logs
```

### Responsibilities

- Store sensitive admin/system action logs.
- Provide read-only audit views to admin/super admin.
- Never allow normal update/delete from application logic.

---

# 4. Read / Write Ownership Summary

## 4.1 Strict owner tables

Only the owning module should directly write these tables.

| Table | Owner Module |
|---|---|
| `users` | Auth |
| `patient_profiles` | Patient Profile |
| `patient_locations` | Patient Profile |
| `therapist_profiles` | Therapist Onboarding |
| `therapist_documents` | Therapist Onboarding |
| `therapist_availability_windows` | Therapist Availability |
| `booking_requests` | Booking & Matching |
| `booking_matching_attempts` | Booking & Matching |
| `treatment_plans` | Treatment Plan |
| `treatment_sessions` | Session Management |
| `session_otps` | Session Management |
| `first_session_assessments` | First Session Assessment |
| `treatment_extension_requests` | Extension |
| `therapist_recharges` | Payment / Recharge |
| `commission_deductions` | Commission |
| `commission_ledger_entries` | Commission |
| `notifications` | Notification |
| `audit_logs` | Audit |
| `uploaded_files` | File / Media |
| `app_configs` | Configuration |

---

# 5. Key Transaction Boundaries

These flows must be handled inside DB transactions.

---

## 5.1 Therapist Onboarding Approval Transaction

When admin approves therapist:

```text
Update therapist_profiles.onboarding_status = approved
Update therapist_profiles.approved_at / approved_by_user_id
Insert therapist_onboarding_reviews record/update review status
Create therapist_commission_balances row if not exists
Assign default commission profile in therapist_commission_profile_history
Insert therapist_status_history if operational status changes
Insert audit_logs
Create notification
```

---

## 5.2 Booking Accepted Transaction

When therapist accepts a booking request:

```text
Update booking_matching_attempts.status = accepted
Update booking_requests.status = accepted
Set assigned_therapist_profile_id
Insert booking_assignment_history
Insert booking_request_status_history
Create background job: create_treatment_plan_from_booking
Create notification
```

Important:

Do not allow two therapists to accept the same booking.

Use row lock on:

```text
booking_requests
```

before accepting.

---

## 5.3 Treatment Plan Creation Transaction

After booking is accepted/assigned:

```text
Insert treatment_plans
Insert treatment_plan_status_history
Insert first treatment_sessions row
Insert Start and End session_otps
Insert session_status_history
Update booking_requests.status = assigned
Create notifications
```

---

## 5.4 Session Start Transaction

When therapist enters Start OTP:

```text
Lock treatment_sessions row
Validate session status = scheduled
Validate start OTP
Update session_otps.status = verified
Update treatment_sessions.status = started
Set started_at
Insert session_status_history
Create notification if needed
```

---

## 5.5 First Session Completion Transaction

When therapist completes first session:

```text
Lock treatment_sessions row
Validate session status = started
Validate first_session_assessment exists
Validate End OTP
Update session_otps.status = verified
Update treatment_sessions.status = completed
Set completed_at
Update treatment_plans.completed_session_count
Insert session_status_history
Trigger commission deduction
Create patient continuation notification
```

Depending on implementation, commission deduction can happen:

```text
Option A: same transaction
Option B: background job with idempotency
```

For MVP, same transaction is simpler but must be implemented carefully.

---

## 5.6 Commission Deduction Transaction

When a session is completed:

```text
Lock therapist_commission_balances row
Check commission_deductions does not exist for session
Calculate commission
Insert commission_deductions
Insert commission_ledger_entries
Update therapist_commission_balances
Check low balance threshold
Update therapist status if needed
Insert notifications if needed
```

---

## 5.7 Recharge Credit Transaction

When Razorpay webhook confirms successful payment:

```text
Insert/update payment_gateway_events
Lock therapist_recharges row
Lock therapist_commission_balances row
Ensure recharge not already credited
Update therapist_recharges.status = success
Insert commission_ledger_entries credit
Update therapist_commission_balances
Update therapist status if balance becomes sufficient
Create notification
```

---

## 5.8 Manual Balance Adjustment Transaction

When Super Admin adjusts balance:

```text
Lock therapist_commission_balances row
Insert balance_adjustments
Insert commission_ledger_entries
Update therapist_commission_balances
Insert audit_logs
Create notification
```

---

## 5.9 Treatment Pause Transaction

When patient pauses treatment:

```text
Update treatment_plans.status = paused
Set pause_until_date
Insert treatment_pause_history
Insert treatment_plan_status_history
Create pause expiry background job
Create notification
```

---

## 5.10 Treatment Cancellation Transaction

When treatment is cancelled:

```text
Update treatment_plans.status = cancelled
Update remaining scheduled treatment_sessions.status = cancelled
Insert treatment_cancellation_logs
Insert treatment_plan_status_history
Insert session_status_history for affected sessions
Insert audit_logs if admin/super_admin/system-sensitive
Create notifications
```

---

# 6. Audit Log Required Actions

Create `audit_logs` for these actions:

```text
therapist onboarding rejection
therapist approval
therapist suspension/reactivation
therapist critical profile re-review
admin manual booking assignment
admin booking override
treatment plan cancellation by admin/super_admin
treatment plan reassignment
session status manual override
manual balance credit/debit
commission slab change
commission profile change
therapy fee change
global config change
patient deactivation
admin user creation/deactivation
```

---

# 7. Background Job Ownership

## 7.1 Matching Jobs

Owner:

```text
Booking & Matching Module
```

Job types:

```text
booking_matching
therapist_response_timeout
```

---

## 7.2 Treatment Plan Jobs

Owner:

```text
Treatment Plan Module
```

Job types:

```text
create_treatment_plan_from_booking
```

---

## 7.3 Session Jobs

Owner:

```text
Session Management Module
```

Job types:

```text
mark_session_not_fulfilled
session_otp_expiry_check
```

---

## 7.4 Extension Jobs

Owner:

```text
Extension Module
```

Job types:

```text
extension_request_expiry_check
append_extension_sessions
```

---

## 7.5 Pause Jobs

Owner:

```text
Pause / Cancellation Module
```

Job types:

```text
pause_day_7_notification
pause_expiry_auto_cancel
```

---

## 7.6 Notification Jobs

Owner:

```text
Notification Module
```

Job types:

```text
send_push_notification
retry_failed_notification
```

---

## 7.7 Payment Jobs

Owner:

```text
Payment / Recharge Module
```

Job types:

```text
payment_reconciliation
process_payment_webhook
```

---

# 8. Idempotency Required Flows

Use `idempotency_keys` or unique constraints for:

```text
booking creation
therapist accept booking
treatment plan creation from booking
session start OTP verification
session completion OTP verification
commission deduction
Razorpay webhook processing
recharge balance credit
manual balance adjustment
extension acceptance and session append
pause auto-cancel
```

Most important constraints:

```text
commission_deductions.treatment_session_id must be unique
session_otps unique(treatment_session_id, otp_type)
booking_assignment_history should have only one active assignment
therapist_commission_balances.therapist_profile_id must be unique
treatment_plans.booking_request_id should be unique
```

---

# 9. Cross-Module Access Rules

## 9.1 Booking Module can read therapist data but should not update therapist profile

Allowed:

```text
Read therapist_profiles
Read therapist_therapy_types
Read therapist_availability_windows
Read therapist_commission_balances
```

Not allowed:

```text
Update therapist_profiles directly
Update therapist_commission_balances directly
```

---

## 9.2 Session Module can trigger commission but should not calculate slabs itself

Allowed:

```text
Call CommissionService.DeductForCompletedSession()
```

Not recommended:

```text
SessionService directly writes commission_deductions and ledger without using CommissionService
```

---

## 9.3 Admin Module should call domain services

Admin should not directly update domain tables.

Example:

```text
Bad:
AdminController updates treatment_sessions.status directly.

Good:
AdminController calls SessionService.OverrideSessionStatus()
SessionService updates status, status_history, audit_logs.
```

---

## 9.4 Notification Module should not change business state

Notification failure should not reverse business success.

Example:

```text
If session completes successfully but push notification fails:
- session remains completed
- notification_delivery_attempts records failure
- retry job can handle push later
```

---

# 10. Final Module Build Order Recommendation

Based on table ownership, the best implementation order is:

## Phase 1 - Foundation

```text
Auth/RBAC
Config
Audit
File Upload
Notification base
```

## Phase 2 - Profiles

```text
Patient Profile + Locations
Therapist Profile + Onboarding
Therapist Availability
Admin Review
```

## Phase 3 - Booking

```text
Booking Request
Matching Worker
Therapist Accept/Reject
Admin Manual Assignment
```

## Phase 4 - Treatment and Session

```text
Treatment Plan Creation
Session Creation
OTP Start/End
First Session Assessment
Not Fulfilled Handling
```

## Phase 5 - Commission

```text
Commission Balance
Recharge
Razorpay Webhook
Commission Deduction
Ledger
Low Balance Rules
```

## Phase 6 - Continuation and Exceptions

```text
Extension Requests
Pause/Resume
Cancellation
Therapist Support Request
Admin Overrides
```

---

# 11. Final DB Design Status

At this point, the database design is ready enough to move to:

```text
Step 3D - Module-wise LLD + API Design
```

Recommended first module:

```text
Therapist Onboarding Module LLD + APIs
```

Why first?

```text
Therapists must complete profile and admin approval before booking/matching can work.
It uses foundation tables, file upload, admin review, notifications, audit logs, and availability.
It is a strong starting point for implementation.
```

Recommended next sequence:

```text
1. Therapist Onboarding Module LLD + APIs
2. Patient Profile & Location Module LLD + APIs
3. Booking & Matching Module LLD + APIs
4. Treatment Plan & Session Module LLD + APIs
5. Payment / Commission Module LLD + APIs
6. Notification Module LLD + APIs
7. Admin Module LLD + APIs
```