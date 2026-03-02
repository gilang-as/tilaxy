# Getting Started with Tilaxi

## Prerequisites

- macOS or Linux host
- QEMU (dev mode) or Firecracker (prod mode)
- Docker & Kubernetes
- Node.js (for OpenVSCode Server integration)
- Claude API key or Gemini API key

---

## 1. Clone the Repository

```bash
git clone https://github.com/tilaxi/tilaxi.git
cd tilaxi
```

---

## 2. Choose Your Mode

### Dev Mode (QEMU)

Suitable for local development and feature testing.

```bash
./scripts/start-dev.sh
```

### Prod Mode (Firecracker microVM)

Lightweight, production-grade isolated environments.

```bash
./scripts/start-prod.sh
```

---

## 3. Access OpenVSCode Server

Once the workspace VM is running, access the collaborative editor at:

```
http://localhost:3000
```

Multi-user sessions are managed per workspace. Each user receives an isolated environment.

---

## 4. Aka — AI Workflow

Aka runs automatically within the workspace. To trigger a task:

1. Drop a prompt in `tickets/` or interact through the Aka interface.
2. Aka creates a structured ticket, executes the task, and writes a report.
3. Monitor progress via ticket statuses: `Open → In Progress → Done`.

---

## 5. Directory Reference

| Path | Purpose |
|---|---|
| `tickets/` | Auto-generated and managed task tickets |
| `features/` | Feature specifications and design notes |
| `docs/` | Platform documentation |
| `.claude/skills/` | Aka autonomous skill scripts |

---

*For issues or feature requests, open a ticket via Aka or create one in `tickets/` manually following the ticket format.*
