#cloud-config
preserve_hostname: false
hostname: ${hostname}
users:
  - name: orchestrator
    gecos: GPU Orchestrator
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    groups: [sudo]
    ssh_authorized_keys:
      - ${ssh_public_key}
manage_etc_hosts: true
package_update: true
packages:
  - qemu-guest-agent
  - python3
  - python3-pip
  - git
  - apt-transport-https
final_message: "cloud-init completed."
