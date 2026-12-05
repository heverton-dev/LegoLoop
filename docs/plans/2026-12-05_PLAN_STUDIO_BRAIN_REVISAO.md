---
id: PLAN-2026-12-05_ROUTE_STUDIO_BRAIN_REVISAO
status: DRAFT
date: 2026-12-05
schema_version: 2
upstream: [2026-12-05_SPEC_STUDIO_BRAIN_REVISAO]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.11, AC-E01.12, AC-E01.13, AC-E01.4, AC-E01.5, AC-E01.6, AC-E01.7, AC-E01.8, AC-E01.9, AC-E01.10, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E02.6, AC-E02.7, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8, AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1, AC-NF.2, AC-E06.5, AC-E06.6, AC-E06.7, AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5, AC-E07.6, AC-E07.7, AC-E07.8, AC-E07.9, AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4, AC-E08.5, AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5, AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4, AC-E10.5, AC-E10.6, AC-E10.7, AC-E10.8, AC-E10.9, AC-E10.10]
---

# 🗺️ PLAN: Studio Brain • memória universal dos 8 harnesses (revisão com Orca, LegoLoop e monitoramento 120k)

> **Status:** Em Planejamento  
> **Data:** 2026-12-05  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md](../intents/2026-12-03_INTENT_STUDIO_BRAIN.md)  
> **Referência da Especificação:** [docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md](../specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-05_ROUTE_STUDIO_BRAIN_REVISAO.json](../routes/2026-12-05_ROUTE_STUDIO_BRAIN_REVISAO.json)  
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
| **E01** | Épico E01 | 3 | `AC-E10.5`, `AC-E10.1`, `AC-E10.2`, `AC-E10.3`, `AC-E10.4`, `AC-E10.9` | `micro` |
| **E02** | Épico E02 | 5 | `AC-E01.4`, `AC-E01.9`, `AC-E01.10`, `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4`, `AC-E02.5`, `AC-E04.1`, `AC-E04.2`, `AC-E04.3`, `AC-E04.4`, `AC-E04.5`, `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4`, `AC-NF.1` | `micro` |
| **E03** | Épico E03 | 6 | `AC-E01.7`, `AC-E01.8`, `AC-E01.7`, `AC-E01.13`, `AC-E01.2`, `AC-E01.7`, `AC-E01.7`, `AC-E01.7`, `AC-E01.11`, `AC-E01.7`, `AC-E01.12` | `micro` |
| **E04** | Épico E04 | 8 | `AC-E01.1`, `AC-E01.3`, `AC-E01.5`, `AC-E01.6`, `AC-E02.6`, `AC-E02.7`, `AC-E05.1`, `AC-E05.2`, `AC-E05.3`, `AC-E05.4`, `AC-NF.2`, `AC-E07.1`, `AC-E07.2`, `AC-E07.3`, `AC-E07.4`, `AC-E07.5`, `AC-E08.1`, `AC-E08.2`, `AC-E08.3`, `AC-E08.4`, `AC-E09.1`, `AC-E09.2`, `AC-E09.3`, `AC-E09.4`, `AC-E09.5`, `AC-E07.9` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.5`, `AC-E05.6`, `AC-E05.7`, `AC-E05.8` | `micro` |
| **E06** | Épico E06 | 3 | `AC-E07.6`, `AC-E07.7`, `AC-E07.8`, `AC-E10.6`, `AC-E10.8`, `AC-E10.10` | `micro` |
| **E07** | Épico E07 | 1 | `AC-E06.5`, `AC-E06.6`, `AC-E06.7` | `micro` |
| **E08** | Épico E08 | 1 | `AC-E01.3`, `AC-E08.5`, `AC-E10.7` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SB-01` — [AUDITORIA: PARCIAL] Bootstrap do modulo Go studio-brain (go 1.24, modernc.org/sqlite), cmd/server, platform/database, migrations/0001_init.sql, AGENTS.md, MAPA_MODULOS.md e arch_test.go
* **Iniciativa:** `SB` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/go.mod, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/database/database.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0001_init.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/AGENTS.md, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E10.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/arch_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/go.mod, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/database/database.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0001_init.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/arch_test.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/AGENTS.md, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test . ./cmd/server/... ./internal/platform/database/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E10.5`

#### Ticket `TICK-SB-02` — [AUDITORIA: FEITO] Platform httpkit e auth local: bind loopback, cookie studio_brain_session em /entrar, CSP, anti-CSRF, /health, /ready e POST /api/backup
* **Iniciativa:** `SB` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/auth/auth.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E10.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/auth/auth.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/platform/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4`

#### Ticket `TICK-SB-24` — [NOVO - SANEAMENTO] Completar internal/platform (config, errs, uuid, eventbus, audit, svckit), migrations/0002_expansao.sql (8 harnesses, custo, contexto 120k, audit_log) e remover internal/browser intruso
* **Iniciativa:** `SB` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","TICK-SB-02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0002_expansao.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/config/config.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/errs/errs.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/uuid/uuid.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/eventbus/eventbus.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/audit/audit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/svckit/svckit.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E10.9` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0002_expansao.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/config/config.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/errs/errs.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/uuid/uuid.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/eventbus/eventbus.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/audit/audit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/svckit/svckit.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/platform/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E10.9`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SB-03` — [REVISADO] Fatia ingestao: modelo canonico com 8 harnesses (inclui orca e legoloop), chave harness:id, normalizacao USER_REQUEST e projeto por cwd/.git sem executar git
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-24","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/projeto.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/projeto.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.4, AC-E01.9, AC-E01.10`

#### Ticket `TICK-SB-08` — [AUDITORIA: FEITO] Fatia redacao: camadas de contexto, formato e valor (minimo 6, token inteiro, 2 classes ate 11, sufixos _USER/_USERNAME/_LOGIN/_EMAIL), listas por SHA-256
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-24","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/repository.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/redacao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5`

#### Ticket `TICK-SB-09` — [REVISADO] Fatia cofre: segmentos gzip so de acrescimo (acrescimo, base, linhas), leitura reconstituida com os.OpenRoot e ligar subcomando CLI cofre ler no main.go
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-24","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/repository.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/cofre/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5`

#### Ticket `TICK-SB-10` — [REVISADO] Fatia sessao: repositorio de sessao, turno, evento e marcacao (incluindo custo_estimado_usd, max_tokens_turno, adotada_por_nativo) e parser de marcacoes
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-24","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/marcacao.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/marcacao.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/sessao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E03.1, AC-E03.2, AC-E03.3`

#### Ticket `TICK-SB-11` — [REVISADO] Fatia busca: FTS5 unicode61 remove_diacritics 2, BM25 snippet, recall teto 4 KB (max 12 KB), escape FTS5 e rota GET /api/busca; BenchmarkRecall p95 < 300 ms
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-24","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/handler.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run . -bench BenchmarkRecall ./internal/busca/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SB-04` — [REVISADO] Adaptadores jsonl claude (subagents/, is_error, cwd, gitBranch, tokens usage) e omp (aninhados, toolResult isError, tokens) sobre fixtures sinteticas
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_claude.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_omp.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/claude, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/omp` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_claude.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_omp.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/claude, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/omp`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.7, AC-E01.8`

#### Ticket `TICK-SB-05` — [CORRECAO CRITICA] Adaptador agy: ler PLANNER_RESPONSE + tool_calls + Tokens, buffer Scanner > 64KB, remover hardcode sessao_sem_transcript, cobrir antigravity e antigravity-cli
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/agy` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy_test.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/agy`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run TestAdaptadorAgy ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.7, AC-E01.13`

#### Ticket `TICK-SB-06` — [REVISADO] Adaptadores SQLite opencode (uniao session e session_v2) e mimo em mode=ro, parent_id, part tool state.status=error e extracao de tokens/modelo
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_mimo.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode_mimo_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_mimo.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode_mimo_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run TestAdaptador ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.2, AC-E01.7`

#### Ticket `TICK-SB-07` — [REVISADO] Adaptador hermes em mode=ro: sessions e messages, parent_session_id, erro de tool e extracao de tokens de session_model_usage
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run TestFonteHermes ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.7`

#### Ticket `TICK-SB-25` — [NOVO] Adaptador orca em mode=ro: agent-session-domain.db (agent_session_records, journal_items), orchestration.db (runs, messages, worker_dispatches), worktree-history, tokens e adopted_native_id
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_orca.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_orca_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_orca.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_orca_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run TestAdaptadorOrca ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.7, AC-E01.11`

#### Ticket `TICK-SB-26` — [NOVO] Adaptador legoloop em leitura pura: .aidd/execucoes/*/estado.json, docs/progress/*/progresso.json, projetos/**/MEMORIA.json, memoria-execucao.json e .legoloop/chats/*.json
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_legoloop.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_legoloop_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_legoloop.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_legoloop_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -run TestAdaptadorLegoloop ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.7, AC-E01.12`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SB-12` — [REVISADO] Orquestracao e wiring completo: ingestao service/repository dos 8 harnesses, CLI (serve, ingest, recall, cofre ler, gatilho, doctor --contagem) e injecao de todas as fatias no main.go
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-04","TICK-SB-05","TICK-SB-06","TICK-SB-07","TICK-SB-25","TICK-SB-26","TICK-SB-08","TICK-SB-09","TICK-SB-10","TICK-SB-11","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.1, AC-E01.3, AC-E01.5, AC-E01.6`

#### Ticket `TICK-SB-13` — Corpus de 50 segredos plantados com zero vazamento em todas as tabelas de texto e reindexacao a partir do cofre (GET/POST/DELETE /api/redacao/* e POST /api/redacao/reindexar 202)
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/reindexar.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E02.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/corpus_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/reindexar.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/corpus_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E02.6, AC-E02.7`

#### Ticket `TICK-SB-14` — [REVISADO: COMPLETAR PARCIAL] Cursor por fonte e varredura incremental (tamanho e mtime, deslocamento em bytes, marca SQLite) a cada 60 s com testing/synctest e CLI ingest --varrer
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/cursor.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/cursor.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4`

#### Ticket `TICK-SB-16` — Jobs de ingest assincronos: POST /api/ingest/jobs 202 com jobId, GET do job, SSE de progresso por harness em tempo real e GET /api/ingest/estado
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","TICK-SB-02","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/ingestao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-NF.2`

#### Ticket `TICK-SB-17` — [REVISADO] API das abas na fatia sessao: painel, projetos com linha do tempo por cursor, 8 harnesses, calendario, sessao turno a turno, exportacao Markdown e marca de fonte apagada
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","TICK-SB-02","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/sessao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5`

#### Ticket `TICK-SB-18` — [REVISADO] Fatia lancador: modelos por harness e perfil com {id} {cwd} {model} {effort}, padroes dos 8 harnesses (inclui orca e legoloop), cd seguro e botao inativo sem binario ou fonte apagada
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-02","TICK-SB-10","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/handler.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E08.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/lancador/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4`

#### Ticket `TICK-SB-19` — [REVISADO] Fatia retencao: sentinelas de cleanupPeriodDays, fonte apagada, disco do cofre abaixo de 10 GB, gatilho mudo 24 h e contexto >= 120k tokens, sem duplicar alerta
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-14","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/handler.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E09.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/retencao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5`

#### Ticket `TICK-SB-27` — [NOVO] Custo USD, Sentinela 120k (TDAH Agentico) e Card de Resgate: calculo de gasto por app/modelo sem dupla soma (adotada_por_nativo), alerta >= 120k tokens e resumo ultimo prompt + erros
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-17","TICK-SB-19","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/custo.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E07.9` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/custo_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/custo.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/custo_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/sessao/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E07.9`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-SB-15` — [CORRECAO CRITICA - REMOVER STUBS] Fatia gatilho real: substituir time.Sleep e stubs por ingest --harness --sessao <= 5s, instalar/testar/remover com backup datado e tarefa agendada Windows
* **Iniciativa:** `SB` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-14","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/harness.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/handler.go` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E05.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/harness.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service_test.go`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test ./internal/gatilho/...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-SB-20` — [REVISADO] Frontend Modo A: tokens Orchid AAA, cabecalho 56 px com busca e 3 icon-btn, 5 abas + seletor 8 harnesses + painel custo USD + alerta 120k + resgate, gaveta 440 px e modais proprios
* **Iniciativa:** `SB` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-16","TICK-SB-27","TICK-SB-18","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/web/index.html, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/tokens/tokens.css, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/app.js, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/manifest.webmanifest` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E07.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/web/index.html, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/tokens/tokens.css, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/app.js, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/manifest.webmanifest`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -tags=gate ./...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E07.6, AC-E07.7, AC-E07.8`

#### Ticket `TICK-SB-21` — [REVISADO] Quality Gate e pacote: gate_test.go (modais, emojis, hex, mode=ro, cofre fora do HTTP, zero stubs, contraste), studio-app.json, Dockerfile, docker-stack.yml, build.bat e build.sh
* **Iniciativa:** `SB` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-20","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-app.json, C:/Users/trcnologia/Desktop/APPS/studio-brain/Dockerfile, C:/Users/trcnologia/Desktop/APPS/studio-brain/docker-stack.yml, C:/Users/trcnologia/Desktop/APPS/studio-brain/build.bat` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E10.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/gate_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/gate_test.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-app.json, C:/Users/trcnologia/Desktop/APPS/studio-brain/Dockerfile, C:/Users/trcnologia/Desktop/APPS/studio-brain/docker-stack.yml, C:/Users/trcnologia/Desktop/APPS/studio-brain/build.bat`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain vet ./...` · `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain test -race -tags=gate ./...` · `govulncheck -C C:/Users/trcnologia/Desktop/APPS/studio-brain ./...`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E10.6, AC-E10.8`

#### Ticket `TICK-SB-28` — [NOVO] Build final CGO_ENABLED=0 (studio-brain.exe), smoke dos subcomandos CLI (serve, ingest, recall, cofre ler, gatilho, doctor) e atualizacao de MAPA_MODULOS.md
* **Iniciativa:** `SB` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-21","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-brain.exe, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E10.10` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-brain.exe, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md`
* **Verificação (argv, sem shell):** `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain build -trimpath -o C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-brain.exe ./cmd/server`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E10.10`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-SB-22` — Portas universais: skill legoloop-brain no Cofre do LegoLoop chamando studio-brain recall, /brain nativo gerado para os harnesses com pasta provada e instrucao global so com aprovacao
* **Iniciativa:** `SB` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-11","TICK-SB-28","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-brain/SKILL.md` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E06.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-brain/SKILL.md`
* **Verificação (argv, sem shell):** `legoloop espinha verificar`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-brain/SKILL.md')`
* **Spec Ref:** `AC-E06.5, AC-E06.6, AC-E06.7`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-SB-23` — [REVISADO] Aceite real: carga inicial das 8 fontes com doctor --contagem saida 0, teste do lancador, prints 1280 px e 390 px nos dois temas e docs/caderno-auditoria.html
* **Iniciativa:** `SB` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-15","TICK-SB-28","TICK-SB-22","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/docs/caderno-auditoria.html` · Spec Anchor `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/docs/caderno-auditoria.html`
* **Verificação (argv, sem shell):** `C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-brain.exe doctor --contagem`
* **Gate (DSL):** `exit_code == 0`
* **Spec Ref:** `AC-E01.3, AC-E08.5, AC-E10.7`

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
