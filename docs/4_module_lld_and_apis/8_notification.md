# Step 3D.7 - Notification Module LLD + APIs

## 1. Module Purpose

The **Notification Module** manages communication events across the platform.

For MVP, notification channels are:

```text
Push notification
In-app notification
Admin dashboard indicators
SMS only for Auth OTP through MSG91
```

WhatsApp and email are **not included** in MVP.

Important rule:

```text
Notification failure should not fail the core business action.
```

Example:

```text
If session completion succeeds but push notification fails,
the session must remain completed.
The failed push attempt can be retried later.
```

---

# 2. Scope

## In Scope

```text
In-app notifications for patient and therapist
Push notifications for patient and therapist
Admin dashboard indicators
Notification creation
Notification read/unread status
Notification delivery attempts
Push device token registration
Push retry support
Notification event history
Basic notification templates in code/config
```

## Out of Scope

```text
WhatsApp notifications
Email notifications
SMS notifications except Auth OTP
Notification template editor
Marketing notifications
User notification preferences
Advanced analytics
Multi-language templates
```

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Patient | Receives booking, session, continuation, extension, pause/cancel notifications. |
| Therapist | Receives onboarding, booking alert, session, extension, balance notifications. |
| Admin | Sees dashboard indicators for operational issues. |
| System | Creates notifications when domain events happen. |
| Push Provider | Sends mobile push notification, likely FCM for MVP. |

---

# 4. Tables Used

## Owned by Notification Module

```text
notifications
notification_delivery_attempts
user_device_tokens
```

## Read From Other Modules

```text
users
patient_profiles
therapist_profiles
admin_profiles
```

## Called By Other Modules

```text
Therapist Onboarding Module
Booking & Matching Module
Treatment Plan & Session Module
Extension Module
Payment / Commission Module
Admin Module
```

---

# 5. Notification Channels

## 5.1 `in_app`

Stored in `notifications`.

Used for:

```text
Patient notification center
Therapist notification center
```

## 5.2 `push`

Stored in `notifications`, delivered through push provider.

Used for:

```text
Important patient alerts
Important therapist alerts
20-second therapist booking alert
Low balance warning
Session/extension updates
```

## 5.3 `dashboard`

Stored in `notifications`.

Used for:

```text
Admin operational indicators
Super Admin dashboard indicators
```

---

# 6. Notification Statuses

Recommended statuses:

```text
created
queued
sent
read
failed
cancelled
```

| Status | Meaning |
|---|---|
| `created` | Notification record created. |
| `queued` | Delivery job created. |
| `sent` | Push delivery attempted successfully. |
| `read` | User/admin marked it as read. |
| `failed` | Delivery failed. |
| `cancelled` | Notification no longer relevant. |

For `in_app` and `dashboard`, `created` is enough to make it visible.

For `push`, use `notification_delivery_attempts` to track actual provider delivery.

---

# 7. Delivery Attempt Statuses

```text
pending
sent
failed
cancelled
```

| Status | Meaning |
|---|---|
| `pending` | Push attempt waiting to be sent. |
| `sent` | Push provider accepted request. |
| `failed` | Push provider call failed. |
| `cancelled` | Attempt cancelled before sending. |

---

# 8. Core Business Rules

## 8.1 Notifications Must Not Own Business State

Notification Module should not decide:

```text
whether booking is accepted
whether session is completed
whether payment is successful
whether therapist is approved
```

It should only react to events.

---

## 8.2 Push Failure Should Not Roll Back Business Transaction

If core action succeeds and notification fails:

```text
business state remains successful
notification_delivery_attempts records failure
retry job can process later
```

---

## 8.3 In-App Notification Should Be Created Before Push Attempt

Recommended flow:

```text
1. Insert notifications row
2. Insert notification_delivery_attempts row for push, if required
3. Create background job to send push
```

This ensures users can still see the notification in-app even if push fails.

---

## 8.4 Admin Alerts Are Dashboard Indicators

For MVP:

```text
Admin alerts are dashboard notifications only.
No admin push/email required.
```

Use:

```text
notifications.channel = dashboard
notifications.recipient_role_code = admin or super_admin
```

---

## 8.5 Therapist 20-Second Booking Alert

For booking alert:

```text
If therapist app is open:
    show in-app real-time alert / polling-based alert

If app is closed/background:
    send push notification
```

MVP implementation can use:

```text
push notification + short polling
```

instead of WebSocket.

---

# 9. Notification Types

## 9.1 Patient Notification Types

```text
booking_submitted
therapist_assigned
session_scheduled
session_otp_available
session_completed
first_session_continuation_prompt
session_not_fulfilled
treatment_paused
treatment_resumed
treatment_cancelled
extension_accepted
extension_rejected
extension_expired
```

## 9.2 Therapist Notification Types

```text
onboarding_submitted
onboarding_approved
onboarding_rejected
onboarding_resubmission_requested
new_booking_request
booking_assigned_by_admin
session_scheduled
session_not_fulfilled
treatment_paused
treatment_resumed
treatment_cancelled
extension_request_received
extension_cancelled
low_balance_warning
below_minimum_balance
status_changed
```

## 9.3 Admin Dashboard Notification Types

```text
new_therapist_review_required
therapist_resubmitted_profile
booking_admin_intervention_required
high_unfulfilled_session_count
therapist_low_balance
failed_recharge
payment_webhook_failed
therapist_support_request_created
pause_expired_auto_cancelled
```

---

# 10. Notification Creation Model

Recommended internal request:

```json
{
  "recipient_user_id": "uuid",
  "recipient_role_code": null,
  "notification_type": "therapist_assigned",
  "channels": ["in_app", "push"],
  "title": "Therapist assigned",
  "body": "A therapist has been assigned to your booking.",
  "priority": "high",
  "data": {
    "booking_request_id": "uuid",
    "treatment_plan_id": "uuid",
    "deep_link": "patient://treatment-plans/uuid"
  }
}
```

For admin dashboard:

```json
{
  "recipient_user_id": null,
  "recipient_role_code": "admin",
  "notification_type": "booking_admin_intervention_required",
  "channels": ["dashboard"],
  "title": "Manual assignment required",
  "body": "No therapist accepted the booking request.",
  "priority": "high",
  "data": {
    "booking_request_id": "uuid",
    "deep_link": "admin://bookings/uuid"
  }
}
```

---

# 11. APIs - Device Token APIs

Base path:

```text
/api/v1/notifications
```

Requires authenticated user.

---

## 11.1 Register Device Token

```http
POST /api/v1/notifications/device-tokens
```

### Request

```json
{
  "device_id": "device-abc-123",
  "platform": "android",
  "push_provider": "fcm",
  "device_token": "fcm-device-token",
  "app_version": "1.0.0"
}
```

### Validation

```text
platform in android, ios, web
push_provider in fcm, apns
device_token required
```

### Response

```json
{
  "success": true,
  "data": {
    "device_token_id": "uuid",
    "is_active": true
  }
}
```

### Behavior

If same `user_id + device_id` exists:

```text
update token
set is_active = true
update last_seen_at
```

Otherwise:

```text
insert new user_device_tokens row
```

---

## 11.2 Deactivate Device Token

```http
DELETE /api/v1/notifications/device-tokens/{device_token_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "device_token_id": "uuid",
    "is_active": false
  }
}
```

### Use Case

Called during logout.

---

# 12. APIs - Patient/Therapist Notification Inbox

Same API can be used by patient and therapist.

---

## 12.1 List My Notifications

```http
GET /api/v1/notifications?page=1&page_size=20&status=unread
```

### Query Params

| Param | Example |
|---|---|
| `status` | `unread`, `read`, `all` |
| `notification_type` | `session_scheduled` |
| `page` | `1` |
| `page_size` | `20` |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "notification_id": "uuid",
        "notification_type": "session_scheduled",
        "channel": "in_app",
        "title": "Session scheduled",
        "body": "Your physiotherapy session is scheduled for 10 June at 9:00 AM.",
        "priority": "normal",
        "data": {
          "session_id": "uuid",
          "treatment_plan_id": "uuid",
          "deep_link": "patient://sessions/uuid"
        },
        "status": "created",
        "read_at": null,
        "created_at": "2026-06-01T10:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 12
    }
  }
}
```

---

## 12.2 Get Unread Count

```http
GET /api/v1/notifications/unread-count
```

### Response

```json
{
  "success": true,
  "data": {
    "unread_count": 5
  }
}
```

---

## 12.3 Mark Notification as Read

```http
PATCH /api/v1/notifications/{notification_id}/read
```

### Response

```json
{
  "success": true,
  "data": {
    "notification_id": "uuid",
    "status": "read",
    "read_at": "2026-06-01T10:10:00+05:30"
  }
}
```

### Validation

```text
notification must belong to logged-in user
```

---

## 12.4 Mark All Notifications as Read

```http
PATCH /api/v1/notifications/mark-all-read
```

### Request

```json
{
  "notification_type": null
}
```

### Response

```json
{
  "success": true,
  "data": {
    "updated_count": 5
  }
}
```

---

# 13. APIs - Admin Dashboard Notifications

Base path:

```text
/api/v1/admin/notifications
```

Requires:

```text
Role: admin or super_admin
```

---

## 13.1 List Dashboard Notifications

```http
GET /api/v1/admin/notifications?status=unread&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "notification_id": "uuid",
        "notification_type": "booking_admin_intervention_required",
        "title": "Manual assignment required",
        "body": "No therapist accepted booking BK-20260601-0001.",
        "priority": "high",
        "data": {
          "booking_request_id": "uuid",
          "deep_link": "admin://bookings/uuid"
        },
        "status": "created",
        "created_at": "2026-06-01T10:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 8
    }
  }
}
```

---

## 13.2 Get Admin Dashboard Alert Counts

```http
GET /api/v1/admin/notifications/counts
```

### Response

```json
{
  "success": true,
  "data": {
    "total_unread": 8,
    "by_type": {
      "new_therapist_review_required": 3,
      "booking_admin_intervention_required": 2,
      "payment_webhook_failed": 1,
      "therapist_support_request_created": 2
    },
    "by_priority": {
      "high": 3,
      "normal": 5,
      "low": 0
    }
  }
}
```

---

## 13.3 Mark Admin Notification as Read

```http
PATCH /api/v1/admin/notifications/{notification_id}/read
```

### Response

```json
{
  "success": true,
  "data": {
    "notification_id": "uuid",
    "status": "read"
  }
}
```

---

# 14. Internal Notification APIs / Service Methods

In implementation, prefer service methods over HTTP internal APIs.

## 14.1 Create Notification

```go
NotificationService.Create(ctx, CreateNotificationRequest)
```

### Request Shape

```go
type CreateNotificationRequest struct {
    RecipientUserID   *uuid.UUID
    RecipientRoleCode *string
    NotificationType  string
    Channels          []string
    Title             string
    Body              string
    Priority          string
    Data              map[string]any
}
```

### Behavior

For each channel:

```text
in_app:
    insert notifications row

push:
    insert notifications row
    insert notification_delivery_attempts row
    create send_push_notification background job

dashboard:
    insert notifications row with recipient_role_code
```

---

## 14.2 Create Admin Dashboard Alert

```go
NotificationService.CreateDashboardAlert(ctx, request)
```

Used by:

```text
Booking matching failed
New therapist review pending
Payment webhook failed
Therapist support request created
```

---

## 14.3 Send Push Notification Job

Job type:

```text
send_push_notification
```

Payload:

```json
{
  "notification_id": "uuid",
  "delivery_attempt_id": "uuid"
}
```

Worker behavior:

```text
1. Load notification
2. Load active user_device_tokens
3. Send push via FCM/APNS
4. Update notification_delivery_attempts
5. Update notification status if needed
6. If failed, schedule retry if retry limit not reached
```

---

# 15. Push Delivery Design

## 15.1 MVP Provider

Recommended:

```text
FCM
```

Works for Android and can also support iOS through Firebase setup if required.

## 15.2 Push Payload

Example:

```json
{
  "title": "New booking request",
  "body": "You have a new physiotherapy request. Respond within 20 seconds.",
  "data": {
    "notification_type": "new_booking_request",
    "booking_request_id": "uuid",
    "matching_attempt_id": "uuid",
    "deep_link": "therapist://booking-alert/uuid"
  }
}
```

---

# 16. Important Notification Flows

## 16.1 Therapist New Booking Alert

Triggered by Booking & Matching Module.

Create:

```text
in_app notification
push notification
```

Data should include:

```text
booking_request_id
matching_attempt_id
response_deadline_at
deep_link
```

Therapist app should call:

```text
GET /api/v1/therapist/booking-requests/current-alert
```

to get live remaining seconds.

---

## 16.2 Patient Therapist Assigned

Triggered after therapist accepts booking or admin assigns.

Create:

```text
in_app + push
```

Data:

```text
booking_request_id
treatment_plan_id, if already created
assigned_therapist_profile_id
```

---

## 16.3 First Session Continuation Prompt

Triggered after first session completed.

Create:

```text
in_app + push
```

Data:

```text
treatment_plan_id
session_id
first_session_assessment_id
deep_link to continuation prompt
```

---

## 16.4 Low Balance Warning

Triggered after commission deduction or manual adjustment.

Create:

```text
in_app + push
```

Data:

```text
current_balance
threshold
deep_link to recharge screen
```

---

## 16.5 Admin Manual Assignment Required

Triggered when matching fails.

Create:

```text
dashboard
```

Recipient:

```text
recipient_role_code = admin
```

---

# 17. Notification Templates

For MVP, keep templates in code or config constants.

Example:

```text
booking_submitted.title = Booking request submitted
booking_submitted.body = We are finding the best therapist for your request.

new_booking_request.title = New booking request
new_booking_request.body = You have a new physiotherapy request. Respond within 20 seconds.

low_balance_warning.title = Low commission balance
low_balance_warning.body = Your commission balance is low. Please recharge to continue receiving new bookings.
```

Do not build template editor in MVP.

---

# 18. Error Codes

| Error Code | Meaning |
|---|---|
| `NOTIFICATION_NOT_FOUND` | Notification does not exist. |
| `NOTIFICATION_ACCESS_DENIED` | User cannot access this notification. |
| `DEVICE_TOKEN_NOT_FOUND` | Device token does not exist. |
| `DEVICE_TOKEN_ACCESS_DENIED` | Token does not belong to current user. |
| `INVALID_NOTIFICATION_CHANNEL` | Channel is not supported. |
| `INVALID_PUSH_PROVIDER` | Push provider invalid. |
| `PUSH_DELIVERY_FAILED` | Push provider delivery failed. |
| `INVALID_RECIPIENT` | Missing recipient user or role. |
| `ADMIN_NOTIFICATION_ACCESS_DENIED` | User cannot access admin dashboard notification. |

---

# 19. Audit Logs

Normally notification actions do not require audit logs.

No audit log needed for:

```text
notification created
notification sent
notification read
push failed
```

Use `notification_delivery_attempts` for delivery tracking.

Audit log may be useful only for future admin manual notification sending, if added later.

---

# 20. Transaction Rules

## 20.1 Create Business Notification

Usually part of caller transaction or after commit.

Recommended approach:

```text
Critical business state update should complete first.
Then create notification event.
```

Best implementation:

```text
Inside transaction:
    update business state
    insert notification row
    insert background job for push

After commit:
    worker sends push
```

This avoids sending push for a transaction that later rolls back.

---

## 20.2 Mark Notification Read

```text
Validate ownership
Update notification.status = read
Set read_at = now()
```

---

## 20.3 Register Device Token

```text
Upsert user_device_tokens by user_id + device_id
Mark old duplicate token inactive if needed
Set current token active
```

---

# 21. Service Layer Design

Recommended services:

```text
NotificationService
  - Create(ctx, req)
  - CreateForUser(ctx, userID, req)
  - CreateForRole(ctx, roleCode, req)
  - CreateDashboardAlert(ctx, req)
  - ListUserNotifications(ctx, userID, filters)
  - GetUnreadCount(ctx, userID)
  - MarkAsRead(ctx, userID, notificationID)
  - MarkAllAsRead(ctx, userID, filter)

AdminNotificationService
  - ListDashboardNotifications(ctx, adminUserID, filters)
  - GetDashboardCounts(ctx, adminUserID)
  - MarkDashboardNotificationRead(ctx, adminUserID, notificationID)

DeviceTokenService
  - RegisterDeviceToken(ctx, userID, req)
  - DeactivateDeviceToken(ctx, userID, tokenID)
  - DeactivateTokensForLogout(ctx, userID, deviceID)

PushDeliveryService
  - SendPush(ctx, notificationID, deliveryAttemptID)
  - RetryFailedPush(ctx, deliveryAttemptID)
```

Repositories:

```text
NotificationRepository
NotificationDeliveryAttemptRepository
UserDeviceTokenRepository
UserRepository
BackgroundJobRepository
```

---

# 22. API Permission Rules

| API | Role |
|---|---|
| Register device token | authenticated user |
| Deactivate device token | authenticated user |
| List my notifications | patient/therapist/admin/super_admin |
| Get unread count | patient/therapist/admin/super_admin |
| Mark notification read | owner user |
| Mark all read | owner user |
| List admin dashboard notifications | admin/super_admin |
| Dashboard alert counts | admin/super_admin |
| Mark dashboard notification read | admin/super_admin |

---

# 23. MVP Implementation Order

Recommended build order:

```text
1. user_device_tokens registration/deactivation
2. Create notification service method
3. In-app notification list/read APIs
4. Admin dashboard notification APIs
5. Push delivery attempt table integration
6. Send push notification background job
7. Integrate booking alert notification
8. Integrate therapist assigned/session/extension/payment notifications
9. Retry failed push attempts
```

---

# 24. Final Recommendation

Keep the Notification Module simple and reliable.

The most important rules are:

```text
No WhatsApp in MVP.
No email in MVP.
SMS only for OTP in Auth module.
Notification module should not control business state.
Business success should not depend on push success.
All important notifications should be stored as in-app/dashboard records.
Push delivery should happen through background jobs.
Therapist 20-second booking alert should use push + app polling/current-alert API.
```

Next recommended module:

```text
Step 3D.8 - Admin Management & Configuration Module LLD + APIs
```