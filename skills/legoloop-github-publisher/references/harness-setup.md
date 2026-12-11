# Multi-Harness Installation Guide

The `legoloop-github-publisher` package is 100% portable across AI harnesses because it relies only on standard Markdown (`SKILL.md` + `references/`) and Python 3.9+ stdlib (`scripts/clean_publish_gate.py`).

## Directory Structure

```text
legoloop-github-publisher/
|-- SKILL.md
|-- scripts/
|   `-- clean_publish_gate.py
`-- references/
    |-- exclusion-patterns.md
    |-- gitignore-templates.md
    `-- harness-setup.md
```

## Where to Unzip by Harness

- **Google Antigravity:** Copy the `legoloop-github-publisher/` folder into `.agent/skills/` (project-level) or `~/.gemini/antigravity/skills/` (global).
- **Claude Code:** Copy into `.claude/skills/legoloop-github-publisher/` (project-level) or `~/.claude/skills/legoloop-github-publisher/` (global).
- **Cursor:** Copy into `.cursor/skills/legoloop-github-publisher/` or reference `SKILL.md` from `.cursor/rules/`.
- **Codex CLI:** Copy into `.codex/skills/legoloop-github-publisher/` or `~/.codex/skills/legoloop-github-publisher/`.
- **OpenCode / Generic Agentic Harnesses:** Copy into `.agents/skills/legoloop-github-publisher/` and point the harness skill loader to `SKILL.md`.
- **Gemini Web:** Already installed and active as a user skill in your account.

## Standalone CLI Usage (Zero Tokens)

You can also invoke the deterministic gate directly from any terminal (PowerShell, WSL2, Bash, Termius) without calling an LLM:

```bash
python legoloop-github-publisher/scripts/clean_publish_gate.py audit --repo-dir .
python legoloop-github-publisher/scripts/clean_publish_gate.py gen-env-example --env-file .env --output .env.example
python legoloop-github-publisher/scripts/clean_publish_gate.py clean-room --repo-dir .
python legoloop-github-publisher/scripts/clean_publish_gate.py verify-hash --repo-dir . --expected-hash <sha256>
```
