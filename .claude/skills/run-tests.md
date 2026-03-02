# Skill: run-tests

**Purpose:** Execute automated tests for a given component or feature and record results.

---

## Inputs

| Input | Description |
|---|---|
| `scope` | Component, feature, or `all` |
| `ticket_ref` | Ticket to update with results |
| `test_command` | Shell command to run tests |

---

## Steps

1. Run the specified `test_command` in the workspace VM.
2. Capture stdout/stderr output.
3. Parse results: count passed, failed, and skipped tests.
4. Write a test summary report.
5. Update the referenced ticket's `## Report` section with:
   - `Test Results:` — pass/fail/skip counts and any failure details
6. If all tests pass: proceed to close ticket.
7. If failures exist: set ticket `Status` to `In Progress` and add failure notes.

---

## Outputs

- Test summary written to the referenced ticket's `## Report`
- Ticket status updated accordingly

---

*Tilaxi Platform — Aka Skill*
