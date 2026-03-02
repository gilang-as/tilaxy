# Basic Logging Implementation

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement structured logging system using `log/slog` (Go 1.21+) with configurable log levels and JSON output format.

### Technical Context
- Use standard library `log/slog` for structured logging
- Support both JSON and text format (JSON default)
- Log levels: DEBUG, INFO, WARN, ERROR
- Include context fields: timestamp, level, message, request_id, vm_id (when applicable)
- Integrate with HTTP middleware for request logging

### Acceptance Criteria
- [ ] Logger initialized from configuration (level, format)
- [ ] Structured logging with consistent field names
- [ ] HTTP middleware logs requests with method, path, status, duration, request_id
- [ ] VM operations log vm_id in context
- [ ] Error logs include stack trace or error details
- [ ] No plaintext passwords or sensitive data logged
- [ ] Log output is valid JSON when json format enabled

### Definition of Done
- Logger used consistently across codebase
- HTTP requests logged with all required fields
- Unit tests verify log output structure
- Log level changes without restart (via signal or config reload)
- Documentation includes logging guidelines

### Complexity
Small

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
