# Step 3D.1 - Therapist Onboarding Module LLD + APIs

## 1. Module Purpose

The **Therapist Onboarding Module** manages the complete journey of a therapist from first OTP login to becoming eligible for booking requests.

A therapist should **not receive booking requests immediately after login**.

They must first:

1. Complete profile.
2. Add supported therapy types.
3. Upload required documents.
4. Add availability windows.
5. Submit onboarding for admin review.
6. Get approved by admin.
7. Maintain booking eligibility conditions like active status and sufficient commission balance.

---

# 2. Scope

## In Scope

This module handles:

- Therapist profile creation/update.
- Therapist therapy type selection.
- Therapist document upload mapping.
- Therapist availability validation for onboarding.
- Submit onboarding for review.
- Admin review of therapist profile/documents.
- Admin approve/reject/resubmission request.
- Therapist onboarding status lifecycle.
- Therapist operational status changes.
- Audit logs for sensitive actions.
- Notifications for therapist/admin onboarding events.

## Out of Scope

This module does **not** handle:

- OTP login/authentication.
- Actual file upload storage.
- Booking/matching logic.
- Commission balance recharge.
- Session execution.
- Payment gateway.
- Treatment plan/session management.

It can **read** balance and availability, but it should not own those flows.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Therapist | Completes profile, uploads documents, adds availability, submits for review. |
| Admin | Reviews therapist profile and documents, approves/rejects/resubmission. |
| Super Admin | Can suspend/reactivate therapist and perform sensitive operational actions. |
| System | Updates onboarding status, sends notifications, creates audit logs, initializes balance/profile defaults after approval. |

---

# 4. Tables Used

## Owned by Therapist Onboarding Module

```text
therapist_profiles
therapist_therapy_types
therapist_documents
therapist_onboarding_reviews
therapist_status_history
```

## Used from Foundation / Other Modules

```text
users
uploaded_files
file_attachments
audit_logs
notifications
therapist_availability_windows
therapist_commission_balances
therapist_commission_profile_history
commission_profiles
```

---

# 5. Therapist Onboarding Status Lifecycle

## Statuses

```text
profile_incomplete
pending_review
approved
rejected
pending_re_review
```

## Status Meaning

| Status | Meaning |
|---|---|
| `profile_incomplete` | Therapist has logged in but required onboarding data is incomplete. |
| `pending_review` | Therapist has submitted profile/documents and is waiting for admin review. |
| `approved` | Admin approved the therapist for platform participation. |
| `rejected` | Admin rejected onboarding with reason. Therapist can resubmit. |
| `pending_re_review` | Therapist changed critical details after approval and needs review again. |

## Lifecycle

```text
profile_incomplete
    ↓ submit
pending_review
    ↓ approve
approved

pending_review
    ↓ reject
rejected
    ↓ update + resubmit
pending_review

approved
    ↓ critical profile/document update
pending_re_review
    ↓ approve
approved
```

---

# 6. Therapist Operational Status

## Statuses

```text
active
inactive
suspended
```

## Recommended Meaning

| Status | Meaning |
|---|---|
| `active` | Therapist is operationally allowed by admin/super admin. |
| `inactive` | Temporarily deactivated, usually by admin or system. |
| `suspended` | Serious block by Super Admin. Therapist cannot receive new bookings. |

## Important Recommendation

For cleaner implementation, keep **commission balance eligibility separate** from `operational_status`.

So booking eligibility should be calculated like this:

```text
onboarding_status = approved
AND operational_status = active
AND balance >= minimum_active_balance_threshold
AND availability exists
AND supported therapy type matches
AND therapist is not suspended
```

This avoids confusion where low balance overwrites admin-controlled active/inactive status.

In UI, you can still show:

```text
Approved but low balance
```

without changing onboarding approval status.

---

# 7. Required Therapist Profile Fields

## Mandatory

```text
full_name
mobile number from users table
gender
date_of_birth
profile_photo
qualification
years_of_experience
therapy types/specializations handled
current address
base service location
base latitude/longitude
available working days and time windows
preferred service radius
```

## Optional

```text
email
languages_known
short bio
previous work experience details
registration_number
```

---

# 8. Required Documents

## Mandatory Documents

```text
government_id
qualification_certificate
professional_registration_certificate, if applicable
profile_photo
```

## Optional Documents

```text
experience_certificate
specialization_certificate
other
```

For MVP, admin approves/rejects the **therapist profile as a whole**, not each document separately.

---

# 9. Critical vs Non-Critical Updates

## Non-Critical Updates

These can be updated without re-review:

```text
bio
languages_known
availability windows
service radius
profile photo, if business allows
```

## Critical Updates

These should trigger `pending_re_review`:

```text
qualification
therapy types/specializations
documents
government ID
registration number
base service location
```

Recommended MVP rule:

```text
If approved therapist updates critical information:
- update profile/document data
- set onboarding_status = pending_re_review
- block new booking eligibility
- existing treatment plans can continue unless admin/super admin suspends therapist
```

---

# 10. Business Rules

## 10.1 Therapist Cannot Receive Requests Until Approved

A therapist is booking-eligible only if:

```text
profile complete
documents submitted
onboarding_status = approved
operational_status = active
availability added
commission balance above threshold
not suspended
supports requested therapy type
matches booking filters
```

---

## 10.2 Therapist Can Recharge Only After Approval

Recharge module should allow recharge only when:

```text
therapist_profiles.onboarding_status = approved
```

---

## 10.3 Rejected Therapist Can Resubmit

If admin rejects onboarding:

```text
onboarding_status = rejected
rejection_reason is stored
therapist can edit profile/documents
therapist can submit again
```

---

## 10.4 Admin Must Give Reason for Rejection

Mandatory reason required for:

```text
reject onboarding
request resubmission
suspend therapist
reactivate therapist
deactivate therapist
critical review rejection
```

---

## 10.5 Approval Initializes Finance Defaults

When therapist is approved:

```text
create therapist_commission_balances row if not exists
assign default commission profile = regular
allow therapist recharge
send approval notification
create audit log
```

---

# 11. Core Flows

## 11.1 Therapist First Login Flow

Auth module handles OTP login.

After login, therapist app calls:

```http
GET /api/v1/therapist/onboarding/status
```

Possible response:

```json
{
  "success": true,
  "data": {
    "onboarding_status": "profile_incomplete",
    "next_step": "complete_profile"
  }
}
```

---

## 11.2 Therapist Completes Profile

Therapist submits profile details.

System updates:

```text
therapist_profiles
therapist_therapy_types
```

If required fields are still missing:

```text
onboarding_status = profile_incomplete
is_profile_complete = false
```

If profile is complete but documents/availability missing, still keep:

```text
onboarding_status = profile_incomplete
```

---

## 11.3 Therapist Uploads Documents

File upload itself is handled by File/Media module.

This module stores document mapping in:

```text
therapist_documents
file_attachments
```

---

## 11.4 Therapist Adds Availability

Availability module owns:

```text
therapist_availability_windows
```

But onboarding submit validates that at least one active availability window exists.

---

## 11.5 Submit for Review

Therapist can submit only if:

```text
mandatory profile fields complete
at least one therapy type selected
mandatory documents uploaded
at least one active availability window exists
```

System updates:

```text
therapist_profiles.onboarding_status = pending_review
therapist_onboarding_reviews.status = pending
notifications to admin dashboard
```

---

## 11.6 Admin Approves Therapist

Admin reviews details and approves.

Transaction:

```text
1. Lock therapist_profiles row
2. Update onboarding_status = approved
3. Update approved_at, approved_by_user_id
4. Clear latest rejection reason
5. Update onboarding review status = approved
6. Create therapist_commission_balances row if not exists
7. Assign default commission profile if not exists
8. Insert therapist_status_history if operational status changes
9. Insert audit_logs
10. Create therapist notification
```

---

## 11.7 Admin Rejects Therapist

Transaction:

```text
1. Lock therapist_profiles row
2. Update onboarding_status = rejected
3. Set rejected_at and rejection_reason
4. Update onboarding review status = rejected
5. Insert audit_logs
6. Create therapist notification with reason
```

---

## 11.8 Admin Requests Resubmission

Use this when profile is not fully rejected, but admin wants corrections.

Transaction:

```text
1. Update onboarding review status = resubmission_requested
2. Update therapist profile status = rejected or profile_incomplete
3. Store review note/reason
4. Insert audit_logs
5. Notify therapist
```

Recommended MVP status after resubmission request:

```text
rejected
```

Because it keeps the lifecycle simple.

---

# 12. APIs - Therapist Side

Base path:

```text
/api/v1/therapist
```

All therapist APIs require:

```text
Authenticated therapist user
Role: therapist
```

---

## 12.1 Get Onboarding Status

```http
GET /api/v1/therapist/onboarding/status
```

### Purpose

Returns current onboarding state and next required action.

### Response

```json
{
  "success": true,
  "data": {
    "onboarding_status": "profile_incomplete",
    "operational_status": "inactive",
    "is_profile_complete": false,
    "has_required_documents": false,
    "has_availability": false,
    "has_therapy_types": false,
    "can_submit_for_review": false,
    "next_step": "complete_profile"
  }
}
```

### Possible `next_step`

```text
complete_profile
upload_documents
add_availability
submit_for_review
wait_for_admin_review
approved
rejected_update_and_resubmit
pending_re_review
```

---

## 12.2 Get My Therapist Profile

```http
GET /api/v1/therapist/profile
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "therapist-profile-id",
    "full_name": "Rahul Sharma",
    "gender": "male",
    "date_of_birth": "1995-04-20",
    "email": "rahul@example.com",
    "qualification": "bpt",
    "years_of_experience": 4,
    "registration_number": "REG12345",
    "languages_known": ["English", "Hindi"],
    "bio": "Physiotherapist with 4 years experience",
    "base_location_address": "Bengaluru, Karnataka",
    "base_latitude": 12.9716,
    "base_longitude": 77.5946,
    "preferred_service_radius_km": 7,
    "onboarding_status": "profile_incomplete",
    "operational_status": "inactive"
  }
}
```

---

## 12.3 Create/Update Therapist Profile

```http
PUT /api/v1/therapist/profile
```

### Request

```json
{
  "full_name": "Rahul Sharma",
  "gender": "male",
  "date_of_birth": "1995-04-20",
  "email": "rahul@example.com",
  "qualification": "bpt",
  "years_of_experience": 4,
  "registration_number": "REG12345",
  "languages_known": ["English", "Hindi"],
  "bio": "Physiotherapist with 4 years experience",
  "current_address_line1": "House 12, ABC Road",
  "current_address_line2": "Near XYZ Landmark",
  "city": "Bengaluru",
  "state": "Karnataka",
  "pincode": "560001",
  "base_location_address": "Bengaluru, Karnataka",
  "base_latitude": 12.9716,
  "base_longitude": 77.5946,
  "preferred_service_radius_km": 7
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "uuid",
    "onboarding_status": "profile_incomplete",
    "is_profile_complete": true,
    "next_step": "select_therapy_types"
  }
}
```

### Validation

```text
full_name required
gender required
date_of_birth required
qualification required
years_of_experience >= 0
base_latitude/base_longitude required
preferred_service_radius_km > 0
```

### Special Rule

If therapist is already approved and updates critical fields:

```text
onboarding_status = pending_re_review
```

---

## 12.4 Update Supported Therapy Types

```http
PUT /api/v1/therapist/therapy-types
```

### Request

```json
{
  "therapy_type_codes": ["bpt", "pediatric"]
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapy_type_codes": ["bpt", "pediatric"],
    "next_step": "upload_documents"
  }
}
```

### Validation

```text
At least one therapy type is required.
Each therapy type must exist and be active in therapy_types.
```

### Critical Update Rule

If approved therapist changes therapy types:

```text
onboarding_status = pending_re_review
```

---

## 12.5 Add Therapist Document

```http
POST /api/v1/therapist/documents
```

### Request

```json
{
  "uploaded_file_id": "uuid",
  "document_type": "qualification_certificate",
  "document_number": "CERT12345",
  "issuing_authority": "ABC University",
  "issued_date": "2018-06-01",
  "expiry_date": null
}
```

### Response

```json
{
  "success": true,
  "data": {
    "document_id": "uuid",
    "document_type": "qualification_certificate",
    "status": "submitted"
  }
}
```

### Validation

```text
uploaded_file_id must exist
document_type must be allowed
therapist must own or be allowed to use the uploaded file
```

### Allowed Document Types

```text
government_id
qualification_certificate
professional_registration_certificate
profile_photo
experience_certificate
specialization_certificate
other
```

---

## 12.6 Get My Documents

```http
GET /api/v1/therapist/documents
```

### Response

```json
{
  "success": true,
  "data": {
    "documents": [
      {
        "id": "uuid",
        "document_type": "government_id",
        "file_id": "uuid",
        "status": "submitted",
        "uploaded_at": "2026-05-29T10:00:00Z"
      }
    ],
    "required_documents_status": {
      "government_id": true,
      "qualification_certificate": true,
      "professional_registration_certificate": false,
      "profile_photo": true
    }
  }
}
```

---

## 12.7 Remove/Replace Document

For MVP, prefer **replace** over delete.

```http
PATCH /api/v1/therapist/documents/{document_id}/replace
```

### Request

```json
{
  "new_uploaded_file_id": "uuid"
}
```

### Behavior

```text
old document status = replaced
new therapist_documents row created
```

If approved therapist replaces critical document:

```text
onboarding_status = pending_re_review
```

---

## 12.8 Get Availability Windows

```http
GET /api/v1/therapist/availability
```

### Response

```json
{
  "success": true,
  "data": {
    "availability_windows": [
      {
        "id": "uuid",
        "day_of_week": 1,
        "start_time": "09:00:00",
        "end_time": "13:00:00",
        "is_active": true
      }
    ]
  }
}
```

---

## 12.9 Replace Availability Windows

```http
PUT /api/v1/therapist/availability
```

### Request

```json
{
  "availability_windows": [
    {
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "13:00:00"
    },
    {
      "day_of_week": 1,
      "start_time": "16:00:00",
      "end_time": "20:00:00"
    }
  ]
}
```

### Response

```json
{
  "success": true,
  "data": {
    "availability_count": 2,
    "next_step": "submit_for_review"
  }
}
```

### Validation

```text
day_of_week must be 0 to 6
start_time < end_time
windows must not overlap for same day
at least one window required for onboarding submission
```

---

## 12.10 Submit Onboarding for Review

```http
POST /api/v1/therapist/onboarding/submit
```

### Request

```json
{
  "submission_note": "Please review my profile."
}
```

### Validation Before Submit

System checks:

```text
profile required fields completed
at least one therapy type selected
mandatory documents uploaded
at least one availability window active
current status in profile_incomplete/rejected/pending_re_review
```

### Response

```json
{
  "success": true,
  "data": {
    "onboarding_status": "pending_review",
    "submitted_at": "2026-05-29T10:00:00Z",
    "message": "Your profile has been submitted for admin review."
  }
}
```

### Transaction

```text
Update therapist_profiles.onboarding_status = pending_review
Insert therapist_onboarding_reviews
Create admin dashboard notification
Create therapist notification
```

---

# 13. APIs - Admin Side

Base path:

```text
/api/v1/admin
```

Admin APIs require:

```text
Authenticated admin/super_admin
```

---

## 13.1 List Therapists for Review

```http
GET /api/v1/admin/therapists?onboarding_status=pending_review&page=1&page_size=20
```

### Query Params

| Param | Example |
|---|---|
| `onboarding_status` | `pending_review` |
| `operational_status` | `active` |
| `therapy_type_code` | `bpt` |
| `search` | name/phone |
| `page` | 1 |
| `page_size` | 20 |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "therapist_profile_id": "uuid",
        "full_name": "Rahul Sharma",
        "phone_e164": "+919999999999",
        "qualification": "bpt",
        "years_of_experience": 4,
        "onboarding_status": "pending_review",
        "operational_status": "inactive",
        "submitted_at": "2026-05-29T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 100
    }
  }
}
```

---

## 13.2 Get Therapist Review Details

```http
GET /api/v1/admin/therapists/{therapist_profile_id}
```

### Response Includes

```text
profile details
user phone/email
therapy types
documents
availability
onboarding review history
status history
commission profile summary
current balance summary
```

### Response

```json
{
  "success": true,
  "data": {
    "profile": {
      "id": "uuid",
      "full_name": "Rahul Sharma",
      "gender": "male",
      "qualification": "bpt",
      "years_of_experience": 4,
      "onboarding_status": "pending_review",
      "operational_status": "inactive"
    },
    "therapy_types": ["bpt", "pediatric"],
    "documents": [
      {
        "id": "uuid",
        "document_type": "government_id",
        "file_id": "uuid",
        "status": "submitted"
      }
    ],
    "availability_windows": [
      {
        "day_of_week": 1,
        "start_time": "09:00:00",
        "end_time": "13:00:00"
      }
    ],
    "review_history": []
  }
}
```

---

## 13.3 Approve Therapist

```http
POST /api/v1/admin/therapists/{therapist_profile_id}/approve
```

### Request

```json
{
  "review_note": "Profile and documents verified."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "uuid",
    "onboarding_status": "approved",
    "operational_status": "active",
    "approved_at": "2026-05-29T10:00:00Z"
  }
}
```

### Validation

```text
Current onboarding_status must be pending_review or pending_re_review
Required profile data must be complete
Required documents must exist
At least one availability window must exist
At least one therapy type must exist
```

### Transaction

```text
Lock therapist_profiles
Update onboarding_status = approved
Set approved_at and approved_by_user_id
Update latest onboarding review = approved
Create therapist_commission_balances if not exists
Assign default commission profile if not exists
Set operational_status = active unless previously suspended
Insert therapist_status_history if changed
Insert audit_logs
Create notification to therapist
```

### Important Note

Even after approval, therapist may still not receive booking requests until commission balance is above threshold.

---

## 13.4 Reject Therapist

```http
POST /api/v1/admin/therapists/{therapist_profile_id}/reject
```

### Request

```json
{
  "rejection_reason": "Qualification certificate is unclear. Please upload a clearer copy."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "uuid",
    "onboarding_status": "rejected",
    "rejected_at": "2026-05-29T10:00:00Z"
  }
}
```

### Validation

```text
rejection_reason is mandatory
current onboarding_status must be pending_review or pending_re_review
```

### Transaction

```text
Lock therapist_profiles
Update onboarding_status = rejected
Set rejected_at and rejection_reason
Update onboarding review = rejected
Insert audit_logs
Create notification to therapist
```

---

## 13.5 Request Resubmission

```http
POST /api/v1/admin/therapists/{therapist_profile_id}/request-resubmission
```

### Request

```json
{
  "reason": "Please add professional registration certificate or mark it as not applicable."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "uuid",
    "onboarding_status": "rejected",
    "message": "Resubmission requested from therapist."
  }
}
```

For MVP, this can internally use `rejected` status with a clear reason.

---

## 13.6 Update Therapist Operational Status

```http
PATCH /api/v1/admin/therapists/{therapist_profile_id}/operational-status
```

### Request

```json
{
  "status": "inactive",
  "reason": "Temporarily deactivated due to repeated missed sessions."
}
```

### Allowed Status Change by Role

| Action | Admin | Super Admin |
|---|---:|---:|
| Set `inactive` | Yes | Yes |
| Set `active` from inactive | Yes | Yes |
| Set `suspended` | No | Yes |
| Reactivate from `suspended` | No | Yes |

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "uuid",
    "old_status": "active",
    "new_status": "inactive"
  }
}
```

### Transaction

```text
Update therapist_profiles.operational_status
Insert therapist_status_history
Insert audit_logs
Create notification to therapist
```

---

## 13.7 Get Therapist Review History

```http
GET /api/v1/admin/therapists/{therapist_profile_id}/reviews
```

### Response

```json
{
  "success": true,
  "data": {
    "reviews": [
      {
        "id": "uuid",
        "review_type": "initial_review",
        "status": "rejected",
        "submitted_at": "2026-05-28T10:00:00Z",
        "reviewed_at": "2026-05-29T10:00:00Z",
        "review_note": "Document unclear",
        "rejection_reason": "Please upload clearer certificate"
      }
    ]
  }
}
```

---

## 13.8 Get Therapist Status History

```http
GET /api/v1/admin/therapists/{therapist_profile_id}/status-history
```

### Response

```json
{
  "success": true,
  "data": {
    "history": [
      {
        "old_status": "active",
        "new_status": "inactive",
        "reason": "Repeated missed sessions",
        "change_source": "admin",
        "created_at": "2026-05-29T10:00:00Z"
      }
    ]
  }
}
```

---

# 14. Error Codes

Recommended module-level error codes:

| Code | Meaning |
|---|---|
| `THERAPIST_PROFILE_NOT_FOUND` | Therapist profile does not exist. |
| `ONBOARDING_ALREADY_SUBMITTED` | Profile already submitted and awaiting review. |
| `PROFILE_INCOMPLETE` | Required profile fields missing. |
| `THERAPY_TYPES_REQUIRED` | At least one therapy type required. |
| `REQUIRED_DOCUMENTS_MISSING` | Mandatory documents not uploaded. |
| `AVAILABILITY_REQUIRED` | At least one availability window required. |
| `INVALID_ONBOARDING_STATUS` | Action not allowed in current status. |
| `REJECTION_REASON_REQUIRED` | Admin rejection reason missing. |
| `UNAUTHORIZED_STATUS_CHANGE` | Admin role not allowed to perform status change. |
| `CRITICAL_UPDATE_REVIEW_REQUIRED` | Critical update moved profile to pending re-review. |
| `DOCUMENT_NOT_FOUND` | Document does not exist. |
| `INVALID_DOCUMENT_TYPE` | Document type not allowed. |

---

# 15. Notifications

## Therapist Notifications

| Event | Notification |
|---|---|
| Profile submitted | “Your profile has been submitted for review.” |
| Approved | “Your therapist profile has been approved.” |
| Rejected | “Your therapist profile was rejected. Please review the reason and resubmit.” |
| Resubmission requested | “Admin has requested changes in your onboarding details.” |
| Status changed | “Your therapist account status has changed.” |

## Admin Dashboard Notifications

| Event | Notification |
|---|---|
| New therapist submitted profile | Dashboard indicator for admin |
| Therapist resubmitted profile | Dashboard indicator |
| Critical update submitted for re-review | Dashboard indicator |

---

# 16. Audit Logs

Create audit log for:

```text
therapist onboarding approval
therapist onboarding rejection
therapist resubmission request
therapist operational status change
therapist suspension/reactivation
critical profile re-review
```

Example audit data:

```json
{
  "action_code": "therapist.approve",
  "subject_type": "therapist_profile",
  "subject_id": "uuid",
  "reason": "Profile and documents verified",
  "old_values": {
    "onboarding_status": "pending_review"
  },
  "new_values": {
    "onboarding_status": "approved"
  }
}
```

---

# 17. Important Transactions

## Submit for Review

```text
Validate completeness
Update therapist_profiles
Insert therapist_onboarding_reviews
Create admin notification
Create therapist notification
```

## Approve Therapist

```text
Lock therapist_profiles
Update onboarding status
Update review row
Create commission balance row
Assign default commission profile
Create audit log
Create notification
```

## Reject Therapist

```text
Lock therapist_profiles
Update onboarding status
Update review row
Create audit log
Create notification
```

## Operational Status Change

```text
Lock therapist_profiles
Update operational_status
Insert therapist_status_history
Insert audit_logs
Create notification
```

---

# 18. Service Layer Design

Recommended Go service structure:

```text
TherapistOnboardingService
  - GetOnboardingStatus(ctx, userID)
  - UpsertProfile(ctx, userID, req)
  - UpdateTherapyTypes(ctx, userID, req)
  - AddDocument(ctx, userID, req)
  - ReplaceDocument(ctx, userID, documentID, req)
  - SubmitForReview(ctx, userID, req)

AdminTherapistReviewService
  - ListTherapists(ctx, filters)
  - GetTherapistDetails(ctx, therapistProfileID)
  - ApproveTherapist(ctx, adminUserID, therapistProfileID, req)
  - RejectTherapist(ctx, adminUserID, therapistProfileID, req)
  - RequestResubmission(ctx, adminUserID, therapistProfileID, req)
  - UpdateOperationalStatus(ctx, adminUserID, therapistProfileID, req)
```

Repository layer:

```text
TherapistProfileRepository
TherapistDocumentRepository
TherapistReviewRepository
TherapistStatusHistoryRepository
TherapistTherapyTypeRepository
AvailabilityRepository
AuditRepository
NotificationRepository
CommissionProfileRepository
CommissionBalanceRepository
```

---

# 19. MVP Implementation Order

Recommended implementation order:

```text
1. Therapist profile create/update
2. Therapist therapy type update
3. Therapist document add/list/replace
4. Therapist availability add/list
5. Onboarding status API
6. Submit onboarding for review
7. Admin list pending therapists
8. Admin therapist detail view
9. Admin approve/reject/resubmission
10. Operational status update
11. Notifications and audit logs
```

---

# 20. Final Recommendation

For MVP, keep this module strict but simple:

```text
Therapist can log in, but cannot receive bookings until approved.
Admin approves/rejects profile as a whole, not each document separately.
Critical changes after approval trigger re-review.
Approval initializes commission balance and default commission profile.
Booking eligibility is calculated from onboarding, operational status, availability, therapy type, and balance.
```

Next recommended module:

```text
Step 3D.2 - Patient Profile & Location Module LLD + APIs
```

Because patient location is required before creating booking requests.