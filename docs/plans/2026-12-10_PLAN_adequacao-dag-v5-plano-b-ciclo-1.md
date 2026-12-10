---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-1
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1]
covers: []
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-1.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-1.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-1.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-1.json)  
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
| **E01** | Épico E01 | 3 | `AC-E00.1`, `AC-E01.1`, `AC-E01.2` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1` | `micro` |
| **E03** | Épico E03 | 2 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `micro` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.b` | `micro` |
| **E06** | Épico E06 | 1 | `AC-E06.1` | `micro` |
| **E07** | Épico E07 | 2 | `AC-NF.1`, `AC-NF.2` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Gravar o baseline por hash dos DAGs legados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/testdata/baseline_b1.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/baseline_b1_test.go`
* **Outputs:** Artifacts `internal/migrar/baseline_b1_test.go, internal/migrar/testdata/baseline_b1.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/baseline_b1_test.go') && file_exists('internal/migrar/testdata/baseline_b1.json')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — Inventario classifica DAGs por regra mecanica
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/inventario.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/inventario_test.go`
* **Outputs:** Artifacts `internal/migrar/inventario.go, internal/migrar/inventario_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestInventario ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/inventario.go') && file_exists('internal/migrar/inventario_test.go')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — Comando migrar-v5 inventario grava o JSON do acervo real
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `cmd/legoloop/migrar_v5.go, docs/reports/2026-12-10_INVENTARIO_DAG_V5.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `cmd/legoloop/migrar_v5_test.go`
* **Outputs:** Artifacts `cmd/legoloop/migrar_v5.go, cmd/legoloop/migrar_v5_test.go, docs/reports/2026-12-10_INVENTARIO_DAG_V5.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMigrarV5Inventario ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('cmd/legoloop/migrar_v5.go') && file_exists('cmd/legoloop/migrar_v5_test.go') && file_exists('docs/reports/2026-12-10_INVENTARIO_DAG_V5.json')`
* **Spec Ref:** `AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Tabela legacy_id para id valida e unica
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/ids.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/ids_test.go`
* **Outputs:** Artifacts `internal/migrar/ids.go, internal/migrar/ids_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestIDsV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/ids.go') && file_exists('internal/migrar/ids_test.go')`
* **Spec Ref:** `AC-E02.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Montador mapeia tipos legados e dependencias
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_monta.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_monta_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_monta.go, internal/migrar/v5_monta_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMontaV5Tipos ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_monta.go') && file_exists('internal/migrar/v5_monta_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Documento montado passa em v5.Decodificar
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_monta_doc.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_monta_doc_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_monta_doc.go, internal/migrar/v5_monta_doc_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMontaV5Documento ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_monta_doc.go') && file_exists('internal/migrar/v5_monta_doc_test.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Prova de cobertura de artefatos e gates
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_cobertura.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_cobertura_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_cobertura.go, internal/migrar/v5_cobertura_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestCoberturaV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_cobertura.go') && file_exists('internal/migrar/v5_cobertura_test.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Comando migrar-v5 slug em dry-run sem gravar
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `cmd/legoloop/migrar_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `cmd/legoloop/migrar_v5_dry_test.go`
* **Outputs:** Artifacts `cmd/legoloop/migrar_v5.go, cmd/legoloop/migrar_v5_dry_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMigrarV5DryRun ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('cmd/legoloop/migrar_v5.go') && file_exists('cmd/legoloop/migrar_v5_dry_test.go')`
* **Spec Ref:** `AC-E05.1`

#### Ticket `TICK-05.2` — Oraculo Python valida o v5 proposto de um piloto
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_oraculo.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E05.b` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_oraculo_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_oraculo.go, internal/migrar/v5_oraculo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOraculoV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_oraculo.go') && file_exists('internal/migrar/v5_oraculo_test.go')`
* **Spec Ref:** `AC-E05.b`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Medir o dry-run nos 75 processos e registrar
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.2","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/medida_real_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/medida_real_test.go`
* **Outputs:** Artifacts `internal/migrar/medida_real_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMedidaRealV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/medida_real_test.go')`
* **Spec Ref:** `AC-E06.1`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Gates de qualidade do codigo novo
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/migrar`
* **Verificação (argv, sem shell):** `go vet ./internal/migrar/ ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-07.2` — Provar nucleo intacto, baseline final e REPORT
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-1.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-1.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-1.md`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-1.md')`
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
*Plano de execução fatiado com 12 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
