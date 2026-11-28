---
id: PLAN-ROUTE
status: DRAFT
date: 2026-11-28
schema_version: 2
upstream: [SPEC]
covers: [AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5, AC-E07.6, AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E01.6, AC-E01.7, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E03.5, AC-E03.6, AC-E03.7, AC-E03.8, AC-E03.9, AC-E03.10, AC-E03.11, AC-E04.1, AC-E04.2, AC-E04.3, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E06.1, AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4, AC-NF.5, AC-NF.6]
---

# 🗺️ PLAN: SPEC

> **Status:** Em Planejamento  
> **Data:** 2026-11-28  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-11-28_INTENT_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md](../intents/2026-11-28_INTENT_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md)  
> **Referência da Especificação:** [docs/specs/SPEC.md](../specs/SPEC.md)  
> **Espelho Executável JSON:** [docs/routes/ROUTE.json](../routes/ROUTE.json)  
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
| **E07** | Épico E07 | 2 | `AC-E07.1`, `AC-E07.2`, `AC-E07.3`, `AC-E07.4`, `AC-E07.6`, `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E03.4`, `AC-E03.5`, `AC-E03.6`, `AC-E03.7`, `AC-E03.8`, `AC-E03.10`, `AC-E07.5` | `micro` |
| **E01** | Épico E01 | 15 | `AC-E01.2`, `AC-E01.3`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.4`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.5`, `AC-E01.7`, `AC-E01.1`, `AC-E01.6`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7`, `AC-E01.1`, `AC-E01.7` | `micro` |
| **E02** | Épico E02 | 5 | `AC-E02.1`, `AC-E02.1`, `AC-E02.1`, `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4` | `micro` |
| **E03** | Épico E03 | 2 | `AC-E03.9`, `AC-E03.11` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.1`, `AC-E05.2`, `AC-E05.3`, `AC-E05.4`, `AC-E05.5` | `micro` |
| **E06** | Épico E06 | 1 | `AC-E06.1` | `nano` |
| **E08** | Épico E08 | 1 | `AC-NF.1`, `AC-NF.2`, `AC-NF.3`, `AC-NF.4`, `AC-NF.5`, `AC-NF.6` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 07 — Épico E07

#### Ticket `TICK-ELEV-00` — T00: molde universal de pre-voo (internal/prevoo) com requisitos, entradas, Stop-Gate 1/2/0, 3 SO e agregador
* **Iniciativa:** `ELEV` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/prevoo/prevoo.go, internal/prevoo/requisitos.go, internal/prevoo/agregador.go, internal/dag/requisitos.go` · Spec Anchor `docs/specs/SPEC.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/prevoo/prevoo_test.go`
* **Outputs:** Artifacts `internal/prevoo/prevoo.go, internal/prevoo/requisitos.go, internal/prevoo/agregador.go, internal/prevoo/prevoo_test.go, internal/dag/requisitos.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/prevoo/ ./internal/dag/` · `go vet ./internal/prevoo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/prevoo/prevoo.go') && file_exists('internal/prevoo/requisitos.go') && file_exists('internal/prevoo/agregador.go') && file_exists('internal/prevoo/prevoo_test.go') && file_exists('internal/dag/requisitos.go')`
* **Spec Ref:** `AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.6, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E03.5, AC-E03.6, AC-E03.7, AC-E03.8, AC-E03.10`

#### Ticket `TICK-ELEV-01` — Migrar o pre-voo de roteiro e ativos para delegar ao molde
* **Iniciativa:** `ELEV` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/video/roteiro/prevoo.go, internal/video/ativos/prevoo.go` · Spec Anchor `docs/specs/SPEC.md#AC-E07.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/video/roteiro/prevoo.go, internal/video/ativos/prevoo.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/video/roteiro/ ./internal/video/ativos/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/video/roteiro/prevoo.go') && file_exists('internal/video/ativos/prevoo.go')`
* **Spec Ref:** `AC-E07.5`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 01 — Épico E01

#### Ticket `TICK-ELEV-02` — Validador de DAG: no de Stop-Gate com entrada e saida, id e nome obrigatorios (ErrInvalidProcess)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/dag/parse.go, internal/cli/cli.go` · Spec Anchor `docs/specs/SPEC.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/dag/parse.go, internal/cli/cli.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/dag/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/dag/parse.go') && file_exists('internal/cli/cli.go')`
* **Spec Ref:** `AC-E01.2, AC-E01.3`

#### Ticket `TICK-ELEV-03` — Processo legoloop-video-roteiro-entrevista (Etapa 0)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-roteiro-entrevista/pipeline.dag.json, skills/legoloop-video-roteiro-entrevista/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-roteiro-entrevista/pipeline.dag.json, skills/legoloop-video-roteiro-entrevista/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-roteiro-entrevista/pipeline.dag.json && go test -count=1 ./internal/video/roteiro/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-04` — Processo legoloop-video-roteiro-descoberta (Etapa 1)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-roteiro-descoberta/pipeline.dag.json, skills/legoloop-video-roteiro-descoberta/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-roteiro-descoberta/pipeline.dag.json, skills/legoloop-video-roteiro-descoberta/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-roteiro-descoberta/pipeline.dag.json && go test -count=1 ./internal/video/roteiro/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-05` — Processo legoloop-video-roteiro-redacao (Etapa 2)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-roteiro-redacao/pipeline.dag.json, skills/legoloop-video-roteiro-redacao/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-roteiro-redacao/pipeline.dag.json, skills/legoloop-video-roteiro-redacao/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-roteiro-redacao/pipeline.dag.json && go test -count=1 ./internal/video/roteiro/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-06` — Processo legoloop-video-ativos-elenco (Etapa 3)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-ativos-elenco/pipeline.dag.json, skills/legoloop-video-ativos-elenco/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-ativos-elenco/pipeline.dag.json, skills/legoloop-video-ativos-elenco/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-ativos-elenco/pipeline.dag.json && go test -count=1 ./internal/video/ativos/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-07` — Processo legoloop-video-ativos-cenarios (Etapa 4)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-ativos-cenarios/pipeline.dag.json, skills/legoloop-video-ativos-cenarios/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-ativos-cenarios/pipeline.dag.json, skills/legoloop-video-ativos-cenarios/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-ativos-cenarios/pipeline.dag.json && go test -count=1 ./internal/video/ativos/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-08` — Processo legoloop-video-ativos-storyboard (Etapa 5)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-ativos-storyboard/pipeline.dag.json, skills/legoloop-video-ativos-storyboard/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-ativos-storyboard/pipeline.dag.json, skills/legoloop-video-ativos-storyboard/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-ativos-storyboard/pipeline.dag.json && go test -count=1 ./internal/video/ativos/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-09` — Processo legoloop-video-render-voz (Etapa 6) com Stop-Gate novo de aprovacao do audio
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-render-voz/pipeline.dag.json, skills/legoloop-video-render-voz/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-render-voz/pipeline.dag.json, skills/legoloop-video-render-voz/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-render-voz/pipeline.dag.json && go test -count=1 ./internal/video/render/')`
* **Spec Ref:** `AC-E01.1, AC-E01.4, AC-E01.7`

#### Ticket `TICK-ELEV-10` — Processo legoloop-video-render-timeline (Etapa 7)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-render-timeline/pipeline.dag.json, skills/legoloop-video-render-timeline/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-render-timeline/pipeline.dag.json, skills/legoloop-video-render-timeline/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-render-timeline/pipeline.dag.json && go test -count=1 ./internal/video/render/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-11` — Processo legoloop-video-render-mix (Etapa 8) com Stop-Gate novo de aprovacao do video renderizado
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-render-mix/pipeline.dag.json, skills/legoloop-video-render-mix/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-render-mix/pipeline.dag.json, skills/legoloop-video-render-mix/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-render-mix/pipeline.dag.json && go test -count=1 ./internal/video/render/')`
* **Spec Ref:** `AC-E01.1, AC-E01.5, AC-E01.7`

#### Ticket `TICK-ELEV-12` — Processo legoloop-video-render-cortes (Etapa 8b) sobre internal/video/motor/cortes.go
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-render-cortes/pipeline.dag.json, skills/legoloop-video-render-cortes/SKILL.md, internal/video/motor/cortes.go` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-render-cortes/pipeline.dag.json, skills/legoloop-video-render-cortes/SKILL.md, internal/video/motor/cortes.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-render-cortes/pipeline.dag.json && go test -count=1 ./internal/video/motor/')`
* **Spec Ref:** `AC-E01.1, AC-E01.6, AC-E01.7`

#### Ticket `TICK-ELEV-13` — Processo legoloop-video-distribuicao-revisao (Etapa 9)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-distribuicao-revisao/pipeline.dag.json, skills/legoloop-video-distribuicao-revisao/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-distribuicao-revisao/pipeline.dag.json, skills/legoloop-video-distribuicao-revisao/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-distribuicao-revisao/pipeline.dag.json && go test -count=1 ./internal/video/distribuicao/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-14` — Processo legoloop-video-distribuicao-vitrine (Etapa 10)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-distribuicao-vitrine/pipeline.dag.json, skills/legoloop-video-distribuicao-vitrine/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-distribuicao-vitrine/pipeline.dag.json, skills/legoloop-video-distribuicao-vitrine/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-distribuicao-vitrine/pipeline.dag.json && go test -count=1 ./internal/video/distribuicao/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-15` — Processo legoloop-video-distribuicao-agenda (Etapas 11 e 11b)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-distribuicao-agenda/pipeline.dag.json, skills/legoloop-video-distribuicao-agenda/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-distribuicao-agenda/pipeline.dag.json, skills/legoloop-video-distribuicao-agenda/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-distribuicao-agenda/pipeline.dag.json && go test -count=1 ./internal/video/distribuicao/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

#### Ticket `TICK-ELEV-16` — Processo legoloop-video-distribuicao-aprendizado (Etapas 12 e 13)
* **Iniciativa:** `ELEV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-00","TICK-ELEV-02","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json, skills/legoloop-video-distribuicao-aprendizado/SKILL.md` · Spec Anchor `docs/specs/SPEC.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json, skills/legoloop-video-distribuicao-aprendizado/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-distribuicao-aprendizado/pipeline.dag.json && go test -count=1 ./internal/video/distribuicao/')`
* **Spec Ref:** `AC-E01.1, AC-E01.7`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-ELEV-17` — Composto legoloop-video-roteiro chama os 3 filhos por subprocesso
* **Iniciativa:** `ELEV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-03","TICK-ELEV-04","TICK-ELEV-05","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-roteiro/pipeline.dag.json` · Spec Anchor `docs/specs/SPEC.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-roteiro/pipeline.dag.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-roteiro/pipeline.dag.json')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-ELEV-18` — Composto legoloop-video-ativos chama os 3 filhos por subprocesso
* **Iniciativa:** `ELEV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-06","TICK-ELEV-07","TICK-ELEV-08","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-ativos/pipeline.dag.json` · Spec Anchor `docs/specs/SPEC.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-ativos/pipeline.dag.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-ativos/pipeline.dag.json')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-ELEV-19` — Composto legoloop-video-render chama os 4 filhos por subprocesso
* **Iniciativa:** `ELEV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-09","TICK-ELEV-10","TICK-ELEV-11","TICK-ELEV-12","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-render/pipeline.dag.json` · Spec Anchor `docs/specs/SPEC.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-render/pipeline.dag.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-render/pipeline.dag.json')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-ELEV-20` — Composto legoloop-video-distribuicao chama os 4 filhos por subprocesso
* **Iniciativa:** `ELEV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-13","TICK-ELEV-14","TICK-ELEV-15","TICK-ELEV-16","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-distribuicao/pipeline.dag.json` · Spec Anchor `docs/specs/SPEC.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-distribuicao/pipeline.dag.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-distribuicao/pipeline.dag.json')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-ELEV-21` — Macroprocesso legoloop-video-animado compoe os 4 compostos; comandos atuais intactos
* **Iniciativa:** `ELEV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-17","TICK-ELEV-18","TICK-ELEV-19","TICK-ELEV-20","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-animado/pipeline.dag.json, internal/cli/video_alias.go` · Spec Anchor `docs/specs/SPEC.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-animado/pipeline.dag.json, internal/cli/video_alias.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go build -o bin/legoloop.exe ./cmd/legoloop && ./bin/legoloop.exe validate processos/legoloop-video-animado/pipeline.dag.json && go test -count=1 ./internal/cli/...')`
* **Spec Ref:** `AC-E02.2, AC-E02.3, AC-E02.4`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-ELEV-22` — Pre-voo agregador do macro e de cada composto, sem requisito repetido, em ate 300 ms
* **Iniciativa:** `ELEV` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-21","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/prevoo/agregador.go, internal/cli/video_alias.go` · Spec Anchor `docs/specs/SPEC.md#AC-E03.9` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/prevoo/agregador.go, internal/cli/video_alias.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/prevoo/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/prevoo/agregador.go') && file_exists('internal/cli/video_alias.go')`
* **Spec Ref:** `AC-E03.9`

#### Ticket `TICK-ELEV-23` — Pre-voo nas vias do Studio (cartao com 3 botoes) e de agentes (pergunta no chat)
* **Iniciativa:** `ELEV` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-22","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studio/prevoo.go, internal/prevoo/perguntador.go` · Spec Anchor `docs/specs/SPEC.md#AC-E03.11` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/studio/prevoo.go, internal/prevoo/perguntador.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studio/ ./internal/prevoo/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studio/prevoo.go') && file_exists('internal/prevoo/perguntador.go')`
* **Spec Ref:** `AC-E03.11`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-ELEV-24` — Sonda HTTP de fontes vira Gate de entrada do Processo descoberta
* **Iniciativa:** `ELEV` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-01","TICK-ELEV-04","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/video/roteiro/prevoo.go, internal/video/roteiro/sonda.go, processos/legoloop-video-roteiro-descoberta/pipeline.dag.json` · Spec Anchor `docs/specs/SPEC.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/video/roteiro/prevoo.go, internal/video/roteiro/sonda.go, processos/legoloop-video-roteiro-descoberta/pipeline.dag.json`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: go test -count=1 ./internal/video/roteiro/ && ./bin/legoloop.exe validate processos/legoloop-video-roteiro-descoberta/pipeline.dag.json')`
* **Spec Ref:** `AC-E04.1, AC-E04.2, AC-E04.3`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-ELEV-25` — Flow na porta 9222, na aba do usuario, sem 9333 e sem new_page
* **Iniciativa:** `ELEV` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-01","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/browser/browser.go, internal/cli/diorama_ativos.go, internal/video/ativos/drivers.go, internal/video/ativos/prevoo.go, internal/video/ativos/scripts/flow_driver.py` · Spec Anchor `docs/specs/SPEC.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/browser/browser.go, internal/cli/diorama_ativos.go, internal/video/ativos/drivers.go, internal/video/ativos/prevoo.go, internal/video/ativos/scripts/flow_driver.py`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/browser/ ./internal/video/ativos/ ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/browser/browser.go') && file_exists('internal/cli/diorama_ativos.go') && file_exists('internal/video/ativos/drivers.go') && file_exists('internal/video/ativos/prevoo.go') && file_exists('internal/video/ativos/scripts/flow_driver.py')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-ELEV-26` — Corrigir o BL-03 do backlog: cortes 9:16 ja existem
* **Iniciativa:** `ELEV` | **Épico:** `E06` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/backlog/BACKLOG_VIDEO_ANIMADO.md` · Spec Anchor `docs/specs/SPEC.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/backlog/BACKLOG_VIDEO_ANIMADO.md`
* **Verificação (argv, sem shell):** `grep -n internal/video/motor/cortes.go docs/backlog/BACKLOG_VIDEO_ANIMADO.md`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/backlog/BACKLOG_VIDEO_ANIMADO.md')`
* **Spec Ref:** `AC-E06.1`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-ELEV-27` — Fechamento: suite completa, vet em 3 SO, gofmt, sem TODO, go.mod e motor-local intactos
* **Iniciativa:** `ELEV` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-ELEV-22","TICK-ELEV-23","TICK-ELEV-24","TICK-ELEV-25","TICK-ELEV-26","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `bin/legoloop.exe` · Spec Anchor `docs/specs/SPEC.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `go test -count=1 ./...` · `go vet ./...` · `git diff --exit-code go.mod go.sum motor-local`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4, AC-NF.5, AC-NF.6`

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
*Plano de execução fatiado com 28 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
