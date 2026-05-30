# Step 3D.6 - Payment / Commission Module LLD + APIs

## 1. Module Purpose

The **Payment / Commission Module** manages therapist prepaid commission balance and session-wise platform commission deduction.

Important principle:

```text
The platform does not collect money from patients.
The platform does not pay therapists.
The platform only collects prepaid platform commission from therapists.
```

This balance should not be called a wallet.

Recommended naming:

```text
Backend: therapist_commission_balance
Admin UI: Commission Balance
Therapist UI: Platform Commission Balance
```

---

# 2. Scope

## In Scope

```text
Therapist recharge through Razorpay
Razorpay order creation
Razorpay webhook processing
Commission balance credit
Session-wise commission deduction
Commission profile and slab management
Commission ledger
Low-balance warning
Minimum active balance validation
Negative balance support
Manual credit/debit adjustment by Super Admin
Recharge history
Commission deduction history
Admin finance view
```

## Out of Scope

```text
Patient payment
Therapist payout
Wallet transfer
Withdrawal
Refund automation
GST invoice
Cash settlement
Subscription plan
Patient billing
```

---

# 3. Actors

| Actor | Responsibility |
|---|---|
| Therapist | Recharges commission balance, views balance/history. |
| System | Credits recharge, deducts commission, updates ledger, sends warnings. |
| Admin | Views balances, recharges, deductions. |
| Super Admin | Changes commission config and manually adjusts balance. |
| Razorpay | Payment gateway for recharge success/failure webhook. |

---

# 4. Tables Used

## Owned by Payment / Commission Module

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

## Read from Other Modules

```text
therapist_profiles
treatment_sessions
treatment_plans
patient_profiles
app_configs
users
```

## Writes to Foundation Tables

```text
notifications
audit_logs
idempotency_keys
background_jobs
```

---

# 5. Core Business Rules

## 5.1 Balance Is Not a Wallet

```text
The balance is internal accounting for prepaid platform commission.
It cannot be withdrawn, transferred, or refunded.
```

Do not use terms like:

```text
wallet
withdrawal
cashout
refund balance
transfer balance
```

---

## 5.2 Recharge Is Allowed Only After Therapist Approval

Therapist can recharge only if:

```text
therapist_profiles.onboarding_status = approved
```

Recommended:

```text
Suspended therapists should not be allowed to recharge unless Super Admin allows it manually.
```

---

## 5.3 Minimum Recharge Amount

Default:

```text
₹500
```

Stored in:

```text
app_configs.minimum_recharge_amount
```

---

## 5.4 Balance Thresholds

Defaults:

```text
Low balance warning threshold = ₹200
Minimum active balance threshold = ₹100
Negative balance limit = -₹500
```

Meaning:

| Condition | Result |
|---|---|
| Balance below ₹200 | Send low-balance warning |
| Balance below ₹100 | Therapist cannot receive new bookings or accept extensions |
| Balance below -₹500 | Therapist remains blocked from new bookings/extensions, but existing scheduled sessions can continue |

---

## 5.5 Negative Balance Is Allowed

Commission deduction should still happen after completed sessions even if balance becomes negative.

```text
Session completion must not fail because therapist balance is low.
```

Reason:

```text
Existing treatment sessions should continue.
Commission is deducted per completed session regardless of balance.
```

---

## 5.6 Commission Deduction Happens Only for Completed Sessions

Deduct commission only when:

```text
treatment_sessions.status = completed
```

Do not deduct for:

```text
scheduled
started
not_fulfilled
cancelled
rescheduled
```

---

## 5.7 Commission Calculation

Formula:

```text
commission_amount = session_fee_amount * commission_percentage / 100
```

Example:

```text
BPT fee = ₹600
Regular commission profile
Session count = 1
Commission = 12%
Commission amount = ₹72
```

---

## 5.8 Commission Slab Depends on Completed Session Count Within Same Plan

For Regular:

| Completed Session Count | Commission |
|---|---:|
| 1-15 | 12% |
| 16-30 | 8% |
| 31+ | 5% |

For Gold:

| Completed Session Count | Commission |
|---|---:|
| 1-15 | 9% |
| 16-30 | 7% |
| 31+ | 5% |

---

## 5.9 Commission Profile Changes Are Not Retroactive

When therapist commission profile changes:

```text
New profile applies only to future completed sessions.
Old commission deductions are not recalculated.
```

Therefore, every commission deduction must store snapshots:

```text
commission_profile_code
commission_percentage
session_fee_amount
commission_amount
completed_session_count_in_plan
```

---

## 5.10 Every Balance Change Must Create Ledger Entry

Any balance movement must create:

```text
commission_ledger_entries
```

Examples:

```text
Recharge success → credit ledger entry
Session commission deduction → debit ledger entry
Manual credit → credit ledger entry
Manual debit → debit ledger entry
```

---

# 6. Main Statuses

## 6.1 Recharge Status

```text
created
pending
success
failed
cancelled
expired
manually_credited
```

## 6.2 Payment Gateway Event Status

```text
received
processed
ignored
failed
duplicate
```

## 6.3 Commission Deduction Status

```text
pending
completed
failed
reversed
```

For MVP, `reversed` is future-safe only. Do not implement reversal unless required.

## 6.4 Balance Adjustment Status

```text
applied
cancelled
failed
```

---

# 7. Core Flows

## 7.1 Therapist Recharge Flow

```text
Therapist initiates recharge
        ↓
Backend creates Razorpay order
        ↓
Therapist completes payment
        ↓
Razorpay sends webhook
        ↓
Backend verifies webhook
        ↓
Recharge marked success
        ↓
Commission balance credited
        ↓
Ledger entry created
        ↓
Therapist notified
```

---

## 7.2 Commission Deduction Flow

```text
Session completed
        ↓
Session module calls CommissionService
        ↓
Fetch treatment plan/session
        ↓
Find therapist commission profile
        ↓
Find matching commission slab
        ↓
Calculate commission
        ↓
Deduct from therapist balance
        ↓
Create deduction record
        ↓
Create ledger entry
        ↓
Evaluate low balance/minimum threshold
        ↓
Send notification if needed
```

---

## 7.3 Manual Balance Adjustment Flow

```text
Super Admin enters adjustment
        ↓
System validates reason/reference
        ↓
Lock therapist balance
        ↓
Apply credit/debit
        ↓
Create balance_adjustments row
        ↓
Create ledger entry
        ↓
Create audit log
        ↓
Notify therapist
```

---

# 8. APIs - Therapist Side

Base path:

```text
/api/v1/therapist/commission
```

All APIs require:

```text
Role: therapist
```

---

## 8.1 Get My Commission Balance

```http
GET /api/v1/therapist/commission/balance
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "therapist-uuid",
    "current_balance": 428.00,
    "currency": "INR",
    "low_balance_warning_threshold": 200,
    "minimum_active_balance_threshold": 100,
    "negative_balance_limit": -500,
    "can_receive_new_bookings": true,
    "can_accept_extensions": true,
    "last_recharge_at": "2026-06-01T10:00:00+05:30",
    "last_deduction_at": "2026-06-02T11:00:00+05:30"
  }
}
```

### Notes

`can_receive_new_bookings` should be calculated from:

```text
onboarding_status
operational_status
balance threshold
suspension state
availability
```

This API can show balance-related eligibility only, but final booking eligibility belongs to matching service.

---

## 8.2 Create Recharge Order

```http
POST /api/v1/therapist/commission/recharges
```

### Request

```json
{
  "amount": 500
}
```

### Validation

```text
therapist onboarding_status = approved
therapist operational_status != suspended
amount >= minimum_recharge_amount
amount is valid INR amount
```

### Response

```json
{
  "success": true,
  "data": {
    "recharge_id": "recharge-uuid",
    "recharge_code": "RCH-20260601-0001",
    "amount": 500,
    "currency": "INR",
    "gateway": "razorpay",
    "gateway_order_id": "order_razorpay123",
    "status": "pending",
    "razorpay": {
      "key_id": "rzp_test_xxxxx",
      "order_id": "order_razorpay123",
      "amount_in_paise": 50000,
      "currency": "INR"
    }
  }
}
```

### Transaction

```text
1. Validate therapist approval
2. Validate minimum recharge amount
3. Insert therapist_recharges with status = created
4. Create Razorpay order
5. Update therapist_recharges.gateway_order_id
6. Update status = pending
```

### Important

Balance is **not credited** when order is created.

Balance is credited only after verified payment success.

---

## 8.3 List My Recharges

```http
GET /api/v1/therapist/commission/recharges?page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "recharge_id": "recharge-uuid",
        "recharge_code": "RCH-20260601-0001",
        "amount": 500,
        "currency": "INR",
        "gateway": "razorpay",
        "status": "success",
        "credited_at": "2026-06-01T10:05:00+05:30",
        "created_at": "2026-06-01T10:00:00+05:30"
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

## 8.4 Get Recharge Details

```http
GET /api/v1/therapist/commission/recharges/{recharge_id}
```

### Response

```json
{
  "success": true,
  "data": {
    "recharge_id": "recharge-uuid",
    "recharge_code": "RCH-20260601-0001",
    "amount": 500,
    "currency": "INR",
    "gateway": "razorpay",
    "gateway_order_id": "order_razorpay123",
    "gateway_payment_id": "pay_razorpay123",
    "status": "success",
    "credited_at": "2026-06-01T10:05:00+05:30",
    "created_at": "2026-06-01T10:00:00+05:30"
  }
}
```

---

## 8.5 List My Commission Deductions

```http
GET /api/v1/therapist/commission/deductions?page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "deduction_id": "deduction-uuid",
        "deduction_code": "DED-20260602-0001",
        "session_id": "session-uuid",
        "treatment_plan_id": "plan-uuid",
        "therapy_type_code": "bpt",
        "session_fee_amount": 600,
        "commission_profile_code": "regular",
        "commission_percentage": 12,
        "commission_amount": 72,
        "balance_before": 500,
        "balance_after": 428,
        "deducted_at": "2026-06-02T11:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 20
    }
  }
}
```

---

## 8.6 List My Ledger Entries

```http
GET /api/v1/therapist/commission/ledger?page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "ledger_id": "ledger-uuid",
        "ledger_code": "LED-20260602-0001",
        "entry_type": "commission_deduction",
        "direction": "debit",
        "amount": 72,
        "balance_before": 500,
        "balance_after": 428,
        "description": "Commission deducted for completed BPT session",
        "created_at": "2026-06-02T11:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 30
    }
  }
}
```

---

# 9. APIs - Razorpay Webhook

Base path:

```text
/api/v1/webhooks
```

---

## 9.1 Razorpay Webhook

```http
POST /api/v1/webhooks/razorpay
```

### Purpose

Receives Razorpay payment events.

### Headers

```text
X-Razorpay-Signature
```

### Request

Raw Razorpay payload.

### Response

```json
{
  "success": true
}
```

### Processing Rules

```text
1. Store raw event in payment_gateway_events.
2. Verify Razorpay signature.
3. If duplicate event, mark duplicate/ignored.
4. Find recharge using gateway_order_id.
5. If payment successful/captured, credit balance.
6. If payment failed, mark recharge failed.
```

### Transaction for Successful Payment

```text
1. Lock therapist_recharges row
2. If recharge already success, ignore safely
3. Lock therapist_commission_balances row
4. Update recharge status = success
5. Set gateway_payment_id and credited_at
6. Insert commission_ledger_entries with direction = credit
7. Update therapist_commission_balances.current_balance
8. Update total_recharged_amount and last_recharge_at
9. Update gateway event processing_status = processed
10. Create notification to therapist
11. Evaluate if therapist can become active again
```

### Idempotency

Protect with:

```text
unique(gateway, gateway_event_id)
unique or lookup by gateway_payment_id
therapist_recharges.status != success
ledger reference unique check
```

---

# 10. APIs - Internal/System APIs

These are called by other backend services.

---

## 10.1 Deduct Commission for Completed Session

```http
POST /api/v1/internal/commission/deduct-for-session
```

### Request

```json
{
  "treatment_session_id": "session-uuid"
}
```

### Called By

```text
SessionService after session status becomes completed
```

### Validation

```text
session exists
session.status = completed
commission deduction does not already exist for session
treatment plan exists
therapist balance row exists
```

### Response

```json
{
  "success": true,
  "data": {
    "commission_deduction_id": "deduction-uuid",
    "commission_amount": 72,
    "balance_before": 500,
    "balance_after": 428,
    "status": "completed"
  }
}
```

### Transaction

```text
1. Lock treatment_sessions row or validate already completed
2. Lock therapist_commission_balances row
3. Check commission_deductions does not exist for session
4. Fetch treatment_plan and completed_session_count
5. Fetch therapist active commission profile
6. Fetch applicable commission slab
7. Calculate commission amount
8. Insert commission_deductions
9. Insert commission_ledger_entries debit
10. Update therapist_commission_balances
11. Evaluate low-balance threshold
12. Create notification if needed
```

### Important

This API/service must be idempotent.

If deduction already exists:

```text
Return existing deduction instead of creating another one.
```

---

## 10.2 Check Therapist Balance Eligibility

```http
GET /api/v1/internal/commission/therapists/{therapist_profile_id}/eligibility
```

### Purpose

Used by Booking and Extension modules.

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "therapist-uuid",
    "current_balance": 428,
    "minimum_active_balance_threshold": 100,
    "negative_balance_limit": -500,
    "can_receive_new_booking": true,
    "can_accept_extension": true,
    "reason": null
  }
}
```

If low:

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "therapist-uuid",
    "current_balance": 80,
    "minimum_active_balance_threshold": 100,
    "can_receive_new_booking": false,
    "can_accept_extension": false,
    "reason": "balance_below_minimum_active_threshold"
  }
}
```

---

# 11. APIs - Admin Side

Base path:

```text
/api/v1/admin/finance
```

Requires:

```text
Role: admin or super_admin
```

---

## 11.1 List Therapist Balances

```http
GET /api/v1/admin/finance/therapist-balances?page=1&page_size=20&balance_status=low
```

### Query Params

| Param | Example |
|---|---|
| `balance_status` | `low`, `negative`, `sufficient` |
| `search` | therapist name/phone |
| `page` | 1 |
| `page_size` | 20 |

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "therapist_profile_id": "therapist-uuid",
        "therapist_name": "Rahul Sharma",
        "phone_e164": "+919999999999",
        "current_balance": 428,
        "total_recharged_amount": 1000,
        "total_commission_deducted": 572,
        "last_recharge_at": "2026-06-01T10:00:00+05:30",
        "last_deduction_at": "2026-06-02T11:00:00+05:30",
        "balance_status": "sufficient"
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

## 11.2 Get Therapist Finance Summary

```http
GET /api/v1/admin/finance/therapists/{therapist_profile_id}/summary
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist": {
      "therapist_profile_id": "therapist-uuid",
      "full_name": "Rahul Sharma",
      "phone_e164": "+919999999999"
    },
    "balance": {
      "current_balance": 428,
      "total_recharged_amount": 1000,
      "total_commission_deducted": 572,
      "total_manual_credit": 0,
      "total_manual_debit": 0
    },
    "commission_profile": {
      "code": "regular",
      "name": "Regular"
    },
    "eligibility": {
      "can_receive_new_booking": true,
      "can_accept_extension": true
    }
  }
}
```

---

## 11.3 List Recharges

```http
GET /api/v1/admin/finance/recharges?status=success&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "recharge_id": "recharge-uuid",
        "recharge_code": "RCH-20260601-0001",
        "therapist_name": "Rahul Sharma",
        "amount": 500,
        "gateway": "razorpay",
        "status": "success",
        "gateway_payment_id": "pay_xxx",
        "credited_at": "2026-06-01T10:05:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 10
    }
  }
}
```

---

## 11.4 List Commission Deductions

```http
GET /api/v1/admin/finance/commission-deductions?therapist_profile_id=uuid&page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "deduction_id": "deduction-uuid",
        "deduction_code": "DED-20260602-0001",
        "therapist_name": "Rahul Sharma",
        "patient_name": "Amit Sharma",
        "session_id": "session-uuid",
        "therapy_type_code": "bpt",
        "session_fee_amount": 600,
        "commission_percentage": 12,
        "commission_amount": 72,
        "balance_before": 500,
        "balance_after": 428,
        "deducted_at": "2026-06-02T11:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 20
    }
  }
}
```

---

## 11.5 List Ledger Entries

```http
GET /api/v1/admin/finance/therapists/{therapist_profile_id}/ledger?page=1&page_size=20
```

### Response

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "ledger_id": "ledger-uuid",
        "ledger_code": "LED-20260602-0001",
        "entry_type": "commission_deduction",
        "direction": "debit",
        "amount": 72,
        "balance_before": 500,
        "balance_after": 428,
        "reference_type": "commission_deduction",
        "reference_id": "deduction-uuid",
        "created_at": "2026-06-02T11:00:00+05:30"
      }
    ],
    "pagination": {
      "page": 1,
      "page_size": 20,
      "total": 30
    }
  }
}
```

---

# 12. APIs - Super Admin Side

These APIs require:

```text
Role: super_admin
```

---

## 12.1 Manual Balance Adjustment

```http
POST /api/v1/admin/finance/therapists/{therapist_profile_id}/balance-adjustments
```

### Request

```json
{
  "adjustment_type": "credit",
  "amount": 500,
  "reason": "Offline payment collected and verified.",
  "voucher_or_reference_code": "VCH-1001"
}
```

For debit:

```json
{
  "adjustment_type": "debit",
  "amount": 200,
  "reason": "Correction for wrongly credited amount.",
  "voucher_or_reference_code": "CORR-2001"
}
```

### Validation

```text
role = super_admin
amount > 0
adjustment_type in credit/debit
reason required
voucher_or_reference_code required
therapist exists
```

### Response

```json
{
  "success": true,
  "data": {
    "adjustment_id": "adjustment-uuid",
    "adjustment_code": "ADJ-20260602-0001",
    "adjustment_type": "credit",
    "amount": 500,
    "balance_before": 428,
    "balance_after": 928,
    "status": "applied"
  }
}
```

### Transaction

```text
1. Lock therapist_commission_balances row
2. Insert balance_adjustments
3. Insert commission_ledger_entries
4. Update therapist_commission_balances
5. Insert audit_logs
6. Create therapist notification
7. Re-evaluate balance eligibility
```

---

## 12.2 Change Therapist Commission Profile

```http
POST /api/v1/admin/finance/therapists/{therapist_profile_id}/commission-profile
```

### Request

```json
{
  "commission_profile_code": "gold",
  "reason": "Promoted to Gold profile due to strong performance."
}
```

### Validation

```text
role = super_admin
commission profile must exist and be active
reason required
therapist exists
```

### Response

```json
{
  "success": true,
  "data": {
    "therapist_profile_id": "therapist-uuid",
    "old_commission_profile_code": "regular",
    "new_commission_profile_code": "gold",
    "effective_from": "2026-06-02T12:00:00+05:30"
  }
}
```

### Transaction

```text
1. Close current therapist_commission_profile_history row by setting effective_to = now()
2. Insert new therapist_commission_profile_history row
3. Insert audit_logs
4. Notify therapist, optional
```

### Important Rule

This affects only future completed sessions.

---

## 12.3 List Commission Profiles

```http
GET /api/v1/admin/finance/commission-profiles
```

### Response

```json
{
  "success": true,
  "data": {
    "profiles": [
      {
        "code": "regular",
        "name": "Regular",
        "is_active": true,
        "slabs": [
          {
            "from_session_count": 1,
            "to_session_count": 15,
            "commission_percentage": 12
          },
          {
            "from_session_count": 16,
            "to_session_count": 30,
            "commission_percentage": 8
          },
          {
            "from_session_count": 31,
            "to_session_count": null,
            "commission_percentage": 5
          }
        ]
      }
    ]
  }
}
```

---

## 12.4 Update Commission Slabs

```http
PUT /api/v1/admin/finance/commission-profiles/{profile_code}/slabs
```

### Request

```json
{
  "reason": "Updated commission slabs for new pricing strategy.",
  "slabs": [
    {
      "from_session_count": 1,
      "to_session_count": 15,
      "commission_percentage": 12
    },
    {
      "from_session_count": 16,
      "to_session_count": 30,
      "commission_percentage": 8
    },
    {
      "from_session_count": 31,
      "to_session_count": null,
      "commission_percentage": 5
    }
  ]
}
```

### Validation

```text
role = super_admin
reason required
slabs must not overlap
from_session_count must be positive
to_session_count must be null only for final slab
commission_percentage >= 0
```

### Behavior

Recommended safe approach:

```text
Do not update old slab rows directly.
Set old active slabs effective_to = now().
Insert new slab rows with effective_from = now().
```

### Response

```json
{
  "success": true,
  "data": {
    "profile_code": "regular",
    "updated": true,
    "effective_from": "2026-06-02T12:00:00+05:30"
  }
}
```

### Transaction

```text
1. Lock commission profile
2. Close current active slabs
3. Insert new slabs
4. Insert audit_logs
```

---

# 13. Low Balance Evaluation Logic

Run after:

```text
successful recharge
commission deduction
manual adjustment
```

## Logic

```text
if current_balance < low_balance_warning_threshold:
    create low balance notification

if current_balance < minimum_active_balance_threshold:
    therapist cannot receive new bookings or accept extensions
```

## Important Design Choice

Do not blindly set:

```text
therapist_profiles.operational_status = inactive
```

for every low balance case if admin status is being used separately.

Better approach:

```text
Booking and Extension modules should check balance eligibility directly.
```

Optional UI field:

```text
balance_status = sufficient / low / below_minimum / negative
```

---

# 14. Notifications

## Therapist Notifications

| Event | Notification |
|---|---|
| Recharge successful | “Your commission balance has been credited.” |
| Recharge failed | “Your recharge failed. Please try again.” |
| Commission deducted | Optional: “Commission deducted for completed session.” |
| Low balance | “Your commission balance is low. Please recharge.” |
| Below minimum balance | “Recharge required to receive new bookings.” |
| Manual adjustment | “Your commission balance was adjusted by admin.” |
| Commission profile changed | Optional notification |

## Admin Dashboard Notifications

| Event | Notification |
|---|---|
| Failed recharge | Dashboard indicator |
| Therapist balance below threshold | Dashboard indicator |
| Negative balance beyond limit | Dashboard indicator |
| Payment webhook processing failed | Dashboard indicator |

---

# 15. Audit Logs

Create audit logs for:

```text
manual balance credit
manual balance debit
commission profile change
commission slab change
manual recharge credit, if supported
payment correction
```

No audit log required for normal session commission deduction because `commission_deductions` and `commission_ledger_entries` capture it.

Example audit log:

```json
{
  "action_code": "finance.balance_adjustment",
  "subject_type": "therapist_profile",
  "subject_id": "therapist-uuid",
  "reason": "Offline payment collected and verified.",
  "old_values": {
    "current_balance": 428
  },
  "new_values": {
    "current_balance": 928
  }
}
```

---

# 16. Error Codes

| Error Code | Meaning |
|---|---|
| `COMMISSION_BALANCE_NOT_FOUND` | Therapist balance row missing. |
| `THERAPIST_NOT_APPROVED` | Therapist cannot recharge before approval. |
| `THERAPIST_SUSPENDED` | Suspended therapist cannot perform this action. |
| `RECHARGE_AMOUNT_TOO_LOW` | Amount is below minimum recharge. |
| `RECHARGE_NOT_FOUND` | Recharge record not found. |
| `RECHARGE_ALREADY_CREDITED` | Recharge already credited. |
| `PAYMENT_SIGNATURE_INVALID` | Razorpay signature invalid. |
| `PAYMENT_EVENT_DUPLICATE` | Duplicate webhook event. |
| `COMMISSION_ALREADY_DEDUCTED` | Session already has deduction. |
| `SESSION_NOT_COMPLETED` | Cannot deduct commission before completion. |
| `COMMISSION_PROFILE_NOT_FOUND` | No profile found. |
| `COMMISSION_SLAB_NOT_FOUND` | No slab matched session count. |
| `BALANCE_ADJUSTMENT_REASON_REQUIRED` | Manual adjustment reason missing. |
| `VOUCHER_REFERENCE_REQUIRED` | Voucher/reference code missing. |
| `SUPER_ADMIN_REQUIRED` | Action allowed only for Super Admin. |
| `INVALID_COMMISSION_SLAB` | Slab definition invalid. |

---

# 17. Important Transactions

## 17.1 Recharge Credit Transaction

```text
Lock therapist_recharges
Lock therapist_commission_balances
Validate recharge not already credited
Update recharge success
Insert ledger credit
Update balance summary
Update payment event processed
Create notification
```

---

## 17.2 Commission Deduction Transaction

```text
Lock treatment_session
Lock therapist_commission_balances
Check deduction does not exist
Calculate commission
Insert commission_deductions
Insert ledger debit
Update balance summary
Create low-balance notification if required
```

---

## 17.3 Manual Adjustment Transaction

```text
Lock therapist_commission_balances
Insert balance_adjustments
Insert ledger entry
Update balance summary
Insert audit log
Notify therapist
```

---

## 17.4 Commission Slab Update Transaction

```text
Lock commission profile
Close old active slabs
Insert new slabs
Insert audit log
```

---

# 18. Service Layer Design

Recommended services:

```text
TherapistCommissionService
  - GetMyBalance(ctx, therapistUserID)
  - ListMyRecharges(ctx, therapistUserID, filters)
  - GetMyRecharge(ctx, therapistUserID, rechargeID)
  - ListMyDeductions(ctx, therapistUserID, filters)
  - ListMyLedger(ctx, therapistUserID, filters)

RechargeService
  - CreateRechargeOrder(ctx, therapistUserID, req)
  - ProcessRazorpayWebhook(ctx, payload, signature)
  - CreditSuccessfulRecharge(ctx, rechargeID, paymentContext)

CommissionDeductionService
  - DeductForCompletedSession(ctx, sessionID)
  - CalculateCommission(ctx, session, plan, therapist)

BalanceService
  - GetBalance(ctx, therapistProfileID)
  - ApplyCredit(ctx, therapistProfileID, amount, reference)
  - ApplyDebit(ctx, therapistProfileID, amount, reference)
  - EvaluateBalanceEligibility(ctx, therapistProfileID)

AdminFinanceService
  - ListTherapistBalances(ctx, filters)
  - GetTherapistFinanceSummary(ctx, therapistProfileID)
  - ListRecharges(ctx, filters)
  - ListCommissionDeductions(ctx, filters)
  - ListTherapistLedger(ctx, therapistProfileID, filters)

SuperAdminFinanceService
  - AdjustBalance(ctx, superAdminUserID, therapistProfileID, req)
  - ChangeTherapistCommissionProfile(ctx, superAdminUserID, therapistProfileID, req)
  - ListCommissionProfiles(ctx)
  - UpdateCommissionSlabs(ctx, superAdminUserID, profileCode, req)
```

Repositories:

```text
TherapistCommissionBalanceRepository
TherapistRechargeRepository
PaymentGatewayEventRepository
CommissionProfileRepository
CommissionSlabRepository
TherapistCommissionProfileHistoryRepository
CommissionDeductionRepository
CommissionLedgerRepository
BalanceAdjustmentRepository
TreatmentSessionRepository
TreatmentPlanRepository
TherapistProfileRepository
AuditRepository
NotificationRepository
ConfigRepository
IdempotencyRepository
```

---

# 19. API Permission Rules

| API | Role |
|---|---|
| Get own balance | therapist |
| Create recharge order | therapist |
| List own recharges | therapist |
| List own deductions | therapist |
| List own ledger | therapist |
| Razorpay webhook | public webhook with signature verification |
| Deduct commission internal API | internal/system only |
| Balance eligibility internal API | internal/system only |
| List all therapist balances | admin/super_admin |
| View therapist finance summary | admin/super_admin |
| List all recharges | admin/super_admin |
| List commission deductions | admin/super_admin |
| Manual balance adjustment | super_admin |
| Change therapist commission profile | super_admin |
| Update commission slabs | super_admin |

---

# 20. Idempotency Requirements

## Must Be Idempotent

```text
Razorpay webhook processing
Recharge balance credit
Session commission deduction
Manual balance adjustment
Commission slab update
```

## Recommended Protection

```text
payment_gateway_events unique(gateway, gateway_event_id)
commission_deductions unique(treatment_session_id)
commission_ledger_entries reference_type + reference_id check
idempotency_keys for manual adjustments
therapist_recharges status check before credit
```

---

# 21. MVP Implementation Order

Recommended build order:

```text
1. Seed commission profiles and slabs
2. Create therapist commission balance on therapist approval
3. Therapist get balance API
4. Therapist create recharge order API
5. Razorpay webhook event storage
6. Razorpay webhook verification and recharge credit
7. Therapist recharge history APIs
8. Internal commission deduction service
9. Ledger entries and balance update
10. Low-balance notification
11. Admin finance listing APIs
12. Super Admin manual balance adjustment
13. Super Admin commission profile change
14. Super Admin slab update
```

---

# 22. Final Recommendation

The safest design rule for this module is:

```text
Never update therapist balance without creating a ledger entry.
Never process Razorpay success without idempotency.
Never deduct commission twice for the same session.
Never recalculate old commission after profile/slab changes.
Never allow normal Admin to manually adjust balance.
```

For MVP, keep finance simple but auditable:

```text
Recharge credits balance.
Completed session deducts commission.
Ledger records every movement.
Super Admin can correct balance with reason.
No patient payments.
No withdrawals.
No refunds.
```

Next recommended module:

```text
Step 3D.7 - Notification Module LLD + APIs
```