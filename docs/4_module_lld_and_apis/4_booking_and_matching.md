# Step 3D.3 - Booking & Matching Module LLD + APIs

## 1. Module Purpose

The **Booking & Matching Module** manages the flow from:

```text
Patient creates a treatment booking request
        ↓
Backend finds eligible therapists
        ↓
Therapists are notified one by one
        ↓
Therapist accepts/rejects/times out
        ↓
Booking is assigned or moved to admin fallback
```

Important rule:

```text
Booking request is not a treatment plan.
Treatment plan is created only after therapist acceptance or admin manual assignment.
```

---

# 2. Scope

## In Scope

This module handles:

```text
Patient booking request creation
Booking request status lifecycle
Therapist eligibility filtering
Therapist sorting
Async matching workflow
20-second therapist alert
Therapist accept/reject
Therapist timeout
2N retry logic
Admin fallback when matching fails
Admin manual assignment
Booking cancellation before assignment
Booking status history
Matching attempt tracking
Notifications for booking-related events
Audit logs for admin override/manual assignment
```

## Out of Scope

This module does not directly own:

```text
Treatment plan creation
Session creation
Session OTP generation
Commission deduction
Therapist onboarding approval
Therapist recharge/payment
Patient profile management
Therapist availability management
```

But it reads data from those modules.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Patient | Creates booking request, views booking status, cancels request before assignment. |
| Therapist | Receives booking alert, accepts/rejects within 20 seconds. |
| Admin | Views bookings, manually assigns therapist when matching fails. |
| System / Worker | Runs matching, sends alerts, handles timeout, retries, and fallback. |

---

# 4. Tables Used

## Owned by Booking & Matching Module

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
booking_request_status_history
```

## Read from Other Modules

```text
patient_profiles
patient_locations
therapist_profiles
therapist_therapy_types
therapist_availability_windows
therapist_commission_balances
treatment_sessions
app_configs
therapy_types
```

## Writes/Triggers to Other Foundation Tables

```text
background_jobs
notifications
notification_delivery_attempts
audit_logs
idempotency_keys
```

## Triggers Next Workflow

```text
create_treatment_plan_from_booking
```

The actual `treatment_plans` and `treatment_sessions` are created by the Treatment Plan module.

---

# 5. Booking Status Lifecycle

## Booking Request Statuses

```text
requested
matching
pending_therapist_response
accepted
admin_intervention_required
assigned
cancelled
expired
```

## Status Meaning

| Status | Meaning |
|---|---|
| `requested` | Patient submitted booking request. |
| `matching` | Backend matching workflow is running. |
| `pending_therapist_response` | One therapist is currently being asked to accept/reject. |
| `accepted` | Therapist accepted or admin selected therapist. Treatment plan creation can start. |
| `admin_intervention_required` | Matching failed after all attempts. Admin must manually assign. |
| `assigned` | Treatment plan creation workflow succeeded. |
| `cancelled` | Patient/admin cancelled before assignment. |
| `expired` | Booking request expired before assignment. Optional for MVP. |

---

# 6. Matching Attempt Status Lifecycle

## Attempt Statuses

```text
created
notified
accepted
rejected
timed_out
skipped
cancelled
failed
```

## Status Meaning

| Status | Meaning |
|---|---|
| `created` | Attempt row created but therapist not yet notified. |
| `notified` | Therapist has been notified and 20-second timer started. |
| `accepted` | Therapist accepted. |
| `rejected` | Therapist rejected. |
| `timed_out` | Therapist did not respond within 20 seconds. |
| `skipped` | Attempt skipped due to therapist becoming ineligible before notification. |
| `cancelled` | Booking was cancelled before attempt completed. |
| `failed` | Notification or workflow failed unexpectedly. |

---

# 7. Core Business Rules

## 7.1 Patient Creates Treatment Booking Request

Patient submits:

```text
therapy_type_code
patient_gender
therapist_gender_preference
preferred_session_date
preferred_start_time
symptoms, optional
patient_location_id
```

System copies snapshots into `booking_requests`:

```text
therapy_fee_amount
location_address_snapshot
location_latitude
location_longitude
```

This protects historical booking data if fee/location changes later.

---

## 7.2 First Booking Creates Only One Initial Session

The booking request does **not** directly create a session.

After therapist acceptance/admin assignment:

```text
Booking accepted
  ↓
Treatment Plan Module creates treatment plan
  ↓
Treatment Plan Module creates first session
```

---

## 7.3 Matching Is Async

The patient API should return quickly.

The API should not wait while therapists are notified.

Flow:

```text
Patient creates booking
  ↓
API returns “finding therapist”
  ↓
background job runs matching
  ↓
patient receives notification when therapist is assigned/admin fallback happens
```

---

## 7.4 Therapist Is Notified One at a Time

Do not notify all therapists together.

For each therapist:

```text
Notify therapist
Wait 20 seconds
If accepted → stop matching
If rejected/time out → move to next therapist
```

---

## 7.5 2N Retry Logic

If there are `N` matched therapists:

```text
Round 1: notify therapist 1 to N
Round 2: notify therapist 1 to N again
```

Total maximum attempts:

```text
2N
```

Same therapist should not be notified twice in the same round.

---

## 7.6 Matching Radius

MVP radius strategy:

```text
Try therapists within 5 km
Then 6 km
Then 7 km
If no therapist accepts within 7 km → admin intervention
```

No zone-based fallback in MVP.

---

## 7.7 Therapist Eligibility

A therapist is eligible only if:

```text
onboarding_status = approved
operational_status = active
not suspended
supports requested therapy type
matches gender rule
has sufficient commission balance
has availability at requested time
has no overlapping scheduled session
is within configured distance
```

---

# 8. Matching Algorithm - MVP Version

## Step 1: Load Booking Request

Required booking data:

```text
therapy_type_code
patient_gender
therapist_gender_preference
preferred_session_date
preferred_start_time
location_latitude
location_longitude
```

---

## Step 2: Load Config

From `app_configs`:

```text
matching_radius_km_list = [5, 6, 7]
matching_retry_rounds = 2
therapist_alert_timeout_seconds = 20
standard_session_duration_minutes = 60
minimum_active_balance_threshold = 100
```

---

## Step 3: Find Eligible Therapists

Filter therapists by:

```text
therapist_profiles.onboarding_status = approved
therapist_profiles.operational_status = active
therapist_therapy_types.therapy_type_code = booking therapy type
therapist_commission_balances.current_balance >= minimum threshold
gender rule
distance <= radius
availability window contains preferred start time + 60 mins
no overlapping treatment_sessions
```

---

## Step 4: Sort Therapists

Recommended sorting priority:

```text
1. Gender preference score
2. Distance ascending
3. Active treatment plan count ascending
4. Therapist-caused unfulfilled session count ascending
5. Balance/eligibility confirmation
```

For MVP, keep the score simple.

Example score:

```text
sort_score =
  distance_score
  + active_plan_penalty
  + unfulfilled_penalty
  + gender_preference_penalty
```

Lower score is better.

---

## Step 5: Create Matching Run and Attempts

Insert:

```text
booking_matching_runs
booking_matching_attempts
```

For each therapist in sorted list:

```text
round 1 attempt
round 2 attempt
```

Example:

```text
Round 1:
Therapist A sequence 1
Therapist B sequence 2
Therapist C sequence 3

Round 2:
Therapist A sequence 1
Therapist B sequence 2
Therapist C sequence 3
```

---

## Step 6: Notify One Therapist

Worker selects next attempt:

```text
status = created
order by attempt_round, attempt_sequence
limit 1
```

Then:

```text
attempt.status = notified
attempt.notified_at = now()
attempt.response_deadline_at = now() + 20 seconds
booking.status = pending_therapist_response
```

Create therapist notification.

---

## Step 7: Accept / Reject / Timeout

If therapist accepts:

```text
attempt.status = accepted
booking.status = accepted
assigned_therapist_profile_id = therapist
create booking_assignment_history
create treatment plan creation job
```

If therapist rejects:

```text
attempt.status = rejected
move to next attempt
```

If timeout:

```text
attempt.status = timed_out
move to next attempt
```

---

## Step 8: Admin Fallback

If all attempts fail:

```text
booking.status = admin_intervention_required
matching_run.status = admin_intervention_required
create admin dashboard notification
```

---

# 9. Important Concurrency Rules

## 9.1 Prevent Two Therapists Accepting Same Booking

When therapist accepts:

```text
Lock booking_requests row FOR UPDATE
Check booking status is pending_therapist_response or matching
Check no assigned_therapist_profile_id exists
Check attempt belongs to this booking and therapist
Check attempt.status = notified
Check response_deadline_at >= now()
Then accept
```

If booking is already accepted:

```text
return BOOKING_ALREADY_ACCEPTED
```

---

## 9.2 Prevent Late Acceptance After Timeout

If therapist tries to accept after 20 seconds:

```text
return BOOKING_REQUEST_EXPIRED_FOR_THERAPIST
```

The attempt should already be `timed_out`, or the API should mark it timed out before returning.

---

## 9.3 Prevent Accepting Wrong Attempt

Therapist can accept only their own notified attempt.

Validate:

```text
attempt.therapist_profile_id = current therapist profile id
attempt.status = notified
attempt.booking_request_id = booking id
```

---

## 9.4 Prevent Duplicate Booking Submission

Use idempotency for patient booking creation if frontend retries.

Recommended:

```text
Idempotency-Key header
scope = patient_create_booking
```

---

# 10. APIs - Patient Side

Base path:

```text
/api/v1/patient/bookings
```

All APIs require:

```text
Role: patient
```

---

## 10.1 Create Booking Request

```http
POST /api/v1/patient/bookings
```

### Request

```json
{
  "therapy_type_code": "bpt",
  "patient_gender": "female",
  "therapist_gender_preference": "female_preferred_allow_male",
  "preferred_session_date": "2026-06-10",
  "preferred_start_time": "09:00:00",
  "patient_location_id": "location-uuid",
  "symptoms": "Lower back pain for 3 weeks"
}
```

### Validation

```text
patient must be active
therapy_type_code must exist and be active
patient_location_id must belong to patient
location must be active
latitude/longitude must exist
preferred_session_date cannot be in past
preferred_start_time required
patient_gender required
gender preference must follow business rules
```

### Gender Validation

For male patient:

```text
therapist_gender_preference must be male_only
```

For female patient:

```text
allowed values:
female_only
female_preferred_allow_male
```

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "booking-uuid",
    "booking_code": "BK-20260529-0001",
    "status": "requested",
    "message": "We are finding the best therapist for your request. Please check back after sometime."
  }
}
```

### Transaction

```text
1. Validate patient profile and location
2. Fetch therapy fee from therapy_types
3. Insert booking_requests with status = requested
4. Insert booking_request_status_history
5. Update patient_locations.last_used_at
6. Insert background_jobs: booking_matching
7. Create patient notification: booking submitted
```

---

## 10.2 List My Booking Requests

```http
GET /api/v1/patient/bookings?page=1&page_size=20&status=matching
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "booking_request_id": "uuid",
        "booking_code": "BK-20260529-0001",
        "therapy_type_code": "bpt",
        "therapy_fee_amount": 600,
        "preferred_session_date": "2026-06-10",
        "preferred_start_time": "09:00:00",
        "status": "matching",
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

## 10.3 Get Booking Details

```http
GET /api/v1/patient/bookings/{booking_request_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "uuid",
    "booking_code": "BK-20260529-0001",
    "therapy_type_code": "bpt",
    "therapy_fee_amount": 600,
    "patient_gender": "female",
    "therapist_gender_preference": "female_preferred_allow_male",
    "preferred_session_date": "2026-06-10",
    "preferred_start_time": "09:00:00",
    "symptoms": "Lower back pain",
    "location": {
      "address": "House 12, ABC Road, Bengaluru",
      "latitude": 12.9716,
      "longitude": 77.5946
    },
    "status": "pending_therapist_response",
    "assigned_therapist": null,
    "created_at": "2026-05-29T10:00:00Z"
  }
}
```

If therapist assigned:

```json
{
  "assigned_therapist": {
    "therapist_profile_id": "uuid",
    "full_name": "Rahul Sharma",
    "gender": "male",
    "qualification": "bpt",
    "years_of_experience": 4
  }
}
```

---

## 10.4 Cancel Booking Request

Only allowed before assignment.

```http
POST /api/v1/patient/bookings/{booking_request_id}/cancel
```

### Request

```json
{
  "reason": "I no longer need the service."
}
```

### Allowed Statuses

```text
requested
matching
pending_therapist_response
admin_intervention_required
```

Not allowed after:

```text
accepted
assigned
```

Once treatment plan is created, cancellation belongs to Treatment Plan module.

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "uuid",
    "status": "cancelled"
  }
}
```

### Transaction

```text
Lock booking_requests
Update booking_requests.status = cancelled
Set cancelled_by_user_id, cancelled_at, cancellation_reason
Cancel active matching attempts
Update matching run status = cancelled
Insert booking_request_status_history
Create notification if needed
```

---

# 11. APIs - Therapist Side

Base path:

```text
/api/v1/therapist/booking-requests
```

All APIs require:

```text
Role: therapist
onboarding_status = approved
operational_status = active
```

However, for safety, even inactive therapists may still read past attempts if needed. But accept/reject should require eligibility.

---

## 11.1 Get Current Active Booking Alert

```http
GET /api/v1/therapist/booking-requests/current-alert
```

### Purpose

Used by therapist app to show currently active 20-second request if app is open/polling.

### Response - Active Alert

```json
{
  "success": true,
  "data": {
    "has_active_alert": true,
    "attempt": {
      "matching_attempt_id": "attempt-uuid",
      "booking_request_id": "booking-uuid",
      "therapy_type_code": "bpt",
      "therapy_fee_amount": 600,
      "preferred_session_date": "2026-06-10",
      "preferred_start_time": "09:00:00",
      "patient_gender": "female",
      "location": {
        "latitude": 12.9716,
        "longitude": 77.5946,
        "google_maps_url": "https://maps.google.com/?q=12.9716,77.5946"
      },
      "symptoms": "Lower back pain",
      "notified_at": "2026-05-29T10:00:00Z",
      "response_deadline_at": "2026-05-29T10:00:20Z",
      "remaining_seconds": 12
    }
  }
}
```

### Response - No Alert

```json
{
  "success": true,
  "data": {
    "has_active_alert": false,
    "attempt": null
  }
}
```

---

## 11.2 Get Booking Attempt Details

```http
GET /api/v1/therapist/booking-requests/attempts/{matching_attempt_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "matching_attempt_id": "attempt-uuid",
    "booking_request_id": "booking-uuid",
    "status": "notified",
    "therapy_type_code": "bpt",
    "therapy_fee_amount": 600,
    "preferred_session_date": "2026-06-10",
    "preferred_start_time": "09:00:00",
    "patient_gender": "female",
    "location": {
      "address_hint": "Bengaluru, Karnataka",
      "latitude": 12.9716,
      "longitude": 77.5946,
      "google_maps_url": "https://maps.google.com/?q=12.9716,77.5946"
    },
    "symptoms": "Lower back pain",
    "response_deadline_at": "2026-05-29T10:00:20Z"
  }
}
```

### Privacy Note

For MVP, show enough location to decide feasibility.

Avoid exposing unnecessary patient personal details before assignment.

---

## 11.3 Accept Booking Attempt

```http
POST /api/v1/therapist/booking-requests/attempts/{matching_attempt_id}/accept
```

### Request

```json
{}
```

### Validation

```text
attempt exists
attempt belongs to logged-in therapist
attempt.status = notified
response_deadline_at >= now()
booking not already accepted/assigned/cancelled
therapist still eligible
therapist has no overlapping session
therapist balance >= minimum threshold
```

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "booking-uuid",
    "matching_attempt_id": "attempt-uuid",
    "booking_status": "accepted",
    "message": "Booking accepted. Treatment plan will be created shortly."
  }
}
```

### Transaction

```text
1. Lock booking_requests row
2. Lock booking_matching_attempts row
3. Validate attempt and booking state
4. Update attempt.status = accepted
5. Update booking_requests.status = accepted
6. Set assigned_therapist_profile_id
7. Set assignment_source = therapist_acceptance
8. Insert booking_assignment_history
9. Insert booking_request_status_history
10. Mark other pending/created attempts as cancelled/skipped
11. Update matching run status = accepted
12. Create background job: create_treatment_plan_from_booking
13. Create patient notification
14. Create therapist notification
```

---

## 11.4 Reject Booking Attempt

```http
POST /api/v1/therapist/booking-requests/attempts/{matching_attempt_id}/reject
```

### Request

```json
{
  "reason": "Location is too far for me."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "matching_attempt_id": "attempt-uuid",
    "status": "rejected"
  }
}
```

### Transaction

```text
1. Validate attempt belongs to therapist
2. Validate attempt.status = notified
3. Update attempt.status = rejected
4. Set responded_at and response_reason
5. Create background job or signal worker to notify next therapist
```

### Note

Rejecting one attempt does not reject the booking.

---

# 12. APIs - Admin Side

Base path:

```text
/api/v1/admin/bookings
```

Requires:

```text
Role: admin or super_admin
```

---

## 12.1 List Booking Requests

```http
GET /api/v1/admin/bookings?status=admin_intervention_required&page=1&page_size=20
```

### Query Params

| Param | Example |
|---|---|
| `status` | `matching`, `admin_intervention_required`, `assigned` |
| `therapy_type_code` | `bpt` |
| `date_from` | `2026-06-01` |
| `date_to` | `2026-06-30` |
| `search` | booking code / patient name / phone |
| `page` | 1 |
| `page_size` | 20 |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "booking_request_id": "uuid",
        "booking_code": "BK-20260529-0001",
        "patient_name": "Amit Sharma",
        "patient_phone": "+919999999999",
        "therapy_type_code": "bpt",
        "preferred_session_date": "2026-06-10",
        "preferred_start_time": "09:00:00",
        "status": "admin_intervention_required",
        "created_at": "2026-05-29T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 25
    }
  }
}
```

---

## 12.2 Get Booking Details

```http
GET /api/v1/admin/bookings/{booking_request_id}
```

### Response Includes

```text
booking details
patient summary
location snapshot
assigned therapist if any
matching run summary
matching attempts
status history
```

### Response

```json
{
  "success": true,
  "data": {
    "booking": {
      "id": "booking-uuid",
      "booking_code": "BK-20260529-0001",
      "status": "admin_intervention_required",
      "therapy_type_code": "bpt",
      "therapy_fee_amount": 600,
      "preferred_session_date": "2026-06-10",
      "preferred_start_time": "09:00:00",
      "symptoms": "Lower back pain"
    },
    "patient": {
      "patient_profile_id": "uuid",
      "full_name": "Amit Sharma",
      "phone_e164": "+919999999999"
    },
    "location": {
      "address": "House 12, ABC Road, Bengaluru",
      "latitude": 12.9716,
      "longitude": 77.5946
    },
    "assigned_therapist": null,
    "matching_summary": {
      "matched_therapist_count": 3,
      "attempted_count": 6,
      "rejected_count": 2,
      "timed_out_count": 4
    }
  }
}
```

---

## 12.3 Get Matching Attempts

```http
GET /api/v1/admin/bookings/{booking_request_id}/matching-attempts
```

### Response

```json
{
  "success": true,
  "data": {
    "attempts": [
      {
        "attempt_id": "uuid",
        "therapist_profile_id": "uuid",
        "therapist_name": "Rahul Sharma",
        "attempt_round": 1,
        "attempt_sequence": 1,
        "distance_km": 3.2,
        "status": "timed_out",
        "notified_at": "2026-05-29T10:01:00Z",
        "response_deadline_at": "2026-05-29T10:01:20Z"
      }
    ]
  }
}
```

---

## 12.4 Search Eligible Therapists for Manual Assignment

```http
GET /api/v1/admin/bookings/{booking_request_id}/eligible-therapists
```

### Purpose

Helps admin manually assign therapist after matching fails.

### Query Params

| Param | Example |
|---|---|
| `include_low_balance` | false |
| `radius_km` | 10 |
| `search` | therapist name |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "therapist_profile_id": "uuid",
        "full_name": "Rahul Sharma",
        "gender": "male",
        "qualification": "bpt",
        "distance_km": 4.5,
        "current_balance": 500,
        "active_plan_count": 2,
        "unfulfilled_count": 0,
        "is_available": true,
        "eligibility_status": "eligible"
      }
    ]
  }
}
```

### Note

Admin manual assignment should still prefer eligible therapists.

If admin assigns a therapist who violates normal matching rules, require reason.

---

## 12.5 Manually Assign Therapist

```http
POST /api/v1/admin/bookings/{booking_request_id}/assign-therapist
```

### Request

```json
{
  "therapist_profile_id": "therapist-uuid",
  "reason": "No therapist accepted automatically. Admin confirmed therapist availability by phone."
}
```

### Validation

```text
booking status must be admin_intervention_required, matching, requested, or pending_therapist_response
therapist must exist
therapist should support therapy type
therapist should not be suspended
reason is mandatory
```

Recommended strict MVP validation:

```text
therapist must be approved
therapist must not be suspended
therapist must support therapy type
```

Admin can override distance/availability with reason if business allows.

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "uuid",
    "assigned_therapist_profile_id": "uuid",
    "booking_status": "accepted",
    "message": "Therapist assigned. Treatment plan creation has been triggered."
  }
}
```

### Transaction

```text
1. Lock booking_requests row
2. Validate booking not already assigned/cancelled
3. Cancel active matching attempts
4. Update booking_requests.status = accepted
5. Set assigned_therapist_profile_id
6. Set assignment_source = admin_manual
7. Set assigned_by_user_id = admin user
8. Insert booking_assignment_history
9. Insert booking_request_status_history
10. Insert audit_logs
11. Create background job: create_treatment_plan_from_booking
12. Create patient notification
13. Create therapist notification
```

---

## 12.6 Cancel Booking by Admin

```http
POST /api/v1/admin/bookings/{booking_request_id}/cancel
```

### Request

```json
{
  "reason": "Duplicate booking request."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "booking_request_id": "uuid",
    "status": "cancelled"
  }
}
```

### Transaction

```text
Lock booking_requests
Update status = cancelled
Cancel active attempts
Insert booking_request_status_history
Insert audit_logs
Create notification
```

---

## 12.7 Restart Matching

Optional for MVP, but useful.

```http
POST /api/v1/admin/bookings/{booking_request_id}/restart-matching
```

### Request

```json
{
  "reason": "New therapists became available."
}
```

### Allowed Status

```text
admin_intervention_required
```

### Behavior

```text
Create a new booking_matching_run
Trigger booking_matching background job
Insert audit log
```

For MVP, this can be skipped if manual assignment is enough.

---

# 13. Background Worker Design

## 13.1 Job: `booking_matching`

### Trigger

Created after patient booking request.

### Responsibilities

```text
Load booking
Validate booking still active
Set booking status = matching
Create matching run
Find eligible therapists
Create matching attempts for round 1 and round 2
Notify first therapist
```

---

## 13.2 Job: `therapist_response_timeout`

### Trigger

Created when therapist is notified.

Run after:

```text
response_deadline_at
```

### Responsibilities

```text
Check if attempt.status is still notified
If yes, mark timed_out
Notify next therapist attempt
If no attempts left, move booking to admin_intervention_required
```

---

## 13.3 Job: `notify_next_therapist`

This can be a separate job or internal worker function.

Responsibilities:

```text
Find next created attempt
Validate therapist still eligible
Mark attempt notified
Create notification/push
Create timeout job
Update booking status = pending_therapist_response
```

If therapist became ineligible:

```text
mark attempt = skipped
move to next attempt
```

---

## 13.4 Job: `create_treatment_plan_from_booking`

Created after:

```text
therapist acceptance
admin manual assignment
```

Owned by Treatment Plan module, but triggered by Booking module.

---

# 14. Notifications

## Patient Notifications

| Event | Notification |
|---|---|
| Booking submitted | “We are finding the best therapist for your request.” |
| Therapist assigned | “A therapist has been assigned to your booking.” |
| Matching failed/admin fallback | Optional: “We are reviewing your request manually.” |
| Booking cancelled | “Your booking request has been cancelled.” |

## Therapist Notifications

| Event | Notification |
|---|---|
| New booking request | 20-second alert |
| Admin assigned booking | “You have been assigned a booking by admin.” |
| Attempt expired | Usually not needed |

## Admin Dashboard Notifications

| Event | Notification |
|---|---|
| No therapist accepted | Dashboard indicator |
| Matching workflow failed | Dashboard indicator |
| Manual assignment needed | Dashboard indicator |

---

# 15. Audit Logs

Create audit log for:

```text
admin manual assignment
admin booking override
admin booking cancellation
admin restart matching
```

No audit log required for normal system matching attempts, because those are already tracked in `booking_matching_attempts`.

Example audit log:

```json
{
  "action_code": "booking.admin_assign_therapist",
  "subject_type": "booking_request",
  "subject_id": "booking-uuid",
  "reason": "No therapist accepted automatically. Admin confirmed by phone.",
  "old_values": {
    "status": "admin_intervention_required",
    "assigned_therapist_profile_id": null
  },
  "new_values": {
    "status": "accepted",
    "assigned_therapist_profile_id": "therapist-uuid"
  }
}
```

---

# 16. Error Codes

| Error Code | Meaning |
|---|---|
| `BOOKING_NOT_FOUND` | Booking request does not exist. |
| `BOOKING_ACCESS_DENIED` | User cannot access this booking. |
| `INVALID_BOOKING_STATUS` | Action not allowed in current booking status. |
| `PATIENT_LOCATION_REQUIRED` | Booking location is missing. |
| `PATIENT_LOCATION_INVALID` | Location inactive or does not belong to patient. |
| `THERAPY_TYPE_INVALID` | Therapy type does not exist or inactive. |
| `INVALID_GENDER_PREFERENCE` | Gender preference violates business rule. |
| `NO_ELIGIBLE_THERAPIST_FOUND` | Matching found no therapist. |
| `MATCHING_ATTEMPT_NOT_FOUND` | Therapist attempt does not exist. |
| `MATCHING_ATTEMPT_EXPIRED` | Therapist response window expired. |
| `MATCHING_ATTEMPT_ALREADY_RESPONDED` | Therapist already accepted/rejected/timed out. |
| `BOOKING_ALREADY_ACCEPTED` | Another therapist/admin already accepted/assigned. |
| `THERAPIST_NOT_ELIGIBLE` | Therapist does not satisfy eligibility. |
| `THERAPIST_NOT_AVAILABLE` | Therapist has conflict at requested time. |
| `ADMIN_ASSIGNMENT_REASON_REQUIRED` | Admin assignment reason missing. |
| `BOOKING_ALREADY_ASSIGNED` | Treatment plan already being/has been created. |

---

# 17. Service Layer Design

Recommended Go services:

```text
BookingService
  - CreateBooking(ctx, patientUserID, req)
  - ListPatientBookings(ctx, patientUserID, filters)
  - GetPatientBooking(ctx, patientUserID, bookingID)
  - CancelPatientBooking(ctx, patientUserID, bookingID, req)

MatchingService
  - StartMatching(ctx, bookingID)
  - FindEligibleTherapists(ctx, booking)
  - CreateMatchingAttempts(ctx, matchingRunID, therapists)
  - NotifyNextTherapist(ctx, matchingRunID)
  - HandleAttemptTimeout(ctx, attemptID)

TherapistBookingService
  - GetCurrentAlert(ctx, therapistUserID)
  - GetAttemptDetails(ctx, therapistUserID, attemptID)
  - AcceptAttempt(ctx, therapistUserID, attemptID)
  - RejectAttempt(ctx, therapistUserID, attemptID, req)

AdminBookingService
  - ListBookings(ctx, filters)
  - GetBookingDetails(ctx, bookingID)
  - GetMatchingAttempts(ctx, bookingID)
  - SearchEligibleTherapists(ctx, bookingID, filters)
  - AssignTherapist(ctx, adminUserID, bookingID, req)
  - CancelBooking(ctx, adminUserID, bookingID, req)
  - RestartMatching(ctx, adminUserID, bookingID, req)
```

Repositories:

```text
BookingRequestRepository
BookingMatchingRunRepository
BookingMatchingAttemptRepository
BookingAssignmentRepository
BookingStatusHistoryRepository
PatientProfileRepository
PatientLocationRepository
TherapistProfileRepository
TherapistAvailabilityRepository
TherapistBalanceRepository
TreatmentSessionReadRepository
NotificationRepository
BackgroundJobRepository
AuditRepository
ConfigRepository
```

---

# 18. API Permission Rules

| API | Role |
|---|---|
| `POST /patient/bookings` | patient |
| `GET /patient/bookings` | patient |
| `GET /patient/bookings/{id}` | patient |
| `POST /patient/bookings/{id}/cancel` | patient |
| `GET /therapist/booking-requests/current-alert` | therapist |
| `GET /therapist/booking-requests/attempts/{id}` | therapist |
| `POST /therapist/booking-requests/attempts/{id}/accept` | therapist |
| `POST /therapist/booking-requests/attempts/{id}/reject` | therapist |
| `GET /admin/bookings` | admin/super_admin |
| `GET /admin/bookings/{id}` | admin/super_admin |
| `GET /admin/bookings/{id}/matching-attempts` | admin/super_admin |
| `GET /admin/bookings/{id}/eligible-therapists` | admin/super_admin |
| `POST /admin/bookings/{id}/assign-therapist` | admin/super_admin |
| `POST /admin/bookings/{id}/cancel` | admin/super_admin |
| `POST /admin/bookings/{id}/restart-matching` | admin/super_admin |

---

# 19. Transaction Requirements

## 19.1 Create Booking Transaction

```text
Insert booking_requests
Insert booking_request_status_history
Update patient_locations.last_used_at
Insert background_jobs
Insert notification
```

---

## 19.2 Notify Therapist Transaction

```text
Lock next booking_matching_attempt
Update attempt.status = notified
Set notified_at and response_deadline_at
Update booking_requests.status = pending_therapist_response
Insert notification
Insert timeout background job
```

---

## 19.3 Accept Attempt Transaction

```text
Lock booking_requests
Lock booking_matching_attempts
Validate booking not assigned
Validate attempt still active
Update attempt accepted
Update booking accepted
Insert assignment history
Cancel/skips remaining attempts
Update matching run accepted
Insert status history
Insert treatment plan creation job
Insert notifications
```

---

## 19.4 Admin Assignment Transaction

```text
Lock booking_requests
Validate not already assigned
Cancel active attempts
Update booking accepted
Insert assignment history
Insert status history
Insert audit log
Insert treatment plan creation job
Insert notifications
```

---

## 19.5 Matching Failed Transaction

```text
Update matching_run = admin_intervention_required
Update booking_request = admin_intervention_required
Insert status history
Create admin dashboard notification
```

---

# 20. Implementation Order

Recommended build order:

```text
1. Patient create booking request
2. Patient list/get/cancel booking
3. Matching worker skeleton
4. Eligible therapist query
5. Create matching run and attempts
6. Notify next therapist
7. Therapist current alert API
8. Therapist accept/reject APIs
9. Timeout job
10. Admin list/detail booking
11. Admin matching attempts view
12. Admin eligible therapist search
13. Admin manual assignment
14. Treatment plan creation job trigger
15. Notifications and audit logs
```

---

# 21. MVP Simplifications

For MVP, keep these simplifications:

```text
No zone-based fallback
No live tracking
No broadcast to multiple therapists at once
No therapist bidding
No patient therapist selection
No auto-rematching after admin fallback
No complex scoring engine
```

Use simple, explainable matching:

```text
approved + active + balance + therapy type + gender + availability + distance
```

---

# 22. Final Recommendation

The Booking & Matching module should be built as a **stateful async workflow**, not simple CRUD.

The most important implementation rules are:

```text
Booking request and treatment plan must remain separate.
Therapist rejection belongs to matching attempt, not the full booking.
Only one therapist can accept a booking.
Acceptance must lock the booking row.
Matching should notify one therapist at a time.
Admin fallback should be audited.
Treatment plan creation should be triggered only after acceptance/assignment.
```

Next recommended module:

```text
Step 3D.4 - Treatment Plan & Session Module LLD + APIs
```