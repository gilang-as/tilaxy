# Error Handling & Standardization

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement standardized error handling across all endpoints with consistent error response format and proper HTTP status codes.

### Technical Context
- Error response format: `{"error": {"code": "string", "message": "string", "details": object}}`
- Error codes: VM_NOT_FOUND, INSUFFICIENT_RESOURCES, INVALID_REQUEST, INTERNAL_ERROR, FIRECRACKER_ERROR, ALREADY_EXISTS, INVALID_STATE
- HTTP status mapping: 400 (invalid request), 404 (not found), 409 (conflict), 500 (internal), 503 (service unavailable), 507 (insufficient storage)
- Custom error types in `pkg/errors`
- Middleware for panic recovery and error response formatting

### Acceptance Criteria
- [ ] All endpoints return standardized error format
- [ ] Error codes defined as constants
- [ ] HTTP status codes correctly mapped to error types
- [ ] Recovery middleware catches panics and returns 500
- [ ] Error details include helpful information (no stack traces in production)
- [ ] Validation errors return 400 with field-level details
- [ ] Internal errors logged with full context
- [ ] Unit tests for error formatting
- [ ] Integration tests verify error responses

### Definition of Done
- Consistent error responses across all endpoints
- Error codes documented
- Tests verify error handling
- No unhandled panics reach clients
- Error messages are user-friendly

### Complexity
Medium

### Dependencies
TXKT-0006

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
