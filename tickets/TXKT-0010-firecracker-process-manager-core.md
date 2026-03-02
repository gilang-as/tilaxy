# Firecracker Process Manager Core

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement core process manager for spawning, tracking, and managing Firecracker microVM processes with proper lifecycle management.

### Technical Context
- Manage Firecracker processes via `os/exec`
- Each VM gets unique socket path and PID tracking
- Support configuration: --api-sock, --config-file
- Track process state: Starting, Running, Stopping, Stopped, Failed
- Store process metadata: PID, socket path, VM ID, start time
- Clean up resources (sockets, PID files) on process termination
- Handle process crashes and zombie processes

### Acceptance Criteria
- [ ] Can spawn Firecracker process with correct arguments
- [ ] Process manager tracks all active Firecracker processes
- [ ] Each VM has unique socket path: `/run/firecracker/{vm_id}.sock`
- [ ] PID tracking for all spawned processes
- [ ] Process state machine implemented and enforced
- [ ] Proper cleanup on process exit (normal or crash)
- [ ] Zombie process prevention
- [ ] Process output captured to logs (STDOUT/STDERR)
- [ ] Can send signals (SIGTERM) to Firecracker processes
- [ ] Unit tests with mock processes
- [ ] Integration tests with real Firecracker binary

### Definition of Done
- Can spawn and track Firecracker processes
- State transitions work correctly
- Resource cleanup verified
- No resource leaks (sockets, file descriptors)
- Tests cover normal and error scenarios
- Documentation on process lifecycle

### Complexity
Large

### Dependencies
TXKT-0008

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
