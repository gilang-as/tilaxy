# workspace-engine

**workspace-engine** is the core VM lifecycle management service for the Tilaxi Platform.

It manages workspace VMs (QEMU / Firecracker): start, stop, restart, and status — exposing a clean HTTP API consumed by Aka (AI), the Tilaxi dashboard, and the CLI.

---

## Architecture

Clean Architecture layers:

```
cmd/api/main.go          ← Entry point — wires everything together
handler/http.go          ← HTTP layer (Fiber)
usecase/usecase.go       ← Business logic
repository/postgres.go   ← Data access (SQLx + Squirrel)
internal/config/         ← Configuration loading
internal/i18n/           ← Multi-language message catalog
internal/log/            ← Structured logging (zap)
mock/mock_workspace.go   ← Hand-rolled mocks for testing
pkg/errors/              ← Structured API error types
```

---

## API

| Method | Path               | Description            |
|--------|--------------------|------------------------|
| POST   | `/workspace/start` | Start a workspace VM   |
| POST   | `/workspace/stop`  | Stop a workspace VM    |
| GET    | `/workspace/status`| Get workspace status   |

### Request / Response

**POST /workspace/start**

```json
// Request
{ "workspace_id": "ws-abc123" }

// Response
{
  "code": "WORKSPACE_STARTED",
  "message": { "en": "Workspace started successfully", "id": "Workspace berhasil dijalankan" },
  "details": { "workspace_id": "ws-abc123", "state": "running" }
}
```

**Error Response**

```json
{
  "code": "WORKSPACE_NOT_FOUND",
  "message": { "en": "Workspace not found", "id": "Workspace tidak ditemukan" },
  "verbose": "internal debug details if verbose enabled",
  "details": {}
}
```

Set `Accept-Language: id` to receive Indonesian messages.

---

## Configuration

Copy `.env.example` to `.env` and fill in the values:

```bash
cp .env.example .env
```

| Variable      | Default | Description                     |
|---------------|---------|---------------------------------|
| `PORT`        | `8080`  | HTTP listen port                |
| `DATABASE_DSN`| —       | PostgreSQL or SQLite DSN        |
| `LOG_LEVEL`   | `info`  | `debug` / `info` / `warn` / `error` |
| `VERBOSE`     | `false` | Enable verbose error output     |

---

## Running

```bash
# Install dependencies
go mod tidy

# Run the server
go run ./cmd/api

# Or build
go build -o workspace-engine ./cmd/api
./workspace-engine
```

---

## Testing

```bash
go test ./... -v
```

Unit tests use hand-rolled mocks in `mock/` — no real DB required.

---

## Extending

- **New API endpoint:** Add handler in `handler/http.go`, method in `usecase/usecase.go`, and DB query in `repository/postgres.go`.
- **New VM driver (QEMU/Firecracker):** Add driver interface under `internal/driver/` and inject via `usecase`.
- **OpenTelemetry:** Add OTLP exporter setup in `cmd/api/main.go` using the `go.opentelemetry.io/otel` SDK.
- **New language:** Add translations to `internal/i18n/i18n.go` catalog.

---

*Tilaxi Platform — workspace-engine Service*
