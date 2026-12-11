---
id: PLAN-2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-8
status: DRAFT
date: 2026-12-11
schema_version: 2
upstream: [2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8]
covers: []
---

# 🗺️ PLAN: 2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8

> **Status:** Em Planejamento  
> **Data:** 2026-12-11  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-8.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-8.md)  
> **Referência da Especificação:** [docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md](../specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-8.json](../routes/2026-12-11_ROUTE_adequacao-dag-v5-plano-b-ciclo-8.json)  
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
| **E01** | Épico E01 | 3 | `AC-F00.1`, `AC-F01.1`, `AC-F01.1` | `micro` |
| **E02** | Épico E02 | 3 | `AC-F02.1`, `AC-F03.1`, `AC-F03.1` | `micro` |
| **E03** | Épico E03 | 1 | `AC-F04.1` | `micro` |
| **E04** | Épico E04 | 2 | `AC-NF.1`, `AC-NF.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-00.1` — Hash de referencia de processos/ antes do ciclo
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/plans` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F00.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/plans`
* **Verificação (argv, sem shell):** `test -s C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/hashes-processos.c8.antes.txt`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/plans')`
* **Spec Ref:** `AC-F00.1`

#### Ticket `TICK-01.1` — Testes Go vermelhos: filtro de insumo de dossie e guarda contra filtro frouxo
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-00.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag, tools/route2dag` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag, tools/route2dag`
* **Verificação (argv, sem shell):** `! go test -count=1 ./internal/dag/ ./tools/route2dag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag') && file_exists('tools/route2dag')`
* **Spec Ref:** `AC-F01.1`

#### Ticket `TICK-01.2` — Teste Python vermelho do adaptador v5 do skill
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-dossie-pdf/scripts` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-dossie-pdf/scripts`
* **Verificação (argv, sem shell):** `! python -I skills/legoloop-dossie-pdf/scripts/teste_dag_v5.py`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-dossie-pdf/scripts')`
* **Spec Ref:** `AC-F01.1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-02.1` — Filtro ehInsumoDeDossie nos dois testes Go
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag, tools/route2dag` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag, tools/route2dag`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/ ./tools/route2dag/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag') && file_exists('tools/route2dag')`
* **Spec Ref:** `AC-F02.1`

#### Ticket `TICK-02.2` — dag_v5.py e uso nos dois scripts do skill
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-dossie-pdf/scripts` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-dossie-pdf/scripts`
* **Verificação (argv, sem shell):** `python -I skills/legoloop-dossie-pdf/scripts/teste_dag_v5.py --acervo processos`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-dossie-pdf/scripts')`
* **Spec Ref:** `AC-F03.1`

#### Ticket `TICK-02.3` — SKILL.md e layout.md dizem que o skill aceita DAG v5
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-dossie-pdf` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-dossie-pdf`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: grep -q "v5" skills/legoloop-dossie-pdf/SKILL.md && test -z "$(grep -n "pipe[l]ine.dag" skills/legoloop-dossie-pdf/SKILL.md skills/legoloop-dossie-pdf/referencias/layout.md)"')`
* **Spec Ref:** `AC-F03.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-03.1` — Tres provas de ponta a ponta do skill e conferencia do acervo
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.3","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-dossie-pdf` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-F04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-dossie-pdf`
* **Verificação (argv, sem shell):** `test -s C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/dossie-c8/a.pdf` · `test -s C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/dossie-c8/b.pdf` · `test -s C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/dossie-c8/c.pdf`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-dossie-pdf')`
* **Spec Ref:** `AC-F04.1`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — vet, gofmt, funclen, build e os 102 pacotes
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag, tools/route2dag` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag, tools/route2dag`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go vet ./internal/dag/ ./tools/route2dag/ && test -z "$(gofmt -l internal/dag tools/route2dag)" && go build ./...')`
* **Spec Ref:** `AC-NF.1`

#### Ticket `TICK-04.2` — REPORT do ciclo 8 e codigo protegido intacto
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/reports` · Spec Anchor `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/reports`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: git diff --exit-code -- internal/runtimev5 internal/migrar/migrar.go && test -z "$(git diff --name-only -- processos | grep -v "^processos/legoloop-dossie-pdf/")" && test -z "$(git diff --name-only -- internal/dag tools/route2dag | grep -v "_test.go$")"')`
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
*Plano de execução fatiado com 9 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
