# **Physio-Backend** **Database Implementation Sheet**

## **Suggested referential constraints**

* Use ON DELETE CASCADE only for pure child detail tables like line items, status histories, request persons, and comments.  
* Use restrictive/default foreign keys for master business records like users, care\_cases, appointments, payments, and file\_uploads.  
* Avoid cascading deletes on payments, file\_uploads, notifications, and audit logs.  
* Prefer status-based lifecycle closure over hard delete for transactional records.


# **3\. Identity and Access**

We have a total of 9 tables under Identity and Access. These tables are divided into 3 groups:

1. Setup Tables (*`These are usually created once by your team.These are not populated by patient/admin login flow every time.`*)  
   1. `roles`  
   2. `permissions`  
   3. `role_permissions`  
2. User identity tables (These are populated when a user account is created.)  
   1. `users`  
   2. `user_roles`  
   3. `password_credentials` only for admin  
3. Runtime auth tables (`These are populated during login/auth activity.`)  
   1. `otp_attempts`  
   2. `auth_challenges`  
   3. `user_sessions`


* Patients and guides continue to authenticate using phone OTP only.  
* Admins and internal staff authenticate using email \+ password \+ phone OTP.  
* The users table remains the root identity table for all actors.  
* Authentication credentials and multi-step login state are stored in separate tables.  
* All SQL below is written to be directly usable in PostgreSQL, with ALTER statements for existing tables and CREATE statements for new tables.

### **Relationship Summary**

**users:** Root identity table. Referenced by password\_credentials.user\_id, auth\_challenges.user\_id, otp\_attempts.user\_id, and user\_sessions.user\_id.

**password\_credentials:** One-to-one with users. Stores hashed password and lock controls for staff/admin accounts.

**otp\_attempts:** Stores OTP send and verify attempts. Optionally linked to a user and linked from auth\_challenges.

**auth\_challenges:** Tracks multi-step login state such as PASSWORD\_VERIFIED -> OTP\_SENT -> COMPLETED.

**user\_sessions:** Stores refresh-token-based sessions and records auth strength for the session.

## **users**

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | :---: | :---: | :---: | ----- |
| id | uuid | No | \- | PK | Primary identifier |
| phone\_country\_code | varchar(8) | No | \- |  | Example: \+91 |
| phone\_number | varchar(20) | No | \- |  | Raw local number |
| Phone\_e164  | varchar(24) | No | \- | UQ | Canonical unique phone in E.164 format |
| email | varchar(150) | Yes | \- | UQ (partial) | Primary login identifier for admin/staff accounts |
| primary\_role | varchar(32) | No | \- |  | Fast routing only; not full RBAC |
| is\_active | boolean | No | true |  | Soft operational disable |
| is\_phone\_verified | boolean | No | false |  | Set true after OTP verify |
| is\_email\_verified | boolean | No | false |  | Set true after admin/staff email verification |
| last\_login\_at | timestamptz | Yes | \- |  | Last successful login |
| created\_at | timestamptz | No | now() |  | Creation timestamp |
| updated\_at | timestamptz | No | now() |  | Update timestamp |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| pk\_users | id | PK | Primary key |
| uq\_users\_phone\_e164 | phone\_e164 | UNIQUE | Prevents duplicate identities |
| idx\_users\_primary\_role | primary\_role | INDEX | Useful for ops search |
| uq\_users\_email | lower(email) |  |  |


## **password\_credentials**

### **Column**

**Purpose:** Stores password-based authentication details for admin/staff users, including lock and reset controls.

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | :---: | :---: | :---: | ----- |
| id | uuid | No | \- | PK | Primary identifier |
| user\_id | uuid | No | \- | UQ, FK | References users(id); one-to-one with user |
| password\_hash | text | No | \- |  | Hashed password only; never store raw password |
| password\_changed\_at | timestamptz | No | now() |  | Last password update time |
| password\_reset\_required | boolean | No | false |  | Force reset on next login if true |
| failed\_attempt\_count | integer | No | 0 |  | Increment on password failure |
| locked\_until | timestamptz | Yes | \- |  | Temporary lockout expiry |
| created\_at | timestamptz | No | now() |  | Creation timestamp |
| updated\_at | timestamptz | No | now() |  | Update timestamp |

## **auth\_challenges**

**Purpose:** Tracks multi-step authentication state for admin/staff login flows such as password verification followed by OTP verification.

### **Column**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | :---: | :---: | :---: | ----- |
| id | uuid | No | \- | PK | Primary identifier |
| user\_id | uuid | No | \- | FK | References users(id) |
| challenge\_type | varchar(32) | No | \- |  | Examples: ADMIN\_LOGIN\_2FA, PASSWORD\_RESET |
| status | varchar(32) | No | \- |  | Examples: PASSWORD\_VERIFIED, OTP\_SENT, COMPLETED |
| otp\_attempt\_id | uuid | Yes | \- | FK | Optional link to otp\_attempts(id) |
| ip\_address | inet | Yes | \- |  | IP address of login attempt |
| device\_id | varchar(128) | Yes | \- |  | Device identifier |
| user\_agent | text | Yes | \- |  | Browser/app user agent |
| expires\_at | timestamptz | No | \- |  | Challenge expiry time |
| completed\_at | timestamptz | Yes | \- |  | Set when challenge completes |
| created\_at | timestamptz | No | now() |  | Creation timestamp |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| idx\_auth\_challenges\_user\_created | user\_id, created\_at DESC | INDEX |  |
| idx\_auth\_challenges\_status | status | INDEX |  |
| idx\_auth\_challenges\_expires\_at | expires\_at | INDEX |  |

### **Recommended Enum Values**

#### **`challenge_type`**

| Value | Meaning |
| ----- | ----- |
| ADMIN\_LOGIN\_2FA | Admin login flow (password \+ OTP) |
| PASSWORD\_RESET | Password reset verification |
| STEP\_UP\_AUTH | Re-authentication for sensitive actions |

#### **`status`**

| Value | Meaning |
| ----- | ----- |
| PASSWORD\_VERIFIED | Password step passed |
| OTP\_SENT | OTP sent to user |
| OTP\_VERIFIED | OTP successfully verified |
| COMPLETED | Full auth flow completed |
| FAILED | Challenge failed |
| EXPIRED | Challenge expired |

## **roles**

**Purpose:** Master table for application roles used by RBAC.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | ----- | ----- | ----- | ----- |
| id | uuid | No |  | PK |  |
| code | varchar(50) | No |  | UQ | PATIENT, ADMIN, GUIDE, etc. |
| name | varchar(100) | No |  |  |  |
| description | text | Yes |  |  |  |
| created\_at | timestamptz | No | now() |  |  |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| pk\_roles | id | PK |  |
| uq\_roles\_code | code | UNIQUE |  |

## **permissions**

**Purpose:** Granular permission catalog used by role\_permissions.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | ----- | ----- | ----- | ----- |
| id | uuid | No |  | PK |  |
| code | varchar(100) | No |  | UQ |  |
| name | varchar(150) | No |  |  |  |
| description | text | Yes |  |  |  |
| created\_at | timestamptz | No | now() |  |  |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| uq\_permissions\_code | code | UNIQUE |  |

## **role\_permissions**

**Purpose:** Maps roles to permissions for RBAC enforcement.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | ----- | ----- | ----- | ----- |
| role\_id | uuid | No |  | PK, FK |  |
| permission\_id | uuid | No |  | PK, FK |  |
| created\_at | timestamptz | No | now() |  |  |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| pk\_role\_permissions | (role\_id, permission\_id) | PK |  |

### **Relationship notes**

| Direction | Table / Column | References | Remarks |
| ----- | ----- | ----- | ----- |
| FK Out | role\_id | roles(id) | Delete cascade allowed |
| FK Out | permission\_id | permissions(id) | Delete cascade allowed |

## **user\_roles**

**Purpose:** Assigns one or more roles to a user.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | ----- | ----- | ----- | ----- |
| user\_id | uuid | No |  | PK, FK |  |
| role\_id | uuid | No |  | PK, FK |  |
| created\_at | timestamptz | No | now() |  |  |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| pk\_user\_roles | (user\_id, role\_id) | PK |  |
| idx\_user\_roles\_role | role\_id | INDEX | Reverse lookups by role |

### **Relationship notes**

| Direction | Table / Column | References | Remarks |
| ----- | ----- | ----- | ----- |
| FK Out | user\_id | users(id) | Delete cascade allowed |
| FK Out | role\_id | roles(id) | Delete cascade allowed |

## **user\_sessions**

**Purpose:** Stores refresh-token-based login sessions. Updated to record authentication strength used when the session was created.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | :---: | :---: | :---: | ----- |
| id | uuid | No | \- | PK | Primary identifier |
| user\_id | uuid | No | \- | FK | References users(id) |
| device\_id | varchar(128) | Yes | \- |  | Device identifier |
| platform | varchar(32) | Yes | \- |  | android, ios, web, admin\_web |
| app\_version | varchar(32) | Yes | \- |  | Client version |
| refresh\_token\_hash | text | No | \- |  | Store hashed refresh token only |
| ip\_address | inet | Yes | \- |  | Session originating IP |
| user\_agent | text | Yes | \- |  | Browser/app user agent |
| auth\_strength | varchar(32) | No | PHONE\_OTP |  | Examples: PHONE\_OTP, PASSWORD\_PLUS\_OTP |
| issued\_at | timestamptz | No | now() |  | When session was issued |
| expires\_at | timestamptz | No | \- |  | Refresh token expiry |
| revoked\_at | timestamptz | Yes | \- |  | Set when session revoked |
| last\_seen\_at | timestamptz | Yes | \- |  | Last activity time |
| created\_at | timestamptz | No | now() |  | Creation timestamp |

Recommended values for auth\_strength are `PHONE_OTP`, `PASSWORD_PLUS_OTP`. They represent **how strongly the user was authenticated when the session was created**.

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| idx\_user\_sessions\_user\_id | user\_id | INDEX |  |
| idx\_user\_sessions\_expires\_at | expires\_at | INDEX |  |
| idx\_user\_sessions\_user\_revoked | user\_id, revoked\_at | INDEX |  |

### **Relationship notes**

| Direction | Table / Column | References | Remarks |
| ----- | ----- | ----- | ----- |
| FK Out | user\_id | users(id) | Restrict delete preferred |

## **otp\_attempts**

**Purpose:** Tracks OTP send and verify attempts for login, admin second-factor verification, and future password reset flows.

### **Columns**

| Column | Type | Nullable | Default | Key | Remarks |
| ----- | ----- | :---: | :---: | :---: | ----- |
| id | uuid | No | \- | PK | Primary identifier |
| user\_id | uuid | Yes | \- | FK | Optional direct link to user |
| phone\_e164 | varchar(24) | No | \- |  | OTP target number in canonical format |
| provider | varchar(32) | No | MSG91 |  | OTP provider name |
| provider\_request\_id | varchar(128) | Yes | \- |  | Provider-side request identifier |
| purpose | varchar(32) | No | LOGIN |  | Examples: LOGIN, ADMIN\_2FA, PASSWORD\_RESET |
| status | varchar(32) | No | \- |  | Examples: SENT, VERIFIED, FAILED, EXPIRED |
| send\_attempt\_count | integer | No | 1 |  | Resend counter |
| verify\_attempt\_count | integer | No | 0 |  | Verification attempt counter |
| last\_sent\_at | timestamptz | Yes | \- |  | Last OTP send time |
| verified\_at | timestamptz | Yes | \- |  | When OTP became verified |
| expires\_at | timestamptz | Yes | \- |  | OTP expiry timestamp |
| ip\_address | inet | Yes | \- |  | IP of originating request |
| device\_id | varchar(128) | Yes | \- |  | Optional device identifier |
| created\_at | timestamptz | No | now() |  | Creation timestamp |

### **Indexes / constraints**

| Name | Columns | Type | Remarks |
| ----- | ----- | ----- | ----- |
| idx\_otp\_attempts\_phone\_created | phone\_e164, created\_at desc | INDEX |  |
| idx\_otp\_attempts\_provider\_request\_id | provider\_request\_id | INDEX |  |
| idx\_otp\_attempts\_user\_purpose\_created | user\_id, purpose, created\_at DESC | INDEX |  |