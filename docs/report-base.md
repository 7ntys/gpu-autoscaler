# GPU-Aware Autoscaling for Hybrid AI Pipelines on Kubernetes

## Report Base Document

Authoring note:
This document is grounded in the repository contents and local git history as inspected on March 9, 2026.
It is intended to serve as a factual base for the written report and oral presentation.
Where the repository does not provide enough information, the text explicitly marks what still needs to be personalized or completed.

---

## 1. Executive Summary

This project explores how Kubernetes autoscaling can be adapted to GPU-intensive AI workloads.
The central idea is that traditional CPU- and memory-based autoscaling is a poor fit for inference systems whose bottlenecks are GPU utilization, queue backpressure, and bursty external demand.
To address this, the repository implements a custom KEDA external scaler in Go that queries Prometheus, evaluates one or more metrics with configurable policies, and exposes scaling signals to KEDA through gRPC.

Around this scaler, the repository progressively evolved into a broader platform demonstrator:

- a Go-based KEDA external scaler,
- a synthetic benchmarking tool for load generation and metric capture,
- an asynchronous inference pipeline built around Kafka, Triton, and Go services,
- Helm packaging for deployment on Kubernetes,
- observability assets based on Prometheus and Grafana,
- infrastructure provisioning for Google Kubernetes Engine,
- and a web dashboard for cluster monitoring and basic control.

The repository therefore represents more than a single microservice.
It represents an end-to-end experimentation environment for studying hybrid autoscaling strategies that combine infrastructure metrics and workload-demand metrics.

---

## 2. Project Context and Inferred Research Questions

The repository does not contain a formal statement of the internship host laboratory, research team, or supervisor context.
Those elements must be added manually in the final report.
However, the technical direction of the codebase makes the project's practical research questions relatively clear.

### 2.1 Inferred problem statement

The project starts from a concrete engineering limitation:
Kubernetes native autoscaling mechanisms are well suited to CPU-centric web applications, but they are much less appropriate for GPU-bound machine learning inference workloads.
In such systems:

- GPU utilization is a more relevant bottleneck than CPU usage,
- demand often arrives in bursts,
- queue depth and Kafka lag can reveal impending saturation before latency collapses,
- and GPU resources are expensive enough that idle reservation is a significant inefficiency.

The repository frames autoscaling as both a performance problem and a cost-efficiency problem.

### 2.2 Inferred research questions

Based on the README, scaler implementation, chart values, and benchmark scenarios, the following research questions can be extracted and reused in the report:

1. How can GPU-aware autoscaling be implemented on Kubernetes without modifying KEDA itself?
2. Can Prometheus-observed GPU metrics be turned into stable and actionable scaling signals for KEDA?
3. Is a hybrid policy based on GPU utilization plus workload-demand signals such as Kafka lag more informative than a single-metric policy?
4. How can scaling instability be reduced through activation thresholds, hysteresis, and cooldown windows?
5. What experimental setup is required to compare CPU-oriented, GPU-oriented, and hybrid autoscaling strategies?

These questions are not written verbatim in the repository, but they are strongly implied by the implementation and repository structure.

---

## 3. Overall Project Scope

The repository currently spans six major technical areas.

### 3.1 External scaler

The core product is the Go service in `app/scalers/keda-gpu-scaler`.
It implements the KEDA external scaler gRPC contract and is the conceptual center of the project.

### 3.2 Inference workload

The repository contains an asynchronous inference pipeline in `app/workloads/inference` built around:

- a producer that emits inference requests,
- Kafka as the request and result transport layer,
- a Kafka consumer/worker,
- and Triton Inference Server as the model-serving endpoint.

### 3.3 Benchmarking

The `app/benchmark` module is a standalone benchmarking CLI that can generate load, query Prometheus, orchestrate benchmark phases, and export structured outputs.

### 3.4 Deployment packaging

The `charts/autoscaler` Helm chart packages the scaler, Triton, Kafka worker, producer, DCGM exporter, and observability dependencies.

### 3.5 Infrastructure provisioning

The infrastructure layer evolved over time.
Older local-kind and host-preparation automation existed earlier in the history.
The current repository state is centered on `infra/gke`, which provisions a GKE cluster and an Artifact Registry using Terraform.

### 3.6 Monitoring and operator-facing UI

The repository includes:

- Prometheus and Grafana integration,
- JSON dashboards under `observability/dashboards`,
- and a Next.js dashboard under `dashboard` for cluster visibility and simple scaling control.

---

## 4. System Architecture

At a high level, the architecture is a closed control loop around an AI inference workload.

### 4.1 Workload data path

The intended workload path is:

1. a producer generates inference requests,
2. requests are pushed into a Kafka topic,
3. a Kafka worker consumes messages,
4. the worker sends inference requests to Triton,
5. Triton processes the request on GPU-backed infrastructure,
6. results are emitted to an output Kafka topic.

This is an asynchronous architecture rather than a purely synchronous request/response HTTP path.
That design choice makes queue depth and Kafka lag meaningful autoscaling signals.

### 4.2 Metrics and observability path

In parallel, observability components expose state about both infrastructure and workload behavior:

- DCGM exporter provides GPU metrics,
- Triton exposes service-side metrics,
- Kafka lag can be exposed through Kafka-oriented Prometheus integration,
- Prometheus scrapes and centralizes those metrics,
- Grafana dashboards visualize the system,
- and the benchmark tool can query Prometheus during experiments.

### 4.3 Autoscaling control path

The autoscaling loop is the most original part of the architecture:

1. KEDA calls the custom external scaler via gRPC,
2. the scaler receives metadata describing the Prometheus endpoint, scaling policy, thresholds, and metric queries,
3. the scaler queries Prometheus,
4. the scaler computes either a boolean activation decision or a metric score,
5. KEDA converts that information into HPA-compatible scaling behavior,
6. Kubernetes adjusts replica counts for the target deployments.

This design makes the custom scaler a policy engine that sits between observability and orchestration.

---

## 5. Core Technical Components

### 5.1 The KEDA GPU external scaler

The external scaler is implemented in Go and exposes the standard KEDA external scaler gRPC interface.
The code supports the three main gRPC operations expected by KEDA:

- `GetMetricSpec`,
- `IsActive`,
- `GetMetrics`.

### Main responsibilities

Its responsibilities are:

- validating and parsing scaler metadata,
- constructing Prometheus queries,
- evaluating one or more metrics,
- applying policy logic,
- maintaining short-lived activation state,
- and returning values in the shape expected by KEDA.

### Configuration model

The scaler accepts metadata keys such as:

- `prometheusUrl`,
- `timeout`,
- `policy`,
- `activationThreshold`,
- `hysteresisPercent`,
- `cooldownSeconds`,
- `targetSize`,
- `metric.<name>.query`,
- `metric.<name>.weight`,
- `metricName`.

This metadata-driven design is important for the report because it shows that the scaler is intended to be reusable across multiple scaling scenarios rather than hard-coded to a single metric.

### Supported policies

The scaler supports three policy modes:

- `or`: activate if any metric exceeds the activation threshold,
- `and`: activate only if all metrics exceed the activation threshold,
- `weighted`: compute a weighted sum of metric values and compare the score to the activation threshold.

This policy engine is the main scientific or engineering contribution visible in the repository.
It moves beyond a single-threshold trigger and tries to model multi-signal decision making.

### Stability controls

The scaler also implements:

- an activation threshold,
- hysteresis,
- and cooldown.

These mechanisms exist to reduce oscillation and scaling thrash.
From a report perspective, this is important because it shows that the project is not only about reading metrics, but about making those metrics operationally stable.

### Prometheus integration

The scaler delegates Prometheus access to a small wrapper that performs instant queries and normalizes vector/scalar responses.
The wrapper also handles the "no data" case, which is converted into zero-valued metrics rather than treated as a fatal error in all cases.

### Testing assets

The scaler is the best-tested module in the repository.
The unit tests cover:

- active vs inactive states,
- missing metadata,
- no-data responses,
- weighted policy behavior,
- hysteresis transitions,
- cooldown behavior,
- scalar and vector Prometheus responses.

In addition to unit tests, there is also a `tests/grpc-smoke` folder with a small client and scenario scripts for local exercise of the gRPC interface.

### 5.2 The benchmarking application

The benchmarking module in `app/benchmark` is a separate Go CLI built to support comparative evaluation.

### Design goals

The benchmark tool is designed to:

- generate configurable synthetic load,
- collect Prometheus metrics during a run,
- organize warmup, load, and cooldown phases,
- and export structured outputs for later analysis.

### Load patterns

The repository includes support for multiple traffic patterns:

- constant,
- ramp-up,
- burst,
- sine-wave.

This is meaningful from a methodology perspective because it allows the project to study autoscaling not just under a steady state but under demand volatility.

### Scenario system

Scenarios are YAML-defined and the repository ships with three representative cases:

- a default GPU-oriented scenario,
- a CPU-only baseline,
- a hybrid burst scenario.

These scenario names strongly suggest the intended comparative study design for the final report:

- CPU baseline,
- GPU-aware strategy,
- hybrid multi-signal strategy.

### Data export

The benchmark tool can export:

- JSON,
- CSV,
- Markdown summaries.

This means the repository already contains the machinery needed to produce result tables and appendices for the final report.
However, the current repository state does not contain committed benchmark result outputs.
The report will therefore need fresh experimental runs and exported artifacts.

### 5.3 The inference workload

The `app/workloads/inference` directory turns the autoscaler from an isolated control-loop exercise into a platform-level demonstrator.

### Kafka worker

The Kafka worker:

- joins a consumer group,
- reads requests from a Kafka topic,
- calls Triton through a gRPC client abstraction,
- serializes inference results,
- and publishes them to an output topic.

This worker is the component that connects queue-based demand to GPU-backed model execution.

### Producer

The producer generates synthetic inference requests and publishes them to Kafka.
It supports configurable patterns such as constant, ramp-up, burst, and sine.
In effect, it plays a role similar to the benchmark tool, but at the Kafka message level rather than the HTTP endpoint level.

### Triton deployment

The Triton portion of the repository contains:

- deployment manifests,
- a Dockerfile,
- a model configuration for ResNet-50,
- and a helper script for downloading model assets.

This indicates that the project is centered on inference serving rather than training workloads.

### Why this workload matters

This workload layer is important for the report because it gives the autoscaler a realistic context:
the system is not merely scaling an abstract deployment, it is scaling a distributed inference pipeline in which queueing and GPU occupancy both matter.

### 5.4 Helm chart

The Helm chart is a significant milestone in the repository history.
It packages the project as a deployable stack instead of a collection of isolated manifests.

The chart includes templates for:

- the custom scaler,
- Triton,
- the Kafka worker,
- the producer,
- DCGM exporter,
- ScaledObjects,
- config maps,
- and notes/helpers.

The chart also declares dependencies for:

- KEDA,
- Prometheus,
- Grafana.

Environment-specific values files exist for:

- GKE,
- Alibaba Cloud,
- kubeadm / bare metal.

This is strong evidence that the project broadened from a proof-of-concept scaler into a deployment-oriented platform experiment.

### 5.5 Infrastructure automation

The current infrastructure focus is `infra/gke`.
This Terraform layer provisions:

- the GKE cluster,
- network resources,
- Artifact Registry,
- outputs for `kubectl` and Docker authentication,
- and supporting IAM/firewall resources.

The README and commit history show that the infrastructure story changed over time:

- earlier stages emphasized orchestrator VMs, hypervisor preparation, and kind-based local work,
- later stages replaced much of that with a simpler GKE deployment path.

This evolution is useful report material because it shows the project progressively moving from exploratory local setup toward a cloud deployment target.

### 5.6 Dashboard and operator interface

The Next.js dashboard is the latest large addition to the repository.
Its intended purpose is to provide:

- cluster status visibility,
- deployment/pod summaries,
- recent events,
- KEDA metric visibility,
- log access,
- and producer-load control.

From a report perspective, this dashboard can be described as an operator-facing observability and demonstration interface rather than as a core research contribution.
It is valuable for the oral defense because it can help visualize the system architecture and runtime behavior.

---

## 6. Intended Experimental Method

The repository suggests a fairly clear evaluation methodology even though raw results are not committed.

### 6.1 Comparative methodology

The project appears designed to compare several autoscaling strategies:

1. a CPU-oriented baseline,
2. a GPU-metric strategy,
3. a hybrid strategy that combines GPU metrics and Kafka lag.

This is visible in:

- benchmark scenario names,
- chart/scaler configuration,
- workload structure,
- and dashboard/KEDA labels.

### 6.2 Metrics likely intended for evaluation

The likely evaluation metrics inferred from the code and dashboards include:

- GPU utilization,
- GPU memory-copy utilization,
- Kafka consumer lag,
- deployment replica count,
- latency percentiles,
- actual requests per second,
- error count,
- scaling responsiveness,
- and possibly cost-oriented observations such as idle GPU residency.

### 6.3 Experimental phases

The benchmark runner explicitly models:

- warmup,
- main load,
- cooldown.

This is useful report material because it gives an experimental structure that is more defensible than an unsegmented stress test.

### 6.4 Validation assets already present

The repository already contains:

- the benchmark CLI,
- benchmark scenarios,
- Grafana dashboards,
- ScaledObject configurations,
- Prometheus query integration,
- and smoke tests for the scaler.

These pieces together form a credible experimental apparatus.
What is missing from the repository is the final layer: recorded runs, tabulated measurements, interpretation, and comparative conclusions.

---

## 7. Observability Strategy

Observability is not treated as an afterthought in this project.
It is one of the main enabling layers.

### 7.1 Metrics sources

The intended metrics sources include:

- DCGM exporter for GPU metrics,
- Triton metrics endpoint,
- Kafka lag metrics,
- Kubernetes deployment and pod state,
- and benchmark-generated load statistics.

### 7.2 Grafana dashboards

The repository contains three dedicated dashboards:

- an overview dashboard,
- a benchmark-comparison dashboard,
- a KEDA scaler debug dashboard.

This is particularly useful for the report because it suggests how the author intended to observe both system-level behavior and autoscaling decisions.

### 7.3 Role of observability in the project

In this repository, observability serves three distinct purposes:

1. metric ingestion for autoscaling,
2. real-time debugging of scaling behavior,
3. evidence collection for benchmarking and report figures.

That triad is a strong narrative point for the final write-up.

---

## 8. Testing and Validation Material Present in the Repository

The repository contains several forms of validation material, but they are unevenly distributed.

### 8.1 Strongest validation area

The scaler module is the strongest in terms of automated validation:

- unit tests for policy logic and Prometheus result handling,
- smoke-test tooling for the gRPC surface,
- clear separation of parser, query wrapper, and server logic.

### 8.2 Benchmark validation

The benchmark tool has unit tests for:

- configuration loading,
- default application,
- and load-generator behavior.

### 8.3 Weaker validation areas

The inference pipeline and web dashboard are less rigorously validated in the repository.
Their presence is substantial, but their evaluation is not represented by an equally strong automated test suite.

### 8.4 Report implication

For the final report, this means:

- the scaler implementation can be discussed with high confidence,
- the benchmark methodology can be described credibly,
- but the end-to-end platform evaluation should be backed by fresh experimental runs rather than by repository tests alone.

---

## 9. Commit History and Timing Analysis

This section is especially useful for reconstructing project evolution in the report or oral defense.

### 9.1 High-level numbers

The local git history shows:

- 40 commits in total,
- a single visible author: `7ntys`,
- first commit on September 21, 2025 at 11:48 (+0800),
- latest commit on January 17, 2026 at 10:51 (+0800).

Commit distribution by month:

- September 2025: 8 commits,
- October 2025: 24 commits,
- December 2025: 6 commits,
- January 2026: 2 commits.

Commit activity is concentrated into 10 active calendar days:

- 2025-09-21,
- 2025-10-12,
- 2025-10-14,
- 2025-10-15,
- 2025-10-17,
- 2025-10-19,
- 2025-12-12,
- 2025-12-13,
- 2026-01-16,
- 2026-01-17.

The longest inactivity gap in the visible history is 54 days, between October 19, 2025 and December 12, 2025.

### 9.2 Development phases

#### Phase 1: Initial scaler foundation
Dates: September 21, 2025

This phase established the minimum viable external scaler:

- initial repository creation,
- Go module setup,
- Prometheus wrapper bootstrap,
- first gRPC server implementation.

Representative commits:

- `Initial commit`,
- `initial structure`,
- `deps`,
- `boilerplate prom`,
- `server grpc`.

Interpretation:
The project began as a focused experiment around a custom scaler rather than as a full platform.

#### Phase 2: Infrastructure and local experimentation
Dates: October 12 to October 15, 2025

This phase broadened the repository substantially:

- bootstrap and infrastructure docs,
- hypervisor/orchestrator preparation,
- Windows dev setup,
- main entrypoint implementation,
- logging and smoke tests,
- Dockerfiles and Makefiles,
- local kind observability and deployment helpers.

Interpretation:
The project moved from a library/service prototype toward something that could be deployed, tested, and demonstrated locally.

#### Phase 3: Multi-metric policy maturation
Dates: October 17 to October 19, 2025

This phase is the most important for the scaler's technical contribution.
It introduced:

- externalized metadata parsing,
- easier handling of multiple metrics,
- migration of `IsActive`,
- migration of `GetMetrics`,
- weighted policy corrections,
- hysteresis,
- and the first minimal Helm chart.

Interpretation:
This is where the project stopped being a single-metric scaler prototype and became a configurable policy engine.

#### Phase 4: Major platform expansion
Date: December 12, 2025

Five commits landed on the same day and dramatically widened the project scope:

- benchmark application added,
- observability dashboards expanded,
- inference workload introduced,
- comprehensive Helm chart added,
- README rewritten in a much more complete form.

Interpretation:
This was the turning point from "custom scaler repository" to "full autoscaling platform demonstrator."

#### Phase 5: Infrastructure pivot to GKE
Date: December 13, 2025

This phase replaced a large amount of local-kind and host-preparation automation with GKE Terraform.

Interpretation:
The project architecture and narrative shifted toward cloud deployment and cost-aware GPU infrastructure.

#### Phase 6: Operator dashboard and monitoring refinements
Dates: January 16 to January 17, 2026

The last visible phase added:

- the Next.js dashboard,
- producer-related chart logic,
- Kafka metrics wiring for Prometheus,
- and KEDA metric display improvements.

Interpretation:
The emphasis moved from platform assembly to operability, observability, and demonstration quality.

### 9.3 Evolution of development style

The commit history also reveals a stylistic evolution.

Early commit messages are short and highly local:

- `deps`,
- `typo`,
- `server grpc`,
- `refactor`.

Later commits are broader and more release-like:

- `feat: add inference workload with Kafka, Triton, and producer/worker services for GPU autoscaling.`,
- `feat: Implement comprehensive GPU autoscaler Helm chart...`,
- `feat: migrate infrastructure provisioning from local/Kind to GKE with Terraform`.

This suggests the project matured from incremental low-level construction into milestone-oriented feature packaging.

Another visible trait of the history is that some generated or bundled artifacts were committed directly into the repository, including packaged Helm dependencies, compiled Go binaries, and a large frontend lockfile.
This suggests the repository served not only as a source tree, but also as a demonstration or delivery bundle for the evolving platform.

### 9.4 What the history says about the real project trajectory

The history supports the following interpretation:

1. The project began as a custom scaler experiment.
2. It then accumulated enough local infrastructure to be tested in a Kubernetes-like environment.
3. The scaler logic was upgraded to support multiple metrics and stability controls.
4. The repository later expanded into a full-stack autoscaling demonstrator with benchmarking, observability, and workload simulation.
5. Finally, deployment and presentation layers were added to make the project easier to demonstrate and potentially deploy in cloud infrastructure.

This is a strong narrative for a report because it shows iterative system building rather than a one-shot implementation.

---

## 10. What the Repository Can and Cannot Support in the Final Report

### 10.1 Sections strongly supported by the repository

The repository already gives strong material for:

- Introduction,
- Research questions,
- System architecture,
- Experimental method,
- Platform implementation,
- Observability design,
- Limitations and future work.

### 10.2 Sections only partially supported

The repository partially supports:

- case studies,
- validation,
- results and discussion.

It contains the tooling and instrumentation for these sections, but not the final experimental outputs.

### 10.3 Sections that must be added manually

The final report still needs manual work for:

- presentation of the host laboratory and team,
- the internship context,
- literature review with academic and technical references,
- actual benchmark runs and interpretation,
- personal learning,
- final conclusions tied to measured evidence.

---

## 11. Suggested Mapping to the Efrei Report Structure (to be determined)

### 1. Introduction

Use the problem statement around GPU workloads and the limits of CPU-based autoscaling.
Introduce the need for hybrid autoscaling in Kubernetes AI pipelines.

### 1.1 Research Questions

Reuse the inferred research questions from Section 2.2 of this document.

### 1.2 Presentation of the laboratory, team, and context

This must be personalized.
The repository does not contain the relevant institutional context.

### 2. Literature Review

This section must be written separately.
A practical starting list of topics is:

- Kubernetes autoscaling and HPA,
- KEDA external scalers,
- GPU utilization monitoring,
- Triton Inference Server,
- queue-based autoscaling,
- hybrid autoscaling for ML inference.

### 3. Experimental Methods / Scientific Contribution

This is where the repository is strongest.
Describe:

- the external scaler architecture,
- the multi-metric policy engine,
- the benchmark framework,
- the workload pipeline,
- the observability stack,
- and the deployment environments.

### 4. Case Studies / Validation

Build this section from actual benchmark runs.
The benchmark tool and scenario files already define a comparative framework.

### 5. Results and Discussion

This section must be populated with:

- exported benchmark data,
- Grafana screenshots,
- latency and replica timelines,
- GPU utilization plots,
- and interpretation of scaling behavior.

### 6. Conclusion and Personal Learning

The technical conclusion can build on this document.
The personal-learning subsection must be written from experience and cannot be inferred from the repository alone.

### 7. Limitations and Future Work

This section can be built directly from the repository trajectory:

- broader validation is still needed,
- deployment paths evolved over time,
- the platform spans many layers and is still maturing,
- future work can include richer experiments, hardened runtime behavior, and deeper productionization.

### 8. References

This must be assembled separately.
The repository itself is not enough as a reference set for an academic report.

---

## 12. Final Positioning Statement

If this repository is described as faithfully as possible, the most accurate characterization is:

This is a research-oriented engineering project centered on a custom KEDA external scaler for GPU-aware and hybrid autoscaling on Kubernetes.
It began as a focused control-loop implementation and evolved into a broader experimental platform including benchmarking, inference-workload simulation, observability, Helm packaging, cloud infrastructure provisioning, and a demonstration dashboard.

That sentence is a good starting point for both the written report abstract and the oral presentation introduction.
