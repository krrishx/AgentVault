# ADR 0001: Pinned Kubernetes SIGs Agent Sandbox Version and Manifest Integration

## Context

AgentVault relies on Kubernetes SIGs Agent Sandbox (`kubernetes-sigs/agent-sandbox`) as its execution-plane primitive for managing stateful, isolated singleton workloads. To prevent supply chain drift, API mismatch, and unverified assumptions, a specific release version and manifest installation strategy must be formally pinned and recorded.

## Decision

1. **Pinned Release**: `v1.0.7` of `kubernetes-sigs/agent-sandbox`.
   - Manifest source:
     - Core CRDs and controller: `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v1.0.7/sandbox.yaml`
     - Extension CRDs (SandboxTemplate, SandboxClaim, SandboxWarmPool): `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v1.0.7/extensions.yaml`
     - All-in-one manifest: `https://github.com/kubernetes-sigs/agent-sandbox/releases/download/v1.0.7/sandbox-with-extensions.yaml`

2. **Custom Resource Definitions (CRDs)**:
   - Group: `agents.x-k8s.io`
     - `Sandbox` (`agents.x-k8s.io/v1alpha1`): Declarative singleton sandbox specification containing `podTemplate`, network configuration, and volume mappings.
   - Group: `extensions.agents.x-k8s.io`
     - `SandboxTemplate` (`extensions.agents.x-k8s.io/v1alpha1`): Reusable blueprint for approved task profiles.
     - `SandboxClaim` (`extensions.agents.x-k8s.io/v1alpha1`): Tenant-scoped claim requesting execution against an approved template or warm pool.
     - `SandboxWarmPool` (`extensions.agents.x-k8s.io/v1alpha1`): Pre-warmed sandbox pool manager to achieve sub-second cold starts.

3. **Controller & Deployment**:
   - Deployed into namespace: `agent-sandbox-system`
   - Reconciles `Sandbox` custom resources by provisioning and lifecycle-managing singleton Pods matching policy-constrained requirements.

4. **Runtime Isolation & gVisor Policy**:
   - Baseline runtime: Standard OCI (`runc`) with hardened `SecurityContext`:
     - `runAsNonRoot: true`
     - `readOnlyRootFilesystem: true`
     - `allowPrivilegeEscalation: false`
     - `capabilities: { drop: ["ALL"] }`
     - Ephemeral volume mounts for scratch workspace (`emptyDir`)
   - Hardened runtime (`gVisor` / `runsc`):
     - `runtimeClassName: gvisor` is opt-in and **only applied when host node containerd configuration and RuntimeClass `gvisor` are verified via cluster admission checks**.
     - AgentVault must never label a workload as "gVisor protected" purely because a configuration flag was requested; it must inspect the node runtime handler and pod status.

## Consequences

- All AgentVault backend adapters and integration manifests will target `agents.x-k8s.io/v1alpha1`.
- Any upgrade to future upstream releases (e.g., v1.1.x or v1beta1) requires an explicit ADR update and verification run.
