---
id: PLAN-2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-10
status: DRAFT
date: 2026-12-11
schema_version: 2
upstream: [2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10]
covers: []
---

# 🗺️ PLAN: 2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10

> **Status:** Em Planejamento  
> **Data:** 2026-12-11  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-10.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-10.md)  
> **Referência da Especificação:** [docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md](../specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-10.json](../routes/2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-10.json)  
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
| **E01** | Épico E01 | 5 | `AC-F00.1`, `AC-F01.1`, `AC-F01.1`, `AC-F01.1`, `AC-F01.1` | `micro` |
| **E02** | Épico E02 | 2 | `AC-F02.1`, `AC-F02.1` | `micro` |
| **E03** | Épico E03 | 2 | `AC-F03.1`, `AC-F03.1` | `micro` |
| **E04** | Épico E04 | 2 | `AC-NF.1`, `AC-NF.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Referencia antes do ciclo 10 e lista dos nos agenticos do acervo
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/plans` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/plans`
* **Verificação (argv, sem shell):** `test -s C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/linters.c10.antes.txt`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/plans')`
* **Spec Ref:** `AC-F00.1`

#### Ticket `TICK-01.1` — Oraculo v5.4 em oraculo54 com Esperado e testes de integridade
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/oraculo54` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag/v5/oraculo54`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/v5/oraculo54/ ./internal/dag/v5/oraculo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/oraculo54')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.2` — Casos da suite linters-v5.4, expectativas e contagens, vermelhos pelo motivo certo
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5/testdata, internal/dag/v5` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag/v5/testdata, internal/dag/v5`
* **Verificação (argv, sem shell):** `test -f internal/dag/v5/testdata/casos/60_agentico_sem_linter.json` · `test -f internal/dag/v5/testdata/casos/66_agentico_sem_linter_em_5_3.json`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5/testdata') && file_exists('internal/dag/v5')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.3` — Cadastro linters.go, ErrV5A7, noAgentico e suporte a 5.4 no validador Go
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag/v5`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/v5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.4` — Paridade Python e teste de espelho do enum com o cadastro
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.3"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/v5` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag/v5`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/v5/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/v5')`
* **Spec Ref:** `AC-F01.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Gerador v5_gerar.go e v5_montar.go em 5.4 com deterministic_linters, e modelo
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.4","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/processo, docs/templates` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/processo, docs/templates`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/processo/ ./internal/dag/v5/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/processo') && file_exists('docs/templates')`
* **Spec Ref:** `AC-F02.1`

#### Ticket `TICK-02.2` — Regra em mandatory-rules.md do oraculo54 e no AGENTS.md
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `AGENTS.md, internal/dag/v5/oraculo54` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `AGENTS.md, internal/dag/v5/oraculo54`
* **Verificação (argv, sem shell):** `grep -q deterministic_linters AGENTS.md` · `grep -q deterministic_linters internal/dag/v5/oraculo54/mandatory-rules.md`
* **Gate (DSL):** `exit_code == 0 && file_exists('AGENTS.md') && file_exists('internal/dag/v5/oraculo54')`
* **Spec Ref:** `AC-F02.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Execucao do linter no runtime com bloqueio do no
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runtimev5` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/runtimev5`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/runtimev5/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runtimev5')`
* **Spec Ref:** `AC-F03.1`

#### Ticket `TICK-03.2` — Comando de auditoria dag linters --auditar
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-F03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli')`
* **Spec Ref:** `AC-F03.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Prova final: funclen, vet, gofmt, build, pacotes, espinha, hashes
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal`
* **Verificação (argv, sem shell):** `go run ./tools/funclen` · `go vet ./internal/dag/... ./internal/processo/ ./internal/runtimev5/` · `go build ./...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-04.2` — REPORT do ciclo 10 e processos intacto
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-10.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports`
* **Verificação (argv, sem shell):** `git diff --exit-code -- processos`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/reports')`
* **Spec Ref:** `AC-NF.1`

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
