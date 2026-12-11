# Stack-Aware .gitignore Templates

Combine the Universal AI/SDD block with the matching stack block below.

## Universal AI, SDD, Credentials, and OS Block (Always Include)

```gitignore
# --- AI Harnesses, Agents & Local Scaffolds ---
.agent/
.agents/
.claude/
.cursor/
.codex/
.windsurf/
.antigravity/
.opencode/
.gemini/
.aider*
CLAUDE.local.md
docs/specs/
docs/planning/
kanban/
prompts/
scratchpad/
*.prompt.md

# --- Credentials & Environment ---
.env
.env.*
!.env.example
*.pem
*.key
*.p12
*.pfx
credentials.json
service-account*.json
secret*.yaml
secret*.json

# --- Local Temp, Logs & Debug ---
tmp/
temp/
.tmp/
sandbox/
playground/
local_tests/
logs/
*.log
*.bak
*.old
*.dump

# --- OS & Editor ---
.DS_Store
Thumbs.db
desktop.ini
.vscode/
.idea/
*.swp
*.swo
```

## Go (Backend / Single-Binary / PWA Server)

```gitignore
# --- Go ---
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
bin/
dist/
coverage.txt
vendor/
```

## Node.js / TypeScript / React / Vite

```gitignore
# --- Node / Frontend ---
node_modules/
dist/
build/
.next/
.nuxt/
.vite/
.cache/
coverage/
.nyc_output/
*.tsbuildinfo
npm-debug.log*
yarn-debug.log*
pnpm-debug.log*
```

## Python

```gitignore
# --- Python ---
__pycache__/
*.py[cod]
*$py.class
.venv/
venv/
env/
.pytest_cache/
.mypy_cache/
.ruff_cache/
htmlcov/
.coverage
dist/
build/
*.egg-info/
```

## Static HTML / CSS / JS / PWA

```gitignore
# --- Static Web ---
.parcel-cache/
.sass-cache/
*.map
```
