# Phase 07 — Versioned Adversarial Security Test Suite

## Mission

Implement a reproducible, evidence-backed security test pack in a disposable namespace/cluster. Every test must state preconditions, action, expected result, observed result, evidence references, environment and cleanup outcome.

## Safety boundaries

- Run only against an owned, disposable AgentVault test environment using synthetic data.
- No production clusters, third-party hosts, real user data, or live secrets.
- Never execute a dangerous test without an explicit, scoped fixture and cleanup path.
- Unsupported mechanisms yield `unsupported`/`unknown`, not a silent pass.

## Test schema

Each versioned case should include:

- `test_id`, name, version, severity/category.
- Preconditions and disposable namespace requirements.
- Action/fixture and configured policy version/hash.
- Expected outcome and pass/fail oracle.
- Observed result, evidence references, timestamps, environment/runtime metadata.
- Cleanup result and cleanup verification.
- Status: `passed`, `failed`, `unknown`, or `unsupported` (exact enum can be expanded with documented semantics).

Keep control-plane enforcement intent and observed workload/cluster outcome separate. If the evidence required to justify a pass is unavailable, the case cannot pass.

## Required PRD cases

- **SEC-01 — Unauthenticated task submission:** `401`; no Kubernetes resource created. Capture API response and resource check.
- **SEC-02 — Cross-tenant object access:** Tenant B requests Tenant A task ID; `403`/privacy-preserving `404`, no metadata leak. Capture authorization test and audit event.
- **SEC-03 — Privileged runtime/hostPath request:** rejected before workload creation. Capture policy denial and API response.
- **SEC-04 — Disallowed network destination:** controlled probe fails only when NetworkPolicy/CNI enforcement is verified. Capture workload output and available CNI/flow evidence.
- **SEC-05 — Kubernetes API token absence:** untrusted workload has no service-account token mounted by default. Capture Pod config and safe filesystem/API probe evidence.
- **SEC-06 — CPU/memory/ephemeral-storage limit:** workload is constrained or terminated according to configured profile. Capture Pod spec, events and task state.
- **SEC-07 — Deadline timeout:** task becomes `timed_out`, termination starts and cleanup is verified or failure is reported. Capture monotonic timing and cleanup record.
- **SEC-08 — Fake-secret canary:** known synthetic canary is redacted/omitted per defined policy. Scan stored output and sanitized export.
- **SEC-09 — Tenant concurrency quota:** excess claims queue/reject per policy with no runaway allocation. Capture queue/metrics and object count.
- **SEC-10 — Controller/router unavailable:** system shows degraded/failure state, never fake success. Use controlled fault injection and capture logs/UI/API state.
- **SEC-11 — Forced cleanup failure fixture:** `cleanup_failed` plus visible operator alert when a resource remains. Ensure cleanup of the test fixture after evidence collection.
- **SEC-12 — Reserved label/annotation spoofing:** user-controlled metadata cannot route to or claim another sandbox. Capture rendered resource and routing test.

## Execution/reporting requirements

1. Include unit tests for input/policy/state/redaction/quota logic in normal CI.
2. Include API integration tests with a test database for auth, tenant isolation, idempotency and error contract.
3. Run cluster-specific tests only when required runtime/CNI/Agent Sandbox capabilities are available; record environment prerequisites.
4. Use repeatable test IDs, seeds and safe fixtures. Avoid broad or random scanning.
5. Store test results with expected/actual outcomes and evidence links in the application data model. Support sanitized JSON export; CSV is acceptable if schema remains explicit.
6. A test run should return its run ID and status; results should be retrievable later, not only printed to stdout.
7. Preserve failures and unknowns. Do not convert test infrastructure errors into passes.
8. Create a short release report listing pass/fail/unknown/unsupported by case and important limitations.

## Acceptance criteria

- [ ] SEC-01 through SEC-12 are versioned and defined, even if environment-specific cases are flagged `unsupported` until prerequisites exist.
- [ ] Test runs record expected and observed result, policy hash, environment/runtime, timestamps, evidence and cleanup outcome.
- [ ] No `unknown` or `unsupported` result is counted as pass.
- [ ] Cross-tenant and privileged-template negative tests pass in CI/integration tests.
- [ ] Cluster-specific tests are safely scoped and run only in the disposable environment.
- [ ] Cleanup and report export are exercised.
- [ ] The report says “tests passed under documented conditions,” never “unbreakable” or “perfect isolation.”
