# AgentVault — Architecture & System Design

## 1. Overview

AgentVault is a local-first control plane for bounded, isolated code execution. It decouples high-level task lifecycle, authentication, policy admission, and evidence collection (the **Control Plane**) from raw execution primitives (the **Execution Plane**).

```
                      +-----------------------------+
                      |     Web Operator Console    |
                      |      (Next.js / React)      |
                      +--------------+--------------+
                                     | REST / JSON
                                     v
                      +-----------------------------+
                      |   AgentVault Control Plane  |
                      |          (Go API)           |
                      +--------------+--------------+
                                     |
               +---------------------+---------------------+
               |                                           |
               v                                           v
      +-----------------+                         +-----------------+
      |   PostgreSQL    |                         |  Local Storage  |
      | (Metadata & DB) |                         |  / MinIO S3     |
      |                 |                         | (Artifact Logs) |
      +-----------------+                         +-----------------+
               ^
               | Orchestrates lifecycle
               v
     +---------------------------------------------------------------+
     |              Execution Plane (Kubernetes Cluster)             |
     |                                                               |
     |  +---------------------------------------------------------+  |
     |  |       Kubernetes SIGs Agent Sandbox Controller          |  |
     |  |          (Namespace: agent-sandbox-system)              |  |
     |  +----------------------------+----------------------------+  |
     |                               | reconciles                    |
     |                               v                               |
     |  +---------------------------------------------------------+  |
     |  |           Sandbox Workload (Pod: singleton)             |  |
     |  |   - Restricted Security Context (non-root, read-only)   |  |
     |  |   - Bounded CPU / RAM / Ephemeral disk limits           |  |
     |  |   - Runtime: runc (default) or gVisor (if verified)     |  |
     |  +---------------------------------------------------------+  |
     +---------------------------------------------------------------+
```

## 2. Component Boundaries

### Control Plane (Backend API)
- **Role**: Authenticate client requests, check tenant tenancy and quota limits, validate task payloads against pre-approved execution profiles, submit Sandbox resources to Kubernetes, capture execution outputs, verify teardown, and log immutable audit records.
- **Rules**:
  - Never accepts raw `PodSpec`, unbounded commands, or custom container images from clients.
  - Enforces server-side execution deadlines and resource bounding.
  - Fail closed: If authorization, policy, or sandbox validation fails, execution is halted immediately.

### Execution Plane (Kubernetes + Agent Sandbox)
- **Role**: Host single-tenant sandboxes managed strictly via `agents.x-k8s.io` CRDs.
- **Isolation Modes**:
  1. **Standard Baseline (`runc`)**:
     - `readOnlyRootFilesystem: true`
     - `runAsNonRoot: true` (UID: 10001)
     - `allowPrivilegeEscalation: false`
     - `capabilities: { drop: ["ALL"] }`
     - Network policy restricts access to metadata endpoints (e.g., AWS IMDS, k8s API server).
  2. **Hypervisor-level / Virtualized Kernel (`gVisor` / `runsc`)**:
     - Requires node-level kernel modules and containerd `gvisor` runtime handler.
     - Activated by setting `runtimeClassName: gvisor` in the Sandbox spec.
     - AgentVault dynamically verifies whether the cluster actually supports `gvisor` before attributing the sandbox status.

### Evidence & Audit Pipeline
- Terminal tasks produce an immutable evidence record:
  - Exit code
  - Truncated & bounded stdout/stderr
  - Cryptographic sha256 hash of output artifact
  - Applied policy version and admission decision
  - Timestamp of creation, start, completion, and verified cleanup.

## 3. Sandboxing Lifecycle States

AgentVault maps task states through a deterministic state machine:

1. `SUBMITTED`: Task received, validated, and admitted.
2. `PROVISIONING`: Agent Sandbox CRD applied to cluster; waiting for pod scheduling.
3. `RUNNING`: Pod actively executing task payload.
4. `COMPLETED` / `FAILED` / `TIMED_OUT`: Task execution finished; evidence captured.
5. `CLEANUP_PENDING`: Sandbox deletion requested.
6. `CLEANED`: Kubernetes pod and sandbox resource confirmed removed.
7. `CLEANUP_FAILED`: Deletion timed out or resource orphaned (release-blocking).
