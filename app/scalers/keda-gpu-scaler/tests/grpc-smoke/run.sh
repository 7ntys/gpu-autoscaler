#!/usr/bin/env bash
set -euo pipefail

# Simple wrapper to run the gRPC smoke client with sensible defaults.

ADDR=${ADDR:-localhost:8080}
PROM=${PROM:-}
QUERY=${QUERY:-}
METRIC=${METRIC:-gpu_external_metric}
TARGET=${TARGET:-1}
THRESHOLD=${THRESHOLD:-0}
TIMEOUT=${TIMEOUT:-5}
NAME=${NAME:-smoke-scaler}
NS=${NS:-default}
SPEC_ONLY_FLAG=${SPEC_ONLY_FLAG:-}

cd "$(dirname "$0")"

if [[ ! -f go.sum ]]; then
  echo "go.sum not found – running 'go mod tidy' to fetch deps..."
  # Use a local module/cache directory if caller provided; otherwise default Go settings.
  ${GOMODCACHE:+export GOMODCACHE="$GOMODCACHE"}
  go mod tidy
fi

if [[ -n "$PROM" ]] && [[ ! "$PROM" =~ ^https?:// ]]; then
  PROM="http://$PROM"
fi

echo "Building and running gRPC smoke client..."
echo " - addr:      $ADDR"
echo " - prom:      ${PROM:-<none>}"
echo " - query:     ${QUERY:-<none>}"
echo " - metric:    $METRIC"
echo " - target:    $TARGET"
echo " - threshold: $THRESHOLD"
echo " - timeout:   $TIMEOUT"
echo " - name/ns:   $NAME/$NS"

SPEC_ONLY_ARG=""
if [[ -n "$SPEC_ONLY_FLAG" ]]; then
  SPEC_ONLY_ARG="-spec-only"
fi

exec go run . \
  -addr "$ADDR" \
  -prom "$PROM" \
  -query "$QUERY" \
  -metric "$METRIC" \
  -target "$TARGET" \
  -threshold "$THRESHOLD" \
  -timeout "$TIMEOUT" \
  -name "$NAME" \
  -ns "$NS" \
  $SPEC_ONLY_ARG
