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

---

# 21. Test Cases for Module Sign-Off

> **Scope**: API-level black-box test cases.
> All therapist APIs require a valid therapist JWT (`Role: therapist`).
> All admin APIs require a valid admin/super_admin JWT (`Role: admin` or `super_admin`).
> `{therapist_profile_id}` and `{document_id}` refer to valid UUIDs seeded for each test group.

---

## TC-GROUP-01 — 12.1 Get Onboarding Status (`GET /api/v1/therapist/onboarding/status`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-01-01 | Happy path — newly registered therapist | Profile row exists, `onboarding_status = profile_incomplete` | `200` | `onboarding_status: "profile_incomplete"`, `can_submit_for_review: false`, `next_step: "complete_profile"` |
| TC-01-02 | Profile complete, no documents | `is_profile_complete = true`, no docs | `200` | `has_required_documents: false`, `next_step: "upload_documents"` |
| TC-01-03 | Profile complete + docs, no availability | Profile & docs done, 0 availability windows | `200` | `has_availability: false`, `next_step: "add_availability"` |
| TC-01-04 | All pre-conditions met, not submitted | Profile complete, docs, availability exist | `200` | `can_submit_for_review: true`, `next_step: "submit_for_review"` |
| TC-01-05 | Therapist already submitted | `onboarding_status = pending_review` | `200` | `next_step: "wait_for_admin_review"` |
| TC-01-06 | Therapist approved | `onboarding_status = approved`, `operational_status = active` | `200` | `onboarding_status: "approved"`, `next_step: "approved"` |
| TC-01-07 | Therapist rejected | `onboarding_status = rejected` | `200` | `next_step: "rejected_update_and_resubmit"` |
| TC-01-08 | Therapist in pending_re_review | `onboarding_status = pending_re_review` | `200` | `next_step: "pending_re_review"` |
| TC-01-09 | Unauthenticated request | No `Authorization` header | `401` | `success: false`, error present |
| TC-01-10 | Patient token used (wrong role) | Valid JWT but `role: patient` | `403` | `success: false`, forbidden error |

---

## TC-GROUP-02 — 12.2 Get My Therapist Profile (`GET /api/v1/therapist/profile`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-02-01 | Happy path — profile exists | Therapist profile row seeded | `200` | `full_name`, `gender`, `onboarding_status`, `operational_status` present |
| TC-02-02 | Profile not yet created | No `therapist_profiles` row for user | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-02-03 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-02-04 | Response contains all optional fields when set | `email`, `bio`, `languages_known` seeded | `200` | All optional fields returned with correct values |
| TC-02-05 | Approved therapist — check status fields | `onboarding_status = approved`, `operational_status = active` | `200` | Both status fields reflect correct values |

---

## TC-GROUP-03 — 12.3 Create/Update Therapist Profile (`PUT /api/v1/therapist/profile`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-03-01 | Happy path — first time profile creation | No existing profile | `200` | `therapist_profile_id` (UUID), `is_profile_complete: true`, `next_step: "select_therapy_types"` |
| TC-03-02 | Happy path — update existing profile (non-critical field) | Existing approved therapist, changes `bio` only | `200` | `onboarding_status` unchanged (still `approved`) |
| TC-03-03 | Approved therapist updates critical field (`qualification`) | `onboarding_status = approved` | `200` | `onboarding_status: "pending_re_review"`, `error_code: "CRITICAL_UPDATE_REVIEW_REQUIRED"` or flag in response |
| TC-03-04 | Missing required field `full_name` | Request body missing `full_name` | `400` | `success: false`, validation error for `full_name` |
| TC-03-05 | Missing `gender` | Request body missing `gender` | `400` | Validation error for `gender` |
| TC-03-06 | Missing `date_of_birth` | Request body missing `date_of_birth` | `400` | Validation error for `date_of_birth` |
| TC-03-07 | Missing `qualification` | Request body missing `qualification` | `400` | Validation error for `qualification` |
| TC-03-08 | `years_of_experience` is negative | `years_of_experience: -1` | `400` | Validation error (`years_of_experience >= 0`) |
| TC-03-09 | Missing `base_latitude` / `base_longitude` | Coordinates omitted | `400` | Validation error for missing coordinates |
| TC-03-10 | `preferred_service_radius_km` is zero or negative | `preferred_service_radius_km: 0` | `400` | Validation error (`> 0` required) |
| TC-03-11 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-03-12 | Therapist with `pending_review` status updates non-critical field | `onboarding_status = pending_review`, changes `bio` | `200` | Status unchanged, profile updated |
| TC-03-13 | Invalid `date_of_birth` format | `date_of_birth: "not-a-date"` | `400` | Validation error |

---

## TC-GROUP-04 — 12.4 Update Supported Therapy Types (`PUT /api/v1/therapist/therapy-types`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-04-01 | Happy path — valid therapy types | `["bpt", "pediatric"]` both active in DB | `200` | `therapy_type_codes: ["bpt", "pediatric"]`, `next_step: "upload_documents"` |
| TC-04-02 | Empty array sent | `therapy_type_codes: []` | `400` | `error_code: "THERAPY_TYPES_REQUIRED"` |
| TC-04-03 | Non-existent therapy type code | `therapy_type_codes: ["xyz_invalid"]` | `400` | Validation error — unknown therapy type |
| TC-04-04 | Inactive therapy type code | Therapy type exists but `is_active = false` | `400` | Validation error — therapy type not active |
| TC-04-05 | Approved therapist changes therapy types | `onboarding_status = approved` | `200` | `onboarding_status` changes to `pending_re_review` |
| TC-04-06 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-04-07 | Duplicate therapy type codes in request | `["bpt", "bpt"]` | `200` or `400` | Deduplication or validation error (document expected behavior) |

---

## TC-GROUP-05 — 12.5 Add Therapist Document (`POST /api/v1/therapist/documents`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-05-01 | Happy path — add `qualification_certificate` | Valid `uploaded_file_id` owned by therapist | `200` | `document_id` (UUID), `document_type: "qualification_certificate"`, `status: "submitted"` |
| TC-05-02 | Add `government_id` document | Valid file, correct type | `200` | `document_type: "government_id"`, `status: "submitted"` |
| TC-05-03 | Invalid `document_type` | `document_type: "bank_statement"` | `400` | `error_code: "INVALID_DOCUMENT_TYPE"` |
| TC-05-04 | `uploaded_file_id` does not exist | Non-existent UUID | `400` | Validation error — file not found |
| TC-05-05 | `uploaded_file_id` belongs to another therapist | File owned by different user | `403` | Forbidden — therapist does not own file |
| TC-05-06 | Missing `uploaded_file_id` | Field omitted from body | `400` | Validation error |
| TC-05-07 | Missing `document_type` | Field omitted | `400` | Validation error |
| TC-05-08 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-05-09 | Add optional document type (`other`) | Valid file, type `other` | `200` | `document_type: "other"`, `status: "submitted"` |

---

## TC-GROUP-06 — 12.6 Get My Documents (`GET /api/v1/therapist/documents`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-06-01 | Happy path — documents exist | Multiple docs uploaded | `200` | `documents` array non-empty; `required_documents_status` map present |
| TC-06-02 | No documents uploaded | Empty `therapist_documents` | `200` | `documents: []`, all `required_documents_status` values are `false` |
| TC-06-03 | Partial mandatory docs | `government_id` uploaded, others missing | `200` | `required_documents_status.government_id: true`, others `false` |
| TC-06-04 | All mandatory docs uploaded | All 3 mandatory types present | `200` | All mandatory keys in `required_documents_status` are `true` |
| TC-06-05 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-06-06 | Response contains correct `uploaded_at` timestamps | Docs with known timestamps | `200` | Timestamps match DB records |

---

## TC-GROUP-07 — 12.7 Replace Document (`PATCH /api/v1/therapist/documents/{document_id}/replace`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-07-01 | Happy path — non-approved therapist replaces document | `onboarding_status ≠ approved`, valid new file | `200` | Old document `status = replaced`; new document created |
| TC-07-02 | Approved therapist replaces critical document | `onboarding_status = approved` | `200` | `onboarding_status` changes to `pending_re_review` |
| TC-07-03 | `document_id` does not exist | Random UUID | `404` | `error_code: "DOCUMENT_NOT_FOUND"` |
| TC-07-04 | `new_uploaded_file_id` does not exist | Non-existent file UUID | `400` | Validation error |
| TC-07-05 | File belongs to another therapist | File owned by different user | `403` | Forbidden |
| TC-07-06 | Missing `new_uploaded_file_id` | Body empty | `400` | Validation error |
| TC-07-07 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-07-08 | Therapist tries to replace another therapist's document | `document_id` owned by different therapist | `403` or `404` | Not authorized |

---

## TC-GROUP-08 — 12.8 Get Availability Windows (`GET /api/v1/therapist/availability`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-08-01 | Happy path — windows exist | Multiple active windows | `200` | `availability_windows` array with `day_of_week`, `start_time`, `end_time`, `is_active` |
| TC-08-02 | No windows set | Empty availability | `200` | `availability_windows: []` |
| TC-08-03 | Mix of active and inactive windows | Both `is_active = true/false` exist | `200` | All windows returned (active and inactive) |
| TC-08-04 | Unauthenticated request | No JWT | `401` | `success: false` |

---

## TC-GROUP-09 — 12.9 Replace Availability Windows (`PUT /api/v1/therapist/availability`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-09-01 | Happy path — valid windows | 2 non-overlapping windows | `200` | `availability_count: 2`, `next_step: "submit_for_review"` |
| TC-09-02 | Empty windows array | `availability_windows: []` | `400` | `error_code: "AVAILABILITY_REQUIRED"` |
| TC-09-03 | `day_of_week` out of range | `day_of_week: 7` | `400` | Validation error (`0–6` allowed) |
| TC-09-04 | `day_of_week` negative | `day_of_week: -1` | `400` | Validation error |
| TC-09-05 | `start_time >= end_time` | `start_time: "13:00:00"`, `end_time: "09:00:00"` | `400` | Validation error (`start < end`) |
| TC-09-06 | Overlapping windows on same day | Two windows for Monday that overlap | `400` | Validation error — overlapping windows |
| TC-09-07 | Valid windows on different days, same times | Monday 09:00–13:00 + Tuesday 09:00–13:00 | `200` | Both windows accepted |
| TC-09-08 | Replace clears old windows | Therapist had 3 old windows, sends 1 new | `200` | `availability_count: 1`; old windows no longer active |
| TC-09-09 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-09-10 | Invalid time format | `start_time: "9am"` | `400` | Validation error — invalid format |

---

## TC-GROUP-10 — 12.10 Submit Onboarding for Review (`POST /api/v1/therapist/onboarding/submit`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-10-01 | Happy path — all conditions met | Profile complete, therapy types, mandatory docs, availability all present; status = `profile_incomplete` | `200` | `onboarding_status: "pending_review"`, `submitted_at` present |
| TC-10-02 | Rejected therapist resubmits | `onboarding_status = rejected`, all conditions met | `200` | `onboarding_status: "pending_review"` |
| TC-10-03 | `pending_re_review` therapist submits | `onboarding_status = pending_re_review`, all conditions met | `200` | `onboarding_status: "pending_review"` |
| TC-10-04 | Profile incomplete | Required fields missing | `400` | `error_code: "PROFILE_INCOMPLETE"` |
| TC-10-05 | No therapy type selected | `therapist_therapy_types` empty | `400` | `error_code: "THERAPY_TYPES_REQUIRED"` |
| TC-10-06 | Mandatory documents missing | `government_id` not uploaded | `400` | `error_code: "REQUIRED_DOCUMENTS_MISSING"` |
| TC-10-07 | No active availability window | All windows deleted or inactive | `400` | `error_code: "AVAILABILITY_REQUIRED"` |
| TC-10-08 | Already in `pending_review` (double submit) | `onboarding_status = pending_review` | `409` | `error_code: "ONBOARDING_ALREADY_SUBMITTED"` |
| TC-10-09 | Already approved therapist submits | `onboarding_status = approved` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-10-10 | Optional `submission_note` sent | Valid note in body | `200` | Submit succeeds; note stored in review |
| TC-10-11 | Submit with no body (note optional) | Empty body `{}` | `200` | Submit succeeds without note |
| TC-10-12 | Unauthenticated request | No JWT | `401` | `success: false` |

---

## TC-GROUP-11 — 13.1 List Therapists for Review (`GET /api/v1/admin/therapists`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-11-01 | List all therapists (no filter) | Multiple therapists in DB | `200` | `items` array, `pagination` block with `page`, `page_size`, `total` |
| TC-11-02 | Filter by `onboarding_status=pending_review` | Mix of statuses in DB | `200` | All returned items have `onboarding_status: "pending_review"` |
| TC-11-03 | Filter by `operational_status=active` | Mix of operational statuses | `200` | All returned items have `operational_status: "active"` |
| TC-11-04 | Filter by `therapy_type_code=bpt` | Therapists with bpt and non-bpt | `200` | Only bpt therapists returned |
| TC-11-05 | Search by partial name | Therapist named "Rahul" exists | `200` | Items contain therapist with matching name |
| TC-11-06 | Search by phone number | Phone `+919999999999` seeded | `200` | Matching therapist returned |
| TC-11-07 | Pagination — page 2 | 25 therapists, `page=2&page_size=20` | `200` | 5 items returned, `page: 2` |
| TC-11-08 | No results matching filter | Filter that matches nothing | `200` | `items: []`, `total: 0` |
| TC-11-09 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-11-10 | Therapist token used (wrong role) | Valid therapist JWT | `403` | `success: false` |
| TC-11-11 | Invalid `page_size` (e.g., 0 or negative) | `page_size=0` | `400` | Validation error |

---

## TC-GROUP-12 — 13.2 Get Therapist Review Details (`GET /api/v1/admin/therapists/{therapist_profile_id}`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-12-01 | Happy path — full profile with all data | Therapist with profile, docs, availability, therapy types, review history | `200` | `profile`, `therapy_types`, `documents`, `availability_windows`, `review_history` all present |
| TC-12-02 | Therapist with no review history | New therapist, never reviewed | `200` | `review_history: []` |
| TC-12-03 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-12-04 | Commission profile and balance summary present | Approved therapist | `200` | Commission-related fields present in response |
| TC-12-05 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-12-06 | Therapist token used | Therapist JWT | `403` | `success: false` |
| TC-12-07 | Invalid UUID format for `therapist_profile_id` | `therapist_profile_id: "abc"` | `400` | Validation or not-found error |

---

## TC-GROUP-13 — 13.3 Approve Therapist (`POST /api/v1/admin/therapists/{therapist_profile_id}/approve`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-13-01 | Happy path — approve `pending_review` therapist | All profile data complete, `onboarding_status = pending_review` | `200` | `onboarding_status: "approved"`, `operational_status: "active"`, `approved_at` present |
| TC-13-02 | Approve `pending_re_review` therapist | `onboarding_status = pending_re_review` | `200` | `onboarding_status: "approved"` |
| TC-13-03 | Commission balance row created on first approval | No prior `therapist_commission_balances` row | `200` | Commission balance row exists in DB after approval |
| TC-13-04 | Default commission profile assigned | No prior commission profile | `200` | Default `regular` commission profile assigned |
| TC-13-05 | Approve already approved therapist | `onboarding_status = approved` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-13-06 | Approve rejected therapist (skipping resubmission) | `onboarding_status = rejected` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-13-07 | Approve `profile_incomplete` therapist | `onboarding_status = profile_incomplete` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-13-08 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-13-09 | `review_note` is optional | Empty body `{}` | `200` | Approval succeeds without note |
| TC-13-10 | Previously suspended therapist approved again | `operational_status = suspended` before approval | `200` | Operational status remains `suspended` (not overridden to `active`) |
| TC-13-11 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-13-12 | Therapist token used | Therapist JWT | `403` | `success: false` |
| TC-13-13 | Audit log created on approval | Approval succeeds | `200` | `audit_logs` entry with `action_code: "therapist.approve"` exists in DB |
| TC-13-14 | Therapist notification sent on approval | Approval succeeds | `200` | Notification created for therapist in DB |

---

## TC-GROUP-14 — 13.4 Reject Therapist (`POST /api/v1/admin/therapists/{therapist_profile_id}/reject`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-14-01 | Happy path — reject `pending_review` therapist | `onboarding_status = pending_review`, reason provided | `200` | `onboarding_status: "rejected"`, `rejected_at` present |
| TC-14-02 | Reject `pending_re_review` therapist | `onboarding_status = pending_re_review` | `200` | `onboarding_status: "rejected"` |
| TC-14-03 | Missing `rejection_reason` | Body `{}` or reason empty string | `400` | `error_code: "REJECTION_REASON_REQUIRED"` |
| TC-14-04 | Reject already approved therapist | `onboarding_status = approved` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-14-05 | Reject already rejected therapist | `onboarding_status = rejected` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-14-06 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-14-07 | Audit log created on rejection | Rejection succeeds | `200` | `audit_logs` entry with `action_code: "therapist.reject"` exists in DB |
| TC-14-08 | Therapist notification sent on rejection | Rejection succeeds | `200` | Notification created with rejection reason |
| TC-14-09 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-14-10 | Therapist token used | Therapist JWT | `403` | `success: false` |
| TC-14-11 | Verify rejected therapist can resubmit | After rejection, therapist updates profile + submits | `200` (on submit) | `onboarding_status: "pending_review"` |

---

## TC-GROUP-15 — 13.5 Request Resubmission (`POST /api/v1/admin/therapists/{therapist_profile_id}/request-resubmission`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-15-01 | Happy path — resubmission request on `pending_review` | `onboarding_status = pending_review`, reason provided | `200` | `onboarding_status: "rejected"`, message present |
| TC-15-02 | Missing `reason` | Body `{}` | `400` | `error_code: "REJECTION_REASON_REQUIRED"` |
| TC-15-03 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-15-04 | Request on already approved therapist | `onboarding_status = approved` | `400` | `error_code: "INVALID_ONBOARDING_STATUS"` |
| TC-15-05 | Audit log created | Succeeds | `200` | `audit_logs` entry exists |
| TC-15-06 | Therapist notification sent | Succeeds | `200` | Notification created |
| TC-15-07 | Unauthenticated request | No JWT | `401` | `success: false` |

---

## TC-GROUP-16 — 13.6 Update Therapist Operational Status (`PATCH /api/v1/admin/therapists/{therapist_profile_id}/operational-status`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-16-01 | Admin sets `active → inactive` | Admin token, therapist `operational_status = active` | `200` | `old_status: "active"`, `new_status: "inactive"` |
| TC-16-02 | Admin sets `inactive → active` | Admin token, therapist `operational_status = inactive` | `200` | `old_status: "inactive"`, `new_status: "active"` |
| TC-16-03 | Admin attempts to set `suspended` | Admin (non-super_admin) token | `403` | `error_code: "UNAUTHORIZED_STATUS_CHANGE"` |
| TC-16-04 | Admin attempts to reactivate `suspended` therapist | Admin (non-super_admin), `operational_status = suspended` | `403` | `error_code: "UNAUTHORIZED_STATUS_CHANGE"` |
| TC-16-05 | Super admin sets `active → suspended` | Super admin token | `200` | `new_status: "suspended"` |
| TC-16-06 | Super admin reactivates `suspended → active` | Super admin token, `operational_status = suspended` | `200` | `new_status: "active"` |
| TC-16-07 | Super admin sets `active → inactive` | Super admin token | `200` | `new_status: "inactive"` |
| TC-16-08 | Missing `status` field | Body `{}` | `400` | Validation error |
| TC-16-09 | Missing `reason` | Body has `status` but no `reason` | `400` | `error_code: "REJECTION_REASON_REQUIRED"` |
| TC-16-10 | Invalid `status` value | `status: "banned"` | `400` | Validation error — invalid status |
| TC-16-11 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-16-12 | Status set to same value | `operational_status = active`, request sets `active` | `200` or `400` | Document expected behavior (no-op or error) |
| TC-16-13 | `therapist_status_history` row inserted | Status change succeeds | `200` | History row exists in DB with `old_status`, `new_status`, `reason` |
| TC-16-14 | Audit log created | Status change succeeds | `200` | `audit_logs` row created |
| TC-16-15 | Therapist notification sent | Status change succeeds | `200` | Notification created for therapist |
| TC-16-16 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-16-17 | Therapist token used | Therapist JWT | `403` | `success: false` |

---

## TC-GROUP-17 — 13.7 Get Therapist Review History (`GET /api/v1/admin/therapists/{therapist_profile_id}/reviews`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-17-01 | Happy path — therapist has review history | Multiple reviews in DB | `200` | `reviews` array with `review_type`, `status`, `submitted_at`, `reviewed_at`, `review_note`, `rejection_reason` |
| TC-17-02 | No review history | Therapist never reviewed | `200` | `reviews: []` |
| TC-17-03 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-17-04 | Review history sorted by most recent first | Multiple reviews | `200` | `reviews[0]` is most recent |
| TC-17-05 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-17-06 | Therapist token used | Therapist JWT | `403` | `success: false` |

---

## TC-GROUP-18 — 13.8 Get Therapist Status History (`GET /api/v1/admin/therapists/{therapist_profile_id}/status-history`)

| TC ID | Scenario | Pre-condition | Expected HTTP | Expected Body / Key Fields |
|---|---|---|---|---|
| TC-18-01 | Happy path — status history exists | Multiple status changes in DB | `200` | `history` array with `old_status`, `new_status`, `reason`, `change_source`, `created_at` |
| TC-18-02 | No status history | Therapist status never changed | `200` | `history: []` |
| TC-18-03 | `therapist_profile_id` does not exist | Random UUID | `404` | `error_code: "THERAPIST_PROFILE_NOT_FOUND"` |
| TC-18-04 | Status history sorted by most recent first | Multiple entries | `200` | `history[0]` is most recent |
| TC-18-05 | `change_source` reflects `admin` or `super_admin` correctly | Change made by admin vs super admin | `200` | `change_source` matches the actor |
| TC-18-06 | Unauthenticated request | No JWT | `401` | `success: false` |
| TC-18-07 | Therapist token used | Therapist JWT | `403` | `success: false` |

---

## TC-GROUP-19 — End-to-End Happy Path Flow

> These are integration-style test cases covering the full lifecycle.

| TC ID | Scenario | Steps | Expected Outcome |
|---|---|---|---|
| TC-E2E-01 | Full onboarding — first-time therapist to approved | 1. Register therapist via Auth. 2. `GET /onboarding/status` → `profile_incomplete`. 3. `PUT /profile` with all required fields. 4. `PUT /therapy-types` with valid codes. 5. `POST /documents` for each mandatory doc. 6. `PUT /availability` with valid windows. 7. `GET /onboarding/status` → `can_submit_for_review: true`. 8. `POST /onboarding/submit`. 9. Admin `POST /approve`. | `onboarding_status = approved`, `operational_status = active` |
| TC-E2E-02 | Reject → resubmit → approve | 1. Therapist submits. 2. Admin rejects with reason. 3. Therapist updates profile. 4. Therapist resubmits. 5. Admin approves. | Final `onboarding_status = approved` |
| TC-E2E-03 | Approved therapist updates critical field → re-review | 1. Therapist is approved. 2. `PUT /profile` with changed `qualification`. 3. `GET /onboarding/status`. 4. Admin approves again. | Step 3: `onboarding_status = pending_re_review`. Step 4: `onboarding_status = approved` |
| TC-E2E-04 | Admin deactivates then reactivates therapist | 1. Therapist is approved and active. 2. Admin `PATCH /operational-status` → `inactive`. 3. Admin `PATCH /operational-status` → `active`. | Status transitions logged in `therapist_status_history` |
| TC-E2E-05 | Super admin suspends then reactivates | 1. Therapist is approved and active. 2. Super admin sets `suspended`. 3. Super admin sets `active`. | Only super admin can perform both steps; audit logs created |