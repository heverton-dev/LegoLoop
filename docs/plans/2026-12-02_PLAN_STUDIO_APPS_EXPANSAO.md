---
id: PLAN-2026-12-02_ROUTE_STUDIO_APPS_EXPANSAO
status: DRAFT
date: 2026-12-02
schema_version: 2
upstream: [2026-12-02_SPEC_STUDIO_APPS_EXPANSAO]
covers: [AC-E00.1, AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E01.6, AC-E01.7, AC-E01.8, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E02.6, AC-E02.7, AC-E02.8, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E03.5, AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5, AC-E04.6, AC-E04.7, AC-E04.8, AC-E04.9, AC-E04.10, AC-E04.11, AC-E04.12, AC-E04.13, AC-E04.14, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E05.6, AC-E05.7, AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-E06.5, AC-E06.6, AC-E06.7, AC-E06.8, AC-E06.9, AC-E06.10, AC-E06.11, AC-E06.12, AC-E06.13, AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4, AC-NF.5]
---

# 🗺️ PLAN: 2026-12-02_SPEC_STUDIO_APPS_EXPANSAO

> **Status:** Em Planejamento  
> **Data:** 2026-12-02  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_STUDIO_APPS_EXPANSAO.md](../intents/2026-12-02_INTENT_STUDIO_APPS_EXPANSAO.md)  
> **Referência da Especificação:** [docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md](../specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-02_ROUTE_STUDIO_APPS_EXPANSAO.json](../routes/2026-12-02_ROUTE_STUDIO_APPS_EXPANSAO.json)  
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
| **E01** | Épico E01 | 6 | `AC-E00.1`, `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.8`, `AC-E01.4`, `AC-E01.5`, `AC-E01.6`, `AC-E01.7` | `micro` |
| **E04** | Épico E04 | 6 | `AC-E04.13`, `AC-E04.1`, `AC-E04.2`, `AC-E04.3`, `AC-E04.4`, `AC-E04.5`, `AC-E04.6`, `AC-E04.7`, `AC-E04.8`, `AC-E04.9`, `AC-E04.12`, `AC-E04.10`, `AC-E04.14` | `micro` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.2`, `AC-E05.6`, `AC-NF.5`, `AC-E05.3`, `AC-E05.4` | `micro` |
| **E02** | Épico E02 | 3 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.5`, `AC-E02.6`, `AC-E02.7`, `AC-E02.4`, `AC-E05.5`, `AC-E02.8`, `AC-E05.7` | `micro` |
| **E03** | Épico E03 | 2 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E03.4`, `AC-E03.5` | `micro` |
| **E06** | Épico E06 | 9 | `AC-E06.8`, `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4`, `AC-E06.5`, `AC-E06.6`, `AC-E06.7`, `AC-NF.3`, `AC-E06.9`, `AC-E06.10`, `AC-E06.11`, `AC-E06.12`, `AC-E06.13`, `AC-NF.1`, `AC-NF.2`, `AC-NF.4`, `AC-E04.11` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SX-00` — Sanear a suite global: termo proibido no SKILL do architect, excecao justificada do teste de caminhos e schemas de anticorpos e triagem
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-studio-architect/SKILL.md, docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json, processos/legoloop-studio-apps/anticorpos.json, processos/legoloop-studio-deploy/triagem.json` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/caminhos/caminhos_test.go`
* **Outputs:** Artifacts `skills/legoloop-studio-architect/SKILL.md, internal/caminhos/caminhos_test.go, docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json, processos/legoloop-studio-apps/anticorpos.json, processos/legoloop-studio-deploy/triagem.json`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/assets/ ./internal/caminhos/ ./internal/processo/ ./tools/release/`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-studio-architect/SKILL.md') && file_exists('internal/caminhos/caminhos_test.go') && file_exists('docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json') && file_exists('processos/legoloop-studio-apps/anticorpos.json') && file_exists('processos/legoloop-studio-deploy/triagem.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-SX-01` — Registrar a spec v8 como referencia (copia com SHA-256 em REFERENCIAS.json, spec antiga intacta) e acrescentar as Leis 10 a 14 de design
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-00"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md, docs/references/ref-legoloop-studio-apps/REFERENCIAS.json` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/referencias_test.go`
* **Outputs:** Artifacts `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md, docs/references/ref-legoloop-studio-apps/REFERENCIAS.json, internal/studioarchitect/referencias_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md') && file_exists('docs/references/ref-legoloop-studio-apps/REFERENCIAS.json') && file_exists('internal/studioarchitect/referencias_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

#### Ticket `TICK-SX-02` — Gate do architect: check go-versao (1.24+) e checks web de cabecalho sem badge, rodape sem botao, barra inferior com SVG e palavra, scrollbar, border-left e aria-live
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/gate.go, internal/studioarchitect/gate_web.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/gate_web_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/gate.go, internal/studioarchitect/gate_web.go, internal/studioarchitect/gate_web_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/gate.go') && file_exists('internal/studioarchitect/gate_web.go') && file_exists('internal/studioarchitect/gate_web_test.go')`
* **Spec Ref:** `AC-E01.3, AC-E01.8`

#### Ticket `TICK-SX-03` — Gate do architect: checks rotas-manifesto, saude-pronto e pdf-cinza-estatico, fechando 23 checks
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/gate_app.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/gate_app_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/gate_app.go, internal/studioarchitect/gate_app_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/gate_app.go') && file_exists('internal/studioarchitect/gate_app_test.go')`
* **Spec Ref:** `AC-E01.4`

#### Ticket `TICK-SX-04` — Templates gate_test.go e MAPA_MODULOS.md na fundacao, com hash em fundacao.json, e carga lazy TIER-DB e EDGE-OFFLINE na SKILL
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/fundar.go, internal/studioarchitect/templates/gate_test.go.tmpl, internal/studioarchitect/templates/MAPA_MODULOS.md.tmpl, skills/legoloop-studio-architect/SKILL.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E01.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/fundar_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/fundar.go, internal/studioarchitect/fundar_test.go, internal/studioarchitect/templates/gate_test.go.tmpl, internal/studioarchitect/templates/MAPA_MODULOS.md.tmpl, skills/legoloop-studio-architect/SKILL.md`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/ ./internal/assets/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/fundar.go') && file_exists('internal/studioarchitect/fundar_test.go') && file_exists('internal/studioarchitect/templates/gate_test.go.tmpl') && file_exists('internal/studioarchitect/templates/MAPA_MODULOS.md.tmpl') && file_exists('skills/legoloop-studio-architect/SKILL.md')`
* **Spec Ref:** `AC-E01.5`

#### Ticket `TICK-SX-05` — Relatorio de reconciliacao de IDs, emenda datada da SPEC do architect e flags --spec-app e --bastao em classificar
* **Iniciativa:** `SX` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md, docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md, internal/studioarchitect/classificar.go, internal/cli/studio_architect.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E01.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/classificar_test.go`
* **Outputs:** Artifacts `docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md, docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md, internal/studioarchitect/classificar.go, internal/studioarchitect/classificar_test.go, internal/cli/studio_architect.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/ ./internal/cli/` · `go vet ./internal/studioarchitect/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md') && file_exists('docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md') && file_exists('internal/studioarchitect/classificar.go') && file_exists('internal/studioarchitect/classificar_test.go') && file_exists('internal/cli/studio_architect.go')`
* **Spec Ref:** `AC-E01.6, AC-E01.7`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SX-06` — Extrair o motor de rodadas e grupos do DriverChrome para a interface Dialogo, sem mudar nenhuma expectativa dos testes de prompts_afunilamento
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-05","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/rodadas.go, internal/geminicreator/chrome_driver.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.13` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/rodadas_test.go`
* **Outputs:** Artifacts `internal/geminicreator/rodadas.go, internal/geminicreator/rodadas_test.go, internal/geminicreator/chrome_driver.go, internal/geminicreator/prompts_afunilamento_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/rodadas.go') && file_exists('internal/geminicreator/rodadas_test.go') && file_exists('internal/geminicreator/chrome_driver.go') && file_exists('internal/geminicreator/prompts_afunilamento_test.go')`
* **Spec Ref:** `AC-E04.13`

#### Ticket `TICK-SX-07` — Pacote chatperfil: contrato Perfil com preparo e hosts_login, Validar (url https, seletores obrigatorios por recurso, campo desconhecido) e armazem atomico em ~/.legoloop/chats
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-06","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/chatperfil/perfil.go, internal/chatperfil/armazem.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/chatperfil/perfil_test.go`
* **Outputs:** Artifacts `internal/chatperfil/perfil.go, internal/chatperfil/perfil_test.go, internal/chatperfil/armazem.go, internal/chatperfil/armazem_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/chatperfil/` · `go vet ./internal/chatperfil/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/chatperfil/perfil.go') && file_exists('internal/chatperfil/perfil_test.go') && file_exists('internal/chatperfil/armazem.go') && file_exists('internal/chatperfil/armazem_test.go')`
* **Spec Ref:** `AC-E04.1, AC-E04.2`

#### Ticket `TICK-SX-08` — Mapear chat por heuristica deterministica com ambiguidade virando pergunta e teste de fumaca
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-07","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/chatperfil/mapear.go, internal/chatperfil/fumaca.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/chatperfil/mapear_test.go`
* **Outputs:** Artifacts `internal/chatperfil/mapear.go, internal/chatperfil/mapear_test.go, internal/chatperfil/fumaca.go, internal/chatperfil/fumaca_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/chatperfil/` · `go vet ./internal/chatperfil/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/chatperfil/mapear.go') && file_exists('internal/chatperfil/mapear_test.go') && file_exists('internal/chatperfil/fumaca.go') && file_exists('internal/chatperfil/fumaca_test.go')`
* **Spec Ref:** `AC-E04.3, AC-E04.4, AC-E04.5`

#### Ticket `TICK-SX-09` — DriverPerfil: hosts de login, preparo, anexar, enviar, esperar, rodadas pelo motor, salvar com argumentos JSON, fallback sem anexo, fallback sem zip, modelo oculto e seletor ausente
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-08","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/driver_perfil.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/driver_perfil_test.go`
* **Outputs:** Artifacts `internal/geminicreator/driver_perfil.go, internal/geminicreator/driver_perfil_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/driver_perfil.go') && file_exists('internal/geminicreator/driver_perfil_test.go')`
* **Spec Ref:** `AC-E04.6, AC-E04.7, AC-E04.8, AC-E04.9, AC-E04.12`

#### Ticket `TICK-SX-10` — Gemini vira perfil embutido (go:embed) com preparo do modo executor e hosts de login, sem regressao: testes atuais verdes e studio-creator sem --perfil usa o perfil gemini
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-09","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/perfil_gemini.json, internal/geminicreator/chrome_driver.go, internal/cli/gemini_creator.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.10` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/chrome_driver_test.go`
* **Outputs:** Artifacts `internal/geminicreator/perfil_gemini.json, internal/geminicreator/chrome_driver.go, internal/geminicreator/chrome_driver_test.go, internal/cli/gemini_creator.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/geminicreator/ ./internal/cli/` · `go vet ./internal/geminicreator/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/perfil_gemini.json') && file_exists('internal/geminicreator/chrome_driver.go') && file_exists('internal/geminicreator/chrome_driver_test.go') && file_exists('internal/cli/gemini_creator.go')`
* **Spec Ref:** `AC-E04.10`

#### Ticket `TICK-SX-11` — Aviso no recibo e no stderr quando o alvo gemini-app ignora rodadas efetivas maiores que zero
* **Iniciativa:** `SX` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-10","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/types.go, internal/geminicreator/runner.go, internal/cli/gemini_creator.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E04.14` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/runner_test.go`
* **Outputs:** Artifacts `internal/geminicreator/types.go, internal/geminicreator/runner.go, internal/geminicreator/runner_test.go, internal/cli/gemini_creator.go, internal/cli/gemini_creator_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/geminicreator/ ./internal/cli/` · `go vet ./internal/geminicreator/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/types.go') && file_exists('internal/geminicreator/runner.go') && file_exists('internal/geminicreator/runner_test.go') && file_exists('internal/cli/gemini_creator.go') && file_exists('internal/cli/gemini_creator_test.go')`
* **Spec Ref:** `AC-E04.14`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-SX-12` — Cardapio de pares conta e chat em studio_cardapio.json: gravacao atomica, conta da pasta de automacao, arquivo corrompido e desempenho com 500 pares
* **Iniciativa:** `SX` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-11","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/browser/cardapio.go, internal/cli/studio_apps_cardapio.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/browser/cardapio_test.go`
* **Outputs:** Artifacts `internal/browser/cardapio.go, internal/browser/cardapio_test.go, internal/cli/studio_apps_cardapio.go, internal/cli/studio_apps_cardapio_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/browser/ ./internal/cli/` · `go vet ./internal/browser/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/browser/cardapio.go') && file_exists('internal/browser/cardapio_test.go') && file_exists('internal/cli/studio_apps_cardapio.go') && file_exists('internal/cli/studio_apps_cardapio_test.go')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.6, AC-NF.5`

#### Ticket `TICK-SX-13` — Subcomando chat-perfil (listar, mapear, testar, remover), login confirmado por teste aprovado e verificacao ao vivo antes de usar
* **Iniciativa:** `SX` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-12","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/chat_perfil.go, internal/chatperfil/login.go, internal/browser/cardapio.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E05.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/chat_perfil_test.go`
* **Outputs:** Artifacts `internal/cli/chat_perfil.go, internal/cli/chat_perfil_test.go, internal/chatperfil/login.go, internal/chatperfil/login_test.go, internal/browser/cardapio.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/chatperfil/ ./internal/browser/ ./internal/cli/` · `go vet ./internal/chatperfil/ ./internal/browser/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/chat_perfil.go') && file_exists('internal/cli/chat_perfil_test.go') && file_exists('internal/chatperfil/login.go') && file_exists('internal/chatperfil/login_test.go') && file_exists('internal/browser/cardapio.go')`
* **Spec Ref:** `AC-E05.3, AC-E05.4`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SX-14` — Pacote studioapps: Iniciar com modo por flag, pergunta de terminal, saida JSON com pergunta pendente, cardapio filtrado por login e entradas invalidas
* **Iniciativa:** `SX` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-13","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps/types.go, internal/studioapps/iniciar.go, internal/studioapps/perguntador_tty.go, internal/cli/studio_apps.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/iniciar_test.go`
* **Outputs:** Artifacts `internal/studioapps/types.go, internal/studioapps/iniciar.go, internal/studioapps/iniciar_test.go, internal/studioapps/perguntador_tty.go, internal/cli/studio_apps.go, internal/cli/studio_apps_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioapps/ ./internal/cli/` · `go vet ./internal/studioapps/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/types.go') && file_exists('internal/studioapps/iniciar.go') && file_exists('internal/studioapps/iniciar_test.go') && file_exists('internal/studioapps/perguntador_tty.go') && file_exists('internal/cli/studio_apps.go') && file_exists('internal/cli/studio_apps_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.5, AC-E02.6, AC-E02.7`

#### Ticket `TICK-SX-15` — Perguntador A2UI para o Studio LegoLoop, igualdade das tres vias e chat novo entrando pelo mapa
* **Iniciativa:** `SX` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-14","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps/perguntador_a2ui.go, internal/studio/a2ui_studioapps.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E02.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/perguntador_a2ui_test.go`
* **Outputs:** Artifacts `internal/studioapps/perguntador_a2ui.go, internal/studioapps/perguntador_a2ui_test.go, internal/studio/a2ui_studioapps.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioapps/ ./internal/studio/` · `go vet ./internal/studioapps/ ./internal/studio/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/perguntador_a2ui.go') && file_exists('internal/studioapps/perguntador_a2ui_test.go') && file_exists('internal/studio/a2ui_studioapps.go')`
* **Spec Ref:** `AC-E02.4, AC-E05.5`

#### Ticket `TICK-SX-16` — No n00_confirmar_modo que confere MODO.json e registro de ultimo_uso_em no fechamento
* **Iniciativa:** `SX` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-15","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps/confirmar.go, internal/cli/studio_apps.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E02.8` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/confirmar_test.go`
* **Outputs:** Artifacts `internal/studioapps/confirmar.go, internal/studioapps/confirmar_test.go, internal/cli/studio_apps.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioapps/ ./internal/cli/` · `go vet ./internal/studioapps/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/confirmar.go') && file_exists('internal/studioapps/confirmar_test.go') && file_exists('internal/cli/studio_apps.go')`
* **Spec Ref:** `AC-E02.8, AC-E05.7`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SX-17` — Processo legoloop-studio-apps-harness: DAG valido sem Chrome, com n00, discovery em alvo local e architect por app
* **Iniciativa:** `SX` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-16","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-studio-apps-harness/pipeline.dag.json, processos/legoloop-studio-apps-harness/anticorpos.json` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/harness_dag_test.go`
* **Outputs:** Artifacts `processos/legoloop-studio-apps-harness/pipeline.dag.json, processos/legoloop-studio-apps-harness/anticorpos.json, internal/studioapps/harness_dag_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 ./internal/studioapps/ ./internal/dag/ && ./bin/legoloop.exe validate processos/legoloop-studio-apps-harness/pipeline.dag.json')`
* **Spec Ref:** `AC-E03.1, AC-E03.2`

#### Ticket `TICK-SX-18` — Entradas do agente em porte.json (spec do app, bastao e spec v8 com SHA-256), uma execucao por app com HARNESS_RECEIPT.json e falta de insumo
* **Iniciativa:** `SX` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-17","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps/harness.go, internal/studioarchitect/classificar.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E03.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/harness_test.go`
* **Outputs:** Artifacts `internal/studioapps/harness.go, internal/studioapps/harness_test.go, internal/studioarchitect/classificar.go, internal/studioarchitect/classificar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioapps/ ./internal/studioarchitect/` · `go vet ./internal/studioapps/ ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/harness.go') && file_exists('internal/studioapps/harness_test.go') && file_exists('internal/studioarchitect/classificar.go') && file_exists('internal/studioarchitect/classificar_test.go')`
* **Spec Ref:** `AC-E03.3, AC-E03.4, AC-E03.5`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-SX-19` — Pacote studioaudit: contrato Recibo, ExigirRecibos com SHA-256 do pacote e trava no deploy
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-18","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioaudit/types.go, internal/studioaudit/recibo.go, internal/studiodeploy/auditoria.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.8` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioaudit/recibo_test.go`
* **Outputs:** Artifacts `internal/studioaudit/types.go, internal/studioaudit/recibo.go, internal/studioaudit/recibo_test.go, internal/studiodeploy/auditoria.go, internal/studiodeploy/auditoria_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioaudit/ ./internal/studiodeploy/` · `go vet ./internal/studioaudit/ ./internal/studiodeploy/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioaudit/types.go') && file_exists('internal/studioaudit/recibo.go') && file_exists('internal/studioaudit/recibo_test.go') && file_exists('internal/studiodeploy/auditoria.go') && file_exists('internal/studiodeploy/auditoria_test.go')`
* **Spec Ref:** `AC-E06.8`

#### Ticket `TICK-SX-20` — Auditoria de UI/UX: visual 1280 e 390, contraste AAA, regras de design, a11y, sem rolagem, PDF cinza medido por pixels e parecer informativo
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-19","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioaudit/uiux.go, internal/studioaudit/pdf_cinza.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioaudit/uiux_test.go`
* **Outputs:** Artifacts `internal/studioaudit/uiux.go, internal/studioaudit/uiux_test.go, internal/studioaudit/pdf_cinza.go, internal/studioaudit/pdf_cinza_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioaudit/` · `go vet ./internal/studioaudit/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioaudit/uiux.go') && file_exists('internal/studioaudit/uiux_test.go') && file_exists('internal/studioaudit/pdf_cinza.go') && file_exists('internal/studioaudit/pdf_cinza_test.go')`
* **Spec Ref:** `AC-E06.1, AC-E06.2, AC-E06.3`

#### Ticket `TICK-SX-21` — Auditoria de ciberseguranca: govulncheck, segredos sem vazar valor, cabecalhos, CSRF, cookie, SSRF, rate limit, container, SBOM e licencas
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-20","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioaudit/ciber.go, internal/studioaudit/segredos.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioaudit/ciber_test.go`
* **Outputs:** Artifacts `internal/studioaudit/ciber.go, internal/studioaudit/ciber_test.go, internal/studioaudit/segredos.go, internal/studioaudit/segredos_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioaudit/` · `go vet ./internal/studioaudit/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioaudit/ciber.go') && file_exists('internal/studioaudit/ciber_test.go') && file_exists('internal/studioaudit/segredos.go') && file_exists('internal/studioaudit/segredos_test.go')`
* **Spec Ref:** `AC-E06.4, AC-E06.5`

#### Ticket `TICK-SX-22` — Auditoria de estresse: sobe o app por exec com timeout, carga com p95, reinicio, backup e restauracao Tier 1 e 2, sem processo preso
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-21","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioaudit/estresse.go, internal/studioaudit/backup.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioaudit/estresse_test.go`
* **Outputs:** Artifacts `internal/studioaudit/estresse.go, internal/studioaudit/estresse_test.go, internal/studioaudit/backup.go, internal/studioaudit/backup_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioaudit/` · `go vet ./internal/studioaudit/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioaudit/estresse.go') && file_exists('internal/studioaudit/estresse_test.go') && file_exists('internal/studioaudit/backup.go') && file_exists('internal/studioaudit/backup_test.go')`
* **Spec Ref:** `AC-E06.6, AC-E06.7, AC-NF.3`

#### Ticket `TICK-SX-23` — CORRECOES por slug quando uma auditoria reprova e flag --correcoes no studio-creator como quarto anexo, com zero rodadas e prompt inicial de correcao
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-22","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioaudit/correcoes.go, internal/geminicreator/runner.go, internal/cli/gemini_creator.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.9` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioaudit/correcoes_test.go`
* **Outputs:** Artifacts `internal/studioaudit/correcoes.go, internal/studioaudit/correcoes_test.go, internal/geminicreator/runner.go, internal/geminicreator/runner_test.go, internal/cli/gemini_creator.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioaudit/ ./internal/geminicreator/ ./internal/cli/` · `go vet ./internal/studioaudit/ ./internal/geminicreator/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioaudit/correcoes.go') && file_exists('internal/studioaudit/correcoes_test.go') && file_exists('internal/geminicreator/runner.go') && file_exists('internal/geminicreator/runner_test.go') && file_exists('internal/cli/gemini_creator.go')`
* **Spec Ref:** `AC-E06.9`

#### Ticket `TICK-SX-24` — studio-deploy smoke (HTTPS 200, TLS, rota Traefik) e reverter com docker service rollback, ssh com BatchMode e timeout
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-23","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodeploy/smoke.go, internal/studiodeploy/reverter.go, internal/cli/studio_deploy.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.10` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodeploy/smoke_test.go`
* **Outputs:** Artifacts `internal/studiodeploy/smoke.go, internal/studiodeploy/smoke_test.go, internal/studiodeploy/reverter.go, internal/studiodeploy/reverter_test.go, internal/cli/studio_deploy.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studiodeploy/ ./internal/cli/` · `go vet ./internal/studiodeploy/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodeploy/smoke.go') && file_exists('internal/studiodeploy/smoke_test.go') && file_exists('internal/studiodeploy/reverter.go') && file_exists('internal/studiodeploy/reverter_test.go') && file_exists('internal/cli/studio_deploy.go')`
* **Spec Ref:** `AC-E06.10, AC-E06.11`

#### Ticket `TICK-SX-25` — Catalogo local CATALOGO_SUITE.json sem duplicar slug, com os 5 recibos e comando studio-catalogo registrar
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-24","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiocatalogo/catalogo.go, internal/cli/studio_catalogo.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.12` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiocatalogo/catalogo_test.go`
* **Outputs:** Artifacts `internal/studiocatalogo/catalogo.go, internal/studiocatalogo/catalogo_test.go, internal/cli/studio_catalogo.go, internal/cli/studio_catalogo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studiocatalogo/ ./internal/cli/` · `go vet ./internal/studiocatalogo/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiocatalogo/catalogo.go') && file_exists('internal/studiocatalogo/catalogo_test.go') && file_exists('internal/cli/studio_catalogo.go') && file_exists('internal/cli/studio_catalogo_test.go')`
* **Spec Ref:** `AC-E06.12`

#### Ticket `TICK-SX-26` — Comando studio-audit, DAG de automacao com 11 nos (n03 com --prompts-afunilamento explicito) e DAG harness completos, skill legoloop-studio-apps e manual atualizados
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-25","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/studio_audit.go, processos/legoloop-studio-apps/pipeline.dag.json, processos/legoloop-studio-apps-harness/pipeline.dag.json, skills/legoloop-studio-apps/SKILL.md, docs/manuals/2026-12-02_MANUAL_STUDIO_APPS_EXPANSAO.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-E06.13` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/studio_audit_test.go`
* **Outputs:** Artifacts `internal/cli/studio_audit.go, internal/cli/studio_audit_test.go, processos/legoloop-studio-apps/pipeline.dag.json, processos/legoloop-studio-apps-harness/pipeline.dag.json, skills/legoloop-studio-apps/SKILL.md, docs/manuals/2026-12-02_MANUAL_STUDIO_APPS_EXPANSAO.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -cover ./internal/cli/ ./internal/dag/ && ./bin/legoloop.exe validate processos/legoloop-studio-apps/pipeline.dag.json && ./bin/legoloop.exe validate processos/legoloop-studio-apps-harness/pipeline.dag.json')`
* **Spec Ref:** `AC-E06.13`

#### Ticket `TICK-SX-27` — Homologacao: varredura sem credencial em disco, jaula de caminho, zero alert confirm prompt, suite global verde e recibo do teste real com ChatGPT Web
* **Iniciativa:** `SX` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SX-26","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-02_REPORT_STUDIO_APPS_EXPANSAO.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioapps/varredura_test.go`
* **Outputs:** Artifacts `internal/studioapps/varredura_test.go, internal/studioaudit/jaula_test.go, docs/reports/2026-12-02_REPORT_STUDIO_APPS_EXPANSAO.md`
* **Verificação (argv, sem shell):** `go test -count=1 ./...` · `go vet ./...` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/varredura_test.go') && file_exists('internal/studioaudit/jaula_test.go') && file_exists('docs/reports/2026-12-02_REPORT_STUDIO_APPS_EXPANSAO.md')`
* **Spec Ref:** `AC-NF.1, AC-NF.2, AC-NF.4, AC-E04.11`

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
*Plano de execução fatiado com 28 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
