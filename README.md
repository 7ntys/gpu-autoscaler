# GPU-Aware Autoscaling for Hybrid AI Pipelines on Kubernetes

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white" alt="Go 1.23">
  <img src="https://img.shields.io/badge/Kubernetes-1.28+-326CE5?logo=kubernetes&logoColor=white" alt="Kubernetes">
  <img src="https://img.shields.io/badge/KEDA-2.12+-FF6F00?logo=keda&logoColor=white" alt="KEDA">
  <img src="https://img.shields.io/badge/NVIDIA-GPU-76B900?logo=nvidia&logoColor=white" alt="NVIDIA">
  <img src="https://img.shields.io/badge/License-MIT-green" alt="MIT License">
</p>

---

## 📋 Table of Contents

- [Overview](#-overview)
- [Architecture](#-architecture)
- [Features](#-features)
- [Quick Start](#-quick-start)
- [Project Structure](#-project-structure)
- [Components](#-components)
- [Deployment](#-deployment)
- [Benchmarking](#-benchmarking)
- [Dashboards](#-dashboards)
- [Configuration Reference](#-configuration-reference)
- [Evaluation Methodology](#-evaluation-methodology)
- [Troubleshooting](#-troubleshooting)
- [Contributing](#-contributing)

---

## 🎯 Overview

This project implements a **GPU-aware autoscaling platform** for Kubernetes that scales AI workloads based on **actual GPU utilization** and **demand signals** (Kafka lag, queue depth). Unlike traditional CPU-driven autoscaling, this approach optimizes for:

- **Latency** — React faster to GPU saturation
- **Throughput** — Scale proactively based on incoming demand
- **Efficiency** — Reduce idle GPU time and resource waste

### Problem Statement

Current Kubernetes autoscaling (HPA) uses CPU/memory metrics, which are **poor indicators** for GPU workloads:

| Issue | Impact |
|-------|--------|
| GPU utilization fluctuates rapidly | HPA reacts too slowly or not at all |
| Inference has bursty demand | Pods scale after latency spikes |
| GPUs remain idle while reserved | Wasted expensive resources |

### Solution

A **hybrid autoscaling approach** combining:
- **GPU metrics** (DCGM Exporter → Prometheus)
- **Demand signals** (Kafka lag, queue backpressure)
- **Intelligent policies** (weighted scoring, hysteresis, cooldown)

---

## 🏗️ Architecture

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
│   │                   GPU Autoscaler (KEDA External)                │       │
│   │  ┌───────────────────────────────────────────────────────────┐  │       │
│   │  │ Policy Engine:                                             │  │       │
│   │  │  • OR: scale if ANY metric > threshold                    │  │       │
│   │  │  • AND: scale if ALL metrics > threshold                  │  │       │
│   │  │  • WEIGHTED: combine metrics with weights                 │  │       │
│   │  └───────────────────────────────────────────────────────────┘  │       │
│   │  ┌───────────────────────────────────────────────────────────┐  │       │
│   │  │ Stability Controls:                                        │  │       │
│   │  │  • Hysteresis (10% default)                               │  │       │
│   │  │  • Cooldown period (30s default)                          │  │       │
│   │  │  • Activation threshold                                    │  │       │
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

---

## ✨ Features

### Core Capabilities

| Feature | Description |
|---------|-------------|
| **KEDA External Scaler** | Go-based gRPC server implementing KEDA protocol |
| **Multi-metric Support** | Combine GPU util, Kafka lag, custom PromQL queries |
| **Policy Engine** | OR, AND, WEIGHTED strategies for metric combination |
| **Stability Controls** | Hysteresis, cooldown, activation thresholds |
| **Triton Integration** | NVIDIA Triton Inference Server with dynamic batching |
| **Kafka Pipeline** | Full async inference pipeline with Go consumer |

### Observability

| Feature | Description |
|---------|-------------|
| **Grafana Dashboards** | 3 production-ready dashboards (Overview, Comparison, Debug) |
| **Prometheus Metrics** | GPU, Kafka, Triton, and application metrics |
| **DCGM Exporter** | GPU-level metrics (utilization, memory, temp, power) |

### Deployment

| Feature | Description |
|---------|-------------|
| **Helm Chart** | Umbrella chart with all components |
| **Multi-environment** | Pre-configured for GKE, Alibaba Cloud, kubeadm |
| **Benchmark Tool** | Go CLI for load testing and result export |

---

## 🚀 Quick Start

### Prerequisites

- Go 1.23+
- Docker
- kubectl
- Helm 3.0+
- (Optional) Kind for local development

### Option 1: Local Development (No GPU)

```bash
# Clone repository
git clone https://github.com/7ntys/gpu-autoscaler.git
cd gpu-autoscaler

# Start local observability stack
make compose-up

# Run the scaler
cd app/scalers/keda-gpu-scaler
ENV=dev START_ADDR=:8080 go run ./cmd

# In another terminal, run smoke tests
cd app/scalers/keda-gpu-scaler/tests/grpc-smoke
bash scenarios.sh
```

### Option 2: Kind Cluster

```bash
# Create cluster
kind create cluster --name autoscaler-dev --config infra/kind/cluster.yaml

# Install observability
make kind-obsv-apply
make kind-obsv-forward  # Prometheus: 9090, Grafana: 3000

# Deploy with Helm
cd charts/autoscaler
helm dependency update
helm install autoscaler . -n autoscaler --create-namespace
```

### Option 3: Production (GKE/Alibaba/Kubeadm)

```bash
cd charts/autoscaler

# Update values for your environment
vim values-gke.yaml  # or values-alibaba.yaml, values-kubeadm.yaml

# Deploy
helm dependency update
helm install gpu-autoscaler . -f values-gke.yaml -n autoscaler --create-namespace
```

---

## 📁 Project Structure

```
gpu-autoscaler/
├── app/
│   ├── scalers/
│   │   └── keda-gpu-scaler/          # KEDA external scaler (Go)
│   │       ├── cmd/                   # Main entrypoint
│   │       ├── internal/scaler/       # gRPC server & policy engine
│   │       └── tests/grpc-smoke/      # Integration tests
│   │
│   ├── benchmark/                     # Benchmark tool (Go CLI)
│   │   ├── cmd/                       # CLI entrypoint
│   │   ├── internal/
│   │   │   ├── config/                # YAML config loader
│   │   │   ├── load/                  # HTTP load generator
│   │   │   ├── metrics/               # Prometheus collector
│   │   │   ├── scenario/              # Test orchestration
│   │   │   └── results/               # JSON/CSV/Markdown export
│   │   └── scenarios/                 # Pre-built test scenarios
│   │
│   └── workloads/
│       └── inference/                 # Inference pipeline
│           ├── triton/                # NVIDIA Triton setup
│           ├── kafka-worker/          # Go Kafka consumer
│           ├── producer/              # Go load producer
│           └── kafka/                 # Kafka infrastructure
│
├── charts/
│   └── autoscaler/                    # Helm umbrella chart
│       ├── templates/                 # K8s templates
│       ├── values.yaml                # Default values
│       ├── values-gke.yaml            # GKE overrides
│       ├── values-alibaba.yaml        # Alibaba overrides
│       └── values-kubeadm.yaml        # Bare-metal overrides
│
├── observability/
│   ├── dashboards/                    # Grafana dashboard JSON
│   └── prometheus/                    # Prometheus configuration
│
├── dev/
│   └── observability/                 # Docker Compose for local dev
│
├── infra/
│   └── kind/                          # Kind cluster configuration
│
└── docs/
    ├── deploy.md                      # Deployment guide
    └── stack.md                       # Technical stack details
```

---

## 🔧 Components

### 1. KEDA GPU Scaler

**Location:** `app/scalers/keda-gpu-scaler/`

A Go-based KEDA external scaler that queries Prometheus for GPU metrics and demand signals.

**Key Features:**
- Implements KEDA gRPC protocol (`IsActive`, `GetMetrics`, `GetMetricSpec`)
- Multi-metric support with configurable policies
- Built-in stability controls (hysteresis, cooldown)

**Configuration (ScaledObject metadata):**

```yaml
triggers:
  - type: external
    metadata:
      scalerAddress: "gpu-autoscaler:8080"
      prometheusUrl: "http://prometheus:9090"

      # Policy: or, and, weighted
      policy: "weighted"
      activationThreshold: "10"
      hysteresisPercent: "10"
      cooldownSeconds: "30"

      # Metrics
      metric.gpu_util.query: "avg(DCGM_FI_DEV_GPU_UTIL)"
      metric.gpu_util.weight: "0.4"
      metric.kafka_lag.query: "sum(kafka_consumergroup_lag)"
      metric.kafka_lag.weight: "0.6"

      # KEDA exposure
      metricName: "hybrid-score"
      targetSize: "50"
```

---

### 2. Inference Pipeline

**Location:** `app/workloads/inference/`

Complete GPU inference pipeline with Kafka message queue.

| Component | Description | Language |
|-----------|-------------|----------|
| **Triton Server** | NVIDIA inference with ResNet-50 | Docker |
| **Kafka Worker** | Consumes requests, calls Triton, produces results | Go |
| **Producer** | Generates load with configurable patterns | Go |
| **Kafka** | Strimzi (K8s) or Bitnami (Docker Compose) | YAML |

**Usage:**

```bash
cd app/workloads/inference

# Local Kafka
make kafka-up

# Run worker
make run-worker-local

# Generate load
make run-producer-local --rps 100 --duration 5m --pattern ramp-up
```

---

### 3. Benchmark Tool

**Location:** `app/benchmark/`

Go CLI for evaluating autoscaler performance.

**Features:**
- 4 load patterns: `constant`, `ramp-up`, `burst`, `sine`
- Real-time Prometheus metric collection
- Warmup/load/cooldown phases
- Export: JSON, CSV, Markdown summary

**Usage:**

```bash
cd app/benchmark

# With scenario file
./benchmark run --config scenarios/default.yaml

# With CLI flags
./benchmark run \
  --target http://triton:8000/v2/models/resnet50/infer \
  --prometheus http://prometheus:9090 \
  --duration 5m \
  --workers 50 \
  --rps 100 \
  --pattern ramp-up
```

---

### 4. Helm Chart

**Location:** `charts/autoscaler/`

Umbrella chart deploying the complete stack.

**Includes:**
- GPU Autoscaler deployment
- Triton Inference Server
- Kafka Worker
- DCGM Exporter (DaemonSet)
- KEDA ScaledObjects
- Dependencies: KEDA, Prometheus, Grafana

**Installation:**

```bash
# GKE
helm install gpu-autoscaler . -f values-gke.yaml -n autoscaler

# Alibaba Cloud
helm install gpu-autoscaler . -f values-alibaba.yaml -n autoscaler

# Bare-metal
helm install gpu-autoscaler . -f values-kubeadm.yaml -n autoscaler
```

---

## 📊 Dashboards

Three production-ready Grafana dashboards in `observability/dashboards/`:

### 1. GPU Autoscaler - Overview

Main monitoring dashboard with:
- System health stats (GPUs, utilization, replicas)
- GPU metrics over time (per-device)
- Scaling behavior correlation
- Temperature and power monitoring
- Workload performance (latency heatmap, throughput)

### 2. GPU Autoscaler - Benchmark Comparison

Compare autoscaling strategies:
- Bar gauges for latency/efficiency by strategy
- Time series with strategy overlay
- Summary comparison table

### 3. KEDA Scaler Debug

Deep-dive into scaler internals:
- Scaler active/inactive state
- Raw metric values
- Combined policy score
- Desired vs actual replicas
- Scale event timeline

**Import:** Grafana UI → Dashboards → Import → Upload JSON

---

## ⚙️ Configuration Reference

### Scaler Metadata Keys

| Key | Required | Default | Description |
|-----|----------|---------|-------------|
| `prometheusUrl` | Yes | - | Prometheus endpoint |
| `timeout` | No | `5` | Query timeout (seconds) |
| `policy` | No | `or` | Metric combination: `or`, `and`, `weighted` |
| `activationThreshold` | No | `0` | Minimum score to activate |
| `hysteresisPercent` | No | `10` | Hysteresis band percentage |
| `cooldownSeconds` | No | `30` | Cooldown between state changes |
| `metric.<name>.query` | Yes | - | PromQL query for metric |
| `metric.<name>.weight` | No | `1` | Weight for weighted policy |
| `metricName` | Yes | - | KEDA metric name |
| `targetSize` | Yes | - | Target value for scaling |

### Scaling Policies

| Policy | Behavior |
|--------|----------|
| `or` | Scale if ANY metric exceeds threshold |
| `and` | Scale only if ALL metrics exceed threshold |
| `weighted` | Combine metrics: `score = Σ(value × weight)` |

---

## 📈 Evaluation Methodology

### Metrics Collected

| Category | Metrics |
|----------|---------|
| **Performance** | Throughput (req/s), latency (p50, p95, p99) |
| **GPU Efficiency** | Utilization (%), memory (%), power (W) |
| **Scaling** | Reaction time, scale events, flapping frequency |

### Experiments

1. **Baseline** — CPU-driven HPA
2. **GPU-Only** — Scale on GPU utilization
3. **Hybrid** — GPU utilization + Kafka lag (weighted)
4. **Batching Analysis** — With/without Triton dynamic batching

### Expected Outcome

The **hybrid strategy** outperforms others in:
- Latency stability under burst
- GPU efficiency (reduced idle time)
- Proactive scaling before saturation

---

## 🔍 Troubleshooting

### Scaler not receiving metrics

```bash
# Check Prometheus connectivity
curl http://prometheus:9090/api/v1/query?query=up

# Check scaler logs
kubectl logs -n autoscaler deploy/gpu-autoscaler-scaler -f

# Test gRPC directly
grpcurl -plaintext gpu-autoscaler:8080 list
```

### Scaling not working

```bash
# Check ScaledObject
kubectl get scaledobject -n inference

# Check HPA created by KEDA
kubectl get hpa -n inference

# Check KEDA operator logs
kubectl logs -n keda deploy/keda-operator -f
```

### GPU metrics not available

```bash
# Check DCGM exporter
kubectl -n gpu-operator get pods -l app=nvidia-dcgm-exporter

# Query GPU metrics
curl http://prometheus:9090/api/v1/query?query=DCGM_FI_DEV_GPU_UTIL
```

### Kafka worker not consuming

```bash
# Check worker logs
kubectl logs -n inference deploy/inference-worker -f

# Check Kafka connectivity
kubectl -n kafka exec kafka-0 -- kafka-topics.sh --list --bootstrap-server localhost:9092

# Check consumer lag
kubectl -n kafka exec kafka-0 -- kafka-consumer-groups.sh --bootstrap-server localhost:9092 --describe --group inference-workers
```

---

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Commit changes: `git commit -m 'Add my feature'`
4. Push: `git push origin feature/my-feature`
5. Open a Pull Request

### Development Setup

```bash
# Install pre-commit hooks (optional)
pip install pre-commit
pre-commit install

# Run tests
cd app/scalers/keda-gpu-scaler && go test ./...
cd app/benchmark && go test ./...
cd app/workloads/inference/kafka-worker && go test ./...
```

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

## 🙏 Acknowledgments

- [KEDA](https://keda.sh/) — Event-driven autoscaling
- [NVIDIA DCGM](https://developer.nvidia.com/dcgm) — GPU monitoring
- [NVIDIA Triton](https://developer.nvidia.com/nvidia-triton-inference-server) — Inference serving
- [Strimzi](https://strimzi.io/) — Kafka on Kubernetes

---

<p align="center">
  <b>Built with ❤️ for GPU-efficient AI infrastructure</b>
</p>
