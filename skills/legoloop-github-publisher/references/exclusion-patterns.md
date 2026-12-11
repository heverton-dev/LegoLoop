# Exclusion Patterns and Scaffold Taxonomy

Reference list of directories and files that belong strictly to the local development environment versus the clean GitHub application scaffold.

## 1. Always Exclude from GitHub (Keep Local Intact)

### AI Harnesses, Agents, and SDD Scaffolds

- `.agent/`, `.agents/`
- `.claude/`, `CLAUDE.local.md`
- `.cursor/`, `.cursorrules`, `.cursorignore`
- `.codex/`, `.windsurf/`, `.antigravity/`
- `.aider*`, `.opencode/`, `.gemini/`
- `docs/specs/`, `docs/planning/`, `docs/design/extra/`, `specs/`, `kanban/`, `prompts/`
- `urdume/`, `scaffold/`, `scratchpad/`, `notes/`, `*.prompt.md`

### Credentials and Local Config

- `.env`, `.env.local`, `.env.*.local`, `.env.production`, `.env.development`
- `*.pem`, `*.key`, `*.p12`, `*.pfx`, `*.jks`, `id_rsa`, `id_ed25519`
- `credentials.json`, `service-account*.json`, `secret*.yaml`, `secret*.json`
- `.npmrc` (if containing auth tokens), `.pypirc`

### Local Tests, Mocks, and Debug Artifacts

- `tmp/`, `temp/`, `.tmp/`, `sandbox/`, `playground/`
- `local_tests/`, `test_output/`, `coverage/`, `.pytest_cache/`, `.nyc_output/`
- `*.log`, `logs/`, `debug/`, `dumps/`, `*.dump`, `*.bak`, `*.old`
- `*.sqlite`, `*.sqlite3`, `*.db` (unless explicitly seeded fixture data)

### OS, IDE, and Dependency Caches

- `.DS_Store`, `Thumbs.db`, `desktop.ini`
- `.vscode/` (unless sharing team-approved `extensions.json`), `.idea/`, `*.swp`, `*.swo`
- `node_modules/`, `__pycache__/`, `.venv/`, `venv/`, `dist/`, `build/`, `target/`

## 2. Always Preserve in GitHub (Clean Application Scaffold)

- Application source code (`src/`, `cmd/`, `internal/`, `pkg/`, `app/`, `public/`, `assets/`)
- Dependency manifests and lockfiles (`go.mod`, `go.sum`, `package.json`, `package-lock.json`, `pnpm-lock.yaml`, `pyproject.toml`, `requirements.txt`)
- Container and deployment definitions (`Dockerfile`, `docker-compose.yml`, `.dockerignore`)
- Sanitized environment template (`.env.example`)
- Public documentation (`README.md`, `LICENSE`, `CHANGELOG.md`, `CONTRIBUTING.md`)
- Version control hygiene (`.gitignore`, `.gitattributes`, `.github/workflows/`)
