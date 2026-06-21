# Bug Report: Missing Migration for `therapist_commission_balances` Table

| Field       | Details                                      |
|-------------|----------------------------------------------|
| **ID**      | BUG-001                                      |
| **Date**    | 2026-06-22                                   |
| **Found By**| QA Testing — TC-GROUP-13                     |
| **Severity**| 🔴 Critical                                  |
| **Status**  | Open — Needs Migration File                  |

---

## Summary

The `POST /api/v1/admin/therapists/{therapist_profile_id}/approve` endpoint returns a
`500 Internal Server Error` for any therapist in `pending_review` status, making it
impossible to approve any therapist in any environment.

---

## Steps to Reproduce

1. Complete therapist onboarding (profile, therapy types, 3 documents, availability).
2. Submit the therapist profile for review:
   ```
   POST /api/v1/therapist/onboarding/submit
   ```
3. Attempt to approve the therapist as admin:
   ```
   POST /api/v1/admin/therapists/{therapist_profile_id}/approve
   Authorization: Bearer <admin_access_token>
   Body: { "review_note": "Verified." }
   ```

**Result:**
```json
{
  "success": false,
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Something went wrong. Please try again later.",
    "details": {}
  }
}
```

**Expected:**
```json
{
  "success": true,
  "data": {
    "onboarding_status": "approved",
    "operational_status": "active",
    "approved_at": "..."
  }
}
```

---

## Root Cause

The `AdminApproveByProfileID` function in
`internal/modules/therapist/repository.go` (line ~736) executes:

```go
_, err = tx.Exec(ctx, `
    INSERT INTO therapist_commission_balances (therapist_profile_id, balance, created_at, updated_at)
    VALUES ($1, 0, NOW(), NOW())
    ON CONFLICT (therapist_profile_id) DO NOTHING
`, profileID)
```

However, **there is no migration file that creates the `therapist_commission_balances` table**.

The migrations directory (`internal/db/migrations/`) contains files `001` through `025`,
and none of them define this table. The transaction fails with a PostgreSQL
`relation "therapist_commission_balances" does not exist` error, which is caught and
returned as a `500 Internal Server Error`.

---

## Impact

| Area | Impact |
|------|--------|
| **Therapist Approval** | 🔴 Completely broken — no therapist can be approved |
| **All Downstream Flows** | 🔴 Blocked — anything requiring an approved therapist (bookings, scheduling, etc.) cannot be tested |
| **All Environments** | 🔴 Affects every environment (dev, staging, production) that runs migrations normally |

---

## Temporary Fix (Local Dev Only)

The table was manually created in the local PostgreSQL instance to unblock testing:

```sql
CREATE TABLE therapist_commission_balances (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    therapist_profile_id UUID        NOT NULL REFERENCES therapist_profiles(id) ON DELETE CASCADE,
    balance              NUMERIC(12, 2) NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_therapist_commission_balances_profile UNIQUE (therapist_profile_id),
    CONSTRAINT chk_therapist_commission_balances_balance CHECK (balance >= 0)
);
```

> ⚠️ **This fix is NOT applied to any shared or CI environment.**

---

## Required Fix

A new migration file must be created by the team:

**File:** `internal/db/migrations/026_create_therapist_commission_balances.sql`

**Minimum required schema:**
- `id` — UUID primary key
- `therapist_profile_id` — UUID, NOT NULL, FK → `therapist_profiles(id)`, UNIQUE
- `balance` — NUMERIC(12,2), NOT NULL, DEFAULT 0, CHECK >= 0
- `created_at`, `updated_at` — TIMESTAMPTZ

Also consider whether a `commission_profiles` / `therapist_commission_profile_history`
table is needed — there is a related `TODO` comment in `repository.go` at the same
location:

```go
// TODO: also assign default commission_profiles row once migration 023 (commission_profiles) is added.
```

This suggests additional commission-related tables may also be missing.

---

## Affected File

- [`internal/modules/therapist/repository.go`](../internal/modules/therapist/repository.go)
  — `AdminApproveByProfileID` function, INSERT into `therapist_commission_balances`

---

## Notes

- The `INVALID_ONBOARDING_STATUS` (400) error for wrong-status approvals was also
  fixed during this testing session — plain `errors.New` were not being mapped to
  typed app errors, causing those cases to also return 500 instead of 400.
  That fix is already committed in `service.go`.
