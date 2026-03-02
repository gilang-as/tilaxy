# Skill: Git Commit

## Purpose
Stage, commit, and push changes with a clear, concise commit message.

## When to Use
- After completing a task or feature
- When user requests to commit changes
- After implementing a ticket

## Steps

1. **Check Status**
   - Run `git status` to see what files have changed

2. **Stage Changes**
   - Run `git add .` to stage all changes
   - Or selectively stage specific files if needed

3. **Create Commit Message**
   - Write a clear, imperative commit message
   - Format: `<type>: <description>`
   - Types: feat, fix, refactor, docs, chore, test
   - Keep it under 72 characters
   - Example: `feat: implement graceful shutdown for workspace engine`
   - Example: `fix: handle database connection timeout`
   - Example: `refactor: simplify error handling logic`

4. **Commit**
   - Run `git commit -m "<message>"`

5. **Push**
   - Run `git push origin <branch>`
   - Default branch is usually `main` or `master`

## Notes
- Keep messages simple and clear
- Use imperative mood (e.g., "add" not "added")
- No co-authorship or metadata unless explicitly requested
- If commit fails, check for merge conflicts or authentication issues

---

*Tilaxi Platform — Skill Definition*
