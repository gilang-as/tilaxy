# Tilaxi Platform Architecture

## System Overview

```
┌─────────────────────────────────────────────────────┐
│                    Tilaxi Platform                  │
│                                                     │
│  ┌──────────────┐       ┌──────────────────────┐   │
│  │  User / Team │       │        Aka (AI)       │   │
│  └──────┬───────┘       │  Claude / Gemini      │   │
│         │               └──────────┬───────────┘   │
│         ▼                          ▼               │
│  ┌──────────────────────────────────────────────┐  │
│  │            Workspace VM                      │  │
│  │  ┌─────────────┐    ┌──────────────────────┐ │  │
│  │  │  QEMU (dev) │    │ Firecracker (prod)   │ │  │
│  │  └─────────────┘    └──────────────────────┘ │  │
│  └──────────────────────────────────────────────┘  │
│         │                          │               │
│         ▼                          ▼               │
│  ┌──────────────┐        ┌─────────────────────┐   │
│  │  OpenVSCode  │        │  Docker/Kubernetes  │   │
│  │  Server      │        │  Services           │   │
│  └──────────────┘        │  - API              │   │
│                           │  - Database         │   │
│                           │  - Collaboration    │   │
│                           └─────────────────────┘   │
└─────────────────────────────────────────────────────┘
```

---

## Components

### 1. Workspace VM

Each user or team operates in a fully isolated virtual machine.

| Mode | Engine | Use Case |
|---|---|---|
| Dev | QEMU | Local feature development, testing |
| Prod | Firecracker microVM | Lightweight, production workloads |

**Isolation guarantees:**
- Network namespaces per workspace
- Filesystem isolation
- Independent process trees

---

### 2. Services Layer (Docker / Kubernetes)

Containerized services shared or per-workspace:

- **API Service** — REST/gRPC backend for workspace operations
- **Database** — Persistent storage (PostgreSQL / Redis)
- **Collaboration Service** — Presence, cursors, shared state

---

### 3. Collaboration — OpenVSCode Server

Each workspace exposes an OpenVSCode Server instance for multi-user editing:

- Real-time collaborative editing
- Extension support
- Terminal access within VM

---

### 4. AI Workflow — Aka

Aka orchestrates the full development lifecycle:

```
Prompt
  └─► Ticket Creation (tickets/)
        └─► Skill Execution (.claude/skills/)
              └─► Test Execution
                    └─► Report Generation
                          └─► Ticket Closed (Done)
```

Aka can manage multiple concurrent tickets across users.

---

## Data Flow

```
User Prompt
  → Aka parses intent
  → Creates ticket in tickets/
  → Selects skill from .claude/skills/
  → Executes task (code/test/docs)
  → Writes report in ticket
  → Updates ticket status to Done
```

---

*Tilaxi Platform — Architecture Document*
