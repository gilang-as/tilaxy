# Node Heartbeat System

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement heartbeat mechanism where each node agent sends periodic health updates to control plane, enabling dead node detection and automated failover.

### Technical Context
- Heartbeat interval: configurable, default 30s
- Endpoint: `POST /api/v1/nodes/{node_id}/heartbeat`
- Payload: current_vm_count, available_cpu, available_memory, status
- Control plane marks nodes unhealthy if no heartbeat for 3 intervals
- Unhealthy nodes excluded from scheduling decisions
- Auto-recovery: node becomes healthy when heartbeats resume

### Acceptance Criteria
- [ ] Node agent sends heartbeat every interval
- [ ] Heartbeat includes current resource state
- [ ] Control plane detects missing heartbeats
- [ ] Nodes marked unhealthy after threshold
- [ ] Unhealthy nodes excluded from VM scheduling
- [ ] Automatic recovery when heartbeats resume
- [ ] Configurable heartbeat interval and timeout
- [ ] Control plane API to view node health status

### Definition of Done
- Heartbeat system reliably detects dead nodes
- Control plane excludes unhealthy nodes
- Auto-recovery works correctly
- Tests simulate heartbeat failures
- Monitoring dashboard shows node health

### Complexity
Medium

### Dependencies
TXKT-0021

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
