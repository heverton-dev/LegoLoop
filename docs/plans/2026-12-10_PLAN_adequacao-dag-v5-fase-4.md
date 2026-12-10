---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-4
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-4]
covers: [AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E04.2, AC-E04.3, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 🗺️ PLAN: Fase 4 da adequação à DAG IR-First v5.3 (fábrica e fechamento)

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-4.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-4.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-4.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-4.json)  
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
| **E01** | Épico E01 | 3 | `AC-E00.1`, `AC-E01.2`, `AC-E01.1` | `micro` |
| **E02** | Épico E02 | 3 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` | `nano` |
| **E03** | Épico E03 | 3 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3` | `nano` |
| **E04** | Épico E04 | 3 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3` | `nano` |
| **E05** | Épico E05 | 2 | `AC-NF.1`, `AC-NF.2`, `AC-NF.3` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline por hash do caminho legado de fabricar plano, validate e fechar
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/testdata/baseline_f4.json, internal/fechar/testdata/baseline_f4.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/baseline_f4_test.go`
* **Outputs:** Artifacts `internal/cli/baseline_f4_test.go, internal/fechar/baseline_f4_test.go, internal/cli/testdata/baseline_f4.json, internal/fechar/testdata/baseline_f4.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineF4 ./internal/cli/ ./internal/fechar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/baseline_f4_test.go') && file_exists('internal/fechar/baseline_f4_test.go') && file_exists('internal/cli/testdata/baseline_f4.json') && file_exists('internal/fechar/testdata/baseline_f4.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — triagem.ConferirAlias cobre o no por id ou legacy_id
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/triagem/alias.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/triagem/alias_test.go`
* **Outputs:** Artifacts `internal/triagem/alias.go, internal/triagem/alias_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/triagem/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/triagem/alias.go') && file_exists('internal/triagem/alias_test.go')`
* **Spec Ref:** `AC-E01.2`

#### Ticket `TICK-01.2` — legoloop validate despacha major 5 para v5.Validar
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/commands.go, internal/cli/validate_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/validate_v5_test.go`
* **Outputs:** Artifacts `internal/cli/commands.go, internal/cli/validate_v5.go, internal/cli/validate_v5_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestValidateV5|TestBaselineF4" ./internal/cli/')`
* **Spec Ref:** `AC-E01.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — CadeiaV5.Tickets e fabricar plano --dialeto v5 --processo
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/v5_cadeia.go, internal/cli/fabricar_plano.go, internal/cli/fabricar_plano_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/fabricar_plano_v5_test.go`
* **Outputs:** Artifacts `internal/processo/v5_cadeia.go, internal/cli/fabricar_plano.go, internal/cli/fabricar_plano_v5.go, internal/cli/fabricar_plano_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFabricarPlanoV5 ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/v5_cadeia.go') && file_exists('internal/cli/fabricar_plano.go') && file_exists('internal/cli/fabricar_plano_v5.go') && file_exists('internal/cli/fabricar_plano_v5_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — fabricar plano v5 recusa uso errado e nao deixa arquivo
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/fabricar_plano_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/fabricar_plano_v5_test.go`
* **Outputs:** Artifacts `internal/cli/fabricar_plano_v5.go, internal/cli/fabricar_plano_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFabricarPlanoV5Recusa ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/fabricar_plano_v5.go') && file_exists('internal/cli/fabricar_plano_v5_test.go')`
* **Spec Ref:** `AC-E02.2`

#### Ticket `TICK-02.3` — fabricar plano v5 e deterministico e o legado nao muda
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/fabricar_plano_v5_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/fabricar_plano_v5_test.go`
* **Outputs:** Artifacts `internal/cli/fabricar_plano_v5_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestFabricarPlanoV5Determinismo|TestBaselineF4" ./internal/cli/')`
* **Spec Ref:** `AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Request.Dialeto e o arquivo v5 na camada 4
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fabricar/request.go, internal/fabricar/camada4.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fabricar/camada4_v5_test.go`
* **Outputs:** Artifacts `internal/fabricar/request.go, internal/fabricar/camada4.go, internal/fabricar/camada4_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCamada4V5 ./internal/fabricar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fabricar/request.go') && file_exists('internal/fabricar/camada4.go') && file_exists('internal/fabricar/camada4_v5_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Dialeto invalido e processo pequeno na camada 4
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fabricar/request.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fabricar/camada4_v5_test.go`
* **Outputs:** Artifacts `internal/fabricar/request.go, internal/fabricar/camada4_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCamada4V5Recusa ./internal/fabricar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fabricar/request.go') && file_exists('internal/fabricar/camada4_v5_test.go')`
* **Spec Ref:** `AC-E03.2`

#### Ticket `TICK-03.3` — Flag --dialeto de fabricar chega ao Request
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/fabricar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E03.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/fabricar_dialeto_test.go`
* **Outputs:** Artifacts `internal/cli/fabricar.go, internal/cli/fabricar_dialeto_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFabricarDialetoFlag ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/fabricar.go') && file_exists('internal/cli/fabricar_dialeto_test.go')`
* **Spec Ref:** `AC-E03.3`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — fechar etapa 4 valida o DAG v5 do processo
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.3","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fechar/dag_v5.go, internal/fechar/fechar.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fechar/dag_v5_test.go`
* **Outputs:** Artifacts `internal/fechar/dag_v5.go, internal/fechar/fechar.go, internal/fechar/dag_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFecharDAGV5 ./internal/fechar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fechar/dag_v5.go') && file_exists('internal/fechar/fechar.go') && file_exists('internal/fechar/dag_v5_test.go')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-04.2` — fechar exige legacy_id de todo no legado
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fechar/dag_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fechar/dag_v5_test.go`
* **Outputs:** Artifacts `internal/fechar/dag_v5.go, internal/fechar/dag_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestFecharDAGV5Cobertura ./internal/fechar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fechar/dag_v5.go') && file_exists('internal/fechar/dag_v5_test.go')`
* **Spec Ref:** `AC-E04.2`

#### Ticket `TICK-04.3` — Paridade Skill x DAG por id ou legacy_id
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fechar/paridade_skill_dag.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fechar/paridade_v5_test.go`
* **Outputs:** Artifacts `internal/fechar/paridade_skill_dag.go, internal/fechar/paridade_v5_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestParidadeSkillDAGV5|TestBaselineF4" ./internal/fechar/')`
* **Spec Ref:** `AC-E04.3`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Gates mecanicos, sem toque no nucleo e sem referencia v5.2
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.3","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/validate_v5.go, internal/fechar/dag_v5.go, internal/triagem/alias.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli/validate_v5.go, internal/fechar/dag_v5.go, internal/triagem/alias.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 && go run ./tools/taxlinter internal/cli internal/fechar internal/fabricar internal/triagem internal/processo && go run ./tools/funclen internal/cli internal/fechar internal/fabricar internal/triagem internal/processo && go vet ./internal/cli/ ./internal/fechar/ ./internal/fabricar/ ./internal/triagem/ ./internal/processo/ && test -z "$(gofmt -l internal/cli internal/fechar internal/fabricar internal/triagem internal/processo)"')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

#### Ticket `TICK-05.2` — Fechar com build, espinha e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-4.md#AC-NF.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && bin/legoloop.exe espinha verificar && go vet ./...')`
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
*Plano de execução fatiado com 14 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
