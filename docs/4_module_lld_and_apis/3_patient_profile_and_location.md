# Step 3D.2 - Patient Profile & Location Module LLD + APIs

## 1. Module Purpose

The **Patient Profile & Location Module** manages patient-specific profile details and saved booking locations.

This module is important because the **Booking & Matching Module depends on patient booking location** to find nearby therapists.

Important separation:

```text
users = auth/login identity
patient_profiles = patient personal/business profile
patient_locations = saved booking/service locations
booking_requests = actual treatment booking request
```

---

# 2. Scope

## In Scope

This module handles:

```text
Patient profile creation/read/update
Patient saved locations
Default location
Last-used booking location
Location validation
Soft delete of saved locations
Location selection support for booking
Admin read-only patient view support
```

## Out of Scope

This module does **not** handle:

```text
OTP login
Phone number change
Booking request creation
Therapist matching
Treatment plan/session history ownership
Payments
Medical records
```

It can read booking/treatment data for summary views later, but it should not own those modules.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Patient | Creates/updates own profile and saved locations. |
| Admin | Can view patient profile and treatment history. Can deactivate patient in rare cases. |
| System | Auto-creates basic patient profile after first successful OTP login if needed. |

---

# 4. Tables Used

## Owned by This Module

```text
patient_profiles
patient_locations
```

## Used from Foundation / Other Modules

```text
users
uploaded_files
audit_logs
booking_requests
treatment_plans
treatment_sessions
```

---

# 5. Main Business Rules

## 5.1 Patient Profile Is Lightweight

For MVP, patient profile should remain simple.

Minimum recommended fields:

```text
full_name
gender
date_of_birth, optional
profile_photo, optional
emergency contact, optional
status
```

Do not overload patient profile with medical/treatment-specific information.

---

## 5.2 Booking Location Is Separate from Profile

This is a very important rule.

A patient may book treatment at:

```text
home
office
parent’s house
temporary address
relative’s address
```

So booking location should come from `patient_locations`, not directly from `patient_profiles`.

---

## 5.3 Latitude and Longitude Are Mandatory for Locations

Because matching depends on distance calculation, every patient location must have:

```text
latitude
longitude
```

If the frontend allows manual address entry, it should still capture coordinates through map/geocoding.

---

## 5.4 Last Used Location Should Be Remembered

When patient opens booking screen:

```text
If last-used location exists, prefill it.
Else if default location exists, prefill default.
Else ask patient to add/select location.
```

---

## 5.5 Phone Number Change Is Not a Simple Profile Update

Patient phone number comes from `users.phone_e164`.

Changing phone number affects auth identity and should be handled separately later.

For MVP:

```text
Patient cannot update login phone number from profile API.
```

---

## 5.6 Patient Can Soft Delete Saved Locations

Do not hard-delete locations because old bookings may reference them.

Use:

```text
patient_locations.is_active = false
```

Booking request will still store location snapshot separately.

---

# 6. Patient Profile Status

Recommended statuses:

```text
active
inactive
blocked
```

| Status | Meaning |
|---|---|
| `active` | Patient can use the platform normally. |
| `inactive` | Patient account is temporarily inactive. |
| `blocked` | Patient is blocked by admin due to serious reason. |

For MVP, most patients will remain `active`.

---

# 7. Core Flows

## 7.1 First Patient Login

Auth module handles OTP login.

After successful login:

```text
If patient_profiles row does not exist:
    create patient_profiles row with user_id and status = active
```

Then patient app calls:

```http
GET /api/v1/patient/profile
```

---

## 7.2 Patient Updates Profile

Patient can update:

```text
full_name
gender
date_of_birth
profile_photo
emergency contact
```

Patient cannot update:

```text
phone_e164
primary_role
auth credentials
status
```

---

## 7.3 Patient Adds Location

Patient enters/selects:

```text
label
address
landmark
city/state/pincode
latitude
longitude
contact person/contact phone, optional
```

System creates `patient_locations` row.

If this is patient’s first active location, make it default.

---

## 7.4 Patient Sets Default Location

Only one active default location should exist per patient.

When one location is marked default:

```text
Set all other locations is_default = false
Set selected location is_default = true
```

---

## 7.5 Patient Selects Location for Booking

When patient creates booking, Booking Module will use selected location.

Patient Location Module can provide:

```text
last used location
default location
all active locations
```

After booking is created, Booking Module should update:

```text
patient_locations.last_used_at = now()
```

Or call this module’s service method:

```text
PatientLocationService.MarkLocationUsed()
```

---

# 8. APIs - Patient Side

Base path:

```text
/api/v1/patient
```

All patient APIs require:

```text
Authenticated user
Role: patient
```

---

## 8.1 Get My Profile

```http
GET /api/v1/patient/profile
```

### Purpose

Returns logged-in patient’s profile.

### Response

```json
{
  "success": true,
  "data": {
    "id": "patient-profile-id",
    "user_id": "user-id",
    "phone_e164": "+919999999999",
    "full_name": "Amit Sharma",
    "gender": "male",
    "date_of_birth": "1995-04-20",
    "profile_photo_file_id": "file-id",
    "emergency_contact_name": "Rita Sharma",
    "emergency_contact_phone": "+919888888888",
    "status": "active"
  }
}
```

### Notes

`phone_e164` comes from `users`, not from `patient_profiles`.

---

## 8.2 Update My Profile

```http
PUT /api/v1/patient/profile
```

### Request

```json
{
  "full_name": "Amit Sharma",
  "gender": "male",
  "date_of_birth": "1995-04-20",
  "profile_photo_file_id": "file-id",
  "emergency_contact_name": "Rita Sharma",
  "emergency_contact_phone": "+919888888888"
}
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "patient-profile-id",
    "full_name": "Amit Sharma",
    "gender": "male",
    "date_of_birth": "1995-04-20",
    "status": "active"
  }
}
```

### Validation

```text
full_name optional but max length 150
gender must be male/female/other if provided
date_of_birth cannot be future date
emergency_contact_phone must be valid phone format if provided
profile_photo_file_id must exist if provided
```

---

# 9. APIs - Patient Location

Base path:

```text
/api/v1/patient/locations
```

---

## 9.1 List My Locations

```http
GET /api/v1/patient/locations
```

### Query Params

| Param | Required | Example |
|---|---:|---|
| `active_only` | No | `true` |

### Response

```json
{
  "success": true,
  "data": {
    "locations": [
      {
        "id": "location-id",
        "label": "Home",
        "contact_person_name": "Amit Sharma",
        "contact_phone_e164": "+919999999999",
        "address_line1": "House 12, ABC Road",
        "address_line2": "Near XYZ Landmark",
        "city": "Bengaluru",
        "state": "Karnataka",
        "pincode": "560001",
        "latitude": 12.9716,
        "longitude": 77.5946,
        "is_default": true,
        "last_used_at": "2026-05-29T10:00:00Z",
        "is_active": true
      }
    ]
  }
}
```

---

## 9.2 Get Suggested Booking Location

```http
GET /api/v1/patient/locations/suggested
```

### Purpose

Returns the best location to prefill on booking screen.

Selection priority:

```text
1. Last-used active location
2. Default active location
3. Latest active location
4. null if no location exists
```

### Response - Location Exists

```json
{
  "success": true,
  "data": {
    "has_location": true,
    "suggested_location": {
      "id": "location-id",
      "label": "Home",
      "address_line1": "House 12, ABC Road",
      "city": "Bengaluru",
      "latitude": 12.9716,
      "longitude": 77.5946,
      "is_default": true,
      "last_used_at": "2026-05-29T10:00:00Z"
    }
  }
}
```

### Response - No Location

```json
{
  "success": true,
  "data": {
    "has_location": false,
    "suggested_location": null
  }
}
```

---

## 9.3 Add New Location

```http
POST /api/v1/patient/locations
```

### Request

```json
{
  "label": "Home",
  "contact_person_name": "Amit Sharma",
  "contact_phone_e164": "+919999999999",
  "address_line1": "House 12, ABC Road",
  "address_line2": "Near XYZ Landmark",
  "city": "Bengaluru",
  "state": "Karnataka",
  "pincode": "560001",
  "latitude": 12.9716,
  "longitude": 77.5946,
  "is_default": true
}
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "location-id",
    "label": "Home",
    "is_default": true,
    "is_active": true
  }
}
```

### Validation

```text
address_line1 required
latitude required
longitude required
latitude must be between -90 and 90
longitude must be between -180 and 180
contact_phone_e164 must be valid if provided
```

### Transaction

If `is_default = true`:

```text
Set all patient locations is_default = false
Insert new location with is_default = true
```

If this is the first active location:

```text
Automatically set is_default = true
```

---

## 9.4 Get Location Details

```http
GET /api/v1/patient/locations/{location_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "location-id",
    "label": "Home",
    "contact_person_name": "Amit Sharma",
    "contact_phone_e164": "+919999999999",
    "address_line1": "House 12, ABC Road",
    "address_line2": "Near XYZ Landmark",
    "city": "Bengaluru",
    "state": "Karnataka",
    "pincode": "560001",
    "latitude": 12.9716,
    "longitude": 77.5946,
    "is_default": true,
    "last_used_at": "2026-05-29T10:00:00Z",
    "is_active": true
  }
}
```

### Access Rule

Patient can only access own location.

---

## 9.5 Update Location

```http
PUT /api/v1/patient/locations/{location_id}
```

### Request

```json
{
  "label": "Home",
  "contact_person_name": "Amit Sharma",
  "contact_phone_e164": "+919999999999",
  "address_line1": "House 12, ABC Road Updated",
  "address_line2": "Near New Landmark",
  "city": "Bengaluru",
  "state": "Karnataka",
  "pincode": "560001",
  "latitude": 12.9721,
  "longitude": 77.5952,
  "is_default": true
}
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "location-id",
    "label": "Home",
    "is_default": true,
    "is_active": true
  }
}
```

### Validation

Same as add location.

### Important Rule

If this location has already been used in old booking requests, old bookings remain safe because booking stores address snapshot.

---

## 9.6 Set Default Location

```http
PATCH /api/v1/patient/locations/{location_id}/set-default
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "location-id",
    "is_default": true
  }
}
```

### Transaction

```text
Validate location belongs to patient
Validate location is active
Set all other active locations is_default = false
Set selected location is_default = true
```

---

## 9.7 Delete Location

Use soft delete.

```http
DELETE /api/v1/patient/locations/{location_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "id": "location-id",
    "is_active": false
  }
}
```

### Behavior

```text
Set is_active = false
If deleted location was default, choose another active location as default if available
Do not hard delete
```

### Validation

```text
Location must belong to patient
Location must be active
```

### Important Future Rule

If a location is being used for an active treatment plan, we may later restrict deletion. For MVP, because booking stores location snapshot, soft delete is acceptable.

---

## 9.8 Mark Location as Used

This is an internal/service API, not necessarily exposed to frontend.

```http
POST /api/v1/internal/patient/locations/{location_id}/mark-used
```

### Purpose

Booking Module calls this after booking creation.

### Behavior

```text
Update patient_locations.last_used_at = now()
```

For implementation, this can be a service method instead of HTTP API:

```go
PatientLocationService.MarkLocationUsed(ctx, patientProfileID, locationID)
```

---

# 10. APIs - Admin Side

Base path:

```text
/api/v1/admin/patients
```

Admin APIs require:

```text
Role: admin or super_admin
```

---

## 10.1 List Patients

```http
GET /api/v1/admin/patients?page=1&page_size=20&search=amit&status=active
```

### Query Params

| Param | Meaning |
|---|---|
| `search` | Name or phone search |
| `status` | active/inactive/blocked |
| `page` | Page number |
| `page_size` | Page size |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "patient_profile_id": "uuid",
        "full_name": "Amit Sharma",
        "phone_e164": "+919999999999",
        "gender": "male",
        "status": "active",
        "created_at": "2026-05-29T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 50
    }
  }
}
```

---

## 10.2 Get Patient Details

```http
GET /api/v1/admin/patients/{patient_profile_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "profile": {
      "id": "patient-profile-id",
      "full_name": "Amit Sharma",
      "phone_e164": "+919999999999",
      "gender": "male",
      "date_of_birth": "1995-04-20",
      "status": "active"
    },
    "locations": [
      {
        "id": "location-id",
        "label": "Home",
        "address_line1": "House 12, ABC Road",
        "city": "Bengaluru",
        "latitude": 12.9716,
        "longitude": 77.5946,
        "is_default": true,
        "is_active": true
      }
    ],
    "summary": {
      "total_booking_requests": 3,
      "active_treatment_plans": 1,
      "completed_treatment_plans": 1,
      "cancelled_treatment_plans": 0
    }
  }
}
```

### Note

Admin should not edit patient medical data.

---

## 10.3 Update Patient Status

```http
PATCH /api/v1/admin/patients/{patient_profile_id}/status
```

### Request

```json
{
  "status": "blocked",
  "reason": "Repeated misuse of platform."
}
```

### Allowed Statuses

```text
active
inactive
blocked
```

### Response

```json
{
  "success": true,
  "data": {
    "patient_profile_id": "uuid",
    "old_status": "active",
    "new_status": "blocked"
  }
}
```

### Rules

```text
reason is mandatory for inactive/blocked
only admin/super_admin can update patient status
create audit log
```

### Transaction

```text
Update patient_profiles.status
Insert audit_logs
Create notification to patient, optional
```

---

# 11. Error Codes

| Error Code | Meaning |
|---|---|
| `PATIENT_PROFILE_NOT_FOUND` | Patient profile does not exist. |
| `PATIENT_INACTIVE` | Patient account is inactive. |
| `PATIENT_BLOCKED` | Patient is blocked. |
| `LOCATION_NOT_FOUND` | Location does not exist. |
| `LOCATION_NOT_ACTIVE` | Location is inactive/deleted. |
| `LOCATION_ACCESS_DENIED` | Patient does not own this location. |
| `LOCATION_REQUIRED_FOR_BOOKING` | No valid booking location available. |
| `INVALID_LATITUDE` | Latitude is invalid. |
| `INVALID_LONGITUDE` | Longitude is invalid. |
| `INVALID_PHONE_NUMBER` | Contact phone format invalid. |
| `DEFAULT_LOCATION_REQUIRED` | Cannot unset default without another active location. |
| `STATUS_CHANGE_REASON_REQUIRED` | Admin status change reason missing. |

---

# 12. Notifications

For MVP, this module has limited notifications.

## Patient Notifications

| Event | Notification |
|---|---|
| Patient status blocked/inactive by admin | Optional notification |
| Location-related notifications | Usually not needed |

## Admin Notifications

Usually not required for normal profile/location updates.

---

# 13. Audit Logs

Create audit logs for sensitive actions:

```text
patient status changed by admin
patient blocked
patient reactivated
```

No audit log needed for normal patient self-updates unless required later.

Example:

```json
{
  "action_code": "patient.status.update",
  "subject_type": "patient_profile",
  "subject_id": "patient-profile-id",
  "reason": "Repeated misuse of platform.",
  "old_values": {
    "status": "active"
  },
  "new_values": {
    "status": "blocked"
  }
}
```

---

# 14. Important Transactions

## 14.1 Add Location with Default

```text
Lock patient profile or patient locations scope
If is_default = true:
    unset previous default locations
Insert new patient_locations row
```

---

## 14.2 Set Default Location

```text
Validate ownership
Validate active location
Unset previous default locations
Set selected location as default
```

---

## 14.3 Delete Default Location

```text
Validate ownership
Set selected location is_active = false
If it was default:
    select another active location
    set as default
```

---

## 14.4 Admin Patient Status Update

```text
Lock patient_profiles row
Update status
Insert audit_logs
Create notification if needed
```

---

# 15. Service Layer Design

Recommended Go services:

```text
PatientProfileService
  - GetMyProfile(ctx, userID)
  - UpsertMyProfile(ctx, userID, req)
  - GetPatientForAdmin(ctx, patientProfileID)
  - ListPatientsForAdmin(ctx, filters)
  - UpdatePatientStatus(ctx, adminUserID, patientProfileID, req)

PatientLocationService
  - ListMyLocations(ctx, userID)
  - GetSuggestedLocation(ctx, userID)
  - CreateLocation(ctx, userID, req)
  - GetLocation(ctx, userID, locationID)
  - UpdateLocation(ctx, userID, locationID, req)
  - SetDefaultLocation(ctx, userID, locationID)
  - DeleteLocation(ctx, userID, locationID)
  - MarkLocationUsed(ctx, patientProfileID, locationID)
```

Repositories:

```text
PatientProfileRepository
PatientLocationRepository
UserRepository
AuditRepository
NotificationRepository
BookingSummaryRepository
TreatmentSummaryRepository
```

---

# 16. API Permission Rules

| API | Role |
|---|---|
| `GET /patient/profile` | patient |
| `PUT /patient/profile` | patient |
| `GET /patient/locations` | patient |
| `POST /patient/locations` | patient |
| `PUT /patient/locations/{id}` | patient |
| `DELETE /patient/locations/{id}` | patient |
| `PATCH /patient/locations/{id}/set-default` | patient |
| `GET /admin/patients` | admin/super_admin |
| `GET /admin/patients/{id}` | admin/super_admin |
| `PATCH /admin/patients/{id}/status` | admin/super_admin |

---

# 17. Implementation Notes

## 17.1 Patient Profile Auto-Creation

When patient logs in for the first time, Auth module can call:

```go
PatientProfileService.EnsurePatientProfile(ctx, userID)
```

This creates:

```text
patient_profiles.user_id = userID
status = active
```

---

## 17.2 Location Snapshot for Booking

When booking is created, do not depend only on `patient_locations`.

Booking should copy:

```text
address snapshot
latitude
longitude
contact person
contact phone
```

This protects old booking data if patient later updates/deletes location.

---

## 17.3 Avoid Hard Delete

Use:

```text
is_active = false
```

for patient locations.

---

## 17.4 Search by Phone in Admin Panel

Phone is stored in `users`, so admin patient listing needs join:

```text
patient_profiles.user_id = users.id
```

---

# 18. MVP Implementation Order

Recommended order:

```text
1. Ensure patient profile after OTP login
2. Get/update patient profile
3. Add/list/update/delete patient locations
4. Suggested booking location API
5. Set default location
6. Mark location used service method
7. Admin list patients
8. Admin patient detail
9. Admin patient status update with audit log
```

---

# 19. Final Recommendation

Keep this module simple.

The most important MVP requirement is:

```text
Patient must have a valid booking location with latitude/longitude before creating a booking request.
```

Do not overbuild patient profile.

For MVP:

```text
Patient Profile = lightweight
Patient Location = important
Booking Module = stores location snapshot
Admin = mostly read-only for patient data
```

Next recommended module:

```text
Step 3D.3 - Booking & Matching Module LLD + APIs
```