# Step 3D.5 - Extension Request Module LLD + APIs

## 1. Module Purpose

The **Extension Request Module** manages continuation of treatment after the first session or near the end of an active treatment plan.

This module handles:

```text
Therapist recommends more sessions
        ↓
Patient accepts/modifies/declines
        ↓
Extension request is created
        ↓
Same therapist accepts/rejects
        ↓
If accepted, new sessions are appended to the same treatment plan
```

Important rule:

```text
Therapist can recommend additional sessions, but therapist cannot extend the treatment plan alone.

Patient confirmation is mandatory.
```

---

# 2. Scope

## In Scope

```text
Patient continuation prompt after first session
Patient accepts therapist recommendation
Patient modifies recommendation
Patient declines continuation
Extension request creation
Extension request sent to same therapist
Therapist accept/reject extension
Extension request expiry
Append new sessions after therapist acceptance
Extension status history
Notifications for patient/therapist/admin
```

## Out of Scope

```text
Automatic rematching if therapist rejects extension
New therapist assignment through extension flow
Patient payment
Commission deduction
Therapist direct extension without patient approval
Custom session count in MVP
```

If therapist rejects extension, patient should create a **new booking request**.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Patient | Accepts, modifies, or declines continuation. |
| Therapist | Recommends sessions after first session and accepts/rejects extension request. |
| Admin | Views extension requests and may support exceptional cases. |
| System | Creates extension request, manages expiry, appends sessions after acceptance, sends notifications. |

---

# 4. Tables Used

## Owned by Extension Module

```text
treatment_extension_requests
treatment_extension_status_history
```

## Read from Other Modules

```text
treatment_plans
treatment_sessions
first_session_assessments
therapist_profiles
patient_profiles
therapist_commission_balances
app_configs
```

## Writes to Other Modules

```text
treatment_sessions
session_otps
session_status_history
treatment_plans
notifications
background_jobs
audit_logs, only for admin actions
```

---

# 5. Extension Request Status Lifecycle

## Statuses

```text
requested
pending_therapist_response
accepted
rejected
expired
cancelled
sessions_appended
```

## Status Meaning

| Status | Meaning |
|---|---|
| `requested` | Extension request created by patient. |
| `pending_therapist_response` | Request sent to same therapist. |
| `accepted` | Therapist accepted extension request. |
| `rejected` | Therapist rejected extension request. |
| `expired` | Therapist did not respond before expiry. |
| `cancelled` | Patient/admin cancelled request before therapist response. |
| `sessions_appended` | New sessions successfully appended to treatment plan. |

## Lifecycle

```text
requested
   ↓
pending_therapist_response
   ↓ accept
accepted
   ↓ append sessions
sessions_appended

pending_therapist_response
   ↓ reject
rejected

pending_therapist_response
   ↓ timeout
expired

requested / pending_therapist_response
   ↓ cancel
cancelled
```

---

# 6. Core Business Rules

## 6.1 Extension Is Always for Same Therapist

For MVP:

```text
Extension request is always sent to the therapist currently assigned to the treatment plan.
```

No automatic search for another therapist.

---

## 6.2 Patient Confirmation Is Mandatory

Even if therapist recommends 15 sessions:

```text
Patient must accept or modify the recommendation.
```

No extra sessions should be created directly from therapist recommendation.

---

## 6.3 Allowed Extension Session Counts

For MVP:

```text
7, 10, 15, 20, 30
```

Custom count is not allowed in MVP.

---

## 6.4 Allowed Frequency

```text
daily
alternate_day
weekly
```

---

## 6.5 Extension Can Be Requested When

Extension is allowed if:

```text
treatment_plan.status = active
OR treatment_plan.status = completed and recently completed
```

Recommended MVP rule:

```text
Allow extension after first session completion and before/after the last session, as long as the plan is active or recently completed.
```

For “recently completed”, use config later if needed:

```text
extension_allowed_after_completion_days = 3
```

Optional config, not mandatory for MVP.

---

## 6.6 Therapist Must Have Sufficient Balance to Accept

Therapist cannot accept extension if:

```text
commission balance < minimum_active_balance_threshold
```

Reason:

```text
Extension creates new future sessions, so it follows new-booking eligibility rules.
```

---

## 6.7 Therapist Response Expiry

Default:

```text
12 hours
```

From config:

```text
extension_request_expiry_hours = 12
```

If therapist does not respond:

```text
extension_request.status = expired
patient is asked to create a new booking
```

---

## 6.8 If Therapist Rejects

If therapist rejects:

```text
extension_request.status = rejected
treatment_plan is marked completed if no more sessions remain
patient is asked to create a new booking
```

No automatic rematching in MVP.

---

# 7. First Session Continuation Flow

This flow starts after first session completion.

## Step 1: Therapist submits first-session assessment

This is handled in Treatment Plan & Session Module.

Assessment includes:

```text
recommended_session_count
recommended_frequency
assessment notes
exercise/advice notes
```

---

## Step 2: Patient receives continuation prompt

Patient sees:

```text
Your therapist has recommended 15 more sessions with daily frequency.
Do you want to continue treatment with this therapist?
```

Options:

```text
Yes, continue
Modify request
No, do not continue
```

---

## Step 3A: Patient selects Yes

System creates extension request using therapist recommendation.

---

## Step 3B: Patient selects Modify

Patient can change:

```text
session count
frequency
preferred start date
```

Then system creates extension request.

---

## Step 3C: Patient selects No

System marks plan as completed if no more sessions remain.

Patient may be guided to create a new booking.

---

# 8. APIs - Patient Side

Base path:

```text
/api/v1/patient
```

All APIs require:

```text
Role: patient
```

---

## 8.1 Get Continuation Prompt

```http
GET /api/v1/patient/treatment-plans/{treatment_plan_id}/continuation-prompt
```

### Purpose

Returns therapist recommendation after first session.

### Validation

```text
plan belongs to patient
first session is completed
first_session_assessment exists
no active extension request already exists
```

### Response

```json
{
  "success": true,
  "data": {
    "has_prompt": true,
    "treatment_plan_id": "plan-uuid",
    "first_session_assessment_id": "assessment-uuid",
    "therapist": {
      "therapist_profile_id": "therapist-uuid",
      "full_name": "Rahul Sharma",
      "qualification": "bpt"
    },
    "recommendation": {
      "recommended_session_count": 15,
      "recommended_frequency": "daily",
      "additional_instructions": "Avoid heavy lifting."
    },
    "allowed_session_counts": [7, 10, 15, 20, 30],
    "allowed_frequencies": ["daily", "alternate_day", "weekly"]
  }
}
```

### Response - No Prompt

```json
{
  "success": true,
  "data": {
    "has_prompt": false,
    "reason": "No continuation prompt available."
  }
}
```

---

## 8.2 Accept Therapist Recommendation

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/extensions/accept-recommendation
```

### Request

```json
{
  "preferred_start_date": "2026-06-12"
}
```

### Behavior

Uses:

```text
recommended_session_count
recommended_frequency
```

from `first_session_assessments`.

### Response

```json
{
  "success": true,
  "data": {
    "extension_request_id": "extension-uuid",
    "status": "pending_therapist_response",
    "requested_session_count": 15,
    "requested_frequency": "daily",
    "expires_at": "2026-06-10T22:00:00+05:30"
  }
}
```

### Transaction

```text
1. Validate patient owns plan
2. Validate first-session assessment exists
3. Validate no active extension request exists
4. Insert treatment_extension_requests
5. Insert treatment_extension_status_history
6. Create therapist notification
7. Create extension expiry background job
```

---

## 8.3 Modify and Submit Extension Request

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/extensions
```

### Request

```json
{
  "requested_session_count": 10,
  "requested_frequency": "alternate_day",
  "preferred_start_date": "2026-06-12",
  "patient_note": "I prefer alternate day sessions due to work schedule."
}
```

### Validation

```text
plan belongs to patient
requested_session_count in 7, 10, 15, 20, 30
requested_frequency in daily, alternate_day, weekly
preferred_start_date cannot be in past
same therapist exists
no active extension request already exists
```

### Response

```json
{
  "success": true,
  "data": {
    "extension_request_id": "extension-uuid",
    "extension_code": "EXT-20260529-0001",
    "status": "pending_therapist_response",
    "requested_session_count": 10,
    "requested_frequency": "alternate_day",
    "expires_at": "2026-06-10T22:00:00+05:30"
  }
}
```

### Transaction

```text
1. Lock treatment_plan
2. Validate extension is allowed
3. Insert treatment_extension_requests
4. Insert treatment_extension_status_history
5. Create therapist notification
6. Create expiry background job
```

---

## 8.4 Decline Continuation

```http
POST /api/v1/patient/treatment-plans/{treatment_plan_id}/extensions/decline
```

### Request

```json
{
  "reason": "I do not want to continue now.",
  "patient_unhappy_with_therapist": false
}
```

### Response

```json
{
  "success": true,
  "data": {
    "treatment_plan_id": "plan-uuid",
    "status": "completed"
  }
}
```

### Behavior

If no remaining sessions:

```text
mark treatment plan completed
```

If sessions still remain:

```text
do not complete plan
only record decline as metadata/notification if needed
```

For MVP, this API is mostly useful after first session where only one session exists.

---

## 8.5 List My Extension Requests

```http
GET /api/v1/patient/extensions?status=pending_therapist_response&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "extension_request_id": "extension-uuid",
        "extension_code": "EXT-20260529-0001",
        "treatment_plan_id": "plan-uuid",
        "therapist_name": "Rahul Sharma",
        "requested_session_count": 15,
        "requested_frequency": "daily",
        "preferred_start_date": "2026-06-12",
        "status": "pending_therapist_response",
        "expires_at": "2026-06-10T22:00:00+05:30"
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

## 8.6 Cancel Extension Request

```http
POST /api/v1/patient/extensions/{extension_request_id}/cancel
```

### Request

```json
{
  "reason": "I changed my mind."
}
```

### Allowed Statuses

```text
requested
pending_therapist_response
```

### Response

```json
{
  "success": true,
  "data": {
    "extension_request_id": "extension-uuid",
    "status": "cancelled"
  }
}
```

### Transaction

```text
1. Lock extension request
2. Validate patient owns extension
3. Update status = cancelled
4. Insert status history
5. Notify therapist
```

---

# 9. APIs - Therapist Side

Base path:

```text
/api/v1/therapist/extensions
```

All APIs require:

```text
Role: therapist
```

---

## 9.1 List My Extension Requests

```http
GET /api/v1/therapist/extensions?status=pending_therapist_response&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "extension_request_id": "extension-uuid",
        "extension_code": "EXT-20260529-0001",
        "patient_name": "Amit Sharma",
        "treatment_plan_id": "plan-uuid",
        "requested_session_count": 15,
        "requested_frequency": "daily",
        "preferred_start_date": "2026-06-12",
        "status": "pending_therapist_response",
        "expires_at": "2026-06-10T22:00:00+05:30"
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

## 9.2 Get Extension Request Details

```http
GET /api/v1/therapist/extensions/{extension_request_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "extension_request": {
      "id": "extension-uuid",
      "extension_code": "EXT-20260529-0001",
      "requested_session_count": 15,
      "requested_frequency": "daily",
      "preferred_start_date": "2026-06-12",
      "status": "pending_therapist_response",
      "expires_at": "2026-06-10T22:00:00+05:30"
    },
    "patient": {
      "patient_profile_id": "patient-uuid",
      "full_name": "Amit Sharma"
    },
    "treatment_plan": {
      "id": "plan-uuid",
      "therapy_type_code": "bpt",
      "completed_session_count": 1,
      "planned_session_count": 1
    },
    "source_recommendation": {
      "recommended_session_count": 15,
      "recommended_frequency": "daily"
    }
  }
}
```

---

## 9.3 Accept Extension Request

```http
POST /api/v1/therapist/extensions/{extension_request_id}/accept
```

### Request

```json
{}
```

### Validation

```text
extension belongs to therapist
extension.status = pending_therapist_response
expires_at > now()
treatment_plan.status in active/completed
therapist onboarding_status = approved
therapist operational_status = active
therapist balance >= minimum_active_balance_threshold
```

### Response

```json
{
  "success": true,
  "data": {
    "extension_request_id": "extension-uuid",
    "status": "sessions_appended",
    "sessions_appended_count": 15,
    "treatment_plan_status": "active"
  }
}
```

### Transaction

```text
1. Lock extension request
2. Lock treatment plan
3. Validate therapist and plan eligibility
4. Update extension_request.status = accepted
5. Insert extension status history
6. Generate future session schedule
7. Insert treatment_sessions
8. Insert session_otps for each session
9. Insert session_status_history for each session
10. Update treatment_plans.planned_session_count
11. Set treatment_plans.status = active
12. Update extension_request.status = sessions_appended
13. Insert final extension status history
14. Notify patient
```

### Important Note

For MVP, `accepted` and `sessions_appended` can happen in the same transaction.

---

## 9.4 Reject Extension Request

```http
POST /api/v1/therapist/extensions/{extension_request_id}/reject
```

### Request

```json
{
  "reason": "I am not available for the requested schedule."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "extension_request_id": "extension-uuid",
    "status": "rejected"
  }
}
```

### Transaction

```text
1. Lock extension request
2. Validate therapist owns request
3. Update status = rejected
4. Store therapist_response_reason
5. Insert status history
6. If no remaining sessions, mark treatment plan completed
7. Notify patient
```

---

# 10. APIs - Admin Side

Base path:

```text
/api/v1/admin/extensions
```

Requires:

```text
Role: admin or super_admin
```

---

## 10.1 List Extension Requests

```http
GET /api/v1/admin/extensions?status=pending_therapist_response&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "extension_request_id": "extension-uuid",
        "extension_code": "EXT-20260529-0001",
        "patient_name": "Amit Sharma",
        "therapist_name": "Rahul Sharma",
        "requested_session_count": 15,
        "requested_frequency": "daily",
        "preferred_start_date": "2026-06-12",
        "status": "pending_therapist_response",
        "expires_at": "2026-06-10T22:00:00+05:30"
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

## 10.2 Get Extension Request Details

```http
GET /api/v1/admin/extensions/{extension_request_id}
```

### Response Includes

```text
extension details
patient summary
therapist summary
treatment plan summary
source assessment if available
status history
```

---

## 10.3 Admin Cancel Extension Request

```http
POST /api/v1/admin/extensions/{extension_request_id}/cancel
```

### Request

```json
{
  "reason": "Cancelled due to admin correction."
}
```

### Allowed Statuses

```text
requested
pending_therapist_response
```

### Transaction

```text
1. Lock extension request
2. Update status = cancelled
3. Insert status history
4. Insert audit_logs
5. Notify patient and therapist
```

---

## 10.4 Admin Force Expire Extension Request

Optional for MVP.

```http
POST /api/v1/admin/extensions/{extension_request_id}/expire
```

Useful when request is stuck.

Requires reason and audit log.

---

# 11. Session Generation for Extension

When therapist accepts extension, the system appends sessions.

## Inputs

```text
treatment_plan_id
requested_session_count
requested_frequency
preferred_start_date
preferred_start_time from treatment_plan
standard_session_duration_minutes from treatment_plan/app_config
```

## Frequency Rules

### Daily

```text
Create sessions every day from preferred_start_date
```

### Alternate Day

```text
Create sessions every 2 days
```

### Weekly

```text
Create sessions every 7 days
```

## Session Numbering

If treatment plan already has 1 completed session:

```text
new sessions start from session_number = 2
```

If plan has 10 existing sessions:

```text
new sessions start from session_number = 11
```

## Created Sessions

For each new session:

```text
status = scheduled
is_first_session = false
scheduled_date = generated date
scheduled_start_time = treatment_plan.preferred_start_time
scheduled_end_time = start_time + duration
```

Generate:

```text
Start OTP
End OTP
```

for every session.

---

# 12. Extension Expiry Background Job

## Job Type

```text
extension_request_expiry_check
```

## Trigger

Created when extension request is submitted.

Runs at:

```text
extension_request.expires_at
```

## Behavior

```text
1. Lock extension request
2. If status still pending_therapist_response:
      set status = expired
      insert status history
      notify patient
      if treatment plan has no remaining sessions:
          mark treatment plan completed
```

---

# 13. Notifications

## Patient Notifications

| Event | Notification |
|---|---|
| Extension request sent | “Your continuation request has been sent to therapist.” |
| Therapist accepted extension | “Your therapist accepted the continuation request.” |
| Therapist rejected extension | “Your therapist is unavailable for continuation.” |
| Extension expired | “Your therapist did not respond. Please create a new booking if needed.” |
| Extension cancelled | “Your extension request has been cancelled.” |

## Therapist Notifications

| Event | Notification |
|---|---|
| New extension request | “Patient requested continuation of treatment.” |
| Extension cancelled by patient/admin | “Extension request was cancelled.” |

## Admin Dashboard Notifications

| Event | Notification |
|---|---|
| Extension rejected | Optional dashboard indicator |
| Extension expired | Optional dashboard indicator |
| Extension stuck/error | Dashboard indicator |

---

# 14. Audit Logs

Normally patient/therapist extension actions do not require audit logs because status history captures them.

Create audit logs for:

```text
admin cancels extension request
admin force expires extension request
admin corrects extension status
admin manually appends sessions, if supported later
```

---

# 15. Error Codes

| Error Code | Meaning |
|---|---|
| `EXTENSION_NOT_FOUND` | Extension request does not exist. |
| `EXTENSION_ACCESS_DENIED` | User cannot access this extension. |
| `EXTENSION_NOT_ALLOWED` | Extension cannot be created for this plan. |
| `ACTIVE_EXTENSION_EXISTS` | Another active extension request already exists. |
| `INVALID_EXTENSION_STATUS` | Action not allowed in current extension status. |
| `INVALID_SESSION_COUNT` | Requested session count not allowed. |
| `INVALID_FREQUENCY` | Requested frequency invalid. |
| `INVALID_START_DATE` | Preferred start date invalid. |
| `FIRST_ASSESSMENT_NOT_FOUND` | No first-session assessment exists. |
| `THERAPIST_BALANCE_LOW` | Therapist balance below threshold. |
| `THERAPIST_NOT_ELIGIBLE` | Therapist is not approved/active/eligible. |
| `EXTENSION_EXPIRED` | Therapist response window expired. |
| `SESSION_APPEND_FAILED` | Failed to append sessions. |

---

# 16. Important Transactions

## 16.1 Create Extension Request

```text
Lock treatment_plan
Validate extension allowed
Validate no active extension exists
Insert treatment_extension_requests
Insert treatment_extension_status_history
Create therapist notification
Create expiry background job
```

---

## 16.2 Therapist Accepts Extension

```text
Lock extension request
Lock treatment plan
Validate extension status
Validate therapist eligibility and balance
Update extension status = accepted
Generate sessions
Insert treatment_sessions
Insert session_otps
Insert session_status_history
Update treatment_plans.planned_session_count
Set treatment_plan.status = active if completed
Update extension status = sessions_appended
Insert status history
Notify patient
```

---

## 16.3 Therapist Rejects Extension

```text
Lock extension request
Update status = rejected
Store rejection reason
Insert status history
If no remaining sessions, mark plan completed
Notify patient
```

---

## 16.4 Extension Expiry

```text
Lock extension request
If still pending:
    update status = expired
    insert status history
    mark plan completed if applicable
    notify patient
```

---

# 17. Service Layer Design

Recommended services:

```text
ExtensionService
  - GetContinuationPrompt(ctx, patientUserID, planID)
  - AcceptRecommendation(ctx, patientUserID, planID, req)
  - CreateModifiedExtension(ctx, patientUserID, planID, req)
  - DeclineContinuation(ctx, patientUserID, planID, req)
  - ListPatientExtensions(ctx, patientUserID, filters)
  - CancelPatientExtension(ctx, patientUserID, extensionID, req)

TherapistExtensionService
  - ListTherapistExtensions(ctx, therapistUserID, filters)
  - GetTherapistExtension(ctx, therapistUserID, extensionID)
  - AcceptExtension(ctx, therapistUserID, extensionID)
  - RejectExtension(ctx, therapistUserID, extensionID, req)

AdminExtensionService
  - ListExtensions(ctx, filters)
  - GetExtensionDetails(ctx, extensionID)
  - CancelExtension(ctx, adminUserID, extensionID, req)
  - ForceExpireExtension(ctx, adminUserID, extensionID, req)

ExtensionSessionGenerator
  - GenerateSessions(ctx, plan, extensionRequest)
```

Repositories:

```text
TreatmentExtensionRepository
TreatmentExtensionStatusHistoryRepository
TreatmentPlanRepository
TreatmentSessionRepository
SessionOTPRepository
FirstSessionAssessmentRepository
TherapistBalanceRepository
TherapistProfileRepository
NotificationRepository
BackgroundJobRepository
AuditRepository
ConfigRepository
```

---

# 18. API Permission Rules

| API | Role |
|---|---|
| Get continuation prompt | patient |
| Accept recommendation | patient |
| Create modified extension | patient |
| Decline continuation | patient |
| List patient extensions | patient |
| Cancel patient extension | patient |
| List therapist extensions | therapist |
| Get therapist extension | therapist |
| Accept extension | therapist |
| Reject extension | therapist |
| List admin extensions | admin/super_admin |
| Get admin extension details | admin/super_admin |
| Admin cancel extension | admin/super_admin |
| Admin force expire extension | admin/super_admin |

---

# 19. MVP Implementation Order

Recommended build order:

```text
1. Get continuation prompt
2. Patient accept therapist recommendation
3. Patient modify and submit extension
4. Therapist list/get extension requests
5. Therapist accept extension
6. Session generation and OTP creation after acceptance
7. Therapist reject extension
8. Extension expiry background job
9. Patient list/cancel extension requests
10. Admin list/get/cancel extension requests
11. Notifications and status history
```

---

# 20. Final Recommendation

Keep the extension flow simple and controlled:

```text
Therapist recommends.
Patient confirms or modifies.
Same therapist accepts.
System appends sessions.
If therapist rejects/expires, patient creates a new booking.
No automatic rematching in MVP.
```

The most important implementation rules are:

```text
Do not create sessions until therapist accepts extension.
Do not allow custom session count in MVP.
Do not allow therapist to extend alone.
Do not allow extension acceptance if therapist balance is below threshold.
Do not create a new treatment plan for extension; append sessions to same treatment plan.
```

Next recommended module:

```text
Step 3D.6 - Payment / Commission Module LLD + APIs
```