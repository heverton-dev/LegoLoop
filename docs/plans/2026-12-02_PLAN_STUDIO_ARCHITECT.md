---
id: PLAN-2026-12-02_ROUTE_STUDIO_ARCHITECT
status: DRAFT
date: 2026-12-02
schema_version: 2
upstream: [2026-12-02_SPEC_STUDIO_ARCHITECT]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4]
---

# 🗺️ PLAN: 2026-12-02_SPEC_STUDIO_ARCHITECT

> **Status:** Em Planejamento  
> **Data:** 2026-12-02  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_STUDIO_ARCHITECT.md](../intents/2026-12-02_INTENT_STUDIO_ARCHITECT.md)  
> **Referência da Especificação:** [docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md](../specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-02_ROUTE_STUDIO_ARCHITECT.json](../routes/2026-12-02_ROUTE_STUDIO_ARCHITECT.json)  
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
| **E01** | Épico E01 | 1 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E03.1`, `AC-E03.2`, `AC-E03.3` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1` | `micro` |
| **E05** | Épico E05 | 2 | `AC-E05.1`, `AC-E05.2`, `AC-E05.3`, `AC-E05.4` | `micro` |
| **E06** | Épico E06 | 2 | `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SA-01` — Contratos e n01 classificar o porte com motor por tier, slug taxonomico e carga lazy por no
* **Iniciativa:** `SA` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/types.go, internal/studioarchitect/classificar.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/classificar_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/types.go, internal/studioarchitect/classificar.go, internal/studioarchitect/classificar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/types.go') && file_exists('internal/studioarchitect/classificar.go') && file_exists('internal/studioarchitect/classificar_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2, AC-E01.3`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SA-02` — Gate determinístico do n02: 4 secoes da especificacao, aprovacao humana registrada e matriz de rastreabilidade em refatoracao legada
* **Iniciativa:** `SA` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/especificacao.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/especificacao_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/especificacao.go, internal/studioarchitect/especificacao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/especificacao.go') && file_exists('internal/studioarchitect/especificacao_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SA-03` — n03 fundacao: embutir os 5 templates, parametrizar por slug, recusar sobrescrita e respeitar a jaula de escrita
* **Iniciativa:** `SA` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/fundar.go, internal/studioarchitect/templates/AGENTS.md, internal/studioarchitect/templates/docker-stack.yml, internal/studioarchitect/templates/studio-app.json, internal/studioarchitect/templates/tokens.css` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/fundar_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/fundar.go, internal/studioarchitect/fundar_test.go, internal/studioarchitect/templates/AGENTS.md, internal/studioarchitect/templates/arch_test.go, internal/studioarchitect/templates/docker-stack.yml, internal/studioarchitect/templates/studio-app.json, internal/studioarchitect/templates/tokens.css`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/fundar.go') && file_exists('internal/studioarchitect/fundar_test.go') && file_exists('internal/studioarchitect/templates/AGENTS.md') && file_exists('internal/studioarchitect/templates/arch_test.go') && file_exists('internal/studioarchitect/templates/docker-stack.yml') && file_exists('internal/studioarchitect/templates/studio-app.json') && file_exists('internal/studioarchitect/templates/tokens.css')`
* **Spec Ref:** `AC-E03.1, AC-E03.2, AC-E03.3`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SA-04` — Gate determinístico do n04: go vet, go test -race e arch_test verdes por fatia, com executor injetavel e timeout
* **Iniciativa:** `SA` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/executor.go, internal/studioarchitect/fatia.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/fatia_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/executor.go, internal/studioarchitect/fatia.go, internal/studioarchitect/fatia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/executor.go') && file_exists('internal/studioarchitect/fatia.go') && file_exists('internal/studioarchitect/fatia_test.go')`
* **Spec Ref:** `AC-E04.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-SA-05` — n05 Quality Gate: checks binarios do AC-GATE-001, govulncheck falha fechado e check visual declarado
* **Iniciativa:** `SA` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-04","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/gate.go, internal/studioarchitect/gate_web.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/gate_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/gate.go, internal/studioarchitect/gate_web.go, internal/studioarchitect/gate_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/gate.go') && file_exists('internal/studioarchitect/gate_web.go') && file_exists('internal/studioarchitect/gate_test.go')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.3`

#### Ticket `TICK-SA-06` — n05 empacotar studio-slug.zip sem pasta wrapper, sem arquivo proibido e com gate.json aprovado
* **Iniciativa:** `SA` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-05","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studioarchitect/empacotar.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E05.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studioarchitect/empacotar_test.go`
* **Outputs:** Artifacts `internal/studioarchitect/empacotar.go, internal/studioarchitect/empacotar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioarchitect/` · `go vet ./internal/studioarchitect/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studioarchitect/empacotar.go') && file_exists('internal/studioarchitect/empacotar_test.go')`
* **Spec Ref:** `AC-E05.4`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-SA-07` — Subcomando legoloop studio-architect, DAG de 5 nos, skill com referencias e templates e anticorpos iniciais
* **Iniciativa:** `SA` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-06","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/studio_architect.go, processos/legoloop-studio-architect/pipeline.dag.json, processos/legoloop-studio-architect/anticorpos.json, skills/legoloop-studio-architect/SKILL.md, skills/legoloop-studio-architect/references/antibodies-and-gates.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/studio_architect_test.go`
* **Outputs:** Artifacts `internal/cli/studio_architect.go, internal/cli/studio_architect_test.go, processos/legoloop-studio-architect/pipeline.dag.json, processos/legoloop-studio-architect/anticorpos.json, skills/legoloop-studio-architect/SKILL.md, skills/legoloop-studio-architect/references/antibodies-and-gates.md`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studioarchitect/ ./internal/cli/` · `go build -o bin/legoloop.exe ./cmd/legoloop` · `legoloop validate processos/legoloop-studio-architect/pipeline.dag.json`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/studio_architect.go') && file_exists('internal/cli/studio_architect_test.go') && file_exists('processos/legoloop-studio-architect/pipeline.dag.json') && file_exists('processos/legoloop-studio-architect/anticorpos.json') && file_exists('skills/legoloop-studio-architect/SKILL.md') && file_exists('skills/legoloop-studio-architect/references/antibodies-and-gates.md')`
* **Spec Ref:** `AC-E06.1, AC-E06.2, AC-E06.3`

#### Ticket `TICK-SA-08` — Fechamento canonico em 9 etapas com legoloop fechar
* **Iniciativa:** `SA` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SA-07","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/PROCESSOS_CANONIZADOS.md, docs/manuals/2026-12-02_MANUAL_STUDIO_ARCHITECT.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md#AC-E06.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/PROCESSOS_CANONIZADOS.md, docs/manuals/2026-12-02_MANUAL_STUDIO_ARCHITECT.md`
* **Verificação (argv, sem shell):** `legoloop fechar legoloop-studio-architect --dry-run --json`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/PROCESSOS_CANONIZADOS.md') && file_exists('docs/manuals/2026-12-02_MANUAL_STUDIO_ARCHITECT.md')`
* **Spec Ref:** `AC-E06.4`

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
*Plano de execução fatiado com 8 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
