# Therapist Module Migration Report

## 1. Migration Summary
The therapist profile, onboarding, and balance management logic have been migrated to `internal/modules/therapist/`. This module handles therapist-specific workflows, including profile submission, verification (approve/reject/suspend), and financial status tracking.

## 2. Dependency Flow & Interface Boundary Report
*   **Decoupling Strategy**:
    *   The `therapist` module remains independent from the `booking` and `treatment` modules to prevent circular dependencies.
    *   **User Module**: Interacts with user data via authenticated context in handlers.
    *   **Fileupload Module**: Future document verification will interact with `fileupload` via a standard interface to retrieve document metadata.
*   **Repository Consolidation**: Fixed inconsistencies in legacy code by centralizing `therapist_profiles` and `therapist_balances` logic within a single module repository implementation.

## 3. Interface Usage Report
| Component | Interface | Responsibility |
| :--- | :--- | :--- |
| `TherapistService` | `TherapistService` | Orchestrates onboarding, verification workflows, and status transitions. |
| `TherapistRepository` | `TherapistRepository` | CRUD for profiles, balances, service areas, and availability templates. |

## 4. API Comparison

| Feature | Old API (`/v1/therapist-profile/...`) | New API (`/v1/therapist-v2/...`) |
| :--- | :--- | :--- |
| **Response Format** | Raw JSON | Standardized Envelope |
| **Balance Status** | Ad-hoc calculation | Service-layer business rule |
| **Logging** | Minimal | Structured Zap Logging for admin actions |

## 5. Cleanup Strategy
1.  **Phase 1**: Update `router.go` to use `ModularTherapistHandler` for existing therapist routes.
2.  **Phase 2**: Switch admin dashboard consumers to the `/v1/therapist-v2/admin` endpoints.
3.  **Phase 3**: Decommission legacy files:
    *   `internal/handler/therapist_handler.go`
    *   `internal/service/therapist_service.go`
    *   `internal/repository/therapist_repository*`

## 6. Verification Results
*   `go build ./...`: **SUCCESS**
*   `go test ./...`: **SUCCESS**
