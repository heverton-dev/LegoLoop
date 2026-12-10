---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-3
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3]
covers: []
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-3.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-3.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-3.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-3.json)  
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
| **E01** | Épico E01 | 2 | `AC-E00.1`, `AC-E03.1` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E04.1` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E01.1` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E02.2` | `micro` |
| **E06** | Épico E06 | 4 | `AC-E05.1`, `AC-E05.1`, `AC-E05.1`, `AC-E05.1`, `AC-E05.B` | `nano` |
| **E07** | Épico E07 | 1 | `AC-E06.1` | `micro` |
| **E08** | Épico E08 | 2 | `AC-E07.1`, `AC-E07.1` | `micro` |
| **E09** | Épico E09 | 2 | `AC-NF.1`, `AC-NF.2` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Baseline B3 por hash: DAG legado, estado e v5 gravados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/testdata/baseline_b3.txt` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/baseline_b3_test.go`
* **Outputs:** Artifacts `internal/migrar/baseline_b3_test.go, internal/migrar/testdata/baseline_b3.txt`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/baseline_b3_test.go') && file_exists('internal/migrar/testdata/baseline_b3.txt')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — IDs v5 sem prefixo duplicado e alias integro
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/ids.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/ids_test.go`
* **Outputs:** Artifacts `internal/migrar/ids.go, internal/migrar/ids_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestIDsSemPrefixoDuplicado ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/ids.go') && file_exists('internal/migrar/ids_test.go')`
* **Spec Ref:** `AC-E03.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Fidelidade: o v5 guarda command, routing, trigger, requisitos e entradas
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_fidelidade.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_fidelidade_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_fidelidade.go, internal/migrar/v5_fidelidade_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFidelidadeV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_fidelidade.go') && file_exists('internal/migrar/v5_fidelidade_test.go')`
* **Spec Ref:** `AC-E02.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Regravar o v5 com backup .legoloop-bak
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_grava.go, cmd/legoloop/migrar_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_regrava_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_grava.go, internal/migrar/v5_regrava_test.go, cmd/legoloop/migrar_v5.go, cmd/legoloop/migrar_v5_regrava_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestRegravarV5|TestMigrarV5Regravar" ./internal/migrar/ ./cmd/legoloop/')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Ponto unico de leitura dag.Ler e dag.DeV5
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/ler.go, internal/dag/de_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/ler_test.go`
* **Outputs:** Artifacts `internal/dag/ler.go, internal/dag/de_v5.go, internal/dag/ler_test.go, internal/migrar/sentinela_v5_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestLer|TestDeV5|TestSentinelaV5" ./internal/dag/ ./internal/migrar/')`
* **Spec Ref:** `AC-E01.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Paridade Parse(legado) e Ler(v5) no piloto e nos 32 regravados
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/paridade_v5_test.go`
* **Outputs:** Artifacts `internal/migrar/paridade_v5_test.go, processos`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestParidadeV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/paridade_v5_test.go') && file_exists('processos')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Lote 1 de consumidores: internal/cli
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/commands.go, internal/cli/fabricar_plano.go, internal/cli/validate_nivel.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli/commands.go, internal/cli/fabricar_plano.go, internal/cli/validate_nivel.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/commands.go') && file_exists('internal/cli/fabricar_plano.go') && file_exists('internal/cli/validate_nivel.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-06.2` — Lote 2 de consumidores: espinha, fabricar, orchestrix e processo
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/espinha/verificar.go, internal/fabricar/interview_bridge.go, internal/orchestrix, internal/processo/projecoes.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/espinha/verificar.go, internal/fabricar/interview_bridge.go, internal/orchestrix, internal/processo/projecoes.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/espinha/ ./internal/fabricar/ ./internal/orchestrix/ ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/espinha/verificar.go') && file_exists('internal/fabricar/interview_bridge.go') && file_exists('internal/orchestrix') && file_exists('internal/processo/projecoes.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-06.3` — Lote 3 de consumidores: mcp e studio
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.2","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/mcp/swarm_tools.go, internal/studio/compose.go, internal/studio/pecas.go, internal/studio/run_api.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/mcp/swarm_tools.go, internal/studio/compose.go, internal/studio/pecas.go, internal/studio/run_api.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/mcp/ ./internal/studio/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/mcp/swarm_tools.go') && file_exists('internal/studio/compose.go') && file_exists('internal/studio/pecas.go') && file_exists('internal/studio/run_api.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-06.4` — Lote 4 de consumidores: studioapps e studiodoc, com guarda de zero Parse
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.3","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps/adaptar_spec.go, internal/studioapps/catalogo_processos.go, internal/studiodoc/ports.go, internal/studiodoc/store.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/consumidores_test.go`
* **Outputs:** Artifacts `internal/studioapps/adaptar_spec.go, internal/studioapps/catalogo_processos.go, internal/studiodoc/ports.go, internal/studiodoc/store.go, internal/migrar/consumidores_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioapps/ ./internal/studiodoc/` · `go test -count=1 -run TestConsumidoresUsamLer ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps/adaptar_spec.go') && file_exists('internal/studioapps/catalogo_processos.go') && file_exists('internal/studiodoc/ports.go') && file_exists('internal/studiodoc/store.go') && file_exists('internal/migrar/consumidores_test.go')`
* **Spec Ref:** `AC-E05.1, AC-E05.B`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Swap e reverter em copia temporaria
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.4","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_swap.go, cmd/legoloop/migrar_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_swap_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_swap.go, internal/migrar/v5_swap_test.go, cmd/legoloop/migrar_v5.go, cmd/legoloop/migrar_v5_swap_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestSwapV5|TestMigrarV5Swap" ./internal/migrar/ ./cmd/legoloop/')`
* **Spec Ref:** `AC-E06.1`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-08.1` — Onda 2: gravar ao lado e provar os 8 Processos
* **Iniciativa:** `nenhum` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_ondas.go, processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/onda_real_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_ondas.go, internal/migrar/onda_real_test.go, processos`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndaDoisV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_ondas.go') && file_exists('internal/migrar/onda_real_test.go') && file_exists('processos')`
* **Spec Ref:** `AC-E07.1`

#### Ticket `TICK-08.2` — Onda 3: gravar ao lado e provar os 12 Processos com subprocesso
* **Iniciativa:** `nenhum` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-08.1","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_ondas.go, processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/onda_real_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_ondas.go, internal/migrar/onda_real_test.go, processos`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndaTresV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_ondas.go') && file_exists('internal/migrar/onda_real_test.go') && file_exists('processos')`
* **Spec Ref:** `AC-E07.1`

### 🛑 STOP-GATE HUMANO (`SG-E08`)
* **Gate (DSL):** `prompt('Evidências do Épico 08 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 09 — Épico E09

#### Ticket `TICK-09.1` — Gates de qualidade do codigo novo
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-08.2","SG-E08"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag, internal/migrar, cmd/legoloop` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag, internal/migrar, cmd/legoloop`
* **Verificação (argv, sem shell):** `go vet ./internal/dag/ ./internal/migrar/ ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag') && file_exists('internal/migrar') && file_exists('cmd/legoloop')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-09.2` — Provar nucleo intacto, baseline final e REPORT com o gate do swap real
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-09.1","SG-E08"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-3.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-3.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-3.md`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-3.md')`
* **Spec Ref:** `AC-NF.2`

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
*Plano de execução fatiado com 15 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
