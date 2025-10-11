# Example variables for provisioning the orchestrator VM
libvirt_uri       = "qemu:///system"
pool_name         = "default"
cloud_image_path  = "/var/lib/libvirt/images/ubuntu-22.04-server-cloudimg-amd64.img"
ssh_public_key    = "ssh-ed25519 AAAA...REPLACE_WITH_YOUR_KEY"
vm_name           = "gpu-orchestrator"
vm_memory_mb      = 32768
vm_vcpus          = 6
root_volume_size  = 214748364800
