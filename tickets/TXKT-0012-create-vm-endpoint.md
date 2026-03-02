# Create VM Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `POST /api/v1/vms` endpoint to create and configure a new Firecracker microVM with specified resources and kernel/rootfs.

### Technical Context
- Endpoint: `POST /api/v1/vms`
- Request body: `{"vm_id": "string", "vcpu_count": int, "mem_size_mb": int, "kernel_image_path": "string", "rootfs_path": "string", "boot_args": "string"}`
- Response: `{"vm_id": "string", "status": "created", "socket_path": "string"}`
- Workflow: Validate request → Check resources → Generate Firecracker config → Spawn process → Return success
- Firecracker config includes: boot-source, drives, machine-config, network-interfaces (if needed)
- Store VM metadata in memory (map or struct)

### Acceptance Criteria
- [ ] `POST /api/v1/vms` creates new VM with valid request
- [ ] Request validation for all required fields
- [ ] Resource validation using TXKT-0011 logic
- [ ] Generates valid Firecracker config JSON
- [ ] Spawns Firecracker process successfully
- [ ] Returns 201 with VM details on success
- [ ] Returns 400 for invalid requests
- [ ] Returns 409 if VM ID already exists
- [ ] Returns 507 for insufficient resources
- [ ] VM metadata stored and retrievable
- [ ] Unit tests for handler logic
- [ ] Integration tests with Firecracker

### Definition of Done
- Endpoint creates functional VMs
- Error handling covers all failure scenarios
- VM metadata persisted correctly
- Tests verify success and failure paths
- API documented with example requests/responses

### Complexity
Large

### Dependencies
TXKT-0010, TXKT-0011

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
