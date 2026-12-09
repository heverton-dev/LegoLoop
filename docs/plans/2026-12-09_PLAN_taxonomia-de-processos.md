---
id: PLAN-2026-12-09_ROUTE_taxonomia-de-processos
status: APPROVED
date: 2026-12-09
schema_version: 2
upstream: [2026-12-09_SPEC_taxonomia-de-processos]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E02.6, AC-E02.7, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-E05.3, AC-E06.1, AC-E06.2, AC-E06.3, AC-NF.1]
---

# 🗺️ PLAN: Taxonomia de Processos por Composição (campo `nivel`)

> **Status:** Em Planejamento  
> **Data:** 2026-12-09  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-09_INTENT_taxonomia-de-processos.md](../intents/2026-12-09_INTENT_taxonomia-de-processos.md)  
> **Referência da Especificação:** [docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md](../specs/2026-12-09_SPEC_taxonomia-de-processos.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-09_ROUTE_taxonomia-de-processos.json](../routes/2026-12-09_ROUTE_taxonomia-de-processos.json)  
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
| **E01** | Épico E01 | 1 | `AC-E05.1`, `AC-E05.2`, `AC-E05.3` | `nano` |
| **E02** | Épico E02 | 2 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4` | `micro` |
| **E03** | Épico E03 | 3 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4`, `AC-E02.7`, `AC-E02.5`, `AC-E02.6`, `AC-NF.1` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E04.1`, `AC-E04.2` | `micro` |
| **E06** | Épico E06 | 2 | `AC-E06.1`, `AC-E06.2`, `AC-E06.3` | `micro` |
| **E07** | Épico E07 | 1 | `AC-E01.1`, `AC-E02.1`, `AC-E03.1`, `AC-E04.1`, `AC-E05.1`, `AC-E06.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-01.1` — Corrigir o dicionario canonico: termo Nivel com os cinco valores e sair de macro da lista proibida de Skill
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/taxonomy/dictionary.json` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/taxonomy/taxonomy_test.go`
* **Outputs:** Artifacts `internal/taxonomy/dictionary.json, internal/taxonomy/taxonomy_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/taxonomy/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/taxonomy/dictionary.json') && file_exists('internal/taxonomy/taxonomy_test.go')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.3`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Aceitar o campo opcional nivel no DAG e rejeitar valor desconhecido no Parse estrito
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/types.go, internal/dag/nivel.go, internal/dag/parse.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/nivel_test.go`
* **Outputs:** Artifacts `internal/dag/types.go, internal/dag/nivel.go, internal/dag/parse.go, internal/dag/nivel_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/types.go') && file_exists('internal/dag/nivel.go') && file_exists('internal/dag/parse.go') && file_exists('internal/dag/nivel_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2, AC-E01.3`

#### Ticket `TICK-02.2` — Propagar o campo nivel pelo parseSubDAG e pelo studiodoc ate o DAG filho
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/orchestrix/subloop.go, internal/studiodoc/types.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/orchestrix/subloop_nivel_test.go`
* **Outputs:** Artifacts `internal/orchestrix/subloop.go, internal/studiodoc/types.go, internal/orchestrix/subloop_nivel_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/orchestrix/... ./internal/studiodoc/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/orchestrix/subloop.go') && file_exists('internal/studiodoc/types.go') && file_exists('internal/orchestrix/subloop_nivel_test.go')`
* **Spec Ref:** `AC-E01.4`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Calcular o nivel pela composicao com resolvedor injetado, de NANO ate MEGA
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/nivel.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/nivel_calculo_test.go`
* **Outputs:** Artifacts `internal/dag/nivel.go, internal/dag/nivel_calculo_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/nivel.go') && file_exists('internal/dag/nivel_calculo_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.7`

#### Ticket `TICK-03.2` — Tratar ref nao resolvida e ciclo de composicao com erro tipado, sem panico
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/nivel.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E02.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/nivel_erros_test.go`
* **Outputs:** Artifacts `internal/dag/nivel.go, internal/dag/nivel_erros_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/nivel.go') && file_exists('internal/dag/nivel_erros_test.go')`
* **Spec Ref:** `AC-E02.5, AC-E02.6`

#### Ticket `TICK-03.3` — Contar etapas folha, mapear faixas e medir o desempenho com 1000 nos
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/nivel.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/nivel_etapas_test.go`
* **Outputs:** Artifacts `internal/dag/nivel.go, internal/dag/nivel_etapas_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/nivel.go') && file_exists('internal/dag/nivel_etapas_test.go')`
* **Spec Ref:** `AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Imprimir nivel e avisos de divergencia e de faixa no legoloop validate, com exit 0
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.3","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/cli.go, internal/cli/validate_nivel.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/validate_nivel_test.go`
* **Outputs:** Artifacts `internal/cli/cli.go, internal/cli/validate_nivel.go, internal/cli/validate_nivel_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/cli/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/cli.go') && file_exists('internal/cli/validate_nivel.go') && file_exists('internal/cli/validate_nivel_test.go')`
* **Spec Ref:** `AC-E03.1, AC-E03.2, AC-E03.3`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Provar que os 75 DAGs legados recebem nivel sem mudar o SHA-256 de nenhum arquivo
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/legados_nivel_test.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/legados_nivel_test.go`
* **Outputs:** Artifacts `internal/cli/legados_nivel_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/cli/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/legados_nivel_test.go')`
* **Spec Ref:** `AC-E04.1, AC-E04.2`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Inferir o nivel proposto na entrevista do fabricar e gravar nivel_proposto no plano
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.3","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fabricar/nivel.go, internal/fabricar/natureza.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fabricar/nivel_test.go`
* **Outputs:** Artifacts `internal/fabricar/nivel.go, internal/fabricar/natureza.go, internal/fabricar/nivel_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/fabricar/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fabricar/nivel.go') && file_exists('internal/fabricar/natureza.go') && file_exists('internal/fabricar/nivel_test.go')`
* **Spec Ref:** `AC-E06.1`

#### Ticket `TICK-06.2` — Mostrar proposto e calculado no stop-gate e gravar sempre o calculado quando divergem
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-06.1","TICK-04.1","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/fabricar/nivel_stopgate.go` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E06.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/fabricar/nivel_stopgate_test.go`
* **Outputs:** Artifacts `internal/fabricar/nivel_stopgate.go, internal/fabricar/nivel_stopgate_test.go`
* **Verificação (argv, sem shell):** `go test ./internal/fabricar/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/fabricar/nivel_stopgate.go') && file_exists('internal/fabricar/nivel_stopgate_test.go')`
* **Spec Ref:** `AC-E06.2, AC-E06.3`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Fechar com build fresco, go vet e suite global verdes
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-05.1","TICK-06.2","TICK-02.2","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `go build -o bin/legoloop.exe ./cmd/legoloop` · `go vet ./...` · `go test ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-E01.1, AC-E02.1, AC-E03.1, AC-E04.1, AC-E05.1, AC-E06.1`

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
*Plano de execução fatiado com 11 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
