# GKE Infrastructure for GPU Autoscaler

This Terraform configuration creates a cost-optimized GKE cluster with GPU support.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     GCP Project                                  │
│                kubernetes-gpu-autoscaler                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                  VPC: gpu-autoscaler-vpc                   │ │
│  │                                                            │ │
│  │  ┌──────────────────────────────────────────────────────┐ │ │
│  │  │              Subnet: gpu-autoscaler-subnet           │ │ │
│  │  │                   10.0.0.0/20                        │ │ │
│  │  │                                                      │ │ │
│  │  │  ┌────────────────────────────────────────────────┐ │ │ │
│  │  │  │          GKE: gpu-autoscaler (private)        │ │ │ │
│  │  │  │                                                │ │ │ │
│  │  │  │  ┌──────────────┐  ┌────────────────────────┐ │ │ │ │
│  │  │  │  │ default-pool │  │      gpu-pool          │ │ │ │ │
│  │  │  │  │  e2-medium   │  │ n1-standard-4 + T4 GPU │ │ │ │ │
│  │  │  │  │   (Spot)     │  │    (Spot, scale 0-3)   │ │ │ │ │
│  │  │  │  └──────────────┘  └────────────────────────┘ │ │ │ │
│  │  │  └────────────────────────────────────────────────┘ │ │ │
│  │  └──────────────────────────────────────────────────────┘ │ │
│  │                                                            │ │
│  │  ┌─────────────────┐    ┌─────────────────────────────┐  │ │
│  │  │   Cloud NAT     │    │  Artifact Registry          │  │ │
│  │  │ (outbound inet) │    │  gpu-autoscaler (Docker)    │  │ │
│  │  └─────────────────┘    └─────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘
```

## Cost Optimization

| Feature | Savings | Applied |
|---------|---------|---------|
| Zonal cluster (vs regional) | ~66% on control plane | ✅ |
| Spot VMs for all nodes | ~70% | ✅ |
| GPU pool scale-to-zero | No cost when idle | ✅ |
| e2-medium default nodes | Cheapest option | ✅ |
| Minimal logging/monitoring | ~$20/month | ✅ |
| Artifact Registry cleanup | Storage costs | ✅ |

**Estimated monthly cost (1 T4 running 8h/day): ~$160/month**

## Prerequisites

```bash
# Install tools
brew install terraform google-cloud-sdk

# Authenticate
gcloud auth login
gcloud auth application-default login

# Set project
gcloud config set project kubernetes-gpu-autoscaler

# Enable billing (if not already)
gcloud beta billing projects link kubernetes-gpu-autoscaler --billing-account=YOUR_BILLING_ACCOUNT
```

## Deployment

```bash
cd infra/gke

# Initialize Terraform
terraform init

# Preview changes
terraform plan

# Apply (create resources)
terraform apply

# Get kubectl credentials
$(terraform output -raw kubectl_command)

# Configure Docker for Artifact Registry
$(terraform output -raw docker_auth_command)
```

## Outputs

After deployment, Terraform provides:

| Output | Description |
|--------|-------------|
| `cluster_name` | GKE cluster name |
| `cluster_endpoint` | API server endpoint |
| `registry_url` | Artifact Registry URL for images |
| `kubectl_command` | Command to configure kubectl |
| `docker_auth_command` | Command to auth Docker |
| `cost_info` | Cost breakdown |

## Push Images

```bash
# Get registry URL
REGISTRY=$(terraform output -raw registry_url)

# Build and push scaler
cd ../app/scalers/keda-gpu-scaler
docker build -t $REGISTRY/gpu-autoscaler:latest .
docker push $REGISTRY/gpu-autoscaler:latest

# Build and push kafka-worker
cd ../app/workloads/inference/kafka-worker
docker build -t $REGISTRY/kafka-worker:latest .
docker push $REGISTRY/kafka-worker:latest
```

## Deploy Helm Chart

```bash
# Update values-gke.yaml with registry URL
cd charts/autoscaler
REGISTRY=$(terraform -chdir=../../infra/gke output -raw registry_url)
sed -i '' "s|gcr.io/YOUR_PROJECT_ID|$REGISTRY|g" values-gke.yaml

# Install
helm dependency update
helm install gpu-autoscaler . -f values-gke.yaml -n autoscaler --create-namespace
```

## Cleanup

```bash
# Delete Helm release first
helm uninstall gpu-autoscaler -n autoscaler
kubectl delete namespace autoscaler

# Destroy infrastructure
terraform destroy
```

## GPU Availability

T4 GPUs are available in these zones in europe-west1:
- `europe-west1-b` ✅ (configured)
- `europe-west1-c`
- `europe-west1-d`

Check current availability:
```bash
gcloud compute accelerator-types list --filter="zone:europe-west1"
```

## Troubleshooting

### GPU nodes not scaling up

```bash
# Check cluster autoscaler status
kubectl describe configmap cluster-autoscaler-status -n kube-system

# Check pending pods
kubectl get pods --all-namespaces | grep Pending
```

### Can't pull images

```bash
# Re-authenticate Docker
gcloud auth configure-docker europe-west1-docker.pkg.dev

# Check IAM permissions
gcloud artifacts repositories get-iam-policy gpu-autoscaler --location=europe-west1
```

### Quota errors

```bash
# Check GPU quota
gcloud compute regions describe europe-west1 --format="yaml(quotas)" | grep -A2 GPU
```
