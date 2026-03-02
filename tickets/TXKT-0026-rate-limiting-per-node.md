# Rate Limiting Per Node

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement rate limiting on both control plane and node agents to prevent API abuse, resource exhaustion, and cascading failures during high load.

### Technical Context
- Control plane rate limits: per-node API calls, per-user VM creation
- Node agent rate limits: VM operations per minute, API requests per second
- Use token bucket or sliding window algorithm
- Rate limit headers in responses (X-RateLimit-Limit, X-RateLimit-Remaining)
- 429 Too Many Requests when limit exceeded
- Configurable limits per endpoint and per client

### Acceptance Criteria
- [ ] Control plane enforces rate limits per node
- [ ] Node agent enforces rate limits per API endpoint
- [ ] Rate limit exceeded returns 429 with retry-after header
- [ ] Rate limits configurable via environment or config file
- [ ] Different limits for different operations (create vs read)
- [ ] Rate limit status exposed in metrics
- [ ] Clients receive clear error messages
- [ ] Rate limits do not affect legitimate traffic

### Definition of Done
- Rate limiting active on all critical endpoints
- Abuse scenarios blocked effectively
- Legitimate traffic not impacted
- Tests verify rate limit enforcement
- Documentation explains rate limits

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
