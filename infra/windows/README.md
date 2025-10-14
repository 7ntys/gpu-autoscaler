# Windows Automation

Ansible playbook to configure the temporary Windows Server workstation for GPU autoscaler development (WSL2 + Docker Desktop + toolchain).

## Requirements

- Run Ansible from a controller (e.g., your Mac or WSL) with `ansible [core] >= 2.15` and the `ansible.windows` collection.
- Windows host accessible via WinRM/PSRP (enable with `Enable-PSRemoting` on the server).
- Credentials in `inventory/hosts.ini`.

## Usage

```bash
cd infra/windows/ansible
ansible-galaxy collection install ansible.windows
ansible-playbook playbooks/prepare-windows-dev.yaml
```

The playbook:
- Enables WSL + VirtualMachinePlatform features and reboots if needed.
- Installs Ubuntu 22.04 WSL (requires initial manual user setup if not yet initialised).
- Installs Docker Desktop silently and toggles WSL integration for Ubuntu.
- Bootstraps the Ubuntu distro with Terraform, Ansible, kubectl, helm, kind.

If the run aborts with a message about launching the Ubuntu app, open “Ubuntu 22.04” once on the Windows server to create the first user, then rerun the playbook.
