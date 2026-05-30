# Booking Flow — Home-Visit Physiotherapy App

## 1️⃣ Treatment Booking Request (Patient Side)

### What Patient Does

The patient initiates a **Treatment Booking Request**, not individual sessions.

**Patient submits:**

* Therapy type

  * ### BPT – ₹600

  * ### MPT – ₹900

  * ### PhD – ₹1,200

  * Padietric \- 700  
* Gender Selection  
  * For Female  
    * If the Allow male option is selected, then search both male and female therapists. Female first preference.  
    * If the Allow male option is not selected, then search only female therapists.  
  * For Male  
    * Always match male therapist.  
* Preferred frequency (daily / alternate / weekly)  
* Time slot  
* Symptoms (text) (Optional)

Note:

* Initially always book for 1 session.  
* During booking, prefill the last used location if present, otherwise ask user to add a new location, or select from saved location (if any). Lets keep profile location and booking location separate.

### What Patient Sees

After submission:

**“We are finding the best therapist for your request.**  
 **Please check back after sometime”**

📌 No instant assignment  
 📌 Sets correct expectation  
 📌 Allows controlled backend matching

##  **2️⃣ Therapist Matching & Notification (Backend-Controlled)**

### **Matching Logic (Phase-1)**

1. Identify therapists in patient’s 5 km, 6km and 7 km radius  
2. Sort therapists by:  
   * Gender.  
   * Availability on requested time slot.  
   * distance-based or zone-based matching (configurable) (less distance is preferred) (fallback to adjacent zones) (5,6,7 km)  
   * Number of active ongoing treatment plans (less is preferred)  
   * Unfulfilled sessions (more unfulfilled sessions, less preferrable)  
   * Activated (Coins present above threshold)  
3. Notify therapists **one at a time**

---

### **Therapist Notification Cycle**

* Therapist app buzzes for **20 seconds**  
* Therapist can view the request details and patient location(Redirect to google map) \[No Need live tracking\]  
* Therapist can:  
  * Accept  
  * Reject  
* If no response → auto reject after timeout

📌 Try up to 2**N therapists** (sorted therapist list)

### **Fallback Logic**

* If no therapist accepts:  
  * Admin manually intervenes

## 3️⃣ Treatment Plan Creation (System Action)

Once a therapist accepts:

### **System Automatically:**

* Creates a **Treatment Plan**  
* Assigns:  
  * Patient  
  * Therapist  
  * Therapy type  
  * Fix the slot.  
  * Frequency \= 1  
* Sets status → `Active`

### **Initial Session Generation**

Based on patient’s request:

* Create a session record  
* The session contains:  
  * Scheduled date & time  
  * Start OTP  
  * End OTP  
  * isFirstSession (boolean)  
  * Status \= `Scheduled`

## 4️⃣ Session Execution & Verification (Critical)

Each session follows the same controlled flow.

### **Before Session**

* OTPs are already generated  
* Visible only to **patient**

---

### **Session Start**

1. Therapist arrives  
2. Patient shares **Start OTP**  
3. Therapist enters OTP  
4. Session \-\> Initiate  
5. If it is first session, Therapist uploads a document (fill digital form and upload other document if any)  
6. Session status → `Started`

---

### **Session End**

1. Patient shares **End OTP**  
2. Therapist enters OTP  
3. Session status → `Completed`  
4. Platform deducts commission from therapist balance  
5. If it is the first session, after the therapist enters the end otp, notification goes to the patient.  
   1. Do you want to continue with 30 sessions? Yes/No  
   2. No \=\> How many sessions you want to prefer \=\> 10, 20, 30, …. \=\> Send request to therapist for acceptance \=\> After accept append the sesssions  
      1. Cancel button \=\> Are you not happy with the therapist. Yes/No  
      2. Yes (not happy case)=\> Reason. You can book a new therapist from the booking tab.  
      3. No (happy case) \=\> You can book a new therapist from the booking tab.  
   3. If patient ignores → plan stays with only 1 completed session → marked completed

### **If OTP Is NOT Shared**

* Session status → `Not Fulfilled`  
* Session does NOT count for commission  
* Therapist’s **unfulfilled session count increases**  
* Some alert notification to therapist  
* For a therapist, if unfulfilled/missed session count is more than a certain threshold, then Admin may blocked the therapist for new booking.  
* If Admin blocks the therapist, the therapist is not eligible for new bookings. They can continue their existing booking. We will also notify user that App will not be responsible if you are taking offline services.In case you still want to continue with the app, then please request a new booking.

📌 Used later for trust scoring / suspension rules

## 5️⃣ Treatment Plan Completion

When all planned sessions are completed:

### **Patient Prompted:**

“Do you want to continue treatment?”

Patient is shown a **simple extension form**:

* Number of additional sessions  
* (Optional) frequency update  
* Date

---

### **On Form Submission**

The system creates a **Treatment Extension Booking Request** with the same therapist.

* Treatment Plan is updated  
* New sessions are appended  
* Same therapist continues

📌 This request is always sent to the **same therapist** who was previously assigned to the Treatment Plan.

📌 Therapist cannot extend sessions on their own  
 📌 Patient always confirms

### **Therapist Confirmation for Extension**

Upon receiving the extension request:

* The therapist is notified  
* Therapist can:  
  * **Accept** the extension  
  * **Reject** the extension (with optional reason)

### **Extension Approval Flow**

#### **If Therapist Accepts:**

* The existing Treatment Plan is updated  
* New sessions are appended to the same Treatment Plan  
* Treatment Plan status remains **Active**  
* Same therapist continues treatment

#### **If Therapist Rejects:**

* The patient is notified about the unavailability of the therapist. And request to do a new booking request.  
* Treatment Plan is marked as **Completed**

## **6️⃣ Treatment Plan Cancellation & Updation Rules**

## Patients

### **Pause / Resume Treatment Plan** 

* Patients may pause treatment temporarily for a maximum of 7 days.  
* Send notification on the last day / 7th day. Patients can either continue or cancel.  
* If not responded, auto cancel on 8th day.  
* Sessions during pause are rescheduled

### **Extend Treatment (Possible only after all sessions for a treatment plan is completed)**

(Covered above)

* ### Patient requests additional sessions

* ### Therapist must accept

### 

### **Patient Cancellation**

* Patient can cancel treatment plan anytime with a reason.  
* Remaining sessions are marked as `Cancelled`  
* No further sessions executed.  
* After cacellation, take patient to the booking page.  
* Therapist is notified about the cancellation.  
---

### **Update Contact Details**

* Address text  
* Phone number

(If patient want to change the therapist in between treatment then patient simply need to cancel their scheduled session and rebook)

📌 Address change may trigger admin review

## Therapist

### **Therapist Cancellation & Updates**

**MVP Recommendation:**

* Therapist cannot cancel directly or update plan  
* Therapist can request cancellation or update  
* Admin decides:  
  * Reassign therapist  
  * Or terminate plan

📌 Prevents service disruption  
 📌 Maintains platform control

## 7️⃣ Key Statuses

### **Treatment Plan Status**

* Requested  
* Matching  
* Active  
* Completed  
* Cancelled  
* Paused (optional)

---

### **Session Status**

* Scheduled  
* Started  
* Completed  
* Not Fulfilled  
* Cancelled


# Payment Flow

## 1️⃣ Core Principle (Very Important)

* **The platform does NOT handle patient ↔ therapist payments.**  
* The platform only manages **advance commission collection from therapists**.

## 2️⃣ Physiotherapist Prepaid Commission Balance (NOT a Wallet)

### **What This Balance Is**

* An **internal accounting balance**  
* Represents **advance commission payable to the platform**  
* Cannot be:  
  * Withdrawn  
  * Transferred  
  * Refunded

📌 This is **not** a wallet under RBI definition  
 📌 This is a **prepaid platform fee**

### **Recharge Flow**

1. Therapist initiates recharge (e.g. ₹500)  
2. Payment via Razorpay / Cashfree  
3. On payment success:  
   * `therapist_balance += recharge_amount`  
   * Therapist status → Active  
4. Therapist becomes visible for bookings

### **Minimum Balance Rule**

* Admin-configured minimum balance threshold (e.g. ₹100)  
* If balance \< threshold:  
  * Therapist status → Inactive  
  * Cannot receive new treatment plans  
* Existing treatment plans:  
  * Can continue (MVP decision)  
* **Balance warning notification** to therapist when balance is approaching threshold.

## 3️⃣ Commission Deduction Model (Per Session)

### Core Principle

**Commission is calculated per completed session, based on therapy type fee and session count within the treatment plan.**

Key clarifications:

* % is applied on **session fee**  
* Slab depends on **number of completed sessions in the same treatment plan**  
* Deduction happens **only when session \= Completed**

### Commission Slabs (Clean Definition)

**A. Regular Therapist Commission Profile**

| Completed Session Count (within the same Treatment Plan) | Commission % |
| ----- | ----- |
| 1 – 15 | 12% |
| 16 – 30 | 8% |
| 31+ | 5% |

---

**B. Gold Therapist Commission Profile**

| Completed Session Count (within the same Treatment Plan) | Commission % |
| ----- | ----- |
| 1 – 15 | 9% |
| 16 – 30 | 7% |
| 31+ | 5% |

### Deduction Flow (Step-by-Step)

* Session marked **Completed**  
* System fetches:  
  * Treatment Plan  
  * Therapy fee  
  * Therapist commission profile  
  * Completed session count  
* Determine slab  
* Calculate commission  
* Deduct from therapist prepaid balance  
* Store deduction record

## **6️⃣ Admin Controls (Critical)**

Admin can:

* Set percentage commission per session  
* Set minimum balance threshold  
* View:  
  * Recharge history  
  * Session-wise deductions  
  * Current balances  
* Manually adjust balance (audited)

## What Happens If Treatment Has Many Sessions

## and Therapist Does NOT Recharge?

### **First: Lock the Core Principle**

**Commission is charged per completed session, regardless of balance. Balance can be negative.**

The balance is **not a limiter for session completion**.

Wallet \= Prepaid Commission Balance

## **7️⃣ What We Are Explicitly NOT Doing**

❌ Patient pays therapist inside app  
 ❌ Therapist withdrawal / payout  
 ❌ Wallet transfers  
 ❌ Automated refunds  
 ❌ GST invoice per session




# Admin Flow

## Therapist Management (Critical)

### **Therapist Approval**

Admin can:

* View therapist profile and review the documents  
* Approve / reject therapist onboarding  
* Activate / deactivate therapist manually

### **Therapist Status Control**

Admin can:

* Set therapist status:  
  * Active  
  * Inactive  
  * Suspended

### **Therapist Commission Profile**

Admin can:

* Assign commission profile:  
  * Regular  
  * Gold  
* Change profile (**Commission profile change applies from next completed session**, not retroactive)

### **Therapist Balance Management**

Admin can:

* View:  
  * Current balance  
  * Recharge history  
  * Session-wise commission deductions  
* Manually adjust balance (with reason)(Voucer Code)  
  * Voucher adjustments should be **non-negative only** (credit-only)

📌 All adjustments logged

## Patient Management (Lightweight)

Admin can:

* View patient profile  
* View treatment history (Document view and other details)  
* Deactivate patient (rare cases)

📌 No medical data editing

## 4️⃣ Booking & Treatment Control (Very Important)

### **4.1 Booking Requests**

Admin can:

* View incoming booking requests  
* If no therapist accept the request, Admin can manually assign therapist  
* Override matching logic  
  * Patient is matched with a particular type therapist (BPT).   
  * Now admin can override and match the patient with another therapist (BPT only).  
  * All other parameters will remains same.  
  * Patient is notified about the therapist change.  
  * Every manual override should leave an **audit note**

---

### **4.2 Treatment Plans**

Admin can:

* View treatment plan details  
* Pause / resume plans  
* Cancel plans if required.  
* Reassign therapist if required. Reassignment only allowed when:  
  * plan is Paused, OR  
  * current therapist is Suspended

### **Extension Requests**

Admin can:

* View extension requests  
* See therapist response  
* Approve / reject manually if needed

## 5️⃣ Session Monitoring (Commission Safety)

Admin can:

* View all sessions  
* Filter by:  
  * Date  
  * Status  
  * Therapist

* Manually update session status (rare, audited)  
* View unfulfilled session count per therapist

## 6️⃣ Payments & Finance Control (MVP-Safe)

### **6.1 Recharges**

Admin can:

* View therapist recharge history  
* Verify payment status  
* Manually mark recharge as credited (edge case)

---

### **6.2 Commission Records**

Admin can:

* View commission per session  
* Export basic CSV (optional)  
* See negative balances\\

### **6.3 Threshold Configuration**

Admin can:

* Set:  
  * Minimum balance threshold  
  * Default recharge amount

## 7️⃣ Configuration (Global Controls)

Admin can manage:

* Therapy types  
* Session fees per therapy  
* Commission slab percentages  
* Matching parameters:  
  * Therapist retry count  
  * Notification timeout

📌 No feature flags yet

---

## **8️⃣ Notifications Control (Basic)**

Admin can:

* Trigger manual notifications  
* View notification logs

📌 No template editor required in MVP

## 9️⃣ Audit & Logs (Light but Important)

Admin can view:

* Balance adjustment logs  
* Session override logs  
* Plan cancellation logs

📌 Read-only


# Notification Flow

### **🔔 Patient Notifications**

**Booking**

* Booking request submitted  
* Therapist assigned  
* Therapist rejected / reassigned (admin override)

**Sessions**

* Session scheduled  
* First session completed → “Continue treatment?” prompt  
* Session marked Not Fulfilled  
* Treatment paused / resumed  
* Treatment cancelled  
* Extension accepted / rejected

### **🔔 Therapist Notifications**

**Booking**

* New booking request (20s timer)  
* Booking assigned by admin

**Sessions**

* Upcoming session reminder (optional, phase-1)  
* Session marked Not Fulfilled (alert)  
* Balance low warning  
* Therapist status changed (active / inactive / suspended)

**Extensions**

* Treatment extension request  
* Extension accepted / rejected result

### **🔔 Admin Notifications (Optional / Dashboard-based)**

* No therapist accepted booking  
* Therapist balance below threshold  
* High unfulfilled session count  
* Failed recharge / manual credit needed

📌 No notification template editor required.



# Some Additional Requirements

**What will happen during the session**

* Patient will share the start OTP(Number)  
* Start the session  
* Patient will share the end OTP  
* Then Patient will get a Alert do you want to continue the session with this therapist  
  * If Patient click on YES  
  * Then open a Booking Form where patient can book the session for long day like 7,15 or 30 there will be also option weather they are booking for regular day treatment or alternate day  
  * After submit the booking request  
  * Therapist will receive the Booking Request(Receive only therapist who is recently did the treatment)

**Therapist App**

* There will show Alert if Therapist miss the session  
* If therapist Continue miss the session   
* Then Admin may blocked the therapist for new booking and admin can transfer their session to another therapist  
* Therapist can view the patient location(Redirect to google map)No Need live tracking

**Patient App**

* Patient can change cancel there Booked session   
* If patient want to change the therapist in between treatment then patient simply need to cancel their scheduled session and rebook(Or if Possible need to handle other way for changing therapist in between treatment)


# Auth Flow

## 1. Purpose

The Auth Module manages user authentication, OTP verification, admin two-factor login, JWT access tokens, refresh-token sessions, logout, and session revocation.

This module is responsible for:

- Phone OTP login for patients and therapists.
- Email + password + phone OTP login for admin.
- New user creation during first-time patient/therapist OTP login.
- Session creation and refresh-token lifecycle.
- Access token generation for protected APIs.
- Logout from current device.
- OTP and password abuse protection using rate limits and attempt counters.
- Recording login/session metadata for audit and security.

The Auth Module does **not** manage detailed user profiles. Profile data belongs to User/Profile modules. Auth only owns identity, credentials, sessions, and login flow.

---

## 2. Actors

| Actor | Login Method | Notes |
|---|---|---|
| Patient | Mobile OTP | Patient account can be auto-created after OTP verification. |
| Therapist | Mobile OTP | Therapist account can be created by admin/onboarding flow; login uses OTP. |
| Admin | Email + password + mobile OTP | Requires password verification followed by OTP verification. |

---

## 3. Auth Design Decisions

| Area | Decision |
|---|---|
| OTP provider | MSG91 |
| Patient login | Phone OTP only |
| Therapist login | Phone OTP only |
| Admin login | Email + password + phone OTP |
| Access token | JWT, short-lived |
| Refresh token | Opaque random token, stored as hash in DB |
| Session storage | `user_sessions` table |
| Refresh token rotation | Recommended on every refresh |
| OTP tracking | `otp_attempts` table |
| Admin two-step login tracking | `auth_challenges` table |
| Authorization | RBAC using `roles`, `permissions`, `user_roles`, `role_permissions` |
| Rate limiting | Redis preferred; DB counters remain source of auth attempt history |
| Password storage | Hash only; use bcrypt/argon2id |
| Token transport | Mobile apps may store tokens securely; admin web should prefer HTTP-only secure cookies or secure token storage depending frontend decision |


