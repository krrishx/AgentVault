# Phase 03 — Task API, Auth Context, Policy Admission and State Machine

## Mission

Implement the versioned task API and the control-plane rules that must run before any workload is created: authentication/actor context, tenant-scoped authorization, schema validation, approved profiles, quotas, idempotency and state transitions.

## Prerequisites

- Phase 02 is PASS.
- Read the master plan and implementation-status document.

## API contract

Implement and document these proposed v1 routes, matching the PRD where possible:

- `POST /api/v1/tasks` — submit a task; success returns `202 Accepted`, task ID, current state and status URL.
- `GET /api/v1/tasks` — list tasks visible to current actor/tenant with bounded pagination.
- `GET /api/v1/tasks/{id}` — task detail with object-level authorization.
- `POST /api/v1/tasks/{id}/terminate` — idempotent termination request; this phase may store the request/state only until Phase 04 wires it to Kubernetes.
- `GET /api/v1/sandboxes` — sanitized summaries (empty is valid before Phase 04).
- `GET /api/v1/security/events` — tenant/role-filtered event feed.

Keep endpoint shapes in OpenAPI. Do not expose raw Kubernetes manifests, internal credentials or unrestricted Kubernetes operations.

## Auth and tenancy

1. Implement a real server-side authentication seam suitable for local use. A lightweight session-based local implementation with environment-seeded users is acceptable for the MVP; clearly document that setup and limitations. Never ship a fixed production password or bypass auth in normal mode.
2. Derive actor and tenant/membership from trusted server-side auth context. Ignore/reject client-supplied tenant ownership claims.
3. Enforce object-level ownership/role checks on every task, sandbox, artifact, event and report route. A randomized ID is never authorization.
4. Use explicit roles corresponding to the PRD: submitter, operator, security reviewer, admin. Minimize permissions; reviewers are read-only by default. Do not create a UI route that exposes secret values.
5. Add rate/concurrency controls and bounded pagination. Per-tenant task limits must be server-enforced.

## Task contract and policy admission

- Accept an allow-listed `runtime_profile` (initially a single safe profile such as `python-basic-v1`), a bounded `payload` or named fixture, bounded `timeout_seconds`, an approved `resource_profile`, and optional bounded `idempotency_key`.
- Server-side maximum timeout always wins; clients cannot raise it.
- Use a small set of named, server-owned profiles that map to fixed templates/resources. Reject unsupported commands, images, privileged flags, host mounts, raw PodSpecs and user-controlled reserved metadata.
- Apply request schema validation, payload byte limits, rate limits, quota checks, tenant context and the current policy version before creating a workload.
- Repeated idempotency keys must behave consistently within a documented scope. Do not execute a task twice because a request was retried.

## State machine

Represent the PRD's states explicitly: `queued`, `provisioning`, `ready`, `running`, `succeeded`, `failed`, `timed_out`, `blocked`, `cleanup_pending`, `cleaned`, `cleanup_failed`. Add a separate request-rejected outcome where needed; do not force pre-creation validation errors into a misleading task state.

- Validate every transition in domain logic; reject illegal transitions.
- Record state transition time, reason, correlation ID and available evidence reference.
- `ready` requires observed sandbox endpoint/runtime readiness, not just a created object.
- `succeeded` requires a successful exit status and completion time.
- `timed_out` requires a deadline outcome and termination attempt record.
- `cleaned` requires observed absence/terminal cleanup evidence.
- `cleanup_failed` means bounded cleanup attempts were exhausted or unresolved resources remain; it must be visible and actionable.
- A policy denial must persist a security/audit event with policy version and safe reason. Do not claim a workload was blocked by the cluster unless evidence supports that statement.

## Stable error contract

Implement stable machine codes and human-safe messages for at least:

- `400 INVALID_TASK_SPEC`
- `401 AUTH_REQUIRED`
- `403 TENANT_ACCESS_DENIED` (or a privacy-preserving 404 policy, used consistently)
- `409 IDEMPOTENCY_CONFLICT` / `STATE_CONFLICT`
- `413 PAYLOAD_TOO_LARGE`
- `422 POLICY_DENIED`
- `429 TENANT_QUOTA_EXCEEDED`
- `500 CONTROL_PLANE_ERROR` / `503 SANDBOX_UNAVAILABLE`

Never send stack traces, secret values, raw Kubernetes internals or another tenant's object metadata to clients.

## Testing requirements

- Unit tests for state transitions, policy admission, quota logic, input bounds and idempotency.
- API tests for unauthenticated access, tenant isolation and stable error responses.
- Negative tests must demonstrate no Kubernetes resources are created on rejected requests (use a mocked adapter until Phase 04, then add cluster integration).
- Test that tenant B cannot read tenant A task details using a valid but unauthorized task ID.

## Out of scope

Do not create a complete frontend or connect real task execution in this phase. The Kubernetes adapter can be an interface with a test fake, but production/local mode must not claim that a task ran when it did not.

## Acceptance criteria

- [ ] OpenAPI contract is checked into the repo and matches implemented routes.
- [ ] Actor and tenant derive from trusted auth context.
- [ ] Task schema, timeout, payload size, runtime/resource profiles, rate and concurrency limits are enforced server-side.
- [ ] State machine prevents invalid transitions.
- [ ] Idempotency is tested.
- [ ] Cross-tenant authorization tests pass for task objects and relevant feeds.
- [ ] Denials and privileged actions create auditable records without leaking secrets.
- [ ] Unit/API tests, format and build checks have been run and honestly reported.
