# GPU Autoscaler Stack Overview

## 1. Physical Layer

- Two bare-metal servers equipped with NVIDIA GPUs (target: V100 class).
- Both servers run **Ubuntu Server 22.04 LTS** with KVM/libvirt enabled.
- Power, cooling, and network segregation for management vs workload traffic.

## 2. Hypervisor Layer

- **Host A**: primary hypervisor hosting the control-plane VM while also providing GPU resources for workloads.
  - Resources reserved for orchestrator VM: ~6 vCPU, 32 GB RAM, 200 GB SSD.
  - Remaining GPUs/CPUs allocated to Kubernetes worker role.
- **Host B**: dedicated GPU worker (no control-plane VM) to balance loads.
- Hypervisor services: libvirtd (exposed via SSH), storage pool (default or ZFS), SR-IOV enabled if available.

## 3. Base OS Preparation (Bare Metal)

- Configuration applied via Ansible/Packer:
  - Install NVIDIA 535.x drivers, CUDA 12.2, `nvidia-container-toolkit`.
  - Enable DCGM exporter, persistence mode, MIG profiles if needed.
  - Kernel tuning: hugepages, IRQ affinity, disable C-states, NVMe tuning.
  - Install KVM/libvirt, `virt-install`, `qemu-kvm` for hosting the orchestrator VM.
  - Node labelling/tainting plan: `nvidia.com/gpu=true:NoSchedule`, `role=gpu-worker`, `autoscaler.nodeclass=GPU`.

## 4. Orchestrator VM

- Ubuntu 22.04 cloud image cloned via Terraform/libvirt once hypervisor is ready.
- Bootstrapped with cloud-init (`user-data.tpl`, `network-config.yaml`).
- Ansible bootstrap playbook installs:
  - containerd runtime
  - Kubernetes control-plane components (kubeadm, kubelet, kubectl)
  - Terraform, ansible-core (via pipx), ArgoCD CLI, git tooling.
- `kubeadm init` runs inside the VM; kubeconfig saved to `~orchestrator/.kube/config`.

## 5. Kubernetes Cluster Layout

- Control plane lives inside orchestrator VM (single-node initially, future HA via stacked etcd or external etcd on host B).
- Worker nodes: both bare-metal hosts join via `kubeadm join`, remain tainted to accept only GPU workloads.
- Networking: install CNI (e.g., Calico or Flannel) post-bootstrap.
- GPU management: NVIDIA GPU Operator deployed via GitOps after cluster up.

## 6. Autoscaling & Workload Tooling

- KEDA operators and custom Go-based GPU scaler (located in `go/scalers/keda-gpu-scaler`).
- Streaming/batch pipeline: Kafka + Flink, deployed via Helm/Argo.
- Inference services: KServe + NVIDIA Triton.
- ML frameworks: PyTorch for training/inference workloads.

## 7. Observability

- Prometheus + Grafana stack, ingest DCGM exporter metrics, node exporter, custom app metrics.
- Alerting integrated with cluster scaling rules.

## 8. Infrastructure Automation Workflow

1. Prepare bare-metal hosts with Ansible/Packer roles.
2. Use Terraform (libvirt provider) from Mac/CI/WSL to clone orchestrator VM onto Host A.
3. Run Ansible bootstrap to configure the VM and initialize Kubernetes control plane.
4. Join physical hosts to the cluster and apply GPU taints/labels.
5. Deploy base components via GitOps/Helm (CNI, GPU Operator, Prometheus, autoscalers, pipelines).
6. Continually capture decisions in `docs/decision-log.md`.

## 9. Backup & Recovery Strategy

- Terraform state stored in MinIO bucket with locking (etcdctl lock); nightly snapshots.
- GitOps secrets managed with SOPS+age; keys stored offsite.
- Kubernetes etcd snapshot saved hourly; artifacts stored in MinIO with retention.
- Restore playbook documents rehydration steps in `project.md`.

## 10. Transient Phase (Before Hypervisor Conversion)

- Until hypervisor runs Ubuntu/KVM, VM provisioning can be done manually or via WSL scripts.
- Terraform configuration remains ready for automatic provisioning once migration is complete.

## 11. Roadmap Alignment

- Matches project milestones: cluster readiness, hybrid pipeline, GPU autoscaling, monitoring, benchmarking, comparative analysis.
- Stack designed to shift fully into GitOps/automation once both bare-metal hosts are operational.

