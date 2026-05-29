# Home Visit Physiotherapy App — MVP Scope Finalization and System Boundary

**Version:** v1  
**Stage:** Step 3A — MVP Scope Finalization and System Boundary  
**Source:** Reviewed Product Requirement Understanding Document: `client_requirement_polished.md`  
**Purpose:** Freeze the MVP scope, product boundaries, system responsibilities, and high-level module ownership before moving to HLD, DB schema, LLD, and API design.

---

## 1. Executive Summary

The MVP will allow patients to book home-visit physiotherapy treatment, allow verified therapists to accept/reject treatment requests, and allow admins to control therapist onboarding, matching fallback, treatment plans, sessions, commission balance, and operational exceptions.

The MVP is not a generic marketplace and not a patient payment platform. It is a controlled service platform where:

1. Patients create treatment booking requests.
2. The backend matches eligible therapists asynchronously.
3. Therapists accept/reject one-by-one with a short response window.
4. The system creates a treatment plan and sessions after acceptance or admin assignment.
5. Sessions are verified through patient-provided Start OTP and End OTP.
6. Therapist commission is deducted from prepaid commission balance only after completed sessions.
7. Admins retain control over sensitive operational actions.

---

## 2. MVP Goal

The goal of the MVP is to launch a working version that proves the core business flow:

> A patient can request home physiotherapy, the platform can assign an approved therapist, the therapist can complete a verified session, and the platform can deduct commission from the therapist's prepaid commission balance.

The MVP should prioritize correctness, operational control, and simple workflows over advanced automation.

---

## 3. Primary System Users

| User Type | Included in MVP | Description |
|---|---:|---|
| Patient | Yes | Books treatment, manages booking location, shares OTPs, continues/cancels/pauses treatment, receives notifications. |
| Therapist | Yes | Completes onboarding, uploads documents, receives requests, accepts/rejects, performs sessions, submits first-session assessment, manages commission balance. |
| Admin | Yes | Handles daily operations, reviews therapists, monitors bookings/plans/sessions, handles fallback and exceptions. |
| Super Admin | Yes | Handles sensitive actions such as commission slabs, balance adjustments, suspension, and global configuration. |
| System | Yes | Performs async matching, timeout handling, session status transitions, commission calculation, notification creation, and audit logging. |

---

## 4. Application Surfaces in MVP

| Surface | MVP Responsibility |
|---|---|
| Patient App | Login, profile/location, treatment booking request, OTP visibility, treatment continuation, pause/cancel, notifications. |
| Therapist App | Login, onboarding/profile/documents, availability, request alert, accept/reject, patient location redirection, session OTP entry, first-session assessment, recharge/balance view, notifications. |
| Admin Web Panel | Therapist approval, patient view, booking fallback, treatment/session monitoring, finance/commission control, configuration, audit logs, dashboard indicators. |
| Backend API | Auth integration, domain rules, matching, workflows, data persistence, payment webhook handling, notifications, audit logging. |
| Background Workers / Jobs | Matching workflow, auto-timeout, session expiry/not-fulfilled marking, pause expiry, notification delivery, payment reconciliation support. |

---

## 5. Core MVP Domain Boundaries

The MVP must keep the following domain concepts separate.

| Domain Concept | Meaning | Why It Must Be Separate |
|---|---|---|
| User/Auth Identity | Login identity and sessions | Auth is not the same as profile or business eligibility. |
| Patient Profile | Patient-specific details | Used for patient experience and contact, not booking history itself. |
| Therapist Profile | Therapist professional details | Needed for onboarding, approval, matching, and admin review. |
| Therapist Onboarding | Profile/document approval lifecycle | A logged-in therapist must not automatically receive requests. |
| Booking Request | Patient's request for treatment | Owns matching lifecycle before therapist assignment. |
| Matching Attempt | Each therapist notification attempt | Needed for 20-second timeout, reject, retry, and audit. |
| Treatment Plan | Ongoing patient-therapist treatment relationship | Created only after therapist acceptance or admin assignment. |
| Session | Individual home visit under a treatment plan | Owns OTPs, scheduled time, status, completion, commission trigger. |
| First Session Assessment | Therapist recommendation after first session | Drives continuation prompt and extension flow. |
| Extension Request | Patient's request to continue with same therapist | Must be accepted by therapist before sessions are appended. |
| Commission Balance | Therapist prepaid platform commission balance | Internal accounting only; not a wallet. |
| Commission Ledger | Session-wise commission deduction history | Needed for audit, finance visibility, and balance traceability. |
| Notification | In-app/push/dashboard communication event | Keeps users informed without tightly coupling modules. |
| Audit Log | Sensitive admin/system action log | Required for operational trust and finance safety. |

---

## 6. Final MVP Scope — P0 Launch Features

### 6.1 Auth and Simple RBAC

MVP includes:

- Patient login using mobile OTP.
- Therapist login using mobile OTP.
- Admin login using email + password + mobile OTP.
- JWT access token and refresh-token session handling, as per existing Auth design.
- Simple RBAC roles:
  - `patient`
  - `therapist`
  - `admin`
  - `super_admin`
- Permission checks in backend APIs.
- No complex RBAC management UI in MVP.

System boundary:

- Auth owns identity, credentials, OTP verification, sessions, and token lifecycle.
- Profile modules own patient/therapist business details.

---

### 6.2 Therapist Onboarding and Approval

MVP includes:

- Therapist OTP login.
- Therapist profile completion.
- Mandatory profile fields:
  - Full name
  - Mobile number
  - Gender
  - Date of birth
  - Profile photo
  - Qualification: BPT / MPT / PhD / Pediatric, etc.
  - Years of experience
  - Therapy types/specializations handled
  - Current address
  - Service/base location
  - Available working days and time windows
  - Preferred service radius or service areas
- Optional profile fields:
  - Email
  - Languages known
  - Short bio
  - Previous work experience details
- Mandatory documents:
  - Government ID proof
  - Qualification certificate
  - Professional registration certificate, if applicable
  - Profile photo
- Optional documents:
  - Experience certificate
  - Additional specialization certificate
- Admin review and approve/reject flow.
- Rejected therapists can resubmit.
- Admin approves/rejects the therapist profile as a whole in MVP.
- Critical profile/document updates after approval require re-review.

Therapist onboarding statuses:

| Status | Meaning |
|---|---|
| `profile_incomplete` | Therapist has logged in but not completed required onboarding. |
| `pending_review` | Therapist submitted profile/documents and is waiting for admin review. |
| `approved` | Therapist is approved by admin. |
| `rejected` | Therapist was rejected and may resubmit if allowed. |
| `pending_re_review` | Therapist changed critical details after approval and needs admin review again. |

Therapist can receive booking requests only if:

- Profile is complete.
- Required documents are submitted.
- Onboarding status is `approved`.
- Therapist status is `active`.
- Availability is added.
- Commission balance is above configured threshold.
- Therapist is not suspended or blocked.
- Therapist matches booking rules.

System boundary:

- Therapist can recharge commission balance only after admin approval.
- Existing treatment plans can continue during re-review unless admin suspends the therapist.

---

### 6.3 Patient Profile and Booking Location

MVP includes:

- Patient OTP login.
- Basic patient profile.
- Saved booking locations.
- Last-used booking location prefill.
- Booking location separate from profile address.

Booking location behavior:

1. If patient has a last used booking location, prefill it.
2. If saved locations exist, allow selection.
3. Otherwise, ask patient to add a new booking location.
4. Use booking location for therapist matching.

System boundary:

- Changing phone number is not a simple profile update because phone number is auth identity.
- Treatment-specific address changes may require admin review if they affect therapist feasibility.

---

### 6.4 Treatment Booking Request

MVP includes patient-created treatment booking requests.

Patient submits:

| Field | MVP Rule |
|---|---|
| Therapy type | BPT, MPT, PhD, Pediatric |
| Fee | Fixed globally for MVP: BPT ₹600, MPT ₹900, PhD ₹1,200, Pediatric ₹700 |
| Patient gender | Required during booking |
| Therapist gender rule | Female patient can choose female-only or allow male; male patient must match male therapist only |
| Date | Patient selects first session date |
| Preferred start time | Patient selects start time only, not a duration slot |
| Symptoms | Optional |
| Booking location | Required |

Important MVP rule:

- The first booking creates only one initial session after therapist assignment.
- Patient should not expect instant assignment.
- Patient sees: “We are finding the best therapist for your request. Please check back after sometime.”

System boundary:

- Booking request owns matching lifecycle.
- Booking request is not a treatment plan.
- Booking request is not a session.

---

### 6.5 Therapist Availability

MVP uses simple availability windows, not a full calendar system.

MVP includes:

- Therapist working days.
- Therapist available time windows.
- Standard session duration assumption: 60 minutes.
- Optional buffer time can be configured later.
- Existing scheduled sessions are checked to avoid overlap.

Example:

If patient selects 9:00 AM, the system treats the expected busy window as 9:00 AM to 10:00 AM.

Therapist is considered available only if:

1. Therapist works on that day.
2. Preferred start time falls inside an availability window.
3. Expected session duration does not exceed availability window.
4. Therapist has no overlapping scheduled session.

System boundary:

- Patient does not select 9–10 AM style fixed slots.
- Therapist does not need a complex calendar UI in MVP.

---

### 6.6 Matching and Assignment

MVP includes asynchronous backend-controlled matching.

Eligibility filters:

- Therapist onboarding status is `approved`.
- Therapist status is `active`.
- Therapist is not suspended.
- Balance is above minimum active threshold.
- Therapist supports requested therapy type.
- Therapist matches gender rule.
- Therapist is available at preferred start time.
- Therapist is within configured distance range.

Distance/radius strategy:

- Try therapists within 5 km.
- Then 6 km.
- Then 7 km.
- If no therapist accepts within 7 km, admin intervention is required.
- No zone-based fallback in MVP.

Sorting priority:

1. Gender preference.
2. Availability match.
3. Lower distance from patient.
4. Lower active treatment plan count.
5. Lower therapist-caused unfulfilled session count.
6. Active/eligible status.

Therapist notification cycle:

- Notify therapists one at a time.
- Each therapist gets 20 seconds to accept or reject.
- If no response, auto-timeout and move to next therapist.
- If all matched therapists are tried once, repeat the same list one more time.
- This means total matching attempts can be up to `2N`, where `N` is the matched therapist count.
- If no therapist accepts, booking moves to admin fallback.

System boundary:

- Matching should run as a backend workflow/background process.
- Patient app should not hold a synchronous request while matching is happening.
- Admin can manually assign therapist if matching fails.

---

### 6.7 Treatment Plan Management

MVP includes treatment plan creation after:

1. Therapist accepts a booking request, or
2. Admin manually assigns a therapist.

Treatment plan stores:

- Patient
- Therapist
- Therapy type
- Fee snapshot
- Frequency
- Fixed preferred slot/start time
- Plan status
- Planned session count
- Completed session count

Treatment plan statuses:

| Status | Meaning |
|---|---|
| `active` | Treatment is ongoing. |
| `paused` | Treatment is temporarily paused. |
| `completed` | Plan is completed and no active extension is pending. |
| `cancelled` | Plan was cancelled before completion. |

System boundary:

- Treatment plan is the long-running care relationship.
- Individual visits are stored as sessions.
- Therapist cannot directly cancel or modify a treatment plan in MVP.

---

### 6.8 Session Management and OTP Verification

MVP includes session generation and verification using Start OTP and End OTP.

Session fields/concepts:

- Treatment plan ID
- Scheduled date and time
- Start OTP
- End OTP
- `is_first_session`
- Status
- OTP visibility window
- Start/end timestamps
- Not-fulfilled reason, if applicable

Session statuses:

| Status | Meaning |
|---|---|
| `scheduled` | Session is planned and not yet started. |
| `started` | Start OTP has been verified. |
| `completed` | End OTP has been verified and session is completed. |
| `not_fulfilled` | Session did not happen or was not started/completed within allowed rules. |
| `cancelled` | Session was cancelled due to plan cancellation or admin action. |
| `rescheduled` | Optional status if required for pause/admin rescheduling. |

OTP rules:

- Start OTP and End OTP are visible only to the patient.
- OTPs become visible 30 minutes before scheduled session start time.
- Start OTP expires if not used within the scheduled day window.
- End OTP expires when session is completed, cancelled, or marked not fulfilled.
- OTPs are valid only for the specific session and cannot be reused.
- Patient does not need separate post-End-OTP confirmation; sharing End OTP is treated as confirmation.

Not fulfilled rule:

- System can mark a session as `not_fulfilled` if it is not started within the allowed time window.
- Admin can manually mark/correct session status with a mandatory audit reason.
- Therapist alone cannot mark a session as not fulfilled.

Not-fulfilled reason categories:

- Therapist did not arrive.
- Patient unavailable.
- Patient refused OTP/service.
- Wrong location/contact issue.
- Technical issue.
- Admin correction.

System boundary:

- Commission deduction happens only when session becomes `completed`.
- Not-fulfilled sessions do not trigger commission deduction.
- Therapist unfulfilled count should increase only for therapist-caused missed sessions.

---

### 6.9 First Session Assessment and Continuation

MVP includes mandatory first-session assessment form.

For the first session:

- Therapist must submit First Session Assessment Form before completing the first-session completion flow.
- Additional document/photo upload is optional.

First Session Assessment Form includes:

- Patient condition summary.
- Pain/problem area.
- Initial assessment notes.
- Recommended number of additional sessions.
- Recommended frequency.
- Exercise/advice notes, optional.
- Uploaded supporting document/photo, optional.
- Other details if required.

After first session completion:

1. Patient receives continuation prompt.
2. Prompt shows therapist-recommended session count and frequency.
3. Patient can accept, modify, or decline.
4. Patient confirmation is mandatory before additional sessions are created.

Patient options:

| Option | Result |
|---|---|
| Yes, continue | Create extension request using therapist recommendation. |
| Modify request | Patient changes session count/frequency/start date and submits extension request. |
| No | Ask optional reason, mark plan completed, guide patient to new booking if needed. |
| Ignore | After configurable expiry, plan is marked completed. |

Allowed extension session counts:

- 7
- 10
- 15
- 20
- 30

Custom count is not allowed in MVP unless enabled later by admin configuration.

---

### 6.10 Treatment Extension

MVP includes treatment extension with same therapist.

Extension is allowed:

- After first session completion.
- Before the last session.
- After the last session if the plan is recently completed.
- Only when the current treatment plan is active or recently completed.

Extension request fields:

- Treatment plan ID
- Requested session count
- Frequency
- Preferred start date
- Source: therapist recommendation or patient modification
- Status

Therapist response:

- Accept
- Reject with optional reason

MVP rules:

- Extension request is always sent to the same therapist.
- Therapist gets 12 hours by default to accept/reject.
- Expiry duration should be configurable by Super Admin.
- If therapist rejects or does not respond, patient is asked to create a new booking.
- No automatic rematching for extension in MVP.
- Therapist cannot accept extension if commission balance is below minimum active threshold.

---

### 6.11 Treatment Pause, Resume, and Cancellation

Patient pause/resume is included in MVP because client has confirmed it is required.

Pause/resume MVP rules:

- Patient can pause treatment temporarily.
- Maximum pause duration: 7 days.
- System sends notification on the 7th day.
- Patient can continue or cancel.
- If no response, system auto-cancels on the 8th day.
- Sessions during pause are rescheduled in a simple way.

MVP simplification for pause:

- Pause applies at treatment plan level, not individual session level.
- Individual session cancellation/rescheduling by patient is not supported in MVP.
- Rescheduling during pause should use the same therapist, same preferred start time, and same frequency where possible.
- If automatic rescheduling is not feasible, admin handles manually.

Patient cancellation:

- Patient can cancel full treatment plan with reason.
- Remaining sessions are marked `cancelled`.
- No commission is deducted for remaining cancelled sessions.
- Already deducted commission for completed sessions is not reversed.
- Therapist is notified.
- Patient is guided to create a new booking if needed.

Therapist cancellation/update:

- Therapist cannot directly cancel or reschedule treatment in MVP.
- Therapist can request admin support/intervention with reason.
- Admin decides whether to reschedule, reassign, pause, or cancel.

Admin reassignment is allowed only when:

- Therapist is suspended.
- Therapist has repeated Not Fulfilled sessions.
- Patient raises complaint.
- Therapist requests cancellation and admin approves.

---

### 6.12 Payment / Commission Balance

MVP includes therapist prepaid commission balance.

Core principle:

- Platform does not handle patient-to-therapist payment.
- Platform only manages advance platform commission collected from therapists.
- This is not a wallet.
- It cannot be withdrawn, transferred, or refunded.

Gateway:

- Razorpay will be used first for MVP.
- Cashfree can be added later if required.

Recharge rules:

- Minimum recharge amount: ₹500.
- Recharge is allowed only after therapist approval.
- Successful Razorpay webhook credits therapist commission balance.
- Failed or pending payment does not credit balance.

Balance thresholds:

| Config | Default |
|---|---:|
| Low balance warning threshold | ₹200 |
| Minimum active balance threshold | ₹100 |
| Negative balance limit | -₹500 |

Rules:

- If balance falls below ₹200, send low-balance warning.
- If balance falls below ₹100, therapist cannot receive new bookings or accept extensions.
- Existing sessions can continue.
- Balance can become negative because commission is deducted per completed session.
- If balance goes below negative limit, therapist can continue already scheduled sessions but cannot receive or accept any new booking/extension.

Commission deduction:

- Deduct commission only after session status becomes `completed`.
- Commission is based on therapy fee, therapist commission profile, and completed session count within the same treatment plan.

Commission profiles:

| Profile | Sessions 1–15 | Sessions 16–30 | Sessions 31+ |
|---|---:|---:|---:|
| Regular | 12% | 8% | 5% |
| Gold | 9% | 7% | 5% |

Admin/Super Admin finance rules:

- Normal Admin can view balances and recharge history.
- Super Admin can do manual credit/debit corrections.
- Manual adjustment requires amount, type, reason, voucher/reference code, and audit log.
- Commission slab changes are Super Admin only and apply only to future completed sessions.

---

### 6.13 Notifications

MVP notification channels:

| Channel | Included in MVP | Usage |
|---|---:|---|
| Push notification | Yes | Patient and therapist important events. |
| In-app notification | Yes | Patient and therapist notification center/event list. |
| Admin dashboard indicators | Yes | Admin operational alerts. |
| SMS | Only Auth OTP | MSG91 OTP only. |
| WhatsApp | No | Not used in MVP. |
| Email | No | Not required in MVP. |

Therapist booking alert:

- If therapist app is open: show in-app real-time alert with 20-second timer.
- If app is background/closed: send push notification.
- If WebSocket is too costly for MVP, use push notification + short polling while app is open.

Patient notifications:

- Booking request submitted.
- Therapist assigned.
- Session scheduled.
- First session continuation prompt.
- Session not fulfilled.
- Treatment paused/resumed/cancelled.
- Extension accepted/rejected.

Therapist notifications:

- Onboarding submitted/approved/rejected/resubmission requested.
- New booking request.
- Booking assigned by admin.
- Session not fulfilled.
- Low balance warning.
- Therapist status changed.
- Treatment extension request/result.

Admin dashboard indicators:

- New therapist submitted for review.
- Therapist document resubmitted.
- No therapist accepted booking.
- Therapist balance below threshold.
- High unfulfilled session count.
- Failed recharge/manual credit needed.

---

### 6.14 Admin and Super Admin Scope

MVP includes two admin roles.

| Role | Scope |
|---|---|
| Admin | Operational actions: review therapists, view patients, monitor bookings/plans/sessions, manual assignment, deactivate therapist temporarily, dashboard alerts. |
| Super Admin | Sensitive actions: commission slabs, balance adjustments, therapist suspension, global configuration, admin overrides. |

Admin capabilities:

- View and review therapist onboarding.
- Approve/reject therapist profile with reason.
- View patient profile and treatment history.
- View incoming booking requests.
- Manually assign therapist after matching failure.
- View treatment plans and sessions.
- Mark session status manually in rare cases with audit note.
- Deactivate therapist temporarily.
- View finance records.
- View dashboard indicators.

Super Admin capabilities:

- Suspend/reactivate therapists.
- Change commission slabs.
- Change global thresholds and matching config.
- Manually credit/debit therapist balance.
- Manage sensitive configuration.

Mandatory reason notes are required for:

- Therapist onboarding rejection.
- Therapist suspension/reactivation.
- Manual balance credit/debit.
- Commission profile change.
- Treatment plan cancellation.
- Treatment plan reassignment.
- Session status manual override.
- Patient deactivation.

---

## 7. Explicitly Out of Scope for MVP

The following are not part of MVP:

1. Patient paying therapist inside the app.
2. Online consultation fee collection from patient.
3. Therapist withdrawal or payout.
4. Wallet transfers.
5. Refund automation.
6. GST invoice per session.
7. WhatsApp notifications.
8. Email notifications.
9. Live location tracking.
10. Route optimization.
11. Full therapist calendar system.
12. Zone-based fallback matching.
13. Automated therapist replacement/rematching for extension.
14. Multi-therapist bidding marketplace.
15. Full trust scoring algorithm beyond unfulfilled session count.
16. Notification template editor.
17. Complex feature flag system.
18. Complex RBAC management UI.
19. Medical data editing by admin.
20. Document-level approval workflow for therapist documents.
21. Custom extension session count by patient.
22. Patient individual-session cancellation/rescheduling from app.
23. Therapist direct cancellation/rescheduling of sessions/plans.

---

## 8. System Boundary

### 8.1 Inside the Backend System

The backend owns:

- Auth integration and access control.
- Patient profile and booking locations.
- Therapist profile, onboarding, approval, and eligibility.
- Booking request lifecycle.
- Matching workflow and therapist notification attempts.
- Treatment plan lifecycle.
- Session lifecycle and OTP validation.
- First-session assessment.
- Extension request lifecycle.
- Pause/resume/cancellation rules.
- Commission calculation and ledger.
- Therapist commission balance.
- Razorpay order/webhook handling.
- Notification event creation.
- Admin operational actions.
- Audit logging.
- Global configuration.

---

### 8.2 Outside the Backend System

The backend does not own:

- Patient-to-therapist money transfer.
- Therapist payouts.
- Physical service quality verification beyond OTP/session records.
- Medical diagnosis validation.
- Live therapist tracking.
- WhatsApp delivery.
- Email delivery.
- GST invoice generation.
- Advanced clinical record management.

---

### 8.3 External Integrations in MVP

| Integration | Purpose | MVP Usage |
|---|---|---|
| MSG91 | OTP delivery | Auth OTP for patient, therapist, admin mobile verification. |
| Razorpay | Therapist recharge | Create recharge order and process success/failure webhook. |
| Push notification provider | Push notifications | Patient and therapist push alerts. Likely FCM for Android. |
| Google Maps | Location redirection | Therapist can open patient location in Google Maps. No live tracking. |
| File storage | Uploaded documents/forms | Therapist documents and optional first-session attachments. |

---

## 9. Technical Boundary Recommendation

For MVP, use a modular monolith backend.

Recommended setup:

- Backend: Golang modular monolith.
- Database: PostgreSQL.
- File storage: object storage such as AWS S3 or equivalent.
- OTP: MSG91.
- Payment gateway: Razorpay.
- Admin Web: React or equivalent web frontend.
- Patient/Therapist App: Mobile apps or mobile-first frontend based on business choice.
- Deployment: VPS/cloud server with Nginx and HTTPS.

Why modular monolith:

- Faster to build.
- Easier for interns/junior developers.
- Simpler deployments.
- Better consistency across modules.
- Can still keep module boundaries clean for future extraction.

---

## 10. MVP Module List for HLD

The HLD should be designed around these modules:

1. Auth & Session Module
2. User/Profile Module
3. Patient Location Module
4. Therapist Onboarding Module
5. Therapist Availability Module
6. Booking & Matching Module
7. Treatment Plan Module
8. Session Management Module
9. First Session Assessment Module
10. Extension Request Module
11. Pause/Cancellation Module
12. Payment / Recharge Module
13. Commission Ledger Module
14. Notification Module
15. Admin Management Module
16. Configuration Module
17. Audit Log Module
18. File/Media Upload Module

---

## 11. Key Status Lifecycles

### 11.1 Booking Request Status

| Status | Meaning |
|---|---|
| `requested` | Patient submitted booking request. |
| `matching` | Backend matching is running. |
| `pending_therapist_response` | Request is currently sent to a therapist. |
| `accepted` | Therapist accepted request. |
| `rejected` | Therapist rejected request. |
| `timed_out` | Therapist did not respond in time. |
| `admin_intervention_required` | No therapist accepted after matching attempts. |
| `assigned` | Therapist assigned and treatment plan created/being created. |
| `cancelled` | Request cancelled before assignment. |

### 11.2 Therapist Onboarding Status

| Status | Meaning |
|---|---|
| `profile_incomplete` | Required details/documents missing. |
| `pending_review` | Submitted for admin review. |
| `approved` | Approved by admin. |
| `rejected` | Rejected with reason. |
| `pending_re_review` | Critical update requires review again. |

### 11.3 Therapist Operational Status

| Status | Meaning |
|---|---|
| `active` | Eligible if all other conditions also pass. |
| `inactive` | Not eligible for new bookings. Usually due to low balance or admin deactivation. |
| `suspended` | Blocked by Super Admin for serious issue. |

### 11.4 Treatment Plan Status

| Status | Meaning |
|---|---|
| `active` | Ongoing treatment. |
| `paused` | Temporarily paused. |
| `completed` | Completed with no active extension. |
| `cancelled` | Cancelled before completion. |

### 11.5 Session Status

| Status | Meaning |
|---|---|
| `scheduled` | Created and pending session date/time. |
| `started` | Start OTP verified. |
| `completed` | End OTP verified. |
| `not_fulfilled` | Session did not happen or was not verified. |
| `cancelled` | Cancelled due to plan cancellation/admin action. |
| `rescheduled` | Optional if rescheduling is stored as status. |

### 11.6 Extension Request Status

| Status | Meaning |
|---|---|
| `requested` | Patient requested continuation. |
| `pending_therapist_response` | Awaiting therapist response. |
| `accepted` | Therapist accepted extension. |
| `rejected` | Therapist rejected extension. |
| `expired` | Therapist did not respond before expiry. |
| `cancelled` | Patient/admin cancelled request. |

### 11.7 Recharge Status

| Status | Meaning |
|---|---|
| `created` | Recharge order created. |
| `pending` | Payment pending. |
| `success` | Payment successful and balance credited. |
| `failed` | Payment failed. |
| `manually_credited` | Admin/Super Admin credited in exceptional case. |

---

## 12. Global Configuration Required in MVP

The following values should be configurable, preferably by Super Admin:

| Config | Default MVP Value |
|---|---:|
| BPT session fee | ₹600 |
| MPT session fee | ₹900 |
| PhD session fee | ₹1,200 |
| Pediatric session fee | ₹700 |
| Therapist alert timeout | 20 seconds |
| Matching retry count | 2 rounds over matched therapist list |
| Matching radius | 5 km, 6 km, 7 km |
| Standard session duration | 60 minutes |
| OTP visible before session | 30 minutes |
| Minimum recharge amount | ₹500 |
| Low balance warning threshold | ₹200 |
| Minimum active balance threshold | ₹100 |
| Negative balance limit | -₹500 |
| Extension request expiry | 12 hours |
| Maximum pause duration | 7 days |
| Auto-cancel after pause | 8th day |

---

## 13. MVP Success Criteria

The MVP can be considered successful when the following end-to-end flows work reliably:

1. Patient can log in and create a treatment booking request.
2. Therapist can complete onboarding and admin can approve the therapist.
3. Approved therapist with sufficient balance and availability can receive a request.
4. Matching can notify therapists one-by-one and handle timeout/reject/accept.
5. Admin can manually assign therapist when matching fails.
6. Treatment plan and first session are created after therapist acceptance/assignment.
7. Patient can view OTPs only within allowed visibility window.
8. Therapist can start and complete session using Start OTP and End OTP.
9. First Session Assessment Form is captured.
10. Commission is deducted correctly after completed session.
11. Patient can continue treatment through extension flow.
12. Patient can pause/resume or cancel treatment plan according to MVP rules.
13. Therapist balance recharge through Razorpay updates commission balance correctly.
14. Admin/Super Admin can view and control operational/finance flows.
15. Sensitive admin actions are audited.
16. Push/in-app/dashboard notifications are generated for key events.

---

## 14. Main MVP Risks and Simplifications

| Risk | MVP Simplification |
|---|---|
| Matching complexity | Use radius + sorting + one-by-one notification. No zone fallback. |
| Availability complexity | Use simple availability windows, not full calendar. |
| Session disputes | Use OTP verification + reason codes + admin override. |
| Payment complexity | Only therapist prepaid commission balance. No patient payment. |
| Pause/resume complexity | Keep plan-level pause only; admin handles difficult rescheduling. |
| Notification complexity | No WhatsApp/email; use push, in-app, and dashboard indicators. |
| RBAC complexity | Use simple roles and backend permission checks. No permission management UI. |
| Document verification complexity | Admin approves profile as a whole, not each document separately. |

---

## 15. Decisions Frozen for MVP

The following decisions are considered finalized for MVP unless business changes them later:

1. Patient books a treatment request, not individual therapist marketplace slots.
2. First booking creates only one initial session.
3. Therapist must complete onboarding and admin approval before receiving requests.
4. Therapist availability uses simple availability windows.
5. Patient selects preferred start time only, not fixed slot duration.
6. Matching is asynchronous and backend-controlled.
7. Matching radius stops at 7 km before admin intervention.
8. No zone-based fallback in MVP.
9. Therapist receives request for 20 seconds.
10. Matching can try up to 2 rounds over the matched therapist list.
11. Session duration is assumed to be 60 minutes for MVP.
12. OTPs are visible to patient 30 minutes before session.
13. Patient sharing End OTP is enough confirmation for session completion.
14. First Session Assessment Form is mandatory for first session completion.
15. Additional first-session document upload is optional.
16. Extension session counts are fixed: 7, 10, 15, 20, 30.
17. Extension request is sent only to the same therapist.
18. No automatic rematching if therapist rejects extension.
19. Patient pause/resume is included in MVP with simple plan-level rules.
20. Patient can cancel full treatment plan, not individual sessions.
21. Therapist cannot directly cancel/reschedule in MVP.
22. Platform does not handle patient-to-therapist payment.
23. Razorpay is the first payment gateway.
24. Commission balance is not a wallet.
25. WhatsApp is not used in MVP.
26. Admin alerts are dashboard indicators only.
27. Admin and Super Admin roles are both included.
28. Sensitive admin actions require reason notes and audit logs.

---

## 16. Next Step After This Document

After this MVP scope and system boundary is accepted, the next design document should be:

**Step 3B — High-Level Design (HLD)**

The HLD should cover:

1. Overall architecture.
2. Modular monolith module diagram.
3. Data flow between apps, backend, DB, workers, and external systems.
4. Booking/matching lifecycle at high level.
5. Session/OTP lifecycle at high level.
6. Payment/recharge/commission lifecycle at high level.
7. Notification architecture.
8. Admin control and audit flow.
9. Deployment view.
10. Non-functional requirements for MVP.
