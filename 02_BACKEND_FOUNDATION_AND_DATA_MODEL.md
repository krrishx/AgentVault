# Phase 02 — Go API Foundation and PostgreSQL Data Model

## Mission

Create a small, testable Go control-plane API with PostgreSQL persistence and versioned migrations. No sandbox execution in this phase; establish the reliable metadata and service foundation first.

## Prerequisites

- Phase 01 is PASS or the sandbox-specific blocker is documented and does not prevent API/database-only work.
- Read `00_MASTER_BUILD_PLAN.md` and `docs/implementation-status.md`.

## Implementation requirements

1. Inspect the current code before editing. Use idiomatic Go, clear package boundaries, dependency injection where it helps testing, and a minimal dependency set. Avoid elaborate abstractions for hypothetical scale.
2. Put backend code in `backend/`; use `backend/cmd/` for the app entry point, `backend/internal/` for domain/service/repository/API logic and `backend/migrations/` for ordered SQL migrations (adapt to an existing equivalent if present).
3. Establish configuration through environment variables with safe validation and non-secret defaults for local development. Fail startup for invalid required configuration; never print secrets.
4. Add PostgreSQL connection management, migrations, transaction boundaries where needed, readiness checks, and a clear migration command. Do not auto-run destructive schema resets on startup.
5. Implement `/api/v1/health/live` and `/api/v1/health/ready` (or document the exact route naming). Liveness only indicates the process is alive; readiness must reflect required dependencies such as PostgreSQL. Do not return healthy when the database is unavailable.
6. Add structured JSON logging with a request/correlation ID. Redact authorization headers and configured secret patterns. Do not include full request payloads or untrusted task output in generic request logs.
7. Add initial migrations for the core entities in the PRD: `Tenant`, `Task`, `Sandbox`, `PolicyVersion`, `AuditEvent`, `BenchmarkRun`, and `ArtifactRef`. Add `User`/membership data only to support authenticated actor/tenant context. Use UUID/opaque IDs, timestamps in a consistent UTC representation, foreign keys, indexes, bounded field types, and explicit constraints.
8. Model task lifecycle history separately from the current task status where practical (for example, a `TaskEvent`/state-transition table). Audit events should be append-only through application behavior; do not expose mutation endpoints for them.
9. Keep raw artifact bytes separate from metadata. `ArtifactRef` should include object key/reference, checksum, media type, size, creation time and expiry; never store signed URLs or credentials as permanent metadata.
10. Add repository/service tests and migration tests against a test database or disposable container if available. Provide a reliable local Postgres startup path (Docker Compose if consistent with the repository).
11. Update README and `docs/implementation-status.md` with prerequisites, commands, known limitations and tested outcomes.

## Data design constraints

- Tenant identity must come from authenticated server context, not a client-supplied `tenant_id`.
- State/policy/audit timestamps and correlation IDs must be queryable.
- Published policy versions are immutable; changing rules creates a new version.
- Configure retention values via documented policy/configuration. PRD demo defaults are proposals: task metadata 30 days, raw stdout/stderr 24 hours, artifacts 24 hours–7 days, security reports 90 days. Do not silently hardcode these as legal requirements.
- Treat migration rollback carefully; never silently discard persisted metadata.

## Out of scope

No Agent Sandbox integration, frontend, full security suite, Prometheus dashboard or EKS deployment in this phase. Health endpoints and a minimal developer-auth/test seam are acceptable; do not build a fake task execution endpoint.

## Acceptance criteria

- [ ] API compiles and starts using documented configuration.
- [ ] PostgreSQL migrations apply cleanly to an empty database and a second run is safe/idempotent according to the migration tool.
- [ ] Database-down readiness fails truthfully; liveness remains separate.
- [ ] Structured logs have correlation IDs and do not leak configured secrets.
- [ ] Core metadata tables/constraints/indexes exist and are documented.
- [ ] Tests cover configuration validation, repositories/domain constraints and migration behavior where feasible.
- [ ] Formatting, lint/build and tests are run; skipped checks are called out.
- [ ] `docs/implementation-status.md` accurately records results.

## Phase gate

Mark PASS only when API build, migrations and relevant tests actually pass. Do not continue to Phase 03 in this run unless explicitly asked.
