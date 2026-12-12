---
id: PLAN-SUGERIR-COMPOSICAO
status: DRAFT
date: 2026-12-12
schema_version: 2
upstream: [SPEC-SUGERIR-COMPOSICAO]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E02.1, AC-E02.2, AC-NF.1]
---

# 🗺️ PLAN: Processo `legoloop-sugerir-composicao`

> **Status:** Em Planejamento  
> **Data:** 2026-12-12  
> **Versão:** 1.0.0  
> **Autor:** Antigravity  
> **Iniciativa:** I-SUGERIR-COMPOSICAO  
> **Referência da Intenção:** [docs/intents/2026-12-12_INTENT_SUGERIR_COMPOSICAO.md](../intents/2026-12-12_INTENT_SUGERIR_COMPOSICAO.md)  
> **Referência da Especificação:** [docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md](../specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-12_ROUTE_SUGERIR_COMPOSICAO.json](../routes/2026-12-12_ROUTE_SUGERIR_COMPOSICAO.json)  
> **Template:** TEMPLATE_PLAN.md v2.2.0 (espelha TEMPLATE_ROUTE.json v2.2.0)  

---

## 1. Estratégia de Execução & Governança de Loteamento

* **Engine:** `orchestrix_hermetic` (execução isolada por Ticket, sem context bloat)
* **Nível de Supervisão:** `micro`
* **Permissão de Subagentes:** `false` (AGENTS.md, regra 4)
* **TDD Estrito:** `true` (Red ➔ Green ➔ Refactor obrigatório antes de qualquer código de produção)
* **Limite de Workers Paralelos:** `2`
* **Timeout Padrão por Ticket:** `180s`
* **Política de Rollback:** global `abort_processo`; por nó `stash_changes`

---

## 2. Mapa Geral de Épicos & Rastreabilidade de Critérios

| Épico ID | Nome do Épico | Total Tickets | Critérios de Aceite Cobertos | Natureza Dominante |
|---|---|---|---|---|
| **E01** | Motor de Descoberta e Pontuação (`internal/suggest`) | 2 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4`, `AC-NF.1` | `micro` |
| **E02** | Escolha Interativa, Composição e Canonização | 2 | `AC-E02.1`, `AC-E02.2`, `AC-NF.1` | `micro` |

| R | Requisito | AC | Ticket |
| :--- | :--- | :--- | :--- |
| `R1` | Modo geral descobre composições sinérgicas no acervo completo | `AC-E01.1` | `TICK-01.1`, `TICK-01.2` |
| `R2` | Modo tema filtra e personaliza sugestões pelo tema informado | `AC-E01.2`, `AC-E01.4` | `TICK-01.1`, `TICK-01.2` |
| `R3` | Saída inclui nome, peças, 1 parágrafo, resultado, custo e nota 0-10 sem duplicatas | `AC-E01.1`, `AC-E01.3`, `AC-NF.1` | `TICK-01.1`, `TICK-01.2` |
| `R4` | Escolha numerada dispara composição, canonização e verificação automáticas | `AC-E02.1`, `AC-E02.2` | `TICK-02.1`, `TICK-02.2` |
| `R5` | Sanitização e teto de latência em modo determinístico | `AC-NF.1` | `TICK-01.1`, `TICK-02.2` |

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Motor de Descoberta e Pontuação (`internal/suggest`)

#### Ticket `TICK-01.1` — Contratos, validação, sanitização e nota 0-10
* **Iniciativa:** `I-SUGERIR-COMPOSICAO` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:**
  * **Workspace:** `local`
  * **Executor:** `orchestrix_hermetic`
  * **Subagentes Permitidos:** `false`
  * **Write Boundary:** `strict`
  * **Extreme:** `false`
* **Roteamento Cognitivo:**
  * **Modo:** `suggested`
  * **Primário:** Harness `9router` · Modelo `t-codigo-128k` · Effort `high`
  * **Fallback:** Harness `antigravity` · Modelo `flash`
* **Tooling:**
  * **Runtime:** `legoloop`
  * **MCPs Requeridos:** `false` · **Allowlist:** `[]`
* **Limites & Resiliência:**
  * **Timeout:** `180s` · **Retries:** `1` (backoff `1000ms`, fallback model `true`)
  * **Orçamento de Tokens:** Entrada `16000` tokens · Teto de saída `600` tokens
  * **Rollback:** `stash_changes`
* **Inputs:**
  * **Source Files:** `internal/suggest/suggest.go`, `internal/reputation/scorer.go`, `internal/combo/combo.go`
  * **Spec Anchor:** `docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md#AC-E01.1`
  * **Context Artifacts:** `[]`
* **Alvo de Teste TDD:** `internal/suggest/composicao_test.go:TestPedidoValidacaoENota`
* **Outputs:**
  * **Artifacts Produzidos:** `internal/suggest/composicao.go`, `internal/suggest/composicao_test.go`
  * **Verificação (argv, sem shell):** `go test -count=1 -v ./internal/suggest/...`
  * **Gate (DSL):** `exit_code == 0 && file_exists('internal/suggest/composicao.go') && file_exists('internal/suggest/composicao_test.go')`
* **Spec Ref:** `AC-E01.1`, `AC-E01.4`, `AC-NF.1`
* **Escopo (opcional):** Implementar `PedidoComposicao`, `SugestaoComposicao`, `ResultadoComposicao`, sanitização de `NomeSugerido` para `[a-z0-9-]` e `CalcularNotaComposicao` no intervalo `[0.0, 10.0]` com estimativa de custo/latência via `combo`.

#### Ticket `TICK-01.2` — Descoberta geral, filtro por tema e deduplicação
* **Iniciativa:** `I-SUGERIR-COMPOSICAO` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `t-codigo-128k` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** `internal/suggest/composicao.go`, `internal/matriz/vocab.go`, `internal/matriz/rank.go`, `internal/listar` · Spec Anchor `docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md#AC-E01.2`
* **Alvo de Teste TDD:** `internal/suggest/composicao_test.go:TestSugerirComposicoesModosEDeduplicacao`
* **Outputs:** `internal/suggest/composicao.go`, `internal/suggest/composicao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -v ./internal/suggest/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.2`, `AC-E01.3`
* **Escopo (opcional):** Implementar `SugerirComposicoes` combinando compatibilidade de peças, ranking por tema (`matriz/vocab` e `matriz/rank`), deduplicação contra `listar`, geração de `ResumoParagrafo` (1 parágrafo) e `ResultadoFinal`.

---

### 🛑 STOP-GATE HUMANO — ÉPICO 01 (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o Épico 02?')`
- [ ] 100% dos tickets de E01 executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para iniciar o próximo Épico.

---

### Épico 02 — Escolha Interativa, Composição e Canonização

#### Ticket `TICK-02.1` — CLI `sugerir-composicao`, escolha numerada e execução encadeada
* **Iniciativa:** `I-SUGERIR-COMPOSICAO` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `t-codigo-128k` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** `internal/cli`, `internal/suggest/composicao.go`, `internal/fabricar`, `internal/compor` · Spec Anchor `docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md#AC-E02.1`
* **Alvo de Teste TDD:** `internal/cli/sugerir_composicao_test.go:TestCLISugerirComposicaoEscolhaECanonizacao`
* **Outputs:** `internal/cli/sugerir_composicao.go`, `internal/cli/sugerir_composicao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 -v ./internal/cli/...`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/sugerir_composicao.go')`
* **Spec Ref:** `AC-E02.1`, `AC-E02.2`
* **Escopo (opcional):** Registrar subcomando `sugerir-composicao` (`--tema`, `--limite`, `--escolher`, `--yes`, `--json`), exibir sugestões numeradas, validar escolha `1..N` (`ErrEscolhaInvalida`) e disparar fabricação/composição + `legoloop-canonizar` + `legoloop espinha verificar`.

#### Ticket `TICK-02.2` — Canonização do processo `legoloop-sugerir-composicao` e gate global
* **Iniciativa:** `I-SUGERIR-COMPOSICAO` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `t-chat-128k` · Effort `low` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `12000` tokens · Teto de saída `400` tokens · Rollback `stash_changes`
* **Inputs:** `internal/cli/sugerir_composicao.go`, `processos/legoloop-canonizar.processo.json` · Spec Anchor `docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md#AC-NF.1`
* **Alvo de Teste TDD:** `go test -count=1 ./...`
* **Outputs:** `processos/legoloop-sugerir-composicao`, `bin/legoloop.exe`
* **Verificação (argv, sem shell):** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `AC-E02.1`, `AC-NF.1`
* **Escopo (opcional):** Registrar `processos/legoloop-sugerir-composicao` com `espinha/registro.json` e `ANTICORPOS.md`, atualizar contadores de canonização se aplicável, rodar `go test -count=1 ./...`, `go vet ./...`, `taxlinter` e `legoloop espinha verificar`.

---

## 4. Critério de Conclusão Global do Plano
* [ ] 100% dos tickets (`TICK-01.1` a `TICK-02.2`) concluídos com gate verde.
* [ ] `go test -count=1 ./...`, `go vet ./...` e `gofmt -l .` limpos.
* [ ] `go build -o bin/legoloop.exe ./cmd/legoloop` recompilado com sucesso.
* [ ] `legoloop espinha verificar` aprovado sem violações.
