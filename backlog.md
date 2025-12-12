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

## AUTOSCALER-4 — Hybrid GPU + Demand Logic [DONE]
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

## AUTOSCALER-5 — Tooling & CI Pipeline [TO BE DETERMINED]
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

## AUTOSCALER-7 — Observability Dashboards [DONE]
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

## AUTOSCALER-8 — Benchmarks & Report [DONE]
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

## AUTOSCALER-9 — Local Observability Stack [DONE]
- **Context**: Provide a zero‑GPU, cross‑platform (incl. Mac M1) way to run Prometheus/Grafana locally and generate synthetic metrics to exercise the scaler.
- **Scope**:
  - Add `docker-compose` with Prometheus + Grafana + (optional) Pushgateway.
  - Supply Prometheus config scraping itself and exposing simple test queries (e.g., `vector(42)`) and a synthetic exporter job.
  - Include a convenience script to bring the stack up/down and a minimal dashboard.
- **Acceptance**:
  - `docker compose up -d` exposes Prometheus at `http://localhost:9090` and Grafana at `http://localhost:3000`.
  - Queries like `42`, `vector(1)`, synthetic metrics are readable.
- **Dependencies**: AUTOSCALER-1.
- **Notes**: DCGM Exporter won’t run on Mac; use synthetic metrics or Pushgateway for local tests.

## AUTOSCALER-10 — Local Kafka + Flink Sandbox
- **Context**: Stand up a small demand stack to prototype “backlog/lag” signals without a full cluster.
- **Scope**:
  - Add `docker-compose` with Kafka (single broker) and Flink (jobmanager + taskmanager).
  - Provide a sample Flink job (or Python producer) that writes/reads a topic to create controllable lag.
  - Document ports and quick commands to produce load.
- **Acceptance**:
  - Kafka topic can be produced/consumed locally; Flink UI is reachable.
  - A script can increase/decrease lag on demand.
- **Dependencies**: none.
- **Notes**: Keep ARM64‑friendly images; prefer Bitnami images for multi‑arch.

## AUTOSCALER-11 — Kind Cluster + KEDA Bootstrap [DONE]
- **Context**: End‑to‑end integration path on a local Kubernetes cluster.
- **Scope**:
  - Scripts to `kind create cluster --name autoscaler-dev` and install KEDA via Helm.
  - Deploy external scaler container and Service; configure RBAC minimally.
  - Provide `ScaledObject` manifest referencing the scaler using simple PromQL queries.
- **Acceptance**:
  - Fresh kind cluster comes up; KEDA and scaler pods are Ready.
  - `ScaledObject` reconciles and scaler gRPC endpoints are invoked by KEDA.
- **Dependencies**: AUTOSCALER-3, AUTOSCALER-9.
- **Notes**: Use synthetic Prometheus metrics instead of DCGM for kind.

## AUTOSCALER-12 — Synthetic GPU Metrics Generator
- **Context**: Emulate GPU utilization curves to validate scaling without real GPUs.
- **Scope**:
  - Add a tiny metrics generator (Go/Node) exporting a `/metrics` endpoint or pushing to Pushgateway.
  - Configurable patterns: steady, sine wave, spikes; TTL to simulate no‑data.
  - Wire Prometheus scrape config to ingest these metrics.
- **Acceptance**:
  - Prometheus shows generated series; KEDA scaler reads and reacts according to thresholds.
- **Dependencies**: AUTOSCALER-9, AUTOSCALER-11.
- **Notes**: Gate generator with an env var so it’s optional in demos.

## AUTOSCALER-13 — Helm Charts (Umbrella)
- **Context**: One command to deploy scaler + demo stack.
- **Scope**:
  - Create a `charts/` workspace: subcharts for scaler, synthetic metrics, optional Kafka/Flink, Prometheus/Grafana (or dependencies).
  - Values for dev vs demo; image tags and resources configurable.
- **Acceptance**:
  - `helm install autoscaler ./charts/autoscaler` deploys and becomes Ready on kind.
  - Scaling behavior observable via Grafana dashboard.
- **Dependencies**: AUTOSCALER-9, AUTOSCALER-11, AUTOSCALER-12.
- **Notes**: Keep manifests minimal; prefer upstream charts as dependencies where possible.

## AUTOSCALER-14 — Developer UX & Make Targets
- **Context**: Streamline local workflows so newcomers can run everything quickly.
- **Scope**:
  - Add `Makefile` targets: `run`, `test`, `lint`, `smoke`, `compose-up/down`, `kind-up/down`, `helm-install/uninstall`.
  - Wrap smoke tests (`tests/grpc-smoke/scenarios.sh`) and add environment checks.
- **Acceptance**:
  - `make smoke` runs end‑to‑end against local Prometheus and prints concise results.
  - `make kind-up && make helm-install` deploys the demo reliably.
- **Dependencies**: AUTOSCALER-3, AUTOSCALER-9, AUTOSCALER-11.
- **Notes**: Support ARM64 (Mac M1) and Linux; avoid platform‑specific tooling.

## AUTOSCALER-15 — Demand Signal Integration (Kafka Lag)
- **Context**: Introduce a real demand signal into the scaler logic for hybrid decisions.
- **Scope**:
  - Extend metadata to accept `demandQuery` (PromQL over Kafka exporter or custom metric) and combine with GPU query.
  - Add simple policies (AND/OR, weights) and a cooldown knob.
  - Tests for demand‑only and mixed scenarios; update docs.
- **Acceptance**:
  - Table‑driven tests pass for hybrid cases; smoke demo can toggle lag to affect scaling.
- **Dependencies**: AUTOSCALER-4, AUTOSCALER-10, AUTOSCALER-11.
- **Notes**: Start with PromQL lag (e.g., `kafka_consumergroup_lag`) to avoid bundling client libs.
