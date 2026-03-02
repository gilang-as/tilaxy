# Tilaxi Platform

> AI-driven multi-user development platform for isolated, lightweight, and collaborative workspaces.

---

## Overview

Tilaxi provides fully isolated, per-user or per-team development environments managed autonomously by **Aka** — the platform's embedded AI developer and manager.

| Layer | Technology |
|---|---|
| Workspace VM (Dev) | QEMU |
| Workspace VM (Prod) | Firecracker microVM |
| Services | Docker / Kubernetes |
| Code Collaboration | OpenVSCode Server |
| AI Workflow Engine | Claude / Gemini (Aka) |

---

## Repository Structure

```
tilaxi/
├── tickets/          # Aka-managed task tickets
├── features/         # Feature definitions and specs
├── docs/             # Platform documentation
└── .claude/
    └── skills/       # Aka skill scripts for autonomous task execution
```

---

## Aka — Autonomous AI Developer & Manager

Aka handles the full development lifecycle autonomously:

1. **Ticket Generation** — creates structured tickets from prompts in `tickets/`
2. **Task Execution** — runs tasks using `.claude/skills/`
3. **Ticket Tracking** — updates status, adds notes, and writes reports
4. **Documentation** — maintains `features/` and `docs/` with consistent format
5. **Multi-user Tracking** — manages parallel workloads across users and teams

---

## Workflow

```
Prompt → Ticket Created → Aka Executes → Report Written → Ticket Closed
```

---

## Getting Started

See [docs/getting-started.md](docs/getting-started.md) for full setup instructions.

---

*Tilaxi Platform — Accelerating development through autonomous AI.*
