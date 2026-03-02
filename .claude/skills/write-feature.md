# Skill: write-feature

**Purpose:** Create or update a feature specification in `features/`.

---

## Inputs

| Input | Description |
|---|---|
| `feature_name` | Short name for the feature (kebab-case) |
| `description` | Full feature description |
| `ticket_ref` | (Optional) Related ticket ID (e.g., `TXKT-0002`) |

---

## Steps

1. Determine whether a feature file already exists for `feature_name`.
2. If new: create `features/{feature_name}.md` with standard format.
3. If existing: update relevant sections without overwriting unchanged content.
4. Include:
   - Feature title and overview
   - Goals and non-goals
   - Technical design summary
   - Related tickets (if provided)
   - Status: `Draft`, `Review`, or `Stable`
5. Confirm file creation or update.

---

## Feature File Format

```markdown
# Feature: {Title}
**Status:** Draft | Review | Stable
**Created:** YYYY-MM-DD
**Last Updated:** YYYY-MM-DD
**Related Tickets:** TXKT-XXXX

## Overview
{Description}

## Goals
- ...

## Non-Goals
- ...

## Technical Design
{Summary}

## Notes
{Optional}
```

---

## Outputs

- New or updated file in `features/`

---

*Tilaxi Platform — Aka Skill*
