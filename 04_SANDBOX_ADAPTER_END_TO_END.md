# Phase 04 — Agent Sandbox Adapter and End-to-End Vertical Slice

## Mission

Connect the Go control plane to the pinned Kubernetes SIGs Agent Sandbox integration path and complete the first real vertical slice: submit one approved fixture → sandbox becomes ready → fixture executes → evidence is stored → cleanup is verified → API reports the actual result.

## Prerequisites

- Phase 01's pinned upstream version/cluster proof is PASS or its blockers are explicitly resolved.
- Phase 02 and Phase 03 are PASS.
- Only use a disposable, owned cluster and synthetic fixtures.

## Required architecture

1. Implement a narrow Go interface for sandbox lifecycle operations (claim/create, readiness observation, execute/read result, terminate, verify absence). Keep upstream API/version-specific code in an adapter package so it is not scattered through domain logic.
2. Use Agent Sandbox's official CRDs/controllers/SDK-supported paths. Do not recreate the lifecycle controller or invent CRD fields. Inspect the installed API schema and pin client/manifests to the documented version.
3. Use a fixed server-owned runtime profile and pre-approved image/template. The API must never accept an arbitrary PodSpec, image, hostPath, privileged option, or service-account choice from the caller.
4. Before enabling execution, set restrictive workload defaults: non-root where supported, drop unnecessary capabilities, disallow privileged mode and hostPath, apply supported seccomp/Pod Security settings, disable service-account token automount by default, set CPU/memory/ephemeral-storage requests and limits, and enforce a server-side timeout/output cap.
5. Use a namespace explicitly configured by the server; reject unknown/unapproved namespaces. The app's Kubernetes identity must be scoped to the minimum resources/verbs/namespaces needed. Never use cluster-admin as the app's normal runtime identity.
6. Implement a bounded reconciliation/polling strategy with timeouts, context cancellation and bounded retry/backoff. Avoid infinite loops or unbounded goroutines. Handle controller/API unavailable, sandbox never ready, execution failure, timeout and cleanup failure as distinct states.
7. For the first slice, use a deterministic safe fixture such as a bounded hello-world or unit-test fixture. Do not yet enable arbitrary free-form user scripts.
8. Capture actual sandbox reference, namespace, runtime class, timestamps, exit code, bounded stdout/stderr, truncation indicators, reason and cleanup verification in PostgreSQL. Redact configured secret patterns before persistence and output.
9. Termination should be idempotent. Record termination intent, request cleanup, then check for remaining resources. Transition to `cleaned` only after confirming the required resources are absent or the upstream terminal condition is verified. Otherwise retry a bounded number of times, then set `cleanup_failed` and create an operator-visible event.
10. The API must return live task state and safe evidence references; no fabricated status/output. Add an integration/smoke script and document the observed object path for the pinned Agent Sandbox version.

## Runtime and network truth

- Start with the supported restricted baseline runtime.
- Add gVisor only after confirming the node/runtime is installed and a backing workload actually uses the expected `RuntimeClass`. Store the observed runtime class and clearly distinguish baseline vs gVisor measurements.
- Do not claim default-deny network behavior until a CNI that enforces Kubernetes NetworkPolicy is present and a disposable probe verifies it. If not available, mark network enforcement as `unsupported`/`unknown` and document the local limitation. Do not proceed as if the security requirement passed.

## Failure scenarios that must be handled

- Agent Sandbox controller/API unavailable.
- Sandbox claim/create rejected.
- Sandbox never becomes ready before deadline.
- Execution exits non-zero.
- Task exceeds deadline.
- Output exceeds byte limit.
- User requests termination while task is provisioning/running.
- Cleanup leaves a resource behind.
- Duplicate POST with the same idempotency key.

## Acceptance criteria

- [ ] One real approved fixture completes via the pinned Agent Sandbox integration.
- [ ] Lifecycle status is based on observed upstream/cluster state.
- [ ] Exit code, timestamps, bounded/redacted output and resource references persist across API restarts.
- [ ] Timeout and non-zero exit are distinguishable.
- [ ] Termination is idempotent and cleanup is independently verified.
- [ ] Cleanup failures remain visible as `cleanup_failed`; no false cleaned success.
- [ ] Workload template has the mandatory restricted settings and resource bounds.
- [ ] No browser-visible credentials or arbitrary Kubernetes operations exist.
- [ ] Integration test results and exact environment/runtime versions are documented.

## Phase gate

This is the project's core proof. Do not start UI polishing until this phase's real end-to-end path is verified, or the precise environment blocker is transparently recorded.
