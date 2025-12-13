# Project configuration
variable "project_id" {
  description = "GCP Project ID"
  type        = string
  default     = "kubernetes-gpu-autoscaler"
}

variable "region" {
  description = "GCP region"
  type        = string
  default     = "europe-west1"
}

variable "zone" {
  description = "GCP zone for GPU nodes (must have T4 availability)"
  type        = string
  default     = "europe-west1-b"  # T4 available in eu-west1-b
}

# Cluster configuration
variable "cluster_name" {
  description = "GKE cluster name"
  type        = string
  default     = "gpu-autoscaler"
}

variable "k8s_version" {
  description = "Kubernetes version"
  type        = string
  default     = "1.28"
}

# Node pool configuration
variable "default_node_count" {
  description = "Number of nodes in default pool"
  type        = number
  default     = 1  # Minimum for cost
}

variable "default_machine_type" {
  description = "Machine type for default nodes"
  type        = string
  default     = "e2-medium"  # Cheapest option
}

variable "gpu_node_count" {
  description = "Number of GPU nodes (min)"
  type        = number
  default     = 1
}

variable "gpu_node_max" {
  description = "Maximum GPU nodes for autoscaling"
  type        = number
  default     = 3
}

variable "gpu_machine_type" {
  description = "Machine type for GPU nodes"
  type        = string
  default     = "n1-standard-4"  # Required for T4
}

variable "gpu_type" {
  description = "GPU accelerator type"
  type        = string
  default     = "nvidia-tesla-t4"
}

variable "gpu_count" {
  description = "Number of GPUs per node"
  type        = number
  default     = 1
}

# Cost optimization
variable "use_preemptible" {
  description = "Use preemptible/spot VMs for GPU nodes (70% cheaper)"
  type        = bool
  default     = true
}

variable "use_spot" {
  description = "Use Spot VMs instead of preemptible (newer, similar pricing)"
  type        = bool
  default     = true
}
