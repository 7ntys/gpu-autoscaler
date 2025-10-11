variable "libvirt_uri" {
  description = "Connection URI for the libvirt daemon on the GPU host."
  type        = string
  default     = "qemu:///system"
}

variable "pool_name" {
  description = "Name of the libvirt storage pool used to store VM disks."
  type        = string
  default     = "default"
}

variable "root_volume_size" {
  description = "Size of the orchestrator VM root disk (in bytes)."
  type        = number
  default     = 214748364800
}

variable "vm_memory_mb" {
  description = "Memory allocation for the orchestrator VM in megabytes."
  type        = number
  default     = 32768
}

variable "vm_vcpus" {
  description = "Number of virtual CPUs assigned to the orchestrator VM."
  type        = number
  default     = 6
}

variable "cloud_image_path" {
  description = "Path to the downloaded Ubuntu 22.04 cloud image on the hypervisor host."
  type        = string
}

variable "vm_name" {
  description = "Libvirt domain name for the orchestrator control-plane VM."
  type        = string
  default     = "gpu-orchestrator"
}

variable "cloudinit_user_data" {
  description = "Path to the cloud-init user-data template file."
  type        = string
  default     = "../cloud-init/user-data.tpl"
}

variable "cloudinit_network_config" {
  description = "Path to the cloud-init network-config YAML file."
  type        = string
  default     = "../cloud-init/network-config.yaml"
}

variable "ssh_public_key" {
  description = "Public SSH key to authorize for the orchestrator user."
  type        = string
}
