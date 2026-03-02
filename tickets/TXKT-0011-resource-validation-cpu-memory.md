# Resource Validation (CPU/Memory)

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement resource validation logic to ensure VM creation requests don't exceed node capacity or configured limits.

### Technical Context
- Validate CPU: vCPUs must be >= 1, <= node total CPUs, <= max per VM config
- Validate Memory: RAM must be >= 128MB, <= node total RAM - reserved - allocated
- Track allocated resources across all VMs on the node
- Consider reserved resources for host system (configurable, default 20%)
- Validation happens before VM creation
- Return clear error messages for resource constraint violations

### Acceptance Criteria
- [ ] CPU validation enforces min (1) and max constraints
- [ ] Memory validation enforces min (128MB) and max constraints
- [ ] Node capacity calculated: total - reserved - currently allocated
- [ ] Resource tracking updated on VM create/delete
- [ ] Clear error messages for each validation failure type
- [ ] Configuration for reserved resources and per-VM limits
- [ ] Unit tests for all validation scenarios
- [ ] Integration tests verify actual resource enforcement

### Definition of Done
- Resource validation blocks invalid VM creation requests
- Allocated resources tracked accurately
- Error messages clearly indicate constraint violations
- Tests cover edge cases (exact capacity, over capacity)
- Documentation on resource limits and calculation

### Complexity
Medium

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
