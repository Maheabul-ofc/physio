# Step 3D.8 - Admin Management & Configuration Module LLD + APIs

## 1. Module Purpose

The **Admin Management & Configuration Module** manages:

```text
Admin / Super Admin profiles
Admin user activation/deactivation
Global app configuration
Therapy type and fee configuration
Commission configuration access coordination
Audit log visibility
Admin dashboard summary support
```

Important rule:

```text
Admin Module should not directly update every domain table.

Admin APIs should call the correct domain service.
```

Example:

```text
Admin cancels treatment plan
→ Admin API calls TreatmentPlanService.CancelPlan()
→ Treatment Plan module updates plan/session/cancellation/audit tables
```

---

# 2. Scope

## In Scope

```text
Admin profile management
Admin user listing/details
Admin activation/deactivation
Super Admin-sensitive actions
Global configuration management
Therapy type management
Therapy fee change history
Audit log viewing
Admin dashboard summary APIs
Operational dashboard counts
```

## Out of Scope

```text
Patient booking implementation
Therapist onboarding business logic
Session OTP logic
Commission deduction logic
Razorpay webhook processing
Notification push delivery
Complex RBAC management UI
```

Those are owned by their respective modules.

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Admin | Daily operations: review therapists, monitor bookings/plans/sessions, view finance, handle fallback. |
| Super Admin | Sensitive controls: admin user management, global config, therapy fees, commission slabs, balance adjustments, suspension. |
| System | Records audit logs and applies configured values in workflows. |

---

# 4. Tables Used

## Owned by This Module

```text
admin_profiles
app_configs
therapy_types
therapy_type_fee_history
audit_logs
```

## Used from Auth/RBAC

```text
users
roles
permissions
user_roles
role_permissions
password_credentials
```

## Read From Other Modules for Dashboard

```text
therapist_profiles
patient_profiles
booking_requests
treatment_plans
treatment_sessions
therapist_commission_balances
therapist_recharges
commission_deductions
notifications
```

---

# 5. Admin Role Model

For MVP, use two admin roles:

```text
admin
super_admin
```

## Admin

Can perform operational actions:

```text
Review therapist onboarding
View patients
View bookings
Manually assign therapist after matching failure
View treatment plans and sessions
Mark session not fulfilled in exceptional cases
Deactivate therapist temporarily
View finance data
View dashboard alerts
```

## Super Admin

Can perform sensitive actions:

```text
Create/deactivate admin users
Suspend/reactivate therapists
Change global configuration
Change therapy fees
Change commission slabs
Change therapist commission profile
Manual balance credit/debit
View audit logs
```

---

# 6. Admin Profile Status

Recommended statuses:

```text
active
inactive
```

| Status | Meaning |
|---|---|
| `active` | Admin can log in and perform allowed actions. |
| `inactive` | Admin account is disabled. |

Admin auth identity status also exists in `users.is_active`.

Recommended rule:

```text
For admin deactivation:
- users.is_active = false
- admin_profiles.status = inactive
```

---

# 7. Configuration Strategy

There are two types of configuration.

## 7.1 Generic App Config

Stored in:

```text
app_configs
```

Examples:

```text
therapist_alert_timeout_seconds
matching_retry_rounds
matching_radius_km_list
standard_session_duration_minutes
otp_visible_before_session_minutes
minimum_recharge_amount
low_balance_warning_threshold
minimum_active_balance_threshold
negative_balance_limit
extension_request_expiry_hours
max_pause_days
auto_cancel_after_pause_days
```

## 7.2 Domain Master Configuration

Stored in dedicated tables:

```text
therapy_types
therapy_type_fee_history
commission_profiles
commission_slabs
```

This module owns `therapy_types` and `therapy_type_fee_history`.

Commission config APIs can be exposed under finance/super-admin APIs, as already covered in Payment / Commission module.

---

# 8. Configuration Change Rules

## 8.1 Config Changes Require Super Admin

For MVP:

```text
Only Super Admin can update app_configs.
```

## 8.2 Sensitive Config Changes Require Reason

Mandatory reason required for:

```text
matching radius change
therapist alert timeout change
session duration change
OTP visibility window change
minimum recharge amount change
balance threshold change
pause duration change
extension expiry change
therapy fee change
commission slab change
```

## 8.3 Config Changes Are Not Retroactive Unless Explicitly Designed

Example:

```text
If BPT fee changes from ₹600 to ₹700:
- old bookings/treatment plans keep old fee snapshot
- new bookings use new fee
```

---

# 9. APIs - Admin Profile Management

Base path:

```text
/api/v1/admin/admin-users
```

Requires:

```text
Role: super_admin
```

Normal Admin should not manage admin users.

---

## 9.1 Create Admin User

```http
POST /api/v1/admin/admin-users
```

### Request

```json
{
  "full_name": "Operations Admin",
  "phone_country_code": "+91",
  "phone_number": "9876543210",
  "email": "ops@example.com",
  "role": "admin",
  "designation": "Operations Executive",
  "department": "Operations",
  "temporary_password": "Temp@12345"
}
```

### Validation

```text
role must be admin or super_admin
email required for admin login
phone required for OTP step
email must be unique
phone_e164 must be unique
temporary_password required
only super_admin can create another super_admin
```

### Response

```json
{
  "success": true,
  "data": {
    "user_id": "user-uuid",
    "admin_profile_id": "admin-profile-uuid",
    "role": "admin",
    "status": "active"
  }
}
```

### Transaction

```text
1. Insert users
2. Insert password_credentials with hashed temporary password
3. Assign role in user_roles
4. Insert admin_profiles
5. Insert audit_logs
```

---

## 9.2 List Admin Users

```http
GET /api/v1/admin/admin-users?status=active&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "user_id": "user-uuid",
        "admin_profile_id": "admin-profile-uuid",
        "full_name": "Operations Admin",
        "email": "ops@example.com",
        "phone_e164": "+919876543210",
        "role": "admin",
        "designation": "Operations Executive",
        "department": "Operations",
        "status": "active",
        "last_login_at": "2026-06-01T10:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 5
    }
  }
}
```

---

## 9.3 Get Admin User Details

```http
GET /api/v1/admin/admin-users/{admin_user_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "user-uuid",
      "email": "ops@example.com",
      "phone_e164": "+919876543210",
      "is_active": true,
      "last_login_at": "2026-06-01T10:00:00+05:30"
    },
    "admin_profile": {
      "id": "admin-profile-uuid",
      "full_name": "Operations Admin",
      "designation": "Operations Executive",
      "department": "Operations",
      "status": "active"
    },
    "roles": ["admin"]
  }
}
```

---

## 9.4 Update Admin User Profile

```http
PATCH /api/v1/admin/admin-users/{admin_user_id}
```

### Request

```json
{
  "full_name": "Senior Operations Admin",
  "designation": "Senior Operations Executive",
  "department": "Operations"
}
```

### Response

```json
{
  "success": true,
  "data": {
    "admin_profile_id": "admin-profile-uuid",
    "updated": true
  }
}
```

---

## 9.5 Deactivate Admin User

```http
POST /api/v1/admin/admin-users/{admin_user_id}/deactivate
```

### Request

```json
{
  "reason": "User has left the operations team."
}
```

### Validation

```text
reason required
cannot deactivate self
cannot deactivate last active super_admin
```

### Response

```json
{
  "success": true,
  "data": {
    "admin_user_id": "user-uuid",
    "status": "inactive"
  }
}
```

### Transaction

```text
1. Lock users/admin_profiles
2. Set users.is_active = false
3. Set admin_profiles.status = inactive
4. Revoke active user_sessions
5. Insert audit_logs
```

---

## 9.6 Reactivate Admin User

```http
POST /api/v1/admin/admin-users/{admin_user_id}/reactivate
```

### Request

```json
{
  "reason": "User has rejoined operations."
}
```

### Transaction

```text
1. Set users.is_active = true
2. Set admin_profiles.status = active
3. Insert audit_logs
```

---

# 10. APIs - App Configuration

Base path:

```text
/api/v1/admin/configs
```

Read access:

```text
admin / super_admin
```

Write access:

```text
super_admin only
```

---

## 10.1 List App Configs

```http
GET /api/v1/admin/configs?category=matching
```

### Response

```json
{
  "success": true,
  "data": {
    "configs": [
      {
        "config_key": "therapist_alert_timeout_seconds",
        "config_value": 20,
        "value_type": "number",
        "category": "matching",
        "description": "Therapist response window in seconds",
        "is_editable": true,
        "updated_at": "2026-06-01T10:00:00+05:30"
      }
    ]
  }
}
```

---

## 10.2 Get App Config

```http
GET /api/v1/admin/configs/{config_key}
```

### Response

```json
{
  "success": true,
  "data": {
    "config_key": "matching_radius_km_list",
    "config_value": [5, 6, 7],
    "value_type": "json",
    "category": "matching",
    "description": "Matching radius sequence in km",
    "is_editable": true
  }
}
```

---

## 10.3 Update App Config

```http
PATCH /api/v1/admin/configs/{config_key}
```

Requires:

```text
Role: super_admin
```

### Request

```json
{
  "config_value": 25,
  "reason": "Increasing therapist response window based on operations feedback."
}
```

### Validation

```text
config must exist
config must be editable
value type must match value_type
reason required
role must be super_admin
```

### Response

```json
{
  "success": true,
  "data": {
    "config_key": "therapist_alert_timeout_seconds",
    "old_value": 20,
    "new_value": 25,
    "updated": true
  }
}
```

### Transaction

```text
1. Lock app_configs row
2. Validate value
3. Update config_value
4. Set updated_by_user_id
5. Insert audit_logs
```

---

# 11. Config Validation Rules

## Matching Config

```text
therapist_alert_timeout_seconds:
  number, min 10, max 120

matching_retry_rounds:
  number, min 1, max 5

matching_radius_km_list:
  array of positive numbers
  recommended max radius <= 20 for MVP
```

## Session Config

```text
standard_session_duration_minutes:
  number, min 30, max 180

otp_visible_before_session_minutes:
  number, min 5, max 120
```

## Payment Config

```text
minimum_recharge_amount:
  number, min 100

low_balance_warning_threshold:
  number >= 0

minimum_active_balance_threshold:
  number >= 0

negative_balance_limit:
  number <= 0
```

Important:

```text
low_balance_warning_threshold should be >= minimum_active_balance_threshold
```

## Extension Config

```text
extension_request_expiry_hours:
  number, min 1, max 72
```

## Pause Config

```text
max_pause_days:
  number, min 1, max 30

auto_cancel_after_pause_days:
  number > max_pause_days
```

---

# 12. APIs - Therapy Type Management

Base path:

```text
/api/v1/admin/therapy-types
```

Read access:

```text
admin / super_admin
```

Write access:

```text
super_admin only
```

---

## 12.1 List Therapy Types

```http
GET /api/v1/admin/therapy-types?active_only=true
```

### Response

```json
{
  "success": true,
  "data": {
    "therapy_types": [
      {
        "id": "therapy-type-uuid",
        "code": "bpt",
        "name": "BPT",
        "description": "Bachelor of Physiotherapy level service",
        "current_fee_amount": 600,
        "currency": "INR",
        "is_active": true,
        "display_order": 1
      }
    ]
  }
}
```

---

## 12.2 Create Therapy Type

```http
POST /api/v1/admin/therapy-types
```

Requires:

```text
super_admin
```

### Request

```json
{
  "code": "sports_physio",
  "name": "Sports Physiotherapy",
  "description": "Sports injury focused physiotherapy",
  "current_fee_amount": 1000,
  "currency": "INR",
  "display_order": 5,
  "reason": "Adding new therapy type for future service expansion."
}
```

### Validation

```text
code unique
name required
fee amount > 0
currency = INR for MVP
reason required
```

### Transaction

```text
1. Insert therapy_types
2. Insert therapy_type_fee_history
3. Insert audit_logs
```

---

## 12.3 Update Therapy Type Basic Details

```http
PATCH /api/v1/admin/therapy-types/{therapy_type_id}
```

Requires:

```text
super_admin
```

### Request

```json
{
  "name": "BPT",
  "description": "Updated description",
  "display_order": 1,
  "is_active": true,
  "reason": "Updating display details."
}
```

### Note

Do not use this API for fee changes.

Fee changes should use separate API.

---

## 12.4 Update Therapy Type Fee

```http
POST /api/v1/admin/therapy-types/{therapy_type_id}/fee
```

Requires:

```text
super_admin
```

### Request

```json
{
  "new_fee_amount": 700,
  "effective_from": "2026-06-10T00:00:00+05:30",
  "reason": "Updated BPT service fee."
}
```

### Response

```json
{
  "success": true,
  "data": {
    "therapy_type_id": "therapy-type-uuid",
    "old_fee_amount": 600,
    "new_fee_amount": 700,
    "effective_from": "2026-06-10T00:00:00+05:30"
  }
}
```

### Transaction

```text
1. Lock therapy_types row
2. Update current_fee_amount
3. Insert therapy_type_fee_history
4. Insert audit_logs
```

### Important Rule

This affects only new bookings.

Existing `booking_requests` and `treatment_plans` keep their fee snapshots.

---

## 12.5 Get Therapy Type Fee History

```http
GET /api/v1/admin/therapy-types/{therapy_type_id}/fee-history
```

### Response

```json
{
  "success": true,
  "data": {
    "history": [
      {
        "old_fee_amount": 600,
        "new_fee_amount": 700,
        "effective_from": "2026-06-10T00:00:00+05:30",
        "changed_by_user_id": "admin-user-id",
        "change_reason": "Updated BPT service fee.",
        "created_at": "2026-06-01T10:00:00+05:30"
      }
    ]
  }
}
```

---

# 13. APIs - Audit Logs

Base path:

```text
/api/v1/admin/audit-logs
```

Recommended access:

```text
super_admin only
```

Optionally, normal Admin can view limited audit logs later.

---

## 13.1 List Audit Logs

```http
GET /api/v1/admin/audit-logs?action_code=therapist.approve&page=1&page_size=20
```

### Query Params

| Param | Example |
|---|---|
| `action_code` | `therapist.approve` |
| `actor_user_id` | UUID |
| `subject_type` | `therapist_profile` |
| `subject_id` | UUID |
| `date_from` | `2026-06-01` |
| `date_to` | `2026-06-30` |
| `page` | 1 |
| `page_size` | 20 |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "audit_log_id": "audit-uuid",
        "actor_user_id": "admin-user-id",
        "actor_name": "Operations Admin",
        "actor_role_code": "admin",
        "action_code": "therapist.approve",
        "action_summary": "Therapist profile approved",
        "subject_type": "therapist_profile",
        "subject_id": "therapist-profile-id",
        "reason": "Profile and documents verified",
        "created_at": "2026-06-01T10:00:00+05:30"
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

## 13.2 Get Audit Log Details

```http
GET /api/v1/admin/audit-logs/{audit_log_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "audit_log_id": "audit-uuid",
    "actor": {
      "user_id": "admin-user-id",
      "name": "Operations Admin",
      "role": "admin"
    },
    "action_code": "therapist.approve",
    "action_summary": "Therapist profile approved",
    "subject_type": "therapist_profile",
    "subject_id": "therapist-profile-id",
    "reason": "Profile and documents verified",
    "old_values": {
      "onboarding_status": "pending_review"
    },
    "new_values": {
      "onboarding_status": "approved"
    },
    "metadata": {},
    "ip_address": "103.20.30.40",
    "created_at": "2026-06-01T10:00:00+05:30"
  }
}
```

---

# 14. APIs - Admin Dashboard Summary

Base path:

```text
/api/v1/admin/dashboard
```

Requires:

```text
admin / super_admin
```

---

## 14.1 Get Dashboard Overview

```http
GET /api/v1/admin/dashboard/overview
```

### Response

```json
{
  "success": true,
  "data": {
    "therapists": {
      "pending_review": 5,
      "approved": 80,
      "active": 60,
      "inactive": 15,
      "suspended": 5
    },
    "patients": {
      "total_active": 500,
      "blocked": 2
    },
    "bookings": {
      "today": 12,
      "matching": 3,
      "admin_intervention_required": 2,
      "assigned": 7
    },
    "treatment_plans": {
      "active": 70,
      "paused": 4,
      "completed_this_month": 25,
      "cancelled_this_month": 5
    },
    "sessions": {
      "scheduled_today": 30,
      "completed_today": 18,
      "not_fulfilled_today": 2
    },
    "finance": {
      "low_balance_therapists": 8,
      "negative_balance_therapists": 2,
      "recharge_success_today_amount": 5000,
      "commission_deducted_today_amount": 1800
    },
    "alerts": {
      "unread_dashboard_notifications": 10
    }
  }
}
```

### Notes

This API mostly performs count queries.

For MVP, this can be calculated live.

Later, it can be optimized using dashboard summary tables/materialized views if needed.

---

## 14.2 Get Operations Queue

```http
GET /api/v1/admin/dashboard/operations-queue
```

### Purpose

Shows important action items.

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "type": "therapist_review",
        "title": "Therapists pending review",
        "count": 5,
        "deep_link": "admin://therapists?onboarding_status=pending_review"
      },
      {
        "type": "booking_manual_assignment",
        "title": "Bookings requiring manual assignment",
        "count": 2,
        "deep_link": "admin://bookings?status=admin_intervention_required"
      },
      {
        "type": "support_requests",
        "title": "Therapist support requests",
        "count": 3,
        "deep_link": "admin://support-requests?status=open"
      }
    ]
  }
}
```

---

# 15. Admin Action Orchestration Rule

Admin module should expose unified admin APIs only where useful, but implementation should call domain services.

Examples:

## Therapist Approval

```text
AdminController
  → TherapistOnboardingService.ApproveTherapist()
```

## Booking Assignment

```text
AdminController
  → AdminBookingService.AssignTherapist()
```

## Session Override

```text
AdminController
  → SessionService.OverrideSessionStatus()
```

## Balance Adjustment

```text
AdminController
  → SuperAdminFinanceService.AdjustBalance()
```

This keeps business logic inside the correct module.

---

# 16. Error Codes

| Error Code | Meaning |
|---|---|
| `ADMIN_USER_NOT_FOUND` | Admin user does not exist. |
| `ADMIN_EMAIL_ALREADY_EXISTS` | Email already used. |
| `ADMIN_PHONE_ALREADY_EXISTS` | Phone already used. |
| `CANNOT_DEACTIVATE_SELF` | Super Admin cannot deactivate own account. |
| `CANNOT_DEACTIVATE_LAST_SUPER_ADMIN` | System must retain at least one active Super Admin. |
| `SUPER_ADMIN_REQUIRED` | Action requires Super Admin role. |
| `CONFIG_NOT_FOUND` | Config key does not exist. |
| `CONFIG_NOT_EDITABLE` | Config cannot be changed. |
| `INVALID_CONFIG_VALUE` | Config value failed validation. |
| `CONFIG_CHANGE_REASON_REQUIRED` | Config change reason missing. |
| `THERAPY_TYPE_NOT_FOUND` | Therapy type does not exist. |
| `THERAPY_TYPE_CODE_EXISTS` | Therapy type code already exists. |
| `INVALID_THERAPY_FEE` | Therapy fee invalid. |
| `THERAPY_FEE_REASON_REQUIRED` | Fee change reason missing. |
| `AUDIT_LOG_NOT_FOUND` | Audit log does not exist. |
| `AUDIT_ACCESS_DENIED` | User cannot access audit logs. |

---

# 17. Audit Logs Required

This module must create audit logs for:

```text
admin user created
admin user updated
admin user deactivated
admin user reactivated
app config changed
therapy type created
therapy type updated
therapy fee changed
audit log accessed, optional
```

Example:

```json
{
  "action_code": "config.update",
  "subject_type": "app_config",
  "subject_id": "config-uuid",
  "reason": "Increasing therapist response window based on operations feedback.",
  "old_values": {
    "config_value": 20
  },
  "new_values": {
    "config_value": 25
  }
}
```

---

# 18. Transaction Requirements

## 18.1 Create Admin User

```text
Insert users
Insert password_credentials
Insert user_roles
Insert admin_profiles
Insert audit_logs
```

## 18.2 Deactivate Admin User

```text
Lock users/admin_profiles
Set users.is_active = false
Set admin_profiles.status = inactive
Revoke active sessions
Insert audit_logs
```

## 18.3 Update App Config

```text
Lock app_configs
Validate value
Update config
Insert audit_logs
```

## 18.4 Update Therapy Fee

```text
Lock therapy_types
Update current_fee_amount
Insert therapy_type_fee_history
Insert audit_logs
```

---

# 19. Service Layer Design

Recommended services:

```text
AdminUserService
  - CreateAdminUser(ctx, superAdminUserID, req)
  - ListAdminUsers(ctx, filters)
  - GetAdminUser(ctx, adminUserID)
  - UpdateAdminUser(ctx, superAdminUserID, adminUserID, req)
  - DeactivateAdminUser(ctx, superAdminUserID, adminUserID, req)
  - ReactivateAdminUser(ctx, superAdminUserID, adminUserID, req)

AppConfigService
  - ListConfigs(ctx, filters)
  - GetConfig(ctx, configKey)
  - UpdateConfig(ctx, superAdminUserID, configKey, req)
  - ValidateConfigValue(ctx, configKey, value)

TherapyTypeService
  - ListTherapyTypes(ctx, filters)
  - CreateTherapyType(ctx, superAdminUserID, req)
  - UpdateTherapyType(ctx, superAdminUserID, therapyTypeID, req)
  - UpdateTherapyFee(ctx, superAdminUserID, therapyTypeID, req)
  - GetTherapyFeeHistory(ctx, therapyTypeID)

AuditLogService
  - ListAuditLogs(ctx, filters)
  - GetAuditLog(ctx, auditLogID)

AdminDashboardService
  - GetOverview(ctx)
  - GetOperationsQueue(ctx)
```

Repositories:

```text
AdminProfileRepository
UserRepository
RoleRepository
PasswordCredentialRepository
UserSessionRepository
AppConfigRepository
TherapyTypeRepository
TherapyTypeFeeHistoryRepository
AuditLogRepository
DashboardReadRepository
```

---

# 20. API Permission Rules

| API | Role |
|---|---|
| Create admin user | super_admin |
| List admin users | super_admin |
| Get admin user | super_admin |
| Update admin user | super_admin |
| Deactivate/reactivate admin user | super_admin |
| List app configs | admin/super_admin |
| Get app config | admin/super_admin |
| Update app config | super_admin |
| List therapy types | admin/super_admin |
| Create/update therapy type | super_admin |
| Update therapy fee | super_admin |
| View fee history | admin/super_admin |
| List audit logs | super_admin |
| Get audit log details | super_admin |
| Dashboard overview | admin/super_admin |
| Operations queue | admin/super_admin |

---

# 21. MVP Implementation Order

Recommended order:

```text
1. Admin profile read/list support
2. Super Admin create admin user
3. Admin deactivate/reactivate
4. App config list/get
5. App config update with validation and audit
6. Therapy type list
7. Therapy type fee update with history and audit
8. Audit log list/details
9. Dashboard overview
10. Operations queue
```

---

# 22. Final Recommendation

Keep this module as a **control and configuration layer**, not a place where all business logic gets dumped.

The most important rules are:

```text
Admin/Super Admin roles remain simple.
Super Admin owns sensitive configuration.
Domain actions should call domain services.
Every sensitive admin action requires reason + audit log.
Therapy fee changes affect only future bookings.
Config values should be validated before update.
Dashboard APIs can be read-heavy and simple for MVP.
```

At this point, the main module-wise LLD + API designs are complete.

Recommended next step:

```text
Step 3E - Implementation Planning
```

This should include:

```text
Backend package/module structure
Go service/repository layout
Migration order
Build order
Intern task breakdown
Testing strategy
Postman collection structure
Deployment readiness checklist
```