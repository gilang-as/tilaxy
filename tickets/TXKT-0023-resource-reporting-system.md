# Resource Reporting System

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement detailed resource reporting from node agents to control plane, including real-time CPU usage, memory usage, disk usage, and VM-level metrics.

### Technical Context
- Collect metrics: CPU utilization (%), memory usage (MB), disk I/O, network I/O
- Per-VM metrics: CPU%, Memory, uptime, network bytes
- Report frequency: every 60s or with heartbeat
- Metrics aggregation in control plane for scheduling decisions
- Storage considerations: time-series database or aggregates only
- Use cgroups or /proc for resource collection

### Acceptance Criteria
- [ ] Node-level resource metrics collected accurately
- [ ] Per-VM resource metrics collected
- [ ] Metrics reported to control plane periodically
- [ ] Control plane stores or aggregates metrics
- [ ] Metrics influence scheduling decisions (prefer less loaded nodes)
- [ ] Metrics exposed via control plane API
- [ ] Historical metrics retained for N days (configurable)
- [ ] Metrics collection has minimal overhead (< 1% CPU)

### Definition of Done
- Accurate resource metrics collected and reported
- Control plane receives and uses metrics
- Scheduling considers node load
- Tests verify metric accuracy
- Metrics visible in monitoring system

### Complexity
Medium

### Dependencies
TXKT-0022

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
