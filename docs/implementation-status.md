# AgentVault Implementation Status

Last Updated: 2026-10-28

## Phase Summary

| Phase | Title | Status | Primary Exit Check |
|---|---|---|---|
| **Phase 01** | Repository Foundation & Local Sandbox Proof | **PARTIAL** (Execution plane blocked by host container daemon) | Repeatable upstream hello-world sandbox flow documented, manifests pinned, scripts created, exact host blockers recorded. |
| Phase 02 | Backend Foundation and Data Model | Pending | API boots, migrations work, health/readiness accurate, tests run. |
| Phase 03 | Task API, Policy & State Machine | Pending | Task routes, tenant isolation, quotas, state transitions pass. |
| Phase 04 | Sandbox Adapter End-to-End | Pending | Real Agent Sandbox integration, bounded evidence, cleanup verified. |
| Phase 05 | Security Controls & Evidence | Pending | Hardened profiles, policy versions, audit/artifacts visible. |
| Phase 06 | Frontend Operator Console | Pending | Next.js console wired to live API, real state rendering. |
| Phase 07 | Adversarial Security Tests | Pending | SEC-01 to SEC-12 test suite pass/record evidence. |
| Phase 08 | Metrics, Benchmarks & Exports | Pending | Metrics, raw benchmark data reproducible with sample counts. |
| Phase 09 | CI, Documentation & Release | Pending | CI repeatable, release gates verified, teardown tested. |
| Phase 10 | Optional AWS EKS Validation | Optional | Cloud validation without breaking local MVP. |

---

## Phase 01 Detail & Host Environment Audit

### 1. Pinned Dependencies
- **Kubernetes SIGs Agent Sandbox**: `v1.0.7`
  - Group: `agents.x-k8s.io/v1alpha1` (`Sandbox`)
  - Extensions Group: `extensions.agents.x-k8s.io/v1alpha1` (`SandboxTemplate`, `SandboxClaim`, `SandboxWarmPool`)
  - Upstream manifest: `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v1.0.7/sandbox-with-extensions.yaml`
- **Kubernetes Target Version**: `v1.29.2` (via `kindest/node:v1.29.2`)

### 2. Runtime Isolation & gVisor Reality
- **Observed host**: Windows 11 host.
- **gVisor availability**: **NOT available**. Neither containerd gVisor shim (`runsc`) nor `RuntimeClass: gvisor` is present.
- **Enforcement rule**: Per ADR 0001 and product rules, workloads run on standard OCI `runc` with restricted `SecurityContext`. Workloads will **never** be labeled as gVisor-backed unless verified against node runtimeClass at admission.

### 3. Automated Checks & Commands Executed

| Command | Real Outcome | Verdict |
|---|---|---|
| `git --version` | `git version 2.52.0.windows.1` | PASS |
| `node --version` | `v22.19.0` | PASS |
| `npm --version` | `11.11.1` | PASS |
| `kubectl version --client` | `Client Version: v1.34.1` | PASS |
| `docker --version` | `Docker version 29.1.3` | PASS (CLI available) |
| `docker info` | `failed to connect to the docker API at npipe:////./pipe/dockerDesktopLinuxEngine` | FAIL (Docker daemon not running) |
| `wsl -e bash` | `Failed to attach disk ... ext4.vhdx to WSL2 ... ERROR_PATH_NOT_FOUND` | FAIL (WSL2 vhdx error) |
| `kind version` | `The term 'kind' is not recognized` | FAIL (kind binary not installed) |

### 4. Blockers & Unblocking Instructions for Operator

To run the live cluster verification on this machine:

1. **Start Docker Desktop**:
   - Launch Docker Desktop from the Start menu or `C:\Program Files\Docker\Docker\Docker Desktop.exe`.
   - Ensure the Docker engine is running (`docker info` exits 0).
   - If WSL2 throws disk errors, toggle Docker Desktop to use Hyper-V backend or recreate the default WSL2 Ubuntu distro (`wsl --unregister Ubuntu` and `wsl --install -d Ubuntu`).

2. **Install `kind`**:
   ```powershell
   winget install Kubernetes.kind
   # Or via chocolatey:
   # choco install kind
   ```

3. **Execute Setup and Verification**:
   ```powershell
   # Setup cluster & install pinned Agent Sandbox
   .\scripts\setup-local.ps1

   # Verify hello-world sandbox execution and cleanup
   .\scripts\verify-sandbox.ps1

   # Teardown when done
   .\scripts\teardown-local.ps1
   ```

### 5. Recommended Next Phase
Proceed to **Phase 02 (Backend Foundation and Data Model)** once operator launches Docker engine, or develop the Go API core and database schema in tandem with Docker availability.
