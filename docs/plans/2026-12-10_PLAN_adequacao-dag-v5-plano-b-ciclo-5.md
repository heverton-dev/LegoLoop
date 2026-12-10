---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-5
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5]
covers: []
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-5.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-5.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-5.json)  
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
| **E01** | Épico E01 | 6 | `AC-E00.1`, `AC-E00.2`, `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1` | `micro` |
| **E03** | Épico E03 | 2 | `AC-NF.1`, `AC-NF.2` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Baseline por hash: legado do piloto, 3 arquivos de estado, 52 v5 e backups
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/testdata/baseline_b3.txt` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/migrar/testdata/baseline_b3.txt`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/testdata/baseline_b3.txt')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-00.2` — Medicao: swap real, go test ./... em grupos, lista de vermelhos e reverter
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-fabricar` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E00.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-fabricar`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos/legoloop-fabricar')`
* **Spec Ref:** `AC-E00.2`

#### Ticket `TICK-01.1` — internal/dag e internal/artefato leem o piloto por Ler
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/legados_baseline_test.go, internal/dag/executor_repo_test.go, internal/artefato/padrao_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/dag/legados_baseline_test.go`
* **Outputs:** Artifacts `internal/dag/legados_baseline_test.go, internal/dag/executor_repo_test.go, internal/artefato/padrao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/ ./internal/artefato/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/legados_baseline_test.go') && file_exists('internal/dag/executor_repo_test.go') && file_exists('internal/artefato/padrao_test.go')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — internal/cli, internal/gate e internal/dagbruto aceitam o piloto trocado
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/legados_nivel_test.go, internal/gate/schemas_dir_test.go, internal/dagbruto/dagbruto_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/legados_nivel_test.go`
* **Outputs:** Artifacts `internal/cli/legados_nivel_test.go, internal/gate/schemas_dir_test.go, internal/dagbruto/dagbruto_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/gate/ ./internal/dagbruto/` · `go test -count=1 -run TestLegadosRecebemNivelSemMudarArquivo ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/legados_nivel_test.go') && file_exists('internal/gate/schemas_dir_test.go') && file_exists('internal/dagbruto/dagbruto_test.go')`
* **Spec Ref:** `AC-E01.2`

#### Ticket `TICK-01.3` — Auxiliar de dois estados do piloto, baselines B1 a B3, onda 0 e pequenos
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/piloto_estados_test.go, internal/migrar/baseline_b1_test.go, internal/migrar/baseline_b2_test.go, internal/migrar/baseline_b3_test.go, internal/migrar/onda_real_test.go, internal/migrar/pequenos_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/piloto_estados_test.go`
* **Outputs:** Artifacts `internal/migrar/piloto_estados_test.go, internal/migrar/baseline_b1_test.go, internal/migrar/baseline_b2_test.go, internal/migrar/baseline_b3_test.go, internal/migrar/onda_real_test.go, internal/migrar/pequenos_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 -run "TestBaseline|TestOndaZeroV5|TestPequenos|TestPilotoEstados" ./internal/migrar/')`
* **Spec Ref:** `AC-E01.3`

#### Ticket `TICK-01.4` — Demais testes de internal/migrar usam o auxiliar de dois estados
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.3"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/estado_piloto_test.go, internal/migrar/v5_swap_test.go, internal/migrar/paridade_v5_test.go, internal/migrar/sentinela_v5_test.go, internal/migrar/v5_fidelidade_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/estado_piloto_test.go`
* **Outputs:** Artifacts `internal/migrar/estado_piloto_test.go, internal/migrar/v5_swap_test.go, internal/migrar/paridade_v5_test.go, internal/migrar/sentinela_v5_test.go, internal/migrar/v5_fidelidade_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/estado_piloto_test.go') && file_exists('internal/migrar/v5_swap_test.go') && file_exists('internal/migrar/paridade_v5_test.go') && file_exists('internal/migrar/sentinela_v5_test.go') && file_exists('internal/migrar/v5_fidelidade_test.go')`
* **Spec Ref:** `AC-E01.4`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Swap permanente do piloto legoloop-fabricar com prova completa
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.4","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-fabricar` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-fabricar`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB3 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos/legoloop-fabricar')`
* **Spec Ref:** `AC-E02.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Gates de qualidade dos arquivos tocados
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag, internal/cli, internal/migrar` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag, internal/cli, internal/migrar`
* **Verificação (argv, sem shell):** `go vet ./internal/dag/ ./internal/cli/ ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag') && file_exists('internal/cli') && file_exists('internal/migrar')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-03.2` — Provar producao intacta e escrever o REPORT do ciclo 5
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-5.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-5.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-5.md`
* **Verificação (argv, sem shell):** `git diff --exit-code -- internal/runtimev5 internal/migrar/migrar.go`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-5.md')`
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
*Plano de execução fatiado com 9 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
