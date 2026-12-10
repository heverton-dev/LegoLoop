---
id: PLAN-2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-2
status: DRAFT
date: 2026-12-10
schema_version: 2
upstream: [2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2]
covers: []
---

# 🗺️ PLAN: 2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2

> **Status:** Em Planejamento  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-2.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-2.md)  
> **Referência da Especificação:** [docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md](../specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-2.json](../routes/2026-12-10_ROUTE_adequacao-dag-v5-plano-b-ciclo-2.json)  
> **Template:** TEMPLATE_PLAN.md v2.2.0 (espelha TEMPLATE_ROUTE.json v2.2.0)  

---

## 1. Estratégia de Execução & Governança de Loteamento

* **Engine:** `orchestrix_hermetic` (execução isolada por Peça, sem context bloat)
* **Nível de Supervisão:** `micro`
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
| **E02** | Épico E02 | 2 | `AC-E02.2`, `AC-E02.1` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E03.1` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `nano` |
| **E05** | Épico E05 | 1 | `AC-E05.1` | `micro` |
| **E06** | Épico E06 | 1 | `AC-E06.1` | `micro` |
| **E07** | Épico E07 | 2 | `AC-NF.1`, `AC-NF.2` | `nano` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Baseline por hash dos DAGs e dos arquivos de estado
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/testdata/baseline_b2.txt` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/baseline_b2_test.go`
* **Outputs:** Artifacts `internal/migrar/baseline_b2_test.go, internal/migrar/testdata/baseline_b2.txt`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB2 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/baseline_b2_test.go') && file_exists('internal/migrar/testdata/baseline_b2.txt')`
* **Spec Ref:** `AC-E00.1`

#### Ticket `TICK-01.1` — Selecao do piloto e da onda 1 por regra mecanica
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_ondas.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_ondas_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_ondas.go, internal/migrar/v5_ondas_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndasV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_ondas.go') && file_exists('internal/migrar/v5_ondas_test.go')`
* **Spec Ref:** `AC-E01.1`

### 🛑 STOP-GATE HUMANO (`SG-01.1`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-01.1 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Gravacao ao lado idempotente e sem sobrescrever
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["SG-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/v5_grava.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/v5_grava_test.go`
* **Outputs:** Artifacts `internal/migrar/v5_grava.go, internal/migrar/v5_grava_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestGravaV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/v5_grava.go') && file_exists('internal/migrar/v5_grava_test.go')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-02.1`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-02.1 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

#### Ticket `TICK-02.2` — Comando migrar-v5 com gravar e subcomando onda
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["SG-02.1","SG-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `cmd/legoloop/migrar_v5.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `cmd/legoloop/migrar_v5_grava_test.go`
* **Outputs:** Artifacts `cmd/legoloop/migrar_v5.go, cmd/legoloop/migrar_v5_grava_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestMigrarV5Grava ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('cmd/legoloop/migrar_v5.go') && file_exists('cmd/legoloop/migrar_v5_grava_test.go')`
* **Spec Ref:** `AC-E02.1`

### 🛑 STOP-GATE HUMANO (`SG-02.2`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-02.2 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Lista de excecao dos reprovados com motivo
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["SG-02.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_EXCECAO_DAG_V5.json` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/excecao_test.go`
* **Outputs:** Artifacts `internal/migrar/excecao_test.go, docs/reports/2026-12-10_EXCECAO_DAG_V5.json`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestExcecaoV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/excecao_test.go') && file_exists('docs/reports/2026-12-10_EXCECAO_DAG_V5.json')`
* **Spec Ref:** `AC-E03.1`

### 🛑 STOP-GATE HUMANO (`SG-03.1`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-03.1 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Sentinela do bloqueio do swap
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["SG-03.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/sentinela_v5_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/sentinela_v5_test.go`
* **Outputs:** Artifacts `internal/migrar/sentinela_v5_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestSentinelaV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/sentinela_v5_test.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Onda 0: gravar e provar o piloto
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/onda_real_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/onda_real_test.go`
* **Outputs:** Artifacts `internal/migrar/onda_real_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndaZeroV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/onda_real_test.go')`
* **Spec Ref:** `AC-E05.1`

### 🛑 STOP-GATE HUMANO (`SG-05.1`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-05.1 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-06.1` — Onda 1: gravar e provar os 31 Processos
* **Iniciativa:** `nenhum` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["SG-05.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar/onda_real_test.go` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/migrar/onda_real_test.go`
* **Outputs:** Artifacts `internal/migrar/onda_real_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestOndaUmV5 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar/onda_real_test.go')`
* **Spec Ref:** `AC-E06.1`

### 🛑 STOP-GATE HUMANO (`SG-06.1`)
* **Gate (DSL):** `prompt('Evidências do ticket TICK-06.1 aprovadas? Autoriza prosseguir?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-07.1` — Gates de qualidade do codigo novo
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["SG-06.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/migrar, cmd/legoloop` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/migrar, cmd/legoloop`
* **Verificação (argv, sem shell):** `go vet ./internal/migrar/ ./cmd/legoloop/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/migrar') && file_exists('cmd/legoloop')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-07.2` — Provar nucleo intacto, baseline final e REPORT
* **Iniciativa:** `nenhum` | **Épico:** `E07` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-07.1","SG-06.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-2.md` · Spec Anchor `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-plano-b-ciclo-2.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-2.md`
* **Verificação (argv, sem shell):** `go test -count=1 -run TestBaselineB2 ./internal/migrar/`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports/2026-12-10_REPORT_adequacao-dag-v5-plano-b-ciclo-2.md')`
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
*Plano de execução fatiado com 10 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
