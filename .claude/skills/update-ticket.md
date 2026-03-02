# Skill: update-ticket

**Purpose:** Update an existing ticket's status, notes, or report section.

---

## Inputs

| Input | Description |
|---|---|
| `ticket_file` | Path to the ticket file to update |
| `status` | New status: `Open`, `In Progress`, or `Done` |
| `notes` | (Optional) Additional notes to append |
| `report` | (Optional) Report fields: date, actions, test results, notes |

---

## Steps

1. Read the target ticket file from `tickets/`.
2. Update `Status` field to the new value.
3. Update `Last Updated` to today's date.
4. If `notes` provided, append to the `## Notes` section.
5. If `report` provided, populate the `## Report` section:
   - `Date:` — today's date
   - `Actions Performed:` — summary of actions taken
   - `Test Results:` — pass/fail summary
   - `Notes:` — any additional observations
6. Write changes back to the ticket file.

---

## Outputs

- Updated ticket file with new status, notes, and/or report
- `Last Updated` reflects today's date

---

*Tilaxi Platform — Aka Skill*
