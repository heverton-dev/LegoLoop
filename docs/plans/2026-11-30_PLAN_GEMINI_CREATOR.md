---
id: PLAN-2026-11-30_ROUTE_GEMINI_CREATOR
status: DRAFT
date: 2026-11-30
schema_version: 2
upstream: [2026-11-30_SPEC_GEMINI_CREATOR]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E05.1]
---

# 🗺️ PLAN: Processo Canonizado legoloop-gemini-creator

> **Status:** Em Planejamento  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_GEMINI_CREATOR.md](../intents/2026-11-30_INTENT_GEMINI_CREATOR.md)  
> **Referência da Especificação:** [docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md](../specs/2026-11-30_SPEC_GEMINI_CREATOR.md)  
> **Espelho Executável JSON:** [docs/routes/2026-11-30_ROUTE_GEMINI_CREATOR.json](../routes/2026-11-30_ROUTE_GEMINI_CREATOR.json)  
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
| **E01** | Épico E01 | 1 | `AC-E01.1`, `AC-E01.2` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1`, `AC-E02.2` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1`, `AC-E04.2` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-GC-01` — Contratos, parser deterministico do bastao de handoff e pre-voo dos tres arquivos
* **Iniciativa:** `GC` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/types.go, internal/geminicreator/parser.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/parser_test.go`
* **Outputs:** Artifacts `internal/geminicreator/types.go, internal/geminicreator/parser.go, internal/geminicreator/parser_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/types.go') && file_exists('internal/geminicreator/parser.go') && file_exists('internal/geminicreator/parser_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-GC-02` — Driver Chrome CDP 9222 com upload dos tres arquivos, envio do prompt e espera de geracao
* **Iniciativa:** `GC` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-GC-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/chrome_cdp.go, internal/geminicreator/chrome_driver.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/chrome_driver_test.go`
* **Outputs:** Artifacts `internal/geminicreator/chrome_cdp.go, internal/geminicreator/chrome_driver.go, internal/geminicreator/chrome_driver_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/chrome_cdp.go') && file_exists('internal/geminicreator/chrome_driver.go') && file_exists('internal/geminicreator/chrome_driver_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-GC-03` — Driver Gemini.exe via Windows UI Automation sem modificacao de binario
* **Iniciativa:** `GC` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-GC-01","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/gemini_app.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/gemini_app_test.go`
* **Outputs:** Artifacts `internal/geminicreator/gemini_app.go, internal/geminicreator/gemini_app_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/gemini_app.go') && file_exists('internal/geminicreator/gemini_app_test.go')`
* **Spec Ref:** `AC-E03.1, AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-GC-04` — Orquestrador unitario e em lote, recibo CREATOR_RECEIPT.json e subcomando CLI legoloop gemini-creator
* **Iniciativa:** `GC` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-GC-02","TICK-GC-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/runner.go, internal/cli/gemini_creator.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/runner_test.go`
* **Outputs:** Artifacts `internal/geminicreator/runner.go, internal/geminicreator/runner_test.go, internal/cli/gemini_creator.go, internal/cli/gemini_creator_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/geminicreator/ ./internal/cli/` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/runner.go') && file_exists('internal/geminicreator/runner_test.go') && file_exists('internal/cli/gemini_creator.go') && file_exists('internal/cli/gemini_creator_test.go')`
* **Spec Ref:** `AC-E04.1, AC-E04.2`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-GC-05` — Canonizacao 5 de 5 (processo, DAG, skill, manual) e validacao de todos os portoes
* **Iniciativa:** `GC` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-GC-04","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-studio-creator/manifesto.json, processos/legoloop-studio-creator/dag.json, skills/legoloop-studio-creator/SKILL.md, docs/manuals/2026-11-30_MANUAL_GEMINI_CREATOR.md` · Spec Anchor `docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-studio-creator/manifesto.json, processos/legoloop-studio-creator/dag.json, skills/legoloop-studio-creator/SKILL.md, docs/manuals/2026-11-30_MANUAL_GEMINI_CREATOR.md`
* **Verificação (argv, sem shell):** `go test -count=1 ./...` · `go vet ./...` · `go run ./tools/funclen internal` · `go run ./tools/taxlinter internal cmd loops skills docs/templates`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos/legoloop-studio-creator/manifesto.json') && file_exists('processos/legoloop-studio-creator/dag.json') && file_exists('skills/legoloop-studio-creator/SKILL.md') && file_exists('docs/manuals/2026-11-30_MANUAL_GEMINI_CREATOR.md')`
* **Spec Ref:** `AC-E05.1`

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
*Plano de execução fatiado com 5 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
