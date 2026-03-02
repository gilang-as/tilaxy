# Skill: execute-ticket

**Purpose:** Execute the task described in a ticket and update the ticket status, notes, and report automatically throughout the lifecycle — from `In Progress` to `Done`.

---

## Inputs

| Input | Description |
|---|---|
| `ticket_file` | Path to the ticket to execute (e.g., `tickets/TXKT-0002-*.md`) |
| `context` | (Optional) Additional context or constraints for execution |

---

## Steps

1. Read the target ticket file.
2. Confirm `Status` is `Open` (if `In Progress` or `Done`, skip or ask for confirmation).
3. **Set status to `In Progress`:**
   - Update `Status: In Progress`
   - Update `Last Updated` to today's date
   - Write changes to ticket file
4. **Parse and execute the task:**
   - Read `## Description` to understand what needs to be done
   - Select and apply the appropriate sub-skills as needed:
     - Code changes → edit relevant files
     - Feature spec needed → use `write-feature` skill
     - Documentation needed → use `write-docs` skill
     - Tests needed → use `run-tests` skill
     - Code review needed → use `code-review` skill
5. **Run tests** if applicable to validate the implementation.
6. **Populate `## Report`** in the ticket:
   - `Date:` — today's date
   - `Actions Performed:` — summarize all changes made (files created/edited, commands run, etc.)
   - `Test Results:` — pass/fail/skip counts, or `N/A` if no tests apply
   - `Notes:` — any caveats, follow-up items, or related tickets to create
7. **Set status to `Done`:**
   - Update `Status: Done`
   - Update `Last Updated` to today's date
   - Write final changes to ticket file
8. Update the **ticket counter** in `CLAUDE.md` if a new ticket was created during execution.

---

## Error Handling

- If the task **cannot be completed** (missing dependency, blocked by another ticket):
  - Keep `Status: In Progress`
  - Add a note in `## Notes` explaining the blocker
  - Do NOT mark as `Done`
- If tests **fail**:
  - Keep `Status: In Progress`
  - Record failure details in `## Report → Test Results`
  - Add remediation steps in `## Notes`

---

## Outputs

- Ticket updated with `Status: Done` (or `In Progress` if blocked)
- `## Report` fully populated
- All implementation changes applied (code, docs, feature specs, etc.)
- `Last Updated` reflects today's date

---

## Example Flow

```
Read TXKT-0003 (Status: Open)
  └─► Set Status: In Progress
        └─► Execute task from ## Description
              └─► Write feature spec (write-feature skill)
              └─► Run tests (run-tests skill)
                    └─► All tests pass
                          └─► Populate ## Report
                                └─► Set Status: Done
```

---

*Tilaxi Platform — Aka Skill*
