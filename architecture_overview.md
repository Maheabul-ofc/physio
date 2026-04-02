# Physio Backend - Project Overview

Based on an analysis of the codebase at `d:\physio-backend`, here is a comprehensive breakdown of the project, its architecture, and its primary functionality. 

## 1. What is this project?
This project is a **backend service for an on-demand Physiotherapy platform**. It facilitates matching patients who need physical therapy with available physiotherapists. It handles user authentication, appointment bookings, automated therapist matching, session tracking (via OTP verification), and treatment plan management.

## 2. Technology Stack
- **Language:** Go (Golang 1.25.0)
- **Web Framework:** Gin (`github.com/gin-gonic/gin` v1.11.0) - Used for high-performance HTTP routing and request handling.
- **Database:** PostgreSQL (`github.com/jackc/pgx/v5`) - Used as the primary relational database.
- **Authentication/Third-Party:** Firebase (`firebase.google.com/go`) - Used for user authentication (and potentially push notifications).

## 3. System Architecture
The project strictly follows a **layered, clean architecture** (often associated with Domain-Driven Design), cleanly separating concerns into distinct directories under `internal/`:

*   **[cmd/server/main.go](file:///d:/physio-backend/cmd/server/main.go)**: The entry point of the application. It loads configurations, initializes the database and Firebase, sets up dependency injection (wiring repositories to services, and services to handlers), starts the background workers, and gracefully starts/stops the HTTP server.
*   **`internal/domain/`**: The heart of the application. Contains the core data models (e.g., `User`, `BookingRequest`, `TreatmentPlan`, `Session`).
*   **`internal/infrastructure/`**: Handles connections to external systems (PostgreSQL connection pooling, Firebase initialization).
*   **`internal/repository/`**: The Data Access layer. It contains the logic to read and write domain models to and from the PostgreSQL database.
*   **`internal/service/`**: Contains the core business logic. It takes data from the repositories, applies business rules, and passes it back or off to the handlers.
*   **`internal/handler/`**: The Transport layer. It receives HTTP requests from Gin, parses the inputs, calls the appropriate service, and formats the HTTP response (JSON).
*   **`internal/router/`**: Configures the API endpoints and maps them to the corresponding handlers.
*   **`internal/worker/`**: Houses background processes that run asynchronously outside the standard request/response cycle.
*   **`internal/middleware/`**: Handles cross-cutting HTTP concerns (like verifying Firebase Authentication tokens before letting a user access a route).

## 4. Core Business Workflows & Entities

### Authentication & Users (`domain.User`)
Users log in or register using Firebase Auth. The system links a `FirebaseUID` to a local database profile. Users have roles: **PATIENT**, **THERAPIST**, or **ADMIN**.

### Booking Requests (`domain.BookingRequest`)
When a patient needs therapy, they don't directly book a therapist. Instead, they submit a **Booking Request**. 
*   **Inputs:** Patients provide their delivery address, required therapy type, preferred date/time slot, and preferences (like whether they are open to a male/female therapist).

### Automated Matching (`internal/worker/MatchingWorker`)
The application features an automated matching engine running in the background. Every 10 seconds, the `MatchingWorker` looks for pending booking requests and automatically pairs the patient with an available, suitable therapist. 

### Treatment Plans (`domain.TreatmentPlan`)
Once a match is made, a **Treatment Plan** is generated. This serves as the overarching container for the patient's therapy. It tracks:
*   The assigned therapist and the patient.
*   The total number of sessions approved.
*   The frequency interval (e.g., daily, weekly, biweekly).
*   Plan status (`ACTIVE`, `PAUSED`, `COMPLETED`, `CANCELLED`).

### Sessions & OTP Verification (`domain.Session`)
A Treatment Plan consists of multiple **Sessions** (appointments).
*   **Security & Verification:** To ensure therapists actually attend the sessions and bill properly, the system uses an **OTP (One Time Password) mechanism**. 
*   When a session starts, a `StartOTP` must be verified. When it ends, an `EndOTP` is verified. Timestamps (`StartedAt`, `CompletedAt`) are securely recorded upon OTP validation, preventing fraud.

### Extensions (`domain.ExtensionRequest`)
If a patient needs more therapy after exhausting their plan, an **Extension Request** is generated. 
*   It specifies how many extra sessions are needed and at what frequency.
*   It can be initiated by the patient or recommended by the therapist, going through an approval pipeline.

## Summary
In short, **Physio-Backend** is a well-structured, modern Go application built to orchestrate a gig-economy style physiotherapy service. It elegantly handles the lifecycle of a patient's care from the initial request, through an automated background matching process, into secure session tracking via OTPs, and long-term treatment plan management.
