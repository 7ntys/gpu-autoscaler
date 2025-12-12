# Grafana Dashboards for GPU Autoscaler

This directory contains production-ready Grafana dashboards for monitoring and debugging the GPU autoscaler.

## Dashboards

### 1. GPU Autoscaler - Overview
**File:** `gpu-autoscaler-overview.json`

Main monitoring dashboard with comprehensive GPU and scaling metrics.

**Sections:**
- 🎯 **System Health** — Active GPUs, avg utilization, replicas, scale events
- 📈 **GPU Metrics** — Utilization and memory over time per GPU
- ⚡ **Autoscaling Behavior** — Replicas vs GPU load correlation, efficiency score
- 🌡️ **Temperature & Power** — Thermal and power consumption monitoring
- 📊 **Workload Performance** — Latency heatmap and throughput

**Features:**
- Template variables for namespace and deployment filtering
- Annotations for scale events
- Modern visualizations (gradients, smooth lines, gauges)

---

### 2. GPU Autoscaler - Benchmark Comparison
**File:** `gpu-benchmark-comparison.json`

Compare autoscaling strategies side-by-side.

**Visualizations:**
- Bar gauges for latency and efficiency by strategy
- Time series with strategy overlay
- Summary table with all key metrics

**Strategies supported:**
- CPU-only baseline
- GPU-only autoscaling
- Hybrid (GPU + demand)

---

### 3. KEDA Scaler Debug
**File:** `keda-scaler-debug.json`

Deep-dive into KEDA external scaler internals.

**Panels:**
- Scaler active status
- Raw metric values from Prometheus
- Combined score after policy evaluation
- Desired vs actual replicas timeline
- Scale up/down event counts
- State timeline visualization
- Scaler logs (if Loki configured)

---

## Installation

### Option 1: Import via Grafana UI

1. Log into Grafana (default: `http://localhost:3000`)
2. Go to **Dashboards** → **Import**
3. Upload the JSON file or paste its contents
4. Select your Prometheus datasource
5. Click **Import**

### Option 2: Provisioning (Recommended for K8s)

Add to your Grafana ConfigMap or `provisioning/dashboards/`:

```yaml
apiVersion: 1
providers:
  - name: 'gpu-autoscaler'
    orgId: 1
    folder: 'GPU Autoscaler'
    type: file
    disableDeletion: false
    editable: true
    options:
      path: /var/lib/grafana/dashboards/gpu-autoscaler
```

Then mount dashboards as a ConfigMap:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: grafana-dashboards-gpu
  labels:
    grafana_dashboard: "1"
data:
  gpu-autoscaler-overview.json: |
    { ... }
```

---

## Required Metrics

These dashboards expect the following metrics to be available:

### DCGM Exporter (GPU metrics)
- `DCGM_FI_DEV_GPU_UTIL` — GPU compute utilization %
- `DCGM_FI_DEV_MEM_COPY_UTIL` — GPU memory utilization %
- `DCGM_FI_DEV_GPU_TEMP` — GPU temperature (°C)
- `DCGM_FI_DEV_POWER_USAGE` — GPU power draw (W)

### Kube-state-metrics
- `kube_deployment_status_replicas`
- `kube_deployment_status_replicas_ready`

### KEDA metrics (optional)
- `keda_scaler_active`
- `keda_scaler_metrics_value`
- `keda_scaler_errors_total`
- `keda_scaled_object_desired_replicas`

### Application metrics
- `http_requests_total`
- `http_request_duration_seconds_bucket`
- `kafka_consumergroup_lag` (for hybrid mode)

---

## Datasource Configuration

Dashboards use the variable `${DS_PROMETHEUS}` for the Prometheus datasource.

If your datasource has a different UID, update the `datasource` fields in the JSON or use Grafana's import variable mapping.

---

## Screenshots

*(To be added after deployment)*

---

## Customization

All dashboards are fully editable. Common customizations:

1. **Adjust thresholds** — Edit panel → Field → Thresholds
2. **Change refresh rate** — Dashboard settings → General → Auto refresh
3. **Add new metrics** — Edit panel → Add query
4. **Filter by labels** — Modify PromQL with label selectors
