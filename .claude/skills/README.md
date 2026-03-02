# Aka Skills

Skills are autonomous task execution scripts used by Aka to perform development, testing, documentation, and reporting tasks on the Tilaxi Platform.

---

## Skills Index

| Skill | File | Description |
|---|---|---|
| create-ticket | `create-ticket.md` | Generate a structured ticket from a prompt |
| execute-ticket | `execute-ticket.md` | Execute task in a ticket and update status + report automatically |
| update-ticket | `update-ticket.md` | Update ticket status, notes, or report |
| write-feature | `write-feature.md` | Create or update a feature spec in `features/` |
| write-docs | `write-docs.md` | Create or update documentation in `docs/` |
| run-tests | `run-tests.md` | Execute tests and record results |
| code-review | `code-review.md` | Review code and write a review report |
| generate-report | `generate-report.md` | Generate a progress or summary report |

---

## Skill Format

Each skill file describes:
1. **Purpose** — what the skill does
2. **Inputs** — required context or parameters
3. **Steps** — ordered execution steps
4. **Outputs** — what is produced (files, updates, reports)

---

## Adding a New Skill

1. Create a new `.md` file in `.claude/skills/`
2. Follow the skill format above
3. Register it in this README index
4. Aka will automatically discover and use it

---

*Skills are maintained by Aka and the Tilaxi development team.*
