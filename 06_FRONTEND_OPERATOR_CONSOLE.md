# Phase 06 — Next.js Operator Console Wired to Real API Data

## Mission

Build the polished AgentVault console only after the backend vertical slice and security/evidence model exist. The UI must help developers/operators inspect real task lifecycle, policy decisions and evidence without implying security guarantees the system has not proved.

## Prerequisites

- Phases 02–05 are PASS or blockers are documented and relevant API contracts are stable.
- Read the dashboard specification in the PRD (page 5) and the dark navy original AgentVault mockup. Use it as design direction, not as a source of live values.

## Visual direction

- Dark navy operations console with restrained cyan/violet accents.
- Dense but scannable tables; clear typography and spacing; persistent environment/cluster badge.
- Every status uses text/label plus visual styling; color alone cannot convey meaning.
- Avoid celebratory “security guaranteed” messaging. Prefer factual labels such as `verified`, `failed`, `unknown`, `unsupported`, `cleanup pending`.
- Build a coherent responsive layout and keyboard-accessible interactions; do not copy E2B branding.

## Screens

### 1. Overview
- Task volume and counts by actual terminal/non-terminal state.
- Active sandboxes and recent security events.
- Latency/metrics cards only when backed by actual instrumentation; otherwise show `not available` until Phase 08.
- Time-range filter and drill-through into task/event details.

### 2. Sandboxes
- ID/name, tenant (only for authorized roles), runtime class, state, age, CPU/memory if actual metrics are available, expiry/cleanup state.
- Inspect resource/lifecycle timeline and request termination with confirmation and progress.

### 3. Task detail
- Task ID, profile/version, policy version, timestamps, exit code/reason, state-transition timeline, bounded stdout/stderr with truncation/redaction indicators, sandbox metadata and artifact references.
- Separate policy rejection, provisioning failure, execution failure, timeout and cleanup failure.
- Retry only where the backend says the operation is safe/idempotent; never add blind retry execution.

### 4. Security Center
- Event timeline with source, timestamp, actor/tenant where authorized, decision, rule/policy version, observed result, evidence quality and test-run link.
- Filters and sanitized report export when the API supports it.
- An unknown/unsupported enforcement result must not be displayed as a pass.

### 5. Policies
- List immutable published versions and drafts; display rule hash and who/when published.
- Draft/validate/publish flow must be permission-protected and confirmation-based. Published policy edits create a new version.
- Do not provide arbitrary YAML/PodSpec editing.

### 6. Audit Logs
- Search/time filters and sanitized export; show actor, action, tenant, object, timestamp, outcome and correlation ID.
- No secret values, tokens or raw signed URLs.

Benchmark Lab may appear as a clearly disabled/empty/coming-later navigation item until Phase 08; do not invent data to fill it.

## API integration and states

1. Use a typed API client and shared response/error types generated from or aligned to OpenAPI.
2. Configure the API base URL via environment variables; do not expose backend secrets in `NEXT_PUBLIC_*` variables.
3. Implement loading, empty, stale/cached, unauthorized, partial dependency failure, unavailable API and retry states for every major screen.
4. Poll task status at a bounded interval for the MVP. Add SSE/WebSocket only when justified and connection limits are designed.
5. Clearly label the current environment (`local`, `staging`, `demo`) and data provenance (`live`, `cached`, or `demo fixture`). Demo mode must be a deliberate explicit setting.
6. Enforce permission boundaries in the backend; frontend role-based hiding is only a usability layer, not authorization.
7. Confirm high-impact actions such as terminate/publish/run test, show progress, prevent accidental double submission and display the final backend outcome.
8. Sanitize/escape task output before rendering; avoid dangerous HTML rendering.
9. Add accessible focus states, semantic headings, table labels and keyboard navigation for primary flows.

## Out of scope

No fake live telemetry, no direct Kubernetes API access from the browser, no shell/`kubectl` console, no credentials display, and no automatic production remediation.

## Acceptance criteria

- [ ] Overview, Sandboxes, Task Detail, Security Center and Audit Logs are implemented and API-backed.
- [ ] A real task's state and evidence in the UI reconcile to API/database/cluster observations.
- [ ] Loading, empty, stale, unauthorized, API-failure and partial-failure states are designed.
- [ ] Environment/data provenance is always visible.
- [ ] Dangerous actions require confirmation and show actual result/progress.
- [ ] No fake operational values appear in live mode.
- [ ] UI builds, type-checks and tests pass; keyboard and contrast checks are documented.
