---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E02.1, AC-E02.2, AC-E02.3, AC-NF.1, AC-NF.2]
---

# 🗺️ PLAN: Fase 0 da adequação à DAG IR-First v5 (oráculo v5.3 e decisões)

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md](../specs/2026-12-10_SPEC_adequacao-dag-v5.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5.json)  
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
| **E01** | Épico E01 | 4 | `AC-E01.2`, `AC-E01.3`, `AC-E01.1`, `AC-E01.4`, `AC-E01.5` | `nano` |
| **E02** | Épico E02 | 1 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` | `nano` |
| **E03** | Épico E03 | 1 | `AC-NF.1`, `AC-NF.2` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-01.1` — Criar o pacote oraculo com VerificarOraculo, ErrArquivoAusente e ErrHashDivergente
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo/oraculo.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo/oraculo_test.go`
* **Outputs:** Artifacts `internal/dag/v5/oraculo/oraculo.go, internal/dag/v5/oraculo/oraculo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/v5/oraculo/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo/oraculo.go') && file_exists('internal/dag/v5/oraculo/oraculo_test.go')`
* **Spec Ref:** `AC-E01.2, AC-E01.3`

#### Ticket `TICK-01.2` — Copiar os 4 arquivos do oraculo v5.3 e fixar os 4 hashes em Esperado
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo/validate_dag_ir_v5.3.py, internal/dag/v5/oraculo/dag-ir-v5.3.schema.json, internal/dag/v5/oraculo/mandatory-rules.md, internal/dag/v5/oraculo/pipeline.dag.ir.v5.3.template.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo/oraculo_real_test.go`
* **Outputs:** Artifacts `internal/dag/v5/oraculo/oraculo_real_test.go, internal/dag/v5/oraculo/validate_dag_ir_v5.3.py, internal/dag/v5/oraculo/dag-ir-v5.3.schema.json, internal/dag/v5/oraculo/mandatory-rules.md, internal/dag/v5/oraculo/pipeline.dag.ir.v5.3.template.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOraculoReal ./internal/dag/v5/oraculo/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo/oraculo_real_test.go') && file_exists('internal/dag/v5/oraculo/validate_dag_ir_v5.3.py') && file_exists('internal/dag/v5/oraculo/dag-ir-v5.3.schema.json') && file_exists('internal/dag/v5/oraculo/mandatory-rules.md') && file_exists('internal/dag/v5/oraculo/pipeline.dag.ir.v5.3.template.json')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.3` — Espelhar o schema v5.3 em schemas/dag.v5.3.schema.json com o mesmo hash
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `schemas/dag.v5.3.schema.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo/schema_espelho_test.go`
* **Outputs:** Artifacts `schemas/dag.v5.3.schema.json, internal/dag/v5/oraculo/schema_espelho_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestSchemaEspelho ./internal/dag/v5/oraculo/...` · `go test -count=1 ./internal/gate/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('schemas/dag.v5.3.schema.json') && file_exists('internal/dag/v5/oraculo/schema_espelho_test.go')`
* **Spec Ref:** `AC-E01.4`

#### Ticket `TICK-01.4` — Registrar as excecoes de taxonomia do oraculo por arquivo e por termo
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `tools/taxlinter/exceptions.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-E01.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `tools/taxlinter/exceptions_oraculo_test.go`
* **Outputs:** Artifacts `tools/taxlinter/exceptions.go, tools/taxlinter/exceptions_oraculo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./tools/taxlinter/...` · `go run ./tools/taxlinter internal/dag/v5/oraculo`
* **Gate (DSL):** `exit_code == 0 && file_exists('tools/taxlinter/exceptions.go') && file_exists('tools/taxlinter/exceptions_oraculo_test.go')`
* **Spec Ref:** `AC-E01.5`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Provar por teste as contagens D=7, AJ=3, L=11 e I=14 na SPEC
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo/decisoes_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/v5/oraculo/decisoes_test.go`
* **Outputs:** Artifacts `internal/dag/v5/oraculo/decisoes_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestDecisoesRegistradas ./internal/dag/v5/oraculo/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo/decisoes_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Provar parser, runtime e dependencias intactos e fechar com build, vet e suite verdes
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.3","TICK-01.4","TICK-02.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `git diff --exit-code internal/dag/parse.go internal/dag/v2.go` · `git diff --exit-code go.mod go.sum` · `go build -o bin/legoloop.exe ./cmd/legoloop` · `go vet ./...` · `go test -count=1 ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-NF.1, AC-NF.2`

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
*Plano de execução fatiado com 6 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
