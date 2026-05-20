# Support Module Migration Report

## 1. Migration Summary
The support and grievance domain has been successfully migrated to `internal/modules/support/`. This module handles therapist grievances, support ticket lifecycle management, and administrative resolutions.

## 2. Workflow Lifecycle Report
*   **Grievance Submission**: Therapists can submit grievances with category, subject, and description.
*   **Status Tracking**: Supported statuses are `OPEN`, `IN_PROGRESS`, `RESOLVED`, and `CLOSED`.
*   **Admin Resolution**: Admins can update grievance status and append resolution notes.

## 3. Dependency Flow Report
*   **Decoupling Strategy**:
    *   **User Module**: Uses `UserRepository` to identify the therapist and manage authorization.
    *   **Authorization**: Leverages standard middleware and role checks (`domain.RoleTherapist`, `domain.RoleAdmin`).
*   **Isolation**: The module operates independently of booking or clinical modules, serving as a horizontal support layer.

## 4. Cleanup Strategy
1.  **Phase 1**: Update `router.go` to redirect all grievance traffic to `/v1/support-v2`.
2.  **Phase 2**: Decommission legacy files:
    *   `internal/handler/grievance_handler.go`
    *   `internal/service/grievance_service.go`
    *   `internal/repository/grievance_repository*`
    *   `internal/domain/grievance.go`

## 5. Verification Results
*   `go build ./...`: **SUCCESS**
*   `go test ./...`: **SUCCESS**
