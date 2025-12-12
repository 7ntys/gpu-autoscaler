# GPU Autoscaler Helm Chart

A comprehensive Helm chart for deploying the GPU-aware autoscaling platform on Kubernetes.

## Features

- **GPU Autoscaler** — KEDA external scaler with hybrid GPU + demand signal support
- **Triton Inference Server** — NVIDIA inference server with dynamic batching
- **Kafka Worker** — Go-based consumer for async inference
- **DCGM Exporter** — GPU metrics for Prometheus
- **Multi-environment** — Pre-configured for GKE, Alibaba Cloud, and bare-metal

## Prerequisites

- Kubernetes 1.25+
- Helm 3.0+
- KEDA 2.10+ (installed or via chart dependency)
- NVIDIA GPU Operator (for GPU support)
- Strimzi Kafka Operator (optional, for Kafka)

## Quick Start

```bash
# Add dependencies
helm dependency update

# Install with default values
helm install gpu-autoscaler . -n autoscaler --create-namespace

# Install for GKE
helm install gpu-autoscaler . -f values-gke.yaml -n autoscaler --create-namespace

# Install for Alibaba Cloud
helm install gpu-autoscaler . -f values-alibaba.yaml -n autoscaler --create-namespace

# Install for bare-metal/kubeadm
helm install gpu-autoscaler . -f values-kubeadm.yaml -n autoscaler --create-namespace
```

## Configuration

See `values.yaml` for all options. Key sections:

| Section | Description |
|---------|-------------|
| `global` | Registry, pull secrets |
| `scaler` | GPU autoscaler deployment |
| `triton` | Triton inference server |
| `kafkaWorker` | Kafka consumer |
| `scaling` | KEDA ScaledObject configs |
| `prometheus` | Prometheus sub-chart |
| `grafana` | Grafana sub-chart |

### Environment-specific Values

| File | Environment |
|------|-------------|
| `values-gke.yaml` | Google Kubernetes Engine |
| `values-alibaba.yaml` | Alibaba Cloud ACK |
| `values-kubeadm.yaml` | Bare-metal / kubeadm |

## Scaling Configuration

### Worker Scaling (Hybrid Mode)

```yaml
scaling:
  worker:
    policy: "weighted"
    metrics:
      gpuUtil:
        query: "avg(DCGM_FI_DEV_GPU_UTIL)"
        weight: "0.4"
      kafkaLag:
        query: "sum(kafka_consumergroup_lag{...})"
        weight: "0.6"
```

### Triton Scaling (GPU Only)

```yaml
scaling:
  triton:
    policy: "or"
    metrics:
      gpuUtil:
        query: "avg(DCGM_FI_DEV_GPU_UTIL)"
    targetValue: 70
```

## Upgrading

```bash
# Update dependencies
helm dependency update

# Upgrade release
helm upgrade gpu-autoscaler . -f values-gke.yaml -n autoscaler
```

## Uninstalling

```bash
helm uninstall gpu-autoscaler -n autoscaler
kubectl delete namespace autoscaler
```

## Chart Structure

```
charts/autoscaler/
├── Chart.yaml              # Chart metadata + dependencies
├── values.yaml             # Default values
├── values-gke.yaml         # GKE overrides
├── values-alibaba.yaml     # Alibaba overrides
├── values-kubeadm.yaml     # Bare-metal overrides
├── templates/
│   ├── _helpers.tpl        # Template helpers
│   ├── scaler-deployment.yaml
│   ├── triton-deployment.yaml
│   ├── kafka-worker-deployment.yaml
│   ├── scaledobjects.yaml
│   ├── dcgm-exporter.yaml
│   ├── configmaps.yaml
│   └── NOTES.txt
└── README.md
```
