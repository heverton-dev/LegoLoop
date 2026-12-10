---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-1
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-1]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E03.5, AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E05.1, AC-E05.2, AC-E05.3, AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4]
---

# 🗺️ PLAN: Fase 1 da adequação à DAG IR-First v5 (contrato e validador em Go)

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-1.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-1.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-1.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-1.json)  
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
| **E01** | Épico E01 | 3 | `AC-E04.1`, `AC-E01.1`, `AC-E01.2`, `AC-E01.3` | `nano` |
| **E02** | Épico E02 | 4 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4`, `AC-E02.5` | `nano` |
| **E03** | Épico E03 | 5 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E03.4`, `AC-E03.5` | `nano` |
| **E04** | Épico E04 | 3 | `AC-E04.2`, `AC-E04.3`, `AC-E04.4` | `nano` |
| **E05** | Épico E05 | 3 | `AC-E05.1`, `AC-E05.2`, `AC-E05.3` | `nano` |
| **E06** | Épico E06 | 2 | `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4` | `nano` |
| **E07** | Épico E07 | 2 | `AC-NF.1`, `AC-NF.3`, `AC-NF.2`, `AC-NF.4` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gerar os 51 fixtures versionados e expectativas.json com a decisao do Python e a suite de cada caso
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/testdata/expectativas.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/fixtures_test.go`
* **Outputs:** Artifacts `internal/dag/v5/testdata/expectativas.json, internal/dag/v5/fixtures_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFixtures ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/testdata/expectativas.json') && file_exists('internal/dag/v5/fixtures_test.go')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-01.1` — Criar Erro, os 15 sentinelas, Resultado e Validar com entrada invalida sem panico
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/erro.go, internal/dag/v5/validar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/erro_test.go`
* **Outputs:** Artifacts `internal/dag/v5/erro.go, internal/dag/v5/validar.go, internal/dag/v5/erro_test.go, internal/dag/v5/validar_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestEntradaInvalida|TestSentinelas" ./internal/dag/v5/')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

#### Ticket `TICK-01.2` — Criar as structs do Document e Decodificar sobre o template resolvido
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/documento.go, internal/dag/v5/decodificar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/decodificar_test.go`
* **Outputs:** Artifacts `internal/dag/v5/documento.go, internal/dag/v5/decodificar.go, internal/dag/v5/decodificar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDecodificarTemplate ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/documento.go') && file_exists('internal/dag/v5/decodificar.go') && file_exists('internal/dag/v5/decodificar_test.go')`
* **Spec Ref:** `AC-E01.3`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Regras estruturais: chave obrigatoria ausente e tipo errado sem panico
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/acesso.go, internal/dag/v5/estrutura.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/estrutura_test.go`
* **Outputs:** Artifacts `internal/dag/v5/acesso.go, internal/dag/v5/estrutura.go, internal/dag/v5/estrutura_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestChaveAusente|TestTipoErrado" ./internal/dag/v5/')`
* **Spec Ref:** `AC-E02.1, AC-E02.2`

#### Ticket `TICK-02.2` — Regras de campos que o Python aprova e o schema reprova (version, dag_id, quality_gate, runtime_binding, name, trigger)
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/campos.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/campos_test.go`
* **Outputs:** Artifacts `internal/dag/v5/campos.go, internal/dag/v5/campos_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCamposSchema ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/campos.go') && file_exists('internal/dag/v5/campos_test.go')`
* **Spec Ref:** `AC-E02.3`

#### Ticket `TICK-02.3` — Regras de legacy_id duplicado, mcp_call e subprocess_call
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/chamadas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E02.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/chamadas_test.go`
* **Outputs:** Artifacts `internal/dag/v5/chamadas.go, internal/dag/v5/chamadas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestChamadasIdentidade ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/chamadas.go') && file_exists('internal/dag/v5/chamadas_test.go')`
* **Spec Ref:** `AC-E02.4`

#### Ticket `TICK-02.4` — Regras de contexto hermetico, idempotencia, TDD, observabilidade e registro de contratos
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/contexto.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E02.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/contexto_test.go`
* **Outputs:** Artifacts `internal/dag/v5/contexto.go, internal/dag/v5/contexto_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestContextoExecucao ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/contexto.go') && file_exists('internal/dag/v5/contexto_test.go')`
* **Spec Ref:** `AC-E02.5`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Governanca A1 e A2: HITL, hash_pinned, QA independente e remediacao
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","TICK-02.3","TICK-02.4","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/governanca.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/governanca_test.go`
* **Outputs:** Artifacts `internal/dag/v5/governanca.go, internal/dag/v5/governanca_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestGovernanca ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/governanca.go') && file_exists('internal/dag/v5/governanca_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Tier por contagem de nos (A3) e orcamento de tokens (A4)
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/tier.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/tier_test.go`
* **Outputs:** Artifacts `internal/dag/v5/tier.go, internal/dag/v5/tier_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTierOrcamento ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/tier.go') && file_exists('internal/dag/v5/tier_test.go')`
* **Spec Ref:** `AC-E03.2`

#### Ticket `TICK-03.3` — Fluxo de contrato transitivo por Kahn (A5)
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/grafo.go, internal/dag/v5/fluxo.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E03.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/fluxo_test.go`
* **Outputs:** Artifacts `internal/dag/v5/grafo.go, internal/dag/v5/fluxo.go, internal/dag/v5/fluxo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFluxoContrato ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/grafo.go') && file_exists('internal/dag/v5/fluxo.go') && file_exists('internal/dag/v5/fluxo_test.go')`
* **Spec Ref:** `AC-E03.3`

#### Ticket `TICK-03.4` — Rotas e estagios reais (A6)
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/rotas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E03.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/rotas_test.go`
* **Outputs:** Artifacts `internal/dag/v5/rotas.go, internal/dag/v5/rotas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestRotasEstagios ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/rotas.go') && file_exists('internal/dag/v5/rotas_test.go')`
* **Spec Ref:** `AC-E03.4`

#### Ticket `TICK-03.5` — Onda, ciclo, cluster morto, id de no e guardrail do eval
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E03.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/ondas_test.go`
* **Outputs:** Artifacts `internal/dag/v5/ondas.go, internal/dag/v5/ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndasGrafo ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/ondas.go') && file_exists('internal/dag/v5/ondas_test.go')`
* **Spec Ref:** `AC-E03.5`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.2` — Suite base-v5.3: paridade com o Python nos 38 casos
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","TICK-03.4","TICK-03.5","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/suite_base_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/suite_base_test.go`
* **Outputs:** Artifacts `internal/dag/v5/suite_base_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestSuiteBase ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/suite_base_test.go')`
* **Spec Ref:** `AC-E04.2`

#### Ticket `TICK-04.3` — Suite endurecida-go: 13 casos onde o Python cai ou erra
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/suite_endurecida_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/suite_endurecida_test.go`
* **Outputs:** Artifacts `internal/dag/v5/suite_endurecida_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestSuiteEndurecida ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/suite_endurecida_test.go')`
* **Spec Ref:** `AC-E04.3`

#### Ticket `TICK-04.4` — Template v5.3: original reprova por marcador, aprova com a opcao; resolvido aprova
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/marcadores.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E04.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/template_test.go`
* **Outputs:** Artifacts `internal/dag/v5/marcadores.go, internal/dag/v5/template_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTemplate ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/marcadores.go') && file_exists('internal/dag/v5/template_test.go')`
* **Spec Ref:** `AC-E04.4`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Fuzz FuzzValidar com os 51 fixtures e o template como sementes
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","TICK-04.4","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/fuzz_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/fuzz_test.go`
* **Outputs:** Artifacts `internal/dag/v5/fuzz_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run FuzzValidar ./internal/dag/v5/ && go test -run "^$" -fuzz FuzzValidar -fuzztime 20s ./internal/dag/v5/')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Oraculo opcional do schema via Python jsonschema, com skip
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo_schema_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E05.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo_schema_test.go`
* **Outputs:** Artifacts `internal/dag/v5/oraculo_schema_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOraculoSchema ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo_schema_test.go')`
* **Spec Ref:** `AC-E05.2`

#### Ticket `TICK-05.3` — Paridade com o validador Python nos 38 casos da suite base, com skip
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/paridade_python_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E05.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/paridade_python_test.go`
* **Outputs:** Artifacts `internal/dag/v5/paridade_python_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestParidadePython ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/paridade_python_test.go')`
* **Spec Ref:** `AC-E05.3`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Gravar o baseline dos DAGs legados antes de tocar no Parse
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","TICK-05.2","TICK-05.3","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/testdata/legados_baseline.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/legados_baseline_test.go`
* **Outputs:** Artifacts `internal/dag/testdata/legados_baseline.json, internal/dag/legados_baseline_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestLegadosBaseline ./internal/dag/` · `git diff --exit-code internal/dag/parse.go`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/testdata/legados_baseline.json') && file_exists('internal/dag/legados_baseline_test.go')`
* **Spec Ref:** `AC-E06.1`

#### Ticket `TICK-06.2` — Parse detecta major 5, devolve ErrMajor5; ParseV5 devolve o Document; legado intacto
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/parse.go, internal/dag/parse_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-E06.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/parse_v5_test.go`
* **Outputs:** Artifacts `internal/dag/parse.go, internal/dag/parse_v5.go, internal/dag/parse_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/...` · `git diff --exit-code internal/dag/v2.go`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/parse.go') && file_exists('internal/dag/parse_v5.go') && file_exists('internal/dag/parse_v5_test.go')`
* **Spec Ref:** `AC-E06.2, AC-E06.3, AC-E06.4`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Gates do CI sobre o codigo novo: taxlinter, funclen, vet e oraculo intacto
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.2","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo/oraculo_real_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo/oraculo_real_test.go`
* **Outputs:** Artifacts `internal/dag/v5/oraculo/oraculo_real_test.go`
* **Verificação (argv, sem shell):** `go run ./tools/taxlinter internal/dag/v5` · `go run ./tools/funclen internal/dag/v5` · `go vet ./internal/dag/...` · `go test -count=1 ./internal/dag/v5/oraculo/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo/oraculo_real_test.go')`
* **Spec Ref:** `AC-NF.1, AC-NF.3`

#### Ticket `TICK-07.2` — Fechar com build, espinha, dependencias intactas e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `git diff --exit-code go.mod go.sum internal/dag/v2.go` · `go build -o bin/legoloop.exe ./cmd/legoloop` · `go vet ./...` · `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-NF.2, AC-NF.4`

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
*Plano de execução fatiado com 22 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
