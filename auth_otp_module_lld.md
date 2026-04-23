# Auth & OTP (MSG91) Module LLD

## 1. Overview

This document describes the production-grade Authentication and OTP module for the application.

This design is based on the following authentication rules:

- **Patient** -> mobile OTP login only
- **Therapist** -> mobile OTP login only
- **Admin** -> email + password + mobile OTP login
- **OTP provider** -> MSG91
- **Token model** -> JWT access token + refresh token
- **Session persistence** -> DB-backed sessions

This module is responsible for:

- identity creation and login entry points
- OTP generation / verify using MSG91
- admin password authentication
- second-factor OTP for admin
- JWT issuance
- refresh token rotation
- logout / logout-all
- device/session management
- rate limiting / abuse protection
- role-aware auth entry rules

---

## 2. Authentication Strategy

### 2.1 User Types and Login Modes

#### Patient
- Login only using **mobile number + OTP**
- No password
- Email not mandatory

#### Therapist
- Login only using **mobile number + OTP**
- No password
- Email optional for profile/contact, but not required for login in Phase 1

#### Admin
- Login using:
  1. **email + password**
  2. then **mobile OTP verification**
- This is effectively **password + OTP 2FA**

---

## 3. Recommended Authentication Flows

### 3.1 Patient / Therapist Login Flow
1. User enters mobile number
2. Backend validates number and role eligibility
3. Backend calls MSG91 to send OTP
4. Backend stores OTP request attempt in DB
5. User enters OTP
6. Backend verifies OTP via MSG91
7. Backend creates/fetches user
8. Backend creates session
9. Backend issues:
   - short-lived access JWT
   - long-lived refresh token
10. App stores tokens securely

### 3.2 Admin Login Flow
1. Admin enters email + password
2. Backend validates password
3. If password is valid, backend checks admin mobile exists and is active
4. Backend sends OTP to admin mobile via MSG91
5. Admin enters OTP
6. Backend verifies OTP
7. Backend creates authenticated session
8. Backend issues access JWT + refresh token

**Recommended rule:** do not issue access token until OTP succeeds.

---

## 4. Token and Session Model

### 4.1 Access Token
Use JWT for the access token.

Recommended properties:
- signed by backend
- expiry: **15 minutes**
- contains minimal claims only

Suggested claims:
- `sub` = user_id
- `session_id`
- `role`
- `auth_strength`
- `iat`
- `exp`
- `iss`
- `aud`

Do **not** put mutable profile data inside JWT.

### 4.2 Refresh Token
Use **opaque random refresh token**.

Recommended:
- store only **hashed refresh token** in DB
- rotate on every refresh

Why:
- safer revocation
- better control
- easier device/session invalidation

Recommended expiry:
- **30 days** for mobile app
- **7-15 days** for admin, depending on security posture

### 4.3 Session Model
A user can have multiple sessions/devices.

Each session should store:
- user_id
- role
- device info
- refresh token hash
- issued_at
- expires_at
- revoked_at
- last_seen_at
- IP / user-agent metadata

---

## 5. Auth Strength Model

Recommended values:
- `PHONE_OTP`
- `PASSWORD_PLUS_OTP`

Usage:
- patient / therapist sessions -> `PHONE_OTP`
- admin sessions -> `PASSWORD_PLUS_OTP`

This helps middleware enforce stronger auth for admin routes.

---

## 6. API Design Conventions

Base path:
- `/v1/auth/...`

### Success Response Pattern
```json
{
  "success": true,
  "message": "OTP sent",
  "data": {}
}
```

### Error Response Pattern
```json
{
  "success": false,
  "code": "OTP_INVALID",
  "message": "The OTP entered is invalid."
}
```

---

## 7. Patient / Therapist OTP APIs

### 7.1 Send OTP
**Endpoint**
```http
POST /v1/auth/otp/send
```

**Used by**
- patient login
- therapist login

**Request**
```json
{
  "phone_e164": "+919876543210",
  "login_role": "PATIENT"
}
```

or

```json
{
  "phone_e164": "+919876543210",
  "login_role": "THERAPIST"
}
```

**Validations**
- phone format valid
- role in supported set
- user exists or can be auto-created depending on product rule
- therapist must be approved / not blocked if login is restricted
- rate limit checks

**Backend actions**
- normalize phone
- create auth transaction / OTP attempt record
- call MSG91 send OTP API
- store vendor response ids if available

**Response**
```json
{
  "success": true,
  "message": "OTP sent successfully",
  "data": {
    "challenge_id": "b7d9d2b8-0c56-4d7b-a5d0-3b0f4cabc111",
    "masked_phone": "******3210",
    "expires_in_seconds": 300,
    "retry_after_seconds": 30
  }
}
```

### 7.2 Resend OTP
**Endpoint**
```http
POST /v1/auth/otp/resend
```

**Request**
```json
{
  "challenge_id": "b7d9d2b8-0c56-4d7b-a5d0-3b0f4cabc111"
}
```

**Backend actions**
- verify challenge exists and is resend-eligible
- enforce resend cooldown
- call MSG91 resend/retry API
- increment resend count

**Response**
```json
{
  "success": true,
  "message": "OTP resent successfully",
  "data": {
    "challenge_id": "b7d9d2b8-0c56-4d7b-a5d0-3b0f4cabc111",
    "retry_after_seconds": 30
  }
}
```

### 7.3 Verify OTP and Login
**Endpoint**
```http
POST /v1/auth/otp/verify
```

**Request**
```json
{
  "challenge_id": "b7d9d2b8-0c56-4d7b-a5d0-3b0f4cabc111",
  "otp_code": "123456",
  "device": {
    "device_id": "mobile-device-uuid",
    "device_name": "iPhone 15",
    "platform": "iOS",
    "app_version": "1.0.0"
  }
}
```

**Backend actions**
- load challenge
- validate challenge status
- validate max attempts not exceeded
- call MSG91 verify OTP API
- mark challenge success/failure
- fetch/create user
- confirm user role is allowed
- create session
- generate access token
- generate refresh token
- store refresh token hash in session

**Response**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "user_uuid",
      "role": "PATIENT",
      "phone_e164": "+919876543210",
      "is_phone_verified": true
    },
    "access_token": "jwt_access_token",
    "access_token_expires_in": 900,
    "refresh_token": "opaque_refresh_token",
    "refresh_token_expires_in": 2592000,
    "session_id": "session_uuid"
  }
}
```

---

## 8. Admin Authentication APIs

### 8.1 Admin Login with Email + Password
**Endpoint**
```http
POST /v1/auth/admin/login
```

**Request**
```json
{
  "email": "ops@company.com",
  "password": "PlaintextPassword"
}
```

**Backend actions**
- lookup active admin by email
- verify password hash
- check not locked / blocked / deleted
- create admin login challenge
- send OTP to registered admin mobile via MSG91

**Response**
```json
{
  "success": true,
  "message": "Password verified. OTP sent to registered mobile.",
  "data": {
    "challenge_id": "7cb41a6d-2fcb-4c9f-b3c4-91a6bcde2222",
    "masked_phone": "******3210",
    "otp_required": true
  }
}
```

### 8.2 Verify Admin OTP and Complete Login
**Endpoint**
```http
POST /v1/auth/admin/verify-otp
```

**Request**
```json
{
  "challenge_id": "7cb41a6d-2fcb-4c9f-b3c4-91a6bcde2222",
  "otp_code": "123456",
  "device": {
    "device_id": "browser-device-id",
    "device_name": "Chrome on Mac",
    "platform": "WEB",
    "app_version": "admin-web-1.0.0"
  }
}
```

**Backend actions**
- verify pending admin challenge
- call MSG91 verify API
- mark challenge success
- create session with `auth_strength = PASSWORD_PLUS_OTP`
- issue tokens

### 8.3 Resend Admin OTP
**Endpoint**
```http
POST /v1/auth/admin/resend-otp
```

**Request**
```json
{
  "challenge_id": "7cb41a6d-2fcb-4c9f-b3c4-91a6bcde2222"
}
```

---

## 9. Token Lifecycle APIs

### 9.1 Refresh Token
**Endpoint**
```http
POST /v1/auth/token/refresh
```

**Request**
```json
{
  "refresh_token": "opaque_refresh_token"
}
```

**Backend actions**
- hash incoming refresh token
- find active session by token hash
- verify session active and not expired/revoked
- rotate refresh token
- update session row
- issue new access token and new refresh token

**Response**
```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "new_access_token",
    "access_token_expires_in": 900,
    "refresh_token": "new_refresh_token",
    "refresh_token_expires_in": 2592000,
    "session_id": "session_uuid"
  }
}
```

### 9.2 Logout Current Session
**Endpoint**
```http
POST /v1/auth/logout
```

**Auth required**

**Backend actions**
- identify session from access token
- revoke session
- clear refresh token hash or mark revoked

**Response**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

### 9.3 Logout All Sessions
**Endpoint**
```http
POST /v1/auth/logout-all
```

**Auth required**

**Backend actions**
- revoke all active sessions for the user

### 9.4 Get Current Session / Me
**Endpoint**
```http
GET /v1/auth/me
```

**Auth required**

**Response**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": "user_uuid",
      "role": "THERAPIST",
      "phone_e164": "+919876543210"
    },
    "session": {
      "session_id": "session_uuid",
      "auth_strength": "PHONE_OTP"
    }
  }
}
```

---

## 10. Optional but Recommended APIs

### 10.1 List Active Sessions
```http
GET /v1/auth/sessions
```

### 10.2 Revoke One Session
```http
DELETE /v1/auth/sessions/{session_id}
```

### 10.3 Change Admin Password
```http
POST /v1/auth/admin/change-password
```

### 10.4 Forgot Admin Password
Can be added later if needed.

---

## 11. Required Database Tables

Recommended core tables:

1. `users`
2. `password_credentials`
3. `auth_challenges`
4. `otp_attempts`
5. `user_sessions`
6. `roles`
7. `permissions`
8. `role_permissions`
9. `user_roles`

---

## 12. Table Design

### 12.1 `users`

Purpose:
- master identity table for all users

| Column | Type | Constraints | Notes |
|---|---|---|---|
| id | uuid | PK | user id |
| role_type | varchar(32) | not null | primary role hint: PATIENT / THERAPIST / ADMIN |
| phone_e164 | varchar(20) | unique nullable | canonical phone |
| is_phone_verified | boolean | not null default false | true after OTP success |
| email | varchar(255) | unique nullable | mostly required for admin |
| is_email_verified | boolean | not null default false | optional |
| full_name | varchar(150) | nullable | common identity field |
| status | varchar(32) | not null default 'ACTIVE' | ACTIVE / BLOCKED / DELETED / PENDING |
| last_login_at | timestamptz | nullable | updated on successful login |
| created_at | timestamptz | not null default now() |  |
| updated_at | timestamptz | not null default now() |  |
| deleted_at | timestamptz | nullable | soft delete |

**Notes**
- `phone_e164` must always be normalized before save
- patients/therapists can exist with only phone
- admins should have email + phone

### 12.2 `password_credentials`

Purpose:
- stores password data only for users who authenticate via password
- mainly admins

| Column | Type | Constraints | Notes |
|---|---|---|---|
| id | uuid | PK |  |
| user_id | uuid | not null unique FK -> users(id) | one row per password-enabled user |
| password_hash | varchar(255) | not null | argon2id or bcrypt |
| password_algo | varchar(32) | not null | ARGON2ID / BCRYPT |
| password_changed_at | timestamptz | nullable |  |
| failed_password_attempts | integer | not null default 0 | for brute force control |
| locked_until | timestamptz | nullable | temporary lock |
| reset_required | boolean | not null default false | optional |
| created_at | timestamptz | not null default now() |  |
| updated_at | timestamptz | not null default now() |  |

**Notes**
- only admins likely need rows here in Phase 1

### 12.3 `auth_challenges`

Purpose:
- represents one auth flow challenge
- stores OTP challenge lifecycle
- works for both patient/therapist login and admin second-factor login

| Column | Type | Constraints | Notes |
|---|---|---|---|
| id | uuid | PK | challenge_id |
| user_id | uuid | nullable FK -> users(id) | may be null for first-time patient before user creation if allowed |
| challenge_type | varchar(32) | not null | LOGIN_OTP / ADMIN_LOGIN_2FA |
| login_role | varchar(32) | nullable | PATIENT / THERAPIST / ADMIN |
| target_phone_e164 | varchar(20) | not null | phone used for OTP |
| target_email | varchar(255) | nullable | helpful for admin password phase |
| status | varchar(32) | not null | PENDING / VERIFIED / FAILED / EXPIRED / CANCELLED / LOCKED |
| provider_name | varchar(32) | not null | MSG91 |
| provider_request_id | varchar(128) | nullable | transaction id from provider |
| provider_reference | varchar(255) | nullable | any other provider id/reference |
| resend_count | integer | not null default 0 |  |
| verify_attempt_count | integer | not null default 0 |  |
| max_verify_attempts | integer | not null default 5 |  |
| expires_at | timestamptz | not null | OTP expiry |
| verified_at | timestamptz | nullable |  |
| last_sent_at | timestamptz | nullable |  |
| metadata | jsonb | nullable | vendor payload summary, device prelim data |
| created_at | timestamptz | not null default now() |  |
| updated_at | timestamptz | not null default now() |  |

### 12.4 `otp_attempts`

Purpose:
- audit trail for OTP sends, resends, verifies
- useful for abuse control and analytics

| Column | Type | Constraints | Notes |
|---|---|---|---|
| id | uuid | PK |  |
| auth_challenge_id | uuid | not null FK -> auth_challenges(id) |  |
| user_id | uuid | nullable FK -> users(id) |  |
| phone_e164 | varchar(20) | not null |  |
| action_type | varchar(32) | not null | SEND / RESEND / VERIFY |
| outcome | varchar(32) | not null | SUCCESS / FAILURE / RATE_LIMITED / EXPIRED |
| provider_name | varchar(32) | not null | MSG91 |
| provider_request_id | varchar(128) | nullable |  |
| failure_reason_code | varchar(64) | nullable | INVALID_OTP / TOO_MANY_ATTEMPTS |
| ip_address | inet | nullable |  |
| user_agent | text | nullable |  |
| created_at | timestamptz | not null default now() |  |

**Important**
- do not store raw OTP
- do not store secrets

### 12.5 `user_sessions`

Purpose:
- stores active and revoked sessions
- stores refresh token hash
- enables logout and token rotation

| Column | Type | Constraints | Notes |
|---|---|---|---|
| id | uuid | PK | session_id |
| user_id | uuid | not null FK -> users(id) |  |
| role_at_login | varchar(32) | not null | PATIENT / THERAPIST / ADMIN |
| auth_strength | varchar(32) | not null | PHONE_OTP / PASSWORD_PLUS_OTP |
| refresh_token_hash | varchar(255) | not null | hashed refresh token |
| refresh_token_expires_at | timestamptz | not null |  |
| access_token_issued_at | timestamptz | not null |  |
| last_seen_at | timestamptz | nullable | on API use / refresh |
| device_id | varchar(128) | nullable | client-provided stable id |
| device_name | varchar(255) | nullable | iPhone / Chrome etc |
| platform | varchar(32) | nullable | ANDROID / IOS / WEB |
| app_version | varchar(32) | nullable |  |
| ip_address | inet | nullable |  |
| user_agent | text | nullable |  |
| is_revoked | boolean | not null default false |  |
| revoked_at | timestamptz | nullable |  |
| revoke_reason | varchar(64) | nullable | LOGOUT / LOGOUT_ALL / REFRESH_REUSE / ADMIN_FORCE |
| created_at | timestamptz | not null default now() |  |
| updated_at | timestamptz | not null default now() |  |

**Notes**
- hash refresh token before storing
- on refresh, rotate token and replace hash
- if refresh reuse detected, revoke session immediately

### 12.6 `roles`

| Column | Type | Constraints |
|---|---|---|
| id | uuid | PK |
| code | varchar(64) | unique not null |
| name | varchar(100) | not null |
| status | varchar(32) | not null default 'ACTIVE' |
| created_at | timestamptz | not null default now() |
| updated_at | timestamptz | not null default now() |

Examples:
- PATIENT
- THERAPIST
- ADMIN
- SUPER_ADMIN
- OPS_ADMIN

### 12.7 `permissions`

| Column | Type | Constraints |
|---|---|---|
| id | uuid | PK |
| code | varchar(100) | unique not null |
| name | varchar(150) | not null |
| module | varchar(64) | not null |
| created_at | timestamptz | not null default now() |

### 12.8 `role_permissions`

| Column | Type | Constraints |
|---|---|---|
| id | uuid | PK |
| role_id | uuid | not null FK -> roles(id) |
| permission_id | uuid | not null FK -> permissions(id) |
| created_at | timestamptz | not null default now() |

**Unique constraint**
- `(role_id, permission_id)`

### 12.9 `user_roles`

| Column | Type | Constraints |
|---|---|---|
| id | uuid | PK |
| user_id | uuid | not null FK -> users(id) |
| role_id | uuid | not null FK -> roles(id) |
| assigned_by | uuid | nullable FK -> users(id) |
| created_at | timestamptz | not null default now() |

**Unique constraint**
- `(user_id, role_id)`

**Why keep both `users.role_type` and `user_roles`?**
- `role_type` is a quick primary role hint
- `user_roles` supports future multi-role design
- cleaner authorization model
- easier admin delegation and expansion

---

## 13. Suggested Keys and Indexes

### `users`
- PK: `id`
- Unique index on `phone_e164` where not null
- Unique index on `email` where not null
- Index on `role_type`
- Index on `status`

### `password_credentials`
- PK: `id`
- Unique index on `user_id`
- Index on `locked_until`

### `auth_challenges`
- PK: `id`
- Index on `user_id`
- Index on `target_phone_e164`
- Index on `status`
- Index on `expires_at`
- Composite index on `(challenge_type, status, created_at desc)`

### `otp_attempts`
- PK: `id`
- Index on `auth_challenge_id`
- Index on `phone_e164`
- Index on `created_at`
- Composite index on `(phone_e164, action_type, created_at desc)`

### `user_sessions`
- PK: `id`
- Index on `user_id`
- Unique or selective index on `refresh_token_hash`
- Index on `refresh_token_expires_at`
- Index on `(user_id, is_revoked)`
- Index on `device_id`

### `roles`
- Unique index on `code`

### `permissions`
- Unique index on `code`
- Index on `module`

### `role_permissions`
- Unique `(role_id, permission_id)`

### `user_roles`
- Unique `(user_id, role_id)`

---

## 14. User Creation Rules

### Patients
Two possible approaches:
1. pre-created users
2. create on first successful OTP

**Recommended for this application:**
- create patient user on first successful OTP if not present

### Therapists
**Recommended:**
- do **not** auto-create therapist on first OTP success unless they are already onboarded / approved in the system

### Shared Identity Recommendation
- keep one `users` row per identity
- roles handled through `user_roles`
- this supports future cases where same person may hold multiple roles

---

## 15. Recommended Enums

### `users.status`
- `ACTIVE`
- `BLOCKED`
- `DELETED`
- `PENDING`

### `auth_challenges.challenge_type`
- `LOGIN_OTP`
- `ADMIN_LOGIN_2FA`

### `auth_challenges.status`
- `PENDING`
- `VERIFIED`
- `FAILED`
- `EXPIRED`
- `CANCELLED`
- `LOCKED`

### `otp_attempts.action_type`
- `SEND`
- `RESEND`
- `VERIFY`

### `otp_attempts.outcome`
- `SUCCESS`
- `FAILURE`
- `RATE_LIMITED`
- `EXPIRED`

### `user_sessions.auth_strength`
- `PHONE_OTP`
- `PASSWORD_PLUS_OTP`

### `role_type`
- `PATIENT`
- `THERAPIST`
- `ADMIN`

---

## 16. MSG91 Integration Boundary

Backend should hide vendor details completely.

### Backend Responsibilities
- validate incoming request
- rate limit
- create challenge record
- call MSG91
- map provider response to internal response
- store provider request ids
- verify via MSG91
- never expose raw provider internals unless needed

### Recommended Go Interface
```go
type OTPProvider interface {
    SendOTP(ctx context.Context, phone string, template string) (SendOTPResult, error)
    VerifyOTP(ctx context.Context, requestID string, otp string) (VerifyOTPResult, error)
    ResendOTP(ctx context.Context, requestID string) (ResendOTPResult, error)
}
```

Then implement:
- `MSG91Provider`

This reduces vendor lock-in.

---

## 17. Security Rules

### OTP Security
- OTP expiry: **5 minutes**
- resend cooldown: **30 seconds**
- max verify attempts per challenge: **5**
- max resend count per challenge: **3**
- phone-based rolling rate limit: e.g. max 5 sends per hour
- IP/device-based rate limits too

### Password Security for Admin
- use **Argon2id** preferred, bcrypt acceptable
- temporary lock after repeated failures
  - e.g. 5 failed attempts -> 15 min lock
- optionally audit password failures

### Refresh Token Security
- store only hash
- rotate on every refresh
- if old refresh token reused, revoke session immediately

### JWT Security
- short expiry
- sign with strong secret/private key
- include `session_id` so middleware can trace to DB if needed

---

## 18. Middleware Design

### 18.1 Auth Middleware
Validates:
- JWT signature
- expiration
- required auth strength
- role eligibility

Context set:
- user_id
- session_id
- role
- auth_strength

### 18.2 Session Validation Strategy
Two possible models:
1. JWT-only
2. JWT + DB session checks

**Recommended for this application:**
- normal API auth via JWT verification
- sensitive operations may additionally check active session in DB
- refresh always DB-backed

This gives a good balance of performance and revocation control.

---

## 19. Route Protection Rules

### Public Routes
- `/v1/auth/otp/send`
- `/v1/auth/otp/resend`
- `/v1/auth/otp/verify`
- `/v1/auth/admin/login`
- `/v1/auth/admin/resend-otp`
- `/v1/auth/admin/verify-otp`
- `/v1/auth/token/refresh`

### Authenticated Any User
- `/v1/auth/me`
- `/v1/auth/logout`
- `/v1/auth/logout-all`

### Admin-only
Require:
- role contains `ADMIN`
- auth_strength = `PASSWORD_PLUS_OTP`

---

## 20. Client-side Login State Handling

### Mobile App
- store access token securely
- store refresh token securely using device-secure storage
- refresh when access token expires
- logout clears tokens

### Admin Web
Recommended:
- store refresh token in **httpOnly secure cookie**
- access token can be short-lived in memory
- if SPA only, still prefer secure cookie model where feasible

---

## 21. Recommended Go Backend Layering

Suggested package split:

- `internal/auth`
- `internal/auth/service`
- `internal/auth/repository`
- `internal/auth/http`
- `internal/auth/jwt`
- `internal/auth/password`
- `internal/auth/otp`
- `internal/auth/session`

### Main Components
- `AuthService`
- `OTPService`
- `SessionService`
- `JWTService`
- `PasswordService`
- `AuthRepository`
- `SessionRepository`
- `MSG91Provider`

---

## 22. Minimal Production-safe API Set

These 10 APIs are sufficient for a complete initial version:

1. `POST /v1/auth/otp/send`
2. `POST /v1/auth/otp/resend`
3. `POST /v1/auth/otp/verify`
4. `POST /v1/auth/admin/login`
5. `POST /v1/auth/admin/resend-otp`
6. `POST /v1/auth/admin/verify-otp`
7. `POST /v1/auth/token/refresh`
8. `POST /v1/auth/logout`
9. `POST /v1/auth/logout-all`
10. `GET /v1/auth/me`

---

## 23. Minimal Production-safe Table Set

These tables are sufficient for the initial production-safe implementation:

1. `users`
2. `password_credentials`
3. `auth_challenges`
4. `otp_attempts`
5. `user_sessions`
6. `roles`
7. `permissions`
8. `role_permissions`
9. `user_roles`

---

## 24. Recommended Freeze for This Application

### Patient / Therapist
- OTP-only login via MSG91
- one successful OTP = login success
- create session immediately after OTP verification

### Admin
- password first
- OTP second
- session created only after OTP success
- `auth_strength = PASSWORD_PLUS_OTP`

### Tokens
- access JWT: 15 min
- refresh opaque token: 30 days mobile, 7-15 days admin web
- rotation on each refresh

### Database
- session-backed auth
- refresh token hash in DB
- auth challenges stored in DB
- OTP attempts audited in DB

---

## 25. Recommended Build Order

1. `users`
2. `roles`, `permissions`, `user_roles`, `role_permissions`
3. `password_credentials`
4. `auth_challenges`
5. `otp_attempts`
6. `user_sessions`
7. MSG91 provider wrapper
8. patient/therapist OTP send
9. OTP verify login
10. admin password login + OTP challenge
11. admin OTP verify
12. token refresh rotation
13. logout/logout-all
14. middleware
15. rate limiting / lockouts

---

## 26. Important Design Decisions to Freeze Early

These decisions should be finalized before implementation:

- whether user is auto-created on first OTP success
- whether one phone can map to multiple roles
- exact token expiry values
- admin refresh token storage approach
- therapist blocked/inactive login behavior
- whether deleted/blocked users can request OTP
- whether admin login always requires both email and registered mobile

---

## 27. Recommended Decisions for the Current Product

- **Auto-create patient on first OTP success** -> yes
- **Auto-create therapist on first OTP success** -> no, only if therapist already exists and is approved/onboarded
- **One user identity, multiple roles** -> yes
- **Blocked users can request OTP** -> no
- **Deleted users can request OTP** -> no
- **Admin must always have both email + phone** -> yes
- **Admin password reset in Phase 1** -> optional, can defer
- **Refresh token rotation** -> mandatory

---

## 28. Final Summary

This Auth & OTP module design gives you:

- OTP login for patient and therapist via MSG91
- stronger 2-step authentication for admin
- scalable JWT + refresh-token architecture
- DB-backed sessions and revocation control
- production-safe auditability with OTP attempt tracking
- future-ready role/permission structure

This is a solid base for your complete Auth module implementation in Go.
