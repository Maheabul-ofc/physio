# Code Review — Therapist Onboarding APIs (4 APIs)

> APIs reviewed: `GET /onboarding/status`, `GET /profile`, `PUT /profile`, `PUT /therapy-types`

---

## Summary

Overall the structure is solid — handler/service/repository separation is clean, the `CalculateNextStep` state machine is correct, and the critical-field detection for `pending_re_review` is implemented. However there are **several correctness bugs** and **schema mismatches** that will cause runtime failures or silently wrong behaviour. They are grouped below by severity.

---

## 🔴 Critical Bugs (will break at runtime)

### 1. `therapist_documents` query references non-existent column `is_active`

**File:** [`repository.go` L338](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L334-L344)

```go
AND is_active = TRUE
AND verification_status IN ('PENDING', 'VERIFIED')
```

**Problem:** Migration `000019` adds `is_active` and `verification_status` to `therapist_documents`, but this table also still has old columns (`file_name`, `file_url`). More critically, the query uses `status` column in the LLD schema (`submitted`, `replaced`, `removed`), but the migration adds `verification_status` with values `PENDING`/`VERIFIED` — an admin-facing column that the LLD explicitly says **should not be used in MVP document-level verification**. This query will silently return 0 documents for all new therapists and `has_required_documents` will always be `false`.

**Fix:** Change the document check to use the `status` column with value `'submitted'` (as per LLD B_profile_onboarding §4.1):

```sql
SELECT COUNT(DISTINCT document_type)
FROM therapist_documents
WHERE therapist_profile_id = $1
  AND status = 'submitted'
  AND document_type IN ('government_id', 'qualification_certificate')
```

---

### 2. `therapist_availability_windows` table name is wrong

**File:** [`repository.go` L322-L330](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L322-L330)

```sql
SELECT 1 FROM therapist_availability_windows WHERE therapist_profile_id = $1 AND is_active = true
```

**Problem:** Migration `000018` creates the table as **`therapist_availability_templates`**, not `therapist_availability_windows`. The LLD schema calls it `therapist_availability_windows` (B_profile_onboarding §6.1) but the actual migration used a different name. The query will always fail with "relation does not exist".

**Fix:** Either rename the migration table to `therapist_availability_windows` (preferred, to match LLD) or update the query to use `therapist_availability_templates`. Since a new migration is the right way to rename, add a migration:

```sql
ALTER TABLE therapist_availability_templates RENAME TO therapist_availability_windows;
```

---

### 3. `GetBalanceByTherapistID` queries wrong table

**File:** [`repository.go` L38](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L36-L46)

```sql
SELECT balance FROM therapist_balances WHERE therapist_id = $1
```

**Problem:** Migration `000017` creates the table as `therapist_balances`. The LLD (A_foundation_tables §10.5) and B_profile_onboarding refer to `therapist_commission_balances`. This is a separate concern but will cause a panic if a different migration renames the table. More importantly, the argument is named `therapistID` but is passed `authUser.UserID` from the handler — the balance table's FK is likely the profile ID, not the user ID. Verify FK in migration 000017.

---

### 4. `SubmitProfile` only allows transition from `profile_incomplete` — misses `rejected`

**File:** [`repository.go` L210-L217](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L210-L217)

```sql
WHERE user_id = $1 AND onboarding_status = 'profile_incomplete'
```

**Problem:** Per the LLD (§10.3, §11.5), a `rejected` therapist can also resubmit. The query silently does nothing for a `rejected` therapist (0 rows affected, no error returned), making `SubmitProfile` a no-op for them.

**Fix:**

```sql
WHERE user_id = $1 AND onboarding_status IN ('profile_incomplete', 'rejected')
```

---

## 🟠 High-Impact Issues (wrong behaviour, no crash)

### 5. `UpdateTherapyTypes` uses hard DELETE instead of soft deactivation

**File:** [`repository.go` L451-L456](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L451-L456)

```sql
DELETE FROM therapist_therapy_types WHERE therapist_profile_id = $1
```

**Problem:** The DB schema has an `is_active` boolean on `therapist_therapy_types`. The LLD general rules state *"avoid hard delete for important business records"*. Hard-deleting therapy types loses history and prevents audit reconstruction.

**Fix:** Use soft-delete — set `is_active = false` for removed types, then `INSERT ... ON CONFLICT DO UPDATE SET is_active = true` for new ones.

---

### 6. `UpsertProfile` does not validate `date_of_birth` is in the past

**File:** [`repository.go` L90-L93](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L90-L93)

The code only checks `time.Parse` succeeds. A DOB of `"2099-01-01"` will be accepted. Add:

```go
if dob.After(time.Now()) {
    return nil, ErrInvalidInput
}
```

---

### 7. `GET /profile` response does not include `therapy_types` or `profile_photo`

**File:** [`repository.go` L53-L86](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L53-L86)

**Problem:** The LLD spec for `GET /profile` (§12.2) shows a flat profile response. The model has `ProfilePhotoFileID` but the query fetches it; however therapy types are **not** included in the response at all. While the LLD response example doesn't show therapy types in `GET /profile`, it is expected data the frontend will need. This is a minor gap, not a hard error.

---

### 8. `model.go` has a redundant `TherapistStatus` type with UPPERCASE values

**File:** [`model.go` L27-L36](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/model.go#L27-L36)

```go
type TherapistStatus string
const (
    StatusDraft         TherapistStatus = "DRAFT"
    StatusPendingReview TherapistStatus = "PENDING_REVIEW"
    StatusApproved      TherapistStatus = "APPROVED"
    ...
)
```

**Problem:** The DB stores `onboarding_status` as lowercase (`profile_incomplete`, `pending_review`, `approved`, `rejected`). The `OnboardingStatus` type (L9-L17) correctly uses lowercase. `TherapistStatus` is an old relic that is still used in `service.go` for `Approve()`, `Reject()`, `Suspend()` — and `UpdateStatus()` in the repo does `strings.ToLower()` to compensate. This dual-type system is fragile and confusing.

**Fix:** Remove `TherapistStatus` and use `OnboardingStatus` / `OperationalStatus` throughout. The `Approve`/`Reject`/`Suspend` service methods should use the correct typed constants:

```go
func (s *therapistService) Approve(ctx context.Context, userID string) error {
    return s.repo.UpdateOnboardingStatus(ctx, userID, OnboardingStatusApproved, nil)
}
```

---

### 9. `UpdateStatus` in `repo` conflates `onboarding_status` and `operational_status`

**File:** [`repository.go` L246-L254](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L246-L254)

```sql
SET onboarding_status = $2, rejection_reason = $3
```

`Suspend()` is called with `StatusSuspended` ("SUSPENDED") which gets lowercased to `"suspended"` and written to `onboarding_status`. But `suspended` is an **operational status**, not an onboarding status. Per the LLD (§6), `suspended` belongs in `operational_status`, and `onboarding_status` should remain `approved`.

**Fix:** Split `UpdateStatus` into two separate repository methods: `UpdateOnboardingStatus` and `UpdateOperationalStatus`.

---

### 10. Missing `pending_re_review → approved` transition handling in `Approve`

**File:** [`service.go` L102-L105](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/service.go#L102-L105)

The `Approve` method blindly sets `onboarding_status = approved`. But if the current status is `pending_re_review`, the operational status should also be set back to `active`. Currently it would leave `operational_status = inactive`, making the therapist permanently invisible even after admin re-approval.

---

### 11. `canSubmitForReview` calculation does not check `onboarding_status`

**File:** [`repository.go` L348](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/repository.go#L347-L349)

```go
canSubmitForReview := p.IsProfileComplete && hasTherapyTypes && hasRequiredDocuments && hasAvailability
```

A therapist with `onboarding_status = pending_review` or `approved` should have `canSubmitForReview = false` even if all conditions are met. Add a status guard:

```go
submittableStatuses := map[OnboardingStatus]bool{
    OnboardingStatusProfileIncomplete: true,
    OnboardingStatusRejected:          true,
}
canSubmitForReview := submittableStatuses[OnboardingStatus(p.OnboardingStatus)] &&
    p.IsProfileComplete && hasTherapyTypes && hasRequiredDocuments && hasAvailability
```

---

## 🟡 Minor / Schema Issues

### 12. Migration `000018` adds old-schema columns that conflict with new LLD columns

The migration adds `languages_spoken` but the LLD schema and the Go model use `languages_known`. It also adds `approval_status` while the LLD column is `onboarding_status`. The `GetProfileByUserID` query reads `languages_known` and `onboarding_status` — these may not exist if only migration 000018 ran (it only adds `languages_spoken` and `approval_status`).

> **Action needed:** Audit whether a migration correctly creates `languages_known`, `onboarding_status`, `operational_status`, `is_profile_complete`, `current_address_line1`, `base_location_address`, `base_latitude`, `base_longitude`, `preferred_service_radius_km`. These all appear in the `GET /profile` query but are **not** added in 000018. This is likely why the full profile schema was recreated — but it needs verification.

---

### 13. `UpdateTherapistProfileResponse.next_step` is fetched via a second query after upsert

**File:** [`service.go` L60-L75](file:///Users/elvisrahman/go/src/github.com/physio-backend/internal/modules/therapist/service.go#L60-L75)

`GetOnboardingStatusData` runs 3 additional DB queries (therapy types, availability, documents) just to get `next_step` for the PUT profile response. Consider computing `next_step` directly from the just-written profile data to save 3 round-trips.

---

### 14. `dto.go` — `UpdateTherapistProfileRequest` uses `string` for optional fields

Optional fields like `Email`, `Bio`, `RegistrationNumber` are declared as `string` (not `*string`). This means an empty string `""` is indistinguishable from "not provided". The model correctly uses `*string` — the DTO should too, or the upsert will overwrite existing values with empty strings.

---

## ✅ What Is Correctly Implemented

| Area | Status |
|---|---|
| Route registration under `/api/v1/therapist` | ✅ Correct |
| Auth middleware + role guard on all 4 routes | ✅ Correct |
| `CalculateNextStep` state machine | ✅ Correct, covers all 8 `next_step` values |
| Critical field detection for `pending_re_review` on profile update | ✅ Correct |
| Therapy type validation against `therapy_types` table | ✅ Correct |
| Transaction usage in `UpdateTherapyTypes` | ✅ Correct |
| `OnboardingStatus` + `OperationalStatus` typed constants | ✅ Correct |
| Response structure for all 4 APIs matches LLD | ✅ Correct |
| `COALESCE(languages_known, '[]'::jsonb)` null-safety | ✅ Good |
| First-login graceful fallback in `GetOnboardingStatusData` | ✅ Correct |

---

## Recommended Fix Priority

| # | Fix | Priority |
|---|---|---|
| 1 | Fix `therapist_documents` query column (`is_active` / `verification_status`) | 🔴 P0 |
| 2 | Fix availability table name (`_templates` → `_windows`) via migration | 🔴 P0 |
| 4 | Allow `SubmitProfile` from `rejected` status | 🔴 P0 |
| 9 | Split `UpdateStatus` into onboarding vs operational | 🔴 P0 |
| 10 | Restore `operational_status = active` on re-approval | 🔴 P0 |
| 5 | Replace hard-DELETE with soft-delete in `UpdateTherapyTypes` | 🟠 P1 |
| 8 | Remove redundant `TherapistStatus` type | 🟠 P1 |
| 11 | Guard `canSubmitForReview` against already-submitted statuses | 🟠 P1 |
| 6 | Validate DOB is in the past | 🟠 P1 |
| 14 | Change optional DTO fields to `*string` | 🟡 P2 |
| 13 | Reduce extra DB round-trips in `UpdateProfile` | 🟡 P2 |
| 12 | Audit + align migration column names with LLD | 🟡 P2 |
