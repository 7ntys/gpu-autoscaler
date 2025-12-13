# Production values for GPU Autoscaler GKE cluster
# Copy this to terraform.tfvars and customize

project_id = "kubernetes-gpu-autoscaler"
region     = "europe-west1"
zone       = "europe-west1-b"  # T4 available here

cluster_name = "gpu-autoscaler"
k8s_version  = "1.28"

# Default pool (non-GPU workloads)
default_node_count = 1
default_machine_type = "e2-medium"

# GPU pool
gpu_node_count   = 1      # Min nodes (can be 0)
gpu_node_max     = 3      # Max nodes for autoscaling
gpu_machine_type = "n1-standard-4"
gpu_type         = "nvidia-tesla-t4"
gpu_count        = 1

# Cost optimization
use_preemptible = true
use_spot        = true    # 70% cost savings
