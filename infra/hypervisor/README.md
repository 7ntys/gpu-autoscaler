# Hypervisor Preparation

Ansible content to convert the bare-metal GPU host into an Ubuntu 22.04 hypervisor with NVIDIA drivers, KVM/libvirt, and baseline tuning.

## Structure

- `ansible/`
  - `inventory/hosts.ini`: add hypervisor IP/user + libvirt admin key(s).
  - `playbooks/prepare-hypervisor.yaml`: orchestrates the roles below.
  - `roles/`
    - `base`: base packages, time sync.
    - `libvirt-kvm`: install/configure libvirtd, create admin user with SSH keys.
    - `gpu-stack`: install NVIDIA drivers (535), CUDA 12.2 toolkit, DCGM, container toolkit, enable services.
    - `system-tuning`: apply sysctl, disable THP, persist GPU daemon.

## Usage

```bash
cd infra/hypervisor/ansible
ansible-playbook playbooks/prepare-hypervisor.yaml -K
```

Before running, edit `inventory/hosts.ini` to point at the target bare-metal host and provide authorized SSH keys for the libvirt admin account used by Terraform/Ansible.
