# AgentVault

> **Status:** `prototype` (Pre-alpha / Development baseline)  
> **Execution Plane:** Kubernetes SIGs Agent Sandbox (`v1.0.7`)

AgentVault is a local-first control plane for bounded, isolated code execution. It allows users to submit tasks against approved profiles, applies policy admission, provisions isolated sandboxes via **Kubernetes SIGs Agent Sandbox**, captures bounded execution evidence (stdout/stderr, exit codes, hashes), verifies cleanup, and reports status to an operator console.

---

## Architecture Summary

AgentVault strictly decouples the **Control Plane** from the **Execution Plane**:

- **Control Plane**:
  - Web UI: Next.js + TypeScript operator console.
  - API: Go backend handling authentication, policy validation, tenant limits, and lifecycle reconciliation.
  - Storage: PostgreSQL for relational state and task metadata; local storage / MinIO for evidence logs and artifacts.
- **Execution Plane**:
  - Kubernetes cluster (`kind` for local development).
  - Kubernetes SIGs Agent Sandbox controller managing singleton workloads.
  - Workload Hardening: Non-root execution, read-only root filesystems, dropped capabilities, and verified gVisor isolation where supported.

For complete architectural details, see [docs/architecture.md](docs/architecture.md) and [docs/decisions/agent-sandbox-version.md](docs/decisions/agent-sandbox-version.md).

---

## Local Prerequisites

To run AgentVault locally, the host requires:
- **Docker**: Docker Engine 24+ or Docker Desktop with running Linux container backend.
- **Kubernetes Client (`kubectl`)**: `v1.28+`
- **kind**: `v0.20+` (`winget install Kubernetes.kind` on Windows or `brew install kind` on macOS)
- **Node.js**: `v20+` (v22 installed)
- **Go**: `v1.22+` (for control plane development)

> **Note on gVisor:** gVisor isolation is only active when host kernel modules, containerd `runsc` shim, and `RuntimeClass: gvisor` are verified. On standard `kind` without containerd customization, workloads run on standard OCI `runc` under restricted security profiles.

---

## Quickstart & Local Cluster Lifecycle

### 1. Setup Local Sandbox Environment

On Linux / WSL2:
```bash
chmod +x scripts/*.sh
./scripts/setup-local.sh
```

On Windows (PowerShell):
```powershell
.\scripts\setup-local.ps1
```

This brings up a disposable `kind` cluster named `agentvault-local` and installs pinned Kubernetes SIGs Agent Sandbox manifests (`v1.0.7`).

### 2. Verify Hello-World Sandbox

Run the sample lifecycle verification script:
```bash
./scripts/verify-sandbox.sh
```
or in PowerShell:
```powershell
.\scripts\verify-sandbox.ps1
```

### 3. Safe Teardown

To delete the disposable local cluster:
```bash
./scripts/teardown-local.sh
```
or in PowerShell:
```powershell
.\scripts\teardown-local.ps1
```

---

## Control Plane Backend & Database (Phase 02)

### 1. Local Database (PostgreSQL)

Start PostgreSQL via Docker Compose:
```bash
docker compose up -d
```
Default connection string:
`postgres://agentvault:agentvault_dev_password@localhost:5432/agentvault?sslmode=disable`

### 2. Database Migrations

Run database migrations using the standalone migration CLI:
```bash
cd backend
# Check migration status
go run ./cmd/migrate -status

# Apply pending migrations (up)
go run ./cmd/migrate -up

# Roll back the latest migration (down)
go run ./cmd/migrate -down
```

### 3. Run the Control Plane API

Start the backend API server (runs on `http://localhost:8090` by default):
```bash
cd backend
go run ./cmd/server
```

Health check probes:
- **Liveness**: `curl -i http://localhost:8090/api/v1/health/live` (returns HTTP 200 if process is active)
- **Readiness**: `curl -i http://localhost:8090/api/v1/health/ready` (returns HTTP 200 when PostgreSQL is connected; returns HTTP 503 if PostgreSQL is unreachable)

### 4. Run Backend Tests

```bash
cd backend
go test -v ./...
```

---

## Current Status & Next Steps

See [docs/implementation-status.md](docs/implementation-status.md) for current phase progress, environment audit, and known blockers.
