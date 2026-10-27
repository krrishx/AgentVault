# AgentVault Sandbox Verification Script (PowerShell)
# Applies hello-world sandbox, collects evidence, and tests cleanup.

$ErrorActionPreference = "Stop"

$ClusterName = "agentvault-local"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir
$SampleManifest = Join-Path $RootDir "infrastructure\local\sandbox-sample.yaml"

Write-Host "==> Verifying cluster connection..." -ForegroundColor Cyan
try {
    kubectl cluster-info --context "kind-$ClusterName" | Out-Null
} catch {
    Write-Error "Cannot connect to kind cluster 'kind-$ClusterName'. Please run .\scripts\setup-local.ps1 first."
    exit 1
}

Write-Host "==> Cleaning up previous sandbox if present..." -ForegroundColor Cyan
kubectl delete -f $SampleManifest --ignore-not-found=true

Write-Host "==> Applying Sandbox CR: $SampleManifest..." -ForegroundColor Cyan
kubectl apply -f $SampleManifest

Write-Host "==> Checking Sandbox status..." -ForegroundColor Cyan
Start-Sleep -Seconds 5
kubectl get sandbox hello-sandbox -o yaml

Write-Host "==> Checking Pod logs..." -ForegroundColor Cyan
$podName = kubectl get pods -l agentvault.io/sandbox=hello-sandbox -o jsonpath='{.items[0].metadata.name}' 2>$null
if ($podName) {
    Write-Host "Found Pod: $podName" -ForegroundColor Green
    kubectl logs $podName
} else {
    Write-Host "No direct pod scheduled with label yet." -ForegroundColor Yellow
}

Write-Host "==> Testing teardown and cleanup..." -ForegroundColor Cyan
kubectl delete -f $SampleManifest

Write-Host "==> Sandbox verification flow completed." -ForegroundColor Green
