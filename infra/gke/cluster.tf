# GKE Cluster
# Cost-optimized: private cluster, autopilot disabled for GPU support

resource "google_container_cluster" "primary" {
  provider = google-beta

  name     = var.cluster_name
  location = var.zone  # Zonal cluster (cheaper than regional)
  deletion_protection = false

  # Network configuration
  network    = google_compute_network.vpc.id
  subnetwork = google_compute_subnetwork.subnet.id

  # Private cluster for security
  private_cluster_config {
    enable_private_nodes    = true
    enable_private_endpoint = false  # Allow kubectl from outside
    master_ipv4_cidr_block  = "172.16.0.0/28"
  }

  # IP allocation
  ip_allocation_policy {
    cluster_secondary_range_name  = "pods"
    services_secondary_range_name = "services"
  }

  # We manage node pools separately
  remove_default_node_pool = true
  initial_node_count       = 1

  # Workload Identity (recommended for GKE)
  workload_identity_config {
    workload_pool = "${var.project_id}.svc.id.goog"
  }

  # Release channel (Regular for stable GPU support)
  release_channel {
    channel = "REGULAR"
  }

  # Disable features we don't need (cost savings)
  logging_config {
    enable_components = ["SYSTEM_COMPONENTS"]  # Minimal logging
  }

  monitoring_config {
    enable_components = ["SYSTEM_COMPONENTS"]
    managed_prometheus {
      enabled = false  # We use our own Prometheus
    }
  }

  # Addons
  addons_config {
    http_load_balancing {
      disabled = false
    }
    horizontal_pod_autoscaling {
      disabled = false
    }
    gce_persistent_disk_csi_driver_config {
      enabled = true
    }
  }

  # Maintenance window (off-peak hours)
  maintenance_policy {
    daily_maintenance_window {
      start_time = "03:00"  # 3 AM UTC
    }
  }

  # Resource labels for cost tracking
  resource_labels = {
    project     = "gpu-autoscaler"
    environment = "production"
    cost-center = "research"
  }

  depends_on = [
    google_project_service.apis,
    google_compute_subnetwork.subnet
  ]
}

# Default node pool (non-GPU workloads)
resource "google_container_node_pool" "default" {
  name       = "default-pool"
  location   = var.zone
  cluster    = google_container_cluster.primary.name

  # Autoscaling
  initial_node_count = var.default_node_count
  autoscaling {
    min_node_count = 1
    max_node_count = 3
  }

  node_config {
    machine_type = var.default_machine_type

    # Spot VMs for cost savings
    spot = var.use_spot

    # Minimal disk
    disk_size_gb = 30
    disk_type    = "pd-standard"

    # OAuth scopes
    oauth_scopes = [
      "https://www.googleapis.com/auth/cloud-platform"
    ]

    # Workload identity
    workload_metadata_config {
      mode = "GKE_METADATA"
    }

    labels = {
      node-type = "default"
    }

    tags = ["gke-node", "default-pool"]
  }

  management {
    auto_repair  = true
    auto_upgrade = true
  }
}

# GPU node pool
resource "google_container_node_pool" "gpu" {
  name       = "gpu-pool"
  location   = var.zone
  cluster    = google_container_cluster.primary.name

  # Autoscaling (scale to 0 when idle for cost savings)
  initial_node_count = 0  # Start with 0 to save costs
  autoscaling {
    min_node_count = 0    # Allow scale to zero
    max_node_count = var.gpu_node_max
  }

  node_config {
    machine_type = var.gpu_machine_type

    # GPU configuration
    guest_accelerator {
      type  = var.gpu_type
      count = var.gpu_count
      gpu_driver_installation_config {
        gpu_driver_version = "LATEST"
      }
    }

    # Spot VMs for 70% cost savings
    spot = var.use_spot

    # Disk configuration
    disk_size_gb = 50
    disk_type    = "pd-ssd"  # SSD for model loading

    # OAuth scopes
    oauth_scopes = [
      "https://www.googleapis.com/auth/cloud-platform"
    ]

    # Workload identity
    workload_metadata_config {
      mode = "GKE_METADATA"
    }

    labels = {
      node-type                = "gpu"
      "nvidia.com/gpu"         = "true"
      "cloud.google.com/gke-accelerator" = var.gpu_type
    }

    # Taint GPU nodes (only GPU workloads scheduled here)
    taint {
      key    = "nvidia.com/gpu"
      value  = "true"
      effect = "NO_SCHEDULE"
    }

    tags = ["gke-node", "gpu-pool"]
  }

  management {
    auto_repair  = true
    auto_upgrade = true
  }
}
