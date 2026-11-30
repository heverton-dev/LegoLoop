---
id: PLAN-2026-11-30_ROUTE_RECRIAR_O_ESTILO_DE_QUALQUER_M
status: DRAFT
date: 2026-11-30
schema_version: 2
upstream: [2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-NF.1]
---

# 🗺️ PLAN: legoloop-motion-style — Recriar o estilo de qualquer motion graphic em Remotion

> **Status:** Em Planejamento  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_RECRIAR_O_ESTILO_DE_QUALQUER_M.md](../intents/2026-11-30_INTENT_RECRIAR_O_ESTILO_DE_QUALQUER_M.md)  
> **Referência da Especificação:** [docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md](../specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md)  
> **Espelho Executável JSON:** [docs/routes/2026-11-30_ROUTE_RECRIAR_O_ESTILO_DE_QUALQUER_M.json](../routes/2026-11-30_ROUTE_RECRIAR_O_ESTILO_DE_QUALQUER_M.json)  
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
| **E01** | Parser de Estilo e Aplicação de BRAND.md | 1 | `AC-E01.1`, `AC-E01.2` | `micro` |
| **E02** | Renderização Remotion, Áudio WAV 48kHz e Auditoria Visual | 3 | `AC-E02.1`, `AC-NF.1`, `AC-E01.1`, `AC-E02.1`, `AC-E02.1`, `AC-NF.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Parser de Estilo e Aplicação de BRAND.md

#### Ticket `TICK-MS-01` — Contratos MotionInput/MotionOutput, validacao e parser de BRAND.md e style file
* **Iniciativa:** `MS` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/motion/types.go, internal/motion/brand.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/motion/brand_test.go`
* **Outputs:** Artifacts `internal/motion/types.go, internal/motion/brand.go, internal/motion/brand_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/motion/` · `go vet ./internal/motion/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/motion/types.go') && file_exists('internal/motion/brand.go') && file_exists('internal/motion/brand_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Renderização Remotion, Áudio WAV 48kHz e Auditoria Visual

#### Ticket `TICK-MS-02` — Motor Engine.Process, gerador Remotion, sintese WAV 48kHz e auditoria visual max 2 rodadas
* **Iniciativa:** `MS` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-MS-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/motion/audio.go, internal/motion/engine.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/motion/engine_test.go`
* **Outputs:** Artifacts `internal/motion/audio.go, internal/motion/engine.go, internal/motion/engine_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/motion/` · `go vet ./internal/motion/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/motion/audio.go') && file_exists('internal/motion/engine.go') && file_exists('internal/motion/engine_test.go')`
* **Spec Ref:** `AC-E02.1, AC-NF.1`

#### Ticket `TICK-MS-03` — Subcomando CLI legoloop motion-style e integracao no despachante
* **Iniciativa:** `MS` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-MS-02","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/motion_style.go, internal/cli/cli.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/motion_style_test.go`
* **Outputs:** Artifacts `internal/cli/motion_style.go, internal/cli/motion_style_test.go, internal/cli/cli.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/ -run TestMotionStyle` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/motion_style.go') && file_exists('internal/cli/motion_style_test.go') && file_exists('internal/cli/cli.go')`
* **Spec Ref:** `AC-E01.1, AC-E02.1`

#### Ticket `TICK-MS-04` — Processo 5 de 5, Skill canonica, manual e livro LegoPress para legoloop-motion-style
* **Iniciativa:** `MS` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-MS-03","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-motion-style/pipeline.dag.json, skills/legoloop-motion-style/SKILL.md, docs/manuals/2026-11-30_MANUAL_MOTION_STYLE.md` · Spec Anchor `docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-motion-style/pipeline.dag.json, skills/legoloop-motion-style/SKILL.md, docs/manuals/2026-11-30_MANUAL_MOTION_STYLE.md`
* **Verificação (argv, sem shell):** `legoloop validate processos/legoloop-motion-style/pipeline.dag.json`
* **Gate (DSL):** `exit_code == 0 && file_exists('processos/legoloop-motion-style/pipeline.dag.json') && file_exists('skills/legoloop-motion-style/SKILL.md') && file_exists('docs/manuals/2026-11-30_MANUAL_MOTION_STYLE.md')`
* **Spec Ref:** `AC-E02.1, AC-NF.1`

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
*Plano de execução fatiado com 4 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
