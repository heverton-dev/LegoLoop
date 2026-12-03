---
id: PLAN-2026-12-03_ROUTE_STUDIO_PIPE
status: DRAFT
date: 2026-12-03
schema_version: 2
upstream: [2026-12-03_SPEC_STUDIO_PIPE]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E03.1, AC-E03.2, AC-NF.1, AC-NF.2]
---

# 🗺️ PLAN: Studio Pipe — Reconstrução Híbrida Clean-Room MIT (Daemon Rust + App Go)

> **Status:** Em Planejamento  
> **Data:** 2026-12-03  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_PIPE.md](../intents/2026-12-03_INTENT_STUDIO_PIPE.md)  
> **Referência da Especificação:** [docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md](../specs/2026-12-03_SPEC_STUDIO_PIPE.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-03_ROUTE_STUDIO_PIPE.json](../routes/2026-12-03_ROUTE_STUDIO_PIPE.json)  
> **Template:** TEMPLATE_PLAN.md v2.2.0 (espelha TEMPLATE_ROUTE.json v2.2.0)  

---

## 1. Estratégia de Execução & Governança de Loteamento

* **Engine:** `orchestrix_hermetic` (execução isolada por Peça, sem context bloat)
* **Nível de Supervisão:** `epic`
* **Permissão de Subagentes:** `false` ou `ephemeral` (AGENTS.md, regra 4: agente de harness proibido; subagente efêmero só com as seis condições)
* **TDD Estrito:** `true` (Red ➔ Green ➔ Refactor obrigatório antes de qualquer código de produção)
* **Limite de Workers Paralelos:** `2`
* **Timeout Padrão por Peça:** `180s`
* **Política de Rollback:** global `abort_processo`; por nó `stash_changes`

---

## 2. Mapa Geral de Épicos & Rastreabilidade de Critérios

| Épico ID | Nome do Épico | Total Tickets | Critérios de Aceite Cobertos | Natureza Dominante |
|---|---|---|---|---|
| **E01** | Núcleo SQLite WAL e Daemon Rust (`daemon/`) | 3 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3` | `micro` |
| **E02** | Domínios Go VSA: Busca FTS5 e Retenção (`app/`) | 2 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4` | `micro` |
| **E03** | Interface Web AAA, Controle do Daemon e Servidor MCP (`app/`) | 2 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Quality Gates, Isolamento e Build Final | 1 | `AC-NF.1`, `AC-NF.2` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Núcleo SQLite WAL e Daemon Rust (`daemon/`)

#### Ticket `TICK-SP-01` — Bootstrap do workspace clean-room MIT em projetos/studio-apps/studio-pipe com LICENSE MIT, daemon Rust (Cargo.toml) e schema SQLite WAL 001_init.sql
* **Iniciativa:** `SP` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/LICENSE, projetos/studio-apps/studio-pipe/daemon/Cargo.toml, projetos/studio-apps/studio-pipe/daemon/src/db.rs, projetos/studio-apps/studio-pipe/daemon/src/pipeline.rs` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/LICENSE, projetos/studio-apps/studio-pipe/daemon/Cargo.toml, projetos/studio-apps/studio-pipe/daemon/src/db.rs, projetos/studio-apps/studio-pipe/daemon/src/pipeline.rs`
* **Verificação (argv, sem shell):** `cargo test --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/LICENSE') && file_exists('projetos/studio-apps/studio-pipe/daemon/Cargo.toml') && file_exists('projetos/studio-apps/studio-pipe/daemon/src/db.rs') && file_exists('projetos/studio-apps/studio-pipe/daemon/src/pipeline.rs')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-SP-02` — Implementar filtro deterministico de janelas sensiveis e captura nativa Windows (UIA/janela ativa/audio) no daemon Rust
* **Iniciativa:** `SP` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/daemon/src/privacy.rs, projetos/studio-apps/studio-pipe/daemon/src/capture.rs` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/daemon/src/privacy.rs, projetos/studio-apps/studio-pipe/daemon/src/capture.rs`
* **Verificação (argv, sem shell):** `cargo test --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/daemon/src/privacy.rs') && file_exists('projetos/studio-apps/studio-pipe/daemon/src/capture.rs')`
* **Spec Ref:** `AC-E01.2`

#### Ticket `TICK-SP-03` — Implementar servidor HTTP loopback 127.0.0.1 no daemon Rust com GET /health e POST /control
* **Iniciativa:** `SP` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/daemon/src/http_api.rs, projetos/studio-apps/studio-pipe/daemon/src/main.rs` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/daemon/src/http_api.rs, projetos/studio-apps/studio-pipe/daemon/src/main.rs`
* **Verificação (argv, sem shell):** `cargo test --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/daemon/src/http_api.rs') && file_exists('projetos/studio-apps/studio-pipe/daemon/src/main.rs')`
* **Spec Ref:** `AC-E01.3`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Domínios Go VSA: Busca FTS5 e Retenção (`app/`)

#### Ticket `TICK-SP-04` — Bootstrap do app Go 1.24+ VSA (go.mod com modernc.org/sqlite, platform/auth, platform/errs, platform/sqlitewal) e dominio busca FTS5 com TDD
* **Iniciativa:** `SP` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/app/go.mod, projetos/studio-apps/studio-pipe/app/internal/platform/auth/actor.go, projetos/studio-apps/studio-pipe/app/internal/platform/errs/errs.go, projetos/studio-apps/studio-pipe/app/internal/platform/sqlitewal/db.go, projetos/studio-apps/studio-pipe/app/internal/busca/model.go, projetos/studio-apps/studio-pipe/app/internal/busca/repository.go, projetos/studio-apps/studio-pipe/app/internal/busca/service.go, projetos/studio-apps/studio-pipe/app/internal/busca/handler.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `projetos/studio-apps/studio-pipe/app/internal/busca/service_test.go`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/app/go.mod, projetos/studio-apps/studio-pipe/app/internal/platform/auth/actor.go, projetos/studio-apps/studio-pipe/app/internal/platform/errs/errs.go, projetos/studio-apps/studio-pipe/app/internal/platform/sqlitewal/db.go, projetos/studio-apps/studio-pipe/app/internal/busca/model.go, projetos/studio-apps/studio-pipe/app/internal/busca/repository.go, projetos/studio-apps/studio-pipe/app/internal/busca/service.go, projetos/studio-apps/studio-pipe/app/internal/busca/handler.go, projetos/studio-apps/studio-pipe/app/internal/busca/service_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/app/go.mod') && file_exists('projetos/studio-apps/studio-pipe/app/internal/platform/auth/actor.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/platform/errs/errs.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/platform/sqlitewal/db.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/busca/model.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/busca/repository.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/busca/service.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/busca/handler.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/busca/service_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2`

#### Ticket `TICK-SP-05` — Implementar dominio retencao (expurgo por dias em db.sqlite e media/, trava de piso de 20 GB livres) e dominio daemon supervisor
* **Iniciativa:** `SP` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-04","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/app/internal/retencao/model.go, projetos/studio-apps/studio-pipe/app/internal/retencao/repository.go, projetos/studio-apps/studio-pipe/app/internal/retencao/service.go, projetos/studio-apps/studio-pipe/app/internal/retencao/handler.go, projetos/studio-apps/studio-pipe/app/internal/daemon/service.go, projetos/studio-apps/studio-pipe/app/internal/daemon/handler.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `projetos/studio-apps/studio-pipe/app/internal/retencao/service_test.go`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/app/internal/retencao/model.go, projetos/studio-apps/studio-pipe/app/internal/retencao/repository.go, projetos/studio-apps/studio-pipe/app/internal/retencao/service.go, projetos/studio-apps/studio-pipe/app/internal/retencao/handler.go, projetos/studio-apps/studio-pipe/app/internal/retencao/service_test.go, projetos/studio-apps/studio-pipe/app/internal/daemon/service.go, projetos/studio-apps/studio-pipe/app/internal/daemon/handler.go, projetos/studio-apps/studio-pipe/app/internal/daemon/service_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/app/internal/retencao/model.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/retencao/repository.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/retencao/service.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/retencao/handler.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/retencao/service_test.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/daemon/service.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/daemon/handler.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/daemon/service_test.go')`
* **Spec Ref:** `AC-E02.3, AC-E02.4`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Interface Web AAA, Controle do Daemon e Servidor MCP (`app/`)

#### Ticket `TICK-SP-06` — Implementar interface web acromatica AAA da spec v8 (tokens --kf-*, linha do tempo, busca FTS5, privacidade, retencao, workflows) e API REST loopback
* **Iniciativa:** `SP` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-05","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/app/internal/web/assets.go, projetos/studio-apps/studio-pipe/app/internal/web/static/index.html, projetos/studio-apps/studio-pipe/app/internal/web/static/app.css, projetos/studio-apps/studio-pipe/app/internal/web/static/app.js, projetos/studio-apps/studio-pipe/app/studio-app.json` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `projetos/studio-apps/studio-pipe/app/internal/web/handler_test.go`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/app/internal/web/assets.go, projetos/studio-apps/studio-pipe/app/internal/web/static/index.html, projetos/studio-apps/studio-pipe/app/internal/web/static/app.css, projetos/studio-apps/studio-pipe/app/internal/web/static/app.js, projetos/studio-apps/studio-pipe/app/internal/web/handler_test.go, projetos/studio-apps/studio-pipe/app/studio-app.json`
* **Verificação (argv, sem shell):** `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/app/internal/web/assets.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/web/static/index.html') && file_exists('projetos/studio-apps/studio-pipe/app/internal/web/static/app.css') && file_exists('projetos/studio-apps/studio-pipe/app/internal/web/static/app.js') && file_exists('projetos/studio-apps/studio-pipe/app/internal/web/handler_test.go') && file_exists('projetos/studio-apps/studio-pipe/app/studio-app.json')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-SP-07` — Implementar servidor MCP STDIO JSON-RPC 2.0 proprio (studio-pipe mcp) e entrypoint cmd/studio-pipe
* **Iniciativa:** `SP` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-06","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/app/internal/mcp/server.go, projetos/studio-apps/studio-pipe/app/cmd/studio-pipe/main.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `projetos/studio-apps/studio-pipe/app/internal/mcp/server_test.go`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/app/internal/mcp/server.go, projetos/studio-apps/studio-pipe/app/internal/mcp/server_test.go, projetos/studio-apps/studio-pipe/app/cmd/studio-pipe/main.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/app/internal/mcp/server.go') && file_exists('projetos/studio-apps/studio-pipe/app/internal/mcp/server_test.go') && file_exists('projetos/studio-apps/studio-pipe/app/cmd/studio-pipe/main.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Quality Gates, Isolamento e Build Final

#### Ticket `TICK-SP-08` — Implementar Quality Gate nativo Go (arch_test.go, gate_test.go com -tags=gate), compilar binarios finais e validar smoke real + registro MCP lazy
* **Iniciativa:** `SP` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SP-03","TICK-SP-07","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `projetos/studio-apps/studio-pipe/app/arch_test.go, projetos/studio-apps/studio-pipe/app/gate_test.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `projetos/studio-apps/studio-pipe/app/arch_test.go`
* **Outputs:** Artifacts `projetos/studio-apps/studio-pipe/app/arch_test.go, projetos/studio-apps/studio-pipe/app/gate_test.go`
* **Verificação (argv, sem shell):** `go test -tags=gate ./...` · `cargo test --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Gate (DSL):** `exit_code == 0 && file_exists('projetos/studio-apps/studio-pipe/app/arch_test.go') && file_exists('projetos/studio-apps/studio-pipe/app/gate_test.go')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

## 4. Homologação Final & Fechamento da Demanda (`SG-FINAL`)

Ao concluir todos os épicos, executar nesta ordem (cada comando é um argv, sem shell):
1. Suíte de regressão global: `go test ./...`
2. Estática e formatação: `go vet ./...` e `gofmt -l .` (saída vazia). `golangci-lint run ./...` apenas se instalado e configurado.
3. Recompilação obrigatória do binário: `go build -o bin/legoloop.exe ./cmd/legoloop`
4. Emissão do relatório formal em `docs/reports/`
5. Registro de histórico da sessão via `faz-session --id <ID> --format all`

* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`

---

🛑 **STOP-GATE 03 DE AUDITORIA HUMANA:**  
*Plano de execução fatiado com 8 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
