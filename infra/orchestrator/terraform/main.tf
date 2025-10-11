provider "libvirt" {
  uri = var.libvirt_uri
}

locals {
  orchestrator_hostname = var.vm_name
  base_image            = var.cloud_image_path
  user_data_template    = abspath(var.cloudinit_user_data)
  network_data_path     = abspath(var.cloudinit_network_config)
  rendered_user_data = templatefile(local.user_data_template, {
    hostname       = var.vm_name
    ssh_public_key = var.ssh_public_key
  })
}

resource "libvirt_volume" "ubuntu_base" {
  name      = "ubuntu-2204-cloudimg"
  pool      = var.pool_name
  source    = local.base_image
  format    = "qcow2"
  read_only = true
}

resource "libvirt_volume" "orchestrator_root" {
  name           = "${var.vm_name}-root.qcow2"
  pool           = var.pool_name
  base_volume_id = libvirt_volume.ubuntu_base.id
  size           = var.root_volume_size
}

data "local_file" "cloudinit_network_config" {
  filename = local.network_data_path
}

resource "libvirt_cloudinit_disk" "orchestrator_seed" {
  name           = "${var.vm_name}-seed.iso"
  pool           = var.pool_name
  user_data      = local.rendered_user_data
  network_config = data.local_file.cloudinit_network_config.content
}

resource "libvirt_domain" "orchestrator_vm" {
  name   = var.vm_name
  memory = var.vm_memory_mb
  vcpu   = var.vm_vcpus

  cloudinit = libvirt_cloudinit_disk.orchestrator_seed.id

  disk {
    volume_id = libvirt_volume.orchestrator_root.id
  }

  network_interface {
    network_name = "default"
  }

  console {
    type        = "pty"
    target_type = "serial"
    target_port = "0"
  }

  graphics {
    type        = "spice"
    listen_type = "address"
    autoport    = true
  }

  cpu {
    mode = "host-passthrough"
  }

  metadata {
    namespace = "http://cloudinit.readthedocs.org/"
    xml       = <<EOT
<cloud-init>
  <hostname>${local.orchestrator_hostname}</hostname>
</cloud-init>
EOT
  }
}
