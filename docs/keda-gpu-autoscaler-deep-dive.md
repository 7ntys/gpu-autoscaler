# KEDA GPU Autoscaler Deep Dive
## gRPC + Go + Control-Loop Internals (Main Product)

Last updated: 2026-02-13

---

## 1) What This Component Is

The core product in this repo is the Go service at:

- `app/scalers/keda-gpu-scaler`

It is a **KEDA External Scaler**:
- KEDA calls it over gRPC,
- it queries Prometheus,
- it evaluates policy across one or more metrics,
- it returns activity and metric values that KEDA/HPA uses to scale workloads.

---

## 2) Runtime Contract at a Glance

### Inputs
KEDA sends `ScaledObjectRef` metadata through gRPC method calls.

Main metadata keys parsed by this service:
- `prometheusUrl`
- `timeout`
- `policy` (`or`, `and`, `weighted`)
- `activationThreshold`
- `hysteresisPercent`
- `cooldownSeconds`
- `metric.<name>.query`
- `metric.<name>.weight`
- `metricName`
- `targetSize`

Parser implementation:
- `app/scalers/keda-gpu-scaler/internal/scaler/config.go:28`

### Outputs
The service returns:
- `IsActiveResponse.Result` from `IsActive`
- `GetMetricsResponse.MetricValues[]` from `GetMetrics`
- `GetMetricSpecResponse.MetricSpecs[]` from `GetMetricSpec`

gRPC methods implementation:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:54`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:264`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:209`

---

## 3) gRPC Surface and How KEDA Uses It

### `GetMetricSpec`
Code:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:209`

Behavior:
- reads `metricName` and `targetSize`,
- defaults to `gpu_external_metric` and `1` if absent.

Why it matters:
- tells KEDA/HPA which metric name to track and the target value to compare against.

### `IsActive`
Code:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:54`

Behavior:
1. parse metadata,
2. query all configured Prometheus metrics,
3. evaluate policy,
4. apply stateful hysteresis and cooldown,
5. return active/inactive.

Why it matters:
- activation gating helps avoid unnecessary scaling churn (especially with low baseline traffic).

### `GetMetrics`
Code:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:264`

Behavior:
1. parse metadata,
2. query Prometheus,
3. evaluate policy,
4. return rounded integer metric value.

Important detail:
- rounded at `math.Round` before conversion to int64:
  - `app/scalers/keda-gpu-scaler/internal/scaler/server.go:299`

### gRPC health endpoint
The service registers standard gRPC health:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:321`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:324`

This is why the Helm probe can use `grpc` health checks:
- `charts/autoscaler/templates/scaler-deployment.yaml:41`
- `charts/autoscaler/templates/scaler-deployment.yaml:46`

---

## 4) Server Lifecycle, Go Concurrency, and Shutdown

### Process bootstrap
Entrypoint:
- `app/scalers/keda-gpu-scaler/cmd/main.go:12`

Behavior:
- uses `ENV` for log format:
  - text/debug in dev,
  - JSON/info in non-dev.
- listens on `START_ADDR` (default `:8080`).

Relevant lines:
- `app/scalers/keda-gpu-scaler/cmd/main.go:14`
- `app/scalers/keda-gpu-scaler/cmd/main.go:25`
- `app/scalers/keda-gpu-scaler/cmd/main.go:27`

### Graceful shutdown
Signal handling:
- `app/scalers/keda-gpu-scaler/cmd/main.go:33`
- `app/scalers/keda-gpu-scaler/cmd/main.go:35`

Server stop on context cancel:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:327`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:329`

### Shared mutable state and lock scope
State is per ScaledObject key (`namespace/name`) in `states map[string]*state`.

Struct:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:26`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:37`

Mutex usage:
- lock is acquired only around state transition logic:
  - `app/scalers/keda-gpu-scaler/internal/scaler/server.go:104`
  - `app/scalers/keda-gpu-scaler/internal/scaler/server.go:105`

Good property:
- Prometheus network queries occur before lock acquisition, minimizing critical-section latency.

---

## 5) Metadata Parsing and Validation

Parser:
- `app/scalers/keda-gpu-scaler/internal/scaler/config.go:28`

### Validation behavior
- `prometheusUrl` required and must be `http://` or `https://`:
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:35`
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:40`
- policy defaults to `or` if invalid/absent:
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:49`
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:50`
- parses dynamic metric keys by prefix `metric.`:
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:66`

### Metric extraction format
Expected keys:
- `metric.<metricName>.query`
- `metric.<metricName>.weight`

Parsing logic:
- split into exactly 3 parts:
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:69`
- `query` required for each discovered metric:
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:84`
  - `app/scalers/keda-gpu-scaler/internal/scaler/config.go:113`

### Determinism
Metrics are sorted by name before conversion map -> slice:
- `app/scalers/keda-gpu-scaler/internal/scaler/config.go:101`
- `app/scalers/keda-gpu-scaler/internal/scaler/config.go:106`

This helps stable behavior and predictable debug traces.

---

## 6) Prometheus Query Pipeline

### Query client
Prometheus wrapper:
- `app/scalers/keda-gpu-scaler/internal/prom/prom.go:27`

It creates `prometheus/v1` API and executes instant queries with timeout:
- `app/scalers/keda-gpu-scaler/internal/prom/prom.go:46`
- `app/scalers/keda-gpu-scaler/internal/prom/prom.go:53`

### Result handling
Supported types:
- vector -> first sample,
- scalar -> scalar value.

No data behavior:
- empty vector returns sentinel `ErrNoData`:
  - `app/scalers/keda-gpu-scaler/internal/prom/prom.go:65`
  - `app/scalers/keda-gpu-scaler/internal/prom/prom.go:25`

### Integration into scaler
Scaler maps `ErrNoData` to numeric zero, not hard error:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:251`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:252`

Hard Prometheus errors bubble up and fail the gRPC call.

### Querying multiple metrics
Current implementation is sequential:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:232`

Implication:
- total method latency is sum of each metric query latency (bounded by per-query timeout).

---

## 7) Policy Engine Mechanics

Policy evaluation:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:176`

Internal accumulators:
- `anyAbove`, `allAbove`, `Score`, `MaxValue`.

### `or`
Active if any metric value > activation threshold:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:192`

### `and`
Active if all metric values > activation threshold:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:194`

### `weighted`
Active if `sum(weight * value)` > activation threshold:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:197`

### Metric returned to KEDA
- weighted -> `Score`,
- non-weighted -> `MaxValue`.

See:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:75`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:293`

---

## 8) Stateful Activation: Hysteresis + Cooldown

### State model
State fields:
- `active`,
- `value`,
- `transition`.

Definition:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:26`

### Hysteresis thresholds
Computed only when threshold != 0 and hysteresis > 0:
- `thrUp = T * (1 + h)`
- `thrDown = T * (1 - h)` with floor at 0.

Code:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:116`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:120`

### Cooldown gating
State transition only applied if cooldown elapsed:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:137`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:143`

### Floating-point guard
Approx comparisons with tolerance:
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:162`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go:169`

---

## 9) Helm Wiring: How Metadata Reaches gRPC

ScaledObject template:
- `charts/autoscaler/templates/scaledobjects.yaml:17`

It injects external trigger metadata fields used by parser:
- `prometheusUrl`: line 21,
- `timeout`: line 22,
- `policy`: line 24,
- `activationThreshold`: line 25,
- `hysteresisPercent`: line 26,
- `cooldownSeconds`: line 27,
- metric query/weight loop: lines 29-33,
- `metricName`: line 36,
- `targetSize`: line 37.

Default values source:
- `charts/autoscaler/values.yaml:41`
- `charts/autoscaler/values.yaml:42`
- `charts/autoscaler/values.yaml:43`
- `charts/autoscaler/values.yaml:44`
- `charts/autoscaler/values.yaml:158`
- `charts/autoscaler/values.yaml:161`
- `charts/autoscaler/values.yaml:165`

---

## 10) Tests: What Is Actually Verified

### Prometheus client tests
File:
- `app/scalers/keda-gpu-scaler/internal/prom/prom_test.go`

Covered:
- vector parse (`85.5`),
- scalar parse (`42`),
- no-data sentinel,
- HTTP error,
- timeout.

### Scaler server tests
File:
- `app/scalers/keda-gpu-scaler/internal/scaler/server_test.go`

Covered:
- active/inactive threshold behavior,
- missing URL error,
- no-data -> inactive/zero,
- weighted score behavior,
- `GetMetricSpec` defaults and override,
- `GetMetrics` rounding behavior,
- hysteresis transitions,
- cooldown transitions.

Hysteresis test uses `hysteresisPercent = "0.1"`:
- `app/scalers/keda-gpu-scaler/internal/scaler/server_test.go:359`

This is important for interpreting config units (see risk notes).

---

## 11) Critical Correctness and Design Notes

These are the most important technical points to understand before interview.

### 11.1 `and` policy transition mismatch in `IsActive`
First call sets initial state from full policy result:
- `state.active = res.Active` at `server.go:110`.

Later transitions use `val` vs threshold where `val` for non-weighted is `MaxValue`:
- `server.go:74`
- `server.go:78`
- `server.go:126`

For `and`, using max value is not equivalent to "all metrics above threshold". This can produce wrong transitions after initialization.

### 11.2 Hysteresis unit ambiguity (`10` vs `0.1`)
Formula expects `h` as ratio, not percent integer:
- `thrUp = T * (1 + h)` at `server.go:119`.

With `h=10`, `thrUp = 11*T`; `thrDown` becomes negative and clamped to 0.
Default values currently set `"10"`:
- `charts/autoscaler/values.yaml:43`

Test uses `"0.1"`:
- `server_test.go:359`.

### 11.3 Empty metric set accepted
If no `metric.*.query`, parser returns success with empty metrics list.
This is tolerated by tests:
- "missing metric definition returns zero without error":
  - `server_test.go:296`.

Operational impact:
- `or` policy => inactive with 0,
- `and` policy => vacuously true in current evaluation semantics.

### 11.4 Weighted policy uses raw metric units
Weighted sum is direct arithmetic on raw values:
- `server.go:189`.

If metric scales differ (for example GPU% vs Kafka lag count), the larger numeric domain dominates unless PromQL normalizes.

### 11.5 Unused env vars in scaler Deployment
Helm injects:
- `PROMETHEUS_URL`, `ACTIVATION_THRESHOLD`, `HYSTERESIS_PERCENT`, `COOLDOWN_SECONDS`:
  - `charts/autoscaler/templates/scaler-deployment.yaml:31`
  - `charts/autoscaler/templates/scaler-deployment.yaml:38`

Current binary reads only:
- `ENV`, `START_ADDR`:
  - `cmd/main.go:14`
  - `cmd/main.go:25`.

Actual runtime config comes from ScaledObject metadata, not these env vars.

### 11.6 gRPC smoke utility is partially outdated
Smoke client sends `query` metadata key:
- `tests/grpc-smoke/main.go:46`.

Current parser expects `metric.<name>.query`:
- `config.go:66`
- `config.go:84`.

So smoke tests are good for transport and method invocation, but not fully aligned with current metadata schema.

---

## 12) Practical Interview Narrative (Autoscaler Core)

Use this structure:

1. "I implemented a custom KEDA External Scaler in Go that queries Prometheus and computes a policy-based scaling signal."
2. "The service exposes `IsActive`, `GetMetrics`, and `GetMetricSpec` over gRPC, with health probes and graceful shutdown."
3. "I added control-loop stability using per-object state, hysteresis, and cooldown."
4. "I wrote unit tests for no-data behavior, timeout/error paths, policy math, and state transitions."
5. "I can also identify and prioritize hardening items, especially around policy correctness and metadata validation."

---

## 13) Hardening Plan for Production-Grade Reliability

### Priority 1 (correctness)
1. Fix `and` transition logic to derive transitions from full policy state, not max value.
2. Normalize hysteresis input to accept both `"10"` and `"0.1"` safely.
3. Reject empty metric sets during config parse.

### Priority 2 (operability)
1. Add structured request-level logs for gRPC methods (without leaking full PromQL).
2. Add internal scaler metrics:
   - query latency,
   - query error count,
   - active-state transition count.
3. Add bounded/evictable state map (TTL) to avoid unbounded growth.

### Priority 3 (performance and robustness)
1. Parallelize per-metric Prometheus queries (bounded concurrency).
2. Add optional fallback behavior for partial metric failures.
3. Add integration tests with real KEDA loop in CI.

---

## 14) Reference Map

### Core files
- `app/scalers/keda-gpu-scaler/cmd/main.go`
- `app/scalers/keda-gpu-scaler/internal/scaler/server.go`
- `app/scalers/keda-gpu-scaler/internal/scaler/config.go`
- `app/scalers/keda-gpu-scaler/internal/prom/prom.go`

### Tests
- `app/scalers/keda-gpu-scaler/internal/scaler/server_test.go`
- `app/scalers/keda-gpu-scaler/internal/prom/prom_test.go`
- `app/scalers/keda-gpu-scaler/tests/grpc-smoke/main.go`

### Deployment wiring
- `charts/autoscaler/templates/scaledobjects.yaml`
- `charts/autoscaler/templates/scaler-deployment.yaml`
- `charts/autoscaler/values.yaml`

---

If you want, the next step can be a **method-by-method mock interview drill** where I ask exactly how AWS interviewers tend to probe this kind of scaler and you answer in short form, then I tighten each answer.

