# Step 3C.3 - Booking & Matching Tables

This step covers the tables needed for:

```text
Patient booking request
Async therapist matching
20-second therapist accept/reject flow
2N retry logic
Admin fallback assignment
Booking status tracking
```

Important separation:

```text
booking_requests = patient demand + matching lifecycle
booking_matching_runs = one matching workflow execution
booking_matching_attempts = each therapist notification attempt
booking_assignment_history = who/what assigned therapist
treatment_plans = created later after therapist acceptance/admin assignment
```

---

# 1. Tables in This Step

Recommended tables:

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
booking_request_status_history
```

These are enough for MVP.

---

# 2. `booking_requests`

## Purpose

Stores the patient’s treatment booking request.

This is created when the patient submits the booking form.

A booking request is **not** a treatment plan and **not** a session.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `booking_code` | varchar(40) | No | Human-readable code, unique |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `patient_location_id` | uuid | Yes | FK to `patient_locations.id`, if saved location used |
| `therapy_type_code` | varchar(50) | No | `bpt`, `mpt`, `phd`, `pediatric` |
| `therapy_fee_amount` | numeric(10,2) | No | Fee snapshot at booking time |
| `patient_gender` | varchar(20) | No | `male`, `female`, `other` |
| `therapist_gender_preference` | varchar(40) | No | `male_only`, `female_only`, `female_preferred_allow_male` |
| `preferred_session_date` | date | No | First session date selected by patient |
| `preferred_start_time` | time | No | Patient selects start time only |
| `symptoms` | text | Yes | Optional |
| `location_address_snapshot` | text | No | Booking address snapshot |
| `location_latitude` | decimal(10,7) | No | Used for matching |
| `location_longitude` | decimal(10,7) | No | Used for matching |
| `status` | varchar(50) | No | Current booking status |
| `assigned_therapist_profile_id` | uuid | Yes | FK to `therapist_profiles.id` |
| `assigned_by_user_id` | uuid | Yes | FK to `users.id`, null if system assigned |
| `assignment_source` | varchar(40) | Yes | `therapist_acceptance`, `admin_manual` |
| `assigned_at` | timestamptz | Yes | Assignment timestamp |
| `admin_intervention_reason` | text | Yes | Reason if matching failed/admin needed |
| `cancelled_by_user_id` | uuid | Yes | FK to `users.id` |
| `cancelled_at` | timestamptz | Yes | Cancellation time |
| `cancellation_reason` | text | Yes | Reason |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Recommended Booking Statuses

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

## Important Status Meaning

| Status | Meaning |
|---|---|
| `requested` | Patient submitted request |
| `matching` | Backend matching workflow is running |
| `pending_therapist_response` | Request is currently sent to one therapist |
| `accepted` | Therapist accepted, treatment plan creation can happen |
| `admin_intervention_required` | Matching failed after 2N attempts |
| `assigned` | Therapist assigned and treatment plan created/being created |
| `cancelled` | Patient/admin cancelled before assignment |
| `expired` | Booking request expired before assignment |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_booking_requests` | `id` | Primary key |
| `uq_booking_requests_code` | `booking_code` | Unique |
| `idx_booking_requests_patient` | `patient_profile_id`, `created_at desc` | Index |
| `idx_booking_requests_status` | `status`, `created_at desc` | Index |
| `idx_booking_requests_therapist` | `assigned_therapist_profile_id` | Index |
| `idx_booking_requests_date_time` | `preferred_session_date`, `preferred_start_time` | Index |
| `idx_booking_requests_location` | `location_latitude`, `location_longitude` | Index |

## Important Rule

Do not update booking fee later if therapy fee changes.

Store fee snapshot:

```text
therapy_fee_amount
```

This protects historical booking and commission calculation.

---

# 3. `booking_matching_runs`

## Purpose

Stores one matching workflow execution for a booking request.

Usually one booking request will have one active matching run.

If admin restarts matching, a new matching run can be created.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `booking_request_id` | uuid | No | FK to `booking_requests.id` |
| `run_number` | integer | No | 1, 2, 3 if restarted |
| `status` | varchar(40) | No | Matching run status |
| `matched_therapist_count` | integer | No | Number of eligible therapists found |
| `max_rounds` | integer | No | Default 2 |
| `current_round` | integer | No | Current retry round |
| `current_radius_km` | numeric(5,2) | Yes | 5, 6, 7 |
| `radius_sequence` | jsonb | No | Example: `[5,6,7]` |
| `matching_criteria_snapshot` | jsonb | No | Captures rules used |
| `started_at` | timestamptz | No | Matching start time |
| `completed_at` | timestamptz | Yes | Matching end time |
| `failure_reason` | text | Yes | If no therapist found/accepted |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Matching Run Statuses

```text
pending
running
accepted
no_therapist_found
no_therapist_accepted
admin_intervention_required
cancelled
failed
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_booking_matching_runs` | `id` | Primary key |
| `idx_matching_runs_booking` | `booking_request_id`, `run_number desc` | Index |
| `idx_matching_runs_status` | `status`, `created_at desc` | Index |

## Example `matching_criteria_snapshot`

```json
{
  "therapy_type_code": "bpt",
  "patient_gender": "female",
  "therapist_gender_preference": "female_preferred_allow_male",
  "preferred_session_date": "2026-06-10",
  "preferred_start_time": "09:00:00",
  "radius_sequence": [5, 6, 7],
  "max_rounds": 2,
  "standard_session_duration_minutes": 60,
  "minimum_active_balance_threshold": 100
}
```

---

# 4. `booking_matching_attempts`

## Purpose

Stores each therapist notification attempt.

This table supports:

- Notify therapist one by one
- 20-second timeout
- Accept/reject
- 2N retry logic
- Audit/debugging of matching behavior

Each row means:

```text
This booking request was sent to this therapist during this matching run and round.
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `booking_matching_run_id` | uuid | No | FK to `booking_matching_runs.id` |
| `booking_request_id` | uuid | No | FK to `booking_requests.id` |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `attempt_round` | integer | No | 1 or 2 for MVP |
| `attempt_sequence` | integer | No | Order in sorted therapist list |
| `radius_km` | numeric(5,2) | No | Radius bucket where therapist was found |
| `distance_km` | numeric(8,3) | Yes | Distance from patient location |
| `sort_score` | numeric(10,4) | Yes | Optional computed score |
| `eligibility_snapshot` | jsonb | Yes | Why therapist was eligible |
| `status` | varchar(40) | No | Attempt status |
| `notified_at` | timestamptz | Yes | When alert was sent |
| `response_deadline_at` | timestamptz | Yes | `notified_at + 20 seconds` |
| `responded_at` | timestamptz | Yes | When therapist accepted/rejected |
| `response_reason` | text | Yes | Optional reject reason |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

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

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_booking_matching_attempts` | `id` | Primary key |
| `idx_attempts_run_sequence` | `booking_matching_run_id`, `attempt_round`, `attempt_sequence` | Index |
| `idx_attempts_booking` | `booking_request_id`, `created_at desc` | Index |
| `idx_attempts_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_attempts_status_deadline` | `status`, `response_deadline_at` | Index |
| `uq_attempt_per_round` | `booking_matching_run_id`, `therapist_profile_id`, `attempt_round` | Unique |

## Important Rule

One therapist can be attempted twice because of `2N` logic:

```text
Round 1: therapist A notified
Round 2: therapist A can be notified again
```

But the same therapist should not be notified twice in the same round for the same run.

That is why we use:

```text
unique(booking_matching_run_id, therapist_profile_id, attempt_round)
```

---

# 5. `booking_assignment_history`

## Purpose

Stores assignment history for a booking request.

Assignment can happen through:

1. Therapist acceptance
2. Admin manual assignment
3. Admin override/reassignment before treatment plan creation

This table helps answer:

```text
Who assigned this therapist?
Was it system or admin?
Why was assignment changed?
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `booking_request_id` | uuid | No | FK to `booking_requests.id` |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `assignment_type` | varchar(50) | No | `therapist_acceptance`, `admin_manual`, `admin_override` |
| `matching_attempt_id` | uuid | Yes | FK to `booking_matching_attempts.id` if accepted via matching |
| `assigned_by_user_id` | uuid | Yes | FK to `users.id`, null if system |
| `reason` | text | Yes | Mandatory for admin assignment/override |
| `status` | varchar(40) | No | `active`, `replaced`, `cancelled` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Assignment Types

```text
therapist_acceptance
admin_manual
admin_override
```

## Assignment Statuses

```text
active
replaced
cancelled
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_booking_assignment_history` | `id` | Primary key |
| `idx_assignment_booking` | `booking_request_id`, `created_at desc` | Index |
| `idx_assignment_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_assignment_status` | `status` | Index |

## Important Rule

Only one active assignment should exist for a booking request.

You can enforce this using a partial unique index:

```sql
unique booking_request_id where status = 'active'
```

---

# 6. `booking_request_status_history`

## Purpose

Tracks booking status transitions.

This is different from `audit_logs`.

Use:

```text
booking_request_status_history = domain lifecycle history
audit_logs = sensitive admin/system action audit
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `booking_request_id` | uuid | No | FK to `booking_requests.id` |
| `old_status` | varchar(50) | Yes | Null for initial status |
| `new_status` | varchar(50) | No | New status |
| `changed_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `change_source` | varchar(40) | No | `patient`, `therapist`, `admin`, `super_admin`, `system` |
| `reason` | text | Yes | Reason/note if any |
| `metadata` | jsonb | Yes | Extra context |
| `created_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_booking_request_status_history` | `id` | Primary key |
| `idx_booking_status_history_booking` | `booking_request_id`, `created_at desc` | Index |
| `idx_booking_status_history_status` | `new_status`, `created_at desc` | Index |

---

# 7. Booking Flow Supported by These Tables

## 7.1 Patient Creates Booking

Insert into:

```text
booking_requests
booking_request_status_history
background_jobs
notifications
```

Initial values:

```text
booking_requests.status = requested
background_jobs.job_type = booking_matching
```

Then worker picks the matching job.

---

## 7.2 Matching Worker Starts

Update:

```text
booking_requests.status = matching
```

Insert:

```text
booking_matching_runs
booking_request_status_history
```

Worker identifies eligible therapists using:

```text
therapist_profiles
therapist_therapy_types
therapist_availability_windows
therapist_commission_balances
treatment_sessions
```

Some of these tables come in later design steps.

---

## 7.3 Worker Creates Therapist Attempts

Insert sorted therapist attempts into:

```text
booking_matching_attempts
```

Example:

```text
Round 1:
A sequence 1
B sequence 2
C sequence 3

Round 2:
A sequence 1
B sequence 2
C sequence 3
```

The worker does not notify all therapists at once.

It notifies one attempt at a time.

---

## 7.4 Therapist Is Notified

Update current attempt:

```text
booking_matching_attempts.status = notified
booking_matching_attempts.notified_at = now()
booking_matching_attempts.response_deadline_at = now() + 20 seconds
```

Update booking:

```text
booking_requests.status = pending_therapist_response
```

Create notification:

```text
notifications
notification_delivery_attempts
```

---

## 7.5 Therapist Accepts

Update attempt:

```text
booking_matching_attempts.status = accepted
booking_matching_attempts.responded_at = now()
```

Update booking:

```text
booking_requests.status = accepted
booking_requests.assigned_therapist_profile_id = therapist_id
booking_requests.assignment_source = therapist_acceptance
booking_requests.assigned_at = now()
```

Insert:

```text
booking_assignment_history
booking_request_status_history
```

Then create background job:

```text
job_type = create_treatment_plan_from_booking
```

Later this creates:

```text
treatment_plans
treatment_sessions
```

---

## 7.6 Therapist Rejects

Update attempt:

```text
booking_matching_attempts.status = rejected
booking_matching_attempts.responded_at = now()
booking_matching_attempts.response_reason = optional reason
```

Worker moves to the next attempt.

Booking may remain:

```text
pending_therapist_response
```

or move back to:

```text
matching
```

Recommended MVP behavior:

```text
Set booking_requests.status = matching while moving to next therapist.
Set it to pending_therapist_response only when a therapist is actively being notified.
```

---

## 7.7 Therapist Timeout

If no response after 20 seconds:

```text
booking_matching_attempts.status = timed_out
```

Worker moves to the next attempt.

This is done by background job or worker polling:

```text
status = notified AND response_deadline_at < now()
```

---

## 7.8 No Therapist Accepts

If all attempts across 2 rounds fail:

Update matching run:

```text
booking_matching_runs.status = admin_intervention_required
booking_matching_runs.failure_reason = no_therapist_accepted
```

Update booking:

```text
booking_requests.status = admin_intervention_required
booking_requests.admin_intervention_reason = no therapist accepted within matching attempts
```

Create admin dashboard notification:

```text
notifications.recipient_role_code = admin
channel = dashboard
```

---

## 7.9 Admin Manually Assigns Therapist

Insert:

```text
booking_assignment_history
booking_request_status_history
audit_logs
```

Update booking:

```text
booking_requests.status = accepted or assigned
booking_requests.assigned_therapist_profile_id = selected therapist
booking_requests.assignment_source = admin_manual
booking_requests.assigned_by_user_id = admin user id
booking_requests.assigned_at = now()
```

Recommended:

Use `accepted` first if treatment plan creation is async.

Use `assigned` after treatment plan and initial session are successfully created.

---

# 8. Important Design Decisions

## 8.1 Therapist Rejection Belongs to Attempt, Not Booking

Do not mark the whole booking as `rejected` just because one therapist rejected.

Correct:

```text
booking_matching_attempts.status = rejected
```

Only after all attempts fail:

```text
booking_requests.status = admin_intervention_required
```

---

## 8.2 Store Booking Location Snapshot

Even if the patient updates/deletes saved location later, the booking should keep the original address and coordinates.

That is why `booking_requests` stores:

```text
location_address_snapshot
location_latitude
location_longitude
```

---

## 8.3 Store Fee Snapshot

Even if therapy price changes later, the booking should keep the fee at the time of booking.

That is why `booking_requests` stores:

```text
therapy_fee_amount
```

---

## 8.4 Treatment Plan Is Created Later

Do not put treatment session data inside `booking_requests`.

After acceptance/admin assignment, a later workflow creates:

```text
treatment_plans
treatment_sessions
```

Those will be designed in Step 3C.4.

---

# 9. Recommended Migration Order for 3C.3

```text
020_create_booking_requests.sql
021_create_booking_matching_runs.sql
022_create_booking_matching_attempts.sql
023_create_booking_assignment_history.sql
024_create_booking_request_status_history.sql
```

If you skipped optional `therapist_profile_change_requests`, then this numbering is fine.

If you included it earlier, adjust numbering accordingly.

---

# 10. Relationship Summary

```text
patient_profiles
   └── booking_requests
           ├── booking_matching_runs
           │       └── booking_matching_attempts
           │
           ├── booking_assignment_history
           └── booking_request_status_history

therapist_profiles
   ├── booking_matching_attempts
   └── booking_assignment_history
```

---

# 11. MVP Must-Have Tables

For MVP, build all 5:

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
booking_request_status_history
```

Do not skip `booking_matching_attempts`.

That table is the key to supporting:

```text
20-second timeout
therapist reject
therapist no response
2N retry
matching audit/debugging
admin fallback
```

---

# 12. What Comes Next

Next step should be:

```text
Step 3C.4 - Treatment Plan, Session, OTP, First Assessment, Extension, Pause/Cancellation Tables
```

This will design:

```text
treatment_plans
treatment_sessions
session_otps
first_session_assessments
treatment_extension_requests
treatment_pause_history
treatment_cancellation_logs
session_status_history
```

This will be the most important part of the database design because it controls actual service delivery.