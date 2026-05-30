# Home Visit Physiotherapy — Auth Module LLD / API Design

**Version:** 1.0  
**Module:** Authentication & Session Management  
**Backend:** Go + PostgreSQL + Redis + MSG91  
**Architecture:** Modular Monolith  
**API Base Path:** `/api/v1/auth`

---

## 1. Purpose

The Auth Module manages user authentication, OTP verification, admin two-factor login, JWT access tokens, refresh-token sessions, logout, and session revocation.

This module is responsible for:

- Phone OTP login for patients and therapists.
- Email + password + phone OTP login for admin.
- New user creation during first-time patient/therapist OTP login.
- Session creation and refresh-token lifecycle.
- Access token generation for protected APIs.
- Logout from current device.
- OTP and password abuse protection using rate limits and attempt counters.
- Recording login/session metadata for audit and security.

The Auth Module does **not** manage detailed user profiles. Profile data belongs to User/Profile modules. Auth only owns identity, credentials, sessions, and login flow.

---

## 2. Actors

| Actor | Login Method | Notes |
|---|---|---|
| Patient | Mobile OTP | Patient account can be auto-created after OTP verification. |
| Therapist | Mobile OTP | Therapist account can be created by admin/onboarding flow; login uses OTP. |
| Admin | Email + password + mobile OTP | Requires password verification followed by OTP verification. |

---

## 3. Auth Design Decisions

| Area | Decision |
|---|---|
| OTP provider | MSG91 |
| Patient login | Phone OTP only |
| Therapist login | Phone OTP only |
| Admin login | Email + password + phone OTP |
| Access token | JWT, short-lived |
| Refresh token | Opaque random token, stored as hash in DB |
| Session storage | `user_sessions` table |
| Refresh token rotation | Recommended on every refresh |
| OTP tracking | `otp_attempts` table |
| Admin two-step login tracking | `auth_challenges` table |
| Authorization | RBAC using `roles`, `permissions`, `user_roles`, `role_permissions` |
| Rate limiting | Redis preferred; DB counters remain source of auth attempt history |
| Password storage | Hash only; use bcrypt/argon2id |
| Token transport | Mobile apps may store tokens securely; admin web should prefer HTTP-only secure cookies or secure token storage depending frontend decision |

---

## 4. Endpoint Summary

| Method | Endpoint | Auth Required | Actor | Description |
|---|---|---:|---|---|
| POST | `/api/v1/auth/otp/request` | No | Patient, Therapist | Request OTP for phone login. |
| POST | `/api/v1/auth/otp/verify` | No | Patient, Therapist | Verify OTP and create login session. |
| POST | `/api/v1/auth/admin/login` | No | Admin | Verify email + password and send OTP. |
| POST | `/api/v1/auth/admin/otp/verify` | No | Admin | Verify admin OTP and create login session. |
| POST | `/api/v1/auth/token/refresh` | No | All | Rotate refresh token and issue new access token. |
| POST | `/api/v1/auth/logout` | Yes | All | Logout current session (revoke current session's refresh token). |
| POST | `/api/v1/auth/password/change` | Yes | Admin/Staff | Change current password. |

> **Scope boundary:** Session listing, individual session revocation, and logout-all are owned by the **User Account Module** (`/api/v1/users/me/sessions`, `/api/v1/users/me/logout-all`). This module only owns the logout of the **current session** via `POST /api/v1/auth/logout`.

---

## 5. Standard API Response Format

### 5.1 Success Response

```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {}
}
```

### 5.2 Error Response

```json
{
  "success": false,
  "error": {
    "code": "AUTH_OTP_INVALID",
    "message": "Invalid OTP code",
    "details": {}
  }
}
```

---

## 6. Endpoint Details

---

### 6.1 Request OTP

`POST /api/v1/auth/otp/request`

Used by patients and therapists to request OTP on their mobile number.

#### Request Headers

| Header | Required | Description |
|---|---:|---|
| `Content-Type: application/json` | Yes | JSON request body |
| `X-Device-Id` | Recommended | Client-generated device identifier |
| `X-Platform` | Recommended | `android`, `ios`, `web` |

#### Request Body

```json
{
  "phone_country_code": "+91",
  "phone_number": "9876543210",
  "purpose": "LOGIN",
  "intended_role": "PATIENT"
}
```

#### Field Rules

| Field | Required | Rules |
|---|---:|---|
| `phone_country_code` | Yes | Max 8 chars. Example: `+91`. |
| `phone_number` | Yes | Digits only after normalization. |
| `purpose` | No | Default `LOGIN`. Allowed: `LOGIN`. |
| `intended_role` | Yes | Allowed: `PATIENT`, `THERAPIST`. |

#### Success Response

```json
{
  "success": true,
  "message": "OTP sent successfully",
  "data": {
    "otp_attempt_id": "0d2f57b9-6b0d-4b34-9b1f-8adf1d941111",
    "phone_e164_masked": "+91******3210",
    "expires_in_seconds": 300,
    "resend_after_seconds": 60
  }
}
```

#### Backend Flow

1. Normalize phone into `phone_e164`.
2. Check Redis rate limit by phone, IP, and device.
3. Find existing active user by `phone_e164`.
4. For patients/therapists, user may not exist yet. Do not create user at request stage.
5. Call MSG91 send OTP API.
6. Insert row in `otp_attempts` with:
   - `phone_e164`
   - `provider = MSG91`
   - `provider_request_id`
   - `purpose = LOGIN`
   - `status = SENT`
   - `expires_at`
   - `ip_address`
   - `device_id`
7. Return `otp_attempt_id` to client.

#### Tables Used

- `users` — lookup only, if user exists.
- `otp_attempts` — create OTP attempt row.

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 400 | `VALIDATION_ERROR` | Invalid phone number. |
| 429 | `AUTH_RATE_LIMITED` | Too many OTP requests. |
| 429 | `AUTH_OTP_RESEND_TOO_SOON` | OTP requested before resend interval. |
| 502 | `AUTH_OTP_PROVIDER_FAILED` | MSG91 send failed. |

---

### 6.2 Verify OTP

`POST /api/v1/auth/otp/verify`

Verifies patient/guide OTP and creates a session.

#### Request Headers

| Header | Required | Description |
|---|---:|---|
| `Content-Type: application/json` | Yes | JSON request body |
| `X-Device-Id` | Recommended | Device identifier |
| `X-Platform` | Recommended | `android`, `ios`, `web` |
| `User-Agent` | Recommended | Client/browser user agent |

#### Request Body

```json
{
  "otp_attempt_id": "0d2f57b9-6b0d-4b34-9b1f-8adf1d941111",
  "otp_code": "123456",
  "intended_role": "PATIENT"
}
```

#### Field Rules

| Field | Required | Rules |
|---|---:|---|
| `otp_attempt_id` | Yes | Must exist and be active. |
| `otp_code` | Yes | 4–6 digits depending MSG91 template. |
| `intended_role` | Yes | Allowed: `PATIENT`, `THERAPIST`. |

#### Success Response

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "jwt_access_token",
    "refresh_token": "opaque_refresh_token",
    "token_type": "Bearer",
    "expires_in_seconds": 900,
    "refresh_expires_in_seconds": 604800,
    "session_id": "5e2033a9-96db-4990-a00f-1cda38d32222",
    "user": {
      "id": "9b7ac0e4-bb24-4d07-a934-e92209333333",
      "phone_e164": "+919876543210",
      "primary_role": "PATIENT",
      "roles": ["PATIENT"],
      "is_new_user": true
    }
  }
}
```

#### Backend Flow

1. Load `otp_attempts` by `otp_attempt_id`.
2. Validate status, expiry, and verify attempt count.
3. Verify OTP using MSG91 verify API, or local verification if MSG91 flow supports backend-side verification.
4. If OTP is invalid:
   - Increment `verify_attempt_count`.
   - Mark as `FAILED` if max attempts exceeded.
   - Return error.
5. If OTP is valid:
   - Mark `otp_attempts.status = VERIFIED`.
   - Set `verified_at`.
6. Find user by `phone_e164`.
7. If user does not exist:
   - Create `users` with `phone_country_code`, `phone_number`, `phone_e164`, `primary_role`, `is_phone_verified = true`, `is_active = true`.
   - Assign role in `user_roles`.
8. If user exists:
   - Ensure `is_active = true`.
   - Set `is_phone_verified = true` if not already true.
   - Validate that user has allowed role.
9. Create `user_sessions` row with hashed refresh token and `auth_strength = PHONE_OTP`.
10. Generate JWT access token with user ID, session ID, roles, and permissions summary/version.
11. Update `users.last_login_at`.
12. Return tokens and user summary.

#### Tables Used

- `otp_attempts`
- `users`
- `roles`
- `user_roles`
- `permissions`
- `role_permissions`
- `user_sessions`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 400 | `AUTH_OTP_INVALID` | OTP is incorrect. |
| 400 | `AUTH_OTP_EXPIRED` | OTP has expired. |
| 400 | `AUTH_OTP_ALREADY_USED` | OTP attempt already verified/consumed. |
| 400 | `AUTH_OTP_ATTEMPTS_EXCEEDED` | Too many OTP verification attempts. |
| 403 | `AUTH_USER_INACTIVE` | User account is disabled. |
| 403 | `AUTH_ROLE_NOT_ALLOWED` | Role is not allowed for this login flow. |
| 502 | `AUTH_OTP_PROVIDER_FAILED` | MSG91 verification failed unexpectedly. |

---

### 6.3 Admin Login — Password Step

`POST /api/v1/auth/admin/login`

Verifies admin/staff email and password. If valid, sends OTP to registered phone and creates an auth challenge.

#### Request Body

```json
{
  "email": "admin@example.com",
  "password": "StrongPassword@123"
}
```

#### Success Response

```json
{
  "success": true,
  "message": "Password verified. OTP sent to registered mobile number.",
  "data": {
    "auth_challenge_id": "ff4dfac0-8374-4a65-9a01-f5bff4444444",
    "otp_attempt_id": "8bb030f0-78c2-45ce-b163-f884d5555555",
    "phone_e164_masked": "+91******3210",
    "expires_in_seconds": 300,
    "resend_after_seconds": 60
  }
}
```

#### Backend Flow

1. Normalize email to lowercase.
2. Apply Redis rate limit by email, IP, and device.
3. Find active user by lower(email).
4. Validate user has admin/staff role.
5. Load `password_credentials`.
6. Check `locked_until`.
7. Verify password hash.
8. If password invalid:
   - Increment `failed_attempt_count`.
   - Set `locked_until` if max attempts exceeded.
   - Return generic error.
9. If valid:
   - Reset `failed_attempt_count`.
   - Call MSG91 send OTP to user's registered phone.
   - Create `otp_attempts` with `purpose = ADMIN_2FA`.
   - Create `auth_challenges` with `challenge_type = ADMIN_LOGIN_2FA`, `status = OTP_SENT`, linked to OTP attempt.
10. Return `auth_challenge_id` and masked phone.

#### Tables Used

- `users`
- `password_credentials`
- `roles`
- `user_roles`
- `otp_attempts`
- `auth_challenges`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 400 | `VALIDATION_ERROR` | Invalid email/password format. |
| 401 | `AUTH_INVALID_CREDENTIALS` | Email or password is incorrect. Use generic message. |
| 403 | `AUTH_USER_INACTIVE` | User is disabled. |
| 403 | `AUTH_ADMIN_ACCESS_REQUIRED` | User is not admin/staff. |
| 423 | `AUTH_ACCOUNT_LOCKED` | Too many failed password attempts. |
| 429 | `AUTH_RATE_LIMITED` | Too many login attempts. |
| 502 | `AUTH_OTP_PROVIDER_FAILED` | MSG91 send failed. |

---

### 6.4 Admin Login — OTP Verify Step

`POST /api/v1/auth/admin/otp/verify`

Verifies OTP for admin/staff after password step and creates authenticated session.

#### Request Body

```json
{
  "auth_challenge_id": "ff4dfac0-8374-4a65-9a01-f5bff4444444",
  "otp_code": "123456"
}
```

#### Success Response

```json
{
  "success": true,
  "message": "Admin login successful",
  "data": {
    "access_token": "jwt_access_token",
    "refresh_token": "opaque_refresh_token",
    "token_type": "Bearer",
    "expires_in_seconds": 900,
    "refresh_expires_in_seconds": 604800,
    "session_id": "9cd78ec0-fbea-474d-8898-4d1236666666",
    "user": {
      "id": "83a389f4-03ae-49ab-87c7-13b4e7777777",
      "email": "admin@example.com",
      "phone_e164": "+919876543210",
      "primary_role": "ADMIN",
      "roles": ["ADMIN"]
    }
  }
}
```

#### Backend Flow

1. Load `auth_challenges` by ID.
2. Validate challenge type is `ADMIN_LOGIN_2FA`.
3. Validate status is `OTP_SENT` or `PASSWORD_VERIFIED` depending implementation.
4. Validate challenge expiry.
5. Load linked `otp_attempts`.
6. Verify OTP using MSG91.
7. Mark OTP as `VERIFIED`.
8. Mark challenge as `COMPLETED` and set `completed_at`.
9. Create `user_sessions` with `auth_strength = PASSWORD_PLUS_OTP`.
10. Generate access token.
11. Update `users.last_login_at`.
12. Return tokens and user summary.

#### Tables Used

- `auth_challenges`
- `otp_attempts`
- `users`
- `roles`
- `user_roles`
- `permissions`
- `role_permissions`
- `user_sessions`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 400 | `AUTH_CHALLENGE_NOT_FOUND` | Challenge does not exist. |
| 400 | `AUTH_CHALLENGE_EXPIRED` | Challenge expired. |
| 400 | `AUTH_CHALLENGE_ALREADY_USED` | Challenge already completed. |
| 400 | `AUTH_OTP_INVALID` | OTP is incorrect. |
| 400 | `AUTH_OTP_ATTEMPTS_EXCEEDED` | Too many verification attempts. |
| 403 | `AUTH_USER_INACTIVE` | User disabled after password step. |
| 502 | `AUTH_OTP_PROVIDER_FAILED` | MSG91 verification failed unexpectedly. |

---

### 6.5 Refresh Token

`POST /api/v1/auth/token/refresh`

Issues a new access token using a valid refresh token. Recommended behavior: rotate refresh token on every refresh.

#### Request Body

```json
{
  "refresh_token": "opaque_refresh_token"
}
```

#### Success Response

```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "new_jwt_access_token",
    "refresh_token": "new_opaque_refresh_token",
    "token_type": "Bearer",
    "expires_in_seconds": 900,
    "refresh_expires_in_seconds": 604800,
    "session_id": "5e2033a9-96db-4990-a00f-1cda38d32222"
  }
}
```

#### Backend Flow

1. Hash incoming refresh token.
2. Find active `user_sessions` row by `refresh_token_hash`.
3. Validate not revoked and not expired.
4. Load user and roles.
5. Ensure user is active.
6. Generate new access token.
7. Rotate refresh token:
   - Replace `refresh_token_hash` with new hash.
   - Update `issued_at`, `expires_at`, `last_seen_at`.
8. Return new access token and refresh token.

#### Tables Used

- `user_sessions`
- `users`
- `roles`
- `user_roles`
- `permissions`
- `role_permissions`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 401 | `AUTH_REFRESH_TOKEN_INVALID` | Refresh token is invalid. |
| 401 | `AUTH_SESSION_EXPIRED` | Refresh token/session expired. |
| 401 | `AUTH_SESSION_REVOKED` | Session was revoked. |
| 403 | `AUTH_USER_INACTIVE` | User is disabled. |

---

### 6.6 Logout Current Session

`POST /api/v1/auth/logout`

Revokes the current session.

#### Auth

Requires valid access token.

#### Request Body

```json
{
  "refresh_token": "opaque_refresh_token"
}
```

> `refresh_token` is optional if the session ID is available from the access token claims. For safer implementation, revoke by `session_id` from JWT and optionally verify refresh token.

#### Success Response

```json
{
  "success": true,
  "message": "Logged out successfully",
  "data": {
    "session_id": "5e2033a9-96db-4990-a00f-1cda38d32222",
    "revoked": true
  }
}
```

#### Backend Flow

1. Extract `user_id` and `session_id` from access token.
2. Find matching active session.
3. Set `revoked_at = now()`.
4. Return success even if already revoked to keep logout idempotent.

#### Tables Used

- `user_sessions`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 401 | `AUTH_ACCESS_TOKEN_INVALID` | Access token missing/invalid. |
| 401 | `AUTH_SESSION_NOT_FOUND` | Session does not exist. |

---

> **Note:** Logout-all, session listing, and individual session revocation are owned by the **User Account Module**. See `GET /api/v1/users/me/sessions`, `DELETE /api/v1/users/me/sessions/{session_id}`, and `POST /api/v1/users/me/logout-all`.

---

### 6.7 Change Password

`POST /api/v1/auth/password/change`

Allows admin/staff users to change their password after login.

#### Auth

Requires valid access token with admin/staff role.

#### Request Body

```json
{
  "current_password": "OldPassword@123",
  "new_password": "NewStrongPassword@123"
}
```

#### Success Response

```json
{
  "success": true,
  "message": "Password changed successfully",
  "data": {
    "password_changed_at": "2026-05-02T11:30:00Z"
  }
}
```

#### Backend Flow

1. Extract current user from JWT.
2. Validate user has admin/staff role.
3. Load `password_credentials`.
4. Verify current password.
5. Validate new password policy.
6. Hash new password.
7. Update `password_hash`, `password_changed_at`, `password_reset_required = false`.
8. Recommended: revoke all other sessions except current session.

#### Tables Used

- `users`
- `password_credentials`
- `user_sessions`

#### Possible Errors

| HTTP | Code | Reason |
|---:|---|---|
| 400 | `AUTH_PASSWORD_POLICY_FAILED` | New password does not satisfy policy. |
| 401 | `AUTH_INVALID_CREDENTIALS` | Current password is incorrect. |
| 403 | `AUTH_ADMIN_ACCESS_REQUIRED` | Only admin/staff users can use password login. |

---

## 7. Tables Used

The Auth Module uses the Identity and Access tables below.

| Table | Usage in Auth Module |
|---|---|
| `users` | Root identity for patients, guides, admins, and staff. Stores phone, email, active status, verification flags, and primary role. |
| `password_credentials` | Stores admin/staff password hash, failed attempts, lock state, password reset requirement. |
| `otp_attempts` | Tracks OTP send/verify attempts for login, admin 2FA, and future reset flows. |
| `auth_challenges` | Tracks multi-step admin/staff login state. |
| `user_sessions` | Stores refresh-token-based sessions and device metadata. |
| `roles` | Master role definitions. |
| `permissions` | Master permission definitions. |
| `user_roles` | Maps users to roles. Used during token creation. |
| `role_permissions` | Maps roles to permissions. Used for RBAC claims/context. |

---

## 8. Main Table Field Usage

### 8.1 `users`

Important fields for Auth:

| Column | Auth Usage |
|---|---|
| `id` | User identifier included in JWT subject. |
| `phone_country_code` | User phone country code. |
| `phone_number` | User local phone number. |
| `phone_e164` | Canonical unique mobile identity. |
| `email` | Admin/staff login identifier. |
| `primary_role` | Fast routing and UX behavior. Not replacement for RBAC. |
| `is_active` | Blocks login if false. |
| `is_phone_verified` | Set true after OTP success. |
| `is_email_verified` | Used for admin/staff account readiness if email verification is implemented. |
| `last_login_at` | Updated after successful login. |

### 8.2 `otp_attempts`

Recommended enum values:

| Field | Values |
|---|---|
| `provider` | `MSG91` |
| `purpose` | `LOGIN`, `ADMIN_2FA`, `PASSWORD_RESET` |
| `status` | `SENT`, `VERIFIED`, `FAILED`, `EXPIRED` |

### 8.3 `auth_challenges`

Recommended enum values:

| Field | Values |
|---|---|
| `challenge_type` | `ADMIN_LOGIN_2FA`, `PASSWORD_RESET`, `STEP_UP_AUTH` |
| `status` | `PASSWORD_VERIFIED`, `OTP_SENT`, `OTP_VERIFIED`, `COMPLETED`, `FAILED`, `EXPIRED` |

### 8.4 `user_sessions`

Recommended enum values:

| Field | Values |
|---|---|
| `platform` | `android`, `ios`, `web`, `admin_web` |
| `auth_strength` | `PHONE_OTP`, `PASSWORD_PLUS_OTP` |

---

## 9. Token Design

### 9.1 Access Token

Access token should be a signed JWT.

Recommended claims:

```json
{
  "sub": "user_uuid",
  "sid": "session_uuid",
  "primary_role": "PATIENT",
  "roles": ["PATIENT"],
  "auth_strength": "PHONE_OTP",
  "iat": 1777700000,
  "exp": 1777700900,
  "iss": "cmgc-backend",
  "aud": "cmgc-api"
}
```

Recommended expiry: **15 minutes**.

Do not put sensitive PII, password data, OTP data, or full permission lists if token size becomes large. Permissions can be loaded from DB/cache in middleware.

### 9.2 Refresh Token

Refresh token should be an opaque cryptographically secure random string.

Rules:

- Store only `refresh_token_hash` in `user_sessions`.
- Never store raw refresh token in DB or logs.
- Rotate refresh token on every refresh.
- Revoke session if refresh-token reuse is detected after rotation.
- Recommended expiry: **7 days** for MVP.

---

## 10. Login Flows

### 10.1 Patient/Guide OTP Login Flow

```text
Client -> POST /auth/otp/request
Backend -> Rate limit check
Backend -> MSG91 send OTP
Backend -> Insert otp_attempts
Client -> POST /auth/otp/verify
Backend -> Verify OTP with MSG91
Backend -> Create/fetch user
Backend -> Assign role if new user
Backend -> Create user_sessions
Backend -> Return access token + refresh token
```

### 10.2 Admin/Staff Login Flow

```text
Client -> POST /auth/admin/login
Backend -> Validate email/password
Backend -> Check admin/staff role
Backend -> MSG91 send OTP
Backend -> Insert otp_attempts
Backend -> Insert auth_challenges
Client -> POST /auth/admin/otp/verify
Backend -> Verify challenge and OTP
Backend -> Create user_sessions with PASSWORD_PLUS_OTP
Backend -> Return access token + refresh token
```

### 10.3 Token Refresh Flow

```text
Client -> POST /auth/token/refresh
Backend -> Hash refresh token
Backend -> Find active user_sessions row
Backend -> Validate expiry/revocation/user active
Backend -> Rotate refresh token
Backend -> Return new access token + new refresh token
```

### 10.4 Logout Flow

```text
Client -> POST /auth/logout
Backend -> Extract session_id from JWT
Backend -> Set user_sessions.revoked_at
Backend -> Return success
```

---

## 11. Rate Limiting and Abuse Protection

Use Redis for fast rate-limiting counters. DB tables still record actual OTP/password attempt history.

| Action | Suggested Limit | Key Example |
|---|---:|---|
| OTP request per phone | 3 per 15 minutes | `otp:req:phone:+919876543210` |
| OTP request per IP | 20 per hour | `otp:req:ip:103.10.20.30` |
| OTP verify per attempt | 3 attempts | Stored in `otp_attempts.verify_attempt_count` |
| Admin password attempts | 5 failed attempts then lock | Stored in `password_credentials.failed_attempt_count` |
| Admin login per email/IP | 10 per hour | `admin:login:email:admin@example.com` |
| Refresh token attempts | 30 per hour per session/user | `token:refresh:sid:{session_id}` |

Recommended lock policy:

- Admin password failure count >= 5 → lock account for 15 minutes.
- OTP verify count >= 3 → mark OTP attempt as `FAILED`.
- Expired OTP attempts should not be reusable.

---

## 12. Security Rules

1. Never log OTP codes, passwords, access tokens, or refresh tokens.
2. Store password using bcrypt or argon2id only.
3. Store refresh token hash only.
4. Mask phone numbers and emails in logs.
5. Use generic error for invalid admin credentials.
6. Require HTTPS in all environments except local development.
7. Admin/staff login must always require OTP after password.
8. Disable login if `users.is_active = false`.
9. Use RBAC middleware after Auth middleware.
10. Revoke sessions when password is changed or account is deactivated.
11. Add audit/activity logs for sensitive auth events if the common `activity_logs` module is available.

---

## 13. Error Codes

| HTTP | Code | Description |
|---:|---|---|
| 400 | `VALIDATION_ERROR` | Request validation failed. |
| 400 | `AUTH_OTP_INVALID` | OTP code is incorrect. |
| 400 | `AUTH_OTP_EXPIRED` | OTP has expired. |
| 400 | `AUTH_OTP_ALREADY_USED` | OTP was already used. |
| 400 | `AUTH_OTP_ATTEMPTS_EXCEEDED` | OTP verify attempt limit exceeded. |
| 400 | `AUTH_CHALLENGE_NOT_FOUND` | Auth challenge not found. |
| 400 | `AUTH_CHALLENGE_EXPIRED` | Auth challenge expired. |
| 400 | `AUTH_CHALLENGE_ALREADY_USED` | Auth challenge already completed. |
| 400 | `AUTH_PASSWORD_POLICY_FAILED` | Password does not meet security rules. |
| 401 | `AUTH_INVALID_CREDENTIALS` | Invalid email/password. |
| 401 | `AUTH_ACCESS_TOKEN_MISSING` | Access token missing. |
| 401 | `AUTH_ACCESS_TOKEN_INVALID` | Access token invalid. |
| 401 | `AUTH_ACCESS_TOKEN_EXPIRED` | Access token expired. |
| 401 | `AUTH_REFRESH_TOKEN_INVALID` | Refresh token invalid. |
| 401 | `AUTH_SESSION_EXPIRED` | Session expired. |
| 401 | `AUTH_SESSION_REVOKED` | Session revoked. |
| 403 | `AUTH_USER_INACTIVE` | User is inactive/disabled. |
| 403 | `AUTH_ROLE_NOT_ALLOWED` | User role not allowed for this flow. |
| 403 | `AUTH_ADMIN_ACCESS_REQUIRED` | Admin/staff access required. |
| 404 | `AUTH_SESSION_NOT_FOUND` | Session not found. |
| 423 | `AUTH_ACCOUNT_LOCKED` | Account temporarily locked. |
| 429 | `AUTH_RATE_LIMITED` | Too many requests. |
| 429 | `AUTH_OTP_RESEND_TOO_SOON` | OTP resend requested too soon. |
| 502 | `AUTH_OTP_PROVIDER_FAILED` | MSG91 provider error. |
| 500 | `INTERNAL_SERVER_ERROR` | Unexpected server error. |

---

## 14. Constants and Recommended Config

| Config Key | Suggested Value | Notes |
|---|---:|---|
| `AUTH_ACCESS_TOKEN_TTL_MINUTES` | 15 | Short-lived JWT. |
| `AUTH_REFRESH_TOKEN_TTL_DAYS` | 7 | MVP default. |
| `AUTH_OTP_TTL_MINUTES` | 5 | OTP expiry. |
| `AUTH_OTP_RESEND_SECONDS` | 60 | Minimum resend gap. |
| `AUTH_OTP_MAX_VERIFY_ATTEMPTS` | 3 | Per OTP attempt. |
| `AUTH_ADMIN_MAX_PASSWORD_ATTEMPTS` | 5 | Before lock. |
| `AUTH_ADMIN_LOCK_MINUTES` | 15 | Temporary lock duration. |
| `AUTH_REFRESH_ROTATION_ENABLED` | true | Recommended. |
| `MSG91_TEMPLATE_ID_LOGIN` | env value | MSG91 template for login OTP. |
| `MSG91_TEMPLATE_ID_ADMIN_2FA` | env value | MSG91 template for admin OTP. |

---

## 15. Permissions Required

Auth endpoints mostly do not require permission checks because they are public login/session endpoints. Protected auth endpoints require ownership checks.

| Endpoint | Required Auth | Permission |
|---|---:|---|
| `POST /auth/otp/request` | No | None |
| `POST /auth/otp/verify` | No | None |
| `POST /auth/admin/login` | No | None |
| `POST /auth/admin/otp/verify` | No | Valid auth challenge. |
| `POST /auth/token/refresh` | No | Valid refresh token |
| `POST /auth/logout` | Yes | Current session only |
| `POST /auth/password/change` | Yes | Admin role |

> **Session management permissions** (list sessions, revoke session, logout-all) are enforced in the **User Account Module** — not here.

---

## 16. Implementation Notes for Go Backend

### 16.1 Suggested Package Structure

```text
internal/
  auth/
    handler.go
    service.go
    repository.go
    dto.go
    errors.go
    token.go
    password.go
    otp_provider.go
    msg91_provider.go
    middleware.go
  user/
  rbac/
  config/
  db/
  redis/
```

### 16.2 Handler Responsibilities

- Bind JSON request.
- Validate required fields.
- Extract request metadata: IP, user-agent, device ID, platform.
- Call service.
- Return standard response.

### 16.3 Service Responsibilities

- Own business flow.
- Coordinate DB transaction where needed.
- Call MSG91 provider.
- Generate tokens.
- Enforce role/login rules.
- Apply security checks.

### 16.4 Repository Responsibilities

- CRUD for auth tables.
- No business logic.
- Use `pgx`/transaction-aware queries.

### 16.5 Transaction Boundaries

Use DB transactions for:

- OTP verify + user create + role assign + session create.
- Admin OTP verify + challenge complete + session create.
- Token refresh + refresh token rotation.
- Password change + optional session revocation.

Avoid wrapping external MSG91 API calls inside DB transactions. Call provider first, then persist provider result. For verification flows, validate DB state first, call provider, then update DB in a transaction.

---

## 17. Audit Events

If `activity_logs` is available, emit these events:

| Event Code | Subject | Notes |
|---|---|---|
| `AUTH_OTP_REQUESTED` | `USER` or `PHONE` | Avoid storing raw OTP. |
| `AUTH_LOGIN_SUCCESS` | `USER` | Include platform/device metadata. |
| `AUTH_LOGIN_FAILED` | `USER` or `EMAIL` | Do not expose sensitive data. |
| `AUTH_ADMIN_PASSWORD_VERIFIED` | `USER` | Admin password step passed. |
| `AUTH_ADMIN_2FA_COMPLETED` | `USER` | Admin OTP completed. |
| `AUTH_TOKEN_REFRESHED` | `SESSION` | Session refreshed. |
| `AUTH_LOGOUT` | `SESSION` | Current session revoked. |
| `AUTH_LOGOUT_ALL` | `USER` | All sessions revoked. |
| `AUTH_PASSWORD_CHANGED` | `USER` | Admin/staff password changed. |
| `AUTH_ACCOUNT_LOCKED` | `USER` | Password failure lock. |

---

## 18. Open Decisions

| Decision | Recommendation |
|---|---|
| Should patient and therapist share same OTP endpoints? | Yes. Use `intended_role` and backend role validation. |
| Should new therapist users be auto-created from OTP verify? | Yes. But later they will have to create their profile and get verified to get access to new patient requests. |
| Should admin web use cookies or return tokens in body? | Prefer HTTP-only secure cookies for browser admin panel. For MVP, response-body tokens are acceptable if frontend stores them safely. |
| Should refresh token expiry be 7 days or 30 days? | Start with 7 days for MVP; extend later if UX requires. |
| Should permissions be embedded in JWT? | Prefer roles in JWT; load permissions from cache/DB in middleware to avoid stale permissions. |

---

## 19. Intern Implementation Checklist

- [ ] Create DTOs for all request/response bodies.
- [ ] Implement phone/email normalization utilities.
- [ ] Implement MSG91 provider interface.
- [ ] Implement OTP request endpoint.
- [ ] Implement OTP verify endpoint.
- [ ] Implement admin password login endpoint.
- [ ] Implement admin OTP verify endpoint.
- [ ] Implement JWT access token generation and validation.
- [ ] Implement refresh token generation, hashing, storage, and rotation.
- [ ] Implement logout current session (`POST /api/v1/auth/logout`).
- [ ] Implement admin password change endpoint.
- [ ] Add Redis rate limit middleware/service.
- [ ] Add unit tests for auth service.
- [ ] Add integration tests for login flows.
- [ ] Ensure logs never print OTP/password/token values.

> **Note:** Session listing, individual session revocation, and logout-all are implemented in the **User Account Module** (`internal/useraccount/`), not here.

---

## 20. Testing Scenarios

| Scenario | Expected Result |
|---|---|
| New patient requests OTP and verifies successfully | User created, PATIENT role assigned, session created. |
| Existing patient verifies OTP | Existing user reused, session created. |
| Inactive user verifies OTP | Login blocked. |
| Wrong OTP entered 3 times | OTP attempt marked failed. |
| Expired OTP used | Request rejected. |
| Admin enters wrong password 5 times | Account temporarily locked. |
| Admin password valid but OTP invalid | Session not created. |
| Admin completes password + OTP | Session created with `PASSWORD_PLUS_OTP`. |
| Refresh token used successfully | New access token and rotated refresh token returned. |
| Revoked refresh token used | Request rejected. |
| Logout current session | Current session revoked. |
| Logout all | All user sessions revoked. |
| Password changed | Password hash updated; other sessions revoked. |

---

## 21. Final Notes

The Auth Module should stay small, secure, and stable. It should only handle identity verification, token/session lifecycle, and authentication security. Profile management, admin user management, RBAC management, and business workflows should remain in their respective modules.
