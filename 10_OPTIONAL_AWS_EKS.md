# Phase 10 — Optional AWS EKS Validation (Do Not Start Before Local Release Gates)

## Mission

Validate the already-working AgentVault local MVP on a small, disposable Amazon EKS environment. This is optional. Do not start this phase unless Phase 09 local release gates are complete and the user explicitly wants cloud validation.

## Pre-provision checklist

- Confirm the expected budget and region with the user before creating paid infrastructure.
- Record an estimated cost envelope and create AWS Budgets/alerts where available before provisioning.
- Pin the EKS/Kubernetes, add-on, node, Agent Sandbox, runtime and chart/manifest versions to be tested.
- Review IAM design, public surface, network paths, retention, artifact storage and teardown commands.
- Ensure credentials are supplied through the user's configured AWS profile/role or secure environment, never committed or placed in frontend variables/logs.

## Architecture constraints

1. Keep the browser talking only to the authenticated AgentVault API; never expose Kubernetes API credentials to the browser.
2. Use separate least-privilege IAM roles for platform services and task execution. Do not use broad administrator credentials for the app's runtime identity.
3. Restrict cluster API access and public service endpoints. Use HTTPS/authentication for the app's public surface.
4. Use namespace-scoped or otherwise least-privilege Kubernetes RBAC for the API service account. Do not make cluster-admin the default.
5. Use private namespaces/node pools and restrict egress/metadata/private-range access where supported and verified. Test network policy enforcement in the actual cluster CNI.
6. Verify the gVisor/RuntimeClass path on eligible nodes rather than assuming that a local config transfers to EKS. Keep the baseline and stronger-runtime results separate.
7. Use local development storage/MinIO unless S3 is explicitly chosen; if S3 is used, add tenant-scoped IAM/bucket policy, encryption, lifecycle expiry, checksum validation and access auditing.
8. Keep infrastructure definitions and environment config separate from app code. Do not hardcode region/account identifiers or user-specific names in reusable modules.
9. Avoid publishing cluster internals or raw Kubernetes errors to the public UI/API.

## Validation matrix

- App deployment and health/readiness.
- Database migrations and persistence.
- Approved fixture execution through pinned Agent Sandbox integration.
- Auth and tenant isolation.
- Resource limits, timeout, output cap and cleanup verification.
- RuntimeClass/gVisor proof if enabled.
- Network policy behavior with safe synthetic probes.
- Prometheus/structured logs and artifact access/expiry.
- Security test report and benchmark metadata.
- Cost and teardown audit.

Record each result as passed, failed, unknown or unsupported, with evidence and environment metadata. Do not infer enforcement from YAML alone.

## Teardown requirements

Provide a safe, reviewed teardown checklist for all resources created for the project: EKS cluster, node groups, load balancers, EBS volumes, NAT gateways or other billable networking, logs, artifacts, container registries and IAM resources created only for this demo. Verify resource deletion after the teardown command; do not delete pre-existing user resources.

## Acceptance criteria

- [ ] Local release gates passed before cloud work began.
- [ ] Versions, region, configuration and cost assumptions are documented.
- [ ] IAM and Kubernetes permissions are least-privilege and reviewed.
- [ ] One approved task reaches a terminal state and cleanup is verified on EKS.
- [ ] Runtime/network enforcement claims are backed by runtime/resource/probe evidence.
- [ ] Metrics, logs and artifacts follow documented access/retention rules.
- [ ] Teardown is run and remaining resources/cost risks are explicitly reported.
- [ ] Cloud-specific assumptions remain isolated from the local development path.
