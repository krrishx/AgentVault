# AgentVault Local Environment Setup Script (PowerShell)
# Brings up kind cluster and installs pinned Kubernetes SIGs Agent Sandbox manifests.

$ErrorActionPreference = "Stop"

$ClusterName = "agentvault-local"
$AgentSandboxVersion = "v1.0.7"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RootDir = Split-Path -Parent $ScriptDir

Write-Host "==> Checking prerequisites..." -ForegroundColor Cyan

# 1. Check Docker
if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Error "docker is required but not installed or not in PATH."
    exit 1
}

try {
    $dockerInfo = docker info 2>&1
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Docker daemon is not running. Please start Docker Desktop and ensure it is responding."
        exit 1
    }
} catch {
    Write-Error "Failed to connect to Docker daemon: $_"
    exit 1
}

# 2. Check kubectl
if (-not (Get-Command kubectl -ErrorAction SilentlyContinue)) {
    Write-Error "kubectl is required but not installed or not in PATH."
    exit 1
}

# 3. Check kind
if (-not (Get-Command kind -ErrorAction SilentlyContinue)) {
    Write-Error "kind is required but not installed. Install via: choco install kind / winget install Kubernetes.kind / go install sigs.k8s.io/kind@v0.22.0"
    exit 1
}

# 4. Check cluster existence
Write-Host "==> Checking if kind cluster '$ClusterName' exists..." -ForegroundColor Cyan
$existingClusters = kind get clusters 2>&1
if ($existingClusters -contains $ClusterName) {
    Write-Host "Cluster '$ClusterName' already exists. Reusing existing cluster." -ForegroundColor Green
} else {
    Write-Host "Creating kind cluster '$ClusterName'..." -ForegroundColor Cyan
    $kindConfig = Join-Path $RootDir "infrastructure\local\kind-config.yaml"
    kind create cluster --name $ClusterName --config $kindConfig
}

# 5. Verify cluster connectivity
Write-Host "==> Verifying cluster connectivity..." -ForegroundColor Cyan
kubectl cluster-info --context "kind-$ClusterName"

# 6. Check for gVisor RuntimeClass
Write-Host "==> Checking for gVisor RuntimeClass..." -ForegroundColor Cyan
$gvisorCheck = kubectl get runtimeclass gvisor 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "INFO: RuntimeClass 'gvisor' is detected in the cluster." -ForegroundColor Green
} else {
    Write-Host "WARN: RuntimeClass 'gvisor' is NOT configured. Workloads will run on default runc." -ForegroundColor Yellow
}

# 7. Install Agent Sandbox
Write-Host "==> Installing Kubernetes SIGs Agent Sandbox ($AgentSandboxVersion)..." -ForegroundColor Cyan
$ManifestUrl = "https://github.com/kubernetes-sigs/agent-sandbox/releases/download/$AgentSandboxVersion/sandbox-with-extensions.yaml"
kubectl apply -f $ManifestUrl

# 8. Check rollout
Write-Host "==> Checking Agent Sandbox controller deployment..." -ForegroundColor Cyan
kubectl get deployment -n agent-sandbox-system

Write-Host "==> Local cluster and Agent Sandbox ready!" -ForegroundColor Green
