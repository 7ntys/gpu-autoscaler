# Inference Pipeline: Triton + Kafka + GPU Autoscaling

A complete GPU inference pipeline with Kafka message queue, NVIDIA Triton Inference Server, and KEDA-based GPU-aware autoscaling.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           KAFKA CLUSTER                                  │
│  ┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐   │
│  │inference-requests│────▶│  kafka-worker   │────▶│inference-results │   │
│  └─────────────────┘     └────────┬────────┘     └─────────────────┘   │
│                                   │gRPC                                 │
│                          ┌────────▼────────┐                            │
│                          │  Triton Server  │                            │
│                          │   (ResNet-50)   │                            │
│                          │      GPU        │                            │
│                          └────────┬────────┘                            │
│                                   │ DCGM metrics                        │
│                          ┌────────▼────────┐                            │
│                          │   KEDA Scaler   │◀── Kafka lag              │
│                          │  (Hybrid Mode)  │                            │
│                          └─────────────────┘                            │
└─────────────────────────────────────────────────────────────────────────┘
```

## Components

| Component | Description | Language |
|-----------|-------------|----------|
| **Triton Server** | NVIDIA inference server with ResNet-50 | - |
| **kafka-worker** | Kafka consumer → Triton → result producer | Go |
| **producer** | Load generator with configurable patterns | Go |
| **Kafka** | Message queue (Strimzi on K8s, Bitnami local) | - |

## Quick Start

### Local Development (No GPU)

```bash
# Start Kafka locally
make kafka-up

# In separate terminals:
make run-worker-local
make run-producer-local

# View Kafka UI
open http://localhost:8080
```

### Kubernetes Deployment

```bash
# Deploy full pipeline
make deploy-all

# Check status
kubectl -n kafka get kafka
kubectl -n inference get pods

# View logs
kubectl -n inference logs -f -l app=inference-worker
```

## Configuration

### Kafka Worker

| Env Var | Default | Description |
|---------|---------|-------------|
| `KAFKA_BROKERS` | localhost:9092 | Kafka bootstrap servers |
| `INPUT_TOPIC` | inference-requests | Input topic |
| `OUTPUT_TOPIC` | inference-results | Output topic |
| `CONSUMER_GROUP` | inference-workers | Consumer group ID |
| `TRITON_URL` | localhost:8001 | Triton gRPC endpoint |
| `MODEL_NAME` | resnet50 | Model name on Triton |

### Load Producer

| Flag | Default | Description |
|------|---------|-------------|
| `--brokers` | localhost:9092 | Kafka brokers |
| `--topic` | inference-requests | Target topic |
| `--rps` | 100 | Requests per second |
| `--duration` | 60s | Test duration |
| `--pattern` | constant | Load pattern: constant, ramp-up, burst, sine |

## Autoscaling

The pipeline uses KEDA with the custom GPU autoscaler:

### Inference Worker Scaling
- **Trigger**: Hybrid (GPU util 40% + Kafka lag 60%)
- **Min/Max**: 1-10 replicas
- **Cooldown**: 60s

### Triton Scaling
- **Trigger**: GPU utilization only
- **Min/Max**: 1-4 replicas
- **Target**: 70% GPU utilization

## Directory Structure

```
inference/
├── triton/
│   ├── models/resnet50/     # Model config + download script
│   ├── Dockerfile
│   └── k8s/deployment.yaml
│
├── kafka-worker/
│   ├── main.go              # Kafka consumer
│   ├── triton_client.go     # Triton gRPC client
│   ├── Dockerfile
│   └── k8s/deployment.yaml
│
├── producer/
│   ├── main.go              # Load generator
│   └── Dockerfile
│
├── kafka/
│   ├── docker-compose.yaml  # Local Kafka cluster
│   └── k8s/strimzi-kafka.yaml
│
├── k8s/
│   ├── namespace.yaml
│   └── scaledobjects.yaml   # KEDA triggers
│
├── Makefile
└── README.md
```

## Metrics

The pipeline exposes these Prometheus metrics:

- `DCGM_FI_DEV_GPU_UTIL` — GPU compute utilization
- `kafka_consumergroup_lag` — Kafka consumer lag
- `tritonserver_request_count` — Inference request count
- `tritonserver_request_duration` — Inference latency

## Troubleshooting

### Kafka connection issues
```bash
# Check Kafka pods
kubectl -n kafka get pods

# Test connectivity
kubectl run kafka-test -it --rm --image=bitnami/kafka:3.6 -- \
  kafka-topics.sh --bootstrap-server inference-cluster-kafka-bootstrap:9092 --list
```

### Triton not loading model
```bash
# Check Triton logs
kubectl -n inference logs -f deploy/triton-inference

# Verify model repository
kubectl -n inference exec deploy/triton-inference -- ls -la /models/
```

### Scaling not working
```bash
# Check KEDA ScaledObject
kubectl -n inference get scaledobject

# Check HPA
kubectl -n inference get hpa

# Check scaler logs
kubectl -n autoscaler logs -f deploy/gpu-autoscaler
```
