# Final Migration Audit & Decommission Plan

## 1. Final Architecture Audit
The modular monolith architecture is now stable and fully integrated. The system follows a clear `internal/modules/` structure with interface-based boundaries.

### Current State
*   **Modules**: 10 distinct domain modules implemented.
*   **Routing**: All modular routes are active under `-v2` namespaces. Legacy routes are isolated but maintained for backward compatibility.
*   **Worker**: The modular `MatchingWorker` is now the primary engine for assignment.
*   **Transactions**: Transactional integrity is maintained during matching and treatment creation.

## 2. Legacy Decommission Plan
The following components are marked as **Cleanup Candidates**. They should be removed after 1 week of successful production monitoring of the `-v2` endpoints.

### Components for Removal
*   **Handlers**: `internal/handler/*.go` (excluding `health_handler.go`)
*   **Services**: `internal/service/*.go`
*   **Repositories**: `internal/repository/*.go`
*   **Models**: `internal/domain/*.go` (Note: `MatchingService` still references some for now)
*   **Workers**: `internal/worker/matching_worker.go`

## 3. Worker Transition Report
*   **Status**: **COMPLETE**
*   **Action Taken**: Legacy `MatchingWorker` start logic was commented out in `main.go`.
*   **Modular Engine**: `modularMatchingWorker` is polling every 10 seconds.
*   **Safety**: No duplicate assignment risks as only one worker instance is active.

## 4. Route Deprecation Report
| Old Route | V2 Equivalent | Status |
| :--- | :--- | :--- |
| `/v1/auth/*` | `/v1/auth-v2/*` | Deprecated (Legacy) |
| `/v1/patient/*` | `/v1/patient-v2/*` | Deprecated (Legacy) |
| `/v1/therapist/*` | `/v1/therapist-v2/*` | Deprecated (Legacy) |
| `/v1/booking/*` | `/v1/booking-v2/*` | Deprecated (Legacy) |
| `/v1/treatment-plans/*` | `/v1/treatment-v2/*` | Deprecated (Legacy) |
| `/v1/session/*` | `/v1/session-v2/*` | Deprecated (Legacy) |

## 5. Technical Debt Summary
*   **Matching Service Dependencies**: `MatchingService` currently imports legacy repositories to use their `Create` methods inside a transaction.
    *   *Recommendation*: Update modular repositories to support `pgx.Tx` injection to allow fully decoupled transactions.
*   **Shared Identity**: The `/me` endpoint still relies on legacy user handlers for non-v2 traffic.

## 6. Production Readiness Checklist
- [x] Graceful shutdown implemented in `main.go`.
- [x] Structured logging (Zap) active across all modules.
- [x] Multi-stage Dockerfile provided for optimized images.
- [x] Makefile provided for standardized build/test/run commands.
- [x] No circular dependencies detected in module boundaries.
- [ ] CI/CD pipeline integration (use `make test` and `make vet`).
- [ ] Observability: Add Prometheus metrics (e.g., matching latency, treatment completion rate).
- [ ] Config Hardening: Use AWS Secrets Manager or HashiCorp Vault for database credentials in production.
