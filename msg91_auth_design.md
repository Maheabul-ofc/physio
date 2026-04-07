# MSG91 + Redis Authentication System Design
### For: `physio-backend` (Go + Gin + PostgreSQL)

---

## High-Level Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        AUTHENTICATION FLOW                              │
│                                                                         │
│  Mobile App          Backend (Go/Gin)        MSG91          Redis       DB │
│  ──────────          ──────────────────      ─────          ─────       ── │
│                                                                         │
│  STEP 1 — Send OTP                                                      │
│  ┌──────────┐                                                           │
│  │ User enters│──POST /auth/otp/send──▶┌──────────┐                    │
│  │  phone #  │   { phone: "+91..." }   │ Validate │                    │
│  └──────────┘                          │  phone   │                    │
│                                        └────┬─────┘                    │
│                                             │ Check rate limit         │
│                                             ▼                          │
│                                        ┌──────────┐  GET rate:+91...   │
│                                        │  Redis   │◀──────────────────▶│
│                                        │  Check   │  (max 5 req/hour)  │
│                                        └────┬─────┘                    │
│                                             │ OK                       │
│                                             ▼                          │
│                                        ┌──────────┐  POST /otp/send    │
│                                        │  Call    │──────────────────▶ │
│                                        │  MSG91   │  ◀── { type,       │
│                                        │   API    │       requestId }  │
│                                        └────┬─────┘                    │
│                                             │ Store OTP metadata       │
│                                             ▼                          │
│                                        ┌──────────┐  SET otp:+91...    │
│                                        │  Store   │──────────────────▶ │
│                                        │  in Redis│   TTL = 5 min      │
│                                        └────┬─────┘                    │
│  ◀── 200 OK { message: "OTP sent" } ───────┘                           │
│                                                                         │
│  STEP 2 — Verify OTP                                                    │
│  ┌──────────┐                                                           │
│  │ User types │──POST /auth/otp/verify─▶┌──────────┐                  │
│  │    OTP    │  { phone, otp }          │ Get from │                   │
│  └──────────┘                           │  Redis   │                   │
│                                         └────┬─────┘                   │
│                                              │ Check attempts          │
│                                              ▼                         │
│                                         ┌──────────┐  Verify OTP via  │
│                                         │  MSG91   │──────────────────▶│
│                                         │  Verify  │  API or compare  │
│                                         │   API    │  stored OTP       │
│                                         └────┬─────┘                   │
│                                              │ Valid!                  │
│                                              ▼                         │
│                                         ┌──────────┐  SELECT/INSERT   │
│                                         │Find or   │─────────────────▶ │
│                                         │Create    │◀── User record    │
│                                         │  User    │                   │
│                                         └────┬─────┘                   │
│                                              │ Sign JWT                │
│                                              ▼                         │
│  ◀── 200 OK ────────────────────────── Sign & return JWT               │
│        { token, user }             + Set HttpOnly cookie               │
│                                                                         │
│  STEP 3 — Protected Requests                                            │
│  ┌──────────┐                                                           │
│  │ API call  │──Bearer token / cookie──▶┌──────────┐                  │
│  │ with JWT  │                          │   JWT    │                   │
│  └──────────┘                           │  Verify  │                   │
│                                         │Middleware│                   │
│                                         └────┬─────┘                   │
│                                              │ Load user from DB       │
│                                              ▼                         │
│                                         Protected Handler              │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Part 1 — Complete Authentication Flow (Step by Step)

### Phase A: Sending an OTP

**Step 1** — User opens the app and enters their phone number (e.g., `+919876543210`).

**Step 2** — The mobile app calls:
```
POST /api/auth/otp/send
Body: { "phone": "+919876543210", "role": "PATIENT" }
```

**Step 3** — The backend receives the request and:
1. Validates that `phone` is a valid E.164 format (e.g., `+91` followed by 10 digits)
2. Validates that `role` is one of `PATIENT`, `THERAPIST`
3. Checks **Redis rate limiting** — has this number requested an OTP more than 5 times in the last hour?
   - If yes → return `429 Too Many Requests`
   - If no → continue

**Step 4** — Backend calls the **MSG91 Send OTP API**:
```
POST https://control.msg91.com/api/v5/otp
Headers: authkey: YOUR_MSG91_AUTHKEY
Body: {
  "template_id": "YOUR_TEMPLATE_ID",
  "mobile": "919876543210",   ← no leading +
  "otp_length": 6,
  "otp_expiry": 5             ← minutes
}
```

**Step 5** — MSG91 generates the OTP internally, sends the SMS, and returns:
```json
{ "type": "success", "request_id": "3c2b1a..." }
```

**Step 6** — Backend stores in Redis:
```
Key:   otp:+919876543210
Value: { "requestId": "3c2b1a...", "attempts": 0 }
TTL:   300 seconds (5 minutes)
```

**Step 7** — Backend increments the rate-limit counter in Redis:
```
Key:   rate:+919876543210
Value: 3   (incremented)
TTL:   3600 seconds (1 hour, only set on first request)
```

**Step 8** — Backend responds to the mobile app:
```json
{ "message": "OTP sent successfully" }
```

---

### Phase B: Verifying the OTP

**Step 1** — User enters the 6-digit OTP in the app.

**Step 2** — The app calls:
```
POST /api/auth/otp/verify
Body: { "phone": "+919876543210", "otp": "483920", "role": "PATIENT" }
```

**Step 3** — Backend:
1. Fetches `otp:+919876543210` from Redis
2. If key doesn't exist → OTP has **expired** → return `410 Gone`
3. Checks `attempts` field — if ≥ 5 → **brute force protection** → return `429`
4. Increments attempt counter in Redis (prevents parallel brute force)

**Step 4** — Backend calls **MSG91 Verify OTP API**:
```
GET https://control.msg91.com/api/v5/otp/verify
  ?mobile=919876543210
  &otp=483920
Headers: authkey: YOUR_MSG91_AUTHKEY
```

MSG91 responds with:
```json
{ "type": "success", "message": "OTP verified successfully" }
```
or
```json
{ "type": "error", "message": "OTP not matched" }
```

**Step 5** — If OTP is valid:
- Delete the Redis key: `DEL otp:+919876543210`
- Also delete rate-limit key (optional, or let it expire naturally)
- Proceed to **find or create the user** in PostgreSQL

**Step 6** — Database operation (upsert):
```sql
INSERT INTO users (phone, role)
VALUES ('+919876543210', 'PATIENT')
ON CONFLICT (phone)
  DO UPDATE SET last_login_at = NOW()
RETURNING id, phone, role, name, is_active, created_at;
```

**Step 7** — Generate a **JWT token**:
```json
{
  "sub": "user-uuid-here",
  "phone": "+919876543210",
  "role": "PATIENT",
  "iat": 1712500000,
  "exp": 1712586400   ← 24 hours from now
}
```
Signed with a secret from environment variables using `HS256`.

**Step 8** — Return response:
```json
{
  "token": "eyJhbGci...",
  "user": {
    "id": "abc-123",
    "phone": "+919876543210",
    "role": "PATIENT",
    "name": null,
    "is_new": true
  }
}
```
> **`is_new: true`** tells the mobile app to show the profile setup screen.
> The token is also set as an **HttpOnly cookie** for web clients.

---

### Phase C: Resending an OTP

```
POST /api/auth/otp/resend
Body: { "phone": "+919876543210" }
```

**Logic:**
1. Check rate limit in Redis — same as `send`
2. Delete old Redis OTP key (if it exists)
3. Call MSG91 Resend API:
   ```
   POST https://control.msg91.com/api/v5/otp/retry
   Body: { "mobile": "919876543210", "retrytype": "text" }
   ```
4. Store new OTP metadata in Redis with fresh 5-minute TTL
5. Respond with `{ "message": "OTP resent" }`

---

## Part 2 — MSG91 Integration Details

### What is MSG91?
MSG91 is an Indian SMS gateway that handles OTP generation, delivery, and verification. You never store the raw OTP on your server — MSG91 manages that securely.

### Key Concepts

| Concept | Explanation |
|---|---|
| `authkey` | Your MSG91 secret API key (put in `.env`, never hardcode) |
| `template_id` | A DLT-approved SMS template registered on MSG91 dashboard |
| `request_id` | A unique ID returned by MSG91 when OTP is sent — used for verification |
| `otp_expiry` | How many minutes the OTP is valid on MSG91's side |
| E.164 format | Phone numbers must be like `919876543210` (no `+`, with country code) |

### Send OTP — API Call
```
POST https://control.msg91.com/api/v5/otp
Content-Type: application/json
authkey: {{MSG91_AUTH_KEY}}

{
  "template_id": "{{TEMPLATE_ID}}",
  "mobile":      "919876543210",
  "otp_length":   6,
  "otp_expiry":   5,
  "otp":          ""    ← leave empty; MSG91 auto-generates
}
```

**Successful response from MSG91:**
```json
{
  "type": "success",
  "request_id": "3c2b1a9e8f7d6c5b"
}
```

### Verify OTP — API Call
```
GET https://control.msg91.com/api/v5/otp/verify
    ?mobile=919876543210&otp=483920
authkey: {{MSG91_AUTH_KEY}}
```

**Success:**
```json
{ "type": "success", "message": "OTP verified successfully" }
```
**Failure:**
```json
{ "type": "error", "message": "OTP not matched" }
```

### Resend OTP — API Call
```
POST https://control.msg91.com/api/v5/otp/retry
authkey: {{MSG91_AUTH_KEY}}

{ "mobile": "919876543210", "retrytype": "text" }
```

---

## Part 3 — Redis Usage

### Why Redis?
Redis is an in-memory key-value store. It's perfect for:
- **Temporary data** (OTPs, which expire after 5 minutes)
- **Fast lookups** (checking rate limits on every request)
- **Automatic expiry** via TTL (Time To Live)

Think of Redis like a whiteboard that automatically erases itself after a set time.

### Key Structure

#### 1. OTP Metadata Key
```
Key:    otp:{phone}
Value:  JSON string
TTL:    300 seconds (5 minutes)

Example:
  Key:   otp:+919876543210
  Value: {"requestId":"3c2b1a...", "attempts":0, "role":"PATIENT"}
  TTL:   298 (counting down)
```

#### 2. Rate Limiting Key
```
Key:    rate:{phone}
Value:  integer (number of OTP requests)
TTL:    3600 seconds (1 hour)

Example:
  Key:   rate:+919876543210
  Value: 3
  TTL:   2945
```

#### 3. Blocklist Key (optional, for banned users)
```
Key:    blocked:{phone}
Value:  "1"
TTL:    86400 seconds (24 hours)
```

### How Each Feature Uses Redis

#### OTP Validation
```
// When user submits OTP:
data = Redis.GET("otp:+91...")   // returns JSON or nil
if data == nil → OTP expired
if data.attempts >= 5 → too many tries
Redis.INCR("otp:+91...attempts")  // increment attempt count
// (call MSG91 to actually verify the OTP value)
if verified → Redis.DEL("otp:+91...")  // clean up
```

#### Rate Limiting (prevent OTP spam)
```
// When user requests OTP:
count = Redis.GET("rate:+91...")
if count >= 5 → reject with 429

// If allowed:
Redis.INCR("rate:+91...")
if count == 0 → Redis.EXPIRE("rate:+91...", 3600)  // set 1hr window on first req
```

#### Brute Force Protection
```
// After each failed OTP attempt:
Redis.JSON.SET("otp:+91...", "$.attempts", attempts+1)

// When attempts >= 5:
→ Return 429, tell user to request a new OTP
→ Optionally: Redis.SET("blocked:+91...", "1", EX 86400)
```

---

## Part 4 — Backend Flow (Go + Gin)

### New File Structure (additions to existing project)

```
internal/
├── handler/
│   └── auth_handler.go          ← REPLACE existing (remove Firebase)
├── service/
│   └── auth_service.go          ← REPLACE existing
├── repository/
│   ├── user_repository.go       ← MODIFY (update interface)
│   └── user_repository_impl.go  ← MODIFY (use phone not firebase_uid)
├── infrastructure/
│   ├── msg91/
│   │   └── client.go            ← NEW
│   └── redis/
│       └── client.go            ← NEW
└── middleware/
    └── auth_middleware.go       ← REPLACE (JWT instead of Firebase)
```

### API Endpoints

| Method | Path | Description | Auth Required |
|---|---|---|---|
| `POST` | `/api/auth/otp/send` | Send OTP to phone number | No |
| `POST` | `/api/auth/otp/verify` | Verify OTP and get JWT | No |
| `POST` | `/api/auth/otp/resend` | Resend OTP | No |
| `GET` | `/api/patient/me` | Get current patient | ✅ JWT |
| `GET` | `/api/therapist/me` | Get current therapist | ✅ JWT |
| `POST` | `/api/auth/logout` | Clear cookie / invalidate token | ✅ JWT |

---

### Code: MSG91 Client

```go
// internal/infrastructure/msg91/client.go
package msg91

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
)

const (
    baseURL = "https://control.msg91.com/api/v5"
)

type Client struct {
    authKey    string
    templateID string
    httpClient *http.Client
}

func NewClient() *Client {
    return &Client{
        authKey:    os.Getenv("MSG91_AUTH_KEY"),
        templateID: os.Getenv("MSG91_TEMPLATE_ID"),
        httpClient: &http.Client{},
    }
}

type SendOTPRequest struct {
    TemplateID string `json:"template_id"`
    Mobile     string `json:"mobile"`
    OTPLength  int    `json:"otp_length"`
    OTPExpiry  int    `json:"otp_expiry"`
}

type MSG91Response struct {
    Type      string `json:"type"`
    RequestID string `json:"request_id"`
    Message   string `json:"message"`
}

// SendOTP sends an OTP to the given mobile number (without leading +)
func (c *Client) SendOTP(mobile string) (*MSG91Response, error) {
    payload := SendOTPRequest{
        TemplateID: c.templateID,
        Mobile:     mobile,
        OTPLength:  6,
        OTPExpiry:  5,
    }

    body, _ := json.Marshal(payload)
    req, _ := http.NewRequest("POST", baseURL+"/otp", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("authkey", c.authKey)

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("msg91 send failed: %w", err)
    }
    defer resp.Body.Close()

    var result MSG91Response
    json.NewDecoder(resp.Body).Decode(&result)
    return &result, nil
}

// VerifyOTP checks the OTP entered by the user against MSG91
func (c *Client) VerifyOTP(mobile, otp string) (bool, error) {
    url := fmt.Sprintf("%s/otp/verify?mobile=%s&otp=%s", baseURL, mobile, otp)
    req, _ := http.NewRequest("GET", url, nil)
    req.Header.Set("authkey", c.authKey)

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return false, fmt.Errorf("msg91 verify failed: %w", err)
    }
    defer resp.Body.Close()

    var result MSG91Response
    json.NewDecoder(resp.Body).Decode(&result)
    return result.Type == "success", nil
}
```

---

### Code: Redis Client

```go
// internal/infrastructure/redis/client.go
package redisinfra

import (
    "context"
    "os"
    "time"

    "github.com/redis/go-redis/v9"
)

func NewClient() *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:     os.Getenv("REDIS_ADDR"), // e.g. "localhost:6379"
        Password: os.Getenv("REDIS_PASSWORD"),
        DB:       0,
    })
}

// OTP Key helpers
func OTPKey(phone string) string  { return "otp:" + phone }
func RateKey(phone string) string { return "rate:" + phone }

const (
    OTPExpiry  = 5 * time.Minute
    RateExpiry = 1 * time.Hour
    MaxOTPReqs = 5   // per hour
    MaxAttempts = 5  // per OTP
)
```

---

### Code: Auth Service

```go
// internal/service/auth_service.go
package service

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "time"

    "github.com/elvis902/physio-backend/internal/domain"
    "github.com/elvis902/physio-backend/internal/infrastructure/msg91"
    redisinfra "github.com/elvis902/physio-backend/internal/infrastructure/redis"
    "github.com/elvis902/physio-backend/internal/repository"
    goredis "github.com/redis/go-redis/v9"
)

var (
    ErrForbidden    = errors.New("forbidden")
    ErrOTPExpired   = errors.New("otp expired")
    ErrOTPInvalid   = errors.New("otp invalid")
    ErrRateLimited  = errors.New("too many requests")
    ErrMaxAttempts  = errors.New("max attempts exceeded")
)

type OTPMetadata struct {
    RequestID string `json:"requestId"`
    Attempts  int    `json:"attempts"`
    Role      string `json:"role"`
}

type AuthService interface {
    SendOTP(ctx context.Context, phone, role string) error
    VerifyOTP(ctx context.Context, phone, otp, role string) (*domain.User, string, error)
    ResendOTP(ctx context.Context, phone string) error
}

type authService struct {
    userRepo    repository.UserRepository
    msg91Client *msg91.Client
    redis       *goredis.Client
    jwtSecret   string
}

func NewAuthService(
    userRepo repository.UserRepository,
    msg91Client *msg91.Client,
    redis *goredis.Client,
    jwtSecret string,
) AuthService {
    return &authService{
        userRepo:    userRepo,
        msg91Client: msg91Client,
        redis:       redis,
        jwtSecret:   jwtSecret,
    }
}

func (s *authService) SendOTP(ctx context.Context, phone, role string) error {
    // 1. Check rate limit
    rateKey := redisinfra.RateKey(phone)
    count, _ := s.redis.Get(ctx, rateKey).Int()
    if count >= redisinfra.MaxOTPReqs {
        return ErrRateLimited
    }

    // 2. Call MSG91 (strip leading + for MSG91 API)
    mobile := strings.TrimPrefix(phone, "+")
    result, err := s.msg91Client.SendOTP(mobile)
    if err != nil || result.Type != "success" {
        return fmt.Errorf("failed to send OTP: %w", err)
    }

    // 3. Store metadata in Redis
    meta := OTPMetadata{RequestID: result.RequestID, Attempts: 0, Role: role}
    metaJSON, _ := json.Marshal(meta)
    s.redis.Set(ctx, redisinfra.OTPKey(phone), metaJSON, redisinfra.OTPExpiry)

    // 4. Increment rate limit counter
    pipe := s.redis.Pipeline()
    pipe.Incr(ctx, rateKey)
    pipe.Expire(ctx, rateKey, redisinfra.RateExpiry) // only extends if key exists
    pipe.Exec(ctx)
    // Use SetNX + Expire to set TTL only on first request:
    s.redis.SetNX(ctx, rateKey+"_init", "1", redisinfra.RateExpiry)

    return nil
}

func (s *authService) VerifyOTP(ctx context.Context, phone, otp, role string) (*domain.User, string, error) {
    // 1. Get OTP metadata from Redis
    otpKey := redisinfra.OTPKey(phone)
    raw, err := s.redis.Get(ctx, otpKey).Bytes()
    if err == goredis.Nil {
        return nil, "", ErrOTPExpired
    }

    var meta OTPMetadata
    json.Unmarshal(raw, &meta)

    // 2. Check brute force attempts
    if meta.Attempts >= redisinfra.MaxAttempts {
        return nil, "", ErrMaxAttempts
    }

    // 3. Increment attempts BEFORE verifying (prevents race conditions)
    meta.Attempts++
    updated, _ := json.Marshal(meta)
    ttl, _ := s.redis.TTL(ctx, otpKey).Result()
    s.redis.Set(ctx, otpKey, updated, ttl) // preserve remaining TTL

    // 4. Verify via MSG91
    mobile := strings.TrimPrefix(phone, "+")
    valid, err := s.msg91Client.VerifyOTP(mobile, otp)
    if err != nil {
        return nil, "", fmt.Errorf("verification service error: %w", err)
    }
    if !valid {
        return nil, "", ErrOTPInvalid
    }

    // 5. Clean up Redis on success
    s.redis.Del(ctx, otpKey)

    // 6. Find or create user in DB
    domainRole := domain.Role(role)
    user, err := s.userRepo.FindOrCreateByPhone(ctx, phone, domainRole)
    if err != nil {
        return nil, "", err
    }

    // 7. Generate JWT
    token, err := generateJWT(user, s.jwtSecret)
    if err != nil {
        return nil, "", err
    }

    return user, token, nil
}

func (s *authService) ResendOTP(ctx context.Context, phone string) error {
    // Clean old OTP key so retry starts fresh
    s.redis.Del(ctx, redisinfra.OTPKey(phone))
    // Use same SendOTP logic
    return s.SendOTP(ctx, phone, "") // role is preserved in a fresh send
}
```

---

### Code: JWT Generation & Validation

```go
// internal/infrastructure/jwt/jwt.go
package jwtutil

import (
    "errors"
    "os"
    "time"

    "github.com/elvis902/physio-backend/internal/domain"
    "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
    UserID string      `json:"sub"`
    Phone  string      `json:"phone"`
    Role   domain.Role `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(user *domain.User) (string, error) {
    secret := os.Getenv("JWT_SECRET")
    claims := Claims{
        UserID: user.ID,
        Phone:  user.Phone,
        Role:   user.Role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func ValidateToken(tokenStr string) (*Claims, error) {
    secret := os.Getenv("JWT_SECRET")
    token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("unexpected signing method")
        }
        return []byte(secret), nil
    })
    if err != nil || !token.Valid {
        return nil, errors.New("invalid token")
    }
    return token.Claims.(*Claims), nil
}
```

---

### Code: Auth Handler

```go
// internal/handler/auth_handler.go
package handler

import (
    "errors"
    "net/http"

    "github.com/elvis902/physio-backend/internal/service"
    "github.com/gin-gonic/gin"
)

type AuthHandler struct {
    authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
    return &AuthHandler{authService: authService}
}

type sendOTPRequest struct {
    Phone string `json:"phone" binding:"required"`
    Role  string `json:"role"  binding:"required,oneof=PATIENT THERAPIST"`
}

type verifyOTPRequest struct {
    Phone string `json:"phone" binding:"required"`
    OTP   string `json:"otp"   binding:"required,len=6"`
    Role  string `json:"role"  binding:"required,oneof=PATIENT THERAPIST"`
}

// POST /api/auth/otp/send
func (h *AuthHandler) SendOTP(c *gin.Context) {
    var req sendOTPRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := h.authService.SendOTP(c.Request.Context(), req.Phone, req.Role)
    if err != nil {
        if errors.Is(err, service.ErrRateLimited) {
            c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many OTP requests, try again later"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to send OTP"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "OTP sent successfully"})
}

// POST /api/auth/otp/verify
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
    var req verifyOTPRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user, token, err := h.authService.VerifyOTP(c.Request.Context(), req.Phone, req.OTP, req.Role)
    if err != nil {
        switch {
        case errors.Is(err, service.ErrOTPExpired):
            c.JSON(http.StatusGone, gin.H{"error": "OTP has expired, please request a new one"})
        case errors.Is(err, service.ErrOTPInvalid):
            c.JSON(http.StatusUnauthorized, gin.H{"error": "incorrect OTP"})
        case errors.Is(err, service.ErrMaxAttempts):
            c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many incorrect attempts, request a new OTP"})
        default:
            c.JSON(http.StatusInternalServerError, gin.H{"error": "verification failed"})
        }
        return
    }

    // Set HttpOnly cookie for web clients
    c.SetCookie("session", token, 86400, "/", "", false, true)

    isNew := user.Name == nil // new users haven't set their name yet
    c.JSON(http.StatusOK, gin.H{
        "token": token,
        "user": gin.H{
            "id":     user.ID,
            "phone":  user.Phone,
            "role":   user.Role,
            "name":   user.Name,
            "is_new": isNew,
        },
    })
}

// POST /api/auth/otp/resend
func (h *AuthHandler) ResendOTP(c *gin.Context) {
    var req struct {
        Phone string `json:"phone" binding:"required"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.authService.ResendOTP(c.Request.Context(), req.Phone); err != nil {
        if errors.Is(err, service.ErrRateLimited) {
            c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many requests"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "resend failed"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "OTP resent"})
}

// POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
    c.SetCookie("session", "", -1, "/", "", false, true)
    c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
```

---

### Code: Updated Auth Middleware

```go
// internal/middleware/auth_middleware.go
package middleware

import (
    "net/http"
    "strings"

    jwtutil "github.com/elvis902/physio-backend/internal/infrastructure/jwt"
    "github.com/elvis902/physio-backend/internal/repository"
    "github.com/gin-gonic/gin"
)

const UserContextKey = "user"

func AuthMiddleware(userRepo repository.UserRepository) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Accept token from: 1) HttpOnly cookie  2) Authorization header
        tokenStr, _ := c.Cookie("session")
        if tokenStr == "" {
            header := c.GetHeader("Authorization")
            tokenStr = strings.TrimPrefix(header, "Bearer ")
        }

        if tokenStr == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
            return
        }

        claims, err := jwtutil.ValidateToken(tokenStr)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
            return
        }

        // Load fresh user from DB (ensures is_active, role are current)
        user, err := userRepo.GetByID(c.Request.Context(), claims.UserID)
        if err != nil || !user.IsActive {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "user not found or inactive"})
            return
        }

        c.Set(UserContextKey, user)
        c.Next()
    }
}
```

---

## Part 5 — Database Design

### Current `users` Table (with Firebase)
```sql
id           UUID PRIMARY KEY
firebase_uid VARCHAR UNIQUE   ← ❌ Remove this
phone        VARCHAR
email        VARCHAR
...
```

### New `users` Table (MSG91-based)
```sql
CREATE TABLE users (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    phone           VARCHAR(20) NOT NULL UNIQUE,  -- E.164 e.g. +919876543210
    role            VARCHAR(20) NOT NULL CHECK (role IN ('PATIENT','THERAPIST','ADMIN')),
    name            VARCHAR(100),                  -- null until profile setup
    email           VARCHAR(255),
    gender          VARCHAR(10),
    profile_pic_url TEXT,
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_phone ON users(phone);
CREATE INDEX idx_users_role  ON users(role);
```

**Key change:** `firebase_uid` is removed. `phone` is now the unique identifier.

### Updated `UserRepository` Interface
```go
type UserRepository interface {
    GetByID(ctx context.Context, id string) (*domain.User, error)
    GetByPhone(ctx context.Context, phone string) (*domain.User, error)
    FindOrCreateByPhone(ctx context.Context, phone string, role domain.Role) (*domain.User, error)
    UpdateProfile(ctx context.Context, id string, name, gender *string) (*domain.User, error)
}
```

### Updated `domain/user.go`
```go
type User struct {
    ID            string
    Phone         string
    Name          *string
    Email         *string
    Gender        *string
    ProfilePicURL *string
    Role          Role
    IsActive      bool
    LastLoginAt   *time.Time
    CreatedAt     time.Time
    UpdatedAt     time.Time
}
```

---

## Part 6 — Session / Token Handling

### After OTP Verification
1. A **JWT (JSON Web Token)** is signed with your server's `JWT_SECRET`
2. It contains: `user_id`, `phone`, `role`, `issued_at`, `expires_at`
3. The token is sent back **two ways**:
   - In the **JSON response body** → for mobile apps (stored in device secure storage)
   - As an **HttpOnly cookie** (`session`) → for web browsers (auto-sent on every request)

### Token Lifecycle
```
[OTP Verified]
     │
     ▼
[JWT created, expires in 24h]
     │
     ├──▶ Mobile app: stores in SecureStorage/Keychain
     │    Sends as: Authorization: Bearer <token>
     │
     └──▶ Web browser: stored in HttpOnly cookie
          Sent automatically by browser on every request
     │
     ▼
[Middleware validates JWT signature + expiry on every request]
     │
     ▼
[Loads user from DB — confirms user still active + correct role]
     │
     ▼
[Handler executes]
```

### Token Refresh Strategy
> Since tokens expire in 24 hours, the mobile app should:
> - On 401 response → prompt user to re-authenticate with OTP
> - For seamless UX: implement a **refresh token** pattern (optional advanced feature)

### Where NOT to Store Tokens (Security)
| Storage | Mobile | Web |
|---|---|---|
| ✅ SecureStorage / Keychain | Mobile | — |
| ✅ HttpOnly Cookie | — | Web |
| ❌ localStorage | — | Never (XSS vulnerable) |
| ❌ sessionStorage | — | Never (XSS vulnerable) |
| ❌ In-memory only | Clears on app restart | — |

---

## Part 7 — Middleware & Route Protection

### How the Middleware Chain Works
```
Request → CORSMiddleware → AuthMiddleware → RequireRole → Handler
```

**AuthMiddleware** (runs first):
1. Extracts token from cookie or `Authorization` header
2. Validates JWT signature and expiry
3. Loads user from database
4. Attaches user to Gin context: `c.Set("user", user)`

**RequireRole** (runs after AuthMiddleware):
1. Reads user from context
2. Checks if `user.Role == expected role`
3. Returns 403 if role doesn't match

### Route Setup
```go
// Public routes — no middleware
auth := r.Group("/api/auth")
{
    auth.POST("/otp/send",   authHandler.SendOTP)
    auth.POST("/otp/verify", authHandler.VerifyOTP)
    auth.POST("/otp/resend", authHandler.ResendOTP)
    auth.POST("/logout",     authHandler.Logout)
}

// Protected — JWT required
protected := r.Group("/api")
protected.Use(middleware.AuthMiddleware(userRepo))
{
    // Patient-only routes
    patient := protected.Group("/patient")
    patient.Use(middleware.RequireRole(domain.RolePatient))
    {
        patient.GET("/me", patientHandler.Me)
        patient.PUT("/profile", patientHandler.UpdateProfile)
        // ... booking routes etc.
    }

    // Therapist-only routes
    therapist := protected.Group("/therapist")
    therapist.Use(middleware.RequireRole(domain.RoleTherapist))
    {
        therapist.GET("/me", therapistHandler.Me)
    }

    // Admin-only routes
    admin := protected.Group("/admin")
    admin.Use(middleware.RequireRole(domain.RoleAdmin))
    {
        admin.GET("/me", adminHandler.Me)
    }
}
```

---

## Part 8 — Security Best Practices

### OTP Security
| Practice | Implementation |
|---|---|
| OTP Expiry | 5 minutes TTL via Redis + MSG91 side |
| OTP Length | 6 digits (1,000,000 combinations) |
| Rate Limiting | Max 5 OTP requests per phone per hour |
| Max Attempts | Max 5 wrong guesses before OTP is invalidated |
| No raw OTP stored | MSG91 manages the OTP; we only store `requestId` |

### JWT Security
| Practice | Implementation |
|---|---|
| Strong secret | Min 32-char random string in `JWT_SECRET` env var |
| Short expiry | 24 hours for access tokens |
| HttpOnly cookie | Prevents JavaScript XSS attacks on web |
| Signature check | Every request validates HMAC-SHA256 signature |
| Role in claims | Role is embedded and checked on every request |

### Rate Limiting Details
```
OTP Request Rate Limit:
  └── Key: rate:{phone}
  └── Max: 5 requests per hour
  └── Blocked: 429 Too Many Requests returned

OTP Attempt Rate Limit:
  └── Key: otp:{phone} → attempts field
  └── Max: 5 wrong attempts per OTP
  └── Blocked: 429 + must request new OTP

Global IP Rate Limit (recommended addition):
  └── Use Gin middleware: github.com/ulule/limiter
  └── Max: 20 req/min per IP to /api/auth/* endpoints
```

### Environment Variables Required
```bash
# .env
MSG91_AUTH_KEY=your_msg91_authkey_here
MSG91_TEMPLATE_ID=your_dlt_template_id_here
JWT_SECRET=minimum-32-character-random-secret-here
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
DATABASE_URL=postgres://user:password@localhost:5432/physio
```

---

## Part 9 — Error Handling Reference

| Scenario | HTTP Status | Error Message | Redis Action |
|---|---|---|---|
| OTP sent successfully | `200 OK` | `"OTP sent successfully"` | Store metadata |
| Invalid phone format | `400 Bad Request` | `"invalid phone number"` | None |
| Too many OTP requests | `429 Too Many Requests` | `"too many OTP requests, try again later"` | None |
| MSG91 API failure | `502 Bad Gateway` | `"failed to send OTP"` | None |
| OTP correct | `200 OK` | Token + user | Delete OTP key |
| OTP expired | `410 Gone` | `"OTP has expired, please request a new one"` | Key already gone |
| OTP wrong | `401 Unauthorized` | `"incorrect OTP"` | Increment attempts |
| Too many wrong attempts | `429 Too Many Requests` | `"too many attempts, request new OTP"` | Block further tries |
| No session cookie/token | `401 Unauthorized` | `"missing token"` | None |
| Expired JWT | `401 Unauthorized` | `"invalid or expired token"` | None |
| Wrong role | `403 Forbidden` | `"forbidden"` | None |
| User deactivated | `401 Unauthorized` | `"user not found or inactive"` | None |

---

## Part 10 — Firebase vs MSG91 Comparison

| Aspect | Firebase Auth (Current) | MSG91 + JWT (New) |
|---|---|---|
| **OTP sending** | Firebase sends the SMS | MSG91 sends the SMS |
| **OTP verification** | Firebase verifies client-side + you verify ID token | MSG91 or your backend verifies |
| **Token format** | Firebase ID Token (opaque JWT, verified via Firebase SDK) | Your own JWT (full control over claims) |
| **Token verification** | Calls Firebase SDK every request (network call possible) | Pure local JWT validation (fast, offline) |
| **User identity** | `firebase_uid` string | Your own PostgreSQL UUID |
| **Vendor lock-in** | High — everything goes through Firebase | None — you own the data and logic |
| **Cost** | Firebase free tier, then pay-per-use | MSG91 pay-per-SMS (very cheap in India) |
| **Redis required** | No | Yes (for rate limiting + OTP metadata) |
| **Migration** | Replace `firebase_uid` columns with `phone` as unique key | One-time migration script needed |
| **Offline token check** | No (Firebase SDK needed) | Yes (JWT is self-contained) |
| **Control** | Low (Firebase decides token lifetime) | Full (you set expiry, claims, signing key) |
| **DLT Compliance (India)** | Managed by Firebase | You register templates on MSG91/DLT |

> **Summary:** MSG91 + JWT gives you **full control**, **no vendor lock-in**, and **faster token validation**. The trade-off is slightly more code to write and maintain, and requiring Redis infrastructure.

---

## New Packages to Add

```bash
go get github.com/redis/go-redis/v9
go get github.com/golang-jwt/jwt/v5
```

Remove from `go.mod`:
```
firebase.google.com/go
cloud.google.com/go/...  (most of these become unused)
```

---

## Migration Checklist

- [ ] Register MSG91 account and get `authkey`
- [ ] Register a DLT-approved SMS template on MSG91
- [ ] Set up Redis instance (local or Redis Cloud)
- [ ] Add new env vars: `MSG91_AUTH_KEY`, `MSG91_TEMPLATE_ID`, `JWT_SECRET`, `REDIS_ADDR`
- [ ] Create migration to remove `firebase_uid` column, add `UNIQUE (phone)` index
- [ ] Implement `internal/infrastructure/msg91/client.go`
- [ ] Implement `internal/infrastructure/redis/client.go`
- [ ] Implement `internal/infrastructure/jwt/jwt.go`
- [ ] Replace `internal/service/auth_service.go`
- [ ] Replace `internal/handler/auth_handler.go`
- [ ] Replace `internal/middleware/auth_middleware.go`
- [ ] Update `internal/domain/user.go` (remove `FirebaseUID`)
- [ ] Update `internal/repository/user_repository.go` (update interface)
- [ ] Update `internal/repository/user_repository_impl.go` (use phone key)
- [ ] Update `internal/router/router.go` (new auth routes + wire Redis/MSG91)
- [ ] Update `cmd/server/main.go` (initialize Redis + MSG91 clients)
- [ ] Remove Firebase SDK dependencies from `go.mod`
- [ ] Test all endpoints end-to-end
