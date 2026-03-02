# Workspace Lifecycle Tracking

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement comprehensive workspace lifecycle tracking from creation through running, idle, stopped, and deletion states with automatic actions based on lifecycle events.

### Technical Context
- Lifecycle states: Creating, Starting, Running, Idle, Stopping, Stopped, Deleting, Deleted, Failed
- State transitions tracked in control plane database
- Idle detection: VM running but no activity for N minutes
- Auto-stop idle VMs after threshold
- Auto-delete stopped VMs after retention period
- Lifecycle webhooks for external integrations
- Audit log of all state transitions

### Acceptance Criteria
- [ ] All workspace lifecycle states defined and tracked
- [ ] State transition rules enforced
- [ ] Idle detection based on configurable criteria
- [ ] Auto-stop idle workspaces (configurable threshold)
- [ ] Auto-delete stopped workspaces (configurable retention)
- [ ] Lifecycle events published for integrations
- [ ] Audit log of all lifecycle changes with timestamp and actor
- [ ] API to query workspace lifecycle history

### Definition of Done
- Lifecycle states accurately tracked
- Automatic actions work reliably
- State transitions logged and queryable
- Tests verify lifecycle flows
- Documentation explains lifecycle management

### Complexity
Large

### Dependencies
TXKT-0024

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
