# Phase 08 — Metrics, Benchmark Lab, and Sanitized Exports

## Mission

Add operational metrics and reproducible benchmarks only after task execution and cleanup work. Measure trade-offs honestly; do not optimize the dashboard around impressive but unsupported numbers.

## Prerequisites

- Phases 04–07 are PASS or their environment limits are documented.
- All performance experiments run on an owned, disposable environment.

## Prometheus-compatible metrics

Implement bounded-cardinality metrics and document names/labels. At minimum:

- `startup_latency_seconds`: accepted request to sandbox-ready timestamp; separate cold/warm labels only when the distinction is real.
- `task_execution_seconds`: execution start/ready to terminal outcome.
- `cleanup_latency_seconds`: termination request to verified resource absence/terminal cleanup condition.
- `task_total`: counter with a bounded outcome label.
- `sandbox_active`: current active sandbox count.
- `resource_usage`: CPU/memory usage only when actual metrics are available from the selected stack.
- `security_test_total`: counter by bounded test ID/outcome category.

Do not use task IDs, tenant IDs, or arbitrary payload values as Prometheus labels. Add a scrape target and verify metrics are actually scraped. Use structured JSON logs with task/tenant/correlation IDs for high-cardinality event details instead.

## Benchmark experiments

Support the PRD's experiment definitions, where the environment can support them:

- **B1 Cold start:** no warm pool vs a zero-prewarmed pool, with matching image/command/node/namespace/load.
- **B2 Warm claim:** warm-pool claim under idle/modest concurrency; record pool size and refill state.
- **B3 Runtime comparison:** restricted baseline runtime vs gVisor-backed RuntimeClass with matching test image, command, limits and node.
- **B4 Cleanup:** normal exit vs timeout vs forced termination; measure request-to-verified-absence.
- **B5 Load envelope:** concurrency up to configured tenant limit; capture queueing, errors, resource usage and control-plane load.

Do not show an experiment as available if its prerequisites are absent. In particular, do not claim a gVisor comparison if the runtime is not really installed, or a warm-pool result if the upstream warm-pool path is not configured.

## Measurement protocol

1. Warm up first, then target at least **200 measured task starts per comparable configuration** as proposed by the PRD; document any reduction and why (for example, local resource/cost constraints).
2. Persist raw samples, not only percentiles. Preserve failures and timeouts.
3. Record run ID, start time, Git commit SHA, config hash, environment/cluster/runtime versions, node type, region if applicable, image digest, resource settings, concurrency and warm-pool size.
4. Report p50/p95/p99 only when sample size supports them, plus success rate, timeouts, failures and sample count.
5. Compare like-for-like runs; warn/reject comparisons with materially different environment/configuration.
6. Produce a summary plus raw CSV/JSON and a plotting/reproduction script. Store summary, raw data and environment manifest as one logical run bundle.

## Data model/API/UI

- Persist `BenchmarkRun` metadata and result reference; store raw observations and summaries separately from task metadata.
- Provide operator-only start/read routes consistent with the PRD (such as `POST /api/v1/benchmarks` and `GET /api/v1/benchmarks/{id}`).
- Exports must be sanitized and omit credentials, unapproved raw fields and disallowed tenant data.
- The Benchmark Lab UI must show configuration, environment, sample count, p50/p95/p99 where supported, failures, CPU/memory where observed, and export links.
- Label measured data with its environment/config hash. Never put placeholder metrics into live mode.

## Acceptance criteria

- [ ] Prometheus metrics are scraped and validated in the local deployment.
- [ ] Metric labels have bounded cardinality and avoid task/tenant IDs.
- [ ] At least one valid benchmark can be run end-to-end and reproduced from checked-in commands.
- [ ] Raw samples, config hash, Git SHA and environment metadata are saved with each run.
- [ ] Percentiles display sample count and failures/timeouts are not dropped.
- [ ] Unsupported comparisons are labelled; baseline vs gVisor/warm-pool claims are evidence-backed.
- [ ] JSON/CSV exports are documented and sanitized.
