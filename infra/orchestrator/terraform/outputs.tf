output "orchestrator_vm_id" {
  description = "UUID of the orchestrator libvirt domain."
  value       = libvirt_domain.orchestrator_vm.id
}

output "orchestrator_ip_hint" {
  description = "IP collected from libvirt network leases (if using default network DHCP)."
  value       = libvirt_domain.orchestrator_vm.network_interface[0].addresses
}
