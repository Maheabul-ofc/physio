# Step 3C.5 - Payment, Recharge, Commission Balance, Commission Deduction, Ledger Tables

This step covers the finance/accounting side of the MVP.

Important principle:

```text
The platform does not handle patient-to-therapist payments.

The platform only manages therapist prepaid commission balance.

This balance is not a wallet.
It cannot be withdrawn, transferred, or refunded.
It is an internal accounting balance for platform commission.
```

---

# 1. Tables in This Step

Recommended tables:

```text
therapist_commission_balances
therapist_recharges
payment_gateway_events

commission_profiles
commission_slabs
therapist_commission_profile_history

commission_deductions
commission_ledger_entries
balance_adjustments
```

These tables support:

```text
Therapist recharge through Razorpay
Webhook-based payment confirmation
Commission balance credit
Session-wise commission deduction
Negative balance
Manual credit/debit correction by Super Admin
Commission profile and slab management
Audit-friendly finance history
```

---

# 2. High-Level Finance Model

There are four key concepts:

| Concept | Meaning |
|---|---|
| `therapist_commission_balances` | Current balance summary for each therapist |
| `therapist_recharges` | Therapist recharge order/payment attempt |
| `commission_deductions` | Commission charged for a completed session |
| `commission_ledger_entries` | Immutable balance movement history |

The most important table is:

```text
commission_ledger_entries
```

This should be the source of truth for balance movement history.

`therapist_commission_balances.current_balance` is a cached/current value for fast reads.

---

# 3. `therapist_commission_balances`

## Purpose

Stores the current commission balance of each therapist.

There should be exactly one balance row per therapist.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id`, unique |
| `current_balance` | numeric(12,2) | No | Can become negative |
| `total_recharged_amount` | numeric(12,2) | No | Lifetime successful recharge total |
| `total_commission_deducted` | numeric(12,2) | No | Lifetime commission deducted |
| `total_manual_credit` | numeric(12,2) | No | Lifetime manual credits |
| `total_manual_debit` | numeric(12,2) | No | Lifetime manual debits |
| `low_balance_warning_sent_at` | timestamptz | Yes | Latest low balance warning |
| `last_recharge_at` | timestamptz | Yes | Latest successful recharge |
| `last_deduction_at` | timestamptz | Yes | Latest commission deduction |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_commission_balances` | `id` | Primary key |
| `uq_commission_balance_therapist` | `therapist_profile_id` | Unique |
| `idx_commission_balances_current_balance` | `current_balance` | Index |

## Important Rules

```text
- Balance can become negative.
- Below ₹200: send low-balance warning.
- Below ₹100: therapist cannot receive new bookings or accept extensions.
- Below -₹500: therapist still continues existing sessions but cannot receive/accept new booking or extension.
```

Default thresholds should come from `app_configs`:

```text
low_balance_warning_threshold = 200
minimum_active_balance_threshold = 100
negative_balance_limit = -500
```

---

# 4. `therapist_recharges`

## Purpose

Stores therapist recharge orders/payments.

For MVP, Razorpay is the first payment gateway.

A recharge should only credit balance after verified successful payment.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `recharge_code` | varchar(40) | No | Human-readable unique code |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `initiated_by_user_id` | uuid | No | Therapist user ID |
| `amount` | numeric(12,2) | No | Recharge amount |
| `currency` | varchar(10) | No | `INR` |
| `gateway` | varchar(40) | No | `razorpay` |
| `gateway_order_id` | varchar(150) | Yes | Razorpay order ID |
| `gateway_payment_id` | varchar(150) | Yes | Razorpay payment ID |
| `gateway_signature` | text | Yes | Signature if applicable |
| `status` | varchar(40) | No | Recharge status |
| `credited_at` | timestamptz | Yes | When balance credited |
| `failure_reason` | text | Yes | Failure reason |
| `metadata` | jsonb | Yes | Raw non-sensitive gateway context |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Recharge Statuses

```text
created
pending
success
failed
cancelled
expired
manually_credited
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_recharges` | `id` | Primary key |
| `uq_therapist_recharges_code` | `recharge_code` | Unique |
| `idx_recharges_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_recharges_status` | `status`, `created_at desc` | Index |
| `idx_recharges_gateway_order` | `gateway`, `gateway_order_id` | Index |
| `idx_recharges_gateway_payment` | `gateway`, `gateway_payment_id` | Index |

## Important Rules

```text
- Minimum recharge amount is ₹500.
- Recharge is allowed only after therapist approval.
- Failed/pending payment must not credit balance.
- Successful webhook should be idempotent.
- One successful recharge should create one credit ledger entry.
```

Use `idempotency_keys` or unique gateway IDs to prevent duplicate webhook credit.

---

# 5. `payment_gateway_events`

## Purpose

Stores raw payment gateway events/webhooks.

This is important because payment webhooks can arrive:

```text
multiple times
out of order
late
with duplicate event IDs
```

This table helps debug and safely process Razorpay events.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `gateway` | varchar(40) | No | `razorpay` |
| `gateway_event_id` | varchar(150) | Yes | Gateway event ID, if available |
| `event_type` | varchar(100) | No | Example: `payment.captured` |
| `gateway_order_id` | varchar(150) | Yes | Razorpay order ID |
| `gateway_payment_id` | varchar(150) | Yes | Razorpay payment ID |
| `related_recharge_id` | uuid | Yes | FK to `therapist_recharges.id` |
| `payload` | jsonb | No | Raw webhook payload |
| `signature_valid` | boolean | No | Signature verification result |
| `processing_status` | varchar(40) | No | Processing status |
| `processed_at` | timestamptz | Yes | Processing time |
| `processing_error` | text | Yes | Error if failed |
| `created_at` | timestamptz | No | Default now |

## Processing Statuses

```text
received
processed
ignored
failed
duplicate
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_payment_gateway_events` | `id` | Primary key |
| `uq_gateway_event_id` | `gateway`, `gateway_event_id` | Unique partial where `gateway_event_id` is not null |
| `idx_gateway_events_order` | `gateway`, `gateway_order_id` | Index |
| `idx_gateway_events_payment` | `gateway`, `gateway_payment_id` | Index |
| `idx_gateway_events_status` | `processing_status`, `created_at desc` | Index |

## Important Rule

Do not update balance directly from controller response alone.

Final balance credit should happen after:

```text
Razorpay success is verified
gateway signature is valid
recharge is found
recharge is not already credited
ledger entry is created
balance is updated
```

---

# 6. `commission_profiles`

## Purpose

Stores commission profile types.

For MVP:

```text
Regular
Gold
```

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `code` | varchar(50) | No | `regular`, `gold` |
| `name` | varchar(100) | No | Display name |
| `description` | text | Yes | Optional |
| `is_active` | boolean | No | Default true |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_commission_profiles` | `id` | Primary key |
| `uq_commission_profiles_code` | `code` | Unique |

## Seed Data

```text
regular
gold
```

---

# 7. `commission_slabs`

## Purpose

Stores slab percentages for each commission profile.

For MVP:

| Profile | Sessions 1-15 | Sessions 16-30 | Sessions 31+ |
|---|---:|---:|---:|
| Regular | 12% | 8% | 5% |
| Gold | 9% | 7% | 5% |

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `commission_profile_id` | uuid | No | FK to `commission_profiles.id` |
| `from_session_count` | integer | No | Example: 1 |
| `to_session_count` | integer | Yes | Null means no upper limit |
| `commission_percentage` | numeric(5,2) | No | Example: 12.00 |
| `is_active` | boolean | No | Default true |
| `effective_from` | timestamptz | No | When slab becomes active |
| `effective_to` | timestamptz | Yes | Optional |
| `created_by_user_id` | uuid | Yes | Super Admin user |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_commission_slabs` | `id` | Primary key |
| `idx_commission_slabs_profile` | `commission_profile_id`, `is_active` | Index |
| `idx_commission_slabs_effective` | `effective_from`, `effective_to` | Index |

## Important Rules

```text
- Only Super Admin can change commission slabs.
- Slab changes apply only to future completed sessions.
- Past commission deductions must not be recalculated.
```

Because of this, `commission_deductions` must store a snapshot of the commission percentage used.

---

# 8. `therapist_commission_profile_history`

## Purpose

Tracks which commission profile applies to a therapist over time.

This is better than storing only `commission_profile_id` on `therapist_profiles`, because profile changes must not affect past sessions retroactively.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `commission_profile_id` | uuid | No | FK to `commission_profiles.id` |
| `effective_from` | timestamptz | No | When profile starts |
| `effective_to` | timestamptz | Yes | Null means current |
| `assigned_by_user_id` | uuid | Yes | Admin/Super Admin |
| `assignment_reason` | text | Yes | Mandatory for changes |
| `created_at` | timestamptz | No | Default now |

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_therapist_commission_profile_history` | `id` | Primary key |
| `idx_therapist_commission_profile_current` | `therapist_profile_id`, `effective_to` | Index |
| `idx_therapist_commission_profile_profile` | `commission_profile_id` | Index |

## Important Rule

Only one current commission profile should exist per therapist.

Use partial unique index:

```sql
unique (therapist_profile_id)
where effective_to is null
```

## Default Rule

When therapist is approved, assign default profile:

```text
regular
```

Unless Super Admin/Admin assigns `gold`.

---

# 9. `commission_deductions`

## Purpose

Stores commission deduction record for each completed session.

This is the business-level record saying:

```text
For this completed session, this much commission was charged.
```

There should be at most one commission deduction per completed session.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `deduction_code` | varchar(40) | No | Unique human-readable code |
| `treatment_plan_id` | uuid | No | FK to `treatment_plans.id` |
| `treatment_session_id` | uuid | No | FK to `treatment_sessions.id`, unique |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `patient_profile_id` | uuid | No | FK to `patient_profiles.id` |
| `therapy_type_code` | varchar(50) | No | Snapshot |
| `session_fee_amount` | numeric(10,2) | No | Fee snapshot |
| `completed_session_count_in_plan` | integer | No | Count after completing this session |
| `commission_profile_code` | varchar(50) | No | Snapshot: `regular`, `gold` |
| `commission_percentage` | numeric(5,2) | No | Snapshot |
| `commission_amount` | numeric(12,2) | No | Calculated amount |
| `balance_before` | numeric(12,2) | No | Balance before deduction |
| `balance_after` | numeric(12,2) | No | Balance after deduction |
| `status` | varchar(40) | No | Deduction status |
| `deducted_at` | timestamptz | Yes | When completed |
| `failure_reason` | text | Yes | If failed |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Deduction Statuses

```text
pending
completed
failed
reversed
```

For MVP, `reversed` is unlikely, but keeping it as a future-safe status is acceptable.

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_commission_deductions` | `id` | Primary key |
| `uq_commission_deductions_code` | `deduction_code` | Unique |
| `uq_commission_deduction_session` | `treatment_session_id` | Unique |
| `idx_commission_deductions_plan` | `treatment_plan_id`, `created_at desc` | Index |
| `idx_commission_deductions_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_commission_deductions_status` | `status`, `created_at desc` | Index |

## Important Rules

```text
- Commission deduction happens only after session status becomes completed.
- Not-fulfilled sessions do not create commission deduction.
- One completed session should create only one commission deduction.
- Deduction can make balance negative.
- Commission amount must be stored as snapshot and never recalculated for old sessions.
```

---

# 10. `commission_ledger_entries`

## Purpose

Immutable ledger of all balance movements.

Every balance change should create a ledger entry.

Examples:

```text
Recharge success: credit
Session commission deduction: debit
Manual credit correction: credit
Manual debit correction: debit
```

This is the most important finance audit table.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `ledger_code` | varchar(40) | No | Unique code |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `entry_type` | varchar(60) | No | Type of balance movement |
| `direction` | varchar(10) | No | `credit` or `debit` |
| `amount` | numeric(12,2) | No | Positive amount |
| `balance_before` | numeric(12,2) | No | Balance before |
| `balance_after` | numeric(12,2) | No | Balance after |
| `reference_type` | varchar(80) | No | Related entity type |
| `reference_id` | uuid | Yes | Related entity ID |
| `description` | text | Yes | Human-readable description |
| `created_by_user_id` | uuid | Yes | User/admin/system |
| `metadata` | jsonb | Yes | Extra details |
| `created_at` | timestamptz | No | Default now |

## Entry Types

```text
recharge_credit
commission_deduction
manual_credit
manual_debit
recharge_manual_credit
correction_credit
correction_debit
```

## Directions

```text
credit
debit
```

## Reference Types

```text
therapist_recharge
commission_deduction
balance_adjustment
admin_correction
```

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_commission_ledger_entries` | `id` | Primary key |
| `uq_commission_ledger_code` | `ledger_code` | Unique |
| `idx_ledger_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_ledger_reference` | `reference_type`, `reference_id` | Index |
| `idx_ledger_entry_type` | `entry_type`, `created_at desc` | Index |

## Important Rules

```text
- Ledger entries should not be updated or deleted.
- Every balance change must have exactly one ledger entry.
- Balance before/after must match the balance update transaction.
```

---

# 11. `balance_adjustments`

## Purpose

Stores Super Admin manual credit/debit corrections.

Manual adjustments are sensitive and must be audited.

## Columns

| Column | Type | Nullable | Remarks |
|---|---|---:|---|
| `id` | uuid | No | Primary key |
| `adjustment_code` | varchar(40) | No | Unique code |
| `therapist_profile_id` | uuid | No | FK to `therapist_profiles.id` |
| `adjustment_type` | varchar(20) | No | `credit`, `debit` |
| `amount` | numeric(12,2) | No | Positive amount |
| `reason` | text | No | Mandatory |
| `voucher_or_reference_code` | varchar(120) | No | Mandatory |
| `balance_before` | numeric(12,2) | No | Snapshot |
| `balance_after` | numeric(12,2) | No | Snapshot |
| `status` | varchar(40) | No | Adjustment status |
| `approved_by_user_id` | uuid | No | Super Admin user |
| `applied_at` | timestamptz | Yes | When applied |
| `created_at` | timestamptz | No | Default now |
| `updated_at` | timestamptz | No | Default now |

## Statuses

```text
applied
cancelled
failed
```

For MVP, adjustments can be applied immediately by Super Admin.

## Constraints / Indexes

| Name | Columns | Type |
|---|---|---|
| `pk_balance_adjustments` | `id` | Primary key |
| `uq_balance_adjustments_code` | `adjustment_code` | Unique |
| `idx_balance_adjustments_therapist` | `therapist_profile_id`, `created_at desc` | Index |
| `idx_balance_adjustments_type` | `adjustment_type`, `created_at desc` | Index |

## Important Rules

```text
- Normal Admin cannot adjust balance.
- Only Super Admin can apply credit/debit adjustment.
- Every adjustment must create:
  - balance_adjustments row
  - commission_ledger_entries row
  - audit_logs row
```

---

# 12. Main Finance Flows Supported

## 12.1 Therapist Recharge Flow

### Step 1: Therapist creates recharge

Validate:

```text
therapist onboarding_status = approved
amount >= minimum_recharge_amount
```

Insert:

```text
therapist_recharges
```

Status:

```text
created / pending
```

Create Razorpay order.

Update:

```text
gateway_order_id
status = pending
```

---

### Step 2: Razorpay webhook received

Insert:

```text
payment_gateway_events
```

Validate:

```text
signature_valid = true
gateway_order_id exists
recharge not already credited
payment status is success/captured
```

---

### Step 3: Credit balance

In one DB transaction:

```text
1. Lock therapist_commission_balances row for update
2. Update therapist_recharges.status = success
3. Insert commission_ledger_entries with direction = credit
4. Update therapist_commission_balances.current_balance
5. Update total_recharged_amount
6. Update last_recharge_at
7. Create notification
8. Possibly update therapist operational status to active if balance above threshold
```

---

# 13. Commission Deduction Flow

This happens after session completion.

## Trigger

```text
treatment_sessions.status becomes completed
```

## Step 1: Fetch session and plan

Need:

```text
treatment_session_id
treatment_plan_id
therapist_profile_id
patient_profile_id
therapy_type_code
therapy_fee_amount
completed_session_count_in_plan
```

## Step 2: Determine commission profile

Use current/effective profile from:

```text
therapist_commission_profile_history
```

## Step 3: Determine slab

Use:

```text
commission_slabs
```

Based on:

```text
completed_session_count_in_plan
```

Example:

```text
Session count 1 to 15 => 12% for Regular
```

## Step 4: Calculate commission

Formula:

```text
commission_amount = session_fee_amount * commission_percentage / 100
```

Example:

```text
BPT session fee = ₹600
Regular profile
Session count = 1
Commission = 12%
Commission amount = ₹72
```

## Step 5: Deduct balance

In one DB transaction:

```text
1. Lock therapist_commission_balances row for update
2. Check if commission_deduction already exists for session
3. Insert commission_deductions
4. Insert commission_ledger_entries with direction = debit
5. Update therapist_commission_balances.current_balance
6. Update total_commission_deducted
7. Update last_deduction_at
8. Check low-balance/minimum balance rules
9. Create notification if needed
10. Possibly mark therapist inactive for new bookings if below threshold
```

## Important Rule

Do not fail session completion because balance is low.

```text
Session completion is allowed.
Commission deduction can make balance negative.
```

---

# 14. Low Balance / Inactive Rule

After recharge or deduction, evaluate therapist balance.

## If balance < ₹200

```text
Send low balance warning notification.
```

## If balance < ₹100

```text
Therapist becomes ineligible for new booking/extension.
```

This can be represented by:

```text
therapist_profiles.operational_status = inactive
```

But be careful:

A therapist can be inactive due to low balance or admin action.

For clean design, store reason in `therapist_status_history.metadata`.

Example:

```json
{
  "reason_code": "low_commission_balance",
  "current_balance": 80,
  "minimum_active_balance_threshold": 100
}
```

## If balance >= ₹100 after recharge

Therapist may become active again only if:

```text
onboarding_status = approved
not suspended
admin has not manually deactivated
availability exists
```

This rule should be handled in service logic, not only DB.

---

# 15. Manual Balance Adjustment Flow

Only Super Admin can perform this.

## Credit correction

Example:

```text
Therapist paid offline or support correction required.
```

Insert:

```text
balance_adjustments
commission_ledger_entries
audit_logs
```

Update:

```text
therapist_commission_balances.current_balance += amount
```

## Debit correction

Example:

```text
Wrong extra credit was added.
```

Insert:

```text
balance_adjustments
commission_ledger_entries
audit_logs
```

Update:

```text
therapist_commission_balances.current_balance -= amount
```

## Required fields

```text
amount
adjustment_type
reason
voucher_or_reference_code
approved_by_user_id
```

---

# 16. Important Transaction Boundaries

These operations must be transactional:

## 16.1 Recharge credit transaction

```text
therapist_recharges
commission_ledger_entries
therapist_commission_balances
notifications
therapist status update, if needed
```

## 16.2 Session commission deduction transaction

```text
commission_deductions
commission_ledger_entries
therapist_commission_balances
notifications
therapist status update, if needed
```

## 16.3 Manual balance adjustment transaction

```text
balance_adjustments
commission_ledger_entries
therapist_commission_balances
audit_logs
notifications
```

---

# 17. Idempotency Rules

Use `idempotency_keys` and unique constraints.

## Recharge webhook

Protect with:

```text
gateway + gateway_event_id
gateway + gateway_payment_id
therapist_recharges.status != success
```

## Commission deduction

Protect with:

```text
unique(treatment_session_id)
```

in `commission_deductions`.

This ensures the same completed session cannot be charged twice.

## Manual adjustment

Protect using:

```text
adjustment_code
```

and optionally idempotency key from admin frontend.

---

# 18. Relationship Summary

```text
therapist_profiles
   ├── therapist_commission_balances
   ├── therapist_recharges
   │       └── payment_gateway_events
   │
   ├── therapist_commission_profile_history
   │       └── commission_profiles
   │               └── commission_slabs
   │
   ├── commission_deductions
   │       └── treatment_sessions
   │
   ├── commission_ledger_entries
   └── balance_adjustments
```

---

# 19. Recommended Migration Order for 3C.5

```text
037_create_therapist_commission_balances.sql
038_create_therapist_recharges.sql
039_create_payment_gateway_events.sql

040_create_commission_profiles.sql
041_create_commission_slabs.sql
042_create_therapist_commission_profile_history.sql

043_create_commission_deductions.sql
044_create_commission_ledger_entries.sql
045_create_balance_adjustments.sql

046_seed_commission_profiles_and_slabs.sql
```

---

# 20. Seed Data

## 20.1 Commission Profiles

```text
regular
gold
```

## 20.2 Commission Slabs

### Regular

| From | To | Percentage |
|---:|---:|---:|
| 1 | 15 | 12 |
| 16 | 30 | 8 |
| 31 | null | 5 |

### Gold

| From | To | Percentage |
|---:|---:|---:|
| 1 | 15 | 9 |
| 16 | 30 | 7 |
| 31 | null | 5 |

---

# 21. What Not to Do in MVP

Avoid these in MVP:

```text
Do not create patient payment tables.
Do not create therapist payout tables.
Do not create withdrawal tables.
Do not call this balance a wallet.
Do not support refund automation.
Do not recalculate old commission after slab/profile change.
Do not allow normal Admin to adjust balance.
Do not deduct commission for not-fulfilled sessions.
```

---

# 22. MVP Must-Have Tables

For MVP, build all of these:

```text
therapist_commission_balances
therapist_recharges
payment_gateway_events
commission_profiles
commission_slabs
therapist_commission_profile_history
commission_deductions
commission_ledger_entries
balance_adjustments
```

Do not skip:

```text
commission_ledger_entries
```

That table is very important for finance traceability.

---

# 23. Final Recommendation

The cleanest MVP finance rule is:

```text
Every balance change must create a ledger entry.
Every commission deduction must be linked to a completed session.
Every recharge credit must be linked to a verified Razorpay payment.
Every manual adjustment must be done by Super Admin with reason and audit log.
```

Next step:

```text
Step 3C.6 - Admin, Configuration, Notification Support, and Final DB Schema Review
```

This will cover any remaining support tables and also help us consolidate overlaps before moving to module-wise LLD + APIs.