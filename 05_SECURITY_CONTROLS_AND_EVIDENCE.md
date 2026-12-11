# Phase 05 — Security Controls, Policy Versions, Audit and Artifacts

## Mission

Turn the threat model into explicit configuration, observed controls and exportable evidence. The goal is not to promise an unbreakable sandbox; it is to show what was configured, what was tested, and what remains unsupported.

## Prerequisites

- Phase 04 is PASS for the initial approved fixture.
- All validation runs use a disposable namespace/cluster with synthetic data.

## Controls to implement or verify

### Identity and tenancy
- Enforce actor/tenant context and object-level authorization for tasks, sandboxes, events and artifacts.
- Add automated negative tests for cross-tenant access.
- Do not trust client-supplied tenant IDs, task ownership, system-reserved labels or annotations.

### Workload restrictions
- Keep workload templates server-owned and immutable by version.
- Use non-root where possible, drop unnecessary Linux capabilities, disallow privileged mode and hostPath, apply supported seccomp/Restricted-compatible settings, and prevent user control of service accounts or runtime classes.
- Disable service-account token automount by default. Verify configuration and test from a disposable workload where safe.
- Enforce CPU/memory/ephemeral-storage requests and limits, payload/output caps, deadlines and tenant concurrency.
- Keep runtime isolation evidence separate from configuration intent. Only report gVisor when the installed runtime and backing Pod prove it.

### Network
- Apply a default-deny baseline plus explicit required ingress/egress where the selected CNI enforces it.
- Probe only safe, controlled test destinations in the owned disposable cluster. Include metadata/private-range destinations only as controlled synthetic test cases; do not probe real third-party/internal systems.
- Store the actual outcome and available CNI/flow evidence. If enforcement cannot be observed, mark the result `unknown`/`unsupported`; never mark it passed because no response was seen.

### Policy versioning
- Policy draft, validate and publish operations must be explicit and role-protected.
- A published `PolicyVersion` is immutable. Rule edits create a new version and hash.
- Every decision references the exact policy version/hash and a safe reason. Unknown profile/policy fails closed.
- Do not silently mutate a policy that a task already references.

### Evidence, audit and artifacts
- Capture actor, tenant, action, object, timestamp, outcome, correlation ID, policy version/hash and evidence reference for privileged/security-sensitive actions.
- Audit events should be append-only through application behavior. Do not add normal UI endpoints to edit/delete them.
- Keep artifact bytes in local storage/MinIO separate from metadata. Enforce tenant-scoped access, checksum, byte limit, expiry/TTL cleanup and safe filenames/content types.
- Redact configured secret patterns and known fake-secret canaries from stdout/stderr and sanitized exports. Record truncation/redaction flags rather than silently pretending the original content was stored.
- Add an artifact expiry job and independently verify storage deletion. Keep minimal audit metadata only according to the documented retention policy.
- Avoid raw signed URLs and credentials in logs, UI, audit content and exports.

### Incident and degraded states
- Add an operator-visible alert/event for `cleanup_failed`, controller unavailable and unsupported mandatory enforcement.
- Do not implement autonomous remediation against production. All actions are scoped to the disposable demo environment.

## Required tests/evidence

At minimum, add tests/config checks for:

- Cross-tenant task/artifact access denied.
- Privileged settings/hostPath/arbitrary image rejected before workload creation.
- Service-account token automount disabled by default.
- Resource requests/limits and timeout are present on the rendered workload.
- Fake-secret canary is redacted/omitted according to policy.
- Artifact checksum, authorized retrieval and expiry behavior.
- Published policy remains immutable and its hash matches the recorded decision.
- Cleanup failure produces `cleanup_failed` and an operator event.
- Network-policy result is only pass when enforcement is actually observed.

## Acceptance criteria

- [ ] `docs/threat-model.md` maps each threat to control, test ID, evidence source, and known residual risk.
- [ ] Security-sensitive decisions reference immutable policy versions/hashes.
- [ ] Artifacts are tenant-scoped, bounded, checksummed and expired according to configuration.
- [ ] Redaction tests pass and secrets are not logged/exported.
- [ ] Restricted workload settings are inspected on the actual backing resource.
- [ ] Network/runtime support is truthfully classified as verified, unsupported or unknown.
- [ ] Cleanup failure is observable and is not converted into success.
- [ ] Documentation explicitly says that passing tests do not prove formal verification or perfect isolation.
