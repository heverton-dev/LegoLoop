---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-fase-5
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-fase-5]
covers: [AC-E00.1, AC-E01.1, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-E06.1, AC-E07.1, AC-E08.1, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-fase-5

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-5.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-5.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-fase-5.json)  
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
| **E01** | Épico E01 | 2 | `AC-E00.1`, `AC-E01.1` | `micro` |
| **E02** | Épico E02 | 2 | `AC-E02.1`, `AC-E02.2` | `nano` |
| **E03** | Épico E03 | 2 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Épico E04 | 2 | `AC-E04.1`, `AC-E04.2` | `micro` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.2` | `nano` |
| **E06** | Épico E06 | 1 | `AC-E06.1` | `micro` |
| **E07** | Épico E07 | 1 | `AC-E07.1` | `nano` |
| **E08** | Épico E08 | 1 | `AC-E08.1` | `micro` |
| **E09** | Épico E09 | 2 | `AC-NF.1`, `AC-NF.2`, `AC-NF.3` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline por hash do gerador v5
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo/testdata/baseline_f5.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/processo/baseline_f5_test.go`
* **Outputs:** Artifacts `internal/processo/baseline_f5_test.go, internal/processo/testdata/baseline_f5.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineF5 ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo/baseline_f5_test.go') && file_exists('internal/processo/testdata/baseline_f5.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — runtimev5.ConferirOndas compara wave com a camada real
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/ondas_test.go`
* **Outputs:** Artifacts `internal/runtimev5/ondas.go, internal/runtimev5/ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestConferirOndas ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/ondas.go') && file_exists('internal/runtimev5/ondas_test.go')`
* **Spec Ref:** `AC-E01.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — ConferirOrcamento recusa orcamento zero em no agentico
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/orcamento.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/orcamento_test.go`
* **Outputs:** Artifacts `internal/runtimev5/orcamento.go, internal/runtimev5/orcamento_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOrcamentoZero ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/orcamento.go') && file_exists('internal/runtimev5/orcamento_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — ConferirOrcamento dispara o andon acima de max_input_tokens
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/orcamento.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/orcamento_test.go`
* **Outputs:** Artifacts `internal/runtimev5/orcamento.go, internal/runtimev5/orcamento_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOrcamentoAndon ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/orcamento.go') && file_exists('internal/runtimev5/orcamento_test.go')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — PromptHermetico e MontarPrompt sem historico pai
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/orchestrix/prompt_hermetico.go, internal/runtimev5/prompt.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/orchestrix/prompt_hermetico_test.go`
* **Outputs:** Artifacts `internal/orchestrix/prompt_hermetico.go, internal/orchestrix/prompt_hermetico_test.go, internal/runtimev5/prompt.go, internal/runtimev5/prompt_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestPromptHermetico ./internal/orchestrix/ ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/orchestrix/prompt_hermetico.go') && file_exists('internal/orchestrix/prompt_hermetico_test.go') && file_exists('internal/runtimev5/prompt.go') && file_exists('internal/runtimev5/prompt_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — MontarPrompt recusa politica aberta e entrada acima do limite
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/prompt.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/prompt_test.go`
* **Outputs:** Artifacts `internal/runtimev5/prompt.go, internal/runtimev5/prompt_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestPromptRecusa ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/prompt.go') && file_exists('internal/runtimev5/prompt_test.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Chave de idempotencia estavel e sensivel a cada campo
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/idempotencia.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/idempotencia_test.go`
* **Outputs:** Artifacts `internal/runtimev5/idempotencia.go, internal/runtimev5/idempotencia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestChave ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/idempotencia.go') && file_exists('internal/runtimev5/idempotencia_test.go')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-04.2` — Armazem SQLite WAL bloqueia a repeticao, inclusive em corrida
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/armazem.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/armazem_test.go`
* **Outputs:** Artifacts `internal/runtimev5/armazem.go, internal/runtimev5/armazem_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestArmazem ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/armazem.go') && file_exists('internal/runtimev5/armazem_test.go')`
* **Spec Ref:** `AC-E04.2`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — No hash_pinned exige aprovacao
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.2","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/aprovacao.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/aprovacao_test.go`
* **Outputs:** Artifacts `internal/runtimev5/aprovacao.go, internal/runtimev5/aprovacao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestAprovacaoExige ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/aprovacao.go') && file_exists('internal/runtimev5/aprovacao_test.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Alterar o no invalida a aprovacao
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/aprovacao.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E05.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/aprovacao_test.go`
* **Outputs:** Artifacts `internal/runtimev5/aprovacao.go, internal/runtimev5/aprovacao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestAprovacaoHash ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/aprovacao.go') && file_exists('internal/runtimev5/aprovacao_test.go')`
* **Spec Ref:** `AC-E05.2`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Disjuntor e Espera com jitter deterministico
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.2","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/disjuntor.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/disjuntor_test.go`
* **Outputs:** Artifacts `internal/runtimev5/disjuntor.go, internal/runtimev5/disjuntor_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestDisjuntor|TestEspera" ./internal/runtimev5/')`
* **Spec Ref:** `AC-E06.1`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Auditoria JSONL com trace_id e span_id por no
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/auditoria.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/auditoria_test.go`
* **Outputs:** Artifacts `internal/runtimev5/auditoria.go, internal/runtimev5/auditoria_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestAuditoria ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/auditoria.go') && file_exists('internal/runtimev5/auditoria_test.go')`
* **Spec Ref:** `AC-E07.1`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-08.1` — Vinculos expoe o status e todo implemented aponta teste verde
* **Iniciativa:** `nenhum` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/vinculos.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-E08.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runtimev5/vinculos_test.go`
* **Outputs:** Artifacts `internal/runtimev5/vinculos.go, internal/runtimev5/vinculos_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestVinculos ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5/vinculos.go') && file_exists('internal/runtimev5/vinculos_test.go')`
* **Spec Ref:** `AC-E08.1`

### 🛑 STOP-GATE HUMANO (`SG-E08`)
* **Gate (DSL):** `prompt('Evidências do Épico 08 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 09 — Épico E09

#### Ticket `TICK-09.1` — Gates mecanicos, sem toque no nucleo e sem referencia v5.2
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-08.1","SG-E08"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5/vinculos.go, internal/orchestrix/prompt_hermetico.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/runtimev5/vinculos.go, internal/orchestrix/prompt_hermetico.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner && go run ./tools/taxlinter internal/runtimev5 internal/orchestrix internal/processo && go run ./tools/funclen internal/runtimev5 && go run ./tools/funclen internal/orchestrix && go vet ./internal/runtimev5/ ./internal/orchestrix/ ./internal/processo/ && test -z "$(gofmt -l internal/runtimev5 internal/orchestrix internal/processo)"')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

#### Ticket `TICK-09.2` — Fechar com build, espinha e suite global verde
* **Iniciativa:** `nenhum` | **Épico:** `E09` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-09.1","SG-E08"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-5.md#AC-NF.3` · Context Artifacts `[]`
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
*Plano de execução fatiado com 15 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
