# Step 3C.4 - Treatment Plan, Session, OTP, First Assessment, Extension, Pause/Cancellation Tables

This step covers the tables needed after a booking is accepted or manually assigned.

Important separation:

```text
booking_requests = patient demand + matching lifecycle
treatment_plans = ongoing patient-therapist relationship
treatment_sessions = individual home visits
session_otps = secure Start OTP / End OTP verification
first_session_assessments = therapist’s recommendation after first session
treatment_extension_requests = patient continuation request
pause/cancellation tables = lifecycle control and audit support
```

---

# 1. Tables in This Step

Recommended MVP tables:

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
treatment_cancellation_logs
session_reschedule_history
```

Optional but useful:

```text
therapist_treatment_support_requests
```

For MVP, I recommend including the optional table too, because therapists cannot directly cancel/reschedule. They need a way to request admin help.

---

# 2. `treatment_plans`

## Purpose

Stores the ongoing treatment relationship between a patient and a therapist.

A treatment plan is created only after:

```text
1. Therapist accepts booking request, or
2. Admin manually assigns therapist
```

A treatment plan can contain one or many sessions.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `plan_code` | varchar(40) | No | Human-readable unique code |
| `booking_request_id` | uuid | No | FK to `booking_requests.id` |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `therapy_type_code` | varchar(50) | No | `bpt`, `mpt`, `phd`, `pediatric` |
| `therapy_fee_amount` | numeric(10,2) | No | Fee snapshot |
| `frequency` | varchar(40) | No | `daily`, `alternate_day`, `weekly` |
| `preferred_start_time` | time | No | Fixed preferred start time |
| `standard_session_duration_minutes` | integer | No | Default 60 |
| `planned_session_count` | integer | No | Current planned session count |
| `completed_session_count` | integer | No | Default 0 |
| `cancelled_session_count` | integer | No | Default 0 |
| `not_fulfilled_session_count` | integer | No | Default 0 |
| `status` | varchar(40) | No | `active`, `paused`, `completed`, `cancelled` |
| `started_at` | timestamptz | Yes | Usually when first session starts/completes |
| `completed_at` | timestamptz | Yes | When plan completes |
| `cancelled_at` | timestamptz | Yes | When plan is cancelled |
| `current_pause_started_at` | timestamptz | Yes | If currently paused |
| `pause_until_date` | date | Yes | Max 7 days pause |
| `created_by_user_id` | uuid | Yes | System/admin user, nullable |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Statuses

```text
active
paused
completed
cancelled
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_treatment_plans` | `id` | Primary key |
| `uq_treatment_plans_code` | `plan_code` | Unique |
| `idx_treatment_plans_booking` | `booking_request_id` | Index |
| `idx_treatment_plans_patient` | `patient_profile_id`, `created_at desc` | Index |
| `idx_treatment_plans_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_treatment_plans_status` | `status`, `created_at desc` | Index |

## Important Rules

```text
- One accepted booking request creates one treatment plan.
- First booking creates only one initial session.
- Extension appends more sessions to the same treatment plan.
- Treatment plan should store fee snapshot.
- Therapist cannot directly cancel/modify treatment plan in MVP.
```

---

# 3. `treatment_plan_status_history`

## Purpose

Tracks every treatment plan status transition.

This is useful for plan lifecycle visibility.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `old_status` | varchar(40) | Yes | Null for initial status |
| `new_status` | varchar(40) | No | New status |
| `changed_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `change_source` | varchar(40) | No | `patient`, `therapist`, `admin`, `super_admin`, `system` |
| `reason` | text | Yes | Reason/note |
| `metadata` | jsonb | Yes | Extra context |
| `created_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_plan_status_history_plan` | `treatment_plan_id`, `created_at desc` |
| `idx_plan_status_history_status` | `new_status`, `created_at desc` |

---

# 4. `treatment_sessions`

## Purpose

Stores individual home-visit sessions under a treatment plan.

Each treatment session has its own schedule, OTPs, and status.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `session_code` | varchar(40) | No | Human-readable unique code |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `booking_request_id` | uuid | Yes | FK to source booking request |
| `extension_request_id` | uuid | Yes | FK if created through extension |
| `session_number` | integer | No | 1, 2, 3... within plan |
| `scheduled_date` | date | No | Session date |
| `scheduled_start_time` | time | No | Start time |
| `scheduled_end_time` | time | No | Derived from duration |
| `duration_minutes` | integer | No | Default 60 |
| `is_first_session` | boolean | No | True only for first session |
| `status` | varchar(40) | No | Session status |
| `started_at` | timestamptz | Yes | Actual start time |
| `completed_at` | timestamptz | Yes | Actual completion time |
| `not_fulfilled_at` | timestamptz | Yes | If marked not fulfilled |
| `not_fulfilled_reason_code` | varchar(80) | Yes | Reason code |
| `not_fulfilled_note` | text | Yes | Optional note |
| `is_therapist_fault` | boolean | Yes | True only when therapist-caused |
| `cancelled_at` | timestamptz | Yes | If cancelled |
| `cancellation_reason` | text | Yes | Reason |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Statuses

```text
scheduled
started
completed
not_fulfilled
cancelled
rescheduled
```

## Not-Fulfilled Reason Codes

```text
therapist_did_not_arrive
patient_unavailable
patient_refused_otp
wrong_location_or_contact_issue
technical_issue
admin_correction
other
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_treatment_sessions` | `id` | Primary key |
| `uq_treatment_sessions_code` | `session_code` | Unique |
| `uq_treatment_session_number` | `treatment_plan_id`, `session_number` | Unique |
| `idx_sessions_plan` | `treatment_plan_id`, `session_number` | Index |
| `idx_sessions_patient` | `patient_profile_id`, `scheduled_date desc` | Index |
| `idx_sessions_therapist_schedule` | `therapist_profile_id`, `scheduled_date`, `scheduled_start_time` | Index |
| `idx_sessions_status` | `status`, `scheduled_date` | Index |

## Important Rule

To check therapist availability, the matching system should check existing sessions:

```text
therapist_profile_id = selected therapist
scheduled_date = requested date
status in scheduled/started
time overlaps requested session window
```

---

# 5. `session_otps`

## Purpose

Stores Start OTP and End OTP securely for a session.

Do **not** store raw OTP values. Store OTP hash.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_session_id` | uuid | No | FK to `treatment_sessions.id` |
| `otp_type` | varchar(20) | No | `start`, `end` |
| `otp_hash` | text | No | Hashed OTP |
| `visible_from` | timestamptz | No | 30 min before session |
| `expires_at` | timestamptz | Yes | Expiry rule |
| `verified_at` | timestamptz | Yes | When successfully used |
| `verified_by_user_id` | uuid | Yes | Therapist user ID |
| `verify_attempt_count` | integer | No | Default 0 |
| `max_verify_attempts` | integer | No | Example 5 |
| `status` | varchar(40) | No | `active`, `verified`, `expired`, `cancelled` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## OTP Types

```text
start
end
```

## Statuses

```text
active
verified
expired
cancelled
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_session_otps` | `id` | Primary key |
| `uq_session_otp_type` | `treatment_session_id`, `otp_type` | Unique |
| `idx_session_otps_session` | `treatment_session_id` |
| `idx_session_otps_status` | `status`, `expires_at` |

## MVP OTP Rules

```text
- Start OTP and End OTP are visible only to patient.
- OTPs become visible 30 minutes before scheduled start time.
- OTPs are valid only for that session.
- OTPs cannot be reused.
- Start OTP expires if not used within the scheduled day window.
- End OTP expires after session is completed, cancelled, or marked not fulfilled.
```

---

# 6. `session_status_history`

## Purpose

Tracks session lifecycle transitions.

Useful for dispute/debugging.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_session_id` | uuid | No | FK to `treatment_sessions.id` |
| `old_status` | varchar(40) | Yes | Null initially |
| `new_status` | varchar(40) | No | New status |
| `changed_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `change_source` | varchar(40) | No | `therapist`, `admin`, `system` |
| `reason` | text | Yes | Required for admin override |
| `metadata` | jsonb | Yes | OTP ID, reason code, etc. |
| `created_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_session_status_history_session` | `treatment_session_id`, `created_at desc` |
| `idx_session_status_history_status` | `new_status`, `created_at desc` |

---

# 7. `first_session_assessments`

## Purpose

Stores therapist’s assessment and recommendation after the first session.

This form is mandatory before completing the first-session completion flow.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `treatment_session_id` | uuid | No | FK to first session |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `condition_summary` | text | No | Mandatory |
| `pain_or_problem_area` | text | No | Mandatory |
| `initial_assessment_notes` | text | No | Mandatory |
| `recommended_session_count` | integer | No | Example 7/10/15/20/30 |
| `recommended_frequency` | varchar(40) | No | `daily`, `alternate_day`, `weekly` |
| `exercise_or_advice_notes` | text | Yes | Optional |
| `additional_instructions` | text | Yes | Optional |
| `submitted_at` | timestamptz | No | Submission time |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_first_session_assessments` | `id` | Primary key |
| `uq_first_assessment_session` | `treatment_session_id` | Unique |
| `idx_first_assessment_plan` | `treatment_plan_id` |
| `idx_first_assessment_therapist` | `therapist_profile_id`, `created_at desc` |

## Attachment Handling

Optional assessment attachments should not be stored directly here.

Use existing foundation table:

```text
file_attachments
```

Example:

```text
subject_type = first_session_assessment
subject_id = first_session_assessments.id
attachment_type = supporting_document
```

---

# 8. `treatment_extension_requests`

## Purpose

Stores patient’s request to continue treatment with the same therapist.

Extension can be created:

```text
1. After first session completion
2. Before last session
3. After recently completed plan
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `extension_code` | varchar(40) | No | Human-readable unique code |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `patient_profile_id` | uuid | No | FK |
| `therapist_profile_id` | uuid | No | FK |
| `source` | varchar(50) | No | `first_assessment`, `patient_manual`, `near_completion` |
| `first_session_assessment_id` | uuid | Yes | FK if based on assessment |
| `requested_session_count` | integer | No | 7, 10, 15, 20, 30 |
| `requested_frequency` | varchar(40) | No | `daily`, `alternate_day`, `weekly` |
| `preferred_start_date` | date | No | Start date for extension |
| `patient_note` | text | Yes | Optional |
| `status` | varchar(50) | No | Current extension status |
| `therapist_response_reason` | text | Yes | Optional rejection reason |
| `requested_at` | timestamptz | No | When patient submitted |
| `expires_at` | timestamptz | No | Default 12 hours |
| `responded_at` | timestamptz | Yes | Therapist response time |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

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

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_extension_requests` | `id` | Primary key |
| `uq_extension_code` | `extension_code` | Unique |
| `idx_extension_plan` | `treatment_plan_id`, `created_at desc` |
| `idx_extension_therapist_status` | `therapist_profile_id`, `status` |
| `idx_extension_patient` | `patient_profile_id`, `created_at desc` |
| `idx_extension_expiry` | `status`, `expires_at` |

## Important MVP Rules

```text
- Extension is always sent to the same therapist.
- Therapist gets default 12 hours to accept/reject.
- If therapist rejects or request expires, patient is asked to create new booking.
- No automatic rematching in MVP.
- Therapist cannot accept extension if balance is below minimum active threshold.
- Accepted extension appends sessions to same treatment plan.
```

---

# 9. `treatment_extension_status_history`

## Purpose

Tracks extension request status transitions.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `extension_request_id` | uuid | No | FK to `treatment_extension_requests.id` |
| `old_status` | varchar(50) | Yes | Previous status |
| `new_status` | varchar(50) | No | New status |
| `changed_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `change_source` | varchar(40) | No | `patient`, `therapist`, `admin`, `system` |
| `reason` | text | Yes | Optional |
| `metadata` | jsonb | Yes | Extra context |
| `created_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_extension_status_history_request` | `extension_request_id`, `created_at desc` |
| `idx_extension_status_history_status` | `new_status`, `created_at desc` |

---

# 10. `treatment_pause_history`

## Purpose

Stores patient/admin pause and resume history.

Pause is required in MVP.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `paused_by_user_id` | uuid | No | Patient/admin user ID |
| `pause_source` | varchar(40) | No | `patient`, `admin`, `system` |
| `pause_reason` | text | Yes | Optional |
| `paused_at` | timestamptz | No | Pause start |
| `pause_until_date` | date | No | Max 7 days |
| `seventh_day_notified_at` | timestamptz | Yes | Notification tracking |
| `resumed_by_user_id` | uuid | Yes | Patient/admin user ID |
| `resumed_at` | timestamptz | Yes | Resume timestamp |
| `resume_note` | text | Yes | Optional |
| `auto_cancel_job_id` | uuid | Yes | FK to `background_jobs.id`, optional |
| `status` | varchar(40) | No | `active`, `resumed`, `auto_cancelled`, `cancelled` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Statuses

```text
active
resumed
auto_cancelled
cancelled
```

## Indexes

| Name | Columns |
|---|---|
| `idx_pause_history_plan` | `treatment_plan_id`, `created_at desc` |
| `idx_pause_history_status` | `status`, `pause_until_date` |

## Important MVP Rules

```text
- Pause applies to full treatment plan.
- Max pause duration is 7 days.
- Notify patient on 7th day.
- If no response, auto-cancel on 8th day.
- Sessions during pause are rescheduled or handled by admin if automatic rescheduling fails.
```

---

# 11. `session_reschedule_history`

## Purpose

Tracks session date/time changes caused by pause/resume or admin action.

Even if patient cannot reschedule individual sessions in MVP, the system/admin may need to reschedule sessions due to pause.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_session_id` | uuid | No | FK to `treatment_sessions.id` |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `old_scheduled_date` | date | No | Previous date |
| `old_scheduled_start_time` | time | No | Previous start |
| `old_scheduled_end_time` | time | No | Previous end |
| `new_scheduled_date` | date | No | New date |
| `new_scheduled_start_time` | time | No | New start |
| `new_scheduled_end_time` | time | No | New end |
| `reschedule_reason` | text | Yes | Reason |
| `reschedule_source` | varchar(40) | No | `pause_resume`, `admin`, `system` |
| `rescheduled_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `created_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_reschedule_history_session` | `treatment_session_id`, `created_at desc` |
| `idx_reschedule_history_plan` | `treatment_plan_id`, `created_at desc` |

---

# 12. `treatment_cancellation_logs`

## Purpose

Stores plan cancellation details.

This is useful because cancellation can happen by:

```text
patient
admin
super_admin
system auto-cancel after pause
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `cancelled_by_user_id` | uuid | Yes | FK to `users.id`, null for system |
| `cancel_source` | varchar(40) | No | `patient`, `admin`, `super_admin`, `system` |
| `cancellation_reason_code` | varchar(80) | Yes | Reason code |
| `cancellation_reason_text` | text | Yes | Free-text reason |
| `patient_unhappy_with_therapist` | boolean | Yes | From continuation/no flow if relevant |
| `remaining_sessions_cancelled_count` | integer | No | Count |
| `completed_sessions_count_at_cancel` | integer | No | Snapshot |
| `commission_reversal_required` | boolean | No | Always false for MVP |
| `created_at` | timestamptz | No | Default now |

## Cancellation Reason Codes

```text
patient_no_longer_needs_treatment
patient_unhappy_with_therapist
patient_unavailable
therapist_unavailable
therapist_suspended
repeated_not_fulfilled_sessions
admin_decision
pause_expired_auto_cancel
other
```

## Indexes

| Name | Columns |
|---|---|
| `idx_cancellation_logs_plan` | `treatment_plan_id`, `created_at desc` |
| `idx_cancellation_logs_source` | `cancel_source`, `created_at desc` |

## Important MVP Rule

```text
Commission already deducted for completed sessions is not reversed.
Remaining scheduled sessions are marked cancelled.
```

---

# 13. Optional Table: `therapist_treatment_support_requests`

## Purpose

Therapist cannot directly cancel or reschedule treatment in MVP.

So this table allows therapist to request admin intervention.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `request_code` | varchar(40) | No | Unique code |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `request_type` | varchar(60) | No | `cancel_plan`, `reschedule_session`, `admin_help`, `reassign_request` |
| `treatment_session_id` | uuid | Yes | FK if session-specific |
| `reason` | text | No | Therapist reason |
| `status` | varchar(40) | No | `open`, `reviewed`, `approved`, `rejected`, `closed` |
| `reviewed_by_user_id` | uuid | Yes | Admin user |
| `review_note` | text | Yes | Admin note |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Indexes

| Name | Columns |
|---|---|
| `idx_therapist_support_plan` | `treatment_plan_id`, `created_at desc` |
| `idx_therapist_support_therapist` | `therapist_profile_id`, `created_at desc` |
| `idx_therapist_support_status` | `status`, `created_at desc` |

## Recommendation

Include this in MVP if therapist app needs a “Request Help” or “Request Cancellation” button.

---

# 14. Key Flows Supported by These Tables

## 14.1 Treatment Plan Creation After Booking Acceptance

When booking is accepted:

Insert into:

```text
treatment_plans
treatment_plan_status_history
treatment_sessions
session_otps
session_status_history
notifications
```

Update:

```text
booking_requests.status = assigned
```

Initial plan:

```text
planned_session_count = 1
completed_session_count = 0
status = active
```

Initial session:

```text
session_number = 1
is_first_session = true
status = scheduled
```

---

## 14.2 Session Start

Therapist enters Start OTP.

Validate:

```text
session status = scheduled
OTP type = start
OTP status = active
current time >= visible_from
OTP hash matches
OTP not already used
```

Update:

```text
treatment_sessions.status = started
treatment_sessions.started_at = now()
session_otps.status = verified
session_otps.verified_at = now()
session_status_history
```

---

## 14.3 First Session End

Therapist submits First Session Assessment Form.

Then therapist enters End OTP.

Validate:

```text
session status = started
is_first_session = true
first_session_assessment exists
End OTP valid
```

Update:

```text
treatment_sessions.status = completed
treatment_sessions.completed_at = now()
session_otps.status = verified
treatment_plans.completed_session_count += 1
session_status_history
notifications
```

Then next step:

```text
commission deduction happens in payment/commission module
patient gets continuation prompt
```

---

## 14.4 Normal Session End

For non-first sessions:

Validate End OTP.

Update:

```text
treatment_sessions.status = completed
treatment_plans.completed_session_count += 1
```

Then:

```text
commission deduction
check if all sessions completed
if yes, mark plan completed unless extension pending
```

---

## 14.5 Extension Accepted

When therapist accepts extension:

Insert future sessions into:

```text
treatment_sessions
session_otps
session_status_history
```

Update:

```text
treatment_extension_requests.status = sessions_appended
treatment_plans.planned_session_count += requested_session_count
treatment_plans.status = active
```

---

## 14.6 Patient Pauses Treatment

Insert:

```text
treatment_pause_history
treatment_plan_status_history
```

Update:

```text
treatment_plans.status = paused
treatment_plans.current_pause_started_at = now()
treatment_plans.pause_until_date = selected/max date
```

Create job:

```text
background_jobs.job_type = pause_expiry_check
```

---

## 14.7 Patient Cancels Treatment

Insert:

```text
treatment_cancellation_logs
treatment_plan_status_history
session_status_history
notifications
audit_logs if admin/super_admin
```

Update:

```text
treatment_plans.status = cancelled
remaining scheduled sessions = cancelled
```

No commission reversal.

---

# 15. Relationship Summary

```text
booking_requests
   └── treatment_plans
          ├── treatment_plan_status_history
          ├── treatment_sessions
          │       ├── session_otps
          │       ├── session_status_history
          │       └── session_reschedule_history
          │
          ├── first_session_assessments
          ├── treatment_extension_requests
          │       └── treatment_extension_status_history
          │
          ├── treatment_pause_history
          ├── treatment_cancellation_logs
          └── therapist_treatment_support_requests
```

---

# 16. Recommended Migration Order for 3C.4

```text
025_create_treatment_plans.sql
026_create_treatment_plan_status_history.sql

027_create_treatment_sessions.sql
028_create_session_otps.sql
029_create_session_status_history.sql

030_create_first_session_assessments.sql

031_create_treatment_extension_requests.sql
032_create_treatment_extension_status_history.sql

033_create_treatment_pause_history.sql
034_create_session_reschedule_history.sql
035_create_treatment_cancellation_logs.sql

036_create_therapist_treatment_support_requests.sql
```

---

# 17. MVP Must-Have Tables

For MVP, I recommend building all of these:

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

The most important ones are:

```text
treatment_plans
treatment_sessions
session_otps
first_session_assessments
treatment_extension_requests
treatment_pause_history
treatment_cancellation_logs
```

---

# 18. Important Design Notes

## 18.1 Keep OTPs Separate

Do not store OTPs directly in `treatment_sessions`.

Use:

```text
session_otps
```

This keeps OTP lifecycle clean and secure.

---

## 18.2 First Session Assessment Is Mandatory

For first session completion:

```text
first_session_assessment must exist before End OTP completion is accepted.
```

Additional document upload remains optional.

---

## 18.3 Commission Deduction Is Not Stored Here

Session completion triggers commission deduction, but commission tables will be designed in the next step.

Do not add commission fields directly into `treatment_sessions` except maybe later for read optimization.

The source of truth should be:

```text
commission_deductions
therapist_commission_ledger
```

---

## 18.4 Plan Counts Are Cached

`treatment_plans.completed_session_count` is a cached summary.

The source of truth is still:

```text
treatment_sessions
```

Whenever session status changes, update plan counts transactionally.

---

## 18.5 Use Status History Tables

For important lifecycle entities, status history is worth it:

```text
treatment_plan_status_history
session_status_history
treatment_extension_status_history
```

This will help during admin dispute handling.

---

# 19. What Comes Next

Next step should be:

```text
Step 3C.5 - Payment, Recharge, Commission Balance, Commission Deduction, Ledger Tables
```

This will cover:

```text
therapist_commission_balances
therapist_recharges
payment_gateway_events
commission_profiles
commission_slabs
commission_deductions
commission_ledger_entries
balance_adjustments
```