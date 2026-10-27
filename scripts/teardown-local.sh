#!/usr/bin/env bash
set -euo pipefail

# AgentVault Local Environment Teardown Script
# Safely deletes the disposable kind cluster.

CLUSTER_NAME="agentvault-local"

echo "==> Checking if kind cluster '${CLUSTER_NAME}' exists..."
if ! command -v kind >/dev/null 2>&1; then
  echo "kind is not installed. Nothing to tear down."
  exit 0
fi

if ! kind get clusters 2>/dev/null | grep -qx "${CLUSTER_NAME}"; then
  echo "Cluster '${CLUSTER_NAME}' does not exist. Teardown complete."
  exit 0
fi

FORCE="${1:-}"
if [ "${FORCE}" != "--force" ] && [ -t 0 ]; then
  read -r -p "Are you sure you want to delete kind cluster '${CLUSTER_NAME}'? [y/N] " response
  case "$response" in
    [yY][eE][sS]|[yY])
      ;;
    *)
      echo "Aborting teardown."
      exit 0
      ;;
  esac
fi

echo "==> Deleting kind cluster '${CLUSTER_NAME}'..."
kind delete cluster --name "${CLUSTER_NAME}"
echo "==> Teardown finished."
