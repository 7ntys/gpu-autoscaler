#!/usr/bin/env bash
set -euo pipefail

# Automated scenarios to exercise the External Scaler with various PromQL queries.
# Requirements:
# - Scaler running locally (ENV=dev START_ADDR=:8080 go run ./cmd)
# - Prometheus endpoint. If PROM is unset and Docker is available, this script
#   will start a temporary prom container on localhost:9090.

ADDR=${ADDR:-localhost:8080}
PROM=${PROM:-http://localhost:9090}
METRIC=${METRIC:-gpu_external_metric}
TARGET=${TARGET:-1}
TIMEOUT=${TIMEOUT:-5}
NAME=${NAME:-smoke-scaler}
NS=${NS:-default}

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

maybe_start_prom() {
  if [[ -n "$PROM" ]]; then
    return
  fi
  if command -v docker >/dev/null 2>&1; then
    echo "PROM not provided. Attempting to start prom/prometheus:latest on :9090..."
    if docker ps --format '{{.Names}}' | grep -q '^autoscaler-prom$'; then
      echo "Prometheus container 'autoscaler-prom' already running."
    else
      docker run -d --rm --name autoscaler-prom -p 9090:9090 prom/prometheus:latest >/dev/null
      trap 'docker stop autoscaler-prom >/dev/null 2>&1 || true' EXIT
      # wait briefly for Prometheus to start
      sleep 2
    fi
    PROM="http://localhost:9090"
  else
    echo "PROM not set and Docker not available. Please set PROM=http://<prom-host>:9090"
    exit 1
  fi
}

ensure_deps() {
  pushd "$SCRIPT_DIR" >/dev/null
  if [[ ! -f go.sum ]]; then
    echo "go.sum not found – running 'go mod tidy' to fetch deps..."
    go mod tidy
  fi
  popd >/dev/null
}

run_case() {
  local title=$1
  local query=$2
  local threshold=$3
  echo
  echo "==== $title ===="
  PROM="$PROM" QUERY="$query" THRESHOLD="$threshold" ADDR="$ADDR" METRIC="$METRIC" TARGET="$TARGET" TIMEOUT="$TIMEOUT" NAME="$NAME" NS="$NS" \
    bash "$SCRIPT_DIR/run.sh" || true
}

echo "Address:   $ADDR"
echo "Metric:    $METRIC (target=$TARGET)"

maybe_start_prom

# Normalize PROM scheme if user provided it without http://
if [[ -n "$PROM" ]] && [[ ! "$PROM" =~ ^https?:// ]]; then
  PROM="http://$PROM"
fi
echo "Prometheus: ${PROM#http://}"

ensure_deps

echo
echo "Running GetMetricSpec only (no Prom required)"
SPEC_ONLY_FLAG=1 ADDR="$ADDR" METRIC="$METRIC" TARGET="$TARGET" TIMEOUT="$TIMEOUT" NAME="$NAME" NS="$NS" bash "$SCRIPT_DIR/run.sh" || true

# Active/inactive using scalar literals (no scrape targets needed)
run_case "Active (42 > 10) using scalar literal" '42' 10
run_case "Inactive (1 <= 10) using scalar literal" '1' 10

# Active/inactive using vector() (instant vector)
run_case "Active (vector(42) > 10)" 'vector(42)' 10
run_case "Inactive (vector(1) <= 10)" 'vector(1)' 10

# No data case mapped to stable responses
run_case "No data (empty vector) -> inactive/0" 'up{job="does_not_exist"}' 1

# Valid scalar() usage on a vector
run_case "scalar(vector(42)) valid usage" 'scalar(vector(42))' 10

# Invalid PromQL to demonstrate error path
run_case "Invalid PromQL (scalar(42)) -> error expected" 'scalar(42)' 10

echo
echo "All scenarios executed. Review outputs above."
