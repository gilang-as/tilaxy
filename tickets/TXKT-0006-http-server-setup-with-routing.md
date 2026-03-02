# HTTP Server Setup with Routing

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement HTTP server foundation using standard library or lightweight router (chi/gorilla/mux) with middleware support for logging, recovery, and request ID tracking.

### Technical Context
- Use `net/http` with `chi` router (lightweight, idiomatic)
- Server should bind to configurable host:port (default: 0.0.0.0:8081)
- Support graceful shutdown on SIGTERM/SIGINT
- Include middleware chain: RequestID → Logger → Recovery → CORS (internal only)
- Route structure: `/api/v1/*` for versioned API

### Acceptance Criteria
- [ ] HTTP server starts and listens on configured port
- [ ] Routes are organized under `/api/v1/` prefix
- [ ] Middleware chain properly applies to all routes
- [ ] Graceful shutdown works (waits max 30s for in-flight requests)
- [ ] Server startup/shutdown logs are clear
- [ ] Health endpoint placeholder registered

### Definition of Done
- Server starts without errors
- `curl http://localhost:8081/api/v1/health` returns 200
- Graceful shutdown tested manually (kill signal)
- Unit tests for server initialization
- Code follows workspace-engine patterns

### Complexity
Small

### Dependencies
TXKT-0005

## Notes

## Report
- Date:
- Actions Performed:
- Test Results:
- Notes:

---

*Tilaxi Platform — Task Ticket*
