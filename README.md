# gpu-autoscaling

## KEDA External Scaler (gRPC)

This project includes a KEDA External Scaler implemented in Go.

- Server implementation: `go/scalers/keda-gpu-scaler/internal/scaler/server.go`
- Prometheus client: `go/scalers/keda-gpu-scaler/internal/prom/prom.go`

### Run locally

Use your own bootstrap to start the gRPC server via `StartServer(ctx, ":8080")`.

KEDA `ScaledObject` should reference your service address in the trigger metadata `scalerAddress`.

### Supported scaler metadata

- `prometheusUrl` (required): Prometheus base URL, e.g. `http://prometheus:9090`
- `query` (required): PromQL query that returns a scalar value
- `activationThreshold` (optional): float; scaler active when value > threshold (default: `0`)
- `metricName` (optional): name returned in `GetMetricSpec` and `GetMetrics` (default: `gpu_external_metric`)
- `targetSize` (optional): integer target for the metric (default: `1`)

### KEDA ScaledObject example

```yaml
apiVersion: keda.sh/v1alpha1
kind: ScaledObject
metadata:
  name: gpu-autoscaler
spec:
  scaleTargetRef:
    name: your-deployment
  triggers:
  - type: external
    metadata:
      scalerAddress: your-external-scaler.default.svc.cluster.local:8080
      prometheusUrl: http://prometheus:9090
      query: sum(rate(container_gpu_utilization[1m]))
      activationThreshold: "0"
      metricName: gpu_external_metric
      targetSize: "1"
```
