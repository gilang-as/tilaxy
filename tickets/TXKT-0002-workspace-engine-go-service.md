# Workspace Engine — Go Service Skeleton
**Type:** ticket
**Status:** In Progress
**Assigned:** AI
**Created:** 2026-03-02
**Last Updated:** 2026-03-02

## Description

Buat Go project service bernama **workspace-engine** untuk Tilaxi Platform.

Service ini bertanggung jawab mengelola workspace VM (QEMU / Firecracker): start, stop, restart workspace, serta mengekspos API untuk AI, dashboard, dan CLI.

### Project: `workspace-engine`

#### 1. Project Structure (Clean Architecture)

```
workspace-engine/
├── cmd/api/main.go                   ← entry point Fiber server
├── handler/http.go                   ← HTTP handler + interface
├── usecase/usecase.go                ← business logic interface + impl
├── repository/postgres.go            ← DB layer interface + impl (SQLx + Squirrel)
├── internal/
│   ├── config/                       ← load env / config
│   ├── i18n/                         ← multi-language messages
│   └── log/                          ← structured logging
├── mock/mock_workspace.go            ← mock repository (FnGetWorkspace)
├── pkg/errors/                       ← structured API errors
├── go.mod / go.sum
└── README.md
```

#### 2. API Design

- `POST /workspace/start`
- `POST /workspace/stop`
- `GET /workspace/status`

Response format:
```json
{
  "code": "WORKSPACE_NOT_FOUND",
  "message": {
    "en": "Workspace not found",
    "id": "Workspace tidak ditemukan"
  },
  "verbose": "internal debug details if verbose enabled",
  "details": {}
}
```

- `Accept-Language` header untuk i18n
- Error codes wajib di semua response

#### 3. Logging & Observability

- Structured logs: timestamp, level, error code, trace ID
- Level: DEBUG, INFO, WARN, ERROR, FATAL
- Verbose / non-verbose mode
- Optional OpenTelemetry integration (exporter only)

#### 4. Database

- PostgreSQL / SQLite support
- SQLx + Squirrel query builder
- Repository interface for mocking
- Unit tests tanpa real DB (mock struct `FnGetWorkspace()`)

#### 5. Testing

- Interface-based design: handler, usecase, repository
- Mock repository di `mock/mock_workspace.go`
- Unit test skeleton untuk handler, usecase, repository

#### 6. Fiber Middleware

- Recovery
- Request logging
- i18n header handling
- Validation middleware

#### 7. Error Handling

- Structured error dengan code
- Multi-language message
- Verbose for debugging
- HTTP status mapping

### Deliverables

- [ ] Go project skeleton (semua folder & file di atas)
- [ ] Placeholder Fiber server & routes
- [ ] Placeholder DB repository + mock
- [ ] i18n setup dengan contoh messages
- [ ] Structured API error example
- [ ] README.md dengan overview & instruksi
- [ ] Unit test skeleton

### Instructions for AI

- Generate skeleton only; implement methods dengan `// TODO:` comments
- Structured API error dengan codes wajib di semua response
- Sertakan komentar where to extend / implement business logic
- Placeholder untuk Fiber server, SQLx/Squirrel queries, dan i18n messages

## Notes

- Service ini adalah core engine Tilaxi untuk VM lifecycle management
- Digunakan oleh AI (Aka), dashboard, dan CLI
- Harus support concurrent workspace operations

## Report

- Date:
- Actions Performed:
- Test Results:
- Notes:
