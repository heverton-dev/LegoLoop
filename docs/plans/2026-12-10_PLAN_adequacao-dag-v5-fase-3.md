---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-3
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-3]
covers: [AC-E00.1, AC-E00.2, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E04.1, AC-E04.2, AC-E04.3, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E06.1, AC-E06.2, AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4]
---

# 🗺️ PLAN: Fase 3 da adequação à DAG IR-First v5.3 (SPEC, PLAN e ROUTE v3)

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-3.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-3.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-3.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-3.json)  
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
| **E01** | Épico E01 | 4 | `AC-E00.1`, `AC-E00.2`, `AC-E01.1`, `AC-E01.2` | `nano` |
| **E02** | Épico E02 | 2 | `AC-E02.1`, `AC-E02.2` | `nano` |
| **E03** | Épico E03 | 4 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E03.4` | `nano` |
| **E04** | Épico E04 | 3 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3` | `nano` |
| **E05** | Épico E05 | 5 | `AC-E05.1`, `AC-E05.2`, `AC-E05.3`, `AC-E05.4`, `AC-E05.5` | `nano` |
| **E06** | Épico E06 | 2 | `AC-E06.1`, `AC-E06.2` | `nano` |
| **E07** | Épico E07 | 2 | `AC-NF.1`, `AC-NF.2`, `AC-NF.4`, `AC-NF.3` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline por hash do GerarDAGV5 antes do refator
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/testdata/v5/gerar_baseline.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_gerar_baseline_test.go`
* **Outputs:** Artifacts `internal/processo/v5_gerar_baseline_test.go, internal/processo/testdata/v5/gerar_baseline.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestGerarBaseline ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_gerar_baseline_test.go') && file_exists('internal/processo/testdata/v5/gerar_baseline.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-00.2` — Gravar o baseline por hash de Converter e Render legados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/testdata/converter_baseline.json, internal/plangen/testdata/render_baseline.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E00.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/baseline_test.go`
* **Outputs:** Artifacts `internal/routedag/baseline_test.go, internal/routedag/testdata/converter_baseline.json, internal/plangen/baseline_test.go, internal/plangen/testdata/render_baseline.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestConverterBaseline|TestRenderBaseline" ./internal/routedag/ ./internal/plangen/')`
* **Spec Ref:** `AC-E00.2`

#### Ticket `TICK-01.1` — Extrair EntradaV5, EntradaDe e MontarDAGV5 sem mudar um byte
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_montar.go, internal/processo/v5_gerar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_montar_test.go`
* **Outputs:** Artifacts `internal/processo/v5_montar.go, internal/processo/v5_gerar.go, internal/processo/v5_montar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_montar.go') && file_exists('internal/processo/v5_gerar.go') && file_exists('internal/processo/v5_montar_test.go')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — MontarDAGV5 recusa entrada ruim com erro tipado
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_montar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_montar_test.go`
* **Outputs:** Artifacts `internal/processo/v5_montar.go, internal/processo/v5_montar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMontarRecusa ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_montar.go') && file_exists('internal/processo/v5_montar_test.go')`
* **Spec Ref:** `AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — projetarSpecV5 com a subsecao 3.1 e o bloco de conformacao
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_spec.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_spec_test.go`
* **Outputs:** Artifacts `internal/processo/v5_spec.go, internal/processo/v5_spec_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestSpecConformacao ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_spec.go') && file_exists('internal/processo/v5_spec_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — SPEC legada intacta e plangen aceita a SPEC v5
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_spec_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_spec_test.go`
* **Outputs:** Artifacts `internal/processo/v5_spec_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestProjetarBaseline|TestSpecV5Render" ./internal/processo/')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Ticket.V5 aditivo e leitura de JSON antigo
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/plangen/v5.go, internal/plangen/plangen.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/plangen/v5_test.go`
* **Outputs:** Artifacts `internal/plangen/v5.go, internal/plangen/plangen.go, internal/plangen/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTicketV5 ./internal/plangen/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/plangen/v5.go') && file_exists('internal/plangen/plangen.go') && file_exists('internal/plangen/v5_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Render com parametro variadic e saida v2 intacta sem opcao
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/plangen/plangen.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/plangen/v5_test.go`
* **Outputs:** Artifacts `internal/plangen/plangen.go, internal/plangen/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/plangen/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/plangen/plangen.go') && file_exists('internal/plangen/v5_test.go')`
* **Spec Ref:** `AC-E03.2`

#### Ticket `TICK-03.3` — Opcao ComV5 gera a ROUTE v3 e ErrV5Misto recusa mistura
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/plangen/v5.go, internal/plangen/route.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E03.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/plangen/v5_test.go`
* **Outputs:** Artifacts `internal/plangen/v5.go, internal/plangen/route.go, internal/plangen/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestRenderComV5 ./internal/plangen/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/plangen/v5.go') && file_exists('internal/plangen/route.go') && file_exists('internal/plangen/v5_test.go')`
* **Spec Ref:** `AC-E03.3`

#### Ticket `TICK-03.4` — schemas/route.v3.json e conformidade do diretorio de schemas
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `schemas/route.v3.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E03.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/gate/schemas_dir_test.go`
* **Outputs:** Artifacts `schemas/route.v3.json, internal/gate/schemas_dir_test.go, internal/plangen/v5_schema_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestRouteV3Schema|TestSchemasDirectoryConformity" ./internal/plangen/ ./internal/gate/')`
* **Spec Ref:** `AC-E03.4`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — CadeiaV5 com a mesma EntradaV5 em SPEC, tickets, ROUTE e DAG
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","TICK-03.4","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_cadeia.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_cadeia_test.go`
* **Outputs:** Artifacts `internal/processo/v5_cadeia.go, internal/processo/v5_cadeia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCadeiaV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_cadeia.go') && file_exists('internal/processo/v5_cadeia_test.go')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-04.2` — CadeiaV5 devolve ErrV5Pequeno sem deixar arquivo
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_cadeia.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_cadeia_test.go`
* **Outputs:** Artifacts `internal/processo/v5_cadeia.go, internal/processo/v5_cadeia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCadeiaV5Pequeno ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_cadeia.go') && file_exists('internal/processo/v5_cadeia_test.go')`
* **Spec Ref:** `AC-E04.2`

#### Ticket `TICK-04.3` — CadeiaV5 deterministica em 20 repeticoes
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_cadeia_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/v5_cadeia_test.go`
* **Outputs:** Artifacts `internal/processo/v5_cadeia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCadeiaV5Determinismo ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_cadeia_test.go')`
* **Spec Ref:** `AC-E04.3`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — ConverterV5 gera DAG que passa em v5.Validar
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_test.go`
* **Outputs:** Artifacts `internal/routedag/v5.go, internal/routedag/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConverterV5Valido ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5.go') && file_exists('internal/routedag/v5_test.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Paridade byte a byte entre ConverterV5 e GerarDAGV5
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E05.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_test.go`
* **Outputs:** Artifacts `internal/routedag/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestParidadeRouteProcesso ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5_test.go')`
* **Spec Ref:** `AC-E05.2`

#### Ticket `TICK-05.3` — ConverterV5 recusa ROUTE incoerente com ErrRouteV3
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.2","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E05.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_test.go`
* **Outputs:** Artifacts `internal/routedag/v5.go, internal/routedag/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConverterV5Recusa ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5.go') && file_exists('internal/routedag/v5_test.go')`
* **Spec Ref:** `AC-E05.3`

#### Ticket `TICK-05.4` — ConverterV5 deterministico em 50 repeticoes
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E05.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_test.go`
* **Outputs:** Artifacts `internal/routedag/v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConverterV5Determinismo ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5_test.go')`
* **Spec Ref:** `AC-E05.4`

#### Ticket `TICK-05.5` — Caminho legado intacto: Converter, route2dag e fabricar_plano
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.4","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/baseline_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E05.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/baseline_test.go`
* **Outputs:** Artifacts `internal/routedag/baseline_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/routedag/ ./tools/route2dag/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/baseline_test.go')`
* **Spec Ref:** `AC-E05.5`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Validador Python da v5.3 aprova o DAG convertido
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.5","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5_externo_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_externo_test.go`
* **Outputs:** Artifacts `internal/routedag/v5_externo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConverterV5ParidadePython ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5_externo_test.go')`
* **Spec Ref:** `AC-E06.1`

#### Ticket `TICK-06.2` — Schema da v5.3 aprova o DAG convertido
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5_externo_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-E06.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/routedag/v5_externo_test.go`
* **Outputs:** Artifacts `internal/routedag/v5_externo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConverterV5Schema ./internal/routedag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/routedag/v5_externo_test.go')`
* **Spec Ref:** `AC-E06.2`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Gates mecanicos, sem ciclo e sem referencia v5.2
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.2","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/routedag/v5.go, internal/processo/v5_montar.go, internal/plangen/v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/routedag/v5.go, internal/processo/v5_montar.go, internal/plangen/v5.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 && go run ./tools/taxlinter internal/routedag internal/plangen && go run ./tools/funclen internal/routedag internal/plangen internal/processo && go vet ./internal/processo/ ./internal/plangen/ ./internal/routedag/ && test -z "$(gofmt -l internal/processo internal/plangen internal/routedag)" && test "$(go list -deps ./internal/processo | grep -c internal/routedag)" = 0')`
* **Spec Ref:** `AC-NF.1, AC-NF.2, AC-NF.4`

#### Ticket `TICK-07.2` — Fechar com build, espinha e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md#AC-NF.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && bin/legoloop.exe espinha verificar && go vet ./... && go test -count=1 ./internal/...')`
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
*Plano de execução fatiado com 22 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
