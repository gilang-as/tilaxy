# Skill: create-ticket

**Purpose:** Generate a structured ticket in `tickets/` from a natural language prompt.

---

## Inputs

| Input | Description |
|---|---|
| `prompt` | Natural language description of the task |
| `assigned` | `AI` or `User` (default: `AI`) |
| `type` | Ticket type (default: `ticket`) |

---

## Steps

1. Parse the prompt to extract title, description, and any relevant notes.
2. Determine the next available ticket filename (e.g., `TXKT-0001-title.md`).
3. Set metadata:
   - `Status: Open`
   - `Created: <today's date>`
   - `Last Updated: <today's date>`
4. Write the ticket file to `tickets/` using the standard ticket format.
5. Confirm ticket creation and return the ticket filename.

---

## Outputs

- New file in `tickets/` following the naming convention `TXKT-NNNN-short-title.md`
- Ticket `Status` set to `Open`

---

## Ticket Naming Convention

```
TXKT-{4-digit-number}-{kebab-case-title}.md
```

Example: `TXKT-0001-initialize-workspace.md`

---

*Tilaxi Platform — Aka Skill*
