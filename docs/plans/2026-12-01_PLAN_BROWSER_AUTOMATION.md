---
id: PLAN-2026-12-01_ROUTE_BROWSER_AUTOMATION
status: DRAFT
date: 2026-12-01
schema_version: 2
upstream: [2026-12-01_SPEC_BROWSER_AUTOMATION]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E04.1, AC-E05.1]
---

# 🗺️ PLAN: Processo Canonizado legoloop-browser-automation

> **Status:** Em Planejamento  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_BROWSER_AUTOMATION.md](../intents/2026-12-01_INTENT_BROWSER_AUTOMATION.md)  
> **Referência da Especificação:** [docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md](../specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-01_ROUTE_BROWSER_AUTOMATION.json](../routes/2026-12-01_ROUTE_BROWSER_AUTOMATION.json)  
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
| **E03** | Épico E03 | 1 | `AC-E03.1` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-BA-01` — Leitura deterministica de Local State e persistencia da conta ativa em internal/browser
* **Iniciativa:** `BA` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/browser/perfis.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/browser/perfis_test.go`
* **Outputs:** Artifacts `internal/browser/perfis.go, internal/browser/perfis_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/browser/` · `go vet ./internal/browser/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/browser/perfis.go') && file_exists('internal/browser/perfis_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-BA-02` — Abertura com --profile-directory, cliente SessaoCDP compartilhado e verificacao de login
* **Iniciativa:** `BA` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-BA-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/browser/browser.go, internal/browser/cdp.go, internal/browser/sessao.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/browser/sessao_test.go`
* **Outputs:** Artifacts `internal/browser/browser.go, internal/browser/cdp.go, internal/browser/sessao.go, internal/browser/sessao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/browser/` · `go vet ./internal/browser/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/browser/browser.go') && file_exists('internal/browser/cdp.go') && file_exists('internal/browser/sessao.go') && file_exists('internal/browser/sessao_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-BA-03` — Integracao de internal/geminicreator com browser.SessaoCDP e perfil selecionado
* **Iniciativa:** `BA` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-BA-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/geminicreator/chrome_cdp.go, internal/geminicreator/chrome_driver.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/geminicreator/chrome_driver_test.go`
* **Outputs:** Artifacts `internal/geminicreator/chrome_cdp.go, internal/geminicreator/chrome_driver.go, internal/geminicreator/chrome_driver_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/geminicreator/` · `go vet ./internal/geminicreator/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/geminicreator/chrome_cdp.go') && file_exists('internal/geminicreator/chrome_driver.go') && file_exists('internal/geminicreator/chrome_driver_test.go')`
* **Spec Ref:** `AC-E03.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-BA-04` — Subcomando CLI legoloop browser-automation com listar, selecionar, atual, abrir e verificar
* **Iniciativa:** `BA` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-BA-02","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/cli.go, internal/cli/browser_automation.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/browser_automation_test.go`
* **Outputs:** Artifacts `internal/cli/cli.go, internal/cli/browser_automation.go, internal/cli/browser_automation_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli -run BrowserAutomation` · `go vet ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/cli.go') && file_exists('internal/cli/browser_automation.go') && file_exists('internal/cli/browser_automation_test.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-BA-05` — Canonizacao 5 de 5, Skill, manual em linguagem simples, governanca e portoes verdes
* **Iniciativa:** `BA` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-BA-03","TICK-BA-04","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-browser-automation/pipeline.dag.json, processos/legoloop-browser-automation/triagem.json, processos/legoloop-browser-automation/anticorpos.json, processos/legoloop-browser-automation/ANTICORPOS.md, processos/legoloop-browser-automation/memoria_execucao.json, skills/legoloop-browser-automation/SKILL.md, docs/manuals/2026-12-01_MANUAL_BROWSER_AUTOMATION.md, espinha/registro.json` · Spec Anchor `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-browser-automation/pipeline.dag.json, processos/legoloop-browser-automation/triagem.json, processos/legoloop-browser-automation/anticorpos.json, processos/legoloop-browser-automation/ANTICORPOS.md, processos/legoloop-browser-automation/memoria_execucao.json, skills/legoloop-browser-automation/SKILL.md, docs/manuals/2026-12-01_MANUAL_BROWSER_AUTOMATION.md, espinha/registro.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe espinha verificar')`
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
