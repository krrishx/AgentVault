#!/usr/bin/env bash
set -euo pipefail

# AgentVault Local Environment Setup Script
# Brings up kind cluster and installs pinned Kubernetes SIGs Agent Sandbox manifests.

CLUSTER_NAME="agentvault-local"
AGENT_SANDBOX_VERSION="v1.0.7"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

echo "==> Checking prerequisites..."
if ! command -v docker >/dev/null 2>&1; then
  echo "Error: docker is required but not installed." >&2
  exit 1
fi

if ! docker info >/dev/null 2>&1; then
  echo "Error: docker daemon is not running." >&2
  exit 1
fi

if ! command -v kubectl >/dev/null 2>&1; then
  echo "Error: kubectl is required but not installed." >&2
  exit 1
fi

if ! command -v kind >/dev/null 2>&1; then
  echo "kind is not installed. Attempting installation or instructions..."
  echo "Please install kind via: go install sigs.k8s.io/kind@v0.22.0 or package manager." >&2
  exit 1
fi

echo "==> Checking if kind cluster '${CLUSTER_NAME}' already exists..."
if kind get clusters | grep -qx "${CLUSTER_NAME}"; then
  echo "Cluster '${CLUSTER_NAME}' already exists. Reusing existing cluster."
else
  echo "Creating kind cluster '${CLUSTER_NAME}'..."
  kind create cluster --name "${CLUSTER_NAME}" --config "${ROOT_DIR}/infrastructure/local/kind-config.yaml"
fi

echo "==> Verifying cluster connectivity..."
kubectl cluster-info --context "kind-${CLUSTER_NAME}"

echo "==> Checking for gVisor RuntimeClass..."
if kubectl get runtimeclass gvisor >/dev/null 2>&1; then
  echo "INFO: RuntimeClass 'gvisor' is detected in the cluster."
else
  echo "WARN: RuntimeClass 'gvisor' is NOT configured. Workloads will run on default runc."
fi

echo "==> Installing Kubernetes SIGs Agent Sandbox (${AGENT_SANDBOX_VERSION})..."
MANIFEST_URL="https://github.com/kubernetes-sigs/agent-sandbox/releases/download/${AGENT_SANDBOX_VERSION}/sandbox-with-extensions.yaml"
echo "Applying manifest: ${MANIFEST_URL}"
kubectl apply -f "${MANIFEST_URL}"

echo "==> Waiting for Agent Sandbox controller to be ready..."
if kubectl get deployment -n agent-sandbox-system agent-sandbox-controller-manager >/dev/null 2>&1; then
  kubectl rollout status deployment/agent-sandbox-controller-manager -n agent-sandbox-system --timeout=120s
elif kubectl get deployment -n agent-sandbox-system sandbox-controller-manager >/dev/null 2>&1; then
  kubectl rollout status deployment/sandbox-controller-manager -n agent-sandbox-system --timeout=120s
fi

echo "==> Agent Sandbox CRDs installed:"
kubectl get crds | grep -E "agents\.x-k8s\.io" || true

echo "==> Local cluster and Agent Sandbox ready!"
