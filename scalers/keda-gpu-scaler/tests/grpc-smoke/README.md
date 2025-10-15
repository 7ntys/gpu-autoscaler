GRPC Smoke Tests

This folder contains a small gRPC client to exercise the External Scaler server locally.

Prerequisites
- Go 1.21+
- The scaler running locally: from `scalers/keda-gpu-scaler/` run
  `ENV=dev START_ADDR=:8080 go run ./cmd`

Quick Start
- In a new terminal:
  - From repo root: `cd scalers/keda-gpu-scaler/tests/grpc-smoke`
    - or from this folder: `cd grpc-smoke`
  - First time only (to fetch deps): `go mod tidy`
  - Then: `bash run.sh` (uses defaults: addr localhost:8080, metricName gpu_external_metric)

Run All Scenarios
- `bash scenarios.sh` will run a suite of queries automatically:
  - GetMetricSpec only
  - Active/inactive using scalar literals and vector()
  - No-data case
  - Valid scalar(vector(...))
  - Invalid PromQL to show error path
- If `PROM` is not set and Docker is available, the script will start a temporary Prometheus on `localhost:9090` automatically.

Flags (run `go run . -h` for all)
- `-addr`: gRPC address (default `localhost:8080`)
- `-prom`: Prometheus base URL (required for IsActive/GetMetrics)
- `-query`: PromQL query (required for IsActive/GetMetrics)
- `-threshold`: activation threshold (default 0)
- `-metric`: metric name for KEDA (default `gpu_external_metric`)
- `-target`: target size for KEDA metric (default 1)
- `-timeout`: Prometheus client timeout seconds (default 5)

Notes
- If Prometheus is not reachable, IsActive/GetMetrics will return an error as surfaced by the server.
- You can still validate GetMetricSpec without a Prometheus endpoint by omitting `-prom`/`-query`.
- If you see a "missing go.sum entry" error, run `go mod tidy` in `tests/grpc-smoke/` (the script now does this automatically if `go.sum` is absent).
