# Step 3E - Implementation Planning

This step converts the design into an actual build plan.

The goal is:

```text
Build the MVP module-by-module without losing architectural consistency.
```

---

# 1. Implementation Strategy

For this project, do **not** build API randomly.

Use this order:

```text
Foundation
↓
Profiles & Onboarding
↓
Booking & Matching
↓
Treatment Plan & Session
↓
Extension
↓
Payment / Commission
↓
Notification
↓
Admin & Configuration
↓
Final Integration Testing
```

The reason is simple:

- Booking depends on patient location and therapist approval.
- Session depends on booking assignment.
- Commission depends on session completion.
- Extension depends on first-session assessment.
- Admin depends on almost all modules.

---

# 2. Recommended Backend Architecture

Use a **Golang modular monolith**.

Suggested structure:

```text
cmd/
  api/
    main.go
  worker/
    main.go

internal/
  app/
    server.go
    router.go
    middleware.go

  config/
    config.go

  db/
    postgres.go
    tx.go
    migrations/

  common/
    response/
    errors/
    validator/
    logger/
    pagination/
    authctx/
    constants/
    utils/

  modules/
    auth/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    patient/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    therapist/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    booking/
      handler.go
      service.go
      matching_service.go
      repository.go
      dto.go
      routes.go

    treatment/
      handler.go
      service.go
      session_service.go
      otp_service.go
      repository.go
      dto.go
      routes.go

    extension/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    commission/
      handler.go
      service.go
      recharge_service.go
      deduction_service.go
      repository.go
      dto.go
      routes.go

    notification/
      handler.go
      service.go
      push_service.go
      repository.go
      dto.go
      routes.go

    admin/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    filemedia/
      handler.go
      service.go
      repository.go
      dto.go
      routes.go

    audit/
      service.go
      repository.go

    configmgmt/
      service.go
      repository.go

  jobs/
    dispatcher.go
    worker.go
    handlers/
      booking_matching.go
      therapist_timeout.go
      treatment_plan_creation.go
      extension_expiry.go
      pause_expiry.go
      send_notification.go
      payment_webhook.go
```

---

# 3. Common Backend Foundation

Before building business modules, create these first:

## 3.1 Config

Support env values:

```text
APP_ENV
PORT
DATABASE_URL
JWT_SECRET
REFRESH_TOKEN_SECRET
MSG91_API_KEY
RAZORPAY_KEY_ID
RAZORPAY_KEY_SECRET
RAZORPAY_WEBHOOK_SECRET
S3_BUCKET
S3_REGION
S3_ACCESS_KEY
S3_SECRET_KEY
FCM_SERVER_KEY
```

---

## 3.2 Common API Response

Use one standard response format.

### Success

```json
{
  "success": true,
  "data": {},
  "message": "Success"
}
```

### Error

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request data",
    "details": {}
  }
}
```

---

## 3.3 Middleware

Required middleware:

```text
Request ID
Logger
Recover/Panic handler
CORS
Auth middleware
Role middleware
Permission middleware, lightweight
Rate limiting for auth APIs
Request validation
```

---

## 3.4 Transaction Helper

Create a common transaction wrapper:

```go
func WithTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error
```

Use transactions for:

```text
booking accept
treatment plan creation
session completion
commission deduction
recharge credit
manual balance adjustment
admin sensitive actions
```

---

# 4. Migration Plan

Use Goose migrations.

Recommended migration batches:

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
039_create_therapist_commission_balances.sql
040_create_therapist_recharges.sql
041_create_payment_gateway_events.sql
042_create_commission_profiles.sql
043_create_commission_slabs.sql
044_create_therapist_commission_profile_history.sql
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

# 5. Build Phases

## Phase 1 - Backend Foundation

### Goal

Prepare the backend so every module follows the same structure.

### Build

```text
Project setup
Config loading
DB connection
Migration setup
Logger
Error handling
Response format
Auth middleware
Role middleware
Transaction helper
Pagination helper
Background job base
Audit service base
Notification service base
```

### Output

```text
Backend runs locally
Health check works
DB migrations run
Seed roles/configs work
Basic auth middleware works
```

---

## Phase 2 - Auth Integration

Auth is already designed, so implement or integrate:

```text
Patient OTP login
Therapist OTP login
Admin password + OTP login
JWT access token
Refresh token
Logout
Session table
Role assignment
```

### Important

After first login:

```text
patient login → ensure patient_profiles row
therapist login → ensure therapist_profiles row with profile_incomplete
```

---

## Phase 3 - Patient Profile & Location

### APIs

```text
GET /api/v1/patient/profile
PUT /api/v1/patient/profile
GET /api/v1/patient/locations
GET /api/v1/patient/locations/suggested
POST /api/v1/patient/locations
GET /api/v1/patient/locations/{id}
PUT /api/v1/patient/locations/{id}
PATCH /api/v1/patient/locations/{id}/set-default
DELETE /api/v1/patient/locations/{id}
```

### Acceptance Criteria

```text
Patient can create profile.
Patient can add valid location with latitude/longitude.
Patient can set default location.
Suggested location API works.
Soft delete location works.
```

---

## Phase 4 - Therapist Onboarding

### APIs

```text
GET /api/v1/therapist/onboarding/status
GET /api/v1/therapist/profile
PUT /api/v1/therapist/profile
PUT /api/v1/therapist/therapy-types
POST /api/v1/therapist/documents
GET /api/v1/therapist/documents
PATCH /api/v1/therapist/documents/{id}/replace
GET /api/v1/therapist/availability
PUT /api/v1/therapist/availability
POST /api/v1/therapist/onboarding/submit
```

### Admin APIs

```text
GET /api/v1/admin/therapists
GET /api/v1/admin/therapists/{id}
POST /api/v1/admin/therapists/{id}/approve
POST /api/v1/admin/therapists/{id}/reject
POST /api/v1/admin/therapists/{id}/request-resubmission
PATCH /api/v1/admin/therapists/{id}/operational-status
```

### Acceptance Criteria

```text
Therapist cannot submit until profile, therapy type, document, and availability are complete.
Admin can approve/reject.
Approval creates commission balance.
Approval assigns default commission profile.
Rejected therapist can resubmit.
Approved therapist becomes eligible only if other conditions also pass.
```

---

## Phase 5 - Booking & Matching

### Patient APIs

```text
POST /api/v1/patient/bookings
GET /api/v1/patient/bookings
GET /api/v1/patient/bookings/{id}
POST /api/v1/patient/bookings/{id}/cancel
```

### Therapist APIs

```text
GET /api/v1/therapist/booking-requests/current-alert
GET /api/v1/therapist/booking-requests/attempts/{id}
POST /api/v1/therapist/booking-requests/attempts/{id}/accept
POST /api/v1/therapist/booking-requests/attempts/{id}/reject
```

### Admin APIs

```text
GET /api/v1/admin/bookings
GET /api/v1/admin/bookings/{id}
GET /api/v1/admin/bookings/{id}/matching-attempts
GET /api/v1/admin/bookings/{id}/eligible-therapists
POST /api/v1/admin/bookings/{id}/assign-therapist
POST /api/v1/admin/bookings/{id}/cancel
```

### Workers

```text
booking_matching
therapist_response_timeout
notify_next_therapist
create_treatment_plan_from_booking
```

### Acceptance Criteria

```text
Patient can create booking.
Matching runs async.
Therapists are notified one at a time.
20-second timeout works.
Reject moves to next therapist.
Only one therapist can accept.
If no therapist accepts, booking moves to admin intervention.
Admin can manually assign.
Treatment plan creation job is triggered after acceptance.
```

---

## Phase 6 - Treatment Plan & Session

### APIs

```text
GET /api/v1/patient/treatment-plans
GET /api/v1/patient/treatment-plans/{id}
GET /api/v1/patient/sessions
GET /api/v1/patient/sessions/{id}
GET /api/v1/patient/sessions/{id}/otps

GET /api/v1/therapist/treatment-plans
GET /api/v1/therapist/treatment-plans/{id}
GET /api/v1/therapist/sessions
GET /api/v1/therapist/sessions/{id}
POST /api/v1/therapist/sessions/{id}/start
POST /api/v1/therapist/sessions/{id}/first-assessment
POST /api/v1/therapist/sessions/{id}/complete
```

### Admin APIs

```text
GET /api/v1/admin/treatment-plans
GET /api/v1/admin/treatment-plans/{id}
GET /api/v1/admin/sessions
POST /api/v1/admin/sessions/{id}/mark-not-fulfilled
PATCH /api/v1/admin/sessions/{id}/status
POST /api/v1/admin/sessions/{id}/reschedule
POST /api/v1/admin/treatment-plans/{id}/cancel
```

### Acceptance Criteria

```text
Treatment plan created from accepted booking.
First session created.
Start OTP and End OTP generated.
Patient sees OTP only within visibility window.
Therapist starts session using Start OTP.
First session cannot complete without assessment.
Therapist completes session using End OTP.
Session completion triggers commission deduction.
Admin can mark not fulfilled with reason.
```

---

## Phase 7 - Payment / Commission

### Therapist APIs

```text
GET /api/v1/therapist/commission/balance
POST /api/v1/therapist/commission/recharges
GET /api/v1/therapist/commission/recharges
GET /api/v1/therapist/commission/recharges/{id}
GET /api/v1/therapist/commission/deductions
GET /api/v1/therapist/commission/ledger
```

### Webhook

```text
POST /api/v1/webhooks/razorpay
```

### Admin APIs

```text
GET /api/v1/admin/finance/therapist-balances
GET /api/v1/admin/finance/therapists/{id}/summary
GET /api/v1/admin/finance/recharges
GET /api/v1/admin/finance/commission-deductions
GET /api/v1/admin/finance/therapists/{id}/ledger
```

### Super Admin APIs

```text
POST /api/v1/admin/finance/therapists/{id}/balance-adjustments
POST /api/v1/admin/finance/therapists/{id}/commission-profile
GET /api/v1/admin/finance/commission-profiles
PUT /api/v1/admin/finance/commission-profiles/{profile_code}/slabs
```

### Acceptance Criteria

```text
Therapist can create Razorpay recharge order.
Webhook credits balance only once.
Ledger entry created for every credit/debit.
Commission deducted after session completion.
Commission cannot be deducted twice for same session.
Manual balance adjustment requires Super Admin and audit log.
Low balance warning works.
```

---

## Phase 8 - Extension Request

### Patient APIs

```text
GET /api/v1/patient/treatment-plans/{id}/continuation-prompt
POST /api/v1/patient/treatment-plans/{id}/extensions/accept-recommendation
POST /api/v1/patient/treatment-plans/{id}/extensions
POST /api/v1/patient/treatment-plans/{id}/extensions/decline
GET /api/v1/patient/extensions
POST /api/v1/patient/extensions/{id}/cancel
```

### Therapist APIs

```text
GET /api/v1/therapist/extensions
GET /api/v1/therapist/extensions/{id}
POST /api/v1/therapist/extensions/{id}/accept
POST /api/v1/therapist/extensions/{id}/reject
```

### Admin APIs

```text
GET /api/v1/admin/extensions
GET /api/v1/admin/extensions/{id}
POST /api/v1/admin/extensions/{id}/cancel
```

### Acceptance Criteria

```text
Patient sees therapist recommendation after first session.
Patient can accept or modify recommendation.
Extension goes to same therapist.
Therapist can accept/reject.
On accept, sessions are appended.
On reject/expiry, patient is guided to create new booking.
No automatic rematching.
```

---

## Phase 9 - Pause, Resume, Cancellation

### Patient APIs

```text
POST /api/v1/patient/treatment-plans/{id}/pause
POST /api/v1/patient/treatment-plans/{id}/resume
POST /api/v1/patient/treatment-plans/{id}/cancel
```

### Workers

```text
pause_day_7_notification
pause_expiry_auto_cancel
```

### Acceptance Criteria

```text
Patient can pause full treatment plan.
Pause max 7 days.
System notifies on 7th day.
System auto-cancels on 8th day.
Remaining scheduled sessions are cancelled on plan cancellation.
No commission reversal.
```

---

## Phase 10 - Notification Module

### APIs

```text
POST /api/v1/notifications/device-tokens
DELETE /api/v1/notifications/device-tokens/{id}
GET /api/v1/notifications
GET /api/v1/notifications/unread-count
PATCH /api/v1/notifications/{id}/read
PATCH /api/v1/notifications/mark-all-read

GET /api/v1/admin/notifications
GET /api/v1/admin/notifications/counts
PATCH /api/v1/admin/notifications/{id}/read
```

### Worker

```text
send_push_notification
retry_failed_notification
```

### Acceptance Criteria

```text
In-app notifications work.
Dashboard notifications work.
Device token registration works.
Push delivery attempts are tracked.
Push failure does not break business flows.
```

---

## Phase 11 - Admin & Configuration

### APIs

```text
POST /api/v1/admin/admin-users
GET /api/v1/admin/admin-users
GET /api/v1/admin/admin-users/{id}
PATCH /api/v1/admin/admin-users/{id}
POST /api/v1/admin/admin-users/{id}/deactivate
POST /api/v1/admin/admin-users/{id}/reactivate

GET /api/v1/admin/configs
GET /api/v1/admin/configs/{key}
PATCH /api/v1/admin/configs/{key}

GET /api/v1/admin/therapy-types
POST /api/v1/admin/therapy-types
PATCH /api/v1/admin/therapy-types/{id}
POST /api/v1/admin/therapy-types/{id}/fee
GET /api/v1/admin/therapy-types/{id}/fee-history

GET /api/v1/admin/audit-logs
GET /api/v1/admin/audit-logs/{id}

GET /api/v1/admin/dashboard/overview
GET /api/v1/admin/dashboard/operations-queue
```

### Acceptance Criteria

```text
Super Admin can create/deactivate admins.
Config updates require reason and audit.
Therapy fee changes affect only future bookings.
Audit logs are viewable.
Dashboard summary works.
```

---

# 6. Recommended Team Allocation

Assuming:

```text
You = Lead Engineer / Reviewer
Intern 1 = Backend junior
Intern 2 = Frontend/mobile junior, if available
```

## Lead Engineer Should Own

```text
DB migrations review
Auth/session/security
Booking matching workflow
Session completion and OTP logic
Commission deduction
Razorpay webhook
Transaction boundaries
Code reviews
Production deployment
```

## Intern Can Own Initially

```text
Patient profile APIs
Patient location APIs
Therapist profile APIs
Therapist document APIs
Therapist availability APIs
Admin list/detail APIs
Notification inbox APIs
Basic Postman collections
Basic unit tests
```

## Intern Should Not Own Alone Initially

```text
Razorpay webhook
Commission deduction
Session completion transaction
Booking accept concurrency
Background worker matching timeout
Manual balance adjustment
Audit-heavy admin actions
```

They can implement with your review later.

---

# 7. Suggested Sprint Plan

## Sprint 1 - Foundation + Auth Integration

```text
Duration: 1-2 weeks
```

Deliver:

```text
Backend foundation
Migrations batch 1
Auth APIs integrated
Role middleware
Health check
Audit base
Notification base
```

---

## Sprint 2 - Patient + Therapist Onboarding

```text
Duration: 1-2 weeks
```

Deliver:

```text
Patient profile/location
Therapist profile
Therapist documents
Therapist availability
Submit for review
Admin approve/reject
Commission balance initialization
```

---

## Sprint 3 - Booking & Matching MVP

```text
Duration: 2 weeks
```

Deliver:

```text
Patient creates booking
Matching worker
Therapist alert
Accept/reject
Timeout
Admin fallback
Manual assignment
Treatment plan creation trigger
```

---

## Sprint 4 - Treatment Session MVP

```text
Duration: 2 weeks
```

Deliver:

```text
Treatment plan creation
First session creation
OTP generation
Patient OTP view
Therapist start session
First assessment
Therapist complete session
Admin mark not fulfilled
```

---

## Sprint 5 - Commission + Recharge

```text
Duration: 1-2 weeks
```

Deliver:

```text
Razorpay order
Webhook
Recharge credit
Commission deduction
Ledger
Low balance warning
Admin finance views
Manual adjustment
```

---

## Sprint 6 - Extension + Pause + Notification Polish

```text
Duration: 1-2 weeks
```

Deliver:

```text
Continuation prompt
Extension request
Therapist accept/reject
Append sessions
Pause/resume
Auto-cancel
Push/in-app/dashboard notifications
```

---

## Sprint 7 - Admin Dashboard + Hardening

```text
Duration: 1 week
```

Deliver:

```text
Dashboard overview
Operations queue
Audit logs
Config management
Bug fixes
End-to-end testing
Deployment readiness
```

---

# 8. Testing Strategy

## 8.1 Unit Tests

Focus on service-level logic.

Must test:

```text
Therapist onboarding completeness check
Availability overlap validation
Patient location ownership
Gender preference validation
Therapist eligibility check
Booking status transition
Matching attempt transition
OTP visibility check
OTP verification
First assessment required rule
Commission slab calculation
Recharge idempotency
Extension session generation
Pause expiry logic
Config validation
```

---

## 8.2 Integration Tests

Use test DB.

Must test:

```text
Booking create → matching job created
Therapist accept → booking accepted once
Treatment plan creation from booking
Session start with OTP
Session completion with assessment
Commission deduction after session completion
Razorpay webhook duplicate handling
Extension accept → sessions appended
Patient cancel plan → sessions cancelled
```

---

## 8.3 Concurrency Tests

Very important.

Test:

```text
Two therapists try to accept same booking
Same therapist double-clicks accept
Session complete API called twice
Razorpay webhook arrives twice
Manual balance adjustment retried
Extension accept called twice
```

Expected:

```text
No duplicate assignment
No duplicate treatment plan
No duplicate commission deduction
No duplicate ledger credit/debit
```

---

## 8.4 Manual QA Flows

Minimum end-to-end QA:

```text
1. Patient login
2. Patient adds location
3. Therapist login
4. Therapist completes onboarding
5. Admin approves therapist
6. Therapist recharges balance
7. Patient creates booking
8. Matching sends request to therapist
9. Therapist accepts
10. Treatment plan and first session created
11. Patient views OTP
12. Therapist starts session
13. Therapist submits first assessment
14. Therapist completes session
15. Commission is deducted
16. Patient accepts extension
17. Therapist accepts extension
18. New sessions are created
19. Patient pauses plan
20. Patient resumes/cancels plan
```

---

# 9. Postman Collection Structure

Create separate folders:

```text
01 Auth
02 Patient Profile
03 Patient Locations
04 Therapist Profile
05 Therapist Documents
06 Therapist Availability
07 Therapist Onboarding Admin
08 Booking Patient
09 Booking Therapist
10 Booking Admin
11 Treatment Patient
12 Treatment Therapist
13 Treatment Admin
14 Extension Patient
15 Extension Therapist
16 Extension Admin
17 Commission Therapist
18 Commission Admin
19 Notifications
20 Admin Config
21 Audit Logs
```

Use environment variables:

```text
base_url
patient_access_token
therapist_access_token
admin_access_token
super_admin_access_token
patient_profile_id
therapist_profile_id
booking_request_id
matching_attempt_id
treatment_plan_id
session_id
extension_request_id
recharge_id
```

---

# 10. Deployment Plan

## 10.1 MVP Deployment Components

```text
Backend API server
Worker process
PostgreSQL database
Nginx reverse proxy
Object storage
Razorpay webhook endpoint
FCM push setup
Admin frontend
Patient/Therapist frontend or app
```

---

## 10.2 Recommended Process Setup

Run two processes:

```text
api-server
worker
```

Example:

```text
systemd service 1: hvp-api.service
systemd service 2: hvp-worker.service
```

---

## 10.3 Environment Separation

Use:

```text
local
staging
production
```

At minimum:

```text
local
production
```

But staging is strongly recommended before client demo.

---

# 11. Production Readiness Checklist

Before production:

```text
All migrations applied successfully
Seed data verified
Super Admin created
JWT secrets configured
MSG91 configured
Razorpay keys configured
Razorpay webhook secret configured
HTTPS enabled
Database backup enabled
Nginx configured
Worker process running
Error logs visible
Audit logs working
Notification worker working
Postman smoke test passed
Duplicate webhook test passed
Booking accept concurrency tested
Session completion duplicate test passed
```

---

# 12. Logging and Monitoring

For MVP, log these carefully:

```text
Auth failures
Booking creation
Matching run start/end
Therapist notification attempt
Therapist accept/reject/timeout
Treatment plan creation
OTP verification failure
Session completion
Commission deduction
Razorpay webhook received
Razorpay webhook failed
Manual balance adjustment
Admin sensitive actions
Background job failure
```

Each log should include:

```text
request_id
user_id if available
module
action
entity_id
error_code if failed
```

---

# 13. Background Worker Implementation

Use `background_jobs` table initially.

Worker loop:

```text
1. Poll pending jobs where run_after <= now()
2. Lock job using status + locked_at
3. Run handler by job_type
4. Mark completed or failed
5. Retry until max_attempts
```

Important job types:

```text
booking_matching
therapist_response_timeout
create_treatment_plan_from_booking
mark_session_not_fulfilled
extension_request_expiry_check
pause_day_7_notification
pause_expiry_auto_cancel
send_push_notification
process_payment_webhook
```

---

# 14. Security Notes

## Must-have

```text
Hash passwords
Hash refresh tokens
Hash OTPs
Do not store raw payment secrets
Validate Razorpay webhook signature
Role-check every admin API
Patient can access only own data
Therapist can access only assigned data
Admin sensitive actions require reason
Never expose internal IDs unnecessarily in public logs
```

## OTP Security

For session OTPs:

```text
Do not store plain OTP in DB.
Store hash.
For display, either store encrypted OTP or generate securely and expose through controlled API.
```

For MVP, encrypted OTP + hash is practical.

---

# 15. Coding Rules for Developers

Every module should follow:

```text
Handler validates request shape
Service validates business rules
Repository performs DB operations
Transactions are controlled at service layer
Status changes create status history
Sensitive actions create audit logs
Notifications are created after business state update
No module directly mutates another module’s owned tables unless agreed
```

---

# 16. Recommended Implementation Order From Tomorrow

The most practical immediate order:

```text
1. Create migrations up to patient/therapist/onboarding tables
2. Implement common backend foundation
3. Implement auth integration
4. Implement patient profile/location
5. Implement therapist onboarding
6. Implement admin therapist review
7. Then start booking/matching
```

Do not start with booking first, because booking depends on:

```text
approved therapists
therapist availability
patient location
therapy types
commission balance
```

---

# 17. MVP Cutline

If timeline becomes tight, keep these as **must-have**:

```text
Auth
Patient location
Therapist onboarding approval
Booking request
Manual admin assignment
Treatment plan creation
Session OTP start/end
First assessment
Commission deduction
Razorpay recharge
Basic notifications
```

Can simplify/delay:

```text
Automatic matching 2N logic
Pause/resume automation
Push retry
Admin dashboard analytics
Advanced config management
Support request workflow
```

But since matching is a core differentiator, I recommend keeping at least simple automatic matching in MVP.

---

# 18. Final Recommendation

Your build should proceed in this sequence:

```text
Foundation
Patient + Therapist onboarding
Booking + Matching
Treatment + Session
Commission + Recharge
Extension + Pause
Notification + Admin polish
```

The three most critical engineering areas are:

```text
Booking accept concurrency
Session completion + OTP correctness
Commission ledger/idempotency
```

As Lead Engineer, you should personally review these before production.