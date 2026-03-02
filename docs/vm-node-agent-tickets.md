# VM Node Agent — Technical Tickets

---

## PHASE 1 — MINIMAL WORKING VERSION

### TXKT-0005: Initialize vm-node-agent Go Project Structure

**Type:** Task  
**Complexity:** S  
**Dependencies:** None

#### Description
Create the foundational Go project structure for vm-node-agent service following Go best practices and aligning with workspace-engine architecture patterns.

#### Technical Context
- Language: Go 1.21+
- Project location: `/vm-node-agent`
- Follow similar structure to workspace-engine
- Include standard Go tooling (go.mod, Dockerfile, Makefile)
- Setup directory structure: cmd/, internal/, pkg/, handler/, usecase/, repository/

#### Acceptance Criteria
- [ ] `go.mod` initialized with module name `github.com/tilaxi/vm-node-agent`
- [ ] Standard directory structure created (cmd/api/main.go, internal/, pkg/, handler/, usecase/)
- [ ] Dockerfile with multi-stage build
- [ ] Makefile with common commands (build, test, run, docker-build)
- [ ] README.md with project description and development setup
- [ ] .gitignore for Go projects
- [ ] Basic main.go with placeholder app initialization

#### Definition of Done
- Project compiles successfully with `go build`
- Docker image builds successfully
- README contains clear setup instructions
- Code committed to repository

---

### TXKT-0006: HTTP Server Setup with Routing

**Type:** Task  
**Complexity:** S  
**Dependencies:** TXKT-0005

#### Description
Implement HTTP server foundation using standard library or lightweight router (chi/gorilla/mux) with middleware support for logging, recovery, and request ID tracking.

#### Technical Context
- Use `net/http` with `chi` router (lightweight, idiomatic)
- Server should bind to configurable host:port (default: 0.0.0.0:8081)
- Support graceful shutdown on SIGTERM/SIGINT
- Include middleware chain: RequestID → Logger → Recovery → CORS (internal only)
- Route structure: `/api/v1/*` for versioned API

#### Acceptance Criteria
- [ ] HTTP server starts and listens on configured port
- [ ] Routes are organized under `/api/v1/` prefix
- [ ] Middleware chain properly applies to all routes
- [ ] Graceful shutdown works (waits max 30s for in-flight requests)
- [ ] Server startup/shutdown logs are clear
- [ ] Health endpoint placeholder registered

#### Definition of Done
- Server starts without errors
- `curl http://localhost:8081/api/v1/health` returns 200
- Graceful shutdown tested manually (kill signal)
- Unit tests for server initialization
- Code follows workspace-engine patterns

---

### TXKT-0007: Health Endpoint Implementation

**Type:** Task  
**Complexity:** S  
**Dependencies:** TXKT-0006

#### Description
Implement `/api/v1/health` endpoint that reports service health status including Firecracker availability check.

#### Technical Context
- Endpoint: `GET /api/v1/health`
- Response format: JSON with status, timestamp, firecracker_available
- Check if Firecracker binary exists and is executable
- No external dependencies required for basic health check
- Should respond within 100ms

#### Acceptance Criteria
- [ ] `GET /api/v1/health` returns 200 with JSON response
- [ ] Response includes: `{"status": "healthy", "timestamp": "ISO8601", "firecracker_available": bool}`
- [ ] Returns 503 if Firecracker binary not found
- [ ] Response time < 100ms
- [ ] Handler has unit tests with 90%+ coverage

#### Definition of Done
- Health endpoint returns correct status codes
- Firecracker binary detection works
- Unit tests pass
- Integration test added
- API documented in README

---

### TXKT-0008: Configuration Management System

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0005

#### Description
Implement configuration management using environment variables with validation and sensible defaults for the vm-node-agent service.

#### Technical Context
- Use environment variables for all configuration
- Support `.env` file for local development
- Configuration struct with validation
- Required configs: HTTP_PORT, FIRECRACKER_BINARY_PATH, LOG_LEVEL, MAX_VMS_PER_NODE
- Optional configs: FIRECRACKER_SOCKET_DIR, WORKSPACE_ENGINE_URL
- Fail fast on missing required configs

#### Acceptance Criteria
- [ ] Configuration loaded from environment variables
- [ ] Default values set for optional configs
- [ ] Validation fails startup if required configs missing
- [ ] `.env.example` file with all available configurations
- [ ] Config struct includes: Server (host, port), Firecracker (binary path, socket dir, max VMs), Logging (level, format)
- [ ] Error messages clearly indicate missing/invalid configs
- [ ] Configuration logged at startup (excluding sensitive values)

#### Definition of Done
- Configuration system works with both env vars and .env file
- Validation prevents startup with invalid config
- Unit tests for config loading and validation
- Documentation in README with all config options
- `.env.example` committed

---

### TXKT-0009: Basic Logging Implementation

**Type:** Task  
**Complexity:** S  
**Dependencies:** TXKT-0008

#### Description
Implement structured logging system using `log/slog` (Go 1.21+) with configurable log levels and JSON output format.

#### Technical Context
- Use standard library `log/slog` for structured logging
- Support both JSON and text format (JSON default)
- Log levels: DEBUG, INFO, WARN, ERROR
- Include context fields: timestamp, level, message, request_id, vm_id (when applicable)
- Integrate with HTTP middleware for request logging

#### Acceptance Criteria
- [ ] Logger initialized from configuration (level, format)
- [ ] Structured logging with consistent field names
- [ ] HTTP middleware logs requests with method, path, status, duration, request_id
- [ ] VM operations log vm_id in context
- [ ] Error logs include stack trace or error details
- [ ] No plaintext passwords or sensitive data logged
- [ ] Log output is valid JSON when json format enabled

#### Definition of Done
- Logger used consistently across codebase
- HTTP requests logged with all required fields
- Unit tests verify log output structure
- Log level changes without restart (via signal or config reload)
- Documentation includes logging guidelines

---

### TXKT-0010: Firecracker Process Manager Core

**Type:** Task  
**Complexity:** L  
**Dependencies:** TXKT-0008

#### Description
Implement core process manager for spawning, tracking, and managing Firecracker microVM processes with proper lifecycle management.

#### Technical Context
- Manage Firecracker processes via `os/exec`
- Each VM gets unique socket path and PID tracking
- Support configuration: --api-sock, --config-file
- Track process state: Starting, Running, Stopping, Stopped, Failed
- Store process metadata: PID, socket path, VM ID, start time
- Clean up resources (sockets, PID files) on process termination
- Handle process crashes and zombie processes

#### Acceptance Criteria
- [ ] Can spawn Firecracker process with correct arguments
- [ ] Process manager tracks all active Firecracker processes
- [ ] Each VM has unique socket path: `/run/firecracker/{vm_id}.sock`
- [ ] PID tracking for all spawned processes
- [ ] Process state machine implemented and enforced
- [ ] Proper cleanup on process exit (normal or crash)
- [ ] Zombie process prevention
- [ ] Process output captured to logs (STDOUT/STDERR)
- [ ] Can send signals (SIGTERM) to Firecracker processes
- [ ] Unit tests with mock processes
- [ ] Integration tests with real Firecracker binary

#### Definition of Done
- Can spawn and track Firecracker processes
- State transitions work correctly
- Resource cleanup verified
- No resource leaks (sockets, file descriptors)
- Tests cover normal and error scenarios
- Documentation on process lifecycle

---

### TXKT-0011: Resource Validation (CPU/Memory)

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0008

#### Description
Implement resource validation logic to ensure VM creation requests don't exceed node capacity or configured limits.

#### Technical Context
- Validate CPU: vCPUs must be >= 1, <= node total CPUs, <= max per VM config
- Validate Memory: RAM must be >= 128MB, <= node total RAM - reserved - allocated
- Track allocated resources across all VMs on the node
- Consider reserved resources for host system (configurable, default 20%)
- Validation happens before VM creation
- Return clear error messages for resource constraint violations

#### Acceptance Criteria
- [ ] CPU validation enforces min (1) and max constraints
- [ ] Memory validation enforces min (128MB) and max constraints
- [ ] Node capacity calculated: total - reserved - currently allocated
- [ ] Resource tracking updated on VM create/delete
- [ ] Clear error messages for each validation failure type
- [ ] Configuration for reserved resources and per-VM limits
- [ ] Unit tests for all validation scenarios
- [ ] Integration tests verify actual resource enforcement

#### Definition of Done
- Resource validation blocks invalid VM creation requests
- Allocated resources tracked accurately
- Error messages clearly indicate constraint violations
- Tests cover edge cases (exact capacity, over capacity)
- Documentation on resource limits and calculation

---

### TXKT-0012: Create VM Endpoint

**Type:** Task  
**Complexity:** L  
**Dependencies:** TXKT-0010, TXKT-0011

#### Description
Implement `POST /api/v1/vms` endpoint to create and configure a new Firecracker microVM with specified resources and kernel/rootfs.

#### Technical Context
- Endpoint: `POST /api/v1/vms`
- Request body: `{"vm_id": "string", "vcpu_count": int, "mem_size_mb": int, "kernel_image_path": "string", "rootfs_path": "string", "boot_args": "string"}`
- Response: `{"vm_id": "string", "status": "created", "socket_path": "string"}`
- Workflow: Validate request → Check resources → Generate Firecracker config → Spawn process → Return success
- Firecracker config includes: boot-source, drives, machine-config, network-interfaces (if needed)
- Store VM metadata in memory (map or struct)

#### Acceptance Criteria
- [ ] `POST /api/v1/vms` creates new VM with valid request
- [ ] Request validation for all required fields
- [ ] Resource validation using TXKT-0011 logic
- [ ] Generates valid Firecracker config JSON
- [ ] Spawns Firecracker process successfully
- [ ] Returns 201 with VM details on success
- [ ] Returns 400 for invalid requests
- [ ] Returns 409 if VM ID already exists
- [ ] Returns 507 for insufficient resources
- [ ] VM metadata stored and retrievable
- [ ] Unit tests for handler logic
- [ ] Integration tests with Firecracker

#### Definition of Done
- Endpoint creates functional VMs
- Error handling covers all failure scenarios
- VM metadata persisted correctly
- Tests verify success and failure paths
- API documented with example requests/responses

---

### TXKT-0013: Start VM Endpoint

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0012

#### Description
Implement `POST /api/v1/vms/{vm_id}/start` endpoint to start a created Firecracker VM by sending the start command via API socket.

#### Technical Context
- Endpoint: `POST /api/v1/vms/{vm_id}/start`
- Communicates with Firecracker via Unix socket API
- Send PUT request to `/actions` with action type "InstanceStart"
- Wait for successful response or timeout (10s)
- Update VM state from Created → Starting → Running
- Handle errors: VM not found, already running, start failure

#### Acceptance Criteria
- [ ] `POST /api/v1/vms/{vm_id}/start` starts specified VM
- [ ] Communicates with Firecracker socket API correctly
- [ ] VM state updated to Running on success
- [ ] Returns 200 with updated status on success
- [ ] Returns 404 if VM not found
- [ ] Returns 409 if VM already running
- [ ] Returns 500 on Firecracker API errors
- [ ] Timeout handling (10s) with clear error
- [ ] Unit tests with mocked socket communication
- [ ] Integration tests with real Firecracker

#### Definition of Done
- Endpoint successfully starts VMs
- State transitions validated
- Error scenarios handled correctly
- Socket communication reliable
- Tests cover all scenarios
- API documented

---

### TXKT-0014: Stop VM Endpoint

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0013

#### Description
Implement `POST /api/v1/vms/{vm_id}/stop` endpoint to gracefully stop a running Firecracker VM with timeout and force-stop fallback.

#### Technical Context
- Endpoint: `POST /api/v1/vms/{vm_id}/stop`
- First attempt: Send ACPI shutdown via Firecracker API
- Wait for graceful shutdown (timeout: 30s)
- Fallback: Send SIGTERM to Firecracker process
- Last resort: Send SIGKILL after additional 10s
- Update VM state to Stopping → Stopped
- Clean up resources (socket, PID file)

#### Acceptance Criteria
- [ ] `POST /api/v1/vms/{vm_id}/stop` stops specified VM
- [ ] Graceful shutdown attempted first
- [ ] Timeout triggers force stop (SIGTERM)
- [ ] SIGKILL used as last resort
- [ ] VM state updated to Stopped
- [ ] Resources cleaned up (socket, PID file)
- [ ] Returns 200 on success
- [ ] Returns 404 if VM not found
- [ ] Returns 409 if VM already stopped
- [ ] Handles VMs that are already dead
- [ ] Unit tests for each stop method
- [ ] Integration tests verify cleanup

#### Definition of Done
- Endpoint stops VMs reliably
- Graceful shutdown works when possible
- Force stop works when graceful fails
- Resource cleanup verified
- Tests cover all stop scenarios
- API documented with timeout behavior

---

### TXKT-0015: Delete VM Endpoint

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0014

#### Description
Implement `DELETE /api/v1/vms/{vm_id}` endpoint to remove VM metadata and clean up all associated resources.

#### Technical Context
- Endpoint: `DELETE /api/v1/vms/{vm_id}`
- Only delete stopped VMs (stop first if running)
- Remove VM metadata from memory store
- Delete Firecracker config files
- Clean up socket paths
- Update resource allocation tracking
- Optionally delete VM disk images (controlled by flag)

#### Acceptance Criteria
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

#### Definition of Done
- Endpoint deletes VMs completely
- All resources cleaned up
- Resource tracking updated correctly
- Handles running VMs (stops first)
- Tests verify no resource leaks
- API documented with disk deletion behavior

---

### TXKT-0016: Get VM Status Endpoint

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0012

#### Description
Implement `GET /api/v1/vms/{vm_id}/status` endpoint to retrieve current status and metadata of a specific VM.

#### Technical Context
- Endpoint: `GET /api/v1/vms/{vm_id}/status`
- Response includes: vm_id, status, vcpu_count, mem_size_mb, uptime, socket_path, pid, created_at
- Status derivation: Check process state, verify PID exists, validate socket exists
- Real-time status check against process (not just cached state)
- Include resource usage if available (optional Phase 2 enhancement)

#### Acceptance Criteria
- [ ] `GET /api/v1/vms/{vm_id}/status` returns VM status
- [ ] Response includes all required fields
- [ ] Status reflects actual process state (checks PID)
- [ ] Returns 200 with VM details on success
- [ ] Returns 404 if VM not found
- [ ] Uptime calculated correctly for running VMs
- [ ] Socket path validation matches actual filesystem
- [ ] Unit tests for status calculation
- [ ] Integration tests with running VMs

#### Definition of Done
- Endpoint returns accurate VM status
- Status reflects real process state
- All metadata fields populated correctly
- Tests verify status accuracy
- API documented with response schema

---

### TXKT-0017: List VMs Endpoint

**Type:** Task  
**Complexity:** S  
**Dependencies:** TXKT-0016

#### Description
Implement `GET /api/v1/vms` endpoint to list all VMs managed by this node agent with filtering and pagination support.

#### Technical Context
- Endpoint: `GET /api/v1/vms`
- Query params: `status` (filter), `limit` (default 50), `offset` (default 0)
- Response: `{"vms": [array of VM summaries], "total": int, "limit": int, "offset": int}`
- VM summary: vm_id, status, vcpu_count, mem_size_mb, created_at
- Sorted by created_at descending

#### Acceptance Criteria
- [ ] `GET /api/v1/vms` returns list of all VMs
- [ ] Response includes pagination metadata
- [ ] Status filter works correctly (`?status=running`)
- [ ] Limit and offset pagination works
- [ ] VMs sorted by created_at (newest first)
- [ ] Empty list returns empty array (not null)
- [ ] Returns 200 always (even empty list)
- [ ] Unit tests for filtering and pagination
- [ ] Integration tests with multiple VMs

#### Definition of Done
- Endpoint lists VMs correctly
- Filtering works as expected
- Pagination implemented correctly
- Tests cover various scenarios
- API documented with query parameters

---

### TXKT-0018: Error Handling & Standardization

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0006

#### Description
Implement standardized error handling across all endpoints with consistent error response format and proper HTTP status codes.

#### Technical Context
- Error response format: `{"error": {"code": "string", "message": "string", "details": object}}`
- Error codes: VM_NOT_FOUND, INSUFFICIENT_RESOURCES, INVALID_REQUEST, INTERNAL_ERROR, FIRECRACKER_ERROR, ALREADY_EXISTS, INVALID_STATE
- HTTP status mapping: 400 (invalid request), 404 (not found), 409 (conflict), 500 (internal), 503 (service unavailable), 507 (insufficient storage)
- Custom error types in `pkg/errors`
- Middleware for panic recovery and error response formatting

#### Acceptance Criteria
- [ ] All endpoints return standardized error format
- [ ] Error codes defined as constants
- [ ] HTTP status codes correctly mapped to error types
- [ ] Recovery middleware catches panics and returns 500
- [ ] Error details include helpful information (no stack traces in production)
- [ ] Validation errors return 400 with field-level details
- [ ] Internal errors logged with full context
- [ ] Unit tests for error formatting
- [ ] Integration tests verify error responses

#### Definition of Done
- Consistent error responses across all endpoints
- Error codes documented
- Tests verify error handling
- No unhandled panics reach clients
- Error messages are user-friendly

---

### TXKT-0019: Integration Tests Suite

**Type:** Task  
**Complexity:** L  
**Dependencies:** TXKT-0017

#### Description
Implement comprehensive integration test suite that tests the complete VM lifecycle using real Firecracker binaries or mocks.

#### Technical Context
- Test framework: Go testing + testify
- Test environment: Docker container with Firecracker or mock mode
- Tests cover: Create → Start → Get Status → Stop → Delete lifecycle
- Tests for concurrent VM operations
- Tests for resource limits and validation
- Tests for error scenarios and edge cases
- CI/CD integration ready

#### Acceptance Criteria
- [ ] Integration tests for complete VM lifecycle
- [ ] Tests run in Docker environment or with mocks
- [ ] Concurrent operation tests (create multiple VMs)
- [ ] Resource limit enforcement tests
- [ ] Error scenario coverage (invalid configs, out of resources)
- [ ] Test cleanup (no leftover VMs or resources)
- [ ] Tests pass consistently (no flakiness)
- [ ] CI/CD pipeline integration documentation
- [ ] Test coverage > 70% overall

#### Definition of Done
- Integration tests pass reliably
- All major workflows covered
- Tests run in CI/CD (or mock mode)
- Coverage reports generated
- Documentation on running tests locally

---

### TXKT-0020: API Documentation & README

**Type:** Task  
**Complexity:** M  
**Dependencies:** TXKT-0019

#### Description
Create comprehensive API documentation and update README with setup instructions, API reference, architecture overview, and operational guidelines.

#### Technical Context
- Document all endpoints with request/response examples
- Include error response examples
- Architecture diagram showing vm-node-agent in system context
- Configuration reference with all environment variables
- Development setup guide
- Deployment guide
- Troubleshooting section

#### Acceptance Criteria
- [ ] README includes project overview and architecture
- [ ] All API endpoints documented with examples
- [ ] Configuration reference complete
- [ ] Development setup instructions (local + Docker)
- [ ] Example requests using curl for all endpoints
- [ ] Error response examples for each endpoint
- [ ] Firecracker setup requirements documented
- [ ] Troubleshooting guide with common issues
- [ ] OpenAPI/Swagger spec generated (optional but nice)

#### Definition of Done
- Documentation complete and accurate
- Developer can setup project from README alone
- All API endpoints have usage examples
- Configuration reference matches actual code
- Documentation committed to repository

---

## PHASE 2 — SCALE ARCHITECTURE (100+ NODES)

### TXKT-0021: Node Registration System

**Type:** Feature  
**Complexity:** L  
**Dependencies:** Phase 1 completion

#### Description
Implement automatic node registration system where vm-node-agents register themselves with the workspace-engine control plane on startup and periodically re-register.

#### Technical Context
- Node agent calls control plane API: `POST /api/v1/nodes/register`
- Registration payload: node_id, hostname, ip_address, total_cpu, total_memory, zone, version
- Control plane persists node metadata in database
- Registration includes capability advertisement (supported features)
- Re-registration every N minutes to handle control plane restarts
- mTLS for authentication

#### Acceptance Criteria
- [ ] Node agent registers on startup
- [ ] Registration includes all node metadata and capabilities
- [ ] Control plane accepts and persists node registration
- [ ] Re-registration mechanism prevents stale nodes
- [ ] Failed registration retried with exponential backoff
- [ ] Node update endpoint for metadata changes
- [ ] Deregistration on graceful shutdown
- [ ] Control plane API for listing registered nodes

#### Definition of Done
- Nodes automatically register with control plane
- Control plane maintains accurate node inventory
- Re-registration prevents stale entries
- Tests verify registration flow
- Documentation on registration protocol

---

### TXKT-0022: Node Heartbeat System

**Type:** Feature  
**Complexity:** M  
**Dependencies:** TXKT-0021

#### Description
Implement heartbeat mechanism where each node agent sends periodic health updates to control plane, enabling dead node detection and automated failover.

#### Technical Context
- Heartbeat interval: configurable, default 30s
- Endpoint: `POST /api/v1/nodes/{node_id}/heartbeat`
- Payload: current_vm_count, available_cpu, available_memory, status
- Control plane marks nodes unhealthy if no heartbeat for 3 intervals
- Unhealthy nodes excluded from scheduling decisions
- Auto-recovery: node becomes healthy when heartbeats resume

#### Acceptance Criteria
- [ ] Node agent sends heartbeat every interval
- [ ] Heartbeat includes current resource state
- [ ] Control plane detects missing heartbeats
- [ ] Nodes marked unhealthy after threshold
- [ ] Unhealthy nodes excluded from VM scheduling
- [ ] Automatic recovery when heartbeats resume
- [ ] Configurable heartbeat interval and timeout
- [ ] Control plane API to view node health status

#### Definition of Done
- Heartbeat system reliably detects dead nodes
- Control plane excludes unhealthy nodes
- Auto-recovery works correctly
- Tests simulate heartbeat failures
- Monitoring dashboard shows node health

---

### TXKT-0023: Resource Reporting System

**Type:** Feature  
**Complexity:** M  
**Dependencies:** TXKT-0022

#### Description
Implement detailed resource reporting from node agents to control plane, including real-time CPU usage, memory usage, disk usage, and VM-level metrics.

#### Technical Context
- Collect metrics: CPU utilization (%), memory usage (MB), disk I/O, network I/O
- Per-VM metrics: CPU%, Memory, uptime, network bytes
- Report frequency: every 60s or with heartbeat
- Metrics aggregation in control plane for scheduling decisions
- Storage considerations: time-series database or aggregates only
- Use cgroups or /proc for resource collection

#### Acceptance Criteria
- [ ] Node-level resource metrics collected accurately
- [ ] Per-VM resource metrics collected
- [ ] Metrics reported to control plane periodically
- [ ] Control plane stores or aggregates metrics
- [ ] Metrics influence scheduling decisions (prefer less loaded nodes)
- [ ] Metrics exposed via control plane API
- [ ] Historical metrics retained for N days (configurable)
- [ ] Metrics collection has minimal overhead (< 1% CPU)

#### Definition of Done
- Accurate resource metrics collected and reported
- Control plane receives and uses metrics
- Scheduling considers node load
- Tests verify metric accuracy
- Metrics visible in monitoring system

---

### TXKT-0024: Scheduler Logic Improvement

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0023

#### Description
Enhance control plane scheduler to make intelligent VM placement decisions based on node resources, load, affinity rules, and failure domains.

#### Technical Context
- Scheduling strategies: BestFit (maximize utilization), BestSpread (even distribution), BinPacking
- Consider: available resources, current load, node health, affinity/anti-affinity
- Anti-affinity: avoid placing same user's VMs on same node
- Zone awareness: distribute across availability zones
- Scoring system: each node scored based on multiple factors
- Fallback to random selection if no nodes score well

#### Acceptance Criteria
- [ ] Multiple scheduling strategies implemented and configurable
- [ ] Scheduler considers resource availability
- [ ] Scheduler considers current node load
- [ ] Scheduler respects affinity/anti-affinity rules
- [ ] Zone-aware scheduling for high availability
- [ ] Failed scheduling returns clear error with reason
- [ ] Scheduler performance: < 100ms for decision
- [ ] Scheduler decisions logged for debugging

#### Definition of Done
- Scheduler makes intelligent placement decisions
- Multiple strategies available and tested
- Affinity rules work correctly
- Tests verify scheduler behavior
- Documentation explains scheduling algorithms

---

### TXKT-0025: mTLS Internal Communication

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0021

#### Description
Implement mutual TLS authentication for all communication between control plane and node agents, ensuring secure and authenticated internal network traffic.

#### Technical Context
- Certificate authority (CA) for internal certificates
- Each node agent gets unique certificate on registration
- Certificate rotation mechanism (renew before expiry)
- Control plane validates node certificates
- Node agents validate control plane certificate
- Certificate pinning or CA trust
- Graceful certificate rotation without downtime

#### Acceptance Criteria
- [ ] Internal CA setup and operational
- [ ] Node agents receive certificates on registration
- [ ] All HTTP communication uses TLS
- [ ] Mutual authentication enforced (client + server certs)
- [ ] Certificate rotation implemented
- [ ] Expired certificate handling (block or renew)
- [ ] Certificate revocation support
- [ ] Configuration for CA, cert paths, rotation interval

#### Definition of Done
- All internal traffic encrypted with mTLS
- Certificates rotated automatically
- Unauthorized nodes cannot communicate
- Tests verify authentication enforcement
- Documentation on certificate management

---

### TXKT-0026: Rate Limiting Per Node

**Type:** Feature  
**Complexity:** M  
**Dependencies:** TXKT-0021

#### Description
Implement rate limiting on both control plane and node agents to prevent API abuse, resource exhaustion, and cascading failures during high load.

#### Technical Context
- Control plane rate limits: per-node API calls, per-user VM creation
- Node agent rate limits: VM operations per minute, API requests per second
- Use token bucket or sliding window algorithm
- Rate limit headers in responses (X-RateLimit-Limit, X-RateLimit-Remaining)
- 429 Too Many Requests when limit exceeded
- Configurable limits per endpoint and per client

#### Acceptance Criteria
- [ ] Control plane enforces rate limits per node
- [ ] Node agent enforces rate limits per API endpoint
- [ ] Rate limit exceeded returns 429 with retry-after header
- [ ] Rate limits configurable via environment or config file
- [ ] Different limits for different operations (create vs read)
- [ ] Rate limit status exposed in metrics
- [ ] Clients receive clear error messages
- [ ] Rate limits do not affect legitimate traffic

#### Definition of Done
- Rate limiting active on all critical endpoints
- Abuse scenarios blocked effectively
- Legitimate traffic not impacted
- Tests verify rate limit enforcement
- Documentation explains rate limits

---

### TXKT-0027: Workspace Lifecycle Tracking

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0024

#### Description
Implement comprehensive workspace lifecycle tracking from creation through running, idle, stopped, and deletion states with automatic actions based on lifecycle events.

#### Technical Context
- Lifecycle states: Creating, Starting, Running, Idle, Stopping, Stopped, Deleting, Deleted, Failed
- State transitions tracked in control plane database
- Idle detection: VM running but no activity for N minutes
- Auto-stop idle VMs after threshold
- Auto-delete stopped VMs after retention period
- Lifecycle webhooks for external integrations
- Audit log of all state transitions

#### Acceptance Criteria
- [ ] All workspace lifecycle states defined and tracked
- [ ] State transition rules enforced
- [ ] Idle detection based on configurable criteria
- [ ] Auto-stop idle workspaces (configurable threshold)
- [ ] Auto-delete stopped workspaces (configurable retention)
- [ ] Lifecycle events published for integrations
- [ ] Audit log of all lifecycle changes with timestamp and actor
- [ ] API to query workspace lifecycle history

#### Definition of Done
- Lifecycle states accurately tracked
- Automatic actions work reliably
- State transitions logged and queryable
- Tests verify lifecycle flows
- Documentation explains lifecycle management

---

### TXKT-0028: Observability Stack (Metrics + Tracing)

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0023

#### Description
Implement comprehensive observability infrastructure with metrics (Prometheus), distributed tracing (Jaeger/Tempo), and structured logging aggregation.

#### Technical Context
- Metrics: Prometheus client libraries, expose /metrics endpoint
- Key metrics: VM count, resource utilization, API latency, error rates, queue depth
- Distributed tracing: OpenTelemetry SDK, trace VM creation end-to-end
- Log aggregation: structured logs to stdout, collected by Fluentd/Loki
- Dashboards: Grafana dashboards for key metrics
- Alerting rules: node down, high resource usage, error rate spikes

#### Acceptance Criteria
- [ ] Prometheus metrics exposed on all services
- [ ] Key operational metrics instrumented
- [ ] Distributed tracing captures request flows
- [ ] Trace context propagated across services
- [ ] Structured logs aggregated centrally
- [ ] Grafana dashboards for system overview and drill-down
- [ ] Alert rules defined for critical conditions
- [ ] Observability documentation and runbooks

#### Definition of Done
- Full observability stack operational
- Metrics, traces, and logs correlated
- Dashboards provide actionable insights
- Alerts fire correctly for issues
- Documentation for observability tools

---

### TXKT-0029: Failure Handling & Auto-Recovery

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0022, TXKT-0027

#### Description
Implement automated failure detection and recovery mechanisms for node failures, VM crashes, network partitions, and control plane failures.

#### Technical Context
- Failure scenarios: node crash, VM crash, network partition, control plane unavailable
- Node failure: detect via heartbeat, mark workspaces as failed, optionally reschedule
- VM crash: detect via process monitoring, update status, notify control plane
- Network partition: node operates autonomously, syncs when reconnected
- Control plane failure: node agents queue operations, retry when available
- Transient vs permanent failure classification

#### Acceptance Criteria
- [ ] Node failures detected within 2 minutes
- [ ] VM crashes detected immediately
- [ ] Failed workspaces marked in control plane
- [ ] Optional auto-restart for crashed VMs
- [ ] Network partition handling: autonomous operation + eventual sync
- [ ] Control plane failure: agents queue operations locally
- [ ] Retry logic with exponential backoff
- [ ] Failure events logged and alerted

#### Definition of Done
- Failure scenarios detected and handled
- Auto-recovery works for transient failures
- State remains consistent after recovery
- Tests simulate various failure modes
- Runbooks for manual intervention

---

### TXKT-0030: Horizontal Scaling Strategy

**Type:** Feature  
**Complexity:** L  
**Dependencies:** TXKT-0024

#### Description
Design and implement horizontal scaling strategy for control plane components to support 100+ nodes and 1000+ concurrent VMs.

#### Technical Context
- Stateless control plane API servers (multiple replicas)
- Database connection pooling and read replicas
- Distributed caching (Redis) for frequently accessed data
- Async job processing for long-running operations (create VM)
- Message queue (RabbitMQ/NATS) for node communication
- Load balancer for API traffic distribution
- Database sharding or partitioning strategy for scale

#### Acceptance Criteria
- [ ] Control plane API can scale horizontally (3+ replicas)
- [ ] Database connection pooling configured
- [ ] Read replicas for read-heavy operations
- [ ] Caching layer reduces database load
- [ ] Async job queue for VM operations
- [ ] Load balancer distributes traffic evenly
- [ ] No single point of failure in architecture
- [ ] Performance testing validates 100+ node support

#### Definition of Done
- Control plane supports horizontal scaling
- Load testing proves 100+ node capacity
- No bottlenecks identified
- High availability configuration documented
- Deployment guide for scaled setup

---

### TXKT-0031: Image/Template Caching System

**Type:** Feature  
**Complexity:** L  
**Dependencies:** Phase 1 completion

#### Description
Implement image and template caching system on node agents to reduce VM creation time by pre-downloading and caching frequently used kernel and rootfs images.

#### Technical Context
- Cache kernel images and rootfs on each node
- Download images from object storage (S3-compatible)
- LRU eviction when cache full
- Cache warming: pre-download popular images
- Integrity verification (checksums) before use
- Image pull optimization: parallel downloads, resume support
- Cache hit/miss metrics for monitoring

#### Acceptance Criteria
- [ ] Node agents cache images locally
- [ ] Images downloaded from object storage on demand
- [ ] LRU eviction maintains cache size limit
- [ ] Cache warming pre-downloads popular images
- [ ] Checksum verification ensures integrity
- [ ] Cache hits significantly reduce VM creation time
- [ ] Cache metrics exposed (hit rate, size, evictions)
- [ ] Configurable cache size and retention policy

#### Definition of Done
- Image caching operational on all nodes
- Cache hit rate > 80% for common images
- VM creation time reduced by > 50%
- Tests verify cache behavior
- Documentation on cache configuration

---

### TXKT-0032: Multi-Region Design Consideration

**Type:** Architecture  
**Complexity:** L  
**Dependencies:** TXKT-0024, TXKT-0030

#### Description
Design multi-region architecture to support global deployment with region-aware scheduling, cross-region failover, and data sovereignty compliance.

#### Technical Context
- Regional control planes: each region has independent control plane
- Global control plane: optional layer for cross-region visibility
- Region-aware scheduling: users specify region preference
- Cross-region networking: VPN or private links between regions
- Data sovereignty: ensure data stays in specified region
- Disaster recovery: cross-region backup and failover
- Latency optimization: route to nearest region

#### Acceptance Criteria
- [ ] Architecture document for multi-region deployment
- [ ] Regional control plane deployment strategy
- [ ] Region-aware scheduling logic designed
- [ ] Cross-region networking architecture
- [ ] Data sovereignty compliance approach
- [ ] Disaster recovery plan
- [ ] Cost analysis for multi-region deployment
- [ ] Migration path from single to multi-region

#### Definition of Done
- Multi-region architecture documented
- Proof of concept for key components
- Cost and complexity analysis complete
- Decision document for when to implement
- Roadmap for multi-region rollout

---

*Tilaxi Platform — VM Node Agent Technical Tickets*
