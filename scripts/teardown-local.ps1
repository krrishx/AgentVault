# AgentVault Local Environment Teardown Script (PowerShell)
# Safely tears down the kind cluster.

param(
    [switch]$Force
)

$ClusterName = "agentvault-local"

Write-Host "==> Checking kind cluster '$ClusterName'..." -ForegroundColor Cyan
if (-not (Get-Command kind -ErrorAction SilentlyContinue)) {
    Write-Host "kind is not installed. Nothing to tear down."
    exit 0
}

$existing = kind get clusters 2>&1
if ($existing -notcontains $ClusterName) {
    Write-Host "Cluster '$ClusterName' does not exist. Teardown complete." -ForegroundColor Green
    exit 0
}

if (-not $Force) {
    $confirm = Read-Host "Are you sure you want to delete kind cluster '$ClusterName'? (y/N)"
    if ($confirm -ne 'y' -and $confirm -ne 'Y') {
        Write-Host "Aborting teardown."
        exit 0
    }
}

Write-Host "==> Deleting kind cluster '$ClusterName'..." -ForegroundColor Yellow
kind delete cluster --name $ClusterName
Write-Host "==> Teardown finished." -ForegroundColor Green
