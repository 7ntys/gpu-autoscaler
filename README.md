# GPU-Aware Autoscaling for Hybrid AI Pipelines on Kubernetes

## **Project Overview**

This research project focuses on designing and evaluating a **Kubernetes-based system** that dynamically scales **AI workloads based on real GPU utilization and demand signals**. Unlike conventional CPU-driven autoscaling, this approach emphasizes **GPU-aware orchestration** to optimize latency, throughput, and resource efficiency for modern AI workloads.

The project integrates a **hybrid AI pipeline** combining **batch processing** (large-scale training) and **streaming workloads** (real-time inference). It aims to demonstrate how GPU metrics and demand indicators can drive adaptive scaling behavior within a Kubernetes-native ecosystem.

Implementation is carried out on an **on-premises GPU cluster** powered by **NVIDIA V100s** and deployed via **kubeadm**, providing full control over infrastructure configuration, scheduling, and observability.

---

## **Motivation & Problem Statement**

Current autoscaling mechanisms in Kubernetes—such as the Horizontal Pod Autoscaler (HPA)—are typically CPU or memory-driven. These metrics are **poor indicators** of performance for GPU-intensive workloads, where:

* GPU utilization fluctuates rapidly due to batch size and model characteristics.
* Inference services experience bursty, unpredictable demand patterns.
* Resource waste occurs when pods remain idle on reserved GPUs.

The challenge is to design an autoscaling mechanism that:

1. **Responds to actual GPU load** (via DCGM metrics).
2. **Accounts for demand signals** such as message queues or Kafka lag.
3. **Maintains SLOs** (latency, throughput) while maximizing GPU efficiency.

---

## **Project Goals**

### 1. Design and Implement a Hybrid AI Pipeline

* Combine **batch (training)** and **streaming (inference)** workloads using **Kafka** and **Flink**.
* Enable realistic end-to-end experimentation with both data ingestion and model serving.

### 2. Develop GPU-Aware Pod Autoscaling

* Implement **event-driven autoscaling** using **KEDA** with custom triggers based on:

  * GPU utilization (via **DCGM Exporter + Prometheus**).
  * Workload demand (e.g., **Kafka lag** or backlog length).
* Design policies to avoid flapping, such as hysteresis, cooldown windows, and rolling averages.

### 3. Measure and Benchmark Performance

* Evaluate system behavior under diverse workloads:

  * Latency and throughput
  * GPU utilization and efficiency
  * Stability and responsiveness of scaling policies
* Compare autoscaling strategies:

  * **CPU-driven (baseline)**
  * **GPU-util-only**
  * **Hybrid (GPU + demand)**

### 4. Comparative Analysis with Managed AI Platforms

* Compare against **AWS SageMaker** and **Alibaba PAI** in terms of:

  * Scalability and elasticity
  * Cost-equivalence
  * Deployment and operational complexity

---

## **Scope Clarification**

This project focuses on **logical scaling (pods)** rather than physical scaling (GPU nodes). Kubernetes allocates GPUs as discrete resources (1 GPU = 1 pod allocation). Therefore, the goal is to **optimize pod scheduling and orchestration** based on GPU awareness—not to provision new GPUs physically.

A potential future extension may explore **node right-sizing** or **predictive node scaling**, but the core contribution remains **GPU-aware pod autoscaling**.

---

## **Technical Stack**

| Component                        | Purpose                                                                          |
| -------------------------------- | -------------------------------------------------------------------------------- |
| **Kubernetes (kubeadm, kind)**   | Cluster orchestration; kind for local dev, kubeadm for bare‑metal                |
| **Helm**                         | Kubernetes packaging and deployment (umbrella chart)                             |
| **NVIDIA GPU Operator**          | Automates GPU driver and runtime management                                      |
| **DCGM Exporter**                | Exposes GPU metrics (utilization, memory, power, etc.) to Prometheus             |
| **KEDA**                         | Event-driven autoscaling based on external metrics (Prometheus + Kafka)          |
| **Kafka + Flink**                | Streaming and batch data ingestion and processing                                |
| **Strimzi (Kafka Operator)**     | Manages Kafka on Kubernetes (optional for prod-like setups)                      |
| **Flink K8s Operator**           | Manages Flink deployments and jobs on Kubernetes (optional)                      |
| **MetalLB + NGINX Ingress**      | Bare‑metal LoadBalancer IPs and HTTP ingress routing                             |
| **KServe + NVIDIA Triton**       | Scalable model serving with dynamic batching                                     |
| **Prometheus + Grafana**         | Monitoring and observability dashboards                                          |

---

## **System Architecture Overview**

1. **Data Ingestion Layer** — Kafka streams telemetry or image data.
2. **Processing Layer** — Flink manages real-time and batch processing pipelines.
3. **Inference Layer** — KServe/Triton serves models with GPU acceleration.
4. **Observability Layer** — DCGM Exporter → Prometheus → Grafana provides GPU metrics.
5. **Autoscaling Control Loop** — KEDA monitors Prometheus and Kafka metrics:

   * `IsActive()` triggers activation when demand > 0.
   * `GetMetrics()` fetches GPU utilization and backlog values.
   * Scaling policies combine both signals to drive replica count dynamically.

---

## **Evaluation Methodology**

### Metrics

* **Performance**: Throughput (req/s), latency (p95/p99)
* **Resource Efficiency**: GPU utilization (%), memory occupancy, power draw (W)
* **Autoscaling Behavior**: Reaction time, stability (flapping frequency), scale-down latency

### Experiments

1. **Baseline** — CPU-driven HPA.
2. **GPU-Only Autoscaling** — Trigger on GPU utilization.
3. **Hybrid Autoscaling** — Trigger on GPU utilization + Kafka lag.
4. **Batching Analysis** — With vs. without Triton dynamic batching.

### Expected Outcome

* The **hybrid model** outperforms others in latency stability and GPU efficiency.
* Demonstrated reduction in idle GPU time and improved responsiveness under bursty workloads.

---

## **Deliverables**

* **Helm Charts & Kubernetes Manifests** for reproducible deployment.
* **Prometheus & Grafana Dashboards** visualizing GPU utilization, backlog, and scaling behavior.
* **Benchmark Dataset & Results** including:

  * GPU utilization vs workload scaling
  * Latency vs replica count
  * Stability and efficiency comparison across strategies
* **Research Report** summarizing methodology, results, and recommendations.

---

## **Value to SGMw (Automotive Industry Partnership)**

This project supports the **SGMw–WUT partnership (6M€ investment)** by delivering a blueprint for **scalable, GPU-optimized AI infrastructure**. The system directly benefits automotive use cases such as:

* **Real-time telemetry analysis** for connected vehicles.
* **Predictive maintenance** using live sensor data.
* **Computer vision** for autonomous driving and quality control.

By demonstrating **GPU-aware scaling and efficient orchestration**, this research provides the foundation for **industrial-grade AI MLOps** that balance reliability, performance, and cost.

---

## **Conclusion**

This project bridges the gap between **AI**, **Big Data**, and **Cloud-Native Infrastructure** by introducing GPU-awareness into the autoscaling control loop.

Rather than scaling hardware, the system focuses on **intelligent orchestration of pods**, enabling Kubernetes to adapt dynamically to both **GPU load** and **real-time demand**. The resulting insights contribute both academically and industrially, showing how GPU-efficient scaling strategies can drive cost-effective, reliable AI pipelines for real-world applications.

---

## **Getting Started**

- Run the scaler locally:
  - `cd app/scalers/keda-gpu-scaler`
  - `ENV=dev START_ADDR=:8080 go run ./cmd`
- Stop gracefully:
  - Press `Ctrl+C` and the server logs the received signal and shuts down cleanly.
- Smoke test via gRPC client:
  - `cd app/scalers/keda-gpu-scaler/tests/grpc-smoke`
  - First time: `go mod tidy`
  - All scenarios: `bash scenarios.sh` (starts a temporary Prometheus if `PROM` is unset and Docker is available)
  - Single run example:
    - `PROM=http://localhost:9090 QUERY='vector(42)' THRESHOLD=10 bash run.sh`
- Notes:
  - Metadata clés principales :
    - Connexion : `prometheusUrl`, `timeout`.
    - Politique : `policy` (`or` / `and` / `weighted`), `activationThreshold`, `hysteresisPercent`, `cooldownSeconds`.
    - Métriques : `metric.<nom>.query`, `metric.<nom>.weight` (poids = 1 par défaut).
    - Exposition KEDA : `metricName`, `targetSize`.
  - Le scaler renvoie `IsActive=false` et `GetMetrics=0` lorsque Prometheus n’a pas de données.

---

Quick install references
- Kind (dev): `kind create cluster --name autoscaler-dev --config infra/kind/cluster.yaml`
- Helm repos: kedacore, prometheus-community (see `docs/deploy.md`).
- Observability on kind: `make kind-obsv-apply && make kind-obsv-forward` (Prometheus 9090, Grafana 3000)
- Helm install (once charts ready): `helm upgrade --install autoscaler charts/autoscaler -f charts/autoscaler/values-dev-kind.yaml`

Local observability options
- Kube-first (recommended): `make kind-obsv-apply && make kind-obsv-forward`
- Docker Compose (legacy dev): `make compose-up` / `make compose-down`

Repository pointers
- Scaler source: `app/scalers/keda-gpu-scaler/`.
- gRPC smoke tests: `app/scalers/keda-gpu-scaler/tests/grpc-smoke/` (see `scenarios.sh`).
- Helm workspace: `charts/`.
- Local observability: `dev/observability/`.
- Shared observability assets (dashboards/rules): `observability/`.
- Kind config: `infra/kind/`.
- Deployment docs: `docs/deploy.md`.
