# First-Time Login Guide

This guide walks through how to get the server running locally and how to authenticate as a **Patient**, **Therapist**, or **Admin** from scratch.

---

## Prerequisites

- Go 1.25+
- PostgreSQL running locally (database: `physioconnect`)
- [goose](https://github.com/pressly/goose) installed
- The `.env` file present at the project root (already included)

---

## 1. Run Migrations

Run all database migrations before starting the server:

```cmd
goose -dir internal/db/migrations postgres "postgres://postgres:postgres@localhost:5432/physioconnect?sslmode=disable" up
```

---

## 2. Start the Server

```cmd
go run cmd/api/main.go
```

Server starts on `http://localhost:8080`.

---

## 3. Environment Note — OTP Behavior

The `.env` file sets `APP_ENV=development`. In development mode the server uses a **mock OTP provider**. The OTP code is always:

```
123456
```

You do not need MSG91 credentials locally. In production (`APP_ENV=production`), real SMS OTPs are sent via MSG91.

---

## 4. Login as a Patient

Patient authentication is a two-step OTP flow.

### Step 1 — Request OTP

```
POST http://localhost:8080/api/v1/auth/otp/request
Content-Type: application/json
X-Device-ID: device-001
```

```json
{
  "phone_country_code": "+91",
  "phone_number": "9876543210",
  "intended_role": "PATIENT"
}
```

**Response:**
```json
{
  "success": true,
  "message": "OTP sent successfully",
  "data": {
    "otp_attempt_id": "<uuid>",
    "phone_e164_masked": "+919*****3210",
    "expires_in_seconds": 300,
    "resend_after_seconds": 60
  }
}
```

Copy the `otp_attempt_id` from the response.

---

### Step 2 — Verify OTP

```
POST http://localhost:8080/api/v1/auth/otp/verify
Content-Type: application/json
X-Device-ID: device-001
X-Platform: android
```

```json
{
  "otp_attempt_id": "<otp_attempt_id from step 1>",
  "otp_code": "123456",
  "intended_role": "PATIENT"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "<jwt>",
    "refresh_token": "<token>",
    "token_type": "Bearer",
    "expires_in_seconds": 86400,
    "refresh_expires_in_seconds": 604800,
    "session_id": "<uuid>",
    "user": {
      "id": "<uuid>",
      "phone_e164": "+919876543210",
      "primary_role": "patient",
      "roles": ["patient"],
      "is_new_user": true
    }
  }
}
```

> `is_new_user: true` on first login — the account is created automatically on OTP verification. No separate registration step needed.

Use the `access_token` as a Bearer token in the `Authorization` header for all subsequent requests:

```
Authorization: Bearer <access_token>
```

---

## 5. Login as a Therapist

The flow is identical to Patient login, but `intended_role` is `THERAPIST`.

### Step 1 — Request OTP

```
POST http://localhost:8080/api/v1/auth/otp/request
Content-Type: application/json
X-Device-ID: device-002
```

```json
{
  "phone_country_code": "+91",
  "phone_number": "9000000001",
  "intended_role": "THERAPIST"
}
```

Copy the `otp_attempt_id` from the response.

---

### Step 2 — Verify OTP

```
POST http://localhost:8080/api/v1/auth/otp/verify
Content-Type: application/json
X-Device-ID: device-002
X-Platform: android
```

```json
{
  "otp_attempt_id": "<otp_attempt_id from step 1>",
  "otp_code": "123456",
  "intended_role": "THERAPIST"
}
```

The response is the same shape as the patient response, with `primary_role: "therapist"`.

After login, the therapist must complete onboarding before accessing patient-facing features. See the [Therapist Onboarding](#therapist-onboarding-quick-reference) section below.

---

## 6. Login as an Admin

Admin login is a **three-step** flow: password → OTP challenge → session.

Admin accounts are **not created automatically**. You must seed one manually in the database first.

### Step 0 — Seed an Admin Account

Run this SQL directly in your `physioconnect` database:

```sql
-- 1. Insert the admin user (use a real phone number you can verify)
INSERT INTO users (
  phone_country_code, phone_number, phone_e164,
  email, primary_role, is_active, is_phone_verified
) VALUES (
  '+91', '9999999999', '+919999999999',
  'admin@example.com', 'admin', true, true
);

-- 2. Store the bcrypt password hash for "Admin@1234"
--    (this hash is for "Admin@1234" — change in production)
INSERT INTO password_credentials (user_id, password_hash)
VALUES (
  (SELECT id FROM users WHERE email = 'admin@example.com'),
  '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy'
);

-- 3. Seed the admin role (if not already seeded)
INSERT INTO roles (code, name, is_system_role)
VALUES ('admin', 'Admin', true)
ON CONFLICT (code) DO NOTHING;

-- 4. Assign the role
INSERT INTO user_roles (user_id, role_id)
VALUES (
  (SELECT id FROM users WHERE email = 'admin@example.com'),
  (SELECT id FROM roles WHERE code = 'admin')
);

-- 5. Create the admin profile
INSERT INTO admin_profiles (user_id, full_name, designation, status)
VALUES (
  (SELECT id FROM users WHERE email = 'admin@example.com'),
  'Super Admin', 'Administrator', 'active'
);
```

> The bcrypt hash above is for the password `Admin@1234`. To generate your own hash in Go:
> ```go
> hash, _ := bcrypt.GenerateFromPassword([]byte("YourPassword"), bcrypt.DefaultCost)
> fmt.Println(string(hash))
> ```

---

### Step 1 — Admin Login (Password)

```
POST http://localhost:8080/api/v1/auth/admin/login
Content-Type: application/json
X-Device-ID: admin-device-001
```

```json
{
  "email": "admin@example.com",
  "password": "Admin@1234"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Password verified. OTP sent to registered mobile number.",
  "data": {
    "auth_challenge_id": "<uuid>",
    "otp_attempt_id": "<uuid>",
    "phone_e164_masked": "+919*****9999",
    "expires_in_seconds": 300,
    "resend_after_seconds": 60
  }
}
```

Copy the `auth_challenge_id`.

---

### Step 2 — Admin OTP Verify

An OTP is sent to the admin's registered phone. In development the OTP is always `123456`.

```
POST http://localhost:8080/api/v1/auth/admin/otp/verify
Content-Type: application/json
X-Device-ID: admin-device-001
X-Platform: web
```

```json
{
  "auth_challenge_id": "<auth_challenge_id from step 1>",
  "otp_code": "123456"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Admin login successful",
  "data": {
    "access_token": "<jwt>",
    "refresh_token": "<token>",
    "token_type": "Bearer",
    "expires_in_seconds": 86400,
    "refresh_expires_in_seconds": 604800,
    "session_id": "<uuid>",
    "user": {
      "id": "<uuid>",
      "email": "admin@example.com",
      "primary_role": "admin",
      "roles": ["admin"]
    }
  }
}
```

Use the `access_token` as a Bearer token for all admin API calls.

---

## 7. Token Refresh

When the access token expires, use the refresh token to get a new one without logging in again:

```
POST http://localhost:8080/api/v1/auth/token/refresh
Content-Type: application/json
```

```json
{
  "refresh_token": "<refresh_token>"
}
```

Each refresh rotates the refresh token — store the new one from the response.

---

## 8. Logout

```
POST http://localhost:8080/api/v1/auth/logout
Authorization: Bearer <access_token>
```

This revokes the current session server-side.

---

## 9. Security Limits to Know

| Constraint | Value |
|---|---|
| OTP valid for | 5 minutes |
| OTP resend cooldown | 60 seconds |
| Max OTP verify attempts | 3 per attempt |
| OTP request rate limit | 3 requests per 10 minutes per phone |
| Admin login rate limit | 5 attempts per 15 minutes per email |
| Admin account lock threshold | 5 failed password attempts → locked 15 minutes |
| Access token TTL | 1440 minutes (24 hours) in dev `.env` |
| Refresh token TTL | 7 days |

---

## Therapist Onboarding Quick Reference

After logging in as a therapist, the account is new and needs onboarding before it can be used. All routes require `Authorization: Bearer <access_token>`.

| Step | Method | URL | Purpose |
|---|---|---|---|
| 1 | `PUT` | `/api/v1/therapist/profile` | Fill in personal and location details |
| 2 | `PUT` | `/api/v1/therapist/therapy-types` | Select therapy specialisations |
| 3 | `POST` | `/api/v1/files/upload` | Upload documents (returns `uploaded_file_id`) |
| 4 | `POST` | `/api/v1/therapist/documents` | Attach uploaded documents to your profile |
| 5 | `PUT` | `/api/v1/therapist/availability` | Set weekly availability windows |
| 6 | `POST` | `/api/v1/therapist/onboarding/submit` | Submit profile for admin review |
| — | `GET` | `/api/v1/therapist/onboarding/status` | Check current onboarding status |

After submission, an Admin must approve the profile via `POST /api/v1/admin/therapists/{therapist_profile_id}/approve`.

---

## Health Check

```
GET http://localhost:8080/health
```

Returns `200 OK` if the server and database are up.
