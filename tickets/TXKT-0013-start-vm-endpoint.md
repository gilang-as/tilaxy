# Start VM Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `POST /api/v1/vms/{vm_id}/start` endpoint to start a created Firecracker VM by sending the start command via API socket.

### Technical Context
- Endpoint: `POST /api/v1/vms/{vm_id}/start`
- Communicates with Firecracker via Unix socket API
- Send PUT request to `/actions` with action type "InstanceStart"
- Wait for successful response or timeout (10s)
- Update VM state from Created → Starting → Running
- Handle errors: VM not found, already running, start failure

### Acceptance Criteria
- [ ] `POST /api/v1/vms/{vm_id}/start` starts specified VM
- [ ] Communicates with Firecracker socket API correctly
- [ ] VM state updated to Running on success
- [ ] Returns 200 with updated status on success
- [ ] Returns 404 if VM not found
- [ ] Returns 409 if VM already running
- [ ] Returns 500 on Firecracker API errors
- [ ] Timeout handling (10s) with clear error
- [ ] Unit tests with mocked socket communication
- [ ] Integration tests with real Firecracker

### Definition of Done
- Endpoint successfully starts VMs
- State transitions validated
- Error scenarios handled correctly
- Socket communication reliable
- Tests cover all scenarios
- API documented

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
