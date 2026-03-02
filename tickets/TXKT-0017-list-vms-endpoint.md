# List VMs Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `GET /api/v1/vms` endpoint to list all VMs managed by this node agent with filtering and pagination support.

### Technical Context
- Endpoint: `GET /api/v1/vms`
- Query params: `status` (filter), `limit` (default 50), `offset` (default 0)
- Response: `{"vms": [array of VM summaries], "total": int, "limit": int, "offset": int}`
- VM summary: vm_id, status, vcpu_count, mem_size_mb, created_at
- Sorted by created_at descending

### Acceptance Criteria
- [ ] `GET /api/v1/vms` returns list of all VMs
- [ ] Response includes pagination metadata
- [ ] Status filter works correctly (`?status=running`)
- [ ] Limit and offset pagination works
- [ ] VMs sorted by created_at (newest first)
- [ ] Empty list returns empty array (not null)
- [ ] Returns 200 always (even empty list)
- [ ] Unit tests for filtering and pagination
- [ ] Integration tests with multiple VMs

### Definition of Done
- Endpoint lists VMs correctly
- Filtering works as expected
- Pagination implemented correctly
- Tests cover various scenarios
- API documented with query parameters

### Complexity
Small

### Dependencies
TXKT-0016

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
