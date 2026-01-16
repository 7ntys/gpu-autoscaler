# Artifact Registry for container images
resource "google_artifact_registry_repository" "images" {
  repository_id = "gpu-autoscaler"
  location      = var.region
  format        = "DOCKER"
  description   = "Container images for GPU autoscaler"

  cleanup_policies {
    id     = "keep-recent"
    action = "KEEP"
    most_recent_versions {
      keep_count = 5  # Keep last 5 tagged versions
    }
  }

  cleanup_policies {
    id     = "delete-untagged"
    action = "DELETE"
    condition {
      tag_state  = "UNTAGGED"
      older_than = "604800s"  # 7 days
    }
  }

  depends_on = [google_project_service.apis]
}

# Service account for workloads
resource "google_service_account" "workload" {
  account_id   = "gpu-autoscaler-workload"
  display_name = "GPU Autoscaler Workload Identity"
  description  = "Service account for GPU autoscaler pods"
}

# IAM bindings for monitoring
resource "google_project_iam_member" "workload_monitoring" {
  project = var.project_id
  role    = "roles/monitoring.viewer"
  member  = "serviceAccount:${google_service_account.workload.email}"
}

resource "google_project_iam_member" "workload_logging" {
  project = var.project_id
  role    = "roles/logging.logWriter"
  member  = "serviceAccount:${google_service_account.workload.email}"
}

# Workload Identity binding
resource "google_service_account_iam_member" "workload_identity" {
  service_account_id = google_service_account.workload.name
  role               = "roles/iam.workloadIdentityUser"
  member             = "serviceAccount:${var.project_id}.svc.id.goog[autoscaler/gpu-autoscaler]"

  depends_on = [google_container_cluster.primary]
}

# Firewall rule for internal communication
resource "google_compute_firewall" "internal" {
  name    = "${var.cluster_name}-internal"
  network = google_compute_network.vpc.name

  allow {
    protocol = "tcp"
    ports    = ["0-65535"]
  }

  allow {
    protocol = "udp"
    ports    = ["0-65535"]
  }

  allow {
    protocol = "icmp"
  }

  source_ranges = ["10.0.0.0/8"]
}
