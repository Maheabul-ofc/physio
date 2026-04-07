# Authentication System Analysis — `physio-backend`

## Overview

This is a **Go (Gin)** backend that uses **Firebase Authentication** as its identity provider. It does **not** manage passwords itself — Firebase handles all OTP/phone-number sign-in on the client side. Once Firebase grants the client an **ID token**, the backend verifies that token and issues a **session cookie** for subsequent requests.

---

## 1. Complete Authentication Flow

### Step-by-step: Patient (same pattern for Therapist / Admin)

```
Mobile App                         Backend (Go/Gin)              Firebase Admin SDK
    |                                     |                              |
    |-- Phone number entered -----------> |                              |
    |   Firebase handles OTP via         |                              |
    |   firebase_auth on client          |                              |
    |<-- Firebase returns ID Token ------|                              |
    |                                     |                              |
    |-- POST /api/auth/patient/session -->|                              |
    |   { "id_token": "<firebase_jwt>" } |                              |
    |                                     |-- VerifyIDToken(idToken) --> |
    |                                     |<-- { uid, phone, claims } ---|
    |                                     |                              |
    |                                     |-- FindOrCreate user in DB    |
    |                                     |   (INSERT ... ON CONFLICT)   |
    |                                     |                              |
    |<-- 200 OK + Set-Cookie: session=<idToken>; HttpOnly                |
    |   { "id": "uuid", "role": "PATIENT" }                             |
    |                                     |                              |
    |-- GET /api/patient/me ------------> |                              |
    |   Cookie: session=<idToken>        |                              |
    |                                     |-- VerifyIDToken(idToken) --> |
    |                                     |<-- valid token               |
    |                                     |-- GetByFirebaseUID(uid)      |
    |                                     |<-- user from DB              |
    |<-- 200 OK { user data } -----------|                              |
```

### Steps summarized:

| # | Who | What |
|---|-----|-------|
| 1 | **Client** | Signs in via Firebase (phone OTP). Firebase returns a signed **ID token (JWT)**. |
| 2 | **Client** | Sends `POST /api/auth/{role}/session` with `{ "id_token": "..." }` in the JSON body. |
| 3 | **Handler** | Validates the JSON body — returns `400` if `id_token` is missing. |
| 4 | **Service** | Calls `firebase.AuthClient.VerifyIDToken()` — cryptographically validates the JWT against Firebase's public keys. |
| 5 | **Service** | Extracts `uid` and `phone_number` claim from the verified token. |
| 6 | **Repository** | Runs `INSERT ... ON CONFLICT (firebase_uid) DO UPDATE SET updated_at = NOW() RETURNING ...` — upserts the user. |
| 7 | **Handler** | Sets an **HTTP-only cookie** (`session=<idToken>`) with `MaxAge = 3600s (1 hour)`. |
| 8 | **Handler** | Returns `{ "id", "role" }` to the client. |

> **No traditional login page or password.** Firebase owns identity; the backend owns authorization.

---

## 2. Token / Session Creation, Storage & Validation

### What is stored in the cookie?
The raw **Firebase ID Token (a JWT)** is stored directly in the session cookie. It is **not** exchanged for a separate backend-issued token.

```go
// auth_handler.go
const sessionCookieName = "session"
const sessionCookieMaxAge = int(time.Hour / time.Second) // 3600 seconds

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
    c.SetCookie(
        "session",
        token,       // ← raw Firebase JWT
        3600,        // ← expires in 1 hour
        "/",         // ← all paths
        "",          // ← current domain
        false,       // ← Secure: NOT enforced yet (see weaknesses)
        true,        // ← HttpOnly: JS cannot read this cookie ✅
    )
}
```

### JWT Structure (Firebase ID Token)
Firebase ID Tokens are standard JWTs with these relevant claims:

```json
{
  "iss": "https://securetoken.google.com/<project-id>",
  "aud": "<project-id>",
  "sub": "<firebase-uid>",
  "uid": "<firebase-uid>",
  "phone_number": "+919876543210",
  "exp": 1712345678,   ← expires 1 hour after issue (Firebase default)
  "iat": 1712342078
}
```

### Validation on every protected request
The `AuthMiddleware` re-verifies the token **on every request**:

```go
// auth_middleware.go
token, err := firebase.AuthClient.VerifyIDToken(ctx, tokenString)
```

`VerifyIDToken` checks:
- **Signature** — verified against Firebase's public keys (fetched and cached by the SDK).
- **Expiry** (`exp` claim) — returns an error if the token has expired.
- **Audience** (`aud`) — must match your Firebase project ID.
- **Issuer** (`iss`) — must be `securetoken.google.com/<project>`.

---

## 3. Middleware & Route Guards

### Middleware Chain

```
Request
  └─► AuthMiddleware          → Reads cookie, verifies Firebase JWT, loads user from DB, sets in context
        └─► RequireRole(role) → Checks user.Role matches required role, aborts 403 otherwise
              └─► Handler     → Business logic
```

### `AuthMiddleware` ([auth_middleware.go](file:///c:/Users/banda/Desktop/physio-backend/internal/middleware/auth_middleware.go))

```go
func AuthMiddleware(userRepo repository.UserRepository) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Read cookie
        tokenString, err := c.Cookie("session")
        if err != nil || tokenString == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing session cookie"})
            return
        }

        // 2. Verify Firebase JWT (checks sig + expiry + aud + iss)
        token, err := firebase.AuthClient.VerifyIDToken(ctx, tokenString)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid or expired session"})
            return
        }

        // 3. Load internal user from DB by Firebase UID
        user, err := userRepo.GetByFirebaseUID(ctx, token.UID)
        if err != nil {
            c.AbortWithStatusJSON(401, gin.H{"error": "user not registered"})
            return
        }

        // 4. Attach user to Gin context for downstream use
        c.Set("user", user)
        c.Next()
    }
}
```

### `RequireRole` ([role_middleware.go](file:///c:/Users/banda/Desktop/physio-backend/internal/middleware/role_middleware.go))

```go
func RequireRole(role domain.Role) gin.HandlerFunc {
    return func(c *gin.Context) {
        user := c.Get("user").(*domain.User)
        if user.Role != role {
            c.AbortWithStatusJSON(403, gin.H{"error": "forbidden"})
            return
        }
        c.Next()
    }
}
```

### Route Protection Summary ([router.go](file:///c:/Users/banda/Desktop/physio-backend/internal/router/router.go))

| Route Group | Middleware Applied | Allowed Role |
|-------------|-------------------|-------------|
| `GET /health` | None | Public |
| `POST /api/auth/*` | None | Public |
| `GET /api/patient/*` | `AuthMiddleware` + `RequireRole(PATIENT)` | PATIENT |
| `GET /api/therapist/*` | `AuthMiddleware` + `RequireRole(THERAPIST)` | THERAPIST |
| `GET /api/admin/*` | `AuthMiddleware` + `RequireRole(ADMIN)` | ADMIN |

---

## 4. Database Schema — Users & Auth

### `users` table (built from migrations 001, 002, 012)

```sql
CREATE TYPE user_role AS ENUM ('PATIENT', 'THERAPIST', 'ADMIN');

CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),  -- internal ID
    firebase_uid    VARCHAR(128) UNIQUE NOT NULL,               -- Firebase's UID (the truth)
    phone           VARCHAR(20),                                -- from Firebase token claim
    email           VARCHAR(255) UNIQUE,                        -- optional
    role            user_role NOT NULL,                         -- PATIENT | THERAPIST | ADMIN
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,              -- soft disable
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Added via migrations:
    name            TEXT,                                        -- nullable until profile complete
    gender          TEXT,                                        -- nullable until profile complete
    profile_pic_url TEXT                                         -- nullable
);
```

### Key design decisions:
- **`firebase_uid` is the bridge** between Firebase identity and your internal DB record.
- **`id` (UUID)** is your internal primary key — exposed to clients, not `firebase_uid`.
- **Soft delete** via `is_active` — a disabled user can still login but therapist availability check (`CanAcceptBooking()`) respects it.
- **No passwords stored** — Firebase owns all credentials.

### Domain Model ([user.go](file:///c:/Users/banda/Desktop/physio-backend/internal/domain/user.go))

```go
type User struct {
    ID            string
    FirebaseUID   string
    Name          *string   // nil until set
    Phone         string
    Email         string
    Gender        *string   // nil until set
    ProfilePicURL *string   // nil until set
    Role          Role
    IsActive      bool
    CreatedAt     time.Time
    UpdatedAt     time.Time
}

func (u *User) CanAcceptBooking() bool {
    return u.Role == RoleTherapist && u.IsActive
}
```

---

## 5. Error & Edge Case Handling

| Scenario | Where caught | Response |
|----------|-------------|----------|
| Missing `id_token` in body | `auth_handler.go` — `ShouldBindJSON` fails | `400 Bad Request` `{"error": "id_token is required"}` |
| Invalid/malformed Firebase JWT | `auth_service.go` → `VerifyIDToken` error | `401 Unauthorized` `{"error": "invalid token"}` |
| **Expired** Firebase JWT | Firebase SDK checks `exp` claim in `VerifyIDToken` | `401 Unauthorized` `{"error": "invalid token"}` (login) or `{"error": "invalid or expired session"}` (middleware) |
| Token from wrong Firebase project | Firebase SDK checks `aud` + `iss` claims | `401 Unauthorized` |
| User not found in DB (patient/therapist) | `FindOrCreate` upserts — this cannot fail for new users | N/A — always inserts |
| Admin login — user not in DB at all | `auth_service.go` `CreateAdminSession` → `ErrForbidden` | `403 Forbidden` `{"error": "forbidden"}` |
| Admin login — user exists but wrong role | `auth_service.go` role check | `403 Forbidden` `{"error": "forbidden"}` |
| Missing session cookie on protected route | `auth_middleware.go` | `401 Unauthorized` `{"error": "missing session cookie"}` |
| Cookie present but user deleted from DB | `GetByFirebaseUID` returns error | `401 Unauthorized` `{"error": "user not registered"}` |
| Correct auth but wrong role for route | `RequireRole` middleware | `403 Forbidden` `{"error": "forbidden"}` |

### Admin vs Patient/Therapist flows — a critical difference:

```
Patient/Therapist login:
  Firebase JWT valid → FindOrCreate (auto-registers) → session set ✅

Admin login:
  Firebase JWT valid → GetByFirebaseUID → NOT FOUND? → 403 Forbidden
                                        → FOUND but role != ADMIN? → 403 Forbidden
                                        → FOUND and role == ADMIN → session set ✅
```

Admins must be **pre-provisioned** in the DB. They can never self-register.

---

## 6. Security Best Practices in Use

| Practice | Status | Detail |
|----------|--------|--------|
| **HttpOnly cookie** | ✅ Used | Prevents JavaScript from reading the session token — XSS cannot steal it |
| **Firebase JWT verification** | ✅ Used | Cryptographic signature check on every protected request |
| **Token expiry respected** | ✅ | Firebase tokens expire in 1 hour; `VerifyIDToken` enforces this |
| **No passwords stored** | ✅ | Firebase owns credentials; backend never sees raw passwords |
| **Role-based access control (RBAC)** | ✅ | `RequireRole` middleware prevents privilege escalation |
| **Admin pre-provisioning** | ✅ | Admins cannot self-register; must be manually added to DB |
| **CORS with `AllowCredentials`** | ✅ | Properly configured so cookies work cross-origin for the web portal |
| **UUID as internal ID** | ✅ | Not sequential integers — harder to enumerate users |
| **`is_active` flag** | ✅ | Soft-disable without data deletion |
| **Parameterized queries** | ✅ | All SQL uses `$1, $2` placeholders via `pgx` — no SQL injection risk |
| **`ShouldBindJSON` validation** | ✅ | `binding:"required"` enforces presence of `id_token` |

---

## 7. Weaknesses & Recommended Improvements

### 🔴 Critical

#### 1. `Secure` flag is `false` on the session cookie
```go
// auth_handler.go line 34
false, // secure — set to true in production (HTTPS only)  ← ⚠️ NOT done
```
The cookie can be transmitted over plain HTTP. An attacker on the same network can steal it.

**Fix:** Use an environment variable:
```go
secure := os.Getenv("APP_ENV") == "production"
c.SetCookie("session", token, sessionCookieMaxAge, "/", "", secure, true)
```

#### 2. Firebase ID Token stored raw in cookie (no server-side session)
The raw Firebase JWT is the cookie value. If the cookie is somehow read, the attacker has a full Firebase-valid token until it expires. There is no way to invalidate it server-side before the 1-hour expiry.

**Fix:** Issue a **short-lived opaque session token** stored in a `sessions` DB table, and map it to the Firebase UID server-side. On logout, delete the DB row — instantly invalidating the session.

> Note: Migration `000011_create_sessions.up.sql` already exists — this infrastructure is partially prepared but not yet wired into the auth flow.

#### 3. Logout does not invalidate the token
```go
// auth_handler.go
func (h *AuthHandler) Logout(c *gin.Context) {
    c.SetCookie("session", "", -1, ...) // clears client cookie
    // ← But the Firebase token is still valid for up to 1 hour!
}
```
**Fix:** After switching to a DB-backed session (see #2), logout = `DELETE FROM sessions WHERE token = ?`.

---

### 🟡 Medium

#### 4. `AuthMiddleware` uses `context.Background()` instead of `c.Request.Context()`
```go
// auth_middleware.go line 26
ctx := context.Background() // ← loses request deadline/cancellation
```
**Fix:**
```go
ctx := c.Request.Context()
```

#### 5. No `SameSite` attribute on the session cookie
Gin's `SetCookie` does not expose `SameSite`. Without it, the default is browser-dependent and may allow CSRF.

**Fix:** Use `c.Writer.Header().Add("Set-Cookie", ...)` with a raw cookie string to include `SameSite=Strict`:
```go
http.SetCookie(c.Writer, &http.Cookie{
    Name:     "session",
    Value:    token,
    MaxAge:   sessionCookieMaxAge,
    Path:     "/",
    HttpOnly: true,
    Secure:   true,
    SameSite: http.SameSiteStrictMode,
})
```

#### 6. Role conflict: `FindOrCreate` does not prevent role switching
If a user's Firebase UID already exists as a PATIENT and they call `/api/auth/therapist/session`, the `ON CONFLICT DO UPDATE SET updated_at = NOW()` clause does **not** update the role — their role stays PATIENT. This is correct behavior, but it's silent. A 403 with a clear message would be safer.

**Fix:** After upsert, check if returned `user.Role != expectedRole` and return `ErrForbidden`.

---

### 🟢 Minor / Improvements

#### 7. No rate limiting on auth endpoints
`/api/auth/*/session` is public and can be called repeatedly. A client could hammer Firebase token verification.

**Fix:** Add a rate-limiter middleware (e.g., `golang.org/x/time/rate` or `github.com/ulule/limiter`) on the `/api/auth` group.

#### 8. `firebase-service-account.json` inside the repo
```
internal/config/firebase-service-account.json  ← checked into source?
```
This file contains a private key that grants admin-level Firebase access. It must **never** be committed to version control.

**Fix:** Use an environment variable (`GOOGLE_APPLICATION_CREDENTIALS`) or mount the file as a secret in production.

#### 9. No structured logging of auth events
Failed logins, forbidden access attempts, and role mismatches are silently swallowed. Add structured logging (e.g., `slog` or `zap`) for security auditing.

---

## Summary Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                      CLIENT (Mobile/Web)                         │
│  1. Firebase phone OTP → receives ID Token (JWT, 1hr expiry)    │
└───────────────────────────────┬─────────────────────────────────┘
                                │ POST /api/auth/{role}/session
                                │ { "id_token": "..." }
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      AUTH HANDLER                                │
│  • Validates JSON body (binding:"required")                      │
│  • Calls AuthService.Create{Role}Session()                       │
└───────────────────────────────┬─────────────────────────────────┘
                                │
                                ▼
┌─────────────────────────────────────────────────────────────────┐
│                      AUTH SERVICE                                │
│  • firebase.AuthClient.VerifyIDToken() ← calls Firebase         │
│    Checks: signature, expiry, aud, iss                          │
│  • Extracts uid, phone_number from claims                        │
│  • Patient/Therapist: FindOrCreate in DB (upsert)               │
│  • Admin: GetByUID → must exist AND role==ADMIN                  │
└───────────────────────────────┬─────────────────────────────────┘
                                │
                                ▼
                    Set-Cookie: session=<idToken>
                    HttpOnly=true, MaxAge=3600
                                │
           ┌────────────────────┴────────────────────┐
           │          SUBSEQUENT REQUESTS             │
           │  Cookie: session=<idToken>               │
           │                                          │
           │  AuthMiddleware:                         │
           │    1. Read cookie                        │
           │    2. VerifyIDToken (re-verified)        │
           │    3. GetByFirebaseUID → load user       │
           │    4. c.Set("user", user)               │
           │                                          │
           │  RequireRole(PATIENT|THERAPIST|ADMIN):  │
           │    Check user.Role == required role      │
           │                                          │
           │  Handler: reads user from context        │
           └──────────────────────────────────────────┘
```
