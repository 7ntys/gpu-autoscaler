# Infrastructure Stack

This directory contains infrastructure-as-code assets for the GPU autoscaler lab.

- `orchestrator/terraform`: Terraform configuration targeting KVM/libvirt to provision the control-plane VM on the GPU host.
- `orchestrator/ansible`: Configuration management (playbooks, roles) to bootstrap the VM with Kubernetes control plane and tooling.
- `orchestrator/cloud-init`: Cloud-init seed files used during VM creation to apply initial configuration before Ansible runs.

Future subdirectories will host worker-node automation, networking, and monitoring components as the lab grows.
