Project Title
GPU-Aware Autoscaling for Hybrid AI Pipelines on Kubernetes
Project Overview
This project aims to design and evaluate a Kubernetes-based system that dynamically scales AI workloads based on real GPU utilization metrics. Unlike traditional CPU-driven autoscaling, this research focuses on GPU-aware scaling to optimize latency, throughput, and cost-efficiency for modern AI workloads.
The system integrates a hybrid data pipeline combining batch processing (large-scale training jobs) and streaming data (real-time inference), enabling end-to-end experimentation in scenarios such as automotive telemetry and computer vision.
The solution will be implemented on an on-premises GPU cluster powered by NVIDIA V100s, with full control over infrastructure via kubeadm, ensuring both research depth and alignment with real-world Kubernetes operations.
Project Goals
Design and implement a hybrid AI pipeline: Combine batch (e.g. large-scale data processing) and streaming (real-time inference) pipelines using Kafka and Flink.


Enable GPU-aware autoscaling: Leverage KEDA, NVIDIA GPU Operator, and DCGM exporter to scale AI workloads dynamically based on GPU utilization and demand signals (e.g. Kafka lag).


Benchmark and measure performance: Evaluate the pipeline under diverse workloads, measuring latency, throughput, GPU utilization, and scaling stability.


Compare against managed AI platforms: Provide insights into trade-offs versus AWS SageMaker and Alibaba PAI in terms of scalability, performance, and cost.


Deliverables
Reproducible infrastructure (Helm charts, manifests, and configuration).


Monitoring dashboards in Prometheus & Grafana for GPU and workload observability.


Benchmark results, including GPU utilization vs workload scaling behavior.


A research-style report with comparative analysis and actionable recommendations.


Technologies Used
Kubernetes (kubeadm) for cluster orchestration and full control of lifecycle.


NVIDIA GPU Operator + DCGM exporter for GPU management and metrics.


KEDA for event-driven autoscaling from GPU utilization and Kafka lag.


Kafka + Flink for batch and streaming data ingestion.


PyTorch for model training and inference.


KServe + NVIDIA Triton for scalable inference serving.


Prometheus + Grafana for observability and monitoring.


Project Milestones / Roadmap
Step 1: GPU-Ready Kubernetes Cluster
Deploy Kubernetes with kubeadm, install GPU Operator and DCGM exporter, validate with a PyTorch GPU model.


Step 2: Hybrid Data Pipeline (Batch + Streaming)
Set up Kafka and Flink, integrate with AI model training/inference.


Step 3: GPU-Aware Autoscaling Implementation
Configure KEDA with GPU utilization and Kafka lag triggers.


Step 4: Monitoring & Benchmarks
Run performance tests, collect metrics (latency, throughput, GPU util, cost-equivalent).


Step 5: Research Analysis & Comparison
Benchmark against managed platforms, write research report with findings.


Value to SGMw (Automotive Industry Partnership)
This project supports the SGMw–WUT partnership (6M€ investment) by developing scalable AI infrastructure tailored to automotive industry use cases:
Real-time telemetry analysis for connected vehicles.


Predictive maintenance leveraging streaming data.


Computer vision for autonomous driving and quality inspection.


The insights gained will provide SGMw with a blueprint for GPU-optimized MLOps, enabling reliable and cost-efficient deployment of industrial AI at scale.
Conclusion
By combining GPU-aware autoscaling, hybrid AI pipelines, and Kubernetes-native infrastructure, this project bridges the gap between AI, Big Data, and Cloud-Native architectures. Beyond its academic contributions, it delivers tangible value to the automotive sector by showcasing how scalable AI pipelines can drive real-world, industry-grade applications.

