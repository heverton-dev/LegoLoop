---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-6
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-6]
covers: [AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E04.1, AC-E05.1, AC-E05.2, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-fase-6

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-6.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-6.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-6.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-6.json)  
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
| **E03** | Épico E03 | 1 | `AC-E03.1` | `nano` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `micro` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.2` | `micro` |
| **E09** | Épico E09 | 2 | `AC-NF.1`, `AC-NF.2`, `AC-NF.3` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline por hash do Studio legado e dos templates
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/testdata/baseline_f6.json, docs/templates/testdata/baseline_f6.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/baseline_f6_test.go`
* **Outputs:** Artifacts `internal/processo/baseline_f6_test.go, internal/processo/testdata/baseline_f6.json, docs/templates/baseline_f6_test.go, docs/templates/testdata/baseline_f6.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineF6 ./internal/processo/ ./docs/templates/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/baseline_f6_test.go') && file_exists('internal/processo/testdata/baseline_f6.json') && file_exists('docs/templates/baseline_f6_test.go') && file_exists('docs/templates/testdata/baseline_f6.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — Gerar TEMPLATE_DAG_V5.json do Processo de exemplo e validar
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/templates/TEMPLATE_DAG_V5.json, docs/templates/templates.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/v5_deriva_test.go`
* **Outputs:** Artifacts `docs/templates/v5_deriva_test.go, docs/templates/TEMPLATE_DAG_V5.json, docs/templates/templates.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTemplateDAGV5 ./docs/templates/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/templates/v5_deriva_test.go') && file_exists('docs/templates/TEMPLATE_DAG_V5.json') && file_exists('docs/templates/templates.go')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — Testes de taxonomia aceitam so o literal human_in_the_loop
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/templates/templates_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/templates_test.go`
* **Outputs:** Artifacts `docs/templates/templates_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestTaxonomia|TestTemplatesSemTermo" ./docs/templates/')`
* **Spec Ref:** `AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — DerivarStudio projeta o DAG v5 pelo major da versao
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/paridade_studio.go, internal/processo/paridade_studio_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/paridade_studio_v5_test.go`
* **Outputs:** Artifacts `internal/processo/paridade_studio.go, internal/processo/paridade_studio_v5.go, internal/processo/paridade_studio_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDerivarStudioV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/paridade_studio.go') && file_exists('internal/processo/paridade_studio_v5.go') && file_exists('internal/processo/paridade_studio_v5_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — ParidadeStudio pega deriva no DAG v5
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/paridade_studio.go, internal/processo/paridade_studio_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/paridade_studio_v5_test.go`
* **Outputs:** Artifacts `internal/processo/paridade_studio.go, internal/processo/paridade_studio_v5.go, internal/processo/paridade_studio_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestParidadeStudioV5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/paridade_studio.go') && file_exists('internal/processo/paridade_studio_v5.go') && file_exists('internal/processo/paridade_studio_v5_test.go')`
* **Spec Ref:** `AC-E02.2`

#### Ticket `TICK-02.3` — Provar que o Studio legado nao muda um byte
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/baseline_f6_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/baseline_f6_test.go`
* **Outputs:** Artifacts `internal/processo/baseline_f6_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestBaselineF6|TestParidadeStudio" ./internal/processo/')`
* **Spec Ref:** `AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Declarar schema_version nos 4 templates
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/templates/TEMPLATE_DAG_LEGOPRESS.json, docs/templates/TEMPLATE_DAG_VIDEOREA.json, docs/templates/TEMPLATE_ROUTE_LEGOPRESS.json, docs/templates/TEMPLATE_PIECE_LOOP.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/schema_version_test.go`
* **Outputs:** Artifacts `docs/templates/TEMPLATE_DAG_LEGOPRESS.json, docs/templates/TEMPLATE_DAG_VIDEOREA.json, docs/templates/TEMPLATE_ROUTE_LEGOPRESS.json, docs/templates/TEMPLATE_PIECE_LOOP.json, docs/templates/schema_version_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./docs/templates/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/templates/TEMPLATE_DAG_LEGOPRESS.json') && file_exists('docs/templates/TEMPLATE_DAG_VIDEOREA.json') && file_exists('docs/templates/TEMPLATE_ROUTE_LEGOPRESS.json') && file_exists('docs/templates/TEMPLATE_PIECE_LOOP.json') && file_exists('docs/templates/schema_version_test.go')`
* **Spec Ref:** `AC-E03.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Gerar TEMPLATE_ROUTE_V3.json e conferir com ConverterV5
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/templates/TEMPLATE_ROUTE_V3.json, docs/templates/templates.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/v5_deriva_test.go`
* **Outputs:** Artifacts `docs/templates/v5_deriva_test.go, docs/templates/TEMPLATE_ROUTE_V3.json, docs/templates/templates.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestTemplateRouteV3 ./docs/templates/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/templates/v5_deriva_test.go') && file_exists('docs/templates/TEMPLATE_ROUTE_V3.json') && file_exists('docs/templates/templates.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Atualizar AGENTS, skill, PIPELINE_CRIACAO e READMEs para o dialeto v5
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `AGENTS.md, skills/legoloop-fabricar/SKILL.md, PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md, docs/dags/README.md, docs/templates/README.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/docs_v5_test.go`
* **Outputs:** Artifacts `AGENTS.md, skills/legoloop-fabricar/SKILL.md, PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md, docs/dags/README.md, docs/templates/README.md, docs/templates/docs_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDocsDialetoV5 ./docs/templates/`
* **Gate (DSL):** `exit_code == 0 && file_exists('AGENTS.md') && file_exists('skills/legoloop-fabricar/SKILL.md') && file_exists('PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md') && file_exists('docs/dags/README.md') && file_exists('docs/templates/README.md') && file_exists('docs/templates/docs_v5_test.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Conferir o teto de AGENTS.md e o skillgate
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/templates/docs_v5_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-E05.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `docs/templates/docs_v5_test.go`
* **Outputs:** Artifacts `docs/templates/docs_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestAgentsTeto ./docs/templates/` · `go run ./tools/skillgate`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/templates/docs_v5_test.go')`
* **Spec Ref:** `AC-E05.2`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 09 — Épico E09

#### Ticket `TICK-09.1` — Provar nucleo intacto e gates mecanicos
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.2","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo, docs/templates` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/processo, docs/templates`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner internal/runtimev5 && go run ./tools/taxlinter internal/processo docs/templates && go run ./tools/funclen internal/processo && go run ./tools/funclen docs/templates && go vet ./internal/processo/ ./docs/templates/ && test -z "$(gofmt -l internal/processo docs/templates)"')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

#### Ticket `TICK-09.2` — Fechar com build, espinha e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-09.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md#AC-NF.3` · Context Artifacts `[]`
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
*Plano de execução fatiado com 12 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
