# Home Visit Physiotherapy App — Product Requirement Understanding Document

**Version:** v1  
**Stage:** Step 2 — Requirement Understanding  
**Source:** Raw client requirement notes shared in `client_requirement.md`  
**Purpose:** Convert rough client notes into a structured product understanding document before moving to HLD, LLD, API design, and database schema.

---

## 1. Project Overview

The product is a Home-Visit Physiotherapy platform that connects patients/customers with physiotherapists. Patients can create treatment booking requests, therapists can accept/reject assigned requests, and admins can monitor, override, and control the booking, treatment, payment commission, and notification flows.

The platform is being planned as an MVP. The first version should focus on controlled booking, therapist assignment, session verification, commission deduction, admin control, and basic notifications.

---

## 2. Product Goal

The goal of the MVP is to allow:

1. Patients to request physiotherapy treatment at home.
2. The system to find suitable therapists based on configurable matching rules.
3. Therapists to accept or reject treatment requests.
4. The platform to create and manage treatment plans and sessions.
5. Sessions to be verified through patient-provided Start OTP and End OTP.
6. Commission to be deducted from therapist prepaid commission balance after completed sessions.
7. Admins to manage therapists, bookings, treatment plans, sessions, payments, configurations, and audit logs.
8. Notifications to keep patients, therapists, and admins informed about important events.

---

## 3. Primary Actors

| Actor | Description |
|---|---|
| Patient / Customer | Books physiotherapy treatment, shares OTPs during sessions, cancels/pauses/extends treatment plans. |
| Therapist / Physiotherapist | Therapist is a service provider who logs in using mobile OTP, completes profile onboarding, uploads required documents, and becomes eligible for booking requests only after admin approval. Receives treatment requests, accepts/rejects requests, performs sessions, enters OTPs, uploads first-session documents, maintains prepaid commission balance. A newly logged-in therapist is not immediately available for bookings.
Therapist must complete onboarding and receive admin approval before becoming visible in matching. |
| Admin | Onboard New Therapist after doucment and profile verification, Manages therapists, patients, booking fallback, treatment plans, sessions, payment commission, configuration, notifications, and audit logs. |
| System | Performs matching, auto-rejects timed-out requests, creates treatment plans/sessions, calculates commission, sends notifications, applies status transitions. |

---

## 4. Application Surfaces

For MVP, the project can be understood as three main application surfaces:

| App / Panel | Primary Users | Key Responsibilities |
|---|---|---|
| Patient App | Patients | Booking request, saved locations, session OTP sharing, treatment continuation, cancellation/pause, notifications. |
| Therapist App | Therapists | Create Profile and upload relevant doucments, New request alerts, accept/reject, view patient location, start/end session using OTP, upload documents, balance alerts. |
| Admin Web Panel | Admins | Therapist approval, manual assignment, treatment monitoring, session monitoring, commission/balance management, configuration, logs. |

---

## 5. MVP Modules

The client requirements can be grouped into the following MVP modules:

1. **Booking & Matching Module**
2. **Treatment Plan Module**
3. **Session Management Module**
4. **Payment / Commission Balance Module**
5. **Admin Management Module**
6. **Notification Module**
7. **Auth & RBAC Module**

Although the client originally listed Booking, Payments, Admin, and Notification as the main modules, the requirement naturally creates two additional important domain modules: **Treatment Plan** and **Session Management**. These should be designed separately because they have their own statuses, business rules, and lifecycle.

---

## 6. Core Domain Concepts

### 6.1 Booking Request

A Booking Request is created by the patient when they request treatment. It is not the same as a session.

The request contains:

- Therapy type
- Therapist gender preference rules
- Preferred frequency
- Preferred time slot
- Symptoms, optional
- Booking location

The patient initially books for only one session.

### 6.2 Treatment Plan

A Treatment Plan is created only after a therapist accepts a booking request, or after admin manually assigns a therapist.

A treatment plan represents the ongoing relationship between:

- Patient
- Therapist
- Therapy type
- Frequency
- Fixed slot
- Planned sessions

### 6.3 Session

A Session is an individual visit under a treatment plan.

Each session has:

- Scheduled date and time
- Start OTP
- End OTP
- `is_first_session`
- Session status

### 6.4 Extension Request

An Extension Request is created when a patient wants to continue treatment with the same therapist after the initial or current planned sessions are completed.

The therapist must accept the extension before new sessions are appended.

### 6.5 Prepaid Commission Balance

This is an internal accounting balance for therapist advance platform commission.

It is not a customer wallet, therapist wallet, payout wallet, or refundable balance.

---

## 7. In-Scope for MVP

### 7.1 Patient Side

- Patient login through mobile OTP.
- Patient creates treatment booking request.
- Patient selects therapy type.
- Patient selects gender preference according to business rules.
- Patient chooses frequency and preferred time slot.
- Patient enters optional symptoms.
- Patient selects or adds booking location.
- Patient sees “We are finding the best therapist...” message after booking submission.
- Patient shares Start OTP and End OTP during session.
- Patient receives prompt after first session to continue treatment.
- Patient can request additional sessions.
- Patient can pause treatment temporarily, if included in MVP.
- Patient can cancel treatment plan.
- Patient can update contact/address details for a treatment plan.

### 7.2 Therapist Side

- Therapist login through mobile OTP.
- Therapist profile completion
- Document upload
- Admin review
- Approve/reject onboarding
- Only approved therapists can receive booking requests
- Therapist receives booking request alert.
- Therapist can accept or reject.
- If no response within timeout, request is auto-rejected.
- Therapist can view request details and patient location through Google Maps redirection.
- Therapist enters Start OTP and End OTP.
- Therapist uploads first-session document/form.
- Therapist receives missed/not-fulfilled session alerts.
- Therapist receives low balance notification.
- Therapist can request cancellation or update, but cannot directly cancel treatment plan in MVP.

### 7.3 Admin Side

- Admin login using email + password + mobile OTP.
- Admin approves/rejects therapist onboarding.
- Admin activates/deactivates/suspends therapists.
- Admin assigns commission profile to therapist.
- Admin views patient profiles and treatment history.
- Admin views booking requests.
- Admin manually assigns therapist if matching fails.
- Admin overrides matching logic with audit note.
- Admin views treatment plan details.
- Admin pauses/resumes/cancels plans.
- Admin reassigns therapist only in controlled cases.
- Admin views and updates sessions in rare audited cases.
- Admin views recharge history and commission deductions.
- Admin manually credits balance using voucher/reason.
- Admin manages therapy types, fees, commission slabs, and matching parameters.
- Admin views audit logs and notification logs.

### 7.4 Payment / Commission

- Therapist can recharge prepaid commission balance.
- Recharge can be integrated through Razorpay or Cashfree.
- On successful recharge, therapist balance increases.
- Commission is deducted only when a session is completed.
- Balance can go negative.
- Low balance prevents new bookings but does not block existing sessions.
- No patient-to-therapist payment is handled by the platform in MVP.

### 7.5 Notifications

- Patient booking/session/extension/cancellation notifications.
- Therapist booking/session/balance/status notifications.
- Admin dashboard-based alerts for operational issues.
- No notification template editor in MVP.

---

## 8. Explicitly Out of Scope for MVP

The following should not be built in the MVP unless the client changes priority:

1. Patient paying therapist inside the app.
2. Therapist withdrawals or payouts.
3. Wallet transfers.
4. Automated refunds.
5. GST invoice per session.
6. Live location tracking.
7. Notification template editor.
8. Advanced feature flags.
9. Complex RBAC permission management UI.
10. Automated therapist replacement without admin control.
11. Medical record editing by admin.
12. Full trust scoring system, beyond basic unfulfilled session count.
13. Complex route optimization.
14. Multi-therapist bidding marketplace.

---

## Therapist Onboarding Flow

### Purpose

Therapist onboarding ensures that only verified and approved physiotherapists can receive patient booking requests.

### Flow

1. Therapist logs in using mobile OTP.
2. If therapist profile is incomplete, therapist is redirected to onboarding.
3. Therapist submits required profile details.
4. Therapist uploads required verification documents.
5. Therapist profile status becomes `Pending Review`.
6. Admin reviews therapist profile and documents.
7. Admin can approve or reject the therapist.
8. If approved, therapist becomes eligible for booking requests, subject to other rules such as balance threshold, availability, and active status.
9. If rejected, therapist is notified with reason and may update/resubmit details if allowed.

### Therapist Profile Details

Therapist may need to provide:

- Full name
- Gender
- Date of birth / age
- Phone number
- Email, optional
- Profile photo
- Qualification, for example BPT, MPT, PhD, Pediatric specialization
- Years of experience
- Specialization / therapy types handled
- Service location / address
- Preferred working zones or service radius
- Available time slots
- Languages known
- Short bio, optional

### Required Documents

Therapist may need to upload:

- Government ID proof
- Qualification certificate
- Registration certificate, if applicable
- Experience certificate, optional
- Profile photo
- Any additional professional document required by admin

### Onboarding Statuses

Recommended therapist onboarding statuses:

- `Profile Incomplete`
- `Pending Review`
- `Approved`
- `Rejected`

### Eligibility Rule

Therapist can receive booking requests only if:

- Profile is complete
- Documents are submitted
- Admin approval status is `Approved`
- Therapist status is `Active`
- Therapist prepaid commission balance is above configured threshold
- Therapist is not suspended
- Therapist matches booking requirements such as gender, location, therapy type, and slot availability


## 9. Booking Flow Understanding

### 9.1 Patient Creates Treatment Booking Request

The patient submits a treatment request with:

| Field | Requirement |
|---|---|
| Therapy type | BPT, MPT, PhD, Pediatric |
| Therapy fee | BPT ₹600, MPT ₹900, PhD ₹1,200, Pediatric ₹700 |
| Gender rule | Female patients may allow male therapists or restrict to female therapists. Male patients are matched with male therapists only. Patient will be asked to select gender and accroding options will be presented |
<!-- | Frequency | Daily, alternate day, weekly | -->
| Date | selected date |
| Time slot | selected time slot |
| Symptoms | Optional text |
| Location | Booking location separate from profile location |

### 9.2 Booking Location Rule

The booking should use a dedicated booking location, not blindly use profile address.

Recommended MVP behavior:

1. If patient has a last used booking location, prefill it.
2. If saved locations exist, allow selection.
3. Otherwise, ask patient to add a new booking location.
4. Keep profile location and booking location separate.

### 9.3 Patient Expectation After Submission

The patient should not expect instant therapist assignment.

They should see a message like:

> We are finding the best therapist for your request. Please check back after sometime.

This is important because matching is backend-controlled and may require therapist acceptance or admin intervention.

---

## 10. Therapist Matching Understanding

### 10.1 Matching Strategy

Only therapists with admin-approved onboarding status are considered for matching.
A therapist is eligible for matching only if:

- Onboarding status is `Approved`
- Therapist status is `Active`
- Balance is above minimum threshold
- Therapist supports the requested therapy type
- Therapist matches gender rule
- Therapist is available in requested time slot
- Therapist is within configured distance/radius/zone
- Therapist is not suspended or blocked for new bookings

The system identifies eligible therapists around the patient location using distance/radius logic. 

Initial radius strategy:

- 5 km
- 6 km
- 7 km

The matching algorithm should sort therapists using:

1. Gender preference.
2. Availability for requested slot.
3. Distance or zone-based priority.
4. Lower number of active treatment plans.
5. Lower unfulfilled session count.
6. Active therapist status based on commission balance threshold.
7. Admin/manual suspension state.

### 10.2 Therapist Notification Cycle

Therapists are notified one at a time.

For each therapist:

1. Therapist receives request alert.
2. App buzzes/shows request for 20 seconds.
3. Therapist can accept or reject.
4. If no response within 20 seconds, system marks it as timeout/auto-reject.
5. System moves to the next eligible therapist.
6. If no therapist accepts, admin intervention is required.

### 10.3 MVP Recommendation

The matching process should be treated as an asynchronous backend workflow, not a synchronous API call from the patient app.

This avoids keeping the patient waiting and allows controlled retry, timeout, and admin fallback.

---

## 11. Treatment Plan Creation Understanding

A Treatment Plan is created after:

1. A therapist accepts the booking request, or
2. Admin manually assigns a therapist.

The system automatically:

- Assigns patient.
- Assigns therapist.
- Assigns therapy type.
- Fixes the slot.
- Sets treatment plan status to `Active`.
- Creates the initial session.

## 12. Session Lifecycle Understanding

### 12.1 Session Creation

For the initial booking, the system creates one session.

Each session contains:

- Scheduled date and time.
- Start OTP.
- End OTP.
- `is_first_session = true/false`.
- Status = `Scheduled`.

### 12.2 Before Session

- Start OTP and End OTP are generated in advance.
- OTPs are visible only to the patient.
- Therapist should not see the OTPs.

### 12.3 Session Start

1. Therapist reaches patient location.
2. Patient shares Start OTP.
3. Therapist enters Start OTP.
4. System validates OTP.
5. If valid, session status changes to `Started`.
6. If first session, therapist fills digital form and may upload document/report.

### 12.4 Session End

1. Patient shares End OTP.
2. Therapist enters End OTP.
3. System validates OTP.
4. Session status changes to `Completed`.
5. Commission is deducted from therapist prepaid commission balance.
6. If it is the first session, patient receives treatment continuation prompt.

### 12.5 Not Fulfilled Session

If OTP is not shared or session does not happen:

- Session status becomes `Not Fulfilled`.
- No commission is deducted.
- Session does not count as completed.
- Therapist unfulfilled session count increases.
- Therapist receives alert.
- Admin may later block/suspend therapist for new bookings if missed sessions exceed threshold.

### Important Clarification Needed

The system must distinguish why OTP was not shared:

- Therapist did not arrive.
- Patient was unavailable.
- Patient refused service.
- OTP issue or technical issue.
- Admin manually marked not fulfilled.

This distinction matters because only therapist-caused missed sessions should negatively affect therapist scoring.

---

## 13. First Session Continuation Flow

After the first session is completed, the therapist must fill a first-session assessment / recommendation digital form.

### 13.1 Therapist First-Session Recommendation

After entering the End OTP for the first session, the therapist is shown a form to submit the initial treatment recommendation.

Therapist submits:

- Recommended number of additional sessions
- Recommended frequency, for example daily, alternate day, or weekly
- Brief assessment notes
- Optional document/form upload, if required
- Any additional instructions for the patient

Example:

> Therapist recommends 15 more sessions after completing the first session.

Once the therapist submits this form, the patient receives a continuation prompt.

---

### 13.2 Patient Continuation Prompt

The patient sees:

> “Your therapist has recommended `<THERAPIST_RECOMMENDED_SESSION_COUNT>` more sessions with `<THERAPIST_RECOMMENDED_FREQUENCY>` frequency and some additional instructions. 
> Do you want to continue treatment with this therapist?”

Example:

> “Your therapist has recommended 15 more sessions with daily frequency and some additional instructions.  
> Do you want to continue treatment with this therapist?”

Patient can choose:

- Yes, continue
- Modify request
- No, do not continue

---

### 13.3 If Patient Selects “Yes, Continue”

If patient accepts the therapist recommendation:

1. System creates a treatment extension request.
2. Recommended number of sessions is used.
3. Recommended frequency is used, unless patient is allowed to change it.
4. Extension request is sent to the same therapist for confirmation.
5. If therapist confirms, new sessions are appended to the existing treatment plan.
6. Treatment plan remains `Active`.

Note:

Even though the therapist recommended the sessions, final continuation must be confirmed by the patient.

---

### 13.4 If Patient Selects “Modify Request”

Patient can modify the recommendation before submitting.

Patient can update:

- Number of sessions
- Frequency
- Preferred start date

Allowed session values can be:

- 7
- 10
- 15
- 20
- 30
- Custom allowed values, if enabled by admin

After submission:

1. System creates a treatment extension request.
2. Request is sent to the same therapist.
3. Therapist can accept or reject the modified request.

---

### 13.5 If Patient Selects “No”

If patient does not want to continue:

1. Ask optional reason.
2. Ask whether patient was unhappy with the therapist.
3. Mark treatment plan as `Completed`.
4. Guide patient to create a new booking if needed.

---

### 13.6 If Patient Ignores the Prompt

If patient does not respond:

1. Treatment plan remains with only one completed session.
2. After configurable expiry, system marks the treatment plan as `Completed`.

---

### Important Rule

Therapist can recommend continuation sessions, but therapist cannot extend the treatment plan alone.

Patient confirmation is mandatory before any additional sessions are created.

---

## 14. Treatment Extension Flow

### 14.1 When Extension Is Allowed

Extension is possible after the first session is completed and after all sessions of a treatment plan are completed.

### 14.2 Extension Request

The patient submits:

- Number of additional sessions.
- Optional frequency update.
- Start date.

The request is always sent to the same therapist.

### 14.3 Therapist Response

Therapist can:

- Accept extension.
- Reject extension with optional reason.

### 14.4 If Therapist Accepts

- Existing treatment plan remains active.
- New sessions are appended.
- Same therapist continues.

### 14.5 If Therapist Rejects

- Patient is notified that therapist is unavailable.
- Treatment plan is marked completed.
- Patient is guided to create a new booking.

---

## 15. Treatment Pause, Resume, Cancellation, and Update Rules

### 15.1 Patient Pause / Resume

Patient may pause treatment temporarily.

Raw requirement:

- Maximum pause duration: 7 days.
- Notification on 7th day.
- Patient can continue or cancel.
- If no response, auto-cancel on 8th day.
- Sessions during pause are rescheduled.

### MVP Recommendation

Pause/resume introduces scheduling and rescheduling complexity.

Recommended approach:

- Include pause/resume only if it is critical for launch.
- Otherwise move pause/resume to Phase 1.5.
- For MVP, support patient cancellation and admin-managed rescheduling first.

### 15.2 Patient Cancellation

Patient can cancel treatment plan anytime with a reason.

System behavior:

- Treatment plan status becomes `Cancelled`.
- Remaining sessions become `Cancelled`.
- No further sessions are executed.
- Therapist is notified.
- Patient is redirected/guided to booking page.

### 15.3 Patient Contact/Address Update

Patient may update:

- Address text.
- Phone number.

Important design note:

- Phone number is also auth identity, so changing phone number should not be treated as a simple treatment-plan update.
- Address change may trigger admin review because it can affect therapist feasibility.

### 15.4 Therapist Cancellation / Update

For MVP:

- Therapist cannot directly cancel treatment plan.
- Therapist can request cancellation/update.
- Admin decides whether to:
  - Reassign therapist.
  - Pause plan.
  - Terminate plan.

This protects the patient experience and keeps operational control with admin.

---

## 16. Status Understanding

### 16.1 Booking Request Status

Recommended statuses:

| Status | Meaning |
|---|---|
| `requested` | Patient submitted request. |
| `matching` | System is trying to find therapist. |
| `pending_therapist_response` | Request sent to a therapist. |
| `accepted` | Therapist accepted. |
| `rejected` | Therapist rejected. |
| `timed_out` | Therapist did not respond in time. |
| `admin_intervention_required` | No therapist accepted. |
| `assigned` | Therapist assigned and treatment plan will be/has been created. |
| `cancelled` | Patient/admin cancelled before assignment. |

### 16.2 Treatment Plan Status

Recommended cleaner statuses:

| Status | Meaning |
|---|---|
| `active` | Treatment plan is ongoing. |
| `paused` | Treatment plan temporarily paused. |
| `completed` | All sessions completed and no active extension. |
| `cancelled` | Plan cancelled before completion. |
| `reassigned` | Optional, if keeping history after therapist reassignment. |


### 16.3 Session Status

Recommended statuses:

| Status | Meaning |
|---|---|
| `scheduled` | Session created and scheduled. |
| `started` | Start OTP verified. |
| `completed` | End OTP verified. |
| `not_fulfilled` | Session did not happen or OTP not completed. |
| `cancelled` | Session cancelled due to plan cancellation/rescheduling. |
| `rescheduled` | Optional, if rescheduling needs separate status. |

---

## 17. Payment / Commission Requirement Understanding

### 17.1 Core Payment Principle

The platform does not handle patient-to-therapist payments.

The platform only manages advance commission collection from therapists.

### 17.2 Prepaid Commission Balance

This balance:

- Is an internal accounting balance.
- Represents advance platform commission paid by therapist.
- Cannot be withdrawn.
- Cannot be transferred.
- Cannot be refunded.
- Should not be marketed as a wallet.

Recommended naming:

- In backend: `therapist_commission_balance`
- In admin UI: `Commission Balance`
- In therapist UI: `Platform Commission Balance`

Avoid the term “Coins” unless the business specifically wants a coin-based UX.

### 17.3 Recharge Flow

1. Therapist initiates recharge.
2. Therapist pays through Razorpay/Cashfree.
3. Payment success webhook confirms payment.
4. System increases therapist commission balance.
5. Therapist becomes active/eligible if balance is above threshold.

### 17.4 Minimum Balance Rule

Admin configures minimum balance threshold.

If balance is below threshold:

- Therapist becomes inactive for new treatment plans.
- Therapist cannot receive new booking requests.
- Existing treatment plans can continue.
- Low balance notification is sent.

### 17.5 Negative Balance Rule

The raw requirement clearly states:

- Commission is charged per completed session regardless of balance.
- Balance can become negative.
- Balance is not a limiter for session completion.

This is an important MVP decision and should be explicitly preserved.

### 17.6 Commission Deduction

Commission is deducted only when session status becomes `Completed`.

Commission calculation inputs:

- Therapy type fee.
- Therapist commission profile.
- Completed session count within the same treatment plan.
- Commission slab.

### 17.7 Commission Profiles

#### Regular Therapist

| Completed Session Count | Commission |
|---|---|
| 1–15 | 12% |
| 16–30 | 8% |
| 31+ | 5% |

#### Gold Therapist

| Completed Session Count | Commission |
|---|---|
| 1–15 | 9% |
| 16–30 | 7% |
| 31+ | 5% |

### 17.8 Commission Profile Change Rule

If admin changes therapist commission profile, the change applies from the next completed session, not retroactively.

---

## 18. Admin Requirement Understanding

### 18.1 Therapist Management

Admin can:

- View newly registered therapists
- View therapist profile details
- View uploaded documents
- Approve therapist onboarding
- Reject therapist onboarding with reason
- Ask therapist to resubmit documents/details
- Mark documents as verified/rejected
- Activate/deactivate/suspend therapist.
- Assign Regular or Gold commission profile.
- View balance, recharge history, and deductions.
- Credit balance manually with voucher/reason.
- View adjustment logs.

Approval does not automatically mean the therapist will receive requests.
Therapist must also satisfy active status, balance threshold, availability, and matching rules.

### 18.2 Patient Management

Admin can:

- View patient profile.
- View treatment history and documents.
- Deactivate patient in rare cases.

Admin should not edit medical data.

### 18.3 Booking and Treatment Control

Admin can:

- View incoming booking requests.
- Manually assign therapist if system matching fails.
- Override matching logic.
- Leave audit note for manual override.
- View treatment plans.
- Pause/resume/cancel treatment plans.
- Reassign therapist only when:
  - Plan is paused, or
  - Current therapist is suspended.

### 18.4 Session Monitoring

Admin can:

- View all sessions.
- Filter by date, status, therapist.
- Manually update session status in rare cases.
- View therapist unfulfilled session count.
- Audit all manual session updates.

### 18.5 Finance Control

Admin can:

- View recharge history.
- Verify payment status.
- Manually mark recharge credited in edge cases.
- View commission records.
- Export commission data as CSV, optional.
- See negative balances.
- Set minimum balance threshold.
- Set default recharge amount.

### 18.6 Configuration

Admin can manage:

- Therapy types.
- Session fees per therapy.
- Commission slab percentages.
- Matching parameters:
  - Therapist retry count.
  - Notification timeout.
  - Distance/radius/zone settings, recommended.

### 18.7 Notification Control

Admin can:

- Trigger manual notifications.
- View notification logs.

No template editor required in MVP.

### 18.8 Audit Logs

Admin can view logs for:

- Balance adjustments.
- Session overrides.
- Plan cancellations.
- Therapist reassignment.
- Matching override.
- Admin manual credits.

---

## 19. Notification Requirement Understanding

### 19.1 Patient Notifications

Booking:

- Booking request submitted.
- Therapist assigned.
- Therapist rejected/reassigned due to admin override.

Sessions:

- Session scheduled.
- First session completed: continue treatment prompt.
- Session marked not fulfilled.
- Treatment paused.
- Treatment resumed.
- Treatment cancelled.
- Extension accepted.
- Extension rejected.

### 19.2 Therapist Notifications

Therapist Onboarding

- Profile submitted successfully
- Documents submitted successfully
- Profile sent for admin review
- Onboarding approved
- Onboarding rejected with reason
- Resubmission requested by admin

Booking:

- New booking request with 20-second response window.
- Booking assigned by admin.

Sessions:

- Upcoming session reminder, optional for Phase 1.
- Session marked not fulfilled.
- Low balance warning.
- Therapist status changed.

Extensions:

- Treatment extension request.
- Extension result.

### 19.3 Admin Notifications

Mostly dashboard-based in MVP:

- New therapist submitted profile for review
- Therapist document resubmitted
- No therapist accepted booking.
- Therapist balance below threshold.
- High unfulfilled session count.
- Failed recharge/manual credit needed.

---

## 20. Auth Requirement Understanding

Auth is already mostly designed.

### 20.1 Login Methods

| Actor | Login Method |
|---|---|
| Patient | Mobile OTP |
| Therapist | Mobile OTP |
| Admin | Email + password + mobile OTP |

### 20.2 Auth Design Decisions

- OTP provider: MSG91.
- Patient and therapist use phone OTP login.
- Admin uses two-step login.
- JWT access token.
- Opaque refresh token stored as hash.
- Sessions stored in `user_sessions`.
- OTP attempts tracked.
- Admin login challenges tracked.
- RBAC uses roles and permissions.
- Redis preferred for rate limiting.
- Password hashes only, using bcrypt or argon2id.

### 20.3 Simple MVP RBAC

Recommended MVP roles:

| Role | Access |
|---|---|
| `patient` | Own bookings, treatment plans, sessions, locations, notifications. |
| `therapist` | Own assigned requests, own sessions, balance, documents, notifications. |
| `admin` | Operational admin actions. |
| `super_admin` | Optional; platform owner/global configuration and sensitive finance controls. |

For MVP, permissions can be seeded in DB but not exposed as a complex permission management UI.

---

## 21. Important Product Recommendations

### 21.1 Separate Booking Request, Treatment Plan, and Session

This is the most important design recommendation.

Do not combine everything into one booking table.

Use separate concepts:

1. Booking Request: patient demand and matching lifecycle.
2. Treatment Plan: accepted/assigned ongoing care relationship.
3. Session: individual visit.
4. Extension Request: continuation request for same therapist.

This will make DB, APIs, statuses, and admin flows much cleaner.

### 21.2 Treat Matching as Async Workflow

Do not make patient wait while therapists are notified one by one.

Patient submits request and leaves the screen with a “finding therapist” status. Backend continues matching and sends notification when assigned or when admin intervention is needed.

### 21.3 Avoid Calling Commission Balance a Wallet

To reduce business/regulatory confusion, use:

- `Commission Balance`
- `Platform Fee Balance`
- `Prepaid Commission Balance`

Avoid:

- Wallet
- Coins
- Withdrawable balance
- Refundable balance

### 21.4 Keep Therapist Cancellation Admin-Controlled

For MVP, therapist should request cancellation/change, not directly cancel the plan. Admin should decide because cancellation can disrupt patient service.

### 21.5 Move Pause/Resume to Phase 1.5 Unless Critical

Pause/resume requires rescheduling logic and edge cases. It is valuable, but can slow MVP.

Recommended MVP alternative:

- Patient cancellation.
- Admin-managed rescheduling.
- Extension after completion.

### 21.6 Add Reason Codes for Not Fulfilled Sessions

Not every failed session should punish the therapist.

Recommended reason categories:

- Therapist did not arrive.
- Patient unavailable.
- Patient refused OTP.
- Wrong location/contact issue.
- Technical issue.
- Admin correction.

### 21.7 Keep Admin Override Audited

Any admin action affecting booking, session, balance, therapist assignment, or plan status must require a reason/note and must be logged.

---

## 22. MVP Priority Recommendation

### P0 — Must Build for MVP Launch

1. Auth integration.
2. Patient profile and booking location.
3. Therapist profile, approval, active/inactive status.
4. Treatment booking request.
5. Therapist matching and 20-second accept/reject flow.
6. Admin fallback manual assignment.
7. Treatment plan creation.
8. Initial session creation.
9. Start OTP and End OTP session verification.
10. First-session document upload.
11. Session completion and commission deduction.
12. Therapist prepaid commission balance.
13. Recharge success handling.
14. Admin therapist, booking, treatment, session, and finance views.
15. Core notifications.

### P1 — Should Build Soon After MVP

1. Patient treatment pause/resume.
2. Auto-cancel after pause expiry.
3. CSV exports.
4. Upcoming session reminders.
5. More advanced therapist scoring.
6. Better admin dashboards.
7. Notification delivery retry and analytics.
8. Therapist cancellation/update request workflow.

### P2 — Later Enhancements

1. Live tracking.
2. Customer online payments.
3. Therapist payouts.
4. Invoice automation.
5. Full rule engine for matching.
6. Advanced RBAC management UI.
7. Notification template editor.
8. Automated therapist reassignment.

---

## 23. Key Open Questions for Client Review

### 23.1 Booking and Therapy

1. What exactly do BPT, MPT, PhD, and Pediatric represent in the product?
-> They are therapy types based on doctor qualification. More qualified more cost.
2. Should “PhD” be shown to patients as a therapy type or therapist qualification?
-> PHD will be shown to patient as a therapy type.
3. Can a patient choose specific therapist gender manually, or is it derived from patient gender?
-> Patient will be asked their Gender during booking and accordingly they will be shown different options. Like for Female, options are Male and Female. For Male, options are Male Only. 
4. For male patients, is matching with only male therapists a strict business rule?
-> Yes
5. Are therapy prices fixed globally or city/zone/therapist-specific?
-> For MVP, it is fixed globally, but we should plan to make it city/zone-specific in the future. 
6. Is the first session always scheduled for the next available date, or does patient select date?
-> Patient will select the date and time slot for the first session.

### 23.2 Matching

1. What does “Try up to 2N therapists” mean? Is it 2 therapists, N therapists, or 2 × configured therapist count?
-> Here N is the total count of matched therapists. So after notifying all N therapists, if no one accept then we will re-notify these N therapists once again. This will continue for 2 times i.e., we will try to notify total 2N therapists.
2. Should matching stop after 7 km, or should admin always handle beyond that?
-> For the MVP, we will try upto 7 km to find suitable therapist. If no suitable therapist is found within 7 km, then we will notify the admin to manually assign a therapist.
3. Should zone-based fallback be used from Day 1?
-> For the MVP, we will not use zone based fallback. If no suitable therapist is found within 7 km, then we will notify the admin to manually assign a therapist. But more preference should be given to therapist who are in least distant from the patient. 
4. Should therapist availability be managed as fixed slots or calendar-based availability?
### Therapist Availability Approach

For MVP, therapist availability will be managed using simple availability windows instead of a full calendar-based system.

Patients will not select fixed slots like 9–10 AM. Patients will only select a preferred start time.

The backend will internally determine whether a therapist is available by checking:

- Therapist working day
- Therapist available time window
- Existing scheduled sessions
- Standard session duration
- Optional buffer time

For MVP, each session can be assumed to have a standard duration, for example 60 minutes. If a patient selects 9:00 AM, the system treats the therapist as busy from 9:00 AM to 10:00 AM.

This keeps the booking experience simple for patients and avoids building a complex calendar system in MVP.
5. What happens if therapist accepts but later cannot attend first session?
-> The session will not be completed. Their unfulfilled session count will increase. And we will notify the therapist.

### 23.3 Session

1. How long before the session should OTPs be visible to the patient?
-> Start OTP and End OTP will be visible to the patient 30 minutes before the scheduled session start time.
2. Can Start OTP and End OTP expire?
-> Start OTP expires if not used in the scheduled day window.
End OTP expires only after the session is marked completed, cancelled, or not fulfilled. Both OTPs are valid only for that specific session and cannot be reused.
3. Who marks session as Not Fulfilled?
-> A session can be marked as Not Fulfilled by the system or admin.
System marks it Not Fulfilled if the session is not started within the allowed time window.
Admin can manually mark or correct the status in exceptional cases with audit reason.
4. Should patient also confirm after therapist enters End OTP?
-> Patient confirmation is already captured by sharing the End OTP with the therapist.
Once therapist enters valid End OTP, the session is marked Completed.
5. What document/form must therapist upload after the first session?
Therapist must submit a First Session Assessment Form containing:
- Patient condition summary
- Pain/problem area
- Initial assessment notes
- Recommended number of additional sessions
- Recommended frequency
- Exercise/advice notes, optional
- Uploaded supporting document/photo, optional
- Other details
6. Is first-session document upload mandatory before ending first session?
-> First Session Assessment Form is mandatory before completing the first session.
Additional document upload is optional.

### 23.4 Extension

2. Should extension happen only after all sessions are completed, or can patient extend before the last session?
-> Extension is allowed after first session completion and before/after the last session, as long as the current treatment plan is Active or recently Completed.
3. If therapist rejects extension, should system try to find another therapist automatically or ask patient to create new booking?
-> If therapist rejects the extension request, the treatment plan is marked Completed and the patient is asked to create a new booking request.
4. How long does therapist get to accept extension request?
-> Extension request expiry should be configurable by admin. Default: 12 hours.

### 23.5 Cancellation / Pause

1. Is patient pause/resume required in MVP?
-> Yes
2. Can patients cancel individual sessions or only the full treatment plan?
-> Patient can cancel the full treatment plan with a reason.
Individual session cancellation/rescheduling is not supported in MVP. If patient cannot attend a session, they can contact therapist/admin outside the app, and admin can manually update the session if needed.
3. If patient cancels after some sessions, are there any platform fee effects?
-> Commission is deducted only for completed sessions.
If patient cancels after some sessions, no commission is deducted for remaining cancelled sessions.
Already deducted commission for completed sessions is not reversed.
4. Should therapist be allowed to request rescheduling, not just cancellation?
-> Therapist cannot directly reschedule or cancel sessions in MVP.
Therapist can request support/admin intervention with a reason.
Admin decides whether to reschedule, reassign, or cancel.
5. Should admin be allowed to reassign active plans, or only paused/suspended cases?
-> Admin reassignment is allowed only when:
- Therapist is suspended
- Therapist has repeated Not Fulfilled sessions
- Patient raises complaint
- Therapist requests cancellation and admin approves


### 23.6 Payment / Commission

1. Which payment gateway will be used first: Razorpay or Cashfree?
-> For MVP, use Razorpay as the first payment gateway for therapist recharge.
Cashfree can be added later if required.
2. What is the minimum recharge amount?
-> Minimum therapist recharge amount: ₹500.
3. What is the low-balance warning threshold?
-> Low-balance warning threshold: ₹200.
Minimum active balance threshold: ₹100.
These values should be configurable by Super Admin.
4. Should therapist be allowed to accept extension if balance is below threshold?
-> Therapist cannot accept new extension requests if balance is below the minimum active threshold.
5. Should negative balance have any limit?
-> Negative balance is allowed only for completed ongoing sessions, but should have a configurable limit.
Default negative balance limit: -₹500. If balance goes below this limit, Therapist can continue already scheduled sessions, but cannot receive or accept any new booking/extension.
6. Should manual balance adjustment support only credit, or also debit correction by super admin?
-> Manual balance adjustment should support:
- Credit adjustment: Super Admin only
- Debit correction: Super Admin only
Every adjustment must require:
- Amount
- Type: credit/debit
- Reason
- Voucher/reference code
- Audit log
For MVP safety, normal Admin should only view balances, not adjust them.

### 23.7 Admin

1. Is there only one admin role in MVP or do we need Admin and Super Admin?
-> For MVP, use two admin roles:
- Super Admin: platform owner / core team
- Admin: operations team
This keeps sensitive actions restricted while still keeping RBAC simple.
2. Who can manually credit balance?
-> Manual balance credit should be allowed only for Super Admin.
Every manual credit must require:
- amount
- reason
- voucher/reference code
- audit log

3. Who can change commission slabs?
-> Commission slab changes should be allowed only for Super Admin.
Changes should apply only to future completed sessions and must not affect past commission records.
4. Who can suspend therapists?
Admin can deactivate therapist temporarily.
Only Super Admin can mark therapist as Suspended.
5. Should admin actions require mandatory reason notes?
-> Mandatory reason notes are required for sensitive admin actions.
- Therapist approval rejection
- Therapist suspension/reactivation
- Manual balance credit
- Commission profile change
- Treatment plan cancellation
- Treatment plan reassignment
- Session status manual override
- Patient deactivation

### 23.8 Notifications

1. What notification channels are required for MVP: push, SMS, WhatsApp, email?
-> For MVP, required notification channels are:
- Push notification
- In-app notification
- Dashboard indicators for admin
SMS will be used only for OTP/login through MSG91 as part of the Auth module.
Email is not required in MVP.
2. Is WhatsApp required for all important notifications or only selected flows?
-> Whatsapp is not required for any flows in MVP.
3. Should therapist 20-second booking alert be push notification, in-app socket event, or both?
-> If therapist app is open: show in-app real-time alert with 20-second timer. If therapist app is closed/background: send push notification.
4. Should admin alerts be push/email or only dashboard indicators?
-> Admin alerts should be shown as dashboard indicators in MVP.


### 23.9 Therapist Onboarding Open Questions

1. What exact details are mandatory for therapist profile completion?
-> Mandatory details include:
- Full name
- Mobile number
- Gender
- Date of birth
- Profile photo
- Qualification: BPT / MPT / PhD / Pediatric, etc.
- Years of experience
- Therapy types/specializations handled
- Current address
- Service location / base location
- Available working days and time windows
- Preferred service radius or service areas
Optional fields:
- Email
- Languages known
- Short bio
- Previous work experience details

2. What documents are mandatory?
- Government ID proof
- Qualification certificate
- Professional registration certificate, if applicable
- Profile photo

Optional:
- Experience certificate
- Additional specialization certificate

3. Can rejected therapists resubmit documents?
-> Yes, Rejected therapists can update their profile/documents and resubmit for admin review.
Admin must provide rejection reason.
4. Should admin approve each document separately or approve the therapist profile as a whole?
-> For MVP, admin approves or rejects the therapist profile as a whole after reviewing all details and documents.
5. Is professional registration number mandatory?
-> Professional registration number should be captured if available, but not mandatory for MVP unless required by business/legal policy.
6. Should therapist select service areas manually, or should system calculate based on address/location?
-> Matching should primarily use base location + service radius.
Manual service zones can be added as an admin-controlled/helper field.
7. Can therapist update profile after approval?
-> Therapist can update basic non-critical details after approval.
Critical details should require admin review again.
Basic Details:
- Profile photo
- Bio
- Languages
- Availability
- Service radius
Critical Details:
- Qualification
- Specialization
- Documents
- Government ID
- Registration number
- Base service location
8. If therapist updates important details after approval, should admin review be required again?
-> Critical profile/document updates should move therapist status to Pending Review or Pending Re-Review.
Until approved, therapist should not receive new booking requests. Existing treatment plans can continue unless admin suspends the therapist.
9. Should therapist availability be mandatory before approval?
-> Therapist availability should be mandatory before admin approval.
- At least one working day
- At least one availability window
10. Should commission balance recharge be allowed before admin approval, or only after approval?
-> Therapist should be allowed to recharge commission balance only after admin approval.
Final Rule
Therapist booking eligibility requires:
- Profile completed
- Documents submitted
- Admin approved
- Availability added
- Commission balance above threshold
- Therapist status Active

---

## Some Rules

A therapist account can exist in the system after OTP login, but it does not mean the therapist is eligible to receive bookings.

Booking eligibility is granted only after onboarding completion, document submission, admin approval, active status, sufficient commission balance, and matching eligibility.

## 24. Assumptions Made in This Document

1. Patient and customer mean the same actor.
2. Booking request and treatment plan are separate entities.
3. The first booking always creates only one initial session.
4. The first-session continuation prompt creates an extension request.
5. Existing treatment plans continue even if therapist balance falls below threshold.
6. Balance can become negative after completed sessions.
7. Admin manual actions must be audited.
8. Matching is backend-controlled and asynchronous.
9. Live location tracking is not required for MVP.
10. Patient-to-therapist payment is outside the platform.

---

## 25. Suggested Next Step

After client review, the next step should be:

**Step 3A — MVP Scope Finalization and System Boundary**

Before directly writing HLD, we should finalize:

1. Exact MVP features.
2. P0/P1 split.
3. Final status lifecycle.
4. Key business decisions from open questions.
5. Main domain entities.

After that, we can proceed to:

1. HLD.
2. Database schema.
3. Module-wise LLD.
4. API design.
5. Implementation plan.
