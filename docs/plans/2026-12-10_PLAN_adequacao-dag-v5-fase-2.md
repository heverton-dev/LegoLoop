---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-2
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-2]
covers: [AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E04.3, AC-E05.1, AC-E05.2, AC-E06.1, AC-E06.2, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 🗺️ PLAN: Fase 2 da adequação à DAG IR-First v5 (gerador a partir do `Processo`)

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-2.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-2.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-2.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-2.json)  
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
| **E01** | Épico E01 | 3 | `AC-E00.1`, `AC-E01.1`, `AC-E01.2` | `nano` |
| **E02** | Épico E02 | 3 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` | `nano` |
| **E03** | Épico E03 | 2 | `AC-E03.1`, `AC-E03.2` | `nano` |
| **E04** | Épico E04 | 3 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3` | `nano` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.2` | `nano` |
| **E06** | Épico E06 | 2 | `AC-E06.1`, `AC-E06.2` | `nano` |
| **E07** | Épico E07 | 2 | `AC-NF.1`, `AC-NF.2`, `AC-NF.3` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline do Projetar antes de tocar na Etapa
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/testdata/v5/projetar_baseline.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_baseline_test.go`
* **Outputs:** Artifacts `internal/processo/v5_baseline_test.go, internal/processo/testdata/v5/projetar_baseline.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestProjetarBaseline ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_baseline_test.go') && file_exists('internal/processo/testdata/v5/projetar_baseline.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — Campo Etapa.Execucao opcional, validado, e processos existentes intactos
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/processo.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_execucao_test.go`
* **Outputs:** Artifacts `internal/processo/processo.go, internal/processo/v5_execucao_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestProcessosExistentes|TestProjetarBaseline" ./internal/processo/')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — ClassificarEtapa pura cobrindo a tabela da D13
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_execucao.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_execucao_test.go`
* **Outputs:** Artifacts `internal/processo/v5_execucao.go, internal/processo/v5_execucao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestClassificarEtapa ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_execucao.go') && file_exists('internal/processo/v5_execucao_test.go')`
* **Spec Ref:** `AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Id v5 nNN_slug sem colisao
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_ondas_test.go`
* **Outputs:** Artifacts `internal/processo/v5_ondas.go, internal/processo/v5_ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestIDsV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_ondas.go') && file_exists('internal/processo/v5_ondas_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — Ondas calculadas do grafo de dependencias
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_ondas_test.go`
* **Outputs:** Artifacts `internal/processo/v5_ondas.go, internal/processo/v5_ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndasGeradas ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_ondas.go') && file_exists('internal/processo/v5_ondas_test.go')`
* **Spec Ref:** `AC-E02.2`

#### Ticket `TICK-02.3` — Tier e justificativa derivados da contagem
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_ondas_test.go`
* **Outputs:** Artifacts `internal/processo/v5_ondas.go, internal/processo/v5_ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTierV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_ondas.go') && file_exists('internal/processo/v5_ondas_test.go')`
* **Spec Ref:** `AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Contratos IR derivados do artefato e das dependencias
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_contratos.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_contratos_test.go`
* **Outputs:** Artifacts `internal/processo/v5_contratos.go, internal/processo/v5_contratos_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestContratosV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_contratos.go') && file_exists('internal/processo/v5_contratos_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Blocos fixos de politica, observabilidade, roteamento e metadados
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_politica.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_politica_test.go`
* **Outputs:** Artifacts `internal/processo/v5_politica.go, internal/processo/v5_politica_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestPoliticaV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_politica.go') && file_exists('internal/processo/v5_politica_test.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — GerarDAGV5 gera documento que passa em v5.Validar
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_gerar.go, internal/processo/testdata/v5/` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_gerar_test.go`
* **Outputs:** Artifacts `internal/processo/v5_gerar.go, internal/processo/v5_gerar_test.go, internal/processo/testdata/v5/`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDAGV5Valido ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_gerar.go') && file_exists('internal/processo/v5_gerar_test.go') && file_exists('internal/processo/testdata/v5/')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-04.2` — ErrV5Pequeno para processo com menos de 3 etapas
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_gerar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_gerar_test.go`
* **Outputs:** Artifacts `internal/processo/v5_gerar.go, internal/processo/v5_gerar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestProcessoPequeno ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_gerar.go') && file_exists('internal/processo/v5_gerar_test.go')`
* **Spec Ref:** `AC-E04.2`

#### Ticket `TICK-04.3` — Saida deterministica em 50 repeticoes
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_gerar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_gerar_test.go`
* **Outputs:** Artifacts `internal/processo/v5_gerar.go, internal/processo/v5_gerar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDeterminismoV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_gerar.go') && file_exists('internal/processo/v5_gerar_test.go')`
* **Spec Ref:** `AC-E04.3`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — ProjetarV5 e VerificarV5 comparando por legacy_id
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_projecao.go, internal/processo/projecoes.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_projecao_test.go`
* **Outputs:** Artifacts `internal/processo/v5_projecao.go, internal/processo/projecoes.go, internal/processo/v5_projecao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestVerificarV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_projecao.go') && file_exists('internal/processo/projecoes.go') && file_exists('internal/processo/v5_projecao_test.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Projetar e os 7 pontos de chamada seguem intactos
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_baseline_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E05.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_baseline_test.go`
* **Outputs:** Artifacts `internal/processo/v5_baseline_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestProjetarBaseline ./internal/processo/` · `go test -count=1 ./internal/compor/ ./internal/fabricar/ ./internal/refinar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_baseline_test.go')`
* **Spec Ref:** `AC-E05.2`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Validador Python do oraculo aprova a saida
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.2","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_externo_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_externo_test.go`
* **Outputs:** Artifacts `internal/processo/v5_externo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestGeradorParidadePython ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_externo_test.go')`
* **Spec Ref:** `AC-E06.1`

#### Ticket `TICK-06.2` — Schema do oraculo aprova a saida
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_externo_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-E06.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_externo_test.go`
* **Outputs:** Artifacts `internal/processo/v5_externo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestGeradorSchema ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_externo_test.go')`
* **Spec Ref:** `AC-E06.2`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Gates mecanicos e arquivos proibidos intactos
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.2","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_gerar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/processo/v5_gerar.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code go.mod go.sum internal/dag/v2.go && git diff --numstat internal/dag/parse.go | cut -f1 | grep -qx 3 && go run ./tools/taxlinter internal/processo && go run ./tools/funclen internal/processo && go vet ./internal/processo/ && test -z "$(gofmt -l internal/processo)"')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

#### Ticket `TICK-07.2` — Fechar com build, espinha e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md#AC-NF.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `go build -o bin/legoloop.exe ./cmd/legoloop` · `go vet ./...` · `go test -count=1 ./internal/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-NF.3`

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
*Plano de execução fatiado com 17 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
