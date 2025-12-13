# Cluster outputs
output "cluster_name" {
  description = "GKE cluster name"
  value       = google_container_cluster.primary.name
}

output "cluster_endpoint" {
  description = "GKE cluster endpoint"
  value       = google_container_cluster.primary.endpoint
  sensitive   = true
}

output "cluster_ca_certificate" {
  description = "GKE cluster CA certificate"
  value       = google_container_cluster.primary.master_auth[0].cluster_ca_certificate
  sensitive   = true
}

output "cluster_location" {
  description = "GKE cluster location"
  value       = google_container_cluster.primary.location
}

# Registry outputs
output "registry_url" {
  description = "Artifact Registry URL for docker push"
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.images.repository_id}"
}

# Service account outputs
output "workload_service_account" {
  description = "Service account email for workload identity"
  value       = google_service_account.workload.email
}

# Kubectl connection command
output "kubectl_command" {
  description = "Command to configure kubectl"
  value       = "gcloud container clusters get-credentials ${var.cluster_name} --zone ${var.zone} --project ${var.project_id}"
}

# Docker auth command
output "docker_auth_command" {
  description = "Command to authenticate Docker with Artifact Registry"
  value       = "gcloud auth configure-docker ${var.region}-docker.pkg.dev"
}

# Cost estimation
output "cost_info" {
  description = "Cost optimization notes"
  value       = <<-EOT
    Cost Optimization Applied:
    - Zonal cluster (vs regional): ~66% cheaper for control plane
    - Spot VMs for GPU nodes: ~70% cheaper
    - GPU pool scale-to-zero: No cost when idle
    - e2-medium default nodes: Cheapest option
    - Minimal logging/monitoring

    Estimated monthly cost (with 1 T4 GPU running 8h/day):
    - Control plane: ~$73/month
    - Default nodes (1x e2-medium spot): ~$7/month
    - GPU nodes (1x n1-standard-4 + T4 spot, 8h/day): ~$80/month
    - Total: ~$160/month
  EOT
}
