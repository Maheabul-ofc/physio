# Patient Module Migration Report

## 1. Migration Summary
The patient profile and address management logic have been migrated to `internal/modules/patient/`. This module handles onboarding, profile updates, and saved address management for patients.

## 2. Dependency Flow & Interface Usage Report
*   **Decoupling Strategy**:
    *   The `patient` service uses the `PatientRepository` and `AddressRepository` interfaces for data persistence.
    *   **User Module Dependency**: The module operates primarily on `userID` strings. It does not have a direct concrete dependency on the `user` module service, maintaining a clean boundary.
*   **Middleware Integration**: Authenticated `userID` is retrieved from the request context via the standard `AuthMiddleware`.

## 3. Interface Usage Report
| Component | Interface | Responsibility |
| :--- | :--- | :--- |
| `PatientService` | `PatientService` | Business rules for profiles and addresses. |
| `PatientRepository` | `PatientRepository` | CRUD for patient-specific profile data. |
| `AddressRepository` | `AddressRepository` | CRUD for user-saved addresses. |

## 4. API Comparison

| Feature | Old API (`/v1/patient-profile/...`) | New API (`/v1/patient-v2/...`) |
| :--- | :--- | :--- |
| **Response Format** | Raw JSON | Standardized Envelope |
| **Address Handling** | Mixed with profiles | Isolated Repository/Service logic |
| **Logging** | Minimal | Structured Zap Logging |

## 5. Cleanup Strategy
1.  **Phase 1**: Update `router.go` to use `ModularPatientHandler` for existing `/v1/patient-profile` routes.
2.  **Phase 2**: Verify that the matching worker and other consumers are compatible with the new structure.
3.  **Phase 3**: Decommission legacy files:
    *   `internal/handler/patient_handler.go`
    *   `internal/service/patient_service.go`
    *   `internal/repository/patient_repository.go`
    *   `internal/repository/address_repository.go`

## 6. Verification Results
*   `go build ./...`: **SUCCESS**
*   `go test ./...`: **SUCCESS**
