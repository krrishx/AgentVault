# Phase 09 — CI, Documentation, Release Gates, Demo and Teardown

## Mission

Make the local MVP reproducible from a clean checkout and prepare an honest release candidate. Prioritize predictable setup, automated checks, published limitations and safe cleanup over adding more features.

## CI requirements

Add or complete CI workflows for:

- Go formatting, lint/static checks, unit tests and build.
- Frontend lint, type-check, tests and production build.
- Migration/repository tests against a disposable test PostgreSQL service.
- OpenAPI/schema consistency checks where feasible.
- Secret scanning or at least a documented automated check, dependency review and `.gitignore` for local secrets/state.
- A local smoke test script for app health and task API behavior.
- Stable integration jobs where infrastructure prerequisites are available; cluster-specific tests may be gated but must be visible, not silently omitted.

Pin important versions (images, charts/manifests, CRDs, runtime setup, dependencies) where practical. Avoid floating `latest` tags in the reproducible path.

## Required docs

Make the root README enough for a new developer to understand and run the project. Include:

1. Product purpose and an architecture diagram or Mermaid flow.
2. Supported OS/environment assumptions and exact prerequisites.
3. One-command or clearly ordered local setup steps.
4. Pinned Agent Sandbox/controller/CRD and Kubernetes tool versions.
5. How to start API/UI/Postgres, apply migrations, provision the disposable cluster, run the approved fixture and inspect evidence.
6. How to run unit, API integration, security and benchmark suites.
7. Environment variables with safe example values and no secrets.
8. Troubleshooting for controller not ready, CRD mismatch, database unavailable, missing CNI enforcement, gVisor absent, cleanup failure and port conflicts.
9. Security limitations and residual risks, including the difference between restricted containers and verified stronger runtime isolation.
10. Retention policy and artifact expiry behavior.
11. Demo flow and screenshots/recording only after the UI is connected to real results.
12. Teardown instructions covering app containers, test namespaces/resources, kind cluster and any optional cloud assets. Never delete unknown user resources.

Also maintain `docs/architecture.md`, `docs/threat-model.md`, `docs/implementation-status.md`, and relevant `docs/runbooks/` content. Include known limitations prominently.

## Release gates from the PRD

- **G1 — Local lifecycle:** local end-to-end lifecycle smoke test passes in the documented environment.
- **G2 — Security:** expected-deny tests have evidence and there is no known critical authorization regression.
- **G3 — Cleanup:** cleanup passes, or unresolved cleanup failures remain release-blocking and visible.
- **G4 — Reconciliation:** dashboard/export values reconcile with API and cluster observations.
- **G5 — Published package:** README, architecture, threat model, limitations, demo instructions and teardown are published.

Do not mark a gate as passed just because the code path exists. Record the command, environment and evidence.

## Final verification

- Start from a clean checkout or clean disposable environment, follow the README without undocumented manual fixes, and record deviations.
- Verify app/database health, approved task execution, task detail, audit/security evidence, and cleanup.
- Confirm no credentials, kubeconfigs, dumps, benchmark artifacts containing secrets, or local cluster data are tracked by git.
- Ensure demo mode is explicitly labelled and never confused with live mode.
- Report all release-blocking issues and unsupported controls.

## Optional work

Do not start AWS/EKS here unless explicitly requested; EKS is a separate, optional Phase 10 and must not mask local problems.

## Acceptance criteria

- [ ] CI runs required formatting, lint, type-check, tests and builds.
- [ ] Fresh local setup steps are exercised and outcomes recorded.
- [ ] G1–G5 each have PASS/FAIL/BLOCKED plus evidence and notes.
- [ ] Security/benchmark docs contain actual results and honest limitations, not generated claims.
- [ ] Teardown is tested or clearly marked unverified.
- [ ] Git working tree and repository history contain no known secrets or local infrastructure state.
