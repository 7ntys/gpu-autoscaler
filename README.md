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

## Provisioning the demo VM

The Ansible playbook in `playbooks/setup.yml` can bootstrap a remote VM. Configuration lives in `playbooks/.env` (ignored by git).

1. Copy the template and update your secrets:

   ```bash
   cd playbooks
   cp .env.example .env
   # Edit .env
   ```

   Example values:

   ```
   PROJECT_REPO_URL=https://github.com/7ntys/gpu-autoscaler.git
   PROJECT_REPO_USERNAME=x-access-token
   PROJECT_REPO_TOKEN=ghp_your_token
   ```

   Use a GitHub fine-grained personal access token scoped to this repository with **Contents: Read** permission (or a classic token with the `repo` scope).

2. Run the provisioning playbook via the included `Makefile`:

   ```bash
   make setup
   ```

   The `setup` target loads `.env`, checks the required variables, and executes `ansible-playbook -i inventory.ini setup.yml --ask-become-pass` with the right `-e` parameters. A dry run is available with `make setup-check`.

Never commit the populated `.env`; it contains credentials.
