Deployment Guide (Scaffold)

Goals
- Single Kubernetes-first path for dev (kind) and bare-metal Ubuntu.
- No code here, only structure and pointers. Fill in as you implement.

Profiles
- Dev (kind): lightweight, synthetic metrics, quick iteration.
- Bare-metal: GPU Operator + DCGM Exporter, real Prometheus scrape.

Steps (Dev/kind)
1) Create cluster:
   - `kind create cluster --name autoscaler-dev --config infra/kind/cluster.yaml`
2) Add Helm repos (once):
   - `helm repo add kedacore https://kedacore.github.io/charts`
   - `helm repo add prometheus-community https://prometheus-community.github.io/helm-charts`
   - `helm repo update`
3) Install KEDA via Helm:
   - `make keda-install`
4) Observability (Prometheus + Grafana) without Helm (quick path):
   - `make kind-obsv-apply`
   - Port-forward (in another terminal): `make kind-obsv-forward`
   - Prometheus: http://localhost:9090, Grafana: http://localhost:3000 (admin/admin)
5) (Optional) Install umbrella chart once available:
   - `helm upgrade --install autoscaler charts/autoscaler -f charts/autoscaler/values-dev-kind.yaml`
6) Verify:
   - KEDA pods Ready, Prometheus reachable (via port-forward or Service).
5) Add your target Deployment and enable the example ScaledObject once ready.

Steps (Bare-metal)
1) Prepare cluster networking/storage (MetalLB, StorageClass) — document IP pool and class names.
2) Add Helm repos and install umbrella chart:
   - `helm upgrade --install autoscaler charts/autoscaler -f charts/autoscaler/values-baremetal.yaml`
3) Install NVIDIA GPU Operator and DCGM Exporter; validate metrics are in Prometheus.
4) Deploy workload(s) and connect ScaledObject to the scaler.

Notes
- Keep all environment differences in Helm values; avoid editing templates per-env.
- Use multi-arch images and a registry accessible from bare-metal nodes.
- For Kafka/Flink, prefer operators (Strimzi, Flink K8s Operator) and add them later as chart dependencies.
