# Windows Interim Development Workflow

Until the bare-metal hypervisor is reinstalled with Ubuntu, use the Windows server (via WSL2) as a development workstation to iterate on Kubernetes components and the GPU autoscaler code.

## 1. WSL2 Base Setup

1. Option A (automation via PowerShell): run `scripts/setup-windows-dev.ps1` from an elevated PowerShell prompt. The script enables WSL2, installs Ubuntu 22.04, deploys Docker Desktop, and bootstraps Terraform/Ansible/kind/kubectl/helm inside WSL. Re-run after each reboot until it reports completion.
2. Option B (automation via Ansible): from your controller machine, execute `ansible-playbook infra/windows/ansible/playbooks/prepare-windows-dev.yaml` (WinRM/PSRP required). Install the PSRP Python dependencies first (`pipx install pypsrp` or `python3 -m pip install pypsrp`) and ensure WinRM is enabled on the server (`Enable-PSRemoting -Force`). The playbook mirrors the PowerShell script, handles reboots, and drops the same WSL bootstrap tooling.
3. Option C (manual): enable WSL2 and install Ubuntu 22.04 (`wsl --install`), then inside WSL execute the package install commands listed in the script (see comments in `setup-windows-dev.ps1`).

## 2. Container Runtime & Local Kubernetes

- **Preferred**: install Docker Desktop with WSL integration enabled. Alternatively install `docker-ce` directly in WSL.
- Create a local Kubernetes cluster for development using `kind` (works well inside WSL and mirrors upstream behavior):
  ```bash
  curl -Lo ./kind https://kind.sigs.k8s.io/dl/v0.22.0/kind-linux-amd64
  chmod +x ./kind
  sudo mv ./kind /usr/local/bin
  kind create cluster --name autoscaler-dev
  ```
- Install `kubectl` and `helm` for interacting with the cluster:
  ```bash
  sudo curl -L https://dl.k8s.io/release/v1.29.4/bin/linux/amd64/kubectl -o /usr/local/bin/kubectl
  sudo chmod +x /usr/local/bin/kubectl
  curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
  ```

## 3. Developing the GPU Autoscaler

- Use the kind cluster to run unit/integration tests without GPUs.
- Build and run the Go service from WSL:
  ```bash
  cd go/scalers/keda-gpu-scaler
  go test ./...
  docker build -t autoscaler:dev .
  kind load docker-image autoscaler:dev --name autoscaler-dev
  kubectl apply -f deploy/dev-manifests/
  ```
- Mock GPU metrics: deploy a Prometheus instance and synthetic DCGM exporter to validate scaling logic.

## 4. Experimenting with KEDA/Kubernetes

- Deploy KEDA and other dependencies into the kind cluster via Helm or manifests. This lets you iterate on ScaledObject CRDs and autoscaler parameters before real hardware is ready.
- Store manifests/Helm values in the repo (e.g., under `k8s/` or `helm/`) to reuse later on the production cluster.

## 5. Preparing for Hardware Migration

- While working on Windows, keep the infrastructure code updated (Ansible, Terraform) in this repo.
- When the bare-metal host is reinstalled in Ubuntu, reuse the same tooling to provision the real cluster. The code developed against kind transfers with minimal changes.

## Limitations

- No real GPU access from the current Windows setup; GPU-specific performance tests will wait for the Ubuntu migration.
- Terraform/libvirt configuration cannot apply until the hypervisor is Linux-based.

## Checklist Summary

1. Enable WSL2 + install tooling (Ansible, Terraform, kubectl, helm, kind).
2. Run a local kind cluster inside WSL for Kubernetes experimentation.
3. Develop and test the autoscaler code against this cluster.
4. Track infrastructure automation changes in Git so they are ready for execution post-migration.
- Install prerequisites on control node for PSRP (e.g. `pipx install pypsrp` or `python3 -m pip install pypsrp`).
