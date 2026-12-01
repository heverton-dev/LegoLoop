---
id: PLAN-2026-12-01_ROUTE_STUDIO_DISCOVERY
status: DRAFT
date: 2026-12-01
schema_version: 2
upstream: [2026-12-01_SPEC_STUDIO_DISCOVERY]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-E03.1, AC-E04.1, AC-E05.1]
---

# 🗺️ PLAN: Processo Canonizado legoloop-studio-discovery

> **Status:** Em Planejamento  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_STUDIO_DISCOVERY.md](../intents/2026-12-01_INTENT_STUDIO_DISCOVERY.md)  
> **Referência da Especificação:** [docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md](../specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-01_ROUTE_STUDIO_DISCOVERY.json](../routes/2026-12-01_ROUTE_STUDIO_DISCOVERY.json)  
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
| **E02** | Épico E02 | 1 | `AC-E02.1` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E03.1` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SD-01` — Ranking deterministico 30/30/20/20, taxonomia AC-TAXONOMY-001 e contraste sRGB WCAG AAA
* **Iniciativa:** `SD` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodiscovery/types.go, internal/studiodiscovery/ranking.go, internal/studiodiscovery/cores.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodiscovery/ranking_cores_test.go`
* **Outputs:** Artifacts `internal/studiodiscovery/types.go, internal/studiodiscovery/ranking.go, internal/studiodiscovery/cores.go, internal/studiodiscovery/ranking_cores_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studiodiscovery/` · `go vet ./internal/studiodiscovery/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodiscovery/types.go') && file_exists('internal/studiodiscovery/ranking.go') && file_exists('internal/studiodiscovery/cores.go') && file_exists('internal/studiodiscovery/ranking_cores_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SD-02` — Gerador de wave_manifest.json e fatiamento em sub-lotes seguros AC-BATCH-001
* **Iniciativa:** `SD` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodiscovery/manifesto.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodiscovery/manifesto_test.go`
* **Outputs:** Artifacts `internal/studiodiscovery/manifesto.go, internal/studiodiscovery/manifesto_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studiodiscovery/` · `go vet ./internal/studiodiscovery/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodiscovery/manifesto.go') && file_exists('internal/studiodiscovery/manifesto_test.go')`
* **Spec Ref:** `AC-E02.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SD-03` — Auditor binario deterministico de N+1 arquivos, 12 chaves AC-MANIFEST-001 e DISCOVERY_RECEIPT.json
* **Iniciativa:** `SD` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodiscovery/auditor.go, internal/studiodiscovery/runner.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodiscovery/auditor_test.go`
* **Outputs:** Artifacts `internal/studiodiscovery/auditor.go, internal/studiodiscovery/auditor_test.go, internal/studiodiscovery/runner.go, internal/studiodiscovery/runner_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studiodiscovery/` · `go vet ./internal/studiodiscovery/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodiscovery/auditor.go') && file_exists('internal/studiodiscovery/auditor_test.go') && file_exists('internal/studiodiscovery/runner.go') && file_exists('internal/studiodiscovery/runner_test.go')`
* **Spec Ref:** `AC-E03.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SD-04` — Subcomando CLI legoloop studio-discovery com integracao opcional Chrome 9222 via internal/browser
* **Iniciativa:** `SD` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/cli.go, internal/cli/studio_discovery.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/studio_discovery_test.go`
* **Outputs:** Artifacts `internal/cli/cli.go, internal/cli/studio_discovery.go, internal/cli/studio_discovery_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli -run StudioDiscovery` · `go vet ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/cli.go') && file_exists('internal/cli/studio_discovery.go') && file_exists('internal/cli/studio_discovery_test.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-SD-05` — Canonizacao 5 de 5, Skill, manual em linguagem simples, governanca e portoes verdes
* **Iniciativa:** `SD` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-04","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-studio-discovery/pipeline.dag.json, processos/legoloop-studio-discovery/triagem.json, processos/legoloop-studio-discovery/anticorpos.json, processos/legoloop-studio-discovery/ANTICORPOS.md, processos/legoloop-studio-discovery/memoria_execucao.json, skills/legoloop-studio-discovery/SKILL.md, docs/manuals/2026-12-01_MANUAL_STUDIO_DISCOVERY.md, espinha/registro.json` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DISCOVERY.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-studio-discovery/pipeline.dag.json, processos/legoloop-studio-discovery/triagem.json, processos/legoloop-studio-discovery/anticorpos.json, processos/legoloop-studio-discovery/ANTICORPOS.md, processos/legoloop-studio-discovery/memoria_execucao.json, skills/legoloop-studio-discovery/SKILL.md, docs/manuals/2026-12-01_MANUAL_STUDIO_DISCOVERY.md, espinha/registro.json`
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
