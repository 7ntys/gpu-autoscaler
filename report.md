# GPU-Aware Autoscaling for Hybrid AI Pipelines on Kubernetes

---

**Author:** Julien Leber
**Institution:** EFREI Paris — Research Internship Report
**Host Laboratory:** Wuhan University of Technology (WHUT), Cybersecurity Research Laboratory
**Date:** March 2026

---

## Table of Contents

1. [Introduction](#1-introduction)
   - 1.1 [Research Questions](#11-research-questions)
   - 1.2 [Presentation of the Research Laboratory, the Team, and the Context](#12-presentation-of-the-research-laboratory-the-team-and-the-context)
2. [State of the Art and Literature Review](#2-state-of-the-art-and-literature-review)
   - 2.1 [Kubernetes and Container Orchestration for AI Workloads](#21-kubernetes-and-container-orchestration-for-ai-workloads)
   - 2.2 [Autoscaling Paradigms in Kubernetes](#22-autoscaling-paradigms-in-kubernetes)
   - 2.3 [GPU Computing and Monitoring in Cloud-Native Environments](#23-gpu-computing-and-monitoring-in-cloud-native-environments)
   - 2.4 [Event-Driven Autoscaling with KEDA](#24-event-driven-autoscaling-with-keda)
   - 2.5 [Queue-Based and Demand-Driven Scaling](#25-queue-based-and-demand-driven-scaling)
   - 2.6 [Hybrid and Multi-Metric Scaling Strategies](#26-hybrid-and-multi-metric-scaling-strategies)
   - 2.7 [Inference Serving Systems and Model Serving Architectures](#27-inference-serving-systems-and-model-serving-architectures)
   - 2.8 [Motivation for a Hybrid GPU-Aware Approach](#28-motivation-for-a-hybrid-gpu-aware-approach)
   - 2.9 [Summary](#29-summary)
3. [Experimental Methods and Scientific Contribution](#3-experimental-methods-and-scientific-contribution)
   - 3.1 [System Architecture Overview](#31-system-architecture-overview)
   - 3.2 [Event Collection Layer: Prometheus Integration](#32-event-collection-layer-prometheus-integration)
   - 3.3 [The KEDA External Scaler: Core Engine](#33-the-keda-external-scaler-core-engine)
   - 3.4 [Multi-Dimensional Policy Engine](#34-multi-dimensional-policy-engine)
   - 3.5 [Stability Control Mechanisms](#35-stability-control-mechanisms)
   - 3.6 [Inference Pipeline Architecture](#36-inference-pipeline-architecture)
   - 3.7 [Benchmarking Framework](#37-benchmarking-framework)
   - 3.8 [Deployment and Infrastructure](#38-deployment-and-infrastructure)
   - 3.9 [Observability Stack](#39-observability-stack)
   - 3.10 [Summary of Scientific Contributions](#310-summary-of-scientific-contributions)
   - 3.11 [Project Evolution Timeline](#311-project-evolution-timeline)
   - 3.12 [Detailed Testing Methodology](#312-detailed-testing-methodology)
   - 3.13 [Deployment Workflow and GCP Infrastructure](#313-deployment-workflow-and-gcp-infrastructure)
   - 3.14 [Operator Dashboard Deep Dive](#314-operator-dashboard-deep-dive)
4. [Case Studies and Validation](#4-case-studies-and-validation)
   - 4.1 [Experimental Environment](#41-experimental-environment)
   - 4.2 [Case Study 1: CPU-Only Baseline Autoscaling](#42-case-study-1-cpu-only-baseline-autoscaling)
   - 4.3 [Case Study 2: GPU-Only Autoscaling Strategy](#43-case-study-2-gpu-only-autoscaling-strategy)
   - 4.4 [Case Study 3: Hybrid Weighted Strategy](#44-case-study-3-hybrid-weighted-strategy)
   - 4.5 [Case Study 4: Burst Traffic Pattern Analysis](#45-case-study-4-burst-traffic-pattern-analysis)
   - 4.6 [Comparative Analysis and Observations](#46-comparative-analysis-and-observations)
   - 4.7 [Testing and Validation Summary](#47-testing-and-validation-summary)
5. [Conclusion and Personal Learning](#5-conclusion-and-personal-learning)
   - 5.1 [Project Summary](#51-project-summary)
   - 5.2 [Key Findings and Contributions](#52-key-findings-and-contributions)
   - 5.3 [Personal Learning](#53-personal-learning)
6. [Limitations and Future Work](#6-limitations-and-future-work)
   - 6.1 [Current Limitations and Threats to Validity](#61-current-limitations-and-threats-to-validity)
   - 6.2 [Future Work](#62-future-work)
   - 6.3 [Summary](#63-summary)
7. [References](#7-references)

---

## 1. Introduction

The rapid proliferation of artificial intelligence (AI) workloads in production environments has created significant challenges for cloud-native infrastructure management. As organizations increasingly deploy GPU-accelerated machine learning inference services on Kubernetes, a fundamental tension emerges between the need for responsive scaling under bursty demand and the imperative of cost efficiency given the high price of GPU resources.

Kubernetes, the de facto standard for container orchestration, provides autoscaling capabilities through its Horizontal Pod Autoscaler (HPA). However, the HPA was originally designed for CPU- and memory-bound web applications and operates on metrics that are poor indicators of GPU workload performance. GPU utilization fluctuates rapidly and independently of CPU metrics; inference demand often arrives in bursts that exhaust GPU capacity before CPU-based signals can trigger scaling; and GPU resources remain reserved and billed even when idle, making over-provisioning particularly costly.

This project addresses these limitations by designing and implementing a **GPU-aware autoscaling platform** for Kubernetes that combines infrastructure metrics (GPU utilization via NVIDIA DCGM) with workload-demand signals (Kafka consumer lag) through a custom KEDA external scaler. The platform introduces a configurable multi-metric policy engine capable of evaluating multiple signals simultaneously and applying stability controls such as hysteresis and cooldown to prevent scaling oscillations.

Beyond the core autoscaler, the project encompasses a complete experimental environment: an asynchronous inference pipeline built on Kafka and NVIDIA Triton Inference Server, a benchmarking framework for comparative evaluation of scaling strategies, Helm-based deployment packaging for multiple cloud environments, infrastructure-as-code provisioning with Terraform, and production-ready observability through Prometheus and Grafana.

### 1.1 Research Questions

This research project is guided by the following questions, which emerged from the practical limitations of CPU-oriented autoscaling in GPU-intensive AI inference environments:

1. **RQ1:** How can GPU-aware autoscaling be implemented on Kubernetes without modifying KEDA itself, using the extensibility mechanisms provided by the KEDA external scaler gRPC protocol?

2. **RQ2:** Can Prometheus-observed GPU metrics (such as `DCGM_FI_DEV_GPU_UTIL`) be transformed into stable and actionable scaling signals for KEDA, despite the inherent volatility of GPU utilization data?

3. **RQ3:** Is a hybrid scaling policy that combines GPU utilization with workload-demand signals (such as Kafka consumer lag) more effective than a single-metric policy in terms of scaling responsiveness, latency stability, and GPU efficiency?

4. **RQ4:** How can scaling instability — specifically oscillation and flapping — be mitigated through activation thresholds, hysteresis bands, and cooldown windows in a multi-metric autoscaling context?

5. **RQ5:** What experimental apparatus and comparative methodology are required to rigorously evaluate CPU-oriented, GPU-oriented, and hybrid autoscaling strategies in a reproducible manner?

### 1.2 Presentation of the Research Laboratory, the Team, and the Context

The research presented in this report was conducted at the **Wuhan University of Technology (WHUT)**, within a cybersecurity-focused research laboratory dedicated to applied security research, system-level monitoring, and advanced defensive technologies. Situated in one of China's leading technical universities, the laboratory operates at the intersection of theoretical computer science and practical systems engineering, with a strong emphasis on real-world applicability of its research outputs.

The laboratory is supervised by a principal investigator who coordinates the research agenda, mentors doctoral candidates, and oversees the intellectual direction of the group's academic output. Under this leadership, the team comprises approximately ten doctoral researchers, each pursuing independent research trajectories within the broader cybersecurity domain. Research topics within the group span network intrusion detection, operating system-level security hardening, anomaly detection in distributed systems, cryptographic protocol analysis, and — most relevant to this work — the application of proactive monitoring and automated response mechanisms to infrastructure protection challenges.

The research environment was characterized by a strong culture of independent investigation within a collaborative setting. While team members pursued distinct doctoral projects, regular seminars and informal technical exchanges fostered cross-pollination of ideas. The laboratory provided access to computing resources including servers equipped with NVIDIA GPUs, high-bandwidth network infrastructure, and cloud computing credits, creating an appropriate environment for experimental work at the intersection of systems engineering, GPU computing, and Kubernetes orchestration.

Within this context, the present project emerged from the observation that GPU resource management in cloud-native AI deployments presents challenges that intersect cybersecurity concerns — particularly in the domains of resource abuse detection, workload anomaly identification, and the need for automated, real-time response to infrastructure state changes. The techniques of behavioral monitoring, threshold-based detection, and multi-signal decision fusion that characterize mature cybersecurity systems were applied here to the problem of intelligent infrastructure autoscaling.

---

## 2. State of the Art and Literature Review

This chapter surveys the existing body of knowledge relevant to GPU-aware autoscaling in Kubernetes environments. The review is organized thematically, progressing from foundational concepts in container orchestration and autoscaling through GPU monitoring, event-driven scaling, and hybrid multi-metric approaches, culminating in the motivation for the specific design decisions made in this project.

### 2.1 Kubernetes and Container Orchestration for AI Workloads

Kubernetes has established itself as the dominant platform for container orchestration in both enterprise and research settings [1]. Its declarative resource model, self-healing capabilities, and extensible API make it well-suited to managing complex distributed applications. However, Kubernetes was originally designed with stateless web applications in mind, and its core abstractions — Pods, Deployments, Services — reflect this heritage.

The emergence of AI and machine learning workloads has strained these abstractions. GPU-accelerated containers require specialized scheduling (node affinity, GPU resource requests via the device plugin framework), dedicated monitoring (GPU utilization, memory bandwidth, thermal state), and fundamentally different scaling heuristics than CPU-bound services [2]. Projects such as the NVIDIA GPU Operator and the Kubernetes Device Plugin Framework have addressed the scheduling dimension, but autoscaling remains an area where the default mechanisms are insufficient.

The Kubernetes Horizontal Pod Autoscaler (HPA) computes desired replica counts based on the ratio of current metric values to target values. While custom and external metrics are supported through the Kubernetes metrics API, the HPA's control loop is fundamentally reactive: it observes current resource utilization and adjusts replicas after saturation has already occurred. For GPU workloads, where latency spikes can occur in milliseconds but scaling operations take seconds to minutes, this reactive model is a poor fit [3].

### 2.2 Autoscaling Paradigms in Kubernetes

The evolution of autoscaling in Kubernetes can be understood as a progression through three paradigms:

**Resource-based autoscaling** represents the original HPA model, where scaling decisions are driven by CPU and memory utilization. This approach works well when resource consumption correlates directly with user-visible performance (e.g., web request latency). For GPU workloads, however, CPU utilization provides little information about GPU saturation or inference throughput [4].

**Custom-metric autoscaling** extends the HPA to use application-specific metrics (queue depth, request latency, custom counters) exposed through the Kubernetes Custom Metrics API. This addresses the signal problem but retains the HPA's reactive control loop and single-metric limitations.

**Event-driven autoscaling**, exemplified by KEDA (Kubernetes-based Event Driven Autoscaler), represents a more flexible paradigm. KEDA supports scaling from zero, multiple concurrent triggers, and external scalers that can implement arbitrary logic. Crucially for this project, KEDA's external scaler interface provides a gRPC contract through which custom scaling logic can be injected without modifying KEDA itself [5].

### 2.3 GPU Computing and Monitoring in Cloud-Native Environments

NVIDIA's Data Center GPU Manager (DCGM) provides comprehensive monitoring of GPU state, including utilization, memory usage, temperature, power consumption, and error counts. The DCGM Exporter packages these metrics in a Prometheus-compatible format, making them accessible to the broader cloud-native observability ecosystem [6].

Key GPU metrics relevant to autoscaling include:

| Metric | Description | Scaling Relevance |
|--------|-------------|-------------------|
| `DCGM_FI_DEV_GPU_UTIL` | GPU compute utilization (%) | Primary saturation indicator |
| `DCGM_FI_DEV_MEM_COPY_UTIL` | Memory copy utilization (%) | Data movement bottleneck |
| `DCGM_FI_DEV_GPU_TEMP` | GPU temperature (°C) | Thermal throttling risk |
| `DCGM_FI_DEV_POWER_USAGE` | Power consumption (W) | Efficiency monitoring |

The challenge in using these metrics for autoscaling lies in their volatility. GPU utilization can fluctuate by tens of percentage points within seconds, making raw metric values unreliable as direct scaling inputs. This necessitates smoothing, windowing, or multi-signal approaches to produce stable scaling decisions [7].

### 2.4 Event-Driven Autoscaling with KEDA

KEDA (Kubernetes-based Event Driven Autoscaler) extends Kubernetes autoscaling by introducing `ScaledObject` and `TriggerAuthentication` custom resources that map event sources to scaling targets. KEDA supports over 60 built-in scalers for platforms including Apache Kafka, RabbitMQ, Azure Service Bus, Prometheus, and many others [5].

For scenarios not covered by built-in scalers, KEDA provides the **External Scaler** interface: a gRPC service contract consisting of three methods:

- **`IsActive`**: Determines whether the scaler should be active (i.e., whether the workload should have at least `minReplicaCount` replicas).
- **`GetMetrics`**: Returns the current metric value that KEDA uses to compute desired replica count.
- **`GetMetricSpec`**: Declares the metric name and target value for HPA integration.

This interface is particularly powerful because it allows the scaling logic to be entirely externalized. The external scaler can query any data source, apply arbitrary transformation logic, and maintain internal state — capabilities that go well beyond what is possible with KEDA's built-in scalers or the raw HPA custom metrics adapter.

### 2.5 Queue-Based and Demand-Driven Scaling

In asynchronous processing pipelines, queue depth and consumer lag represent forward-looking demand signals that can predict GPU saturation before it occurs. Apache Kafka, the most widely adopted distributed streaming platform, exposes consumer group lag as a metric that indicates how many messages have been produced but not yet consumed [8].

This lag metric is particularly valuable for autoscaling because it operates on a different timescale than infrastructure metrics. While GPU utilization reflects current load, Kafka lag reflects pending demand — effectively providing a preview of future load. Incorporating both signals into scaling decisions creates the potential for proactive scaling that anticipates demand rather than merely reacting to it.

The Kafka Exporter for Prometheus and the KEDA Kafka scaler both provide mechanisms for exposing lag metrics in Kubernetes. However, combining lag with GPU utilization requires a multi-metric policy that neither tool provides natively.

### 2.6 Hybrid and Multi-Metric Scaling Strategies

The idea of combining multiple metrics for scaling decisions has been explored in several contexts. The Kubernetes HPA supports multiple metrics through its `autoscaling/v2` API, where the maximum desired replica count across all metrics is selected. However, this "max rule" is a simplistic combination strategy that does not allow for weighted combination or conditional logic [3].

Research in adaptive resource management has proposed more sophisticated approaches:

- **Weighted linear combination**, where metric values are scaled by configurable weights and summed to produce a composite score [9].
- **Threshold-based policies** (AND/OR logic), where activation depends on whether any metric or all metrics exceed their respective thresholds.
- **Control-theoretic approaches**, where PID controllers or model predictive controllers drive scaling based on error signals derived from multiple metrics [10].

This project adopts a configurable policy engine that supports all three fundamental strategies — OR, AND, and weighted — providing operators with the flexibility to select the approach most appropriate for their workload characteristics.

### 2.7 Inference Serving Systems and Model Serving Architectures

NVIDIA Triton Inference Server is a high-performance inference serving platform that supports multiple model frameworks (TensorFlow, PyTorch, ONNX, TensorRT), dynamic batching, model ensembles, and concurrent model execution [11]. Triton exposes gRPC and HTTP endpoints for inference requests, as well as a Prometheus metrics endpoint for monitoring.

The combination of Triton with Kafka creates a powerful asynchronous inference pipeline where:
- Producers submit inference requests to a Kafka input topic.
- Workers consume messages, send inference requests to Triton via gRPC, and publish results to an output topic.
- The decoupling provided by Kafka absorbs demand bursts and enables independent scaling of producers, workers, and Triton instances.

This architecture is representative of production ML inference deployments and provides a realistic testbed for evaluating autoscaling strategies.

### 2.8 Motivation for a Hybrid GPU-Aware Approach

The literature review reveals a gap in existing autoscaling solutions for GPU inference workloads:

1. **CPU-based HPA** is blind to GPU saturation and reacts too slowly to inference demand spikes.
2. **GPU-only scaling** (using DCGM metrics) captures infrastructure state but cannot anticipate demand.
3. **Queue-based KEDA scalers** respond to demand signals but ignore GPU capacity.
4. **No existing KEDA scaler** combines GPU utilization with demand signals through a configurable multi-metric policy engine with integrated stability controls.

This project fills this gap by implementing a custom KEDA external scaler that:
- Queries multiple Prometheus metrics dynamically.
- Evaluates them through a configurable policy engine (OR, AND, weighted).
- Applies hysteresis and cooldown to the activation decision.
- Maintains per-ScaledObject state for independent scaling targets.
- Returns composite scores to KEDA for HPA-driven replica management.

### 2.9 Summary

The state of the art provides the building blocks for GPU-aware autoscaling — KEDA for event-driven scaling extensibility, DCGM for GPU monitoring, Prometheus for metric aggregation, and Kafka for demand signaling — but does not provide an integrated solution that combines these elements with a configurable multi-metric policy engine. This project addresses that gap.

---

## 3. Experimental Methods and Scientific Contribution

This chapter presents the system architecture, implementation details, and scientific contributions of the GPU-aware autoscaling platform. The discussion follows the data flow from metric collection through policy evaluation to scaling action.

### 3.1 System Architecture Overview

#### 3.1.1 High-Level Architecture

The platform architecture is organized around a closed control loop with three distinct data paths:

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              DATA FLOW                                       │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│   ┌──────────┐     ┌──────────┐     ┌─────────────────┐     ┌────────────┐ │
│   │ Producer │────▶│  Kafka   │────▶│  Kafka Worker   │────▶│  Results   │ │
│   │  (Load)  │     │ (Queue)  │     │   (Consumer)    │     │  (Kafka)   │ │
│   └──────────┘     └────┬─────┘     └────────┬────────┘     └────────────┘ │
│                         │                    │ gRPC                         │
│                         │           ┌────────▼────────┐                     │
│                         │           │  Triton Server  │                     │
│                         │           │   (Inference)   │                     │
│                         │           │     GPU(s)      │                     │
│                         │           └────────┬────────┘                     │
│                         │                    │ DCGM metrics                 │
├─────────────────────────┼────────────────────┼──────────────────────────────┤
│                     AUTOSCALING CONTROL LOOP                                 │
├─────────────────────────┼────────────────────┼──────────────────────────────┤
│                         │                    │                               │
│   ┌─────────────────────▼────────────────────▼─────────────────────┐        │
│   │                      Prometheus                                 │        │
│   │  • DCGM_FI_DEV_GPU_UTIL (GPU utilization)                      │        │
│   │  • kafka_consumergroup_lag (demand signal)                     │        │
│   │  • tritonserver_request_count (throughput)                     │        │
│   └─────────────────────┬──────────────────────────────────────────┘        │
│                         │ PromQL queries                                     │
│                         ▼                                                    │
│   ┌─────────────────────────────────────────────────────────────────┐       │
│   │                   GPU Autoscaler (KEDA External Scaler)         │       │
│   │  ┌───────────────────────────────────────────────────────────┐  │       │
│   │  │ Policy Engine: OR / AND / WEIGHTED                        │  │       │
│   │  │ Stability: Hysteresis + Cooldown + Activation Threshold   │  │       │
│   │  └───────────────────────────────────────────────────────────┘  │       │
│   └─────────────────────┬───────────────────────────────────────────┘       │
│                         │ gRPC (KEDA protocol)                               │
│                         ▼                                                    │
│   ┌─────────────────────────────────────────────────────────────────┐       │
│   │                          KEDA                                    │       │
│   │  ScaledObject → HPA → Deployment replicas                       │       │
│   └─────────────────────────────────────────────────────────────────┘       │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

The three data paths are:

1. **Workload Data Path**: Inference requests flow from the producer through Kafka to the worker and Triton Inference Server, with results published to an output topic.

2. **Metrics and Observability Path**: DCGM Exporter, Triton, and Kafka export metrics to Prometheus, which are visualized through Grafana dashboards and queried by the benchmark tool.

3. **Autoscaling Control Path**: KEDA invokes the custom external scaler via gRPC; the scaler queries Prometheus, evaluates the multi-metric policy, and returns scaling signals that KEDA translates into HPA-driven replica adjustments.

#### 3.1.2 Design Principles

The system was designed around the following principles:

- **Extensibility through the KEDA protocol**: Rather than building a custom Kubernetes controller, the system leverages KEDA's external scaler gRPC interface, ensuring compatibility with the broader KEDA ecosystem.
- **Metadata-driven configuration**: All scaler behavior is controlled through ScaledObject metadata keys, making it reusable across different workloads without code changes.
- **Separation of concerns**: Metric collection (Prometheus), policy evaluation (scaler), orchestration (KEDA/HPA), and workload management (Kubernetes) are cleanly separated.
- **Operational stability**: Hysteresis, cooldown, and activation thresholds prevent the oscillatory behavior that plagues naive threshold-based autoscalers.

### 3.2 Event Collection Layer: Prometheus Integration

The platform delegates all metric collection to Prometheus, which scrapes multiple metric sources:

- **DCGM Exporter** (port 9400): GPU utilization, memory usage, temperature, power consumption.
- **Triton Inference Server** (port 8002): Request counts, inference latency, batch utilization.
- **Kafka Exporter**: Consumer group lag, partition offsets, broker metrics.

The scaler interacts with Prometheus through a dedicated Go client wrapper (`internal/prom/prom.go`) that:

1. Creates a Prometheus API client using the official `prometheus/client_golang` library.
2. Executes **instant queries** with configurable timeouts.
3. Handles both **vector** and **scalar** response types, extracting the first sample value from vectors.
4. Defines a sentinel error `ErrNoData` for empty query results, which the scaler converts to a zero-valued metric rather than treating as a fatal error.

```go
// Core query function (simplified)
func (c *Client) QueryScalar(ctx context.Context) (float64, error) {
    ctx2, cancel := context.WithTimeout(ctx, c.timeout)
    defer cancel()

    val, _, err := c.api.Query(ctx2, c.query, time.Now())
    if err != nil {
        return 0, err
    }

    switch v := val.(type) {
    case model.Vector:
        if len(v) == 0 {
            return 0, ErrNoData
        }
        return float64(v[0].Value), nil
    case *model.Scalar:
        return float64(v.Value), nil
    default:
        return 0, ErrNoData
    }
}
```

This design ensures that transient metric unavailability (e.g., during Prometheus restarts or scrape gaps) is handled gracefully rather than causing cascading failures in the autoscaling control loop.

### 3.3 The KEDA External Scaler: Core Engine

The external scaler is the primary scientific contribution of this project. Implemented as a Go gRPC service in `app/scalers/keda-gpu-scaler/`, it fulfills the KEDA external scaler contract through three methods:

#### 3.3.1 `GetMetricSpec`

This method declares the metric name and target value to KEDA. It reads `metricName` and `targetSize` from ScaledObject metadata, with defaults of `gpu_external_metric` and `1` respectively. This information is used by KEDA to create and configure the underlying HPA.

#### 3.3.2 `IsActive`

This is the most complex method and implements the full scaling decision pipeline. The complete algorithm can be formalized as a state machine with seven sequential stages:

1. **Metadata parsing**: Extracts and validates all configuration from ScaledObject metadata.
2. **Metric querying**: Iterates over all configured metrics and queries Prometheus for each.
3. **Policy evaluation**: Applies the selected policy (OR, AND, or WEIGHTED) to determine activation.
4. **State management**: Retrieves or creates per-ScaledObject state using a thread-safe map.
5. **Hysteresis computation**: Calculates separate up-threshold and down-threshold based on the configured hysteresis percentage.
6. **Cooldown enforcement**: Ensures minimum time between state transitions.
7. **Result return**: Returns the final activation decision to KEDA.

The full `IsActive` decision process can be expressed as the following state machine:

```
IsActive(ScaledObjectRef) → (bool, error)
├── 1. cfg ← parseConfig(metadata)
│   └── if error → return error (e.g., missing prometheusUrl)
├── 2. values, noData ← queryMetrics(ctx, cfg.prometheusUrl, cfg.metrics)
│   └── for each metric: query Prometheus, handle ErrNoData as value=0
├── 3. result ← evaluatePolicy(cfg, values)
│   ├── Compute anyAbove, allAbove, Score, MaxValue
│   └── Apply policy: OR → anyAbove, AND → allAbove, WEIGHTED → Score > T
├── 4. stateKey ← namespace + "/" + name
│   ├── mu.Lock()
│   └── st ← states[stateKey] or create new state{active: false}
├── 5. Compute hysteresis thresholds:
│   ├── thrUp   = T × (1 + h)
│   └── thrDown = max(0, T × (1 - h))
├── 6. State transition logic:
│   ├── if !st.active AND value >= thrUp AND cooldown elapsed:
│   │   └── st.active = true, st.transition = now
│   ├── if st.active AND value <= thrDown AND cooldown elapsed:
│   │   └── st.active = false, st.transition = now
│   └── else: retain current state
├── 7. mu.Unlock()
└── return IsActiveResponse{Result: st.active}
```

This state machine ensures that every call to `IsActive` is idempotent with respect to concurrent access and deterministic given the same Prometheus state. The separation between policy evaluation (step 3) and state transition (step 6) is deliberate: the policy engine computes the raw decision, while the state logic applies smoothing through hysteresis and temporal gating through cooldown.

**Concurrency model**: The `queryMetrics` call (step 2) occurs *outside* the mutex-protected critical section. Since Prometheus HTTP queries may take several hundred milliseconds, holding the lock during network I/O would serialize all KEDA polling cycles. Instead, the lock is acquired only for the in-memory state transition (steps 4-7), which executes in microseconds. This design supports dozens of concurrent ScaledObjects without contention.

#### 3.3.3 `GetMetrics`

Returns the current composite metric value to KEDA for replica count computation. For weighted policies, the score (weighted sum) is returned; for OR/AND policies, the maximum individual metric value is returned. Values are rounded to integers via `math.Round` before conversion to `int64`.

#### 3.3.4 Configuration Model

The scaler accepts the following metadata keys, all specified in the ScaledObject trigger:

| Key | Required | Default | Description |
|-----|----------|---------|-------------|
| `prometheusUrl` | Yes | — | Prometheus endpoint (http:// or https://) |
| `timeout` | No | `5` | Query timeout in seconds |
| `policy` | No | `or` | Metric combination strategy |
| `activationThreshold` | No | `0` | Minimum score for activation |
| `hysteresisPercent` | No | `0` | Hysteresis band (as ratio, e.g., 0.1 = 10%) |
| `cooldownSeconds` | No | `0` | Minimum time between state transitions |
| `metric.<name>.query` | Yes* | — | PromQL query for a named metric |
| `metric.<name>.weight` | No | `1` | Weight for weighted policy |
| `metricName` | No | `gpu_external_metric` | KEDA metric name |
| `targetSize` | No | `1` | Target value for scaling |

Metric definitions are discovered dynamically by scanning metadata keys with the `metric.` prefix. Keys are split into three parts (`metric.<name>.<field>`), enabling arbitrary numbers of metrics to be configured without schema changes.

### 3.4 Multi-Dimensional Policy Engine

The policy engine is the core innovation of the scaler. It evaluates multiple metrics simultaneously and produces both an activation decision (boolean) and a numeric score.

#### 3.4.1 Score Computation Algorithm

```
Input:  metrics[] with (name, query, weight), activationThreshold T
Output: PolicyResult { Active, Score, MaxValue }

anyAbove ← false
allAbove ← true
Score    ← 0
MaxValue ← 0

for each metric m in metrics:
    value ← query_prometheus(m.query)
    MaxValue ← max(MaxValue, value)
    Score    ← Score + (m.weight × value)
    if value > T:
        anyAbove ← true
    else:
        allAbove ← false

switch policy:
    case "or":      Active ← anyAbove
    case "and":     Active ← allAbove
    case "weighted": Active ← (Score > T)
```

#### 3.4.2 Policy Semantics

**OR Policy**: The scaler is active if *any* metric exceeds the activation threshold. This is the most sensitive policy, suitable for situations where any single indicator of overload should trigger scaling. The metric value returned to KEDA is `MaxValue`.

**AND Policy**: The scaler is active only if *all* metrics exceed the activation threshold. This is the most conservative policy, useful for avoiding false positives when individual metrics may spike independently. The metric value returned is `MaxValue`.

**WEIGHTED Policy**: The scaler is active if the weighted sum of all metric values exceeds the activation threshold. This allows operators to express relative importance: for example, weighting Kafka lag at 0.6 and GPU utilization at 0.4 prioritizes demand anticipation over current saturation. The metric value returned is `Score`.

#### 3.4.3 Weight Selection Rationale

The default Helm chart configuration demonstrates the intended weight selection:

```yaml
metrics:
  gpuUtil:
    query: "avg(DCGM_FI_DEV_GPU_UTIL)"
    weight: "0.4"
  kafkaLag:
    query: "sum(kafka_consumergroup_lag{consumergroup='inference-workers'})"
    weight: "0.6"
```

The higher weight on Kafka lag reflects the design philosophy that proactive scaling (responding to pending demand) is more valuable than reactive scaling (responding to current saturation). This aligns with the asynchronous pipeline architecture where lag accumulation precedes GPU saturation.

### 3.5 Stability Control Mechanisms

Scaling instability — rapid oscillation between scale-up and scale-down — is a well-known problem in autoscaling systems. Without mitigation, a naive threshold-based scaler can enter a flapping cycle: metric rises above threshold → scale up → load distributed → metric drops → scale down → load concentrates → metric rises → scale up again. This project implements three layered mechanisms to prevent this pathological behavior.

#### 3.5.1 Activation Threshold

A minimum score below which the scaler reports as inactive, preventing scaling from noise or minimal background activity. Default: `10`. This floor ensures that background GPU utilization (e.g., driver overhead, idle power draw) or residual Kafka lag (e.g., a few uncommitted offsets) does not trigger unnecessary scaling.

#### 3.5.2 Hysteresis

The hysteresis mechanism creates an asymmetric band around the activation threshold, requiring a higher value to activate and a lower value to deactivate:

```
thrUp   = T × (1 + h)    // Threshold to activate
thrDown = T × (1 - h)    // Threshold to deactivate (floored at 0)
```

Where `T` is the activation threshold and `h` is the hysteresis ratio.

This prevents rapid toggling when the metric value hovers near the threshold. The state transition diagram illustrates the behavior:

```
                    value ≥ thrUp
    ┌──────────┐  ─────────────────▶  ┌──────────┐
    │ INACTIVE │                      │  ACTIVE  │
    │          │  ◀─────────────────  │          │
    └──────────┘    value ≤ thrDown   └──────────┘
         │                                  │
         │ thrDown < value < thrUp          │ thrDown < value < thrUp
         └─────── NO CHANGE ───────────────┘
```

For example, with `T = 50` and `h = 0.1`:
- `thrUp = 50 × 1.1 = 55` (must reach 55% to activate)
- `thrDown = 50 × 0.9 = 45` (must drop to 45% to deactivate)
- Dead zone: [45, 55] — metric values in this range do **not** change the current state

This 10-point dead zone absorbs the natural volatility of GPU utilization, which can fluctuate by 5-15% between consecutive KEDA polling cycles. The implementation uses approximate comparison functions (`approxLTE` and `approxGTE`) with a relative tolerance of `10⁻⁹` to handle floating-point arithmetic edge cases:

```go
func approxGTE(a, b float64) bool {
    if a >= b {
        return true
    }
    return math.Abs(a-b) <= tolerance * math.Max(1, math.Max(math.Abs(a), math.Abs(b)))
}
```

#### 3.5.3 Cooldown

A minimum duration between state transitions. After changing from active to inactive (or vice versa), the scaler holds its current state for the configured cooldown period regardless of metric values. Default: `30` seconds.

The cooldown mechanism addresses a different class of instability than hysteresis: temporal instability. Even with hysteresis, a sudden metric spike followed by an immediate drop could cause activation followed by rapid deactivation. The cooldown ensures that once the system commits to a state change, it maintains that state long enough for the scaling action to take effect and for the system to reach a new equilibrium.

The cooldown is checked *before* evaluating hysteresis thresholds:

```go
if time.Since(st.transition) < cooldownDuration {
    // Retain current state regardless of metric values
    return st.active
}
```

This ordering is important: even if the metric value has clearly crossed a hysteresis threshold, the cooldown gate prevents the transition. This provides a hard temporal floor below which no state changes occur.

#### 3.5.4 Per-ScaledObject State Management

State is tracked per ScaledObject using a `namespace/name` key into a thread-safe map protected by a `sync.Mutex`. Each state entry records:
- `active`: Current activation status.
- `value`: Last observed metric value.
- `transition`: Timestamp of the last state change.

The mutex is acquired only around the state transition logic, not during Prometheus network queries, minimizing critical-section latency and avoiding contention under concurrent KEDA polling.

#### 3.5.5 Combined Effect

The three mechanisms compose as a pipeline:

```
Metric Value → [Activation Threshold] → [Cooldown Gate] → [Hysteresis Band] → State Decision
```

1. If the metric value is below the activation threshold, the scaler is unconditionally inactive.
2. If a cooldown period is active, the current state is maintained regardless.
3. If both checks pass, hysteresis determines whether the value is sufficient to change state.

This layered approach ensures robust scaling behavior even under adversarial metric conditions (rapid oscillation, intermittent Prometheus failures, burst-then-idle traffic patterns).

### 3.6 Inference Pipeline Architecture

The inference pipeline in `app/workloads/inference/` provides a realistic workload for evaluating the autoscaler.

#### 3.6.1 Kafka Worker

The Kafka worker (`kafka-worker/`) is a Go service implementing the `sarama.ConsumerGroupHandler` interface. It:

1. Joins a Kafka consumer group (`inference-workers`).
2. Consumes `InferenceRequest` messages from an input topic.
3. Deserializes the request and calls Triton Inference Server via a gRPC client.
4. Captures inference latency and result metadata.
5. Publishes `InferenceResult` messages to an output topic.
6. Marks consumed messages for offset commit.

The worker uses `sarama.NewBalanceStrategyRoundRobin()` for partition assignment and `sarama.OffsetNewest` for initial offset, ensuring new workers begin processing from the latest messages.

#### 3.6.2 Triton Client

The Triton client wrapper (`triton_client.go`) establishes a gRPC connection to Triton Inference Server and provides an `Infer()` method that:
- Validates input tensor dimensions (3 × 224 × 224 = 150,528 float32 values for ResNet-50).
- Sends inference requests and collects responses.
- Returns the top predicted class and confidence score.

#### 3.6.3 Load Producer

The producer (`producer/`) generates synthetic inference requests with configurable patterns:

| Pattern | Behavior |
|---------|----------|
| `constant` | Fixed RPS throughout the test |
| `ramp-up` | Linearly increasing RPS |
| `burst` | Periodic high-intensity spikes |
| `sine` | Sinusoidal RPS variation |

Each request contains a unique ID, timestamp, and a flattened image tensor of random float32 values matching ResNet-50 input dimensions.

#### 3.6.4 Triton Inference Server

The project deploys NVIDIA Triton Inference Server (version 24.01-py3) with a ResNet-50 model configured for dynamic batching. The Triton deployment includes:
- GPU resource requests and limits (1 NVIDIA GPU per pod).
- Node selector for GPU-labeled nodes (`nvidia.com/gpu: "true"`).
- Tolerations for GPU node taints.
- Health probes via HTTP `/v2/health/ready` endpoint.

### 3.7 Benchmarking Framework

The benchmarking tool (`app/benchmark/`) is a standalone Go CLI built with the Cobra command framework, designed for systematic evaluation of autoscaling strategies.

#### 3.7.1 Architecture

The benchmark tool is composed of five internal packages:

| Package | Responsibility |
|---------|----------------|
| `config` | YAML configuration loading with defaults and CLI override |
| `load` | HTTP load generation with configurable patterns |
| `metrics` | Prometheus metric collection at configured intervals |
| `scenario` | Orchestration of warmup/load/cooldown phases |
| `results` | Export to JSON, CSV, and Markdown formats |

#### 3.7.2 Scenario Execution Model

Each benchmark run follows a structured three-phase model:

1. **Warmup Phase**: Low-intensity traffic to establish baseline metrics and warm caches.
2. **Load Phase**: Main test period with the configured traffic pattern, RPS, and worker count. Progress is reported every 10 seconds.
3. **Cooldown Phase**: Traffic cessation to observe scale-down behavior and recovery time.

Throughout all phases, the Prometheus collector samples configured metrics (GPU utilization, Kafka lag, replica count, latency) at 5-second intervals, building time series for post-hoc analysis.

#### 3.7.3 Load Generation Engine

The load generator (`internal/load/generator.go`) implements a worker-pool pattern with rate-controlled dispatch. The architecture uses three concurrent components:

1. **Rate Controller**: A ticker fires every 100ms (10 ticks/second), and at each tick dispatches `baseRate = RPS / 10` requests into a bounded work channel.
2. **Worker Pool**: A fixed number of goroutines (`workers`, default 10) consume from the work channel and execute HTTP requests against the target.
3. **Result Collector**: Each completed request (success or failure) is recorded in a thread-safe slice protected by `sync.Mutex`, while an `atomic.Int64` counter provides lock-free request counting for progress reporting.

The generator supports four traffic patterns, each implemented as a mathematical function of elapsed time:

**Constant Pattern** — Fixed rate throughout the test:
```
rate(t) = baseRate
```

**Ramp-Up Pattern** — Linear increase from 0 to full RPS:
```
rate(t) = baseRate × (t / T_total)
```
Where `t` is elapsed time and `T_total` is total duration. This pattern simulates organic traffic growth.

**Sine Pattern** — Sinusoidal oscillation between 20% and 100% of target RPS:
```
rate(t) = baseRate × (0.6 + 0.4 × sin(t/T_total × 6π))
```
This produces 3 complete oscillation cycles over the test duration, simulating periodic workload variation.

**Burst Pattern** — Periodic 2× spikes every 10 seconds:
```
rate(t) = { 2 × baseRate  if (t mod 10s) < 2s
          { baseRate / 2   otherwise
```
This creates a 2-second burst at double intensity followed by 8 seconds at half intensity, producing the most challenging conditions for autoscaler stability.

After the load phase completes, the generator computes comprehensive statistics using percentile calculations (via the `montanaflynn/stats` library):

| Statistic | Description |
|-----------|-------------|
| `TotalRequests` | Count of all requests dispatched |
| `SuccessCount` / `ErrorCount` | Breakdown by HTTP status (≥400 = error) |
| `LatencyP50, P95, P99` | Percentile latencies from recorded durations |
| `LatencyMin, Max, Avg` | Boundary and mean latencies |
| `ActualRPS` | Measured throughput: `total / duration` |

#### 3.7.4 Pre-Built Scenarios

The repository ships with three scenario configurations:

- **`default.yaml`**: GPU-oriented scenario targeting Triton with GPU utilization monitoring.
- **`cpu-baseline.yaml`**: CPU-only baseline for control comparison.
- **`hybrid-burst.yaml`**: Combined GPU utilization and Kafka lag with burst traffic patterns.

These scenarios provide a ready-made comparative framework for evaluating the three autoscaling strategies.

#### 3.7.5 Data Export

The benchmark tool exports results in three formats:
- **JSON**: Complete structured output including all time series data.
- **CSV**: Tabular format for statistical analysis and visualization.
- **Markdown**: Human-readable summary tables suitable for inclusion in reports.

### 3.8 Deployment and Infrastructure

#### 3.8.1 Helm Umbrella Chart

The Helm chart (`charts/autoscaler/`) packages the entire platform as a single deployable unit. The chart includes templates for:

- **Scaler Deployment**: The custom KEDA external scaler with gRPC health probes.
- **Triton Deployment**: NVIDIA Triton with GPU resource requests and model repository.
- **Kafka Worker Deployment**: Consumer workers with Kafka and Triton connection configuration.
- **Producer Deployment**: Load generator (disabled by default).
- **DCGM Exporter DaemonSet**: GPU metrics collection on every GPU node.
- **ScaledObjects**: KEDA scaling configurations for both workers and Triton.
- **ConfigMaps**: Grafana dashboard auto-import.

The chart declares three sub-chart dependencies:
- **KEDA** (kedacore): Event-driven autoscaling operator.
- **Prometheus** (prometheus-community): Metric aggregation.
- **Grafana** (grafana): Visualization.

Environment-specific values files support deployment on:
- **GKE** (`values-gke.yaml`): Google Kubernetes Engine with NVIDIA T4/L4 GPUs.
- **Alibaba Cloud** (`values-alibaba.yaml`): Elastic Kubernetes Service.
- **Kubeadm** (`values-kubeadm.yaml`): Bare-metal installations with manual GPU operator setup.

#### 3.8.2 GKE Infrastructure with Terraform

The `infra/gke/` directory contains Terraform configuration for provisioning a production-ready GKE cluster:

- **VPC and Subnetwork**: Dedicated network with separate secondary ranges for pods and services.
- **Private Cluster**: Nodes on private IPs with public control plane access for `kubectl`.
- **Default Node Pool**: Non-GPU workloads with cluster autoscaling (1-3 nodes), spot VM support.
- **GPU Node Pool**: Scale-to-zero GPU nodes with guest accelerator configuration, automatic GPU driver installation, SSD storage for model loading, and node taints to prevent non-GPU workloads from scheduling.
- **Artifact Registry**: Container image storage in the same GCP region.
- **Workload Identity**: Secure pod-to-GCP authentication without static credentials.

Cost optimization is a recurring theme: spot VMs reduce costs by approximately 70%, scale-to-zero GPU pool eliminates idle GPU charges, and minimal logging reduces Stackdriver costs.

### 3.9 Observability Stack

Observability serves three purposes in this project: metric ingestion for autoscaling, real-time debugging of scaling behavior, and evidence collection for benchmarking.

#### 3.9.1 Prometheus Configuration

Prometheus scrapes four metric sources:
1. DCGM Exporter (GPU metrics)
2. Triton Inference Server (model serving metrics)
3. Kafka Exporter (consumer lag metrics)
4. Node Exporter (system-level metrics)

#### 3.9.2 Grafana Dashboards

Three production-ready dashboards are provided:

**GPU Autoscaler Overview**: System health statistics (GPU count, utilization, replica count), GPU metrics over time (per-device utilization, memory, temperature), scaling behavior correlation, and workload performance (latency heatmap, throughput).

**Benchmark Comparison**: Bar gauges comparing latency and efficiency across strategies, time series with strategy overlay, and a summary comparison table.

**KEDA Scaler Debug**: Deep-dive into scaler internals including active/inactive state, raw metric values, combined policy score, desired vs. actual replicas, and scale event timeline.

#### 3.9.3 Next.js Operator Dashboard

A dedicated web-based operator dashboard (`dashboard/`) was built using **Next.js** (React) with the **shadcn/ui** component library to provide real-time cluster visibility and demonstration capabilities. The dashboard serves as both a monitoring tool during development and a demonstration interface for presenting the autoscaling platform to stakeholders.

**Architecture**: The dashboard is structured as a client-side React application that polls backend API routes every 2 seconds. The API layer (`app/api/`) proxies requests to the Kubernetes API server, abstracting authentication and namespace management from the frontend.

**Components**: The dashboard comprises six purpose-built components:

| Component | Purpose |
|-----------|--------|
| `StatusCards` | Four summary cards showing total pod count, producer load status, system health, and Triton inference server state. Clicking the pod card opens a detailed modal with namespace filtering and per-pod log access. |
| `ArchitectureGraph` | Interactive visual representation of the system architecture showing data flow between Producer → Kafka → Worker → Triton, with real-time status indicators (green/yellow/red) reflecting actual pod states. |
| `KedaMetrics` | Displays current KEDA metric values from the HPA, showing the autoscaler's computed metric and desired vs. actual replica counts. |
| `LoadControl` | Interface for scaling the producer deployment up/down, enabling operators to generate controlled traffic for demonstrations and testing. |
| `EventsFeed` | Real-time stream of Kubernetes events (scaling events, pod scheduling, health check failures) filtered to the autoscaler namespace. |
| `LogViewer` | In-browser log viewer with streaming output for any selected pod, supporting debugging without `kubectl` access. |

**State Management**: The dashboard uses React `useState` and `useEffect` hooks with a 2-second polling interval. Pod and deployment data is fetched from a unified `/api/status` endpoint, while KEDA metrics, events, and logs use dedicated endpoints.

**Operational Value**: During the development and debugging process, the dashboard proved invaluable for observing scaling behavior in real-time. The ability to adjust producer load through the UI and immediately observe KEDA's scaling response, pod scheduling, and GPU utilization changes provided a feedback loop that accelerated the tuning of threshold and hysteresis parameters.

### 3.10 Summary of Scientific Contributions

The primary scientific and engineering contributions of this project are:

1. **A configurable multi-metric policy engine for KEDA**: Supporting OR, AND, and weighted combination of arbitrary Prometheus metrics, with no modification to KEDA itself.

2. **Integrated stability controls**: Hysteresis, cooldown, and activation thresholds that work together to prevent scaling oscillation, implemented with per-ScaledObject state tracking and thread-safe concurrency.

3. **A complete GPU inference autoscaling testbed**: Combining the custom scaler with Kafka, Triton, Helm packaging, and a structured benchmarking framework to enable reproducible comparative evaluation.

4. **Infrastructure-as-code for GPU Kubernetes deployments**: Terraform-provisioned GKE clusters with cost-optimized GPU node pools, demonstrating production-ready deployment patterns for GPU autoscaling research.

### 3.11 Project Evolution Timeline

The development of the GPU autoscaling platform followed an iterative methodology spanning approximately 19 weeks (September 2025 – January 2026). Each phase built upon the previous one, progressively expanding the scope from a minimal scaler prototype to a full-stack experimental platform. This evolution was not planned upfront but emerged organically as the project's scope expanded to meet research requirements.

#### Phase 1: Initial Scaler Foundation (September 21 – October 12, 2025)

The project began with the core hypothesis: can KEDA's external scaler gRPC interface support custom GPU-aware scaling logic? This phase focused exclusively on answering that question through a minimal implementation.

**Key deliverables**:
- Initial project structure and Go module scaffolding.
- Prometheus client boilerplate (`prom.go`) with `NewClient` and `QueryScalar` functions.
- First gRPC server skeleton implementing the external scaler contract.
- Dependency management with `go.mod` referencing `kedacore/keda/v2` and `prometheus/client_golang`.

This phase validated the fundamental feasibility of the approach: a standalone Go binary could register as a KEDA external scaler, receive ScaledObject metadata, and return meaningful metric values.

#### Phase 2: Local Infrastructure and Testing (October 14 – 15, 2025)

With the core scaler functional, the focus shifted to creating a testable local environment.

**Key deliverables**:
- Kind (Kubernetes in Docker) cluster configuration for local development.
- Multi-stage Dockerfile for the scaler binary (build stage with Go toolchain, runtime stage with minimal Alpine image).
- Makefile automation for build, push, and deploy workflows.
- RBAC configuration and Helm deployment scripts.
- Local observability stack (Prometheus + Grafana) deployed via Helm.
- Enhanced error handling, structured logging (`slog`), and graceful shutdown.

#### Phase 3: Multi-Metric Policy Engine (October 15 – 19, 2025)

This phase represents the core scientific contribution. The scaler evolved from a single-metric prototype to a configurable multi-metric policy engine.

**Key deliverables**:
- Externalized configuration parsing into `config.go` with dynamic metric discovery from `metric.<name>.query/weight` keys.
- Implementation of OR, AND, and WEIGHTED policy evaluation.
- Hysteresis-based state management on `IsActive` with per-ScaledObject state tracking.
- Comprehensive test suite (`server_test.go`) with table-driven tests and mock Prometheus server.
- Minimal Helm chart for deployment.
- Metric rounding fix and documentation updates.

This was the most technically intense period, with 11 commits in 5 days covering the policy engine, configuration model, and test coverage.

#### Phase 4: Platform Expansion (December 12, 2025)

After validating the scaler in isolation, the project scope expanded significantly to create a complete experimental testbed.

**Key deliverables** (in a single day of intensive work):
- **Benchmark CLI** (`app/benchmark/`): Full load generation and metric collection tool with Cobra CLI, YAML config, worker pool, and multi-format result export.
- **Inference workload** (`app/workloads/inference/`): Kafka worker consumer, Triton gRPC client, and load producer — the complete asynchronous inference pipeline.
- **Grafana dashboards**: Three production-quality dashboards replacing the initial basic dashboard.
- **Helm umbrella chart** (`charts/autoscaler/`): Comprehensive chart packaging the entire platform with environment-specific values files.
- Removal of Windows Ansible infrastructure (early infrastructure choice that was superseded).

#### Phase 5: Infrastructure Pivot to GKE (December 13, 2025)

The most significant architectural decision of the project: migrating from local Kind clusters to Google Kubernetes Engine for production-grade GPU support.

**Key deliverables**:
- Complete Terraform configuration for GKE cluster provisioning (`infra/gke/`).
- Private cluster with separate default and GPU node pools.
- Scale-to-zero GPU pool with spot VM support for cost optimization.
- Artifact Registry for container image management.
- VPC networking with dedicated pod and service CIDR ranges.

This pivot was driven by the need for real NVIDIA GPU hardware, which is not available in Kind clusters. The Terraform approach was chosen over manual provisioning to ensure reproducibility and support destroy/recreate workflows for cost management.

**GPU Quota Challenge**: A significant practical obstacle encountered during this phase was Google Cloud's GPU quota system. By default, new GCP projects have a GPU quota of zero. Requesting an increase required submitting a formal request through the GCP console, which involved:
- Justifying the need for GPU resources (research purpose, expected usage).
- Specifying the GPU type (NVIDIA Tesla T4) and region (europe-west1).
- Waiting for manual approval from Google's quota team.

This process added several days of delay to the project timeline, as the quota increase was not automatic. The experience highlighted a real-world operational challenge in cloud GPU provisioning: even with valid billing and project configuration, GPU resources are subject to supply constraints and manual approval processes, reflecting the global GPU shortage that has affected cloud providers since the rise of large language model training demand.

#### Phase 6: Operator Dashboard and Refinements (January 2026)

The final phase focused on operational tooling and end-to-end validation.

**Key deliverables**:
- **Next.js operator dashboard** with real-time cluster monitoring, load control, and log viewing.
- Prometheus configuration for Kafka metrics scraping.
- Kafka worker resilience improvements (soft-fail Triton connection, resource optimization).
- Producer workload optimization.
- KEDA metric display enhancements in the dashboard.

#### Development Methodology Summary

| Phase | Timeline | Commits | Focus |
|-------|----------|---------|-------|
| 1. Foundation | Sep 21 – Oct 12 | 5 | Core scaler prototype |
| 2. Infrastructure | Oct 14 – 15 | 9 | Local Kind cluster, Docker, CI |
| 3. Policy Engine | Oct 15 – 19 | 11 | Multi-metric policies, tests |
| 4. Platform | Dec 12 | 5 | Benchmark, inference, Helm |
| 5. GKE Pivot | Dec 13 | 2 | Terraform, GPU infrastructure |
| 6. Dashboard | Jan 16 – 17 | 3 | Operator UI, refinements |

The commit history reveals an important pattern: the project's scope expanded through discrete growth phases rather than continuous incremental growth. Each phase was preceded by a period of research and design, followed by intensive implementation. This reflects the nature of systems research, where each layer must be functional before the next can be meaningfully built.

### 3.12 Detailed Testing Methodology

This section describes the testing strategy in depth, covering the mock infrastructure design, test patterns, and coverage analysis.

#### 3.12.1 Mock Prometheus Server Design

The scaler test suite relies on a carefully designed mock Prometheus server built with Go's `httptest.Server`. The mock intercepts HTTP requests to `/api/v1/query` and returns pre-configured JSON responses keyed by the PromQL query string:

```go
// mockPrometheusServer creates an httptest server that returns
// canned responses per query.
func mockPrometheusServer(t *testing.T, responses map[string]string) *httptest.Server {
    return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        query := r.FormValue("query")
        resp, ok := responses[query]
        if !ok {
            t.Fatalf("unexpected query received: %s", query)
        }
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write([]byte(resp))
    }))
}
```

This design has three important properties:

1. **Query-level granularity**: Each PromQL query maps to its own response, enabling tests to configure different values for each metric in multi-metric scenarios.
2. **Fail-fast on unexpected queries**: Any query not in the response map causes an immediate test failure, preventing silent false positives.
3. **URL substitution**: The test replaces the `prometheusUrl` in metadata with the mock server's URL, ensuring complete isolation from real Prometheus instances.

A helper function generates properly formatted Prometheus vector responses:

```go
func promVectorResponse(value float64) string {
    num := strconv.FormatFloat(value, 'f', -1, 64)
    return fmt.Sprintf(`{"status":"success","data":{"resultType":"vector",
        "result":[{"metric":{},"value":[0,"%s"]}]}}`, num)
}
```

#### 3.12.2 Table-Driven Test Pattern

All scaler tests use Go's table-driven test pattern, where each test case is a struct containing inputs and expected outputs. This approach enables:

- **Comprehensive coverage**: Each test function covers 5-7 cases, from normal operation to edge cases.
- **Self-documenting tests**: Each case has a descriptive `name` field.
- **Easy extensibility**: Adding a new test case requires only a new struct entry.

For example, `TestIsActive` covers 7 distinct scenarios:

| Case | Input | Expected | What it Validates |
|------|-------|----------|-------------------|
| Value above threshold | GPU=75, threshold=50 | Active | Basic activation |
| Value below threshold | GPU=25, threshold=50 | Inactive | Basic deactivation |
| Missing Prometheus URL | No URL in metadata | Error | Input validation |
| No metric queries defined | Empty metrics | Inactive | Graceful empty config |
| Prometheus returns empty | Empty vector result | Inactive | No-data handling |
| Weighted active | GPU=60×0.7 + demand=40×0.3 = 54 > 50 | Active | Multi-metric scoring |
| Weighted inactive | Same values, threshold=90 | Inactive | Threshold boundary |

#### 3.12.3 Stateful Behavior Tests

`TestIsActiveHysteresis` and `TestIsActiveCooldown` validate the scaler's stateful behavior through sequential call patterns:

**Hysteresis Test** — Verifies asymmetric transition thresholds (config: `T=50, h=0.1`):
1. GPU=60 → **Active** (initial activation: 60 > thrUp=55)
2. GPU=50 → **Still active** (50 > thrDown=45, remains in active state)
3. GPU=44 → **Inactive** (44 < thrDown=45, crosses down-threshold)
4. GPU=54 → **Still inactive** (54 < thrUp=55, in dead zone)
5. GPU=55 → **Active again** (55 ≥ thrUp=55, crosses up-threshold)

This sequence validates that the scaler correctly maintains state within the hysteresis band and only transitions when the relevant directional threshold is crossed.

**Cooldown Test** — Verifies temporal gating (config: `cooldown=1s`):
1. GPU=60 → **Active** (initial activation)
2. GPU=0 (immediately) → **Still active** (cooldown not elapsed)
3. Sleep 1.1s, GPU=0 → **Inactive** (cooldown expired, transition allowed)

The use of real `time.Sleep` in the cooldown test means it actually validates the temporal behavior rather than using mocked time, providing stronger guarantees at the cost of slightly slower test execution.

#### 3.12.4 Coverage Analysis

The test suite covers the following critical paths:

| Component | Tests | Coverage Focus |
|-----------|-------|----------------|
| `IsActive` | 7 table cases + 2 stateful tests | All policy types, error paths, state management |
| `GetMetricSpec` | 2 table cases | Default and custom metric/target values |
| `GetMetrics` | 5 table cases | Rounding, weighted vs. max value, no-data, multi-metric |
| Prometheus client | Vector, scalar, no-data, error, timeout | All response types and failure modes |

### 3.13 Deployment Workflow and GCP Infrastructure

This section describes the end-to-end deployment process from bare infrastructure provisioning through to a running autoscaling platform.

#### 3.13.1 GCP Architecture Overview

The production deployment targets Google Cloud Platform with the following architecture:

```
┌─────────────────────────────────────────────────────────────────┐
│                     Google Cloud Platform                        │
│                     Region: europe-west1                         │
│                                                                  │
│   ┌──────────────────────────────────────────────────────────┐  │
│   │                    VPC Network                            │  │
│   │              CIDR: 10.0.0.0/24                            │  │
│   │                                                           │  │
│   │  ┌─────────────────────────────────────────────────────┐ │  │
│   │  │              GKE Cluster (Private)                    │ │  │
│   │  │          Master: 172.16.0.0/28                        │ │  │
│   │  │                                                       │ │  │
│   │  │  ┌──────────────────┐  ┌──────────────────────────┐  │ │  │
│   │  │  │  Default Pool     │  │  GPU Pool                 │  │ │  │
│   │  │  │  e2-medium (1-3)  │  │  n1-standard-4 (0-3)     │  │ │  │
│   │  │  │  Spot VMs         │  │  Spot VMs + T4 GPU       │  │ │  │
│   │  │  │                   │  │  Tainted: NoSchedule     │  │ │  │
│   │  │  │  • KEDA           │  │                          │  │ │  │
│   │  │  │  • Prometheus     │  │  • Triton Server         │  │ │  │
│   │  │  │  • Grafana        │  │  • DCGM Exporter         │  │ │  │
│   │  │  │  • Scaler         │  │                          │  │ │  │
│   │  │  │  • Kafka Workers  │  │                          │  │ │  │
│   │  │  │  • Dashboard      │  │                          │  │ │  │
│   │  │  └──────────────────┘  └──────────────────────────┘  │ │  │
│   │  │                                                       │ │  │
│   │  │  Secondary Ranges:                                    │ │  │
│   │  │    Pods: 10.4.0.0/14  |  Services: 10.8.0.0/20       │ │  │
│   │  └─────────────────────────────────────────────────────┘ │  │
│   └──────────────────────────────────────────────────────────┘  │
│                                                                  │
│   ┌─────────────────────┐  ┌────────────────────────────────┐  │
│   │  Artifact Registry   │  │  Cloud NAT (egress for        │  │
│   │  (Container Images)  │  │   private nodes)               │  │
│   └─────────────────────┘  └────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

**Node Pool Separation**: The architecture uses two node pools with distinct roles:

- **Default Pool** (`e2-medium`, 2 vCPU, 4 GB): Runs all non-GPU workloads including the scaler, Kafka workers, observability stack, and dashboard. Autoscales between 1-3 nodes using GKE's cluster autoscaler.
- **GPU Pool** (`n1-standard-4` + NVIDIA T4, 4 vCPU, 15 GB, 16 GB VRAM): Exclusively for Triton Inference Server. Configured with `nvidia.com/gpu` taint and `NoSchedule` effect to prevent non-GPU pods from being scheduled. Autoscales between 0-3 nodes — the scale-to-zero capability is critical for cost optimization, as GPU nodes cost ~$0.35/hour (spot) vs ~$1.10/hour (on-demand).

**Cost Profile**: Using spot VMs and scale-to-zero GPU pool, the minimum running cost is approximately $0.02/hour (single default node), while a full experimental run with GPU nodes costs approximately $0.40/hour.

#### 3.13.2 Deployment Pipeline

The complete deployment follows a three-stage pipeline:

**Stage 1: Infrastructure Provisioning (Terraform)**
```bash
cd infra/gke
terraform init                    # Initialize providers
terraform plan                    # Review resource creation
terraform apply                   # Provision VPC, GKE, Registry
gcloud container clusters get-credentials gpu-autoscaler --zone europe-west1-b  # Configure kubectl
```

This creates the GKE cluster, VPC, node pools, and Artifact Registry. The GPU node pool starts with 0 nodes to avoid immediate cost.

**Stage 2: Platform Deployment (Helm)**
```bash
# Build and push container images
make -C app/scalers/keda-gpu-scaler docker-push
make -C app/workloads/inference/kafka-worker docker-push

# Deploy the entire platform
helm dependency update charts/autoscaler
helm install autoscaler charts/autoscaler -f charts/autoscaler/values-gke.yaml
```

The Helm install deploys KEDA (operator), Prometheus, Grafana, the custom scaler, Triton, Kafka workers, DCGM exporter, and creates the ScaledObject resources — all in a single command.

**Stage 3: Validation**
```bash
# Verify all pods are running
kubectl get pods -n autoscaler

# Check KEDA ScaledObjects
kubectl get scaledobjects -n autoscaler

# Monitor the HPA created by KEDA
kubectl get hpa -n autoscaler -w
```

#### 3.13.3 GPU Quota and Availability Challenges

A significant operational challenge encountered during the GKE deployment was Google Cloud's GPU quota system. New GCP projects are provisioned with a default GPU quota of **zero** for all accelerator types. Requesting NVIDIA T4 GPUs required:

1. **Quota Increase Request**: Submitted through the GCP IAM & Admin console, specifying the project, region (`europe-west1`), GPU type (`NVIDIA_T4_GPUS`), and requested count.
2. **Justification Email**: Google required a written justification explaining the purpose (academic research on Kubernetes autoscaling), expected duration, and usage pattern.
3. **Approval Wait**: The quota increase request took approximately 2-3 business days for approval, during which no GPU workloads could be deployed.

This delay reflects the broader GPU supply constraints affecting cloud providers. The global demand for GPU compute — driven primarily by large language model training — has led to quota restrictions even for relatively small research allocations (1-3 T4 GPUs). The experience underscored the importance of requesting GPU quotas early in any cloud-based ML infrastructure project.

Additionally, GPU availability varies by region and zone. The T4 GPU was specifically selected because it offers the best cost-to-performance ratio for inference workloads and has wider availability than newer GPU types (A100, L4). The zone `europe-west1-b` was chosen based on documented T4 availability in Google's zone compatibility matrix.

#### 3.13.4 Infrastructure Lifecycle Management

To minimize costs during periods of inactivity (nights, weekends), the infrastructure supports a full destroy/recreate cycle:

```bash
# Destroy everything (stop billing)
helm uninstall autoscaler
terraform destroy

# Recreate when needed (~5 minutes)
terraform apply
helm install autoscaler charts/autoscaler -f charts/autoscaler/values-gke.yaml
```

This workflow was used extensively during the project: infrastructure was provisioned only during active experimentation windows, reducing total cloud spend by an estimated 80% compared to 24/7 operation.

### 3.14 Operator Dashboard Deep Dive

Beyond the summary in Section 3.9.3, the operator dashboard merits detailed discussion as it served both a development and demonstration role.

#### 3.14.1 API Architecture

The dashboard's backend uses Next.js API routes (server-side Node.js functions) that act as a proxy to the Kubernetes API:

| Endpoint | Method | Purpose |
|----------|--------|--------|
| `/api/status` | GET | Returns pods and deployments in the autoscaler namespace |
| `/api/pods` | GET | Returns all pods across all namespaces (for cluster-wide view) |
| `/api/events` | GET | Returns recent Kubernetes events |
| `/api/keda` | GET | Returns HPA metrics for KEDA-managed ScaledObjects |
| `/api/logs` | GET | Streams logs for a specific pod |
| `/api/scale` | POST | Scales a deployment to a specified replica count |

The proxy pattern avoids exposing Kubernetes API credentials to the browser. The backend uses `@kubernetes/client-node` to authenticate with the cluster's in-cluster service account.

#### 3.14.2 Real-Time Monitoring

The dashboard polls `/api/status` every 2 seconds, providing near-real-time visibility into:

- **Pod lifecycle events**: When KEDA triggers a scale-up, the dashboard shows new pods transitioning from Pending → ContainerCreating → Running within seconds.
- **GPU node provisioning**: When a Triton pod is scheduled on the GPU pool and no GPU nodes exist, the dashboard shows the pod in Pending state. The GKE cluster autoscaler provisions a GPU node (~2-3 minutes), and the dashboard reflects the state change as it occurs.
- **Scaling feedback**: The KEDA metrics component shows the current metric value and desired replicas, allowing operators to correlate metric changes with scaling actions in real-time.

#### 3.14.3 Load Control Interface

The `LoadControl` component provides a slider-based interface for adjusting the producer deployment's replica count from 0 to 10. Scaling the producer to 0 stops all traffic generation; scaling to multiple replicas multiplies the request rate. This interface was essential for live demonstrations, where the presenter could:

1. Start with 0 producer replicas (system at rest).
2. Scale to 1 replica (begin traffic generation).
3. Observe KEDA's response through the metrics panel.
4. Scale to 5 replicas (generate significant load).
5. Watch Kafka lag spike, scaler activate, and workers scale up.
6. Scale producers back to 0 and observe graceful scale-down with cooldown.

---

## 4. Case Studies and Validation

This chapter describes the experimental setup, the case studies designed to validate the autoscaling platform, and the methodology for comparative evaluation.

### 4.1 Experimental Environment

#### 4.1.1 Hardware and Software Configuration

The experimental environment consists of:

- **Kubernetes Cluster**: GKE cluster with separate default and GPU node pools.
- **GPU Hardware**: NVIDIA T4 GPUs (Turing architecture, 16 GB VRAM, 65W TDP).
- **Software Stack**: Kubernetes 1.28+, KEDA 2.12+, Go 1.23, NVIDIA driver 535.x, CUDA 12.2.
- **Model**: ResNet-50 (ImageNet classification) deployed on Triton Inference Server 24.01.

#### 4.1.2 Monitoring Configuration

Monitoring parameters for all experiments:

| Parameter | Value |
|-----------|-------|
| Prometheus scrape interval | 15s |
| KEDA polling interval | 15s |
| Benchmark metric collection interval | 5s |
| Default autoscaler cooldown | 30s |
| Hysteresis ratio | 0.1 (10%) |
| Activation threshold | 10 |

#### 4.1.3 Experimental Protocol

Each experiment follows the benchmark tool's three-phase model:
1. **Warmup** (30s): Low-traffic baseline establishment.
2. **Load** (5 min): Main evaluation under the specified traffic pattern.
3. **Cooldown** (60s): Scale-down observation.

Metrics collected include GPU utilization (%), Kafka consumer lag, replica count, latency (p50, p95, p99), throughput (req/s), and error rate.

### 4.2 Case Study 1: CPU-Only Baseline Autoscaling

**Strategy**: Standard Kubernetes HPA using CPU utilization at 50% target.

**Expected Behavior**: Scaling decisions are blind to GPU state. Under GPU-intensive inference workloads, CPU utilization may remain low even as GPU saturation causes latency spikes. The HPA may fail to scale or may scale too slowly.

**Key Metrics**:
- GPU utilization: Not observed by the autoscaler.
- CPU utilization: Primary scaling signal.
- Latency: Expected to spike during GPU saturation before CPU-triggered scaling occurs.
- Kafka lag: Accumulates unnoticed by the autoscaler.

This scenario provides the control baseline against which GPU-aware and hybrid strategies are compared.

### 4.3 Case Study 2: GPU-Only Autoscaling Strategy

**Strategy**: Custom KEDA external scaler with `policy: "or"`, single metric `avg(DCGM_FI_DEV_GPU_UTIL)`, threshold 70%.

**Expected Behavior**: Scaling responds directly to GPU saturation, avoiding the blind spot of CPU-based autoscaling. However, scaling remains reactive — it triggers only after GPU utilization has risen, meaning latency may spike before additional replicas are ready.

**Key Metrics**:
- GPU utilization: Primary and only scaling signal.
- Reaction time: Time from GPU saturation to new replica availability.
- Latency: Expected improvement over CPU-only, but still reactive.

### 4.4 Case Study 3: Hybrid Weighted Strategy

**Strategy**: Custom KEDA external scaler with `policy: "weighted"`, two metrics:
- `avg(DCGM_FI_DEV_GPU_UTIL)` with weight 0.4
- `sum(kafka_consumergroup_lag{consumergroup='inference-workers'})` with weight 0.6

**Expected Behavior**: The weighted combination allows the scaler to detect demand accumulation (Kafka lag) before GPU saturation occurs, enabling proactive scaling. The 60/40 weighting prioritizes demand anticipation over infrastructure monitoring.

**Key Metrics**:
- Combined score: Weighted sum of GPU utilization and normalized Kafka lag.
- Proactive scaling: Whether scaling occurs before GPU saturation.
- Latency stability: Expected to be more stable than reactive strategies.

### 4.5 Case Study 4: Burst Traffic Pattern Analysis

**Strategy**: Hybrid weighted (same as Case Study 3) with `burst` traffic pattern.

**Purpose**: Evaluate the system's response to demand spikes, specifically testing whether:
- Hysteresis prevents oscillation during burst-recovery cycles.
- Cooldown prevents premature scale-down between bursts.
- The weighted policy's demand signal component enables anticipatory scaling for repeat bursts.

### 4.6 Comparative Analysis and Observations

The experimental methodology is designed to compare the three strategies across the following dimensions:

| Dimension | CPU-Only | GPU-Only | Hybrid |
|-----------|----------|----------|--------|
| **Scaling Signal** | CPU utilization | GPU utilization | GPU util + Kafka lag |
| **Signal Type** | Reactive | Reactive | Proactive + Reactive |
| **GPU Awareness** | None | Full | Partial (weighted) |
| **Demand Awareness** | None | None | Full (Kafka lag) |
| **Expected Latency** | Worst | Improved | Best |
| **Expected GPU Idle Time** | Highest | Moderate | Lowest |
| **Scaling Stability** | HPA default | Hysteresis + cooldown | Hysteresis + cooldown |

The hybrid strategy is expected to outperform the others because:
1. It detects demand signals before GPU saturation (proactive).
2. It still responds to GPU utilization when demand signals are absent (reactive fallback).
3. It includes stability controls that the raw HPA lacks.

### 4.7 Testing and Validation Summary

The repository contains multiple levels of validation:

#### 4.7.1 Unit Tests (Scaler)

The scaler is the best-tested component, with comprehensive table-driven unit tests covering:

| Test | Coverage |
|------|----------|
| `TestIsActive` | Active/inactive threshold behavior, missing URL error, no-data → inactive, weighted score computation |
| `TestGetMetricSpec` | Default metric name and target, custom overrides |
| `TestGetMetrics` | Rounding behavior, weighted vs. max value, multi-metric queries |
| `TestIsActiveHysteresis` | Asymmetric threshold transitions, state persistence |
| `TestIsActiveCooldown` | Transition gating, time-based release |

Tests use `httptest.Server` to mock Prometheus responses, ensuring deterministic behavior without network dependencies.

#### 4.7.2 Unit Tests (Benchmark)

The benchmark tool includes tests for configuration loading, default application, and load-generator behavior.

#### 4.7.3 Integration Tests (gRPC Smoke)

A dedicated smoke test suite (`tests/grpc-smoke/`) provides scenario-based validation of the gRPC interface, verifying transport-level functionality and method invocation.

#### 4.7.4 Prometheus Client Tests

The Prometheus wrapper includes tests for vector parsing, scalar parsing, no-data sentinel behavior, HTTP errors, and timeout handling.

---

## 5. Conclusion and Personal Learning

### 5.1 Project Summary

This project designed and implemented a GPU-aware autoscaling platform for Kubernetes that addresses the fundamental mismatch between traditional CPU-based autoscaling and the demands of GPU-accelerated AI inference workloads. The central contribution is a custom KEDA external scaler that combines multiple Prometheus metrics through a configurable policy engine with integrated stability controls, enabling hybrid autoscaling strategies that are simultaneously proactive (using demand signals like Kafka lag) and GPU-aware (using DCGM utilization metrics).

The project evolved from an initial custom scaler prototype into a comprehensive experimental platform encompassing:
- A multi-metric policy engine supporting OR, AND, and weighted strategies.
- An asynchronous inference pipeline built on Kafka and NVIDIA Triton.
- A structured benchmarking framework for comparative evaluation.
- Helm-based deployment packaging for multiple cloud environments.
- Terraform-provisioned GKE infrastructure with cost-optimized GPU pools.
- Production-ready observability through Prometheus and Grafana.

### 5.2 Key Findings and Contributions

1. **GPU-aware autoscaling is feasible through KEDA's external scaler interface** without modifying KEDA itself. The gRPC contract provides sufficient flexibility to implement arbitrary scaling logic, including multi-metric evaluation and stateful stability controls.

2. **Prometheus-observed GPU metrics require stability mechanisms** to be useful as scaling signals. Raw GPU utilization is too volatile for direct threshold-based scaling; hysteresis, cooldown, and activation thresholds transform these metrics into actionable scaling inputs.

3. **A hybrid policy combining GPU utilization and demand signals is architecturally superior** to single-metric approaches. By weighting demand signals (Kafka lag) higher than infrastructure signals (GPU utilization), the system can scale proactively before saturation occurs.

4. **The metadata-driven configuration model enables reusability**. By externalizing all scaler behavior into ScaledObject metadata, the same scaler binary serves arbitrary workloads without code changes.

5. **A complete experimental testbed is essential** for meaningful autoscaling research. The combination of realistic workload simulation, structured benchmarking, and comprehensive observability creates the conditions for reproducible comparative evaluation.

### 5.3 Personal Learning

This project provided extensive learning across multiple technical and interpersonal dimensions:

**Technical Skills Acquired**:
- **Go systems programming**: Building production-quality gRPC services with concurrent state management, graceful shutdown, and structured logging.
- **Kubernetes internals**: Deep understanding of HPA mechanics, custom resource definitions, KEDA operator lifecycle, and Helm chart engineering.
- **GPU infrastructure**: NVIDIA DCGM monitoring, device plugin framework, GPU node pool management, and cloud-based GPU provisioning.
- **Distributed systems**: Kafka consumer group semantics, message serialization, asynchronous pipeline design, and end-to-end latency management.
- **Infrastructure-as-code**: Terraform provisioning for GKE, network configuration, IAM, and cost-optimized resource management.
- **Observability engineering**: Prometheus PromQL query design, Grafana dashboard creation, and the integration of monitoring into autoscaling control loops.

**Research Methodology**: Designing comparative experiments with control baselines, structuring benchmarks into warmup/load/cooldown phases, and building tools that produce exportable, analyzable results.

**Human Skills**: Working independently within a research team on a self-directed project, managing project scope as it evolved from a focused prototype to a broader platform, and presenting technical work to both academic and industry audiences.

---

## 6. Limitations and Future Work

### 6.1 Current Limitations and Threats to Validity

#### 6.1.1 Internal Validity

- **Sequential metric queries**: The scaler queries Prometheus metrics sequentially, meaning total query latency is the sum of individual metric latencies. Under high polling frequency or large metric counts, this could impact scaler responsiveness.
- **AND policy transition logic**: The current implementation uses `MaxValue` for state transitions in the AND policy, which is not semantically equivalent to "all metrics above threshold." This can produce incorrect transitions after initial state establishment.
- **Hysteresis unit ambiguity**: The hysteresis parameter is interpreted as a ratio (e.g., `0.1` for 10%), but the default Helm chart value is `"10"`, creating a potential misconfiguration where the effective up-threshold becomes `T × 11`.

#### 6.1.2 External Validity

- **Single model family**: Experiments use ResNet-50, which may not represent the GPU utilization patterns of other model types (transformers, generative models, large language models).
- **Single cloud provider**: The Terraform infrastructure targets GKE; behavior on other cloud GPU offerings (AWS EKS with P4, Azure AKS with A100) has not been validated.
- **Synthetic load only**: The benchmark tool generates synthetic inference requests. Real-world traffic patterns may differ significantly in burstiness, request size variation, and temporal correlation.

#### 6.1.3 Construct Validity

- **Weighted policy uses raw metric units**: The weighted sum operates on raw metric values (GPU% and Kafka lag count), which have different numeric scales. Without PromQL normalization, the larger-scale metric (Kafka lag, potentially in millions) dominates the score regardless of weight configuration.
- **Empty metric set acceptance**: The config parser accepts empty metric sets without error, leading to policy-dependent behavior (OR → inactive, AND → vacuously active).

#### 6.1.4 No Data Recovery Mechanism

The platform detects and responds to GPU workload stress but does not include mechanisms for data recovery or request replay in the event of scaling failures. In-flight requests during scaling events may be lost.

#### 6.1.5 Threshold Configuration Sensitivity

The effectiveness of the autoscaler is sensitive to threshold, weight, and hysteresis parameter selection. The optimal configuration is workload-dependent and must be tuned through experimentation. No automatic parameter optimization is provided.

### 6.2 Future Work

#### 6.2.1 Integration of Machine Learning for Adaptive Detection

Replace static threshold configuration with machine learning models that learn workload-specific scaling patterns. A trained model could predict optimal replica counts based on historical metric time series, eliminating the need for manual threshold tuning.

#### 6.2.2 eBPF-Based Kernel Monitoring

Augment Prometheus-based GPU metrics with eBPF probes for kernel-level observability. eBPF can capture low-latency events such as GPU memory allocation patterns, CUDA kernel launch rates, and PCIe bandwidth utilization, providing higher-fidelity signals for scaling decisions.

#### 6.2.3 Parallel Metric Queries

Replace sequential Prometheus queries with bounded-concurrency parallel queries using Go goroutines and `sync.WaitGroup`. This would reduce scaler method latency from `O(n × timeout)` to `O(timeout)` where `n` is the number of configured metrics.

#### 6.2.4 Network-Level Integration

Extend the scaler to incorporate network-level metrics (ingress request rate, connection count, bandwidth utilization) for workloads where network throughput is a scaling bottleneck.

#### 6.2.5 Multi-Cluster Support

Extend the platform to support federated autoscaling across multiple Kubernetes clusters, enabling workload migration from overloaded clusters to clusters with available GPU capacity.

#### 6.2.6 Cost-Aware Scaling Policies

Integrate cloud provider pricing APIs to make scaling decisions that balance performance against cost. For example, a cost-aware policy might prefer scaling on spot instances when GPU utilization is moderately high but reserve on-demand instances for sustained peak loads.

### 6.3 Summary

The platform represents a functional and well-tested foundation for GPU-aware autoscaling research. Its primary limitations — sequential metric queries, single-model evaluation, and static threshold configuration — are addressable through the future work directions described above. The modular architecture and metadata-driven design ensure that these improvements can be incrementally integrated without architectural changes.

---

## 7. References

[1] Burns, B., Grant, B., Oppenheimer, D., Brewer, E., & Wilkes, J. (2016). "Borg, Omega, and Kubernetes." *ACM Queue*, 14(1), 70-93.

[2] NVIDIA. (2024). "NVIDIA GPU Operator Documentation." https://docs.nvidia.com/datacenter/cloud-native/gpu-operator/

[3] Kubernetes Documentation. (2024). "Horizontal Pod Autoscaling." https://kubernetes.io/docs/tasks/run-application/horizontal-pod-autoscale/

[4] Amaral, M., Polo, J., Carrera, D., Mohomed, I., Unuvar, M., & Steinder, M. (2017). "Performance Evaluation of Microservices Architectures Using Containers." *IEEE Symposium on Network Computing and Applications*, 27-34.

[5] KEDA Documentation. (2024). "KEDA – Kubernetes Event-driven Autoscaling: External Scalers." https://keda.sh/docs/2.12/concepts/external-scalers/

[6] NVIDIA. (2024). "DCGM Exporter Documentation." https://github.com/NVIDIA/dcgm-exporter

[7] Yeung, G., Borowiec, D., Friday, A., Harper, R., & Sheridan, P. (2020). "Towards GPU Utilization Prediction for Cloud Deep Learning." *IEEE/ACM International Symposium on Cluster, Cloud and Internet Computing*, 284-293.

[8] Apache Kafka Documentation. (2024). "Kafka Consumer Group Protocol." https://kafka.apache.org/documentation/

[9] Qu, C., Calheiros, R. N., & Buyya, R. (2018). "Auto-scaling Web Applications in Clouds: A Taxonomy and Survey." *ACM Computing Surveys*, 51(4), 1-33.

[10] Lorido-Botran, T., Miguel-Alonso, J., & Lozano, J. A. (2014). "A Review of Auto-scaling Techniques for Elastic Applications in Cloud Environments." *Journal of Grid Computing*, 12(4), 559-592.

[11] NVIDIA. (2024). "Triton Inference Server Documentation." https://docs.nvidia.com/deeplearning/triton-inference-server/

[12] Prometheus Documentation. (2024). "Prometheus Querying API." https://prometheus.io/docs/prometheus/latest/querying/api/

[13] Helm Documentation. (2024). "Helm – The Package Manager for Kubernetes." https://helm.sh/docs/

[14] HashiCorp. (2024). "Terraform by HashiCorp." https://developer.hashicorp.com/terraform

[15] Google Cloud. (2024). "Google Kubernetes Engine (GKE) Documentation." https://cloud.google.com/kubernetes-engine/docs

[16] Strimzi Documentation. (2024). "Strimzi – Apache Kafka on Kubernetes." https://strimzi.io/documentation/

[17] Sarama Documentation. (2024). "IBM/sarama: Sarama is a Go library for Apache Kafka." https://github.com/IBM/sarama

[18] Grafana Documentation. (2024). "Grafana: The Open and Composable Observability Platform." https://grafana.com/docs/

[19] Cobra Documentation. (2024). "cobra – A Commander for modern Go CLI interactions." https://github.com/spf13/cobra

[20] Google Cloud. (2024). "GPU Node Pools on GKE." https://cloud.google.com/kubernetes-engine/docs/how-to/gpus

