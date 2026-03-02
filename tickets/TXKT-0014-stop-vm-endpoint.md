# Stop VM Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `POST /api/v1/vms/{vm_id}/stop` endpoint to gracefully stop a running Firecracker VM with timeout and force-stop fallback.

### Technical Context
- Endpoint: `POST /api/v1/vms/{vm_id}/stop`
- First attempt: Send ACPI shutdown via Firecracker API
- Wait for graceful shutdown (timeout: 30s)
- Fallback: Send SIGTERM to Firecracker process
- Last resort: Send SIGKILL after additional 10s
- Update VM state to Stopping → Stopped
- Clean up resources (socket, PID file)

### Acceptance Criteria
- [ ] `POST /api/v1/vms/{vm_id}/stop` stops specified VM
- [ ] Graceful shutdown attempted first
- [ ] Timeout triggers force stop (SIGTERM)
- [ ] SIGKILL used as last resort
- [ ] VM state updated to Stopped
- [ ] Resources cleaned up (socket, PID file)
- [ ] Returns 200 on success
- [ ] Returns 404 if VM not found
- [ ] Returns 409 if VM already stopped
- [ ] Handles VMs that are already dead
- [ ] Unit tests for each stop method
- [ ] Integration tests verify cleanup

### Definition of Done
- Endpoint stops VMs reliably
- Graceful shutdown works when possible
- Force stop works when graceful fails
- Resource cleanup verified
- Tests cover all stop scenarios
- API documented with timeout behavior

### Complexity
Medium

### Dependencies
TXKT-0013

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
