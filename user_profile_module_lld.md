# Home Visit Physiotherapy Application  
## User / Profile Module LLD  
**Version:** 1.0  
**Audience:** Backend interns, frontend/mobile interns, reviewers  
**Status:** Intern-ready, production-safe draft

---

## 1. Purpose

This document defines the **User / Profile Module** for the Home Visit Physiotherapy application.

This module covers:

- shared user identity fields for all user types
- patient profile APIs
- therapist profile APIs
- profile validation rules
- DB tables required for profile storage
- profile completion rules after login
- admin access to user and profile data
- status handling such as active, blocked, deleted
- implementation guidance for a Go backend

This module is intentionally focused on **profile and identity data**.  
It does **not** cover OTP generation/verification, JWT issuance, or authorization internals in detail.

---

## 2. Goals

The User / Profile Module should provide:

1. a clean **base user record** for every actor in the system
2. role-specific profile records for:
   - patient
   - therapist
3. APIs for:
   - get my profile
   - update my profile
   - admin get profile
   - admin update limited profile/admin-controlled fields
4. strict validations so downstream modules rely on high-quality data
5. profile completion tracking for onboarding and booking readiness
6. safe separation between:
   - authentication data
   - identity data
   - operational/business profile data

---

## 3. User Types Covered

For this module we support:

- **Patient**
- **Therapist**
- **Admin** (base user only; admin profile is minimal for now)

This document mainly expands **Patient + Therapist** because those are operationally critical.

---

## 4. Design Principles

### 4.1 Keep `users` table small and stable
The `users` table should only contain shared identity and lifecycle fields.

### 4.2 Put role-specific fields in separate tables
Patient-specific and therapist-specific fields should not be mixed into the shared `users` table.

### 4.3 Do not store authentication credentials here
OTP vendor state, refresh tokens, password hashes, challenges, and sessions remain in auth-related tables.

### 4.4 Support partial onboarding
Mobile OTP login may create a user before full profile completion.  
Therefore profiles must support **incomplete but valid drafts**.

### 4.5 Make admin-controlled flags explicit
Operational fields like approval status, onboarding verification, and visibility should be explicit in therapist data.

---

## 5. High-Level Data Model

### 5.1 Core entities

- `users`
- `patient_profiles`
- `therapist_profiles`
- `therapist_service_areas`
- `therapist_availability_templates`
- `therapist_documents`

### 5.2 Ownership model

- one `users` row per human account
- one optional `patient_profiles` row for patient users
- one optional `therapist_profiles` row for therapist users
- one therapist can have many service areas
- one therapist can have many availability template rows
- one therapist can have many uploaded documents

---

## 6. Status Model

### 6.1 User lifecycle status
Stored in `users.status`

Suggested values:

- `ACTIVE`
- `BLOCKED`
- `DELETED`

Meaning:

- `ACTIVE`: user can use the app, subject to auth and role rules
- `BLOCKED`: user exists, cannot continue normal operations
- `DELETED`: soft-deleted state, hidden from normal flows

### 6.2 Profile completion status
Derived, not necessarily stored as a single source of truth.

Suggested practical fields:

- `users.profile_completion_percent`
- `users.is_profile_completed`

These are convenience fields and can be recalculated by backend.

### 6.3 Therapist operational status
Stored separately in `therapist_profiles`

Suggested values:

- `DRAFT`
- `PENDING_REVIEW`
- `APPROVED`
- `REJECTED`
- `SUSPENDED`

Meaning:

- `DRAFT`: therapist has started profile but not submitted
- `PENDING_REVIEW`: therapist submitted for admin review
- `APPROVED`: therapist can become visible for matching if other conditions are met
- `REJECTED`: admin rejected profile/documents; therapist must update and resubmit
- `SUSPENDED`: admin/ops suspended therapist from new assignments

### 6.4 Therapist availability/visibility status
Separate from approval.  
Suggested booleans:

- `is_verified`
- `is_visible_for_matching`
- `is_accepting_new_patients`

This keeps operational logic flexible.

---

## 7. API Design Overview

Base path suggestion:

`/v1`

### 7.1 Patient APIs
- `GET /v1/me`
- `PATCH /v1/me`
- `GET /v1/patient-profile/me`
- `PATCH /v1/patient-profile/me`

### 7.2 Therapist APIs
- `GET /v1/me`
- `PATCH /v1/me`
- `GET /v1/therapist-profile/me`
- `PATCH /v1/therapist-profile/me`
- `POST /v1/therapist-profile/me/submit`
- `GET /v1/therapist-profile/me/documents`
- `POST /v1/therapist-profile/me/documents`
- `DELETE /v1/therapist-profile/me/documents/{documentId}`

### 7.3 Admin APIs
- `GET /v1/admin/users/{userId}`
- `GET /v1/admin/patient-profiles/{userId}`
- `GET /v1/admin/therapist-profiles/{userId}`
- `PATCH /v1/admin/users/{userId}`
- `PATCH /v1/admin/therapist-profiles/{userId}`
- `POST /v1/admin/therapist-profiles/{userId}/approve`
- `POST /v1/admin/therapist-profiles/{userId}/reject`
- `POST /v1/admin/therapist-profiles/{userId}/suspend`

---

## 8. API Contract Details

---

## 8.1 GET /v1/me

### Purpose
Fetch common authenticated user information.

### Auth
Required

### Allowed roles
- patient
- therapist
- admin

### Response
```json
{
  "user_id": "uuid",
  "role": "PATIENT",
  "full_name": "Rahim Ali",
  "phone_e164": "+919999999999",
  "email": "rahim@example.com",
  "gender": "MALE",
  "date_of_birth": "1998-02-01",
  "profile_photo_url": "https://cdn.example.com/...",
  "status": "ACTIVE",
  "is_profile_completed": false,
  "profile_completion_percent": 60,
  "created_at": "2026-04-23T09:00:00Z",
  "updated_at": "2026-04-23T10:00:00Z"
}
```

### Notes
- This endpoint returns only shared user fields.
- Role-specific fields come from profile endpoints.

---

## 8.2 PATCH /v1/me

### Purpose
Update shared editable user fields.

### Auth
Required

### Allowed roles
- patient
- therapist
- admin

### Editable fields
Suggested editable fields:

- `full_name`
- `email`
- `gender`
- `date_of_birth`
- `profile_photo_url`

### Request
```json
{
  "full_name": "Rahim Ali",
  "email": "rahim@example.com",
  "gender": "MALE",
  "date_of_birth": "1998-02-01",
  "profile_photo_url": "https://cdn.example.com/..."
}
```

### Validation
- at least one field must be present
- email must be valid if provided
- date of birth cannot be in the future
- gender must be from allowed enum
- `phone_e164` should not be editable here if phone change requires OTP re-verification

### Response
Returns updated shared profile payload.

---

## 8.3 GET /v1/patient-profile/me

### Purpose
Fetch patient-specific profile.

### Auth
Required

### Allowed roles
- patient

### Response
```json
{
  "user_id": "uuid",
  "emergency_contact_name": "Abdul Karim",
  "emergency_contact_phone_e164": "+918888888888",
  "address_line1": "Ward No 3",
  "address_line2": "Near Main Road",
  "landmark": "Near Masjid",
  "city": "Barpeta",
  "state": "Assam",
  "postal_code": "781301",
  "latitude": 26.321234,
  "longitude": 91.001234,
  "preferred_therapist_gender": "FEMALE",
  "allow_male_therapist": false,
  "medical_notes": "Lower back pain history",
  "created_at": "2026-04-23T09:00:00Z",
  "updated_at": "2026-04-23T10:00:00Z"
}
```

### Notes
- `medical_notes` should remain short and operational.
- Full EMR/medical records should be a separate module if needed later.

---

## 8.4 PATCH /v1/patient-profile/me

### Purpose
Create or update patient-specific profile.

### Auth
Required

### Allowed roles
- patient

### Upsert behavior
Recommended: **upsert**
- if no row exists, create one
- else update existing row

### Request
```json
{
  "emergency_contact_name": "Abdul Karim",
  "emergency_contact_phone_e164": "+918888888888",
  "address_line1": "Ward No 3",
  "address_line2": "Near Main Road",
  "landmark": "Near Masjid",
  "city": "Barpeta",
  "state": "Assam",
  "postal_code": "781301",
  "latitude": 26.321234,
  "longitude": 91.001234,
  "preferred_therapist_gender": "FEMALE",
  "allow_male_therapist": false,
  "medical_notes": "Lower back pain history"
}
```

### Validation
- emergency contact phone must be valid E.164 if present
- postal code must follow India PIN format if India-only system
- latitude must be between -90 and 90
- longitude must be between -180 and 180
- if `preferred_therapist_gender=MALE`, `allow_male_therapist` should be true
- if `preferred_therapist_gender=FEMALE`, `allow_male_therapist` may be false
- if gender preference is `ANY`, allow both

### Response
Updated patient profile.

---

## 8.5 GET /v1/therapist-profile/me

### Purpose
Fetch therapist-specific profile.

### Auth
Required

### Allowed roles
- therapist

### Response
```json
{
  "user_id": "uuid",
  "registration_number": "PT-ASSAM-12345",
  "years_of_experience": 5,
  "qualification_level": "MPT",
  "specializations": ["ORTHO", "NEURO"],
  "bio": "Experienced home visit physiotherapist",
  "languages_spoken": ["EN", "HI", "BN"],
  "consultation_mode": "HOME_VISIT",
  "default_service_radius_km": 5,
  "approval_status": "PENDING_REVIEW",
  "is_verified": false,
  "is_visible_for_matching": false,
  "is_accepting_new_patients": false,
  "bank_account_holder_name": null,
  "bank_account_number_masked": null,
  "bank_ifsc": null,
  "created_at": "2026-04-23T09:00:00Z",
  "updated_at": "2026-04-23T10:00:00Z",
  "service_areas": [
    {
      "id": "uuid",
      "city": "Guwahati",
      "locality": "Beltola",
      "postal_code": "781028",
      "latitude": 26.111111,
      "longitude": 91.777777,
      "radius_km": 5
    }
  ],
  "availability_templates": [
    {
      "id": "uuid",
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "13:00:00",
      "is_active": true
    }
  ]
}
```

### Notes
- `specializations` may be stored as JSONB or normalized to a separate table later
- masked bank info is optional and only if settlements are needed in this module boundary

---

## 8.6 PATCH /v1/therapist-profile/me

### Purpose
Create or update therapist-specific profile draft.

### Auth
Required

### Allowed roles
- therapist

### Upsert behavior
Recommended: upsert

### Request
```json
{
  "registration_number": "PT-ASSAM-12345",
  "years_of_experience": 5,
  "qualification_level": "MPT",
  "specializations": ["ORTHO", "NEURO"],
  "bio": "Experienced home visit physiotherapist",
  "languages_spoken": ["EN", "HI", "BN"],
  "default_service_radius_km": 5,
  "service_areas": [
    {
      "city": "Guwahati",
      "locality": "Beltola",
      "postal_code": "781028",
      "latitude": 26.111111,
      "longitude": 91.777777,
      "radius_km": 5
    }
  ],
  "availability_templates": [
    {
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "13:00:00",
      "is_active": true
    },
    {
      "day_of_week": 3,
      "start_time": "14:00:00",
      "end_time": "18:00:00",
      "is_active": true
    }
  ]
}
```

### Validation
- registration number required before submission
- years of experience must be between 0 and 60
- qualification level must be from supported enum
- service radius must be positive and capped, for example `1..50`
- at least one service area required before submission
- at least one availability template required before submission
- start time must be before end time
- day of week should be `0..6` or `1..7`, but pick one convention and freeze it early
- duplicate overlapping availability rows for same day should be rejected
- bio max length, example: 1000 chars

### Notes
- PATCH may save incomplete drafts
- final required-field enforcement should happen on submit endpoint

---

## 8.7 POST /v1/therapist-profile/me/submit

### Purpose
Therapist submits completed profile for admin review.

### Auth
Required

### Allowed roles
- therapist

### Validation before submit
Must verify:

- shared profile required fields completed
- therapist profile required fields completed
- required documents uploaded
- at least one service area exists
- at least one availability template exists

### State transition
- `DRAFT` -> `PENDING_REVIEW`
- `REJECTED` -> `PENDING_REVIEW` allowed after corrections
- `APPROVED` should generally not be re-submitted through same endpoint

### Response
```json
{
  "user_id": "uuid",
  "approval_status": "PENDING_REVIEW",
  "submitted_at": "2026-04-23T12:00:00Z",
  "message": "Profile submitted successfully for admin review."
}
```

---

## 8.8 GET /v1/therapist-profile/me/documents

### Purpose
Fetch therapist uploaded documents metadata.

### Auth
Required

### Allowed roles
- therapist

### Response
```json
{
  "documents": [
    {
      "id": "uuid",
      "document_type": "REGISTRATION_CERTIFICATE",
      "file_url": "https://cdn.example.com/...",
      "verification_status": "PENDING",
      "uploaded_at": "2026-04-23T10:00:00Z"
    }
  ]
}
```

---

## 8.9 POST /v1/therapist-profile/me/documents

### Purpose
Upload or register therapist document metadata.

### Auth
Required

### Allowed roles
- therapist

### Recommended flow
Prefer 2-step upload:

1. backend generates signed upload URL or accepts multipart
2. backend stores metadata row after upload completes

### Request
```json
{
  "document_type": "REGISTRATION_CERTIFICATE",
  "file_url": "https://cdn.example.com/..."
}
```

### Validation
- document type must be enum
- only supported mime types
- max file size limit
- one active document per required type, unless versioning is intentionally supported

---

## 8.10 DELETE /v1/therapist-profile/me/documents/{documentId}

### Purpose
Delete a therapist document before or after rejection, subject to rules.

### Auth
Required

### Allowed roles
- therapist

### Rules
- if already approved and document is compliance-critical, deletion may be blocked
- safer option: soft-delete document and require re-upload

---

## 8.11 GET /v1/admin/users/{userId}

### Purpose
Admin fetches shared user record.

### Auth
Required

### Allowed roles
- admin
- super admin / ops admin if supported

### Response
Shared `users` payload plus role list.

---

## 8.12 GET /v1/admin/patient-profiles/{userId}

### Purpose
Admin fetches patient profile by user id.

### Auth
Required

### Allowed roles
- admin

### Notes
Useful for support, booking review, and operational checks.

---

## 8.13 GET /v1/admin/therapist-profiles/{userId}

### Purpose
Admin fetches therapist profile, areas, availability, and documents.

### Auth
Required

### Allowed roles
- admin

### Notes
This is the core review endpoint for therapist onboarding.

---

## 8.14 PATCH /v1/admin/users/{userId}

### Purpose
Admin updates admin-controlled user fields.

### Editable fields
Suggested:

- `status`
- `full_name` (only for support corrections if needed)
- `email`
- `is_profile_completed` only if truly needed; generally avoid manual override

### Strong recommendation
Do **not** let admin change `phone_e164` casually. That should remain controlled through secure identity update flow.

---

## 8.15 PATCH /v1/admin/therapist-profiles/{userId}

### Purpose
Admin updates therapist operational fields.

### Editable fields
Suggested:

- `is_verified`
- `is_visible_for_matching`
- `is_accepting_new_patients`
- `notes_internal`
- `approval_status` only if transition rules are respected

---

## 8.16 POST /v1/admin/therapist-profiles/{userId}/approve

### Purpose
Approve therapist for activation.

### Effects
Suggested changes:

- `approval_status = APPROVED`
- `is_verified = true`
- `is_visible_for_matching = true` only if other business conditions are met
- `approved_at = now()`
- `approved_by = admin_user_id`

---

## 8.17 POST /v1/admin/therapist-profiles/{userId}/reject

### Purpose
Reject therapist profile.

### Request
```json
{
  "reason": "Registration certificate is unclear. Please re-upload."
}
```

### Effects
- `approval_status = REJECTED`
- `rejection_reason` saved
- optionally `is_visible_for_matching = false`

---

## 8.18 POST /v1/admin/therapist-profiles/{userId}/suspend

### Purpose
Suspend therapist from operations.

### Request
```json
{
  "reason": "Repeated policy violation"
}
```

### Effects
- `approval_status = SUSPENDED`
- `is_visible_for_matching = false`
- `is_accepting_new_patients = false`

---

## 9. Validation Rules

---

## 9.1 Shared user validations

### full_name
- required for profile completion
- length: 2 to 120
- trim spaces
- reject all-whitespace
- allow letters, common punctuation, spaces

### phone_e164
- required in `users`
- must be unique
- stored in canonical E.164 format
- not editable without verified phone change flow

### email
- optional for patient and therapist unless business requires
- unique if present
- lowercase normalization recommended

### gender
Suggested enum:
- `MALE`
- `FEMALE`
- `OTHER`
- `PREFER_NOT_TO_SAY`

### date_of_birth
- optional at initial signup
- cannot be future date
- optionally enforce minimum age for therapist, e.g. 18+

### profile_photo_url
- optional
- validate allowed host/storage domain if needed

---

## 9.2 Patient profile validations

### emergency_contact_name
- optional but recommended
- length: 2 to 120

### emergency_contact_phone_e164
- optional but recommended
- valid E.164 format

### address_line1
- required before booking readiness
- length: 3 to 255

### address_line2
- optional
- length: 0 to 255

### landmark
- optional
- length: 0 to 255

### city / state
- required before booking readiness
- length: 2 to 100

### postal_code
- required before booking readiness
- India PIN validation if India-only deployment

### latitude / longitude
- optional initially
- highly recommended for matching engine
- required before automated matching is enabled

### preferred_therapist_gender
Suggested enum:
- `MALE`
- `FEMALE`
- `ANY`

### allow_male_therapist
- boolean
- useful especially for female patient flow per business rules

### medical_notes
- optional
- max length: 1000
- should avoid deep clinical history if separate records module is planned

---

## 9.3 Therapist profile validations

### registration_number
- required before submit
- unique if regulator/business requires uniqueness
- max length: 100

### years_of_experience
- integer
- range: 0 to 60

### qualification_level
Suggested enum:
- `BPT`
- `MPT`
- `PHD`
- `OTHER`

### specializations
Suggested values:
- `ORTHO`
- `NEURO`
- `PEDIATRIC`
- `GERIATRIC`
- `SPORTS`
- `POST_SURGERY`
- `GENERAL`
- `OTHER`

### languages_spoken
Store as array/JSONB or separate table.
Suggested short code set:
- `EN`
- `HI`
- `BN`
- `AS`
- etc.

### bio
- optional
- 0 to 1000 chars

### default_service_radius_km
- required before approval
- numeric(5,2)
- recommended range: 1 to 50

### service areas
- at least one before submit
- geolocation preferred
- radius per area should also be validated

### availability templates
- at least one before submit
- no overlaps for same day
- each slot must have start < end

### documents
Required document types can be business-configurable, for example:
- `REGISTRATION_CERTIFICATE`
- `DEGREE_CERTIFICATE`
- `GOVT_ID`
- `PROFILE_PHOTO`

---

## 10. DB Schema Design

---

## 10.1 Table: `users`

### Purpose
Shared identity + lifecycle fields for all users.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| phone_e164 | varchar(20) | no | UK | canonical mobile number |
| email | varchar(255) | yes | UK | unique when present |
| full_name | varchar(120) | yes |  | shared display/legal name |
| gender | varchar(32) | yes |  | enum-like value |
| date_of_birth | date | yes |  |  |
| profile_photo_url | text | yes |  | CDN/object storage URL |
| status | varchar(32) | no | IDX | ACTIVE/BLOCKED/DELETED |
| is_profile_completed | boolean | no |  | default false |
| profile_completion_percent | integer | no |  | default 0 |
| last_login_at | timestamptz | yes |  | useful operationally |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |
| deleted_at | timestamptz | yes |  | soft delete marker |

### Constraints
- primary key on `id`
- unique on `phone_e164`
- partial unique on `email` where email is not null
- check `profile_completion_percent between 0 and 100`

---

## 10.2 Table: `patient_profiles`

### Purpose
Stores patient-specific profile data.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| user_id | uuid | no | FK, UK | references users(id) |
| emergency_contact_name | varchar(120) | yes |  |  |
| emergency_contact_phone_e164 | varchar(20) | yes |  |  |
| address_line1 | varchar(255) | yes |  |  |
| address_line2 | varchar(255) | yes |  |  |
| landmark | varchar(255) | yes |  |  |
| city | varchar(100) | yes | IDX |  |
| state | varchar(100) | yes | IDX |  |
| postal_code | varchar(20) | yes | IDX |  |
| latitude | numeric(9,6) | yes |  |  |
| longitude | numeric(9,6) | yes |  |  |
| preferred_therapist_gender | varchar(32) | yes |  | MALE/FEMALE/ANY |
| allow_male_therapist | boolean | no |  | default true/false per business choice |
| medical_notes | text | yes |  | short operational notes |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |

### Constraints
- unique on `user_id`
- foreign key `user_id references users(id) on delete cascade`

---

## 10.3 Table: `therapist_profiles`

### Purpose
Stores therapist-specific business and onboarding fields.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| user_id | uuid | no | FK, UK | references users(id) |
| registration_number | varchar(100) | yes | UK/IDX | license or registration number |
| years_of_experience | integer | yes |  |  |
| qualification_level | varchar(32) | yes | IDX | BPT/MPT/PHD/OTHER |
| specializations | jsonb | yes |  | array of specialization codes |
| bio | text | yes |  |  |
| languages_spoken | jsonb | yes |  | array of language codes |
| consultation_mode | varchar(32) | no |  | default HOME_VISIT |
| default_service_radius_km | numeric(5,2) | yes |  |  |
| approval_status | varchar(32) | no | IDX | DRAFT/PENDING_REVIEW/APPROVED/... |
| is_verified | boolean | no | IDX | default false |
| is_visible_for_matching | boolean | no | IDX | default false |
| is_accepting_new_patients | boolean | no | IDX | default false |
| approved_at | timestamptz | yes |  |  |
| approved_by | uuid | yes | FK | admin user id |
| rejection_reason | text | yes |  | latest rejection reason |
| suspended_reason | text | yes |  | latest suspension reason |
| internal_notes | text | yes |  | admin-only notes |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |

### Constraints
- unique on `user_id`
- optional unique on `registration_number` if required by business
- foreign key `approved_by references users(id)`

---

## 10.4 Table: `therapist_service_areas`

### Purpose
Stores one or more therapist operating zones for home visits.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| therapist_profile_id | uuid | no | FK, IDX | references therapist_profiles(id) |
| city | varchar(100) | no | IDX |  |
| locality | varchar(100) | yes | IDX |  |
| postal_code | varchar(20) | yes | IDX |  |
| address_label | varchar(120) | yes |  | e.g. "Primary base area" |
| latitude | numeric(9,6) | yes |  |  |
| longitude | numeric(9,6) | yes |  |  |
| radius_km | numeric(5,2) | no |  |  |
| is_primary | boolean | no | IDX | default false |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |

### Constraints
- foreign key `therapist_profile_id references therapist_profiles(id) on delete cascade`

---

## 10.5 Table: `therapist_availability_templates`

### Purpose
Stores recurring weekly availability.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| therapist_profile_id | uuid | no | FK, IDX | references therapist_profiles(id) |
| day_of_week | smallint | no | IDX | choose fixed convention |
| start_time | time | no |  |  |
| end_time | time | no |  |  |
| is_active | boolean | no | IDX | default true |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |

### Constraints
- foreign key `therapist_profile_id references therapist_profiles(id) on delete cascade`
- check `day_of_week` in valid range
- check `start_time < end_time`

---

## 10.6 Table: `therapist_documents`

### Purpose
Stores uploaded therapist KYC/compliance/profile documents.

### Columns

| Column | Type | Null | Key | Notes |
|---|---|---:|---|---|
| id | uuid | no | PK | primary key |
| therapist_profile_id | uuid | no | FK, IDX | references therapist_profiles(id) |
| document_type | varchar(64) | no | IDX | REGISTRATION_CERTIFICATE, etc. |
| file_url | text | no |  | object storage path |
| mime_type | varchar(100) | yes |  |  |
| file_size_bytes | bigint | yes |  |  |
| verification_status | varchar(32) | no | IDX | PENDING/VERIFIED/REJECTED |
| verified_at | timestamptz | yes |  |  |
| verified_by | uuid | yes | FK | admin user id |
| rejection_reason | text | yes |  |  |
| is_active | boolean | no | IDX | default true |
| created_at | timestamptz | no |  | default now() |
| updated_at | timestamptz | no |  | default now() |

### Constraints
- foreign key `therapist_profile_id references therapist_profiles(id) on delete cascade`
- foreign key `verified_by references users(id)`

---

## 11. Recommended Indexes

### `users`
- unique index on `phone_e164`
- unique index on `lower(email)` where email is not null
- index on `status`
- index on `created_at`

### `patient_profiles`
- unique index on `user_id`
- index on `(city, state)`
- index on `postal_code`

### `therapist_profiles`
- unique index on `user_id`
- unique index on `registration_number` if needed
- index on `approval_status`
- index on `(is_verified, is_visible_for_matching, is_accepting_new_patients)`
- index on `qualification_level`

### `therapist_service_areas`
- index on `therapist_profile_id`
- index on `(city, locality)`
- index on `postal_code`
- optional geo index in future if PostGIS is adopted

### `therapist_availability_templates`
- index on `(therapist_profile_id, day_of_week, is_active)`

### `therapist_documents`
- index on `(therapist_profile_id, document_type, is_active)`
- index on `verification_status`

---

## 12. Profile Completion Rules

---

## 12.1 Shared profile completion for all users

Suggested required shared fields:
- full_name
- gender
- date_of_birth

For some systems email may remain optional.

---

## 12.2 Patient profile completion

Suggested minimum fields before patient can create a booking request:

- full_name
- gender
- date_of_birth
- address_line1
- city
- state
- postal_code
- latitude
- longitude

Recommended additional but optional:
- emergency_contact_name
- emergency_contact_phone_e164

---

## 12.3 Therapist profile completion

Suggested minimum fields before therapist can submit for review:

- full_name
- gender
- date_of_birth
- registration_number
- qualification_level
- years_of_experience
- at least one specialization
- at least one language
- at least one service area
- at least one availability template
- required documents uploaded

Suggested minimum fields before therapist can be activated for matching:

- approval_status = APPROVED
- is_verified = true
- is_visible_for_matching = true
- is_accepting_new_patients = true
- separate commission balance and operational rules satisfied in other modules

---

## 13. Suggested Response Shape for Unified Profile Screen

Useful for mobile app onboarding.

### GET `/v1/profile/me`

Optional aggregator endpoint if frontend wants one request instead of two.

```json
{
  "user": {
    "user_id": "uuid",
    "role": "THERAPIST",
    "full_name": "Amina Das",
    "phone_e164": "+919999999999",
    "email": "amina@example.com",
    "gender": "FEMALE",
    "date_of_birth": "1995-01-10",
    "status": "ACTIVE",
    "is_profile_completed": false,
    "profile_completion_percent": 75
  },
  "profile": {
    "approval_status": "DRAFT",
    "qualification_level": "BPT",
    "years_of_experience": 3
  },
  "missing_fields": [
    "registration_number",
    "service_areas",
    "required_documents"
  ]
}
```

This endpoint is optional but very useful for mobile onboarding UX.

---

## 14. Business Rules to Freeze Early

1. Can one user be both patient and therapist?
   - recommended answer for MVP: **no**, keep one primary role per account unless later expansion is needed

2. Can therapists edit approved profile fields after approval?
   - recommended:
     - basic fields editable
     - compliance-sensitive fields may trigger re-review

3. Can admin edit patient address directly?
   - yes, but only for support correction and audit if needed

4. Is geolocation mandatory?
   - for automated matching: effectively yes
   - for very early manual ops: can be optional initially, but should become mandatory before scale

5. Are therapist bank details part of this module?
   - only if settlements start early
   - otherwise defer to payout module

---

## 15. Error Handling

Use standard error structure.

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request payload",
    "details": [
      {
        "field": "postal_code",
        "message": "postal_code must be a valid 6 digit PIN"
      }
    ]
  }
}
```

Suggested error codes:
- `UNAUTHORIZED`
- `FORBIDDEN`
- `NOT_FOUND`
- `VALIDATION_ERROR`
- `CONFLICT`
- `PROFILE_NOT_COMPLETED`
- `THERAPIST_PROFILE_NOT_SUBMITTABLE`
- `THERAPIST_PROFILE_NOT_APPROVED`

---

## 16. Audit and Security Notes

### Audit recommendations
Track who changed operationally sensitive fields:
- therapist approval status
- visibility flags
- suspension reason
- document verification status

This can be done with:
- generic audit table
- or event/outbox logging
- or structured application logs initially

### Security recommendations
- do not expose admin-only notes to therapist
- do not expose internal approval reasons unless intentionally designed
- do not allow arbitrary overwrites of `status`, `approval_status`, `is_verified` from public endpoints
- sanitize/validate profile photo and document URLs
- soft-delete instead of hard-delete for user records

---

## 17. Go Backend Implementation Notes

### Suggested package structure
```text
internal/
  user/
    handler/
    service/
    repository/
    model/
    validator/
  patientprofile/
    handler/
    service/
    repository/
    model/
    validator/
  therapistprofile/
    handler/
    service/
    repository/
    model/
    validator/
```

### Service responsibilities

#### User service
- get shared profile
- update shared profile
- recalculate profile completion

#### Patient profile service
- upsert patient profile
- validate booking readiness

#### Therapist profile service
- upsert therapist profile
- replace/update service areas
- replace/update availability templates
- submit for review
- list/upload/remove documents
- validate review readiness

### Repository notes
- use transactions when updating:
  - therapist profile
  - service areas
  - availability templates
- soft-delete/replace child rows carefully
- ensure `updated_at` is refreshed consistently

### Validation layer
Keep transport validation and business validation separate:
- request schema validation in handler/DTO layer
- submit-readiness validation in service layer

---

## 18. Recommended Create/Update Strategy

### For child collections like service areas and availability
Recommended first version:
- client sends full latest list
- backend transactionally:
  - updates parent profile
  - deletes existing child rows
  - inserts new child rows

This is simpler and intern-friendly.

Later, if needed:
- support fine-grained add/edit/delete APIs

---

## 19. Minimal SQL-Oriented Enum Suggestions

Store as varchar in DB, validate in application layer.

### user status
- `ACTIVE`
- `BLOCKED`
- `DELETED`

### therapist approval status
- `DRAFT`
- `PENDING_REVIEW`
- `APPROVED`
- `REJECTED`
- `SUSPENDED`

### document verification status
- `PENDING`
- `VERIFIED`
- `REJECTED`

### qualification level
- `BPT`
- `MPT`
- `PHD`
- `OTHER`

### preferred therapist gender
- `MALE`
- `FEMALE`
- `ANY`

---

## 20. Recommended Intern Implementation Order

### Phase 1
- create `users`, `patient_profiles`, `therapist_profiles`
- create `GET /v1/me`
- create `PATCH /v1/me`
- create `GET/PATCH /v1/patient-profile/me`
- create `GET/PATCH /v1/therapist-profile/me`

### Phase 2
- add `therapist_service_areas`
- add `therapist_availability_templates`
- add therapist submit flow

### Phase 3
- add `therapist_documents`
- add admin review/approve/reject/suspend endpoints

### Phase 4
- add unified `GET /v1/profile/me`
- add audit logging
- add richer validations and completion rules

---

## 21. Final Recommendations

1. keep `users` shared and stable
2. isolate patient and therapist details into separate tables
3. allow draft saves, but enforce strict validation on submit/approval
4. treat therapist approval and visibility as separate concepts
5. include location fields early because future matching depends on them
6. keep public editable fields separate from admin-controlled fields
7. make profile completion explicit so frontend onboarding becomes simple

---

## 22. Final Table List

This module should start with the following tables:

1. `users`
2. `patient_profiles`
3. `therapist_profiles`
4. `therapist_service_areas`
5. `therapist_availability_templates`
6. `therapist_documents`

---

## 23. Final API List

### Shared
- `GET /v1/me`
- `PATCH /v1/me`
- `GET /v1/profile/me` *(optional aggregator)*

### Patient
- `GET /v1/patient-profile/me`
- `PATCH /v1/patient-profile/me`

### Therapist
- `GET /v1/therapist-profile/me`
- `PATCH /v1/therapist-profile/me`
- `POST /v1/therapist-profile/me/submit`
- `GET /v1/therapist-profile/me/documents`
- `POST /v1/therapist-profile/me/documents`
- `DELETE /v1/therapist-profile/me/documents/{documentId}`

### Admin
- `GET /v1/admin/users/{userId}`
- `PATCH /v1/admin/users/{userId}`
- `GET /v1/admin/patient-profiles/{userId}`
- `GET /v1/admin/therapist-profiles/{userId}`
- `PATCH /v1/admin/therapist-profiles/{userId}`
- `POST /v1/admin/therapist-profiles/{userId}/approve`
- `POST /v1/admin/therapist-profiles/{userId}/reject`
- `POST /v1/admin/therapist-profiles/{userId}/suspend`

---

## 24. What This Module Does Not Include

Out of scope for this document:

- OTP provider integration
- JWT and refresh token internals
- role-permission schema design
- booking flow design
- therapist commission balance design
- payment settlements
- medical prescription/clinical records
- session lifecycle and treatment plan flows

These should remain in their own module documents.

---

## 25. Handover Note for Interns

When implementing this module:

- first freeze the DB schema
- then freeze request/response DTOs
- keep enum values consistent across backend and app
- implement update flows with safe validation
- do not expose admin-only fields in patient/therapist self endpoints
- keep profile completion logic centralized in service layer

This module will become a dependency for:
- booking request creation
- therapist onboarding
- admin review workflows
- matching engine
- operational dashboards

---
