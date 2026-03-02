# Skill: write-docs

**Purpose:** Create or update documentation in `docs/`.

---

## Inputs

| Input | Description |
|---|---|
| `doc_name` | Filename for the doc (kebab-case, without `.md`) |
| `content` | Content to write or append |
| `mode` | `create` or `update` (default: `create`) |

---

## Steps

1. If `mode` is `create`: create `docs/{doc_name}.md` with provided content.
2. If `mode` is `update`: read existing file and merge new content appropriately.
3. Ensure Tilaxi branding footer is present.
4. Confirm file creation or update.

---

## Outputs

- New or updated file in `docs/`

---

*Tilaxi Platform — Aka Skill*
