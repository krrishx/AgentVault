# Phase 01 — Repository Foundation and Local Sandbox Proof

## Mission

Create a clean, reproducible repository baseline and prove the external execution-plane dependency **before** building a large control plane. This phase is about compatibility and a tiny hello-world workload, not product features.

## Read first

- `00_MASTER_BUILD_PLAN.md`
- The AgentVault PRD/SRS sections on architecture, local deployment and first-48-hour checklist (pages 6, 17–20).
- Current repository README, git status and all existing project files.
- Official Kubernetes SIGs Agent Sandbox quickstart, architecture, threat model and versioned manifests.

## Required work

1. Inspect the repository and preserve existing work. If no repo structure exists, establish only the needed baseline directories and `.gitignore`.
2. Confirm the host environment. The PRD targets `kind` on supported Linux/WSL2; document prerequisites clearly for other hosts instead of pretending they are supported.
3. Consult upstream Agent Sandbox official documentation. Select and pin a compatible upstream release/commit and record the exact version, CRDs, controller/extensions and setup steps in `docs/architecture.md` or `docs/decisions/agent-sandbox-version.md`.
4. Add repeatable setup/teardown scripts under `scripts/` and/or `infrastructure/local/`. Scripts must be idempotent where practical and must never silently delete a cluster that contains user data.
5. Bring up a disposable local `kind` cluster when the environment allows it. Install the pinned Agent Sandbox components using upstream-supported steps.
6. Run the upstream hello-world/sample lifecycle. Verify the actual resource/status/output rather than relying only on a command returning zero.
7. Record exact versions of Docker/container runtime, `kind`, Kubernetes, Agent Sandbox, `kubectl`, and relevant runtime. Record observed limitations and whether gVisor is genuinely available. Do not add gVisor until prerequisites are validated.
8. Create `docs/implementation-status.md` with phase status, commands run, results, blockers and next phase.
9. Create a concise root `README.md` with project purpose, architecture summary, local prerequisites, setup/teardown entry points, and an explicit status such as `prototype`, not claims of production readiness.

## Do not do in this phase

- Do not build a dashboard, task API, auth system, policy editor or benchmark engine.
- Do not recreate Agent Sandbox controllers or CRDs.
- Do not provision AWS/EKS.
- Do not claim the cluster is secure merely because a sandbox starts.
- Do not commit generated credentials, local kubeconfig, cluster state or secret files.

## Acceptance criteria

- [ ] Existing work is preserved and repo layout is documented.
- [ ] Exact upstream Agent Sandbox release/commit and installation approach are pinned/documented.
- [ ] A local sandbox hello-world flow is actually verified, OR the precise blocker and exact follow-up commands are recorded without falsely marking success.
- [ ] Setup and teardown steps are documented and safe to rerun.
- [ ] Runtime observations distinguish configured vs actually available gVisor.
- [ ] `docs/implementation-status.md` exists and is factual.
- [ ] No credentials or machine-specific secrets are committed.

## Final response format

Report: files changed, pinned versions, commands actually run, verification results, skipped checks/blockers, and whether Phase 01 is **PASS**, **BLOCKED**, or **PARTIAL**. Do not proceed to Phase 02 in this run unless explicitly asked.
