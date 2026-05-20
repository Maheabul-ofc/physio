# Booking Module Migration Report

## 1. Migration Summary
The booking request lifecycle and orchestration logic have been migrated to `internal/modules/booking/`. This module serves as the transactional center for creating treatment requests, tracking their status (PENDING -> MATCHED), and managing assignment references.

## 2. Lifecycle State Transition Report
| Current Status | Target Status | Trigger |
| :--- | :--- | :--- |
| `PENDING` | `MATCHED` | Matching worker assigns a therapist. |
| `PENDING` | `CANCELLED` | Patient cancels the request. |
| `PENDING` | `EXPIRED` | System timeout (no match found). |

## 3. Dependency Flow Report
*   **Decoupling Strategy**:
    *   **Patient Module**: The `booking` service uses the `AddressRepository` interface from the `patient` module to validate and save addresses.
    *   **Therapist Module**: Interacts with therapist data primarily via the matching worker (which operates outside the core booking service for now).
    *   **Atomic Transactions**: The service layer orchestrates DB transactions to ensure that inline address creation and booking insertion happen atomically.

## 4. API Comparison

| Feature | Old API (`/api/patient/treatments/book`) | New API (`/v1/booking-v2/book`) |
| :--- | :--- | :--- |
| **Response Format** | Raw JSON | Standardized Envelope |
| **Address Handling** | Atomic within Service | Atomic within Service (Modular Repo) |
| **Logging** | Minimal | Structured Zap Logging for lifecycle events |

## 5. Cleanup Strategy
1.  **Phase 1**: Update `router.go` to use `ModularBookingHandler` for existing patient booking routes.
2.  **Phase 2**: Coordinate with the `matching-worker` to ensure it uses the new `booking` repository/model for status updates.
3.  **Phase 3**: Decommission legacy files:
    *   `internal/handler/booking_handler.go`
    *   `internal/service/booking_service.go`
    *   `internal/repository/booking_repository*`

## 6. Verification Results
*   `go build ./...`: **SUCCESS**
*   `go test ./...`: **SUCCESS**
