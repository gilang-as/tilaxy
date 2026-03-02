# Delete VM Endpoint

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement `DELETE /api/v1/vms/{vm_id}` endpoint to remove VM metadata and clean up all associated resources.

### Technical Context
- Endpoint: `DELETE /api/v1/vms/{vm_id}`
- Only delete stopped VMs (stop first if running)
- Remove VM metadata from memory store
- Delete Firecracker config files
- Clean up socket paths
- Update resource allocation tracking
- Optionally delete VM disk images (controlled by flag)

### Acceptance Criteria
- [ ] `DELETE /api/v1/vms/{vm_id}` removes VM
- [ ] Stops VM if currently running (calls stop logic)
- [ ] Removes VM metadata from memory
- [ ] Deletes Firecracker config files
- [ ] Cleans up socket paths
- [ ] Updates resource allocation tracking
- [ ] Returns 204 on successful deletion
- [ ] Returns 404 if VM not found
- [ ] Optional query param `delete_disks=true` to remove disk images
- [ ] Handles partial cleanup failures gracefully
- [ ] Unit tests for delete logic
- [ ] Integration tests verify complete cleanup

### Definition of Done
- Endpoint deletes VMs completely
- All resources cleaned up
- Resource tracking updated correctly
- Handles running VMs (stops first)
- Tests verify no resource leaks
- API documented with disk deletion behavior

### Complexity
Medium

### Dependencies
TXKT-0014

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
