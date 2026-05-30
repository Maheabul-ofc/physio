# Step 3C.2 - Patient, Therapist Profile, Therapist Onboarding, and Availability Tables

This step designs the tables that sit **above the foundation/auth tables**.

Important separation:

```text
users = login identity
patient_profiles = patient business profile
therapist_profiles = therapist professional profile
therapist_onboarding = approval lifecycle
therapist_availability = matching availability
```

---

# 1. Tables in This Step

We will design these tables:

```text
patient_profiles
patient_locations

therapist_profiles
therapist_therapy_types
therapist_documents
therapist_onboarding_reviews
therapist_availability_windows
therapist_status_history
```

Optional but useful later:

```text
therapist_profile_change_requests
```

For MVP, the first 8 tables are enough.

---

# 2. Patient Tables

## 2.1 `patient_profiles`

### Purpose

Stores patient-specific profile details.

Do not put these fields in `users`, because `users` should remain a common auth identity table.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id`, unique |
| `full_name` | varchar(150) | Yes | Can be filled after first login |
| `gender` | varchar(20) | Yes | `male`, `female`, `other` |
| `date_of_birth` | date | Yes | Optional for MVP |
| `profile_photo_file_id` | uuid | Yes | FK to `uploaded_files.id` |
| `emergency_contact_name` | varchar(150) | Yes | Optional |
| `emergency_contact_phone` | varchar(24) | Yes | Optional |
| `status` | varchar(32) | No | `active`, `inactive`, `blocked` |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_patient_profiles` | `id` | Primary key |
| `uq_patient_profiles_user_id` | `user_id` | Unique |
| `idx_patient_profiles_status` | `status` | Index |

### Notes

For MVP, patient profile can be lightweight. The most important patient data for booking is the **booking location**, not profile address.

---

## 2.2 `patient_locations`

### Purpose

Stores saved booking locations for the patient.

This is separate from patient profile because:

- Patient may book treatment for home, office, parent’s house, etc.
- Last-used booking location should be remembered.
- Matching should use booking location, not profile location.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `label` | varchar(80) | Yes | `Home`, `Office`, `Parent House` |
| `contact_person_name` | varchar(150) | Yes | Optional |
| `contact_phone_e164` | varchar(24) | Yes | Optional |
| `address_line1` | text | No | Main address |
| `address_line2` | text | Yes | Landmark/floor/building |
| `city` | varchar(100) | Yes | City |
| `state` | varchar(100) | Yes | State |
| `pincode` | varchar(20) | Yes | Postal code |
| `latitude` | decimal(10,7) | No | Required for matching |
| `longitude` | decimal(10,7) | No | Required for matching |
| `is_default` | boolean | No | Default false |
| `last_used_at` | timestamptz | Yes | Used for prefill |
| `is_active` | boolean | No | Default true |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_patient_locations` | `id` | Primary key |
| `idx_patient_locations_patient` | `patient_profile_id`, `is_active` | Index |
| `idx_patient_locations_last_used` | `patient_profile_id`, `last_used_at desc` | Index |
| `idx_patient_locations_geo` | `latitude`, `longitude` | Index |

### MVP Rule

For MVP, latitude and longitude should be mandatory for booking locations because therapist matching depends on distance.

---

# 3. Therapist Profile Tables

## 3.1 `therapist_profiles`

### Purpose

Stores therapist professional profile, onboarding status, and operational eligibility fields.

A therapist can log in through OTP, but they cannot receive bookings until this profile is completed and approved.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `user_id` | uuid | No | FK to `users.id`, unique |
| `full_name` | varchar(150) | No | Mandatory |
| `gender` | varchar(20) | No | `male`, `female`, `other` |
| `date_of_birth` | date | No | Mandatory |
| `email` | varchar(150) | Yes | Optional |
| `profile_photo_file_id` | uuid | Yes | FK to `uploaded_files.id` |
| `qualification` | varchar(80) | No | `bpt`, `mpt`, `phd`, `pediatric`, etc. |
| `years_of_experience` | integer | No | Mandatory |
| `registration_number` | varchar(120) | Yes | Optional for MVP |
| `bio` | text | Yes | Optional |
| `languages_known` | jsonb | Yes | Example: `["English", "Hindi", "Assamese"]` |
| `current_address_line1` | text | No | Mandatory |
| `current_address_line2` | text | Yes | Optional |
| `city` | varchar(100) | Yes | City |
| `state` | varchar(100) | Yes | State |
| `pincode` | varchar(20) | Yes | Postal code |
| `base_location_address` | text | No | Base/service location text |
| `base_latitude` | decimal(10,7) | No | Used for distance matching |
| `base_longitude` | decimal(10,7) | No | Used for distance matching |
| `preferred_service_radius_km` | integer | No | Example: 5, 7, 10 |
| `onboarding_status` | varchar(40) | No | See statuses below |
| `operational_status` | varchar(40) | No | `active`, `inactive`, `suspended` |
| `is_profile_complete` | boolean | No | Default false |
| `approved_at` | timestamptz | Yes | Set after admin approval |
| `approved_by_user_id` | uuid | Yes | FK to `users.id` |
| `rejected_at` | timestamptz | Yes | Set after rejection |
| `rejection_reason` | text | Yes | Latest rejection reason |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Therapist Onboarding Statuses

```text
profile_incomplete
pending_review
approved
rejected
pending_re_review
```

### Therapist Operational Statuses

```text
active
inactive
suspended
```

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_profiles` | `id` | Primary key |
| `uq_therapist_profiles_user_id` | `user_id` | Unique |
| `idx_therapist_profiles_onboarding_status` | `onboarding_status` | Index |
| `idx_therapist_profiles_operational_status` | `operational_status` | Index |
| `idx_therapist_profiles_gender` | `gender` | Index |
| `idx_therapist_profiles_location` | `base_latitude`, `base_longitude` | Index |

### Important Rule

A therapist is not booking-eligible just because `operational_status = active`.

Booking eligibility requires:

```text
onboarding_status = approved
operational_status = active
availability exists
supports requested therapy type
balance >= minimum active threshold
not suspended
matches gender/location/time rules
```

---

## 3.2 `therapist_therapy_types`

### Purpose

Stores which therapy types a therapist can handle.

Example:

- BPT
- MPT
- PhD
- Pediatric

This should not be stored only as a JSON array in `therapist_profiles`, because matching needs to filter by therapy type.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `therapy_type_code` | varchar(50) | No | `bpt`, `mpt`, `phd`, `pediatric` |
| `is_active` | boolean | No | Default true |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_therapy_types` | `id` | Primary key |
| `uq_therapist_therapy_type` | `therapist_profile_id`, `therapy_type_code` | Unique |
| `idx_therapist_therapy_types_code` | `therapy_type_code`, `is_active` | Index |

### Note

Later, `therapy_type_code` can reference a proper `therapy_types` table. For MVP, using a code is acceptable.

---

# 4. Therapist Document Tables

## 4.1 `therapist_documents`

### Purpose

Stores documents uploaded by therapists during onboarding.

Even though MVP approval is done at the **profile level**, this table is still needed to know which documents were uploaded.

### Mandatory Document Types

```text
government_id
qualification_certificate
professional_registration_certificate
profile_photo
```

Optional:

```text
experience_certificate
specialization_certificate
other
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `uploaded_file_id` | uuid | No | FK to `uploaded_files.id` |
| `document_type` | varchar(80) | No | Example: `government_id` |
| `document_number` | varchar(150) | Yes | Optional, for registration/Govt ID |
| `issuing_authority` | varchar(150) | Yes | Optional |
| `issued_date` | date | Yes | Optional |
| `expiry_date` | date | Yes | Optional |
| `status` | varchar(40) | No | `submitted`, `replaced`, `removed` |
| `uploaded_at` | timestamptz | No | Default now |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_documents` | `id` | Primary key |
| `idx_therapist_documents_profile` | `therapist_profile_id` | Index |
| `idx_therapist_documents_type` | `document_type` | Index |
| `idx_therapist_documents_status` | `status` | Index |

### Important MVP Decision

Do **not** build document-level approval in MVP.

Admin reviews all documents and approves/rejects the therapist profile as a whole.

So avoid statuses like:

```text
document_approved
document_rejected
```

unless the client later asks for document-level verification.

---

# 5. Therapist Onboarding Review Table

## 5.1 `therapist_onboarding_reviews`

### Purpose

Stores every onboarding submission/review cycle.

This is useful because a therapist can be:

- Submitted for review
- Rejected
- Resubmitted
- Approved
- Sent for re-review after critical profile change

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `review_type` | varchar(40) | No | `initial_review`, `re_review` |
| `status` | varchar(40) | No | `pending`, `approved`, `rejected`, `resubmission_requested` |
| `submitted_at` | timestamptz | No | When therapist submitted |
| `reviewed_by_user_id` | uuid | Yes | Admin user ID |
| `reviewed_at` | timestamptz | Yes | Review time |
| `review_note` | text | Yes | Admin note |
| `rejection_reason` | text | Yes | Required if rejected |
| `profile_snapshot` | jsonb | Yes | Snapshot of submitted data |
| `document_snapshot` | jsonb | Yes | Snapshot of uploaded document refs |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_onboarding_reviews` | `id` | Primary key |
| `idx_therapist_reviews_profile` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_therapist_reviews_status` | `status` | Index |
| `idx_therapist_reviews_reviewer` | `reviewed_by_user_id` | Index |

### Important Rule

Whenever admin approves or rejects therapist onboarding:

1. Update `therapist_onboarding_reviews`.
2. Update `therapist_profiles.onboarding_status`.
3. Create an `audit_logs` entry.
4. Create therapist notification.

---

# 6. Therapist Availability Tables

## 6.1 `therapist_availability_windows`

### Purpose

Stores simple weekly availability windows for therapists.

This supports MVP matching without building a full calendar system.

Example:

```text
Monday: 08:00-13:00
Monday: 16:00-20:00
Tuesday: 09:00-14:00
```

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `day_of_week` | smallint | No | 0 = Sunday, 1 = Monday, etc. |
| `start_time` | time | No | Availability start |
| `end_time` | time | No | Availability end |
| `is_active` | boolean | No | Default true |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_availability_windows` | `id` | Primary key |
| `idx_therapist_availability_profile` | `therapist_profile_id`, `day_of_week`, `is_active` | Index |

### Validation Rules

At application level:

```text
day_of_week must be between 0 and 6
start_time must be less than end_time
availability window should not overlap existing active windows for same therapist/day
```

### Matching Rule

If patient selects:

```text
Preferred start time: 09:00
Standard session duration: 60 minutes
```

Then therapist is available only if:

```text
09:00 >= start_time
10:00 <= end_time
no overlapping scheduled session exists
```

Existing sessions will be checked later from `treatment_sessions`.

---

# 7. Therapist Status History Table

## 7.1 `therapist_status_history`

### Purpose

Tracks operational status changes for therapist.

Useful for:

- Admin deactivation
- Super Admin suspension
- Reactivation
- Low balance auto-inactivation
- Manual status correction

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `old_status` | varchar(40) | Yes | Previous status |
| `new_status` | varchar(40) | No | New status |
| `reason` | text | Yes | Mandatory for admin/super admin changes |
| `changed_by_user_id` | uuid | Yes | FK to `users.id`; null for system |
| `change_source` | varchar(40) | No | `admin`, `super_admin`, `system` |
| `metadata` | jsonb | Yes | Extra context |
| `created_at` | timestamptz | No | Default now |

### Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_status_history` | `id` | Primary key |
| `idx_therapist_status_history_profile` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_therapist_status_history_new_status` | `new_status` | Index |

### Note

This does not replace `audit_logs`.

Use both:

- `therapist_status_history` = domain history.
- `audit_logs` = global admin/system audit trail.

---

# 8. Optional Table: `therapist_profile_change_requests`

For MVP, this table is optional.

You need this only if you want therapist profile changes after approval to go through a clean review workflow.

If you want to keep MVP simpler, skip this table and directly update `therapist_profiles.onboarding_status = pending_re_review` when critical fields change.

## 8.1 `therapist_profile_change_requests`

### Purpose

Stores critical profile/document changes that need admin re-review.

### Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK |
| `change_type` | varchar(60) | No | `profile_update`, `document_update`, `location_update` |
| `old_values` | jsonb | Yes | Previous values |
| `new_values` | jsonb | No | Requested values |
| `status` | varchar(40) | No | `pending`, `approved`, `rejected`, `cancelled` |
| `submitted_at` | timestamptz | No | Submission time |
| `reviewed_by_user_id` | uuid | Yes | Admin |
| `reviewed_at` | timestamptz | Yes | Review time |
| `review_note` | text | Yes | Admin note |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

### Recommendation

For MVP, **skip this table initially** unless the client specifically wants approval of changes before applying them.

Use this simpler MVP rule:

```text
If therapist changes critical profile fields, update the profile but set onboarding_status = pending_re_review.
Therapist cannot receive new bookings until re-approved.
Existing treatment plans can continue unless admin suspends the therapist.
```

---

# 9. Relationship Summary

```text
users
  ├── patient_profiles
  │       └── patient_locations
  │
  └── therapist_profiles
          ├── therapist_therapy_types
          ├── therapist_documents
          ├── therapist_onboarding_reviews
          ├── therapist_availability_windows
          └── therapist_status_history
```

---

# 10. Important Business Rules Supported

## 10.1 Patient Booking Location Rule

Supported by:

```text
patient_locations
```

Rules:

```text
- Patient can save multiple locations.
- Last-used location can be prefilled.
- Booking location is separate from profile address.
- Matching uses booking location latitude/longitude.
```

---

## 10.2 Therapist Onboarding Rule

Supported by:

```text
therapist_profiles
therapist_documents
therapist_onboarding_reviews
```

Rules:

```text
- Therapist can log in before approval.
- Therapist cannot receive bookings until approved.
- Admin approves/rejects profile as a whole.
- Rejected therapist can resubmit.
- Critical updates after approval require re-review.
```

---

## 10.3 Therapist Availability Rule

Supported by:

```text
therapist_availability_windows
```

Rules:

```text
- Therapist must add at least one active availability window before approval.
- Patient selects preferred start time only.
- Backend checks whether therapist is available for standard session duration.
- Existing scheduled sessions are checked later from treatment_sessions.
```

---

## 10.4 Therapist Matching Rule

Supported partly by:

```text
therapist_profiles
therapist_therapy_types
therapist_availability_windows
```

Later matching will also need:

```text
therapist_commission_balances
treatment_sessions
treatment_plans
booking_matching_attempts
```

---

# 11. Recommended Migration Order for 3C.2

```text
012_create_patient_profiles.sql
013_create_patient_locations.sql
014_create_therapist_profiles.sql
015_create_therapist_therapy_types.sql
016_create_therapist_documents.sql
017_create_therapist_onboarding_reviews.sql
018_create_therapist_availability_windows.sql
019_create_therapist_status_history.sql
```

Optional:

```text
020_create_therapist_profile_change_requests.sql
```

---

# 12. My Recommendation for MVP

For MVP, build these tables:

```text
patient_profiles
patient_locations
therapist_profiles
therapist_therapy_types
therapist_documents
therapist_onboarding_reviews
therapist_availability_windows
therapist_status_history
```

Skip this for now:

```text
therapist_profile_change_requests
```

Because we can handle re-review using:

```text
therapist_profiles.onboarding_status = pending_re_review
therapist_onboarding_reviews.review_type = re_review
audit_logs
```

Next, we should proceed with:

```text
Step 3C.3 - Booking & Matching Tables
```

This will cover:

```text
booking_requests
booking_matching_runs
booking_matching_attempts
booking_assignment_history
```