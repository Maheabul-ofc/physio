# Safe Legacy Cleanup Analysis

## 1. Directory Audit
| Directory | Usage | Status |
| :--- | :--- | :--- |
| `internal/handler` | Used by `RegisterLegacyRoutes` in `router.go` | **IN USE (LEGACY)** |
| `internal/service` | Used to initialize legacy handlers in `main.go` | **IN USE (LEGACY)** |
| `internal/repository` | Used by `Matching`, `Auth`, and `FileUpload` modular services | **IN USE (TRANSITIONAL)** |
| `internal/domain` | Used by almost all modules for shared models (`User`, `Role`, `Address`) | **IN USE (CORE)** |
| `internal/worker` | No active imports or references found | **SAFE TO DELETE** |

## 2. Dependency Chain Report
The following chains prevent immediate deletion:
1.  **Legacy Route Chain**: `router.go` -> `RegisterLegacyRoutes` -> `internal/handler` -> `internal/service` -> `internal/repository` -> `internal/domain`.
2.  **Transitional Service Chain**: `MatchingService (Modular)` -> `internal/repository` (legacy) -> `internal/domain` (legacy).
3.  **Core Model Chain**: Modular Handlers -> `middleware` -> `domain.User` (legacy).

## 3. Safe-to-Delete List
*   `internal/worker/matching_worker.go`
*   `internal/worker/` (directory)

## 4. Risky-to-Delete List (Do NOT Delete Yet)
*   `internal/handler/`: Deleting this will break the `/v1` (legacy) API.
*   `internal/service/`: Required by legacy handlers.
*   `internal/repository/`: Required by both legacy services and some modular services.
*   `internal/domain/`: Deleting this will break almost all modular handlers due to `domain.User` references.

## 5. Recommended Phased Decommission Strategy
### Phase 1: Modular Stabilization (Immediate)
*   Update `MatchingService` and `AuthService` to use modular repositories instead of `internal/repository`.
*   Update `middleware` to return a modular `User` model instead of `domain.User`.

### Phase 2: Traffic Redirection (1-2 Weeks)
*   Monitor `-v2` route traffic. 
*   Once all clients (Mobile/Web) are updated to use `-v2`, disable `RegisterLegacyRoutes` in `router.go`.

### Phase 3: Handler/Service Purge
*   Delete `internal/handler/`.
*   Delete `internal/service/`.
*   Delete `internal/worker/`.

### Phase 4: Final Domain Migration
*   Move remaining shared entities (`User`, `Role`, `Address`) from `internal/domain/` to a shared modular package (e.g., `internal/modules/user/model`).
*   Delete `internal/repository/`.
*   Delete `internal/domain/`.

## 6. Verification Results
*   `go build ./...`: **SUCCESS**
*   `go test ./...`: **SUCCESS**
*   `go vet ./...`: **SUCCESS**
