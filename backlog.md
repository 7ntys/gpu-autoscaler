# Project Backlog

## AUTOSCALER-1 — Dev Environment Bootstrap [DONE]
- **Context**: Start the Go module for the external scaler and document how to run it locally so future tasks can build on a runnable binary.
- **Scope**:
  - Initialize `go.mod` inside `scalers/keda-gpu-scaler/` with correct module path and dependencies.
  - Implement minimal `cmd/main.go` that wires the gRPC server skeleton (no business logic yet).
  - Update `readme.md` with a “Getting Started” subsection describing `go run ./cmd` usage and required env vars (`START_ADDR` placeholder).
- **Acceptance**:
  - `go run ./cmd` succeeds from `scalers/keda-gpu-scaler/` and logs listening address.
  - README changes render correctly in Markdown preview.
- **Dependencies**: none.
- **Notes**: Capture any manual steps needed (e.g. exporting `START_ADDR`) to feed future automation.

## AUTOSCALER-2 — Prometheus/DCGM Wrapper [DONE]
- **Context**: Provide an internal package that fetches GPU metrics required by the scaler while handling transient query errors.
- **Scope**:
  - Create `internal/prom` with configurable Prometheus client and queries for GPU utilization and memory usage.
  - Support timeout and endpoint configuration via struct or functional options.
  - Add unit tests using `httptest.Server` covering success, malformed JSON, timeout/error responses.
- **Acceptance**:
  - `go test ./internal/prom` passes without flakes.
  - Wrapper surfaces errors with actionable messages and does not panic on missing fields.
- **Dependencies**: AUTOSCALER-1 (module skeleton).
- **Notes**: Define PromQL in constants for reuse; prepare for future addition of demand metrics.

## AUTOSCALER-3 — gRPC Scaler Skeleton [DONE]
- **Context**: Implement the KEDA external scaler interface with stubbed logic to unblock integration tests and manual smoke tests.
- **Scope**:
  - Implement `internal/scaler` with gRPC server, `IsActive`, `GetMetrics`, `GetMetricSpec`.
  - Use static responses with TODOs for real metrics while keeping request validation in place.
  - Add tests in `internal/scaler/server_test.go` covering happy path and invalid metadata.
- **Acceptance**:
  - `go test ./internal/scaler` passes.
  - `go run ./cmd` exposes gRPC endpoint responding with stubbed data (validated via unit test or manual script).
- **Dependencies**: AUTOSCALER-1.
- **Notes**: Ensure interface matches KEDA proto expectations for smooth upgrade to real logic.

## AUTOSCALER-4 — Hybrid GPU + Demand Logic
- **Context**: Replace stubs with production logic combining Prometheus GPU metrics and demand indicators like Kafka lag.
- **Scope**:
  - Integrate `internal/prom` and future demand client into scaler; compute replica recommendations with hysteresis/cooldown knobs.
  - Extend metadata parsing (thresholds, topic names) with validation.
  - Expand table-driven tests to cover GPU-only, demand-only, and hybrid scenarios including edge cases (NaN, missing metadata, error bubbling).
- **Acceptance**:
  - All scaler tests pass with coverage over new branches.
  - Logic returns predictable scale decisions for fixture scenarios.
- **Dependencies**: AUTOSCALER-2, AUTOSCALER-3.
- **Notes**: Document default thresholds and tuning knobs for operators.

## AUTOSCALER-5 — Tooling & CI Pipeline
- **Context**: Automate validation to keep the project shippable and reduce manual regression risk.
- **Scope**:
  - Add Make targets (build, test, lint) at repo root or `scalers/keda-gpu-scaler/`.
  - Configure CI (GitHub Actions or similar) running `go test ./...`, `gofmt`, and `docker build -t autoscaler:dev .`.
  - Provide local helper scripts mirroring CI commands.
- **Acceptance**:
  - CI pipeline runs successfully on branch PRs.
  - Local `make test` and `make build` complete without manual tweaks.
- **Dependencies**: AUTOSCALER-1 through AUTOSCALER-4 (tests rely on implemented logic).
- **Notes**: Consider caching Go modules/container layers for faster feedback.

## AUTOSCALER-6 — Kubernetes Demo Manifests
- **Context**: Deliver a reproducible deployment stack for experimentation on `kind` or lab clusters.
- **Scope**:
  - Author Helm chart or kustomize overlays covering scaler deployment, DCGM exporter, Prometheus, Kafka-lite stack, and sample workload.
  - Document deployment steps and teardown (`kind create cluster`, apply manifests).
  - Ensure KEDA `ScaledObject` references the scaler service with correct trigger metadata.
- **Acceptance**:
  - Fresh `kind` cluster deploys successfully following documented steps.
  - Workload pods scale in response to synthetic load.
- **Dependencies**: AUTOSCALER-4 (requires functioning scaler logic).
- **Notes**: Version manifests; consider using `charts/` directory for future releases.

## AUTOSCALER-7 — Observability Dashboards
- **Context**: Provide visibility into GPU utilization, demand signals, and scaler behavior for tuning and demos.
- **Scope**:
  - Build Grafana dashboards (JSON) highlighting GPU metrics, backlog, and replica counts.
  - Add documentation on importing dashboards and required data sources.
  - Optionally include alerting rules for abnormal conditions (idle GPU with demand).
- **Acceptance**:
  - Dashboards render correctly against Prometheus data in demo environment.
  - Docs include screenshots or sample queries for verification.
- **Dependencies**: AUTOSCALER-6 (needs Prometheus data pipeline).
- **Notes**: Store dashboard JSON under `docs/dashboards/` to keep version control diffs manageable.

## AUTOSCALER-8 — Benchmarks & Report
- **Context**: Validate system goals with quantitative experiments and share findings with stakeholders.
- **Scope**:
  - Design workloads (batch + streaming) with scripts to generate consistent load.
  - Collect metrics (latency, throughput, GPU util) for CPU-only, GPU-only, and hybrid scaling.
  - Produce analysis in `docs/benchmarks.md` or notebook with charts and narrative.
- **Acceptance**:
  - Benchmark artifacts reproducible via documented commands.
  - Report clearly compares strategies and highlights trade-offs.
- **Dependencies**: AUTOSCALER-4, AUTOSCALER-6, AUTOSCALER-7.
- **Notes**: Capture open questions and follow-up experiments for future backlog grooming.
