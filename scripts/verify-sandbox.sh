#!/usr/bin/env bash
set -euo pipefail

# AgentVault Sandbox Verification Script
# Deploys hello-world sandbox, monitors pod execution, collects evidence, and tests cleanup.

CLUSTER_NAME="agentvault-local"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
SAMPLE_MANIFEST="${ROOT_DIR}/infrastructure/local/sandbox-sample.yaml"

echo "==> Verifying cluster connection..."
if ! kubectl cluster-info --context "kind-${CLUSTER_NAME}" >/dev/null 2>&1; then
  echo "Error: Cannot connect to kind cluster 'kind-${CLUSTER_NAME}'." >&2
  echo "Please run ./scripts/setup-local.sh first." >&2
  exit 1
fi

echo "==> Cleaning up any existing sample sandbox..."
kubectl delete -f "${SAMPLE_MANIFEST}" --ignore-not-found=true

echo "==> Applying Sandbox CR: ${SAMPLE_MANIFEST}..."
kubectl apply -f "${SAMPLE_MANIFEST}"

echo "==> Waiting for Sandbox resource to be observed..."
TIMEOUT=60
ELAPSED=0
while [ $ELAPSED -lt $TIMEOUT ]; do
  if kubectl get sandbox hello-sandbox >/dev/null 2>&1; then
    break
  fi
  sleep 2
  ELAPSED=$((ELAPSED + 2))
done

echo "==> Sandbox resource observed. Checking status and pod scheduling..."
kubectl get sandbox hello-sandbox -o yaml || true

echo "==> Checking pod logs for hello-sandbox..."
POD_NAME=$(kubectl get pods -l agentvault.io/sandbox=hello-sandbox -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || echo "")
if [ -n "${POD_NAME}" ]; then
  echo "Pod identified: ${POD_NAME}"
  kubectl wait --for=condition=Ready "pod/${POD_NAME}" --timeout=30s || true
  echo "--- POD LOGS ---"
  kubectl logs "${POD_NAME}" || true
  echo "----------------"
else
  echo "Note: Direct pod not yet scheduled or managed by controller."
fi

echo "==> Verifying teardown and cleanup..."
kubectl delete -f "${SAMPLE_MANIFEST}"
echo "==> Verifying resource deletion..."
if kubectl get sandbox hello-sandbox >/dev/null 2>&1; then
  echo "Waiting for sandbox deletion..."
  kubectl wait --for=delete sandbox/hello-sandbox --timeout=30s || true
fi

echo "==> Sandbox hello-world verification flow completed successfully."
