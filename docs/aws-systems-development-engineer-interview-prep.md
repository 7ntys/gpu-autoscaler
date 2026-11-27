# GPU Autoscaler Project
## Comprehensive Technical Briefing and AWS Systems Development Engineer Interview Prep

Last updated: 2026-02-13

---

## Table of Contents
1. Executive Summary
2. 30-Second, 2-Minute, and 5-Minute Versions
3. Problem Statement and Why This Exists
4. End-to-End Architecture
5. Repository and Component Map
6. Deep Dive: KEDA External GPU Scaler (Go)
7. Deep Dive: Inference Pipeline (Producer, Kafka Worker, Triton)
8. Deep Dive: Benchmark Tool
9. Deep Dive: Helm Chart and Kubernetes Deployment
10. Deep Dive: Dashboard and Operational UX
11. Deep Dive: Infrastructure as Code (Terraform for GKE)
12. Observability and Operations Model
13. Reliability, Availability, Performance, and Cost Tradeoffs
14. Security and Sovereign-Cloud Relevance (ESC alignment)
15. Known Gaps, Risks, and Technical Debt
16. Concrete Improvement Plan (30/60/90 days)
17. Interview Question Bank with Model Answers
18. Behavioral Stories (STAR format)
19. Whiteboard and Design Discussion Prompts
20. Questions You Can Ask the Interviewer
21. Command and Troubleshooting Cheat Sheet

---

## 1) Executive Summary

This project is a Kubernetes autoscaling platform for GPU-oriented inference workloads. The core idea is to scale using real workload pressure and accelerator utilization, not CPU only.

At its center is a custom KEDA external scaler in Go that:
- reads Prometheus metrics (for example GPU utilization and Kafka lag),
- combines multiple signals using configurable policies (`or`, `and`, `weighted`),
- exposes scale metrics to KEDA over gRPC,
- adds stability controls (hysteresis, cooldown) to reduce flapping.

Around this scaler, the repo includes:
- an inference data plane (producer -> Kafka -> worker -> Triton),
- benchmark tooling for reproducible load tests,
- Helm deployment artifacts,
- Terraform for GKE infrastructure,
- dashboards and APIs for day-2 operations.

The project demonstrates both "build software" and "operate systems" skills, which maps well to AWS Managed Operations expectations.

---

## 2) 30-Second, 2-Minute, and 5-Minute Versions

### 30-second version
I built a GPU-aware autoscaling platform on Kubernetes. Instead of scaling from CPU only, it uses a custom KEDA external scaler that evaluates Prometheus metrics like GPU utilization and Kafka lag. It supports policy-based multi-metric decisions, plus hysteresis and cooldown to improve scaling stability. The repo also includes deployment automation, observability, and benchmark tooling.

### 2-minute version
The system has two planes. In the data plane, a producer sends inference requests to Kafka, a worker consumes and calls Triton, and results are emitted back. In the control plane, Prometheus scrapes GPU and workload metrics, and a Go-based external scaler is polled by KEDA through gRPC. The scaler parses ScaledObject metadata, queries multiple PromQL expressions, computes a metric with `or`, `and`, or `weighted` logic, and returns activity and metric values to KEDA so HPA can scale deployments.

I included stability controls: stateful activity per scaled object, hysteresis thresholds, and cooldown windows. I also added unit tests for policy behavior, no-data handling, timeout/error paths, hysteresis, and cooldown. Deployment is done via an umbrella Helm chart with environment overlays and Terraform for GKE.

### 5-minute version
The project starts from a practical issue: GPU workloads do not correlate well with CPU/memory, so native HPA signals can react late or poorly under burst. The solution is a custom external scaler that turns business-relevant and accelerator-relevant metrics into a single scaling signal.

Technically, the scaler implements KEDA's gRPC interface (`IsActive`, `GetMetrics`, `GetMetricSpec`) and accepts dynamic metadata from ScaledObjects. It validates Prometheus endpoint configuration, parses all `metric.<name>.query` entries plus optional weights, queries Prometheus with timeout control, and computes policy output. For weighted mode, it computes `score = sum(weight_i * value_i)`. `GetMetrics` returns an integer metric value, and `IsActive` tracks state across polls, applying hysteresis and cooldown to suppress oscillation.

Operationally, the repo includes:
- benchmark CLI for repeatable scenario testing and result export,
- Helm chart for deploying scaler + worker + Triton + ScaledObjects + DCGM exporter + observability dependencies,
- Terraform for private GKE cluster with spot pools, autoscaling GPU nodes, NAT, Workload Identity, and Artifact Registry,
- dashboard APIs for pods, events, KEDA status, and simple load controls.

In an interview, position this as an operations-driven engineering project where the goal is availability and performance under variable load, with instrumentation and runbook-friendly diagnostics.

---

## 3) Problem Statement and Why This Exists

### Problem
GPU workloads are often bursty and queue-driven. CPU usage may remain low while:
- GPU is saturated,
- queue lag is growing,
- latency is degrading.

### Consequence
Scaling by CPU alone can cause:
- delayed scale-up,
- high tail latency,
- expensive idle GPU reservation when overprovisioned.

### Project objective
Use hybrid signals (accelerator + demand) to:
- improve scaling responsiveness,
- stabilize latency under burst,
- improve GPU utilization efficiency.

---

## 4) End-to-End Architecture

### Data plane
1. Producer generates inference requests and publishes to Kafka.
2. Kafka worker consumes requests.
3. Worker sends inference calls to Triton.
4. Results are published to output topic.

### Control plane
1. Prometheus scrapes relevant metrics (GPU, Kafka, deployment state).
2. KEDA polls custom external scaler via gRPC.
3. Scaler queries Prometheus, evaluates policy, returns metric/activity.
4. KEDA drives HPA and replica count.

### Main control loop frequency
- Determined by ScaledObject polling interval (chart defaults include 15s and 30s for worker/triton ScaledObjects).

---

## 5) Repository and Component Map

### Core paths
- `app/scalers/keda-gpu-scaler/`: custom KEDA external scaler (Go).
- `app/workloads/inference/`: producer, worker, Triton, Kafka manifests.
- `app/benchmark/`: load + metrics benchmark CLI.
- `charts/autoscaler/`: umbrella Helm chart.
- `observability/dashboards/`: Grafana dashboard JSON.
- `dashboard/`: Next.js ops dashboard and API routes.
- `infra/gke/`: Terraform for GKE networking/cluster/registry/identity.

### Interview point
This is not just "an autoscaler service". It is a full operating environment: control logic, workload, deployment, observability, and infra automation.

---

## 6) Deep Dive: KEDA External GPU Scaler (Go)

### Entrypoint and runtime behavior
- Main process in `app/scalers/keda-gpu-scaler/cmd/main.go`.
- Uses `ENV` to choose log format (text debug in dev, JSON info in prod style).
- Binds gRPC server on `START_ADDR` (default `:8080`).
- Handles graceful shutdown via signal + context cancellation.

### KEDA gRPC methods implemented
- `IsActive`: decide if scaler should be active.
- `GetMetrics`: return current metric value for HPA calculations.
- `GetMetricSpec`: expose metric name + target to KEDA.

### Metadata parsing model
Input is ScaledObject trigger metadata. Key behavior:
- `prometheusUrl` is required and URL scheme must be `http`/`https`.
- Optional `promURL` alias is accepted.
- Metrics are discovered dynamically from keys `metric.<name>.query`.
- Optional `metric.<name>.weight` supported.
- Policy defaults to `or` unless explicitly set to `or|and|weighted`.

### Policy engine semantics
Given metric values `v_i` and threshold `T`:
- `or`: active if any `v_i > T`.
- `and`: active if all `v_i > T`.
- `weighted`: active if `sum(w_i * v_i) > T`.

Metric returned to KEDA:
- weighted policy: score,
- non-weighted policies: max metric value.

### Stability logic
The scaler stores state per `namespace/name` of ScaledObject.
For each poll:
- computes upper/lower threshold with hysteresis,
- evaluates next active state,
- enforces cooldown before allowing state transitions.

This helps reduce rapid toggle behavior when metric values hover around threshold.

### Prometheus query behavior
- Each metric query is executed with timeout.
- Empty query result maps to `ErrNoData`.
- In scaler integration, no-data becomes value `0` and no hard error.
- Hard Prometheus errors are returned upward.

### Tests currently present
- Scaler tests cover:
  - active/inactive thresholding,
  - weighted policy,
  - no-data handling,
  - hysteresis transitions,
  - cooldown transitions.
- Prometheus client tests cover:
  - vector and scalar result types,
  - empty result behavior,
  - HTTP errors and timeout.

### Strong interview talking points
- Policy abstraction enables per-workload scaling behavior without code changes.
- Statefulness in `IsActive` is key for control-loop stability.
- No-data behavior is intentionally conservative (inactive/zero instead of crash).
- External scaler pattern decouples scale logic from workload implementation.

---

## 7) Deep Dive: Inference Pipeline (Producer, Kafka Worker, Triton)

### Producer
- Generates synthetic inference payloads at configurable RPS patterns:
  - constant,
  - ramp-up,
  - burst,
  - sine.
- Uses async Kafka producer and periodic progress logs.

### Kafka worker
- Consumer group reads input topic.
- For each request:
  - parse JSON payload,
  - call Triton client,
  - emit result with latency and confidence fields.

### Triton client in current code
- Establishes gRPC connection to Triton endpoint.
- Input validation expects tensor size `3*224*224`.
- Actual inference call is currently mocked/simulated in code path, with comment showing intended real Triton proto integration.

### Important practical note for interview honesty
The control-plane autoscaler logic is the most production-like part. Parts of the data-plane inference call path are intentionally still in prototype form and should be described that way.

---

## 8) Deep Dive: Benchmark Tool

### Purpose
Provide reproducible benchmark scenarios to compare scaling strategies and system behavior under controlled load.

### Main capabilities
- Scenario config from YAML or CLI overrides.
- Warmup, load, cooldown phases.
- HTTP load generation with multiple patterns.
- Prometheus metric collection at interval.
- Exports:
  - JSON (full run data),
  - CSV (timeseries),
  - Markdown summary.

### Why this matters in interview
- Shows performance engineering discipline.
- Shows ability to quantify impact, not just deploy a component.
- Supports "operate and improve" model expected in managed operations teams.

---

## 9) Deep Dive: Helm Chart and Kubernetes Deployment

### Chart scope
Umbrella chart deploys:
- scaler deployment/service,
- triton deployment/service (+ optional model config),
- kafka worker deployment/service,
- ScaledObjects,
- DCGM exporter DaemonSet/service,
- optional dependencies (KEDA, Prometheus, Grafana).

### Scaling config flow
Values file -> rendered ScaledObject metadata -> scaler parses metadata -> computes metric.

### Key interview strengths
- Clear separation of environment values from templates.
- KEDA trigger metadata is explicit and auditable.
- Built-in probes for scaler and Triton.

### Known deployment consistency considerations
- There are some value/template and environment naming drifts in repo docs/manifests.
- Treat this as normal project evolution and explain how you would standardize with CI validations.

---

## 10) Deep Dive: Dashboard and Operational UX

### What exists
Next.js app with API routes that interact with Kubernetes API:
- status of pods/deployments,
- KEDA ScaledObject and HPA snapshots,
- recent events,
- pod logs,
- load toggle by changing producer deployment scale.

### Operational value
- Fast day-2 visibility for demos and troubleshooting.
- Useful for triage when you need quick system-state context.

### Important caveat
Current API routes are strongly tied to specific release naming/namespace assumptions. In production, this should be parameterized.

---

## 11) Deep Dive: Infrastructure as Code (Terraform for GKE)

### Infra elements provisioned
- Required APIs.
- Dedicated VPC/subnet with secondary ranges.
- Cloud Router + NAT (private node egress).
- Private GKE cluster.
- Default node pool and autoscaling GPU node pool.
- Artifact Registry repository + cleanup policies.
- Workload Identity service account and IAM bindings.

### Cost posture in code
- Spot instances enabled for pools.
- GPU pool can scale to zero.
- Minimal logging/monitoring components enabled in cluster settings.

### Security posture in code
- Private nodes enabled.
- Workload Identity enabled.
- Private Google access on subnet.

### Interview framing
This shows platform engineering concerns beyond application code: network topology, identity model, image supply, and cost-aware design.

---

## 12) Observability and Operations Model

### Metrics ecosystem
- GPU metrics: DCGM exporter.
- Cluster/workload metrics: Prometheus/Kube metrics.
- Kafka lag as demand indicator.
- Scaler values surfaced through KEDA/HPA pipeline.

### Typical diagnostics chain
1. Is Prometheus reachable and returning query results?
2. Is external scaler healthy and receiving metadata?
3. Is KEDA creating/updating HPA?
4. Is HPA updating replica targets?
5. Are workload pods schedulable and healthy?

### Operational SOP mindset
For each failure mode, maintain:
- detection signal,
- quick triage steps,
- rollback/mitigation action,
- long-term corrective action.

---

## 13) Reliability, Availability, Performance, and Cost Tradeoffs

### Reliability controls implemented
- cooldown + hysteresis in scaler activity state.
- gRPC probes and graceful shutdown in scaler.
- unit tests for key control loop behaviors.

### Availability concerns to discuss
- single scaler replica by default can be an SPOF (operationally manageable but worth hardening).
- dependence on Prometheus availability and query quality.

### Performance controls to discuss
- policy-driven scaling improves response to burst if metrics are correct.
- benchmark tool enables objective latency/throughput tracking.

### Cost controls to discuss
- scale-to-zero GPU pool on GKE.
- spot usage in Terraform.
- explicit resource requests/limits in manifests and chart.

---

## 14) Security and Sovereign-Cloud Relevance (ESC Alignment)

Even though this project is not an AWS service implementation, it maps to ESC role themes:

### Relevant patterns
- Infrastructure as code and repeatable environments.
- operational controls around availability and performance.
- metrics-driven automation and runbook-style troubleshooting.
- private networking + identity integration concepts.

### ESC-aligned language you can use
- data residency awareness,
- strict boundary control between control/data planes,
- least privilege and auditable automation,
- production readiness through SOPs and on-call observability.

---

## 15) Known Gaps, Risks, and Technical Debt

Be explicit in interview: precision and honesty increase credibility.

### Functional/logic risks
1. `and` policy behavior can drift in `IsActive` once state exists, because transitions are based on derived single value, not full policy result each time.
2. Hysteresis input unit can be misconfigured:
   - code expects fractional form (example `0.1`),
   - common config/docs use `10` for 10%, which changes behavior drastically.
3. Missing metrics + `and` policy is an edge case that can produce incorrect active behavior.

### Data-plane consistency risks
1. Producer payload size (`3*64*64`) differs from worker inference expectation (`3*224*224`), causing inference errors.
2. Triton client path is currently simulated, not full model infer gRPC implementation.
3. Namespace assumptions differ across manifests (`default` vs `inference`) in some files.

### Chart/repo consistency risks
1. Some docs and Make targets reference files/paths that are not present in current tree.
2. Some chart templates do not consistently use global image registry helper patterns.

### Test/verification constraint in this environment
- Full `go test ./...` could not be executed here because module downloads were blocked by network policy (`proxy.golang.org` resolution failure).

---

## 16) Concrete Improvement Plan (30/60/90 days)

### First 30 days
1. Fix scaling logic correctness:
   - re-evaluate policy directly for each `IsActive` call,
   - normalize hysteresis input (support both `10` and `0.1` semantics safely).
2. Enforce config validation:
   - reject empty metric sets,
   - validate namespace/name metadata paths.
3. Align namespaces and release-name assumptions in manifests and dashboard APIs.

### 31-60 days
1. Replace simulated Triton infer with real proto client.
2. Unify producer payload contract with model input shape.
3. Add integration tests:
   - external scaler + fake Prometheus + KEDA smoke in CI.

### 61-90 days
1. Add resilience features:
   - scaler HA deployment (>=2 replicas),
   - query result caching and degraded-mode behavior.
2. Harden observability:
   - alert rules for scaler query failures, HPA divergence, and lag growth.
3. Standardize SOP/runbook docs for on-call.

---

## 17) Interview Question Bank with Model Answers

### Architecture and Design

#### Q1. Why did you build a custom external scaler instead of using standard HPA metrics?
Because GPU and queue pressure were the real constraints. HPA on CPU misses saturation and lag growth in this workload type. External scaler let me combine Prometheus signals into a domain-specific control signal.

#### Q2. How does your scaler decide to scale?
It parses metric queries and policy from ScaledObject metadata, queries Prometheus, computes policy (`or`, `and`, or weighted score), returns active state and metric value to KEDA, and KEDA drives HPA.

#### Q3. How do you prevent flapping?
State is persisted per scaled object key. I apply hysteresis thresholds and cooldown windows before allowing active/inactive transitions.

#### Q4. What happens when Prometheus returns no data?
No-data maps to zero value and inactive behavior instead of hard failure. Hard API/query errors still return errors.

#### Q5. Why is policy metadata-driven?
It allows changing scaling strategy per workload without redeploying scaler code.

### Reliability and Operations

#### Q6. How would you troubleshoot "not scaling" in production?
I follow chain in order:
1. confirm Prometheus query outputs,
2. check scaler health/logs,
3. inspect ScaledObject status,
4. inspect generated HPA status/current metrics,
5. verify pod scheduling constraints and quotas.

#### Q7. What are common failure modes?
- metric query invalid or empty,
- Prometheus unavailable,
- KEDA/scaler connectivity issue,
- HPA target mismatch,
- unschedulable pods due GPU node constraints.

#### Q8. What operational metrics would you alert on?
- scaler query error rate,
- scaler active/metric anomalies,
- HPA desired vs actual divergence,
- Kafka lag growth slope,
- tail latency and request error rate,
- GPU utilization saturation without scale response.

#### Q9. How do you handle incident mitigation quickly?
Fallback to safer scaling triggers (for example Kafka lag direct trigger), temporary replica floor increases, and query simplification while root-causing.

### Performance and Cost

#### Q10. How do you measure if hybrid scaling is better?
Compare p95/p99 latency stability, throughput, scale reaction time, flapping frequency, and GPU utilization efficiency under controlled benchmark scenarios.

#### Q11. How did you reduce infra cost?
Used spot node pools and scale-to-zero GPU nodes in Terraform. Also limited nonessential managed components.

#### Q12. What tradeoff does spot introduce?
Lower cost but preemption risk, so workloads need tolerable disruption profile and robust autoscaling/recovery behavior.

### Security and ESC relevance

#### Q13. What in this project is relevant to sovereign cloud operations?
Private networking patterns, workload identity, auditable IaC workflows, and operational controls around reliability and traceability.

#### Q14. How would you improve sovereignty posture?
Stricter regional boundaries, data/control path isolation, hardened IAM boundaries, immutable build/deploy pipeline, and full compliance evidence automation.

### Coding and Quality

#### Q15. What did you test and what is still missing?
Unit tests cover scaler logic and Prometheus client behavior. Missing areas include full integration tests with real KEDA loop and real Triton gRPC infer path.

#### Q16. What bug did you discover in review and how would you fix it?
The `and` policy state transition logic can diverge because ongoing transitions use a derived scalar instead of policy result each poll. I would use policy-evaluated active value as primary signal before applying hysteresis/cooldown.

#### Q17. How would you make this safer to operate by other teams?
Schema validation for metadata, stronger defaults, clear runbooks, canary rollout strategy, and automated conformance tests in CI.

### Leadership / ownership

#### Q18. How does this show ownership?
I worked across service code, workload behavior, deployment automation, observability, and troubleshooting paths. I treated it as a system, not a single binary.

#### Q19. How would you mentor a junior engineer on this project?
Start with control loop mental model, then pair on one failure scenario at a time, using reproducible tests and dashboards instead of ad hoc debugging.

#### Q20. If put on-call tomorrow, what would you do first?
Validate dashboards, alerts, and runbooks against a planned failure drill so the incident response path is rehearsed and measurable.

---

## 18) Behavioral Stories (STAR format)

### Story A: Improving scaling correctness under burst load
- Situation: CPU-based triggers were not representative for GPU workloads.
- Task: Create a scaling mechanism based on real workload pressure and accelerator utilization.
- Action: Implemented KEDA external scaler with policy engine and Prometheus integration; added hysteresis/cooldown and tests.
- Result: Established a configurable hybrid scaling control loop and repeatable benchmark path for evaluating latency and efficiency impact.

### Story B: Balancing speed and operational safety
- Situation: Rapid prototyping across multiple components created config drift risk.
- Task: Keep momentum while retaining operational clarity.
- Action: Centralized deployment in Helm/Terraform layers, documented troubleshooting paths, and added tests for critical scaler logic.
- Result: Reduced ambiguity in how components are deployed and diagnosed, while identifying concrete hardening items.

### Story C: Cross-domain engineering
- Situation: Need to deliver functionality across app code, infra, and observability.
- Task: Build a complete system that can be operated, not only coded.
- Action: Implemented scaler, benchmark, deployment assets, and operator dashboard APIs.
- Result: Produced an end-to-end environment suitable for design, validation, and operational discussion.

---

## 19) Whiteboard and Design Discussion Prompts

If asked to design live, drive the conversation with these axes:
1. Signal quality: what metrics correlate with bottleneck?
2. Control loop: polling interval, threshold logic, damping.
3. Failure modes: no-data, stale data, dependency outage.
4. Safe defaults: what happens when metadata is wrong?
5. Rollout strategy: canary, rollback, blast radius.
6. Cost model: GPU scale-to-zero, spot risk.
7. On-call ergonomics: alerts, dashboards, SOPs.

---

## 20) Questions You Can Ask the Interviewer

1. How does your managed operations team currently split time between incident response and reliability engineering work?
2. What are the most common classes of production regressions in ESC-related services today?
3. How are SOP quality and operational readiness measured for engineers in this role?
4. What does a high-performing first 90 days look like for a systems development engineer on your team?
5. How do teams in ESC validate sovereignty constraints during day-2 operations and incident handling?

---

## 21) Command and Troubleshooting Cheat Sheet

### Scaler local run
```bash
cd app/scalers/keda-gpu-scaler
ENV=dev START_ADDR=:8080 go run ./cmd
```

### Scaler tests
```bash
cd app/scalers/keda-gpu-scaler
go test ./...
```

### Smoke gRPC scenarios
```bash
cd app/scalers/keda-gpu-scaler/tests/grpc-smoke
bash scenarios.sh
```

### Benchmark run
```bash
cd app/benchmark
go build -o benchmark ./cmd
./benchmark run --config scenarios/default.yaml
```

### Key cluster checks
```bash
kubectl get scaledobject -A
kubectl get hpa -A
kubectl logs -n <ns> deploy/<scaler-deploy> -f
kubectl logs -n keda deploy/keda-operator -f
```

### Prometheus query quick check
```bash
curl "http://<prom-host>:9090/api/v1/query?query=avg(DCGM_FI_DEV_GPU_UTIL)"
```

---

## Final Interview Guidance

Use this framing:
- "I built a full control loop, not just a scaler binary."
- "I can explain both implementation and operations."
- "I can identify weaknesses and prioritize hardening pragmatically."

That combination maps directly to AWS Systems Development Engineer expectations: production responsibility plus engineering improvement.

