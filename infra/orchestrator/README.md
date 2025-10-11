# Orchestrator Infrastructure

Assets required to build and configure the Kubernetes control-plane VM hosted on the GPU bare-metal server.

## Terraform (libvirt)

Located in `terraform/` and provisions the VM using:

- Ubuntu 22.04 cloud image (download separately).
- Cloud-init seed files from `cloud-init/`.
- Configurable CPU/RAM/disk parameters via variables.

### Usage

```bash
cp terraform/example.tfvars terraform/local.tfvars
# edit terraform/local.tfvars to set ssh_public_key, cloud_image_path, etc.
terraform -chdir=terraform init
terraform -chdir=terraform apply -var-file=local.tfvars
```

## Cloud-init

`cloud-init/` contains the `user-data.tpl` template and `network-config.yaml` used to seed the VM. The template consumes variables from Terraform (hostname, SSH key) so no manual edits are needed once `local.tfvars` is configured.

## Ansible

`ansible/` contains a bootstrap playbook that installs containerd, kubeadm, Terraform, Ansible tooling, and initializes the Kubernetes control plane.

Run it once the VM is reachable:

```bash
cd ansible
ansible-playbook playbooks/bootstrap.yaml
```

Tweak `inventory/hosts.ini` to point to the correct VM IP/hostname.
