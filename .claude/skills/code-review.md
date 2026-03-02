# Skill: code-review

**Purpose:** Review code changes and write a review report into the relevant ticket.

---

## Inputs

| Input | Description |
|---|---|
| `target` | File path, directory, or diff to review |
| `ticket_ref` | Ticket to update with review findings |
| `criteria` | (Optional) Specific review criteria or checklist |

---

## Steps

1. Read the target code or diff.
2. Evaluate against criteria (or defaults: correctness, style, performance, security).
3. Generate review findings:
   - **Approved** — no issues found
   - **Changes Requested** — specific issues listed
   - **Comments** — non-blocking observations
4. Write findings to the referenced ticket's `## Notes` and `## Report` sections.
5. Update ticket status accordingly.

---

## Outputs

- Review findings written to ticket
- Ticket status updated

---

*Tilaxi Platform — Aka Skill*
