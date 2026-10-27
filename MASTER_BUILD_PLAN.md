# AgentVault — Antigravity Master Build Plan

> **How to use:** Keep this file in the repository root. Give Antigravity **one phase file at a time**, starting with `01_...md`. Do not ask it to execute the whole roadmap in one prompt. After a phase passes its exit checks, continue to the next file.

## 1. Product goal

Build **AgentVault**, a local-first control plane for bounded code-execution tasks. A user submits an approved task profile; AgentVault authenticates and validates the request, applies policy, provisions/claims an isolated Kubernetes sandbox through **Kubernetes SIGs Agent Sandbox**, captures bounded evidence, verifies cleanup, and shows the result in a web console.

The differentiator is **evidence-backed security and lifecycle behavior**, not just a good-looking dashboard or a sandbox that starts.

## 2. Technology baseline

Use these defaults unless the existing repository already has a justified, working equivalent. Do not silently switch stacks.

- **Web UI:** Next.js + TypeScript.
- **API/control plane:** Go.
- **Metadata:** PostgreSQL with versioned migrations.
- **Execution plane:** Kubernetes; `kind` on a supported Linux/WSL2 environment for local development.
- **Sandbox lifecycle:** Kubernetes SIGs Agent Sandbox APIs / supported SDK path. Reuse its controller and lifecycle primitives; do not recreate them.
- **Runtime isolation:** Start with an approved restricted runtime profile. Add and verify gVisor only if the host, nodes, and `RuntimeClass` are genuinely configured for it. Never label a workload as gVisor-backed based only on a config string.
- **Artifacts:** local development storage or MinIO; keep files separate from relational metadata. S3 is optional and later.
- **Metrics/logging:** structured JSON logs first; Prometheus-compatible metrics in the observability phase. Add OpenTelemetry only where it provides real trace context.
- **Local orchestration:** Docker Compose for app/database where appropriate, plus explicit scripts/docs for the local Kubernetes cluster and upstream Agent Sandbox installation.
- **Cloud:** AWS EKS is optional and must not block the local MVP.

## 3. Repository shape

Target structure (adapt to existing files instead of overwriting them):

```text
.
├── README.md
├── docs/
│   ├── architecture.md
│   ├── threat-model.md
│   ├── decisions/
│   └── runbooks/
├── frontend/
├── backend/
│   ├── cmd/
│   ├── internal/
│   └── migrations/
├── infrastructure/
│   ├── local/
│   └── kubernetes/
├── security-tests/
├── benchmarks/
├── scripts/
├── docker-compose.yml
└── .github/workflows/
```

Do not create empty folders just for appearance. Add folders when the relevant phase needs them.

## 4. Non-negotiable product rules

1. **Read the current repository first.** Preserve useful code. Never blindly overwrite or delete user work. Explain any required migration before destructive changes.
2. **One phase at a time.** Implement only the phase requested. Do not start future phases just because they are listed here.
3. **Verify upstream compatibility.** Before coding against Agent Sandbox APIs/CRDs, consult the official upstream quickstart/docs and pin the exact release/commit and compatible manifests used. Record the chosen versions and why.
4. **No fake live state.** Production/local-integrated screens must render API/cluster observations. Static fixtures are allowed only in an explicitly labelled demo mode.
5. **No arbitrary PodSpec.** Clients submit an allow-listed runtime profile and a bounded payload/fixture, never a raw Kubernetes manifest, arbitrary image, host mount, privileged setting, service account, or unbounded command.
6. **Fail closed.** Unknown profile, missing tenant context, failed authorization, missing policy decision, and unverified runtime/network enforcement must not be treated as success.
7. **Evidence over labels.** A status must be derived from persisted state and observed evidence. “Delete requested” is not “cleaned”; “no evidence” is not “blocked”; unsupported enforcement is `unknown`/`unsupported` and blocks release acceptance where required.
8. **Keep states distinct.** Separate request rejection, provisioning failure, task failure, timeout, policy denial, cleanup pending, cleaned, and cleanup failure.
9. **Least privilege.** No cluster-admin app identity; no browser-exposed Kubernetes credentials; no service-account token mounted into an untrusted workload by default; no privileged mode or hostPath.
10. **Bound all resource use.** Enforce server-side payload/output limits, deadlines, CPU/memory/ephemeral-storage profiles, tenant concurrency, and bounded retries.
11. **Audit security-sensitive outcomes.** Record actor/tenant, action, timestamp, policy version/hash, outcome, correlation ID, and evidence reference where applicable. Never write secrets to logs.
12. **Only test in owned, disposable environments.** Adversarial tests use synthetic fixtures and a disposable namespace/cluster, never production or third-party systems.
13. **Do not claim success without running checks.** If the current environment cannot run Docker/kind/Kubernetes, clearly state what was run, what was not run, and provide exact commands for the human to run.
14. **Prefer the smallest end-to-end slice.** Approved task profile → sandbox → result + audit event → verified cleanup → live dashboard detail.

## 5. Phase order

| File | Build phase | Exit condition |
|---|---|---|
| `01_FOUNDATION_AND_LOCAL_SANDBOX_PROOF.md` | Repo baseline + local Agent Sandbox proof | A repeatable upstream hello-world sandbox flow is documented and actually verified, or blockers are explicitly recorded. |
| `02_BACKEND_FOUNDATION_AND_DATA_MODEL.md` | Go API skeleton + PostgreSQL model | API boots, migrations work, health/readiness are accurate, and tests run. |
| `03_TASK_API_POLICY_AND_STATE_MACHINE.md` | Auth context, task contracts, policy admission, state model | Task routes, tenant checks, quotas, idempotency, stable errors, and state-transition tests pass. |
| `04_SANDBOX_ADAPTER_END_TO_END.md` | Real Agent Sandbox integration | One approved fixture runs in an isolated sandbox, bounded evidence is persisted, and cleanup is verified. |
| `05_SECURITY_CONTROLS_AND_EVIDENCE.md` | Workload hardening, policy versions, audit/artifacts | Mandatory controls have configuration plus observable test evidence; unsupported controls are visible. |
| `06_FRONTEND_OPERATOR_CONSOLE.md` | Next.js console wired to real API | Overview, task list/detail, sandbox list and security event views reflect live API state and designed error/empty states. |
| `07_ADVERSARIAL_SECURITY_TESTS.md` | SEC-01 to SEC-12 and reports | Defined test outcomes and evidence are recorded; unknown/unsupported does not silently pass. |
| `08_METRICS_BENCHMARKS_AND_EXPORTS.md` | Metrics, benchmark methodology, sanitized export | Metrics and raw benchmark data are reproducible; percentile claims include sample count. |
| `09_CI_DOCUMENTATION_AND_RELEASE.md` | CI, docs, release gates, demo/teardown | Fresh setup and CI checks are repeatable; release gates are explicit and honest. |
| `10_OPTIONAL_AWS_EKS.md` | Optional cloud validation | Local release gates already pass; cloud resources are least-privilege, cost-guarded, and teardown-verified. |

## 6. Standard workflow for every phase

At the start of a phase, Antigravity must:

1. Read this master file and the requested phase file.
2. Inspect the repository, git status, existing docs, and tests.
3. Summarize the current state and the exact files it intends to change.
4. Implement only the requested phase, using small, reviewable changes.
5. Add/update automated tests and relevant documentation in the same phase.
6. Run formatting, lint/type checks, unit tests, builds, migrations, and integration checks that are possible in the current environment.
7. Report commands run and their real outcomes. List skipped checks and the reason.
8. Update a `docs/implementation-status.md` file with completed items, evidence, blockers, known limitations, and the recommended next phase. Do not mark a phase complete when required acceptance criteria are unverified.

## 7. Definition of done for the project

- A documented, reproducible local setup works from a clean checkout.
- An approved task reaches a terminal state and has a persisted evidence record.
- Task state, exit code, timestamps, bounded stdout/stderr, policy decision, and cleanup result are available where applicable.
- Authentication and object-level authorization are tested, including cross-tenant negative tests.
- The workload is constrained by approved templates and server-side limits.
- Cleanup is checked against actual Kubernetes resources; `cleanup_failed` is visible and release-blocking.
- UI and exports reconcile with backend observations; demo fixtures are clearly labelled.
- Security tests have versioned definitions, expected/observed outcomes, environment metadata, and evidence references.
- Benchmark runs save raw observations, config hash, commit SHA, environment details, failures and sample count.
- README, architecture, threat model, limitations, runbooks, demo instructions, and teardown instructions are published.
- EKS remains optional and is not used to hide a broken local MVP.

## 8. Working boundaries

The PRD's dashboard design, API route list, relational schema, and pass criteria are product proposals; upstream Agent Sandbox docs/CRDs and the actual cluster behavior are the implementation truth. Treat the initial performance/security criteria as targets to measure, not results that already exist.
