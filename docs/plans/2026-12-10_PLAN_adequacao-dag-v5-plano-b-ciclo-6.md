---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-6
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6]
covers: []
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-6.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-6.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-6.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-6.json)  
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
| **E01** | Épico E01 | 7 | `AC-F00.1`, `AC-F00.2`, `AC-F01.1`, `AC-F01.1`, `AC-F01.1`, `AC-F01.1`, `AC-F01.1` | `micro` |
| **E02** | Épico E02 | 3 | `AC-F02.1`, `AC-F02.2`, `AC-F02.3` | `micro` |
| **E03** | Épico E03 | 2 | `AC-NF.1`, `AC-F03.1` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Hash de referencia dos 75 Processos antes de qualquer swap
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/testdata/baseline_b3.txt` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/migrar/testdata/baseline_b3.txt`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/testdata/baseline_b3.txt')`
* **Spec Ref:** `AC-F00.1`

#### Ticket `TICK-00.2` — Medicao com os 51 trocados e lista de testes vermelhos por pacote
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F00.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos')`
* **Spec Ref:** `AC-F00.2`

#### Ticket `TICK-01.1` — internal/cli: 9 testes leem os DAGs nos dois estados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.2` — internal/studioapps e internal/artefato leem os DAGs nos dois estados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioapps, internal/artefato` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/studioapps, internal/artefato`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioapps/ ./internal/artefato/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioapps') && file_exists('internal/artefato')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.3` — internal/espinha, internal/golden e internal/processo nos dois estados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/espinha, internal/golden, internal/processo` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/espinha, internal/golden, internal/processo`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/espinha/ ./internal/golden/ ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/espinha') && file_exists('internal/golden') && file_exists('internal/processo')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.4` — Gravar o v5 e os ids do legoloop-dossie-pdf (Processo novo, incluido no ciclo por decisao do usuario)
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.3"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-dossie-pdf` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-dossie-pdf`
* **Verificação (argv, sem shell):** `test -f processos/legoloop-dossie-pdf/pipeline.dag.v5.json` · `test -f processos/legoloop-dossie-pdf/ids.v5.json`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos/legoloop-dossie-pdf')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.5` — internal/migrar: testes e baselines B1 a B3 para 53 Processos gravados, nos dois estados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.4"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/migrar`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar')`
* **Spec Ref:** `AC-F01.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Lote onda 1: swap dos Processos da onda 1 com prova
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.5","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos')`
* **Spec Ref:** `AC-F02.1`

#### Ticket `TICK-02.2` — Lote onda 2: swap dos Processos da onda 2 com prova
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos')`
* **Spec Ref:** `AC-F02.2`

#### Ticket `TICK-02.3` — Lote onda 3: swap dos Processos da onda 3 com prova
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F02.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos')`
* **Spec Ref:** `AC-F02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — vet, gofmt, funclen e build nos arquivos tocados
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli, internal/studioapps, internal/artefato, internal/espinha, internal/golden, internal/processo` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli, internal/studioapps, internal/artefato, internal/espinha, internal/golden, internal/processo`
* **Verificação (argv, sem shell):** `go vet ./internal/cli/ ./internal/studioapps/ ./internal/artefato/ ./internal/espinha/ ./internal/golden/ ./internal/processo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli') && file_exists('internal/studioapps') && file_exists('internal/artefato') && file_exists('internal/espinha') && file_exists('internal/golden') && file_exists('internal/processo')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-03.2` — REPORT do ciclo 6 e producao intacta
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-6.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-6.md#AC-F03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-6.md`
* **Verificação (argv, sem shell):** `git diff --exit-code -- internal/runtimev5 internal/migrar/migrar.go`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-6.md')`
* **Spec Ref:** `AC-F03.1`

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
