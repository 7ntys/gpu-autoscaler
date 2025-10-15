Helm Workspace

Purpose
- Umbrella chart skeleton to deploy the external scaler and wire optional dependencies (KEDA, Prometheus/Grafana) entirely on Kubernetes, both for kind (dev) and bare‑metal clusters.

Layout
- charts/autoscaler/Chart.yaml — umbrella chart definition and dependencies (KEDA, kube‑prometheus‑stack).
- charts/autoscaler/values.yaml — common defaults (kept minimal).
- charts/autoscaler/values-dev-kind.yaml — dev profile for kind (override here).
- charts/autoscaler/values-baremetal.yaml — bare‑metal profile (override here).
- charts/autoscaler/templates/ — scaler Deployment/Service and optional example ScaledObject.

Notes
- This is a scaffold. Tune values and add/remove subcharts per your needs.
- Prefer upstream charts as dependencies (KEDA, kube‑prometheus‑stack, Strimzi/Flink operators later).
- Keep images multi‑arch for portability.

