---
id: PLAN-2026-12-02_ROUTE_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E04.3, AC-NF.1]
---

# 🗺️ PLAN: Evolução de Fluxo, Gateway Único, Estado Unificado e Painel Ao Vivo

> **Status:** APPROVED (Stop-Gate 03 aprovado pelo operador em 2026-12-02)  
> **Data:** 2026-12-02  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md](../intents/2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md)  
> **Referência da Especificação:** [docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md](../specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-02_ROUTE_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.json](../routes/2026-12-02_ROUTE_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.json)  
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
| **E01** | Épico E01 | 2 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3` | `micro` |
| **E02** | Épico E02 | 2 | `AC-E02.1`, `AC-E02.2` | `micro` |
| **E03** | Épico E03 | 2 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Épico E04 | 4 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3`, `AC-NF.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-EV-01` — Via expressa oficial: regra deterministica micro e nano com limite de 3 arquivos via jail e gates obrigatorios
* **Iniciativa:** `EV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/triagem/expressa.go, internal/upstream/upstream.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/triagem/expressa_test.go`
* **Outputs:** Artifacts `internal/triagem/expressa.go, internal/triagem/expressa_test.go, internal/upstream/upstream.go, internal/upstream/upstream_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/triagem/... ./internal/upstream/...` · `go vet ./internal/triagem/... ./internal/upstream/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/triagem/expressa.go') && file_exists('internal/triagem/expressa_test.go') && file_exists('internal/upstream/upstream.go') && file_exists('internal/upstream/upstream_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

#### Ticket `TICK-EV-02` — Pre-voo enxuto: validacoes deterministicas de jaula, datas e guardrails antes da chamada ao LLM
* **Iniciativa:** `EV` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/prevoo/prevoo.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/prevoo/prevoo_test.go`
* **Outputs:** Artifacts `internal/prevoo/prevoo.go, internal/prevoo/prevoo_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/prevoo/...` · `go vet ./internal/prevoo/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/prevoo/prevoo.go') && file_exists('internal/prevoo/prevoo_test.go')`
* **Spec Ref:** `AC-E01.3`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-EV-03` — Gateway unico padronizado: unificar despacho de executores externos em unit_harness.go com telemetria Harness, Via e Notes
* **Iniciativa:** `EV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-02","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/orchestrix/unit_harness.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/orchestrix/unit_harness_test.go`
* **Outputs:** Artifacts `internal/orchestrix/unit_harness.go, internal/orchestrix/unit_harness_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/orchestrix/...` · `go vet ./internal/orchestrix/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/orchestrix/unit_harness.go') && file_exists('internal/orchestrix/unit_harness_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-EV-04` — Calibracao de roteamento e fallback pelos 4 gatilhos reais (executor_error, http_429, timeout e gate_repeated)
* **Iniciativa:** `EV` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-03","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/runner/telemetry.go, internal/roteamento/resolver.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/runner/telemetria_test.go`
* **Outputs:** Artifacts `internal/runner/telemetry.go, internal/runner/telemetria_test.go, internal/roteamento/resolver.go, internal/roteamento/resolver_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/runner/... ./internal/roteamento/...` · `go vet ./internal/runner/... ./internal/roteamento/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/runner/telemetry.go') && file_exists('internal/runner/telemetria_test.go') && file_exists('internal/roteamento/resolver.go') && file_exists('internal/roteamento/resolver_test.go')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-EV-05` — Estado unico DAG e Progresso vivo: consolidar progresso.json como fonte autoritativa sem status PENDING enganoso
* **Iniciativa:** `EV` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-04","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/progresso/progresso.go, internal/progresso/observador.go, internal/dag/provenance.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/progresso/progresso_test.go`
* **Outputs:** Artifacts `internal/progresso/progresso.go, internal/progresso/observador.go, internal/progresso/progresso_test.go, internal/dag/provenance.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/progresso/... ./internal/dag/...` · `go vet ./internal/progresso/... ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/progresso/progresso.go') && file_exists('internal/progresso/observador.go') && file_exists('internal/progresso/progresso_test.go') && file_exists('internal/dag/provenance.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-EV-06` — Consistencia DAG e Progresso: rejeitar IDs duplicados ou orfaos sem corromper o estado salvo
* **Iniciativa:** `EV` | **Épico:** `E03` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-05","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/progresso/verificar.go, internal/dag/parse.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/progresso/vivo_test.go`
* **Outputs:** Artifacts `internal/progresso/verificar.go, internal/progresso/vivo_test.go, internal/dag/parse.go, internal/dag/parse_dual_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/progresso/... ./internal/dag/...` · `go vet ./internal/progresso/... ./internal/dag/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/progresso/verificar.go') && file_exists('internal/progresso/vivo_test.go') && file_exists('internal/dag/parse.go') && file_exists('internal/dag/parse_dual_test.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-EV-07` — Painel ao vivo agnostico: cores semanticas seguras (sem HTML bruto) e alerta sonoro Web Audio em RequiresAttention e Stop-Gates
* **Iniciativa:** `EV` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-06","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/a2ui/timer_status.go, internal/studio/static/components/sessao.css, internal/studio/static/components/sessao-app.js` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/a2ui/timer_status_test.go`
* **Outputs:** Artifacts `internal/a2ui/timer_status.go, internal/a2ui/timer_status_test.go, internal/studio/static/components/sessao.css, internal/studio/static/components/sessao-app.js`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/a2ui/... ./internal/studio/...` · `go vet ./internal/a2ui/... ./internal/studio/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/a2ui/timer_status.go') && file_exists('internal/a2ui/timer_status_test.go') && file_exists('internal/studio/static/components/sessao.css') && file_exists('internal/studio/static/components/sessao-app.js')`
* **Spec Ref:** `AC-E04.1`

#### Ticket `TICK-EV-08` — Emenda A2UI: publicar LegoLogStream estilizado na espera com altura vertical ampliada via sessao_status e SSE
* **Iniciativa:** `EV` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-07","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/a2ui/concepcao.go, internal/studio/static/components/legoloop-catalog.js, internal/studio/static/components/lego-item-modal.js` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E04.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/a2ui/concepcao_test.go`
* **Outputs:** Artifacts `internal/a2ui/concepcao.go, internal/a2ui/concepcao_test.go, internal/studio/static/components/legoloop-catalog.js, internal/studio/static/components/lego-item-modal.js`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/a2ui/... ./internal/studio/...` · `go vet ./internal/a2ui/... ./internal/studio/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/a2ui/concepcao.go') && file_exists('internal/a2ui/concepcao_test.go') && file_exists('internal/studio/static/components/legoloop-catalog.js') && file_exists('internal/studio/static/components/lego-item-modal.js')`
* **Spec Ref:** `AC-E04.2`

#### Ticket `TICK-EV-09` — Emenda A2UI: trava imediata anti-duplo-clique nos botoes de envio e Stop-Gate ate o proximo evento SSE
* **Iniciativa:** `EV` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-08","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studio/static/components/a2ui-bundle.js, internal/studio/a2ui_concepcao.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-E04.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studio/a2ui_concepcao_test.go`
* **Outputs:** Artifacts `internal/studio/static/components/a2ui-bundle.js, internal/studio/a2ui_concepcao.go, internal/studio/a2ui_concepcao_test.go, internal/studio/a2ui_api_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studio/...` · `go vet ./internal/studio/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studio/static/components/a2ui-bundle.js') && file_exists('internal/studio/a2ui_concepcao.go') && file_exists('internal/studio/a2ui_concepcao_test.go') && file_exists('internal/studio/a2ui_api_test.go')`
* **Spec Ref:** `AC-E04.3`

#### Ticket `TICK-EV-10` — Homologacao global EV: suite completa, funclen, gofmt, go vet, cobertura >= 95%, build fresco e isolamento total de SX
* **Iniciativa:** `EV` | **Épico:** `E04` | **Nature:** `nano` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-EV-09","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-fast` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `8000` tokens · Teto de saída `300` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md` · Spec Anchor `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md#AC-NF.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md`
* **Verificação (argv, sem shell):** `go test -count=1 ./...` · `go vet ./...` · `go run ./tools/funclen internal` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md')`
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
*Plano de execução fatiado com 10 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
