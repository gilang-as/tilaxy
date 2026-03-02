# Get VM Status Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `GET /api/v1/vms/{vm_id}/status` endpoint to retrieve current status and metadata of a specific VM.

### Technical Context
- Endpoint: `GET /api/v1/vms/{vm_id}/status`
- Response includes: vm_id, status, vcpu_count, mem_size_mb, uptime, socket_path, pid, created_at
- Status derivation: Check process state, verify PID exists, validate socket exists
- Real-time status check against process (not just cached state)
- Include resource usage if available (optional Phase 2 enhancement)

### Acceptance Criteria
- [ ] `GET /api/v1/vms/{vm_id}/status` returns VM status
- [ ] Response includes all required fields
- [ ] Status reflects actual process state (checks PID)
- [ ] Returns 200 with VM details on success
- [ ] Returns 404 if VM not found
- [ ] Uptime calculated correctly for running VMs
- [ ] Socket path validation matches actual filesystem
- [ ] Unit tests for status calculation
- [ ] Integration tests with running VMs

### Definition of Done
- Endpoint returns accurate VM status
- Status reflects real process state
- All metadata fields populated correctly
- Tests verify status accuracy
- API documented with response schema

### Complexity
Medium

### Dependencies
TXKT-0012

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
