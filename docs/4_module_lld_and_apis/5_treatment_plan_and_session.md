# Step 3D.4 - Treatment Plan & Session Module LLD + APIs

## 1. Module Purpose

The **Treatment Plan & Session Module** manages the actual service delivery lifecycle after a booking request is accepted or assigned.

This module starts after:

```text
Booking Request accepted by therapist
OR
Admin manually assigns therapist
```

Then the system creates:

```text
Treatment Plan
        ↓
Initial Session
        ↓
Start OTP / End OTP
        ↓
Session execution
        ↓
First Session Assessment
        ↓
Session completion
        ↓
Commission deduction trigger
```

Important separation:

```text
Booking Request = demand and matching
Treatment Plan = ongoing care relationship
Session = individual home visit
Commission = handled by Payment/Commission module
```

---

# 2. Scope

## In Scope

This module handles:

```text
Treatment plan creation from accepted booking
Treatment plan status lifecycle
Initial session creation
Session schedule management
Start OTP and End OTP generation
OTP visibility rules
Session start using Start OTP
Session completion using End OTP
First-session assessment validation
Not-fulfilled session marking
Pause/resume treatment plan
Treatment plan cancellation
Session rescheduling due to pause/admin action
Therapist support request for admin help
Session and plan status history
Notifications for treatment/session events
Audit logs for admin overrides
```

## Out of Scope

This module does **not** handle:

```text
Booking/matching logic
Therapist onboarding approval
Patient profile/location management
Therapist recharge
Commission slab calculation
Commission ledger update
Razorpay/payment gateway
Push delivery implementation
```

However, this module will **trigger** commission deduction after session completion.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Patient | Views treatment plan, views OTPs, pauses/cancels plan, receives continuation prompt. |
| Therapist | Views assigned treatment plans/sessions, enters Start OTP and End OTP, submits first-session assessment, requests admin help. |
| Admin | Views plans/sessions, manually overrides session status, cancels/reassigns/reschedules in exceptional cases. |
| System | Creates plan/session, generates OTPs, marks not fulfilled, handles pause expiry, triggers commission deduction. |

---

# 4. Tables Used

## Owned by This Module

```text
treatment_plans
treatment_plan_status_history
treatment_sessions
session_otps
session_status_history
first_session_assessments
treatment_pause_history
session_reschedule_history
treatment_cancellation_logs
therapist_treatment_support_requests
```

## Read From Other Modules

```text
booking_requests
patient_profiles
therapist_profiles
therapist_availability_windows
app_configs
uploaded_files
file_attachments
```

## Writes/Triggers to Foundation Tables

```text
notifications
audit_logs
background_jobs
idempotency_keys
```

## Triggers Other Module

```text
CommissionService.DeductForCompletedSession()
```

---

# 5. Treatment Plan Status Lifecycle

## Statuses

```text
active
paused
completed
cancelled
```

## Status Meaning

| Status | Meaning |
|---|---|
| `active` | Treatment is ongoing. Sessions can be executed. |
| `paused` | Treatment is temporarily paused by patient/admin. |
| `completed` | All planned sessions are completed and no active extension is pending. |
| `cancelled` | Plan was cancelled before all planned sessions were completed. |

## Lifecycle

```text
active
  ↓ pause
paused
  ↓ resume
active

active
  ↓ all sessions completed
completed

active / paused
  ↓ cancel
cancelled
```

---

# 6. Session Status Lifecycle

## Statuses

```text
scheduled
started
completed
not_fulfilled
cancelled
rescheduled
```

## Status Meaning

| Status | Meaning |
|---|---|
| `scheduled` | Session is planned and waiting for execution. |
| `started` | Start OTP verified by therapist. |
| `completed` | End OTP verified and session completed. |
| `not_fulfilled` | Session did not happen or was not verified. |
| `cancelled` | Session cancelled due to plan cancellation/admin action. |
| `rescheduled` | Session moved to another date/time. |

---

# 7. Core Business Rules

## 7.1 Treatment Plan Creation

A treatment plan is created only from an accepted/assigned booking.

Initial treatment plan values:

```text
status = active
planned_session_count = 1
completed_session_count = 0
cancelled_session_count = 0
not_fulfilled_session_count = 0
```

Initial session values:

```text
session_number = 1
is_first_session = true
status = scheduled
```

---

## 7.2 OTP Generation

For every session, generate:

```text
Start OTP
End OTP
```

Rules:

```text
OTPs are visible only to patient.
OTPs become visible 30 minutes before scheduled start time.
OTPs are session-specific.
OTPs cannot be reused.
OTPs should be stored as hash, not plain text.
```

---

## 7.3 Session Start Rule

A session can be started only if:

```text
treatment_plan.status = active
session.status = scheduled
Start OTP is valid
Start OTP is visible
Start OTP is not already used
```

After valid Start OTP:

```text
session.status = started
started_at = now()
start OTP status = verified
```

---

## 7.4 First Session Completion Rule

For first session completion:

```text
session.status = started
session.is_first_session = true
First Session Assessment must exist
End OTP must be valid
```

Then:

```text
session.status = completed
completed_at = now()
plan.completed_session_count += 1
commission deduction is triggered
patient receives continuation prompt
```

---

## 7.5 Normal Session Completion Rule

For non-first sessions:

```text
session.status = started
End OTP must be valid
```

Then:

```text
session.status = completed
completed_at = now()
plan.completed_session_count += 1
commission deduction is triggered
```

If all planned sessions are completed:

```text
plan.status = completed
```

unless an extension is pending.

---

## 7.6 Not Fulfilled Rule

A session can become `not_fulfilled` if:

```text
Therapist did not arrive
Patient unavailable
Patient refused OTP/service
Wrong location/contact issue
Technical issue
Admin correction
```

Important:

```text
Commission is not deducted for not_fulfilled sessions.
Therapist unfulfilled count increases only if therapist fault = true.
```

---

## 7.7 Patient Pause Rule

For MVP:

```text
Pause applies to full treatment plan.
Maximum pause duration = 7 days.
System notifies patient on 7th day.
If patient does not respond, system auto-cancels on 8th day.
```

Sessions during pause:

```text
Should be rescheduled using same therapist, same time, same frequency where possible.
If automatic rescheduling is not feasible, admin handles manually.
```

---

## 7.8 Patient Cancellation Rule

Patient can cancel the full treatment plan.

```text
Remaining scheduled sessions are marked cancelled.
Already completed sessions remain completed.
Already deducted commission is not reversed.
```

Patient cannot cancel individual sessions in MVP.

---

## 7.9 Therapist Cannot Directly Cancel

Therapist cannot directly cancel or reschedule sessions/plans.

Therapist can submit:

```text
support request
cancellation request
reschedule request
admin help request
```

Admin decides.

---

# 8. APIs - Internal/System APIs

These are not directly exposed to patient/therapist frontend but used by backend workflows.

---

## 8.1 Create Treatment Plan from Booking

```http
POST /api/v1/internal/treatment-plans/from-booking
```

### Purpose

Called after booking is accepted by therapist or assigned by admin.

### Request

```json
{
  "booking_request_id": "booking-uuid"
}
```

### Validation

```text
booking exists
booking.status = accepted
assigned_therapist_profile_id exists
treatment plan does not already exist for booking
patient exists
therapist exists
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan_id": "plan-uuid",
    "first_session_id": "session-uuid",
    "status": "active"
  }
}
```

### Transaction

```text
1. Lock booking_requests row
2. Validate no treatment_plans already exists for booking
3. Insert treatment_plans
4. Insert treatment_plan_status_history
5. Insert first treatment_sessions row
6. Generate Start OTP and End OTP
7. Insert session_otps
8. Insert session_status_history
9. Update booking_requests.status = assigned
10. Create patient notification
11. Create therapist notification
```

---

# 9. APIs - Patient Side

Base path:

```text
/api/v1/patient/treatment-plans
```

All APIs require:

```text
Role: patient
```

---

## 9.1 List My Treatment Plans

```http
GET /api/v1/patient/treatment-plans?status=active&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "treatment_plan_id": "plan-uuid",
        "plan_code": "TP-20260529-0001",
        "therapy_type_code": "bpt",
        "therapy_fee_amount": 600,
        "therapist": {
          "therapist_profile_id": "therapist-uuid",
          "full_name": "Rahul Sharma",
          "qualification": "bpt"
        },
        "status": "active",
        "planned_session_count": 1,
        "completed_session_count": 0,
        "preferred_start_time": "09:00:00",
        "created_at": "2026-05-29T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 1
    }
  }
}
```

---

## 9.2 Get Treatment Plan Details

```http
GET /api/v1/patient/treatment-plans/{treatment_plan_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan": {
      "id": "plan-uuid",
      "plan_code": "TP-20260529-0001",
      "therapy_type_code": "bpt",
      "therapy_fee_amount": 600,
      "frequency": "daily",
      "preferred_start_time": "09:00:00",
      "planned_session_count": 1,
      "completed_session_count": 0,
      "status": "active"
    },
    "therapist": {
      "therapist_profile_id": "therapist-uuid",
      "full_name": "Rahul Sharma",
      "gender": "male",
      "qualification": "bpt",
      "years_of_experience": 4
    },
    "sessions": [
      {
        "session_id": "session-uuid",
        "session_number": 1,
        "scheduled_date": "2026-06-10",
        "scheduled_start_time": "09:00:00",
        "scheduled_end_time": "10:00:00",
        "is_first_session": true,
        "status": "scheduled"
      }
    ]
  }
}
```

---

## 9.3 List My Sessions

```http
GET /api/v1/patient/sessions?status=scheduled&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "session_id": "session-uuid",
        "session_code": "SES-20260529-0001",
        "treatment_plan_id": "plan-uuid",
        "therapy_type_code": "bpt",
        "therapist_name": "Rahul Sharma",
        "scheduled_date": "2026-06-10",
        "scheduled_start_time": "09:00:00",
        "scheduled_end_time": "10:00:00",
        "status": "scheduled",
        "is_first_session": true
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 1
    }
  }
}
```

---

## 9.4 Get Session Details

```http
GET /api/v1/patient/sessions/{session_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "session": {
      "id": "session-uuid",
      "session_code": "SES-20260529-0001",
      "session_number": 1,
      "scheduled_date": "2026-06-10",
      "scheduled_start_time": "09:00:00",
      "scheduled_end_time": "10:00:00",
      "status": "scheduled",
      "is_first_session": true
    },
    "therapist": {
      "full_name": "Rahul Sharma",
      "qualification": "bpt"
    },
    "otp_visibility": {
      "is_visible": false,
      "visible_from": "2026-06-10T08:30:00+05:30"
    }
  }
}
```

---

## 9.5 Get Session OTPs

```http
GET /api/v1/patient/sessions/{session_id}/otps
```

### Purpose

Returns Start OTP and End OTP only when visible.

### Validation

```text
session belongs to patient
session.status in scheduled/started
current time >= visible_from
OTP status active
```

### Response - Before Visible Time

```json
{
  "success": true,
  "data": {
    "is_visible": false,
    "visible_from": "2026-06-10T08:30:00+05:30",
    "message": "OTPs will be visible 30 minutes before session start time."
  }
}
```

### Response - Visible

```json
{
  "success": true,
  "data": {
    "is_visible": true,
    "start_otp": "123456",
    "end_otp": "654321",
    "session_id": "session-uuid"
  }
}
```

### Security Note

In DB, store OTP hash. Raw OTP can either be encrypted or regenerated/displayed from secure service logic. For MVP, simplest approach is to generate OTP and store encrypted value plus hash, but never expose from DB directly.

---

## 9.6 Pause Treatment Plan

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/pause
```

### Request

```json
{
  "pause_reason": "I am travelling for a few days.",
  "pause_until_date": "2026-06-17"
}
```

### Validation

```text
plan belongs to patient
plan.status = active
pause_until_date <= today + 7 days
no active pause already exists
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan_id": "plan-uuid",
    "status": "paused",
    "pause_until_date": "2026-06-17"
  }
}
```

### Transaction

```text
1. Lock treatment_plan
2. Update treatment_plans.status = paused
3. Set current_pause_started_at and pause_until_date
4. Insert treatment_pause_history
5. Insert treatment_plan_status_history
6. Create pause_day_7_notification job
7. Create pause_expiry_auto_cancel job
8. Notify therapist
```

---

## 9.7 Resume Treatment Plan

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/resume
```

### Request

```json
{
  "resume_note": "I am available again."
}
```

### Validation

```text
plan belongs to patient
plan.status = paused
active pause history exists
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan_id": "plan-uuid",
    "status": "active"
  }
}
```

### Transaction

```text
1. Lock treatment_plan
2. Update plan.status = active
3. Clear current_pause_started_at and pause_until_date
4. Update treatment_pause_history.status = resumed
5. Insert treatment_plan_status_history
6. Reschedule missed sessions if applicable
7. Insert session_reschedule_history rows
8. Notify therapist
```

---

## 9.8 Cancel Treatment Plan

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/cancel
```

### Request

```json
{
  "cancellation_reason_code": "patient_no_longer_needs_treatment",
  "cancellation_reason_text": "I am feeling better now."
}
```

### Validation

```text
plan belongs to patient
plan.status in active/paused
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan_id": "plan-uuid",
    "status": "cancelled",
    "remaining_sessions_cancelled_count": 5
  }
}
```

### Transaction

```text
1. Lock treatment_plan
2. Update treatment_plans.status = cancelled
3. Update remaining scheduled sessions to cancelled
4. Insert treatment_cancellation_logs
5. Insert treatment_plan_status_history
6. Insert session_status_history for cancelled sessions
7. Notify therapist
8. No commission reversal
```

---

# 10. APIs - Therapist Side

Base path:

```text
/api/v1/therapist
```

All APIs require:

```text
Role: therapist
```

---

## 10.1 List My Treatment Plans

```http
GET /api/v1/therapist/treatment-plans?status=active&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "treatment_plan_id": "plan-uuid",
        "plan_code": "TP-20260529-0001",
        "patient_name": "Amit Sharma",
        "therapy_type_code": "bpt",
        "status": "active",
        "planned_session_count": 1,
        "completed_session_count": 0,
        "preferred_start_time": "09:00:00"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 1
    }
  }
}
```

---

## 10.2 Get Treatment Plan Details

```http
GET /api/v1/therapist/treatment-plans/{treatment_plan_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan": {
      "id": "plan-uuid",
      "plan_code": "TP-20260529-0001",
      "therapy_type_code": "bpt",
      "status": "active",
      "planned_session_count": 1,
      "completed_session_count": 0
    },
    "patient": {
      "patient_profile_id": "patient-uuid",
      "full_name": "Amit Sharma",
      "phone_e164": "+919999999999"
    },
    "sessions": [
      {
        "session_id": "session-uuid",
        "session_number": 1,
        "scheduled_date": "2026-06-10",
        "scheduled_start_time": "09:00:00",
        "status": "scheduled"
      }
    ]
  }
}
```

---

## 10.3 List My Sessions

```http
GET /api/v1/therapist/sessions?status=scheduled&date=2026-06-10
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "session_id": "session-uuid",
        "session_code": "SES-20260529-0001",
        "patient_name": "Amit Sharma",
        "therapy_type_code": "bpt",
        "scheduled_date": "2026-06-10",
        "scheduled_start_time": "09:00:00",
        "scheduled_end_time": "10:00:00",
        "status": "scheduled",
        "is_first_session": true,
        "location": {
          "google_maps_url": "https://maps.google.com/?q=12.9716,77.5946"
        }
      }
    ]
  }
}
```

---

## 10.4 Get Session Details

```http
GET /api/v1/therapist/sessions/{session_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "session": {
      "id": "session-uuid",
      "session_code": "SES-20260529-0001",
      "session_number": 1,
      "scheduled_date": "2026-06-10",
      "scheduled_start_time": "09:00:00",
      "scheduled_end_time": "10:00:00",
      "status": "scheduled",
      "is_first_session": true
    },
    "patient": {
      "full_name": "Amit Sharma",
      "phone_e164": "+919999999999"
    },
    "location": {
      "address": "House 12, ABC Road, Bengaluru",
      "latitude": 12.9716,
      "longitude": 77.5946,
      "google_maps_url": "https://maps.google.com/?q=12.9716,77.5946"
    }
  }
}
```

---

## 10.5 Start Session

```http
POST /api/v1/therapist/sessions/{session_id}/start
```

### Request

```json
{
  "start_otp": "123456"
}
```

### Validation

```text
session belongs to therapist
treatment_plan.status = active
session.status = scheduled
start OTP exists
start OTP is active
start OTP is visible
OTP hash matches
OTP not already used
```

### Response

```json
{
  "success": true,
  "data": {
    "session_id": "session-uuid",
    "status": "started",
    "started_at": "2026-06-10T09:02:00+05:30"
  }
}
```

### Transaction

```text
1. Lock treatment_sessions row
2. Validate session and treatment plan
3. Validate Start OTP
4. Update session_otps.status = verified
5. Set session_otps.verified_at
6. Update treatment_sessions.status = started
7. Set started_at
8. Insert session_status_history
9. Create notification if needed
```

---

## 10.6 Submit First Session Assessment

```http
POST /api/v1/therapist/sessions/{session_id}/first-assessment
```

### Request

```json
{
  "condition_summary": "Patient has lower back pain with stiffness.",
  "pain_or_problem_area": "Lower back",
  "initial_assessment_notes": "Pain increases while sitting for long hours.",
  "recommended_session_count": 15,
  "recommended_frequency": "daily",
  "exercise_or_advice_notes": "Basic stretching exercises recommended.",
  "additional_instructions": "Avoid heavy lifting."
}
```

### Validation

```text
session belongs to therapist
session.is_first_session = true
session.status = started
assessment does not already exist
recommended_session_count in 7, 10, 15, 20, 30
recommended_frequency in daily, alternate_day, weekly
```

### Response

```json
{
  "success": true,
  "data": {
    "first_session_assessment_id": "assessment-uuid",
    "session_id": "session-uuid",
    "recommended_session_count": 15,
    "recommended_frequency": "daily"
  }
}
```

### Optional Attachment

Use File/Media module separately, then attach file using:

```text
file_attachments.subject_type = first_session_assessment
file_attachments.subject_id = assessment_id
```

---

## 10.7 Complete Session

```http
POST /api/v1/therapist/sessions/{session_id}/complete
```

### Request

```json
{
  "end_otp": "654321"
}
```

### Validation

```text
session belongs to therapist
treatment_plan.status = active
session.status = started
End OTP exists
End OTP is active
End OTP hash matches
End OTP not already used

If first session:
    first_session_assessment must exist
```

### Response

```json
{
  "success": true,
  "data": {
    "session_id": "session-uuid",
    "status": "completed",
    "completed_at": "2026-06-10T10:02:00+05:30",
    "commission_deduction_triggered": true,
    "is_first_session": true,
    "patient_continuation_prompt_triggered": true
  }
}
```

### Transaction

```text
1. Lock treatment_sessions row
2. Validate treatment plan active
3. Validate End OTP
4. If first session, validate first_session_assessment exists
5. Update session_otps.status = verified
6. Update treatment_sessions.status = completed
7. Set completed_at
8. Update treatment_plans.completed_session_count
9. Insert session_status_history
10. Trigger CommissionService.DeductForCompletedSession()
11. If first session, create continuation prompt notification
12. If all planned sessions completed, mark plan completed
```

### Important Idempotency Rule

`commission_deductions.treatment_session_id` must be unique.

Even if complete session API is retried, commission should not be deducted twice.

---

## 10.8 Request Admin Support

```http
POST /api/v1/therapist/treatment-plans/{treatment_plan_id}/support-requests
```

### Request

```json
{
  "request_type": "reschedule_session",
  "treatment_session_id": "session-uuid",
  "reason": "I am unable to attend this session due to emergency."
}
```

### Request Types

```text
cancel_plan
reschedule_session
admin_help
reassign_request
```

### Response

```json
{
  "success": true,
  "data": {
    "support_request_id": "support-request-uuid",
    "status": "open"
  }
}
```

### Behavior

```text
Therapist cannot directly cancel/reschedule.
Admin receives dashboard notification.
```

---

# 11. APIs - Admin Side

Base path:

```text
/api/v1/admin
```

Requires:

```text
Role: admin or super_admin
```

---

## 11.1 List Treatment Plans

```http
GET /api/v1/admin/treatment-plans?status=active&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "treatment_plan_id": "plan-uuid",
        "plan_code": "TP-20260529-0001",
        "patient_name": "Amit Sharma",
        "therapist_name": "Rahul Sharma",
        "therapy_type_code": "bpt",
        "status": "active",
        "planned_session_count": 1,
        "completed_session_count": 0,
        "created_at": "2026-05-29T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 1
    }
  }
}
```

---

## 11.2 Get Treatment Plan Details

```http
GET /api/v1/admin/treatment-plans/{treatment_plan_id}
```

### Response Includes

```text
plan details
patient summary
therapist summary
sessions
pause history
cancellation history
status history
support requests
```

---

## 11.3 List Sessions

```http
GET /api/v1/admin/sessions?status=not_fulfilled&date=2026-06-10
```

### Filters

```text
status
date
therapist_profile_id
patient_profile_id
treatment_plan_id
therapy_type_code
```

---

## 11.4 Admin Mark Session Not Fulfilled

```http
POST /api/v1/admin/sessions/{session_id}/mark-not-fulfilled
```

### Request

```json
{
  "reason_code": "therapist_did_not_arrive",
  "note": "Patient reported therapist did not visit.",
  "is_therapist_fault": true
}
```

### Validation

```text
session.status in scheduled/started
reason_code required
note required
```

### Response

```json
{
  "success": true,
  "data": {
    "session_id": "session-uuid",
    "status": "not_fulfilled"
  }
}
```

### Transaction

```text
1. Lock treatment_sessions row
2. Update session.status = not_fulfilled
3. Set not_fulfilled_reason_code
4. Set is_therapist_fault
5. Update treatment_plans.not_fulfilled_session_count
6. Insert session_status_history
7. Insert audit_logs
8. Notify patient/therapist
```

---

## 11.5 Admin Override Session Status

```http
PATCH /api/v1/admin/sessions/{session_id}/status
```

### Request

```json
{
  "status": "cancelled",
  "reason": "Admin correction after patient complaint."
}
```

### Rule

Use this only for exceptional cases.

### Validation

```text
reason mandatory
status transition must be allowed or explicitly marked as admin override
```

### Transaction

```text
Update session
Insert session_status_history
Insert audit_logs
Create notification
```

---

## 11.6 Admin Reschedule Session

```http
POST /api/v1/admin/sessions/{session_id}/reschedule
```

### Request

```json
{
  "new_scheduled_date": "2026-06-12",
  "new_scheduled_start_time": "09:00:00",
  "reason": "Patient requested admin support."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "session_id": "session-uuid",
    "old_scheduled_date": "2026-06-10",
    "new_scheduled_date": "2026-06-12",
    "status": "scheduled"
  }
}
```

### Transaction

```text
1. Lock session
2. Validate therapist availability if possible
3. Insert session_reschedule_history
4. Update session date/time
5. Insert session_status_history if status changed
6. Insert audit_logs
7. Notify patient/therapist
```

---

## 11.7 Admin Cancel Treatment Plan

```http
POST /api/v1/admin/treatment-plans/{treatment_plan_id}/cancel
```

### Request

```json
{
  "cancellation_reason_code": "admin_decision",
  "cancellation_reason_text": "Cancelled due to operational issue."
}
```

### Transaction

```text
1. Lock treatment_plan
2. Update treatment_plan.status = cancelled
3. Cancel remaining scheduled sessions
4. Insert treatment_cancellation_logs
5. Insert treatment_plan_status_history
6. Insert session_status_history for cancelled sessions
7. Insert audit_logs
8. Notify patient/therapist
```

---

## 11.8 List Therapist Support Requests

```http
GET /api/v1/admin/therapist-support-requests?status=open
```

---

## 11.9 Review Therapist Support Request

```http
POST /api/v1/admin/therapist-support-requests/{request_id}/review
```

### Request

```json
{
  "decision": "approved",
  "review_note": "Admin will reschedule the session."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "support_request_id": "uuid",
    "status": "approved"
  }
}
```

---

# 12. Background Jobs

## 12.1 `create_treatment_plan_from_booking`

Owner:

```text
Treatment Plan Module
```

Purpose:

```text
Create treatment plan and first session after booking acceptance.
```

---

## 12.2 `mark_session_not_fulfilled`

Purpose:

```text
If session is not started within allowed scheduled-day window, system marks it not_fulfilled.
```

Recommended MVP rule:

```text
If session.status = scheduled and scheduled day has ended, mark not_fulfilled with reason technical/admin review required.
```

Better implementation:

```text
System flags it for admin review first, then admin confirms.
```

For MVP, direct system marking is acceptable if reason is clear.

---

## 12.3 `pause_day_7_notification`

Purpose:

```text
Notify patient on 7th day of pause.
```

---

## 12.4 `pause_expiry_auto_cancel`

Purpose:

```text
Auto-cancel treatment plan on 8th day if patient does not resume/cancel.
```

---

# 13. Notifications

## Patient Notifications

| Event | Notification |
|---|---|
| Treatment plan created | “Your treatment plan has been created.” |
| Session scheduled | “Your session has been scheduled.” |
| OTP visible | Optional, “Your session OTPs are now available.” |
| Session started | Optional |
| Session completed | “Your session is completed.” |
| First session completed | “Your therapist has recommended continuation.” |
| Session not fulfilled | “Your session was marked not fulfilled.” |
| Plan paused/resumed | “Your treatment plan has been paused/resumed.” |
| Plan cancelled | “Your treatment plan has been cancelled.” |

## Therapist Notifications

| Event | Notification |
|---|---|
| Treatment plan assigned | “A treatment plan has been assigned to you.” |
| Session scheduled | “A session has been scheduled.” |
| Plan paused/resumed by patient | Notify therapist |
| Plan cancelled by patient/admin | Notify therapist |
| Support request reviewed | Notify therapist |

## Admin Dashboard Notifications

| Event | Notification |
|---|---|
| Therapist support request created | Dashboard indicator |
| Session marked not fulfilled | Dashboard indicator |
| Pause expired auto-cancel | Dashboard indicator |
| Session override needed | Dashboard indicator |

---

# 14. Audit Logs

Create audit logs for:

```text
admin session status override
admin mark session not fulfilled
admin session reschedule
admin treatment plan cancellation
admin treatment plan reassignment later
pause auto-cancel by system
support request admin decision
```

No audit log needed for normal therapist Start OTP / End OTP flow because `session_status_history` already records it.

---

# 15. Error Codes

| Error Code | Meaning |
|---|---|
| `TREATMENT_PLAN_NOT_FOUND` | Treatment plan does not exist. |
| `TREATMENT_PLAN_ACCESS_DENIED` | User cannot access this plan. |
| `INVALID_TREATMENT_PLAN_STATUS` | Action not allowed in current plan status. |
| `SESSION_NOT_FOUND` | Session does not exist. |
| `SESSION_ACCESS_DENIED` | User cannot access this session. |
| `INVALID_SESSION_STATUS` | Action not allowed in current session status. |
| `OTP_NOT_VISIBLE_YET` | OTP is not visible to patient yet. |
| `INVALID_START_OTP` | Start OTP is incorrect. |
| `INVALID_END_OTP` | End OTP is incorrect. |
| `OTP_ALREADY_USED` | OTP already verified. |
| `OTP_EXPIRED` | OTP expired. |
| `FIRST_ASSESSMENT_REQUIRED` | First-session assessment missing before completion. |
| `FIRST_ASSESSMENT_ALREADY_EXISTS` | Assessment already submitted. |
| `INVALID_RECOMMENDED_SESSION_COUNT` | Recommended count not allowed. |
| `INVALID_FREQUENCY` | Frequency invalid. |
| `PAUSE_DURATION_EXCEEDED` | Pause exceeds 7-day limit. |
| `ACTIVE_PAUSE_ALREADY_EXISTS` | Plan is already paused. |
| `CANCELLATION_REASON_REQUIRED` | Cancellation reason missing. |
| `ADMIN_REASON_REQUIRED` | Admin override reason missing. |

---

# 16. Service Layer Design

Recommended services:

```text
TreatmentPlanService
  - CreateFromBooking(ctx, bookingID)
  - ListPatientPlans(ctx, patientUserID, filters)
  - GetPatientPlan(ctx, patientUserID, planID)
  - ListTherapistPlans(ctx, therapistUserID, filters)
  - GetTherapistPlan(ctx, therapistUserID, planID)
  - ListAdminPlans(ctx, filters)
  - GetAdminPlan(ctx, planID)
  - CompletePlanIfEligible(ctx, planID)
  - CancelPlan(ctx, actorUserID, planID, req)

SessionService
  - ListPatientSessions(ctx, patientUserID, filters)
  - GetPatientSession(ctx, patientUserID, sessionID)
  - ListTherapistSessions(ctx, therapistUserID, filters)
  - GetTherapistSession(ctx, therapistUserID, sessionID)
  - StartSession(ctx, therapistUserID, sessionID, startOTP)
  - CompleteSession(ctx, therapistUserID, sessionID, endOTP)
  - MarkNotFulfilled(ctx, adminUserID, sessionID, req)
  - RescheduleSession(ctx, adminUserID, sessionID, req)

SessionOTPService
  - GenerateSessionOTPs(ctx, sessionID)
  - GetPatientVisibleOTPs(ctx, patientUserID, sessionID)
  - VerifyStartOTP(ctx, sessionID, otp)
  - VerifyEndOTP(ctx, sessionID, otp)

FirstSessionAssessmentService
  - SubmitAssessment(ctx, therapistUserID, sessionID, req)
  - GetAssessment(ctx, actorUserID, sessionID)

TreatmentPauseService
  - PausePlan(ctx, patientUserID, planID, req)
  - ResumePlan(ctx, patientUserID, planID, req)
  - HandlePauseDay7Notification(ctx, pauseID)
  - HandlePauseExpiryAutoCancel(ctx, pauseID)

TherapistSupportRequestService
  - CreateSupportRequest(ctx, therapistUserID, planID, req)
  - ListAdminSupportRequests(ctx, filters)
  - ReviewSupportRequest(ctx, adminUserID, requestID, req)
```

---

# 17. Repositories

```text
TreatmentPlanRepository
TreatmentPlanStatusHistoryRepository
TreatmentSessionRepository
SessionOTPRepository
SessionStatusHistoryRepository
FirstSessionAssessmentRepository
TreatmentPauseRepository
SessionRescheduleHistoryRepository
TreatmentCancellationLogRepository
TherapistSupportRequestRepository
BookingRequestRepository
NotificationRepository
AuditRepository
BackgroundJobRepository
ConfigRepository
```

---

# 18. API Permission Rules

| API | Role |
|---|---|
| Patient list/get plans | patient |
| Patient list/get sessions | patient |
| Patient get session OTPs | patient |
| Patient pause/resume/cancel plan | patient |
| Therapist list/get plans | therapist |
| Therapist list/get sessions | therapist |
| Therapist start session | therapist |
| Therapist submit first assessment | therapist |
| Therapist complete session | therapist |
| Therapist create support request | therapist |
| Admin list/get plans/sessions | admin/super_admin |
| Admin mark not fulfilled | admin/super_admin |
| Admin override session status | admin/super_admin |
| Admin reschedule session | admin/super_admin |
| Admin cancel treatment plan | admin/super_admin |
| Admin review support request | admin/super_admin |

---

# 19. Important Transaction Boundaries

## 19.1 Session Completion Transaction

This is the most important transaction.

```text
Lock session
Validate status
Validate OTP
Validate first assessment if first session
Mark OTP verified
Mark session completed
Update plan completed count
Insert status history
Trigger commission deduction
Create continuation notification if first session
Complete plan if all sessions done
```

## 19.2 Treatment Plan Cancellation Transaction

```text
Lock plan
Update plan cancelled
Cancel remaining scheduled sessions
Insert cancellation log
Insert plan status history
Insert session status history
Notify patient/therapist
Audit if admin/system
```

## 19.3 Pause Transaction

```text
Lock plan
Update plan paused
Insert pause history
Insert status history
Create pause jobs
Notify therapist
```

## 19.4 Resume Transaction

```text
Lock plan
Update plan active
Update pause history
Reschedule sessions if needed
Insert reschedule history
Notify therapist/patient
```

---

# 20. MVP Implementation Order

Recommended implementation order:

```text
1. Internal create treatment plan from booking
2. Session and OTP generation
3. Patient list/get plans and sessions
4. Therapist list/get plans and sessions
5. Patient get visible OTPs
6. Therapist start session
7. Therapist submit first-session assessment
8. Therapist complete session
9. Commission deduction trigger integration
10. Admin list/get plans and sessions
11. Admin mark not fulfilled
12. Patient cancel treatment plan
13. Patient pause/resume treatment plan
14. Admin reschedule/cancel session or plan
15. Therapist support request
16. Pause expiry jobs
```

---

# 21. Final Recommendation

This module should be implemented with strong transaction safety.

The most important rules are:

```text
Treatment plan is created only after booking acceptance/assignment.
Each session has separate Start OTP and End OTP.
OTPs are visible only to patient.
Therapist starts/completes session using OTP.
First session cannot be completed without assessment.
Commission is triggered only after session completion.
Not fulfilled sessions do not trigger commission.
Pause/cancel affects full treatment plan, not individual patient-selected sessions.
Admin overrides must be audited.
```

Next recommended module:

```text
Step 3D.5 - Extension Request Module LLD + APIs
```

This should cover continuation after first session and later treatment extension with the same therapist.