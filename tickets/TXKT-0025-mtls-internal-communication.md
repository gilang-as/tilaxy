# mTLS Internal Communication

**Type:** ticket  
**Status:** Open  
**Assigned:** AI  
**Created:** 2026-03-03  
**Last Updated:** 2026-03-03

## Description

Implement mutual TLS authentication for all communication between control plane and node agents, ensuring secure and authenticated internal network traffic.

### Technical Context
- Certificate authority (CA) for internal certificates
- Each node agent gets unique certificate on registration
- Certificate rotation mechanism (renew before expiry)
- Control plane validates node certificates
- Node agents validate control plane certificate
- Certificate pinning or CA trust
- Graceful certificate rotation without downtime

### Acceptance Criteria
- [ ] Internal CA setup and operational
- [ ] Node agents receive certificates on registration
- [ ] All HTTP communication uses TLS
- [ ] Mutual authentication enforced (client + server certs)
- [ ] Certificate rotation implemented
- [ ] Expired certificate handling (block or renew)
- [ ] Certificate revocation support
- [ ] Configuration for CA, cert paths, rotation interval

### Definition of Done
- All internal traffic encrypted with mTLS
- Certificates rotated automatically
- Unauthorized nodes cannot communicate
- Tests verify authentication enforcement
- Documentation on certificate management

### Complexity
Large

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
