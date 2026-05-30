# Home Visit Physiotherapy App — High-Level Design (HLD)

**Version:** v1  
**Stage:** Step 3B — High-Level Design  
**Source:** Accepted MVP Scope & System Boundary: `mvp_scope_and_system_boundary.md`  
**Purpose:** Define the high-level system architecture, module boundaries, data flow, external integrations, background workflows, deployment view, and major engineering decisions before DB schema, LLD, and API design.

---

## 1. Executive Summary

The Home Visit Physiotherapy App is a controlled service platform that connects patients with verified physiotherapists for home treatment sessions.

The MVP will support:

1. Patient treatment booking requests.
2. Therapist onboarding, document upload, and admin approval.
3. Backend-controlled asynchronous therapist matching.
4. Therapist accept/reject with a 20-second response window.
5. Admin fallback/manual assignment when matching fails.
6. Treatment plan creation after therapist acceptance or admin assignment.
7. Session execution using patient-provided Start OTP and End OTP.
8. First-session assessment and continuation recommendation.
9. Treatment extension with the same therapist.
10. Pause, resume, and cancellation at treatment-plan level.
11. Therapist prepaid commission balance and Razorpay recharge.
12. Commission deduction after completed sessions.
13. Push, in-app, and admin dashboard notifications.
14. Audit logging for sensitive actions.

For MVP, the backend should be implemented as a **Golang modular monolith** backed by **PostgreSQL**, with background workers for matching, timeouts, notification delivery, session expiry, pause expiry, and payment reconciliation.

---

## 2. HLD Goals

The HLD is intended to guide engineering implementation at a system level.

It should help the team understand:

1. What major components exist in the system.
2. How Patient App, Therapist App, Admin Web, Backend API, Database, Workers, and external services interact.
3. How business domains are separated inside a modular monolith.
4. Which flows are synchronous and which are asynchronous.
5. Where background jobs are required.
6. How sensitive actions are audited.
7. How MVP complexity is controlled.

This HLD does not define full database schema, exact API contracts, or module-level implementation details. Those will be covered in later DB Schema and LLD documents.

---

## 3. Core Architecture Decision

### 3.1 Recommended Architecture

Use a **modular monolith backend**.

Recommended stack:

| Layer | Recommendation |
|---|---|
| Backend | Golang modular monolith |
| Database | PostgreSQL |
| Cache / Lock / Rate Limit | Redis, recommended but can be introduced gradually |
| Background Jobs | Go workers inside same codebase, deployed as separate process or worker mode |
| File Storage | AWS S3 or S3-compatible object storage |
| OTP Provider | MSG91 |
| Payment Gateway | Razorpay first |
| Push Notifications | FCM or equivalent push provider |
| Admin Web | React web application |
| Patient / Therapist Apps | Mobile apps or mobile-first frontend depending business choice |
| Reverse Proxy | Nginx |
| Deployment | VPS/cloud server with HTTPS |

### 3.2 Why Modular Monolith for MVP

A modular monolith is preferred because:

1. Faster to build and deploy.
2. Easier for interns and junior developers.
3. Simpler debugging and local development.
4. Avoids early microservice complexity.
5. Still allows clean domain boundaries.
6. Modules can later be extracted into services if scale demands it.

### 3.3 Important Boundary Rule

Even though the backend is one deployable application, modules should not be written as one large mixed codebase.

Each business area should have clear internal boundaries:

- Handlers/controllers
- Services/use cases
- Repositories
- Domain models
- Validators
- Events
- Background job handlers

---

## 4. System Context Diagram

```mermaid
flowchart LR
    PatientApp[Patient App]
    TherapistApp[Therapist App]
    AdminWeb[Admin Web Panel]

    API[Backend API\nGolang Modular Monolith]
    Worker[Background Worker\nMatching, Timeouts, Notifications, Payments]

    DB[(PostgreSQL)]
    Redis[(Redis\nOptional but Recommended)]
    Storage[(S3 / Object Storage)]

    MSG91[MSG91\nOTP SMS]
    Razorpay[Razorpay\nRecharge Payments]
    Push[Push Provider\nFCM/APNs]
    Maps[Google Maps\nLocation Redirect]

    PatientApp --> API
    TherapistApp --> API
    AdminWeb --> API

    API --> DB
    Worker --> DB

    API --> Redis
    Worker --> Redis

    API --> Storage
    Worker --> Storage

    API --> MSG91
    API --> Razorpay
    Worker --> Razorpay
    Worker --> Push
    API --> Push

    TherapistApp --> Maps
```

---

## 5. High-Level Component Responsibilities

| Component | Responsibilities |
|---|---|
| Patient App | Login, profile, saved locations, booking request, OTP visibility, treatment continuation, pause/cancel, notifications. |
| Therapist App | Login, onboarding, document upload, availability, request alert, accept/reject, session OTP entry, first-session assessment, recharge, balance view. |
| Admin Web Panel | Therapist review, booking fallback, treatment/session monitoring, finance/configuration, audit logs, dashboard indicators. |
| Backend API | Auth, validation, RBAC, domain rules, synchronous reads/writes, workflow triggers, external integration endpoints. |
| Background Worker | Matching attempts, timeout processing, session expiry, pause expiry, notification delivery, payment reconciliation, scheduled jobs. |
| PostgreSQL | Source of truth for users, profiles, bookings, treatment plans, sessions, ledgers, notifications, audit logs, configs. |
| Redis | Optional but recommended for rate limits, short-lived locks, idempotency keys, active alerts, and lightweight queues. |
| Object Storage | Therapist documents, profile photos, first-session attachments. |
| MSG91 | OTP delivery for patient, therapist, and admin mobile verification. |
| Razorpay | Therapist recharge order creation and webhook payment confirmation. |
| Push Provider | Push notifications to patient and therapist apps. |
| Google Maps | Therapist app opens patient location using map redirect; no live tracking in MVP. |

---

## 6. Application Surfaces

### 6.1 Patient App

Patient App supports:

1. Mobile OTP login.
2. Basic profile setup.
3. Saved booking locations.
4. Create treatment booking request.
5. View booking status.
6. View assigned therapist details after assignment.
7. View Start OTP and End OTP 30 minutes before session.
8. Continue treatment after first session.
9. Pause/resume treatment plan.
10. Cancel treatment plan.
11. View notifications.

### 6.2 Therapist App

Therapist App supports:

1. Mobile OTP login.
2. Onboarding profile completion.
3. Document upload.
4. Availability window setup.
5. Admin approval status view.
6. Recharge commission balance after approval.
7. Receive booking alert.
8. Accept/reject request within 20 seconds.
9. View patient location via Google Maps redirect.
10. Start session using Start OTP.
11. Complete session using End OTP.
12. Submit First Session Assessment Form.
13. Accept/reject extension request.
14. View balance, recharge history, deductions.
15. View notifications.

### 6.3 Admin Web Panel

Admin Web supports:

1. Admin/Super Admin login.
2. Therapist onboarding review.
3. Therapist approve/reject.
4. Therapist deactivate/suspend/reactivate according to role.
5. Patient profile and treatment history view.
6. Booking request monitoring.
7. Admin manual assignment when matching fails.
8. Treatment plan monitoring.
9. Session monitoring and rare manual correction.
10. Finance views: recharge, balance, commission ledger.
11. Super Admin balance adjustment.
12. Configuration management.
13. Notification logs and dashboard indicators.
14. Audit logs.

---

## 7. Backend Modular Monolith Structure

### 7.1 Logical Modules

The backend should be organized around the following modules:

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

### 7.2 Suggested Codebase Structure

```text
home-visit-physio-backend/
  cmd/
    api/
      main.go
    worker/
      main.go
    migrate/
      main.go

  internal/
    app/
      server.go
      router.go
      dependencies.go

    platform/
      config/
      db/
      logger/
      errors/
      validation/
      middleware/
      response/
      security/
      clock/
      idgen/
      pagination/
      transaction/

    modules/
      auth/
      users/
      patient_locations/
      therapist_onboarding/
      therapist_availability/
      booking/
      matching/
      treatment_plan/
      sessions/
      first_session_assessment/
      extensions/
      pause_cancellation/
      payments/
      commission/
      notifications/
      admin/
      configuration/
      audit/
      files/

    jobs/
      matching_worker/
      notification_worker/
      session_expiry_worker/
      pause_expiry_worker/
      payment_reconciliation_worker/

  migrations/
  docs/
  scripts/
```

### 7.3 Internal Layering Per Module

Each module should generally follow:

```text
module/
  handler.go        // HTTP layer
  service.go        // business use cases
  repository.go     // DB access
  model.go          // domain/data models
  validator.go      // request validation
  events.go         // domain events emitted by module
  errors.go         // module-specific errors
```

For larger modules, split by feature:

```text
booking/
  handlers/
  services/
  repositories/
  models/
  events/
```

---

## 8. High-Level Data Ownership

| Module | Owns Data Related To |
|---|---|
| Auth | OTP attempts, credentials, sessions, auth challenges, token lifecycle. |
| Users/Profile | Common user identity metadata, patient profile, therapist profile references. |
| Patient Location | Saved addresses, booking locations, last-used location. |
| Therapist Onboarding | Professional details, documents, onboarding status, approval/rejection reason. |
| Therapist Availability | Working days, time windows, service radius/base location. |
| Booking & Matching | Booking request, matching state, therapist notification attempts. |
| Treatment Plan | Patient-therapist care relationship, plan status, frequency, planned count. |
| Sessions | Scheduled visits, OTPs, start/end timestamps, session status. |
| First Session Assessment | Therapist assessment, recommendations, optional attachments. |
| Extensions | Continuation request, therapist response, appended sessions. |
| Pause/Cancellation | Pause records, cancellation reason, rescheduling decisions. |
| Payments/Recharge | Razorpay order/payment records, recharge status. |
| Commission | Balance, ledger, per-session deduction, commission profile snapshot. |
| Notifications | Notification events, delivery state, read/unread state. |
| Admin | Admin operational views and role-specific actions. |
| Configuration | Fees, thresholds, radius, timeout, session duration, commission slabs. |
| Audit | Sensitive action logs and actor metadata. |
| Files | Uploaded file metadata and storage keys. |

---

## 9. Core Domain Model Overview

```mermaid
erDiagram
    USER ||--o| PATIENT_PROFILE : has
    USER ||--o| THERAPIST_PROFILE : has
    USER ||--o{ USER_SESSION : owns

    PATIENT_PROFILE ||--o{ PATIENT_LOCATION : saves
    THERAPIST_PROFILE ||--o{ THERAPIST_DOCUMENT : uploads
    THERAPIST_PROFILE ||--o{ THERAPIST_AVAILABILITY : defines
    THERAPIST_PROFILE ||--o| THERAPIST_BALANCE : owns

    PATIENT_PROFILE ||--o{ BOOKING_REQUEST : creates
    BOOKING_REQUEST ||--o{ MATCHING_ATTEMPT : has
    BOOKING_REQUEST ||--o| TREATMENT_PLAN : creates

    TREATMENT_PLAN ||--o{ SESSION : contains
    SESSION ||--o| FIRST_SESSION_ASSESSMENT : may_have
    TREATMENT_PLAN ||--o{ EXTENSION_REQUEST : has

    SESSION ||--o| COMMISSION_LEDGER : triggers
    THERAPIST_BALANCE ||--o{ COMMISSION_LEDGER : records
    THERAPIST_BALANCE ||--o{ RECHARGE : credited_by

    USER ||--o{ NOTIFICATION : receives
    USER ||--o{ AUDIT_LOG : performs
```

Note: This is a conceptual model only. Exact tables and fields will be finalized in DB Schema design.

---

## 10. Key Status Lifecycles

### 10.1 Booking Request Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> requested
    requested --> matching
    matching --> pending_therapist_response
    pending_therapist_response --> accepted: therapist accepts
    pending_therapist_response --> matching: reject/timeout and more therapists available
    matching --> admin_intervention_required: no therapist accepted after 2N attempts
    admin_intervention_required --> assigned: admin assigns therapist
    accepted --> assigned: create treatment plan
    requested --> cancelled
    matching --> cancelled
    admin_intervention_required --> cancelled
    assigned --> [*]
    cancelled --> [*]
```

### 10.2 Therapist Onboarding Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> profile_incomplete
    profile_incomplete --> pending_review: submit profile and documents
    pending_review --> approved: admin approves
    pending_review --> rejected: admin rejects
    rejected --> pending_review: therapist resubmits
    approved --> pending_re_review: critical details updated
    pending_re_review --> approved: admin approves again
    pending_re_review --> rejected: admin rejects update
```

### 10.3 Treatment Plan Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> active
    active --> paused: patient pauses
    paused --> active: patient resumes
    paused --> cancelled: auto-cancel on 8th day or patient cancels
    active --> completed: all sessions completed / no extension
    active --> cancelled: patient/admin cancellation
    completed --> active: extension accepted within allowed window
    cancelled --> [*]
    completed --> [*]
```

### 10.4 Session Status Lifecycle

```mermaid
stateDiagram-v2
    [*] --> scheduled
    scheduled --> started: valid Start OTP
    started --> completed: valid End OTP
    scheduled --> not_fulfilled: not started in allowed window
    started --> not_fulfilled: not completed in allowed window/admin correction
    scheduled --> cancelled: plan cancelled/admin action
    scheduled --> rescheduled: pause/admin reschedule
    rescheduled --> scheduled: new schedule created
    completed --> [*]
    not_fulfilled --> [*]
    cancelled --> [*]
```

---

## 11. Major Workflow HLDs

## 11.1 Therapist Onboarding Flow

```mermaid
sequenceDiagram
    actor Therapist
    participant App as Therapist App
    participant API as Backend API
    participant Files as File Storage
    participant DB as PostgreSQL
    actor Admin

    Therapist->>App: Login with mobile OTP
    App->>API: Verify OTP
    API->>DB: Create/find therapist user
    API-->>App: Access token + onboarding status

    Therapist->>App: Fill profile and availability
    Therapist->>App: Upload required documents
    App->>API: Submit onboarding data
    API->>Files: Store documents
    API->>DB: Save profile, docs, availability
    API->>DB: Set status = pending_review
    API-->>App: Submitted for review

    Admin->>API: Review therapist profile/documents
    Admin->>API: Approve or reject with reason
    API->>DB: Update onboarding status
    API->>DB: Create audit log
    API-->>App: Notify therapist
```

Key rules:

1. Therapist can log in before approval.
2. Therapist cannot receive booking requests until approved.
3. Rejected therapists can resubmit.
4. Critical updates after approval move therapist to pending re-review.
5. Existing treatment plans may continue during re-review unless suspended.

---

## 11.2 Patient Booking and Async Matching Flow

```mermaid
sequenceDiagram
    actor Patient
    participant PatientApp as Patient App
    participant API as Backend API
    participant DB as PostgreSQL
    participant Worker as Matching Worker
    participant TherapistApp as Therapist App
    actor Admin

    Patient->>PatientApp: Submit treatment booking request
    PatientApp->>API: POST booking request
    API->>DB: Create booking_request = requested
    API->>DB: Create notification for patient
    API-->>PatientApp: Booking submitted, matching will run

    API->>DB: Mark booking_request = matching
    Worker->>DB: Fetch eligible therapists by radius/gender/availability/balance
    Worker->>DB: Sort therapist list

    loop Up to 2 rounds over matched therapists
        Worker->>DB: Create matching_attempt
        Worker->>TherapistApp: Send in-app/push request alert
        TherapistApp-->>Worker: Accept/Reject/No response
        alt Accepted
            Worker->>DB: Mark attempt accepted
            Worker->>DB: Mark booking accepted/assigned
            Worker->>DB: Create treatment plan + first session
            Worker->>PatientApp: Notify therapist assigned
            Worker->>TherapistApp: Notify assignment confirmed
            break
        else Rejected or timed out
            Worker->>DB: Mark attempt rejected/timed_out
        end
    end

    alt No therapist accepted
        Worker->>DB: Mark admin_intervention_required
        Worker->>DB: Create admin dashboard indicator
        Admin->>API: Manually assign therapist
        API->>DB: Create treatment plan + first session
        API->>DB: Create audit log
        API-->>PatientApp: Notify therapist assigned
    end
```

Important design decision:

- Booking API returns quickly.
- Matching runs asynchronously.
- Patient does not wait for live matching to finish.

---

## 11.3 Matching Worker Logic

```mermaid
flowchart TD
    A[Booking Request Created] --> B[Load Booking Details]
    B --> C[Find Therapists Within 5km]
    C --> D{Any Eligible?}
    D -- No --> E[Try 6km]
    E --> F{Any Eligible?}
    F -- No --> G[Try 7km]
    G --> H{Any Eligible?}
    H -- No --> X[Mark Admin Intervention Required]

    D -- Yes --> I[Build Candidate List]
    F -- Yes --> I
    H -- Yes --> I

    I --> J[Sort by Gender, Availability, Distance, Load, Unfulfilled Count]
    J --> K[Round 1 Notify One-by-One]
    K --> L{Accepted?}
    L -- Yes --> M[Create Treatment Plan and Session]
    L -- No --> N[Round 2 Notify Same List]
    N --> O{Accepted?}
    O -- Yes --> M
    O -- No --> X
```

Eligibility checks:

1. Onboarding status approved.
2. Therapist operational status active.
3. Not suspended or blocked.
4. Balance above minimum active threshold.
5. Supports requested therapy type.
6. Matches gender rule.
7. Available on requested day and preferred start time.
8. No overlapping scheduled session.
9. Within max 7 km.

---

## 11.4 Session Start and Completion Flow

```mermaid
sequenceDiagram
    actor Patient
    actor Therapist
    participant PApp as Patient App
    participant TApp as Therapist App
    participant API as Backend API
    participant DB as PostgreSQL
    participant Worker as Worker

    Worker->>DB: Generate Start OTP and End OTP for session
    Worker->>DB: Keep OTP visible only to patient from T-30 min

    Patient->>PApp: Opens session OTP screen
    PApp->>API: Get session OTPs
    API->>DB: Check visibility window
    API-->>PApp: Show Start OTP and End OTP

    Therapist->>TApp: Enter Start OTP
    TApp->>API: Submit Start OTP
    API->>DB: Validate session-specific OTP
    API->>DB: Mark session = started
    API-->>TApp: Session started

    alt First session
        Therapist->>TApp: Fill assessment recommendation
        TApp->>API: Submit assessment form
        API->>DB: Save first-session assessment
    end

    Therapist->>TApp: Enter End OTP
    TApp->>API: Submit End OTP
    API->>DB: Validate End OTP
    API->>DB: Mark session = completed
    API->>DB: Calculate and deduct commission
    API->>DB: Create commission ledger
    API-->>TApp: Session completed
    API-->>PApp: Notify completion / continuation prompt if first session
```

Session rules:

1. OTPs are visible only to patient.
2. OTPs are shown 30 minutes before scheduled start time.
3. Start OTP and End OTP are session-specific and cannot be reused.
4. End OTP sharing is treated as patient confirmation.
5. First Session Assessment Form is mandatory for first-session completion.
6. Optional document upload can be attached to the first-session assessment.
7. Commission deduction happens only after `completed` status.

---

## 11.5 Not Fulfilled Session Flow

```mermaid
flowchart TD
    A[Scheduled Session] --> B{Started within allowed window?}
    B -- Yes --> C[Session Started]
    B -- No --> D[System Marks Not Fulfilled]
    C --> E{Completed with End OTP?}
    E -- Yes --> F[Completed]
    E -- No --> G[Admin Review or Expiry Rule]
    G --> H[Mark Not Fulfilled if Required]
    D --> I[Set Reason Code]
    H --> I
    I --> J{Therapist-caused?}
    J -- Yes --> K[Increase Therapist Unfulfilled Count]
    J -- No --> L[Do Not Penalize Therapist]
    K --> M[Notify Therapist/Admin if Threshold Crossed]
    L --> M
```

Reason categories:

1. Therapist did not arrive.
2. Patient unavailable.
3. Patient refused OTP/service.
4. Wrong location/contact issue.
5. Technical issue.
6. Admin correction.

---

## 11.6 First Session Continuation and Extension Flow

```mermaid
sequenceDiagram
    actor Therapist
    actor Patient
    participant TApp as Therapist App
    participant PApp as Patient App
    participant API as Backend API
    participant DB as PostgreSQL
    participant Worker as Worker

    Therapist->>TApp: Submit first-session assessment
    TApp->>API: Recommended sessions + frequency + notes
    API->>DB: Save assessment

    API->>PApp: Send continuation prompt
    Patient->>PApp: Accept / Modify / Decline

    alt Patient accepts recommendation
        PApp->>API: Create extension request with recommendation
    else Patient modifies
        PApp->>API: Create extension request with modified count/frequency/start date
    else Patient declines
        API->>DB: Mark treatment plan completed
        API->>PApp: Guide patient to new booking if needed
    end

    API->>DB: Store extension request
    API->>TApp: Notify therapist extension request

    Therapist->>TApp: Accept / Reject
    alt Therapist accepts
        TApp->>API: Accept extension
        API->>DB: Append new sessions
        API->>DB: Keep treatment plan active
        API->>PApp: Notify extension accepted
    else Therapist rejects or expires
        TApp->>API: Reject or worker expires request
        API->>DB: Mark extension rejected/expired
        API->>DB: Mark treatment plan completed if applicable
        API->>PApp: Ask patient to create new booking
    end
```

Extension rules:

1. Extension is always sent to the same therapist.
2. No automatic rematching in MVP.
3. Therapist gets 12 hours by default to respond.
4. Therapist cannot accept extension if balance is below minimum active threshold.
5. Allowed session counts: 7, 10, 15, 20, 30.
6. Custom counts are out of MVP unless enabled later.

---

## 11.7 Pause, Resume, and Auto-Cancel Flow

```mermaid
stateDiagram-v2
    active --> paused: patient pauses plan
    paused --> active: patient resumes within 7 days
    paused --> cancelled: patient cancels
    paused --> cancelled: no response after 8th day
```

Pause rules:

1. Pause is treatment-plan level, not individual-session level.
2. Maximum pause duration is 7 days.
3. Notification is sent on the 7th day.
4. If patient does not respond, plan auto-cancels on the 8th day.
5. Sessions during pause should be rescheduled simply using same therapist, same preferred start time, and same frequency where possible.
6. If automatic rescheduling is difficult, admin handles it manually.

---

## 11.8 Recharge and Commission Flow

```mermaid
sequenceDiagram
    actor Therapist
    participant TApp as Therapist App
    participant API as Backend API
    participant Razorpay as Razorpay
    participant DB as PostgreSQL
    participant Worker as Worker

    Therapist->>TApp: Initiates recharge
    TApp->>API: Create recharge order
    API->>DB: Create recharge record = created
    API->>Razorpay: Create payment order
    Razorpay-->>API: Order details
    API-->>TApp: Payment order details

    Therapist->>Razorpay: Completes payment
    Razorpay->>API: Payment webhook
    API->>API: Verify webhook signature
    API->>DB: Mark recharge success
    API->>DB: Credit therapist commission balance
    API->>DB: Create balance ledger entry
    API-->>TApp: Notify recharge success

    Worker->>Razorpay: Optional reconciliation check
    Worker->>DB: Fix pending/failed edge cases if needed
```

Commission deduction after session completion:

```mermaid
flowchart TD
    A[Session Completed] --> B[Load Treatment Plan]
    B --> C[Load Therapy Fee Snapshot]
    C --> D[Load Therapist Commission Profile]
    D --> E[Find Completed Session Count in Plan]
    E --> F[Select Commission Slab]
    F --> G[Calculate Commission]
    G --> H[Deduct from Therapist Balance]
    H --> I[Create Commission Ledger Record]
    I --> J{Balance Below Threshold?}
    J -- Yes --> K[Mark Ineligible for New Booking/Extension]
    J -- No --> L[Keep Eligible]
    K --> M[Send Low Balance/Inactive Notification]
```

Payment boundaries:

1. Platform does not handle patient-to-therapist payment.
2. Commission balance is not a wallet.
3. No withdrawal, transfer, or refund in MVP.
4. Razorpay is used only for therapist recharge.
5. Commission is deducted only for completed sessions.

---

## 12. Notification Architecture

### 12.1 Notification Channels

| Channel | MVP Usage |
|---|---|
| In-app notification | Patient and therapist notification center. |
| Push notification | Patient and therapist important alerts. |
| Dashboard indicator | Admin operational alerts. |
| SMS | Auth OTP only through MSG91. |
| WhatsApp | Not used in MVP. |
| Email | Not used in MVP. |

### 12.2 Notification Flow

```mermaid
flowchart LR
    DomainEvent[Domain Event]
    NotificationService[Notification Service]
    NotificationDB[(Notification Table)]
    Worker[Notification Worker]
    PushProvider[Push Provider]
    UserApp[Patient/Therapist App]
    AdminDashboard[Admin Dashboard]

    DomainEvent --> NotificationService
    NotificationService --> NotificationDB
    NotificationDB --> Worker
    Worker --> PushProvider
    PushProvider --> UserApp
    NotificationDB --> UserApp
    NotificationDB --> AdminDashboard
```

### 12.3 Recommended Design

Modules should not directly call push providers everywhere.

Instead:

1. Domain action happens.
2. Module creates a notification event or emits domain event.
3. Notification module stores notification record.
4. Worker delivers push notification if required.
5. In-app notification is shown from stored notification records.
6. Admin dashboard indicators are stored as admin notification/alert records.

This keeps the system easier to debug and retry.

---

## 13. Admin and Audit Architecture

### 13.1 Admin Role Boundary

| Role | Responsibilities |
|---|---|
| Admin | Operational review, assignment, monitoring, patient/therapist views, temporary deactivation. |
| Super Admin | Sensitive finance/config actions, suspension, commission slabs, thresholds, manual balance adjustment. |

### 13.2 Mandatory Audit Actions

The following actions must create audit logs:

1. Therapist onboarding rejection.
2. Therapist suspension/reactivation.
3. Manual balance credit/debit.
4. Commission profile change.
5. Commission slab change.
6. Treatment plan cancellation.
7. Treatment plan reassignment.
8. Session status manual override.
9. Patient deactivation.
10. Manual recharge credit.
11. Admin manual therapist assignment.
12. Sensitive configuration update.

### 13.3 Audit Log Design Principle

Audit log should capture:

- Actor user ID.
- Actor role.
- Action type.
- Target entity type.
- Target entity ID.
- Old value snapshot, where useful.
- New value snapshot, where useful.
- Mandatory reason note, where required.
- Request metadata: IP address, user agent.
- Timestamp.

---

## 14. Configuration Architecture

The system should use configuration records for business values that may change after launch.

### 14.1 MVP Configurations

| Config | Default MVP Value |
|---|---:|
| BPT session fee | ₹600 |
| MPT session fee | ₹900 |
| PhD session fee | ₹1,200 |
| Pediatric session fee | ₹700 |
| Therapist alert timeout | 20 seconds |
| Matching retry count | 2 rounds |
| Matching radius values | 5 km, 6 km, 7 km |
| Standard session duration | 60 minutes |
| OTP visible before session | 30 minutes |
| Minimum recharge amount | ₹500 |
| Low balance warning threshold | ₹200 |
| Minimum active balance threshold | ₹100 |
| Negative balance limit | -₹500 |
| Extension request expiry | 12 hours |
| Maximum pause duration | 7 days |
| Auto-cancel after pause | 8th day |

### 14.2 Configuration Access Rule

- Normal Admin can view most configuration.
- Super Admin can update sensitive configuration.
- Configuration changes must be audited.
- Some configs should be snapshotted into transactional records.

Examples of values to snapshot:

1. Therapy fee in booking/treatment/session.
2. Commission profile/slab at deduction time.
3. Therapist assignment decision.
4. Matching attempt details.

---

## 15. External Integrations

### 15.1 MSG91

Purpose:

- Send OTP for patient login.
- Send OTP for therapist login.
- Send mobile OTP in admin two-step login.

Design notes:

- Auth module owns OTP requests and verification.
- OTP attempts should be stored with status and expiry.
- Rate limiting should be applied on phone number, IP, and device where possible.

### 15.2 Razorpay

Purpose:

- Create therapist recharge orders.
- Receive payment webhooks.
- Credit commission balance after successful verified payment.

Design notes:

- Always verify webhook signature.
- Webhooks must be idempotent.
- Duplicate success webhooks should not double-credit balance.
- Store Razorpay order ID and payment ID.
- Payment reconciliation worker can check stuck/pending payments.

### 15.3 Push Provider

Purpose:

- Send booking alerts.
- Send patient/therapist important updates.

Design notes:

- Store device tokens per user/session/device.
- Push failure should not block core business transaction.
- Push delivery status can be best effort in MVP.

### 15.4 Object Storage

Purpose:

- Store therapist documents.
- Store profile photos.
- Store optional first-session attachments.

Design notes:

- Backend should not expose raw storage keys directly.
- Use signed URLs or controlled proxy access.
- Store file metadata in DB.
- Validate file type, size, and purpose.

### 15.5 Google Maps

Purpose:

- Therapist app opens patient booking location in Google Maps.

Design notes:

- No live tracking in MVP.
- Store latitude/longitude for matching and map redirect.
- Also store readable address text for admin/support.

---

## 16. Background Jobs and Workers

### 16.1 Required Workers

| Worker | Responsibility |
|---|---|
| Matching Worker | Runs async therapist matching and 20-second attempt timeout handling. |
| Notification Worker | Sends push notifications and marks delivery status. |
| Session Expiry Worker | Marks sessions not fulfilled if not started/completed as per rules. |
| Pause Expiry Worker | Sends 7th-day notification and auto-cancels on 8th day. |
| Extension Expiry Worker | Expires extension requests after configured time. |
| Payment Reconciliation Worker | Checks stuck Razorpay payments and supports manual recovery. |
| Low Balance Worker | Sends warnings and updates eligibility when balance crosses threshold. |

### 16.2 Worker Deployment Options

For MVP, there are two acceptable options:

| Option | Description | Recommendation |
|---|---|---|
| Same binary, different mode | `api` and `worker` commands in same repo. | Recommended. |
| Separate worker service | Separate deployable process. | Good later if workload grows. |

Recommended command structure:

```bash
./app api
./app worker
```

### 16.3 Idempotency Requirement

Workers must be idempotent because jobs may retry.

Examples:

1. Matching worker should not assign two therapists to the same booking.
2. Payment webhook should not credit balance twice.
3. Commission deduction should not happen twice for one completed session.
4. Notification retries should not create duplicate in-app notification records unless intended.

---

## 17. Data Consistency and Transactions

### 17.1 Transaction Boundaries

Use database transactions for operations that update multiple related records.

Examples:

1. Therapist accepts booking:
   - Mark matching attempt accepted.
   - Mark booking accepted/assigned.
   - Create treatment plan.
   - Create first session.
   - Create notifications.

2. Session completion:
   - Mark session completed.
   - Update completed session count.
   - Calculate commission.
   - Deduct balance.
   - Create commission ledger.
   - Create notification.

3. Recharge success:
   - Mark recharge success.
   - Credit therapist balance.
   - Create balance ledger.
   - Update therapist eligibility if required.

### 17.2 Race Conditions to Prevent

| Risk | Prevention |
|---|---|
| Two therapists accepting same booking | DB row lock or conditional update on booking status. |
| Duplicate payment webhook credit | Unique payment ID + idempotent processing. |
| Duplicate commission deduction | Unique ledger entry per session ID. |
| Matching worker and admin assign at same time | Booking status conditional update and transaction lock. |
| Extension accepted after expiry | Conditional update on extension status. |
| Session completed after cancellation | Validate current session and plan status before OTP acceptance. |

---

## 18. Security and Access Control HLD

### 18.1 Auth Model

| Actor | Login Method |
|---|---|
| Patient | Mobile OTP |
| Therapist | Mobile OTP |
| Admin | Email + password + mobile OTP |

### 18.2 Token Model

- JWT access token for protected APIs.
- Opaque refresh token stored as hash in DB.
- User sessions stored server-side.
- Logout invalidates current session.
- Logout all invalidates all sessions.

### 18.3 Authorization Model

Simple RBAC roles:

- `patient`
- `therapist`
- `admin`
- `super_admin`

Authorization rules:

1. Patient can access only own booking, plan, session, location, and notification data.
2. Therapist can access only own onboarding, booking attempts, assigned plans, sessions, balance, and notifications.
3. Admin can access operational data.
4. Super Admin can perform sensitive finance/config/suspension actions.
5. Backend must enforce role and ownership checks; frontend hiding is not enough.

### 18.4 Sensitive Data Protection

1. OTPs should be stored hashed or encrypted where possible.
2. Therapist documents should not be publicly accessible.
3. Signed URLs should have short expiry.
4. Access to documents should be role-controlled.
5. Audit logs should be append-only from application perspective.
6. Admin actions should require reason notes for sensitive flows.

---

## 19. API Boundary Overview

Exact API design will be created later, but HLD-level API groups should be:

| API Group | Example Responsibilities |
|---|---|
| `/auth` | OTP login, admin login, refresh, logout. |
| `/me` | Current user profile/session info. |
| `/patients` | Patient profile and own data. |
| `/patient-locations` | Saved locations and last-used booking location. |
| `/therapists/onboarding` | Therapist profile, documents, submission status. |
| `/therapists/availability` | Availability windows. |
| `/bookings` | Patient booking requests and status. |
| `/therapist/bookings` | Therapist request alerts, accept/reject. |
| `/treatment-plans` | Own plan views, pause/cancel/extension actions. |
| `/sessions` | Session OTP visibility and therapist OTP submission. |
| `/assessments` | First-session assessment submission/view. |
| `/extensions` | Extension request and therapist response. |
| `/payments/recharges` | Therapist recharge order and status. |
| `/notifications` | In-app notifications and read status. |
| `/admin/*` | Admin operational APIs. |
| `/super-admin/*` | Sensitive configuration/finance APIs, or protected admin APIs. |

Design note:

- Admin and Super Admin APIs can share `/admin` routes with permission checks, or use separate route grouping for clarity.
- Ownership checks must be implemented in service layer, not only middleware.

---

## 20. Deployment View

### 20.1 MVP Deployment Architecture

```mermaid
flowchart TB
    Internet[Internet]
    Nginx[Nginx + HTTPS]

    AdminWeb[Admin Web Static Build]
    API[Go Backend API Process]
    Worker[Go Worker Process]
    DB[(PostgreSQL)]
    Redis[(Redis Optional)]
    Storage[(S3/Object Storage)]

    Internet --> Nginx
    Nginx --> AdminWeb
    Nginx --> API
    API --> DB
    Worker --> DB
    API --> Redis
    Worker --> Redis
    API --> Storage
    Worker --> Storage
```

### 20.2 Recommended Environments

At minimum:

1. Local development.
2. Staging/UAT.
3. Production.

For MVP, staging is important because payment webhooks, OTP, and push notifications need testing before production.

### 20.3 Deployment Notes

1. Use HTTPS for all environments exposed externally.
2. Store secrets in environment variables or secret manager.
3. Do not commit `.env` files.
4. Run DB migrations during deployment or through controlled migration command.
5. Keep API and worker deploy versions in sync.
6. Ensure background worker is running in production.
7. Configure log rotation and DB backups.

---

## 21. Observability and Monitoring

For MVP, keep observability simple but useful.

### 21.1 Logging

Use structured logs with:

- Request ID.
- User ID, where available.
- Role.
- Module name.
- Entity ID.
- Error code.
- Latency.

### 21.2 Metrics to Track

| Area | Metrics |
|---|---|
| Booking | Created, assigned, cancelled, admin fallback count. |
| Matching | Attempt count, timeout count, acceptance rate, average assignment time. |
| Therapist | Onboarding submitted/approved/rejected, active/inactive count. |
| Session | Scheduled, started, completed, not fulfilled. |
| Payment | Recharge created/success/failed, webhook failures. |
| Commission | Total deductions, negative balance count. |
| Notifications | Created, sent, failed. |
| Admin | Manual overrides, session corrections, balance adjustments. |

### 21.3 Alerts

MVP operational alerts can start as admin dashboard indicators.

Important alerts:

1. No therapist accepted booking.
2. High unfulfilled session count.
3. Payment webhook failed.
4. Recharge stuck in pending.
5. Worker not processing matching queue.
6. Too many OTP failures.

---

## 22. Non-Functional Requirements for MVP

### 22.1 Reliability

1. Booking and matching should be recoverable if worker restarts.
2. Payment webhook processing must be idempotent.
3. Commission deduction must not duplicate.
4. Admin fallback must be available when automation fails.

### 22.2 Performance

MVP expected load is likely moderate.

Recommended targets:

| Operation | Target |
|---|---:|
| Normal API response | < 500 ms for simple reads/writes |
| Booking request creation | < 1 second, excluding async matching |
| Matching attempt timeout | 20 seconds per therapist |
| OTP validation | < 500 ms |
| Admin list pages | Paginated |

### 22.3 Scalability

The modular monolith should support initial MVP scale comfortably if:

1. DB indexes are designed properly.
2. Admin lists are paginated.
3. Matching worker uses controlled batch processing.
4. Push notifications are async.
5. File uploads go to object storage.

### 22.4 Maintainability

1. Keep modules clearly separated.
2. Avoid business logic inside handlers.
3. Use common error/response format.
4. Use migrations for all DB changes.
5. Use seed scripts/migrations for roles, permissions, and initial configs.
6. Write unit tests for important business rules.

---

## 23. MVP Simplifications Preserved in HLD

| Complex Area | MVP Simplification |
|---|---|
| Matching | Radius + sorting + one-by-one alerts. No zone fallback. |
| Availability | Simple availability windows, no full calendar. |
| Patient payment | Not handled by platform. |
| Commission | Deduct only after completed session. |
| Wallet risk | Call it commission balance, not wallet. |
| Notifications | Push + in-app + dashboard only. No WhatsApp/email. |
| Admin alerts | Dashboard indicators only. |
| Pause | Plan-level pause only. |
| Extension | Same therapist only. No automatic rematching. |
| Documents | Admin approves profile as a whole. No document-level workflow. |
| RBAC | Simple roles and backend checks. No complex RBAC UI. |

---

## 24. Suggested Implementation Phasing

### Phase 0 — Backend Foundation

1. Project structure.
2. Config management.
3. DB connection.
4. Migration setup.
5. Logging.
6. Error handling.
7. Response envelope.
8. Middleware.
9. Transaction helper.
10. File upload foundation.

### Phase 1 — Auth, Users, Profiles

1. Auth integration with existing design.
2. Patient profile.
3. Therapist profile.
4. Therapist onboarding.
5. Therapist documents.
6. Admin review.
7. Simple RBAC checks.

### Phase 2 — Booking and Matching Core

1. Patient booking request.
2. Patient locations.
3. Therapist availability.
4. Matching eligibility.
5. Matching attempts.
6. Therapist accept/reject.
7. Admin fallback assignment.

### Phase 3 — Treatment Plan and Session Core

1. Treatment plan creation.
2. Initial session generation.
3. OTP visibility.
4. Start OTP validation.
5. End OTP validation.
6. Not fulfilled handling.
7. First-session assessment.

### Phase 4 — Extension, Pause, Cancellation

1. First-session continuation prompt.
2. Extension request.
3. Therapist extension response.
4. Append sessions.
5. Plan-level pause/resume.
6. Auto-cancel after pause expiry.
7. Treatment cancellation.

### Phase 5 — Payments and Commission

1. Razorpay recharge order.
2. Webhook verification.
3. Balance credit.
4. Commission slab configuration.
5. Commission deduction on session completion.
6. Balance ledger.
7. Low-balance/inactive eligibility.

### Phase 6 — Notifications, Admin Views, Audit

1. In-app notification records.
2. Push notification delivery.
3. Admin dashboard indicators.
4. Audit log coverage.
5. Admin list/detail screens.
6. Super Admin configuration controls.

---

## 25. Key Engineering Risks

| Risk | Mitigation |
|---|---|
| Matching race condition | Conditional booking status update and DB row locks. |
| Duplicate Razorpay webhook | Idempotency using unique payment ID/order ID. |
| Duplicate commission deduction | Unique commission ledger per session. |
| Bad therapist eligibility logic | Centralize eligibility service. |
| Pause/resume complexity | Keep plan-level pause and simple rescheduling. |
| Push delivery unreliability | Store in-app notification as source of truth. |
| Admin misuse of sensitive actions | Super Admin restrictions + mandatory audit log. |
| Document access leakage | Signed URLs and role checks. |
| Overcomplicated MVP | Keep out-of-scope items frozen. |

---

## 26. Decisions Finalized in This HLD

1. Backend will be designed as a Golang modular monolith.
2. PostgreSQL will be the primary source of truth.
3. Background workers are required for matching, expiry, notifications, and payment reconciliation.
4. Matching is asynchronous, not a blocking patient API call.
5. Booking Request, Treatment Plan, Session, Assessment, and Extension Request are separate concepts.
6. Therapist onboarding approval is required before receiving requests.
7. Availability is handled using simple availability windows.
8. Session verification uses patient-visible Start OTP and End OTP.
9. Commission deduction happens only on completed sessions.
10. Razorpay is used for therapist recharge.
11. Push and in-app notifications are used for patient/therapist; admin gets dashboard indicators.
12. WhatsApp and email are excluded from MVP.
13. Admin and Super Admin roles are both included.
14. Sensitive actions must be audited.

---

## 27. Next Step After HLD

After this HLD is reviewed and accepted, the recommended next document is:

**Step 3C — Database Schema Design**

The DB Schema Design should define tables for:

1. Users/Auth references.
2. Patient profiles and locations.
3. Therapist profiles, onboarding, documents, availability.
4. Booking requests and matching attempts.
5. Treatment plans and sessions.
6. First-session assessments.
7. Extension requests.
8. Pause/cancellation records.
9. Recharge records.
10. Commission balance and ledger.
11. Notifications.
12. Configuration.
13. Audit logs.
14. File metadata.

After DB Schema, proceed to module-wise LLD and API design.
