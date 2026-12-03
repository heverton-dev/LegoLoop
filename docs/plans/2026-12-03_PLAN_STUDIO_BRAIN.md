---
id: PLAN-2026-12-03_ROUTE_STUDIO_BRAIN
status: APPROVED
date: 2026-12-03
schema_version: 2
upstream: [2026-12-03_SPEC_STUDIO_BRAIN]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E01.6, AC-E01.7, AC-E01.8, AC-E01.9, AC-E01.10, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E02.6, AC-E02.7, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8, AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1, AC-NF.2, AC-E06.5, AC-E06.6, AC-E06.7, AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5, AC-E07.6, AC-E07.7, AC-E07.8, AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4, AC-E08.5, AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5, AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4, AC-E10.5, AC-E10.6, AC-E10.7, AC-E10.8]
---

# 🗺️ PLAN: Studio Brain • memória de longuíssimo prazo das sessões dos 6 harnesses (fase 1)

> **Status:** Em Planejamento  
> **Data:** 2026-12-03  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md](../intents/2026-12-03_INTENT_STUDIO_BRAIN.md)  
> **Referência da Especificação:** [docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md](../specs/2026-12-03_SPEC_STUDIO_BRAIN.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-03_ROUTE_STUDIO_BRAIN.json](../routes/2026-12-03_ROUTE_STUDIO_BRAIN.json)  
> **Template:** TEMPLATE_PLAN.md v2.2.0 (espelha TEMPLATE_ROUTE.json v2.2.0)  

---

## 1. Estratégia de Execução & Governança de Loteamento

* **Engine:** `orchestrix_hermetic` (execução isolada por Peça, sem context bloat)
* **Nível de Supervisão:** `epic`
* **Permissão de Subagentes:** `false` ou `ephemeral` (AGENTS.md, regra 4: agente de harness proibido; subagente efêmero só com as seis condições)
* **TDD Estrito:** `true` (Red ➔ Green ➔ Refactor obrigatório antes de qualquer código de produção)
* **Limite de Workers Paralelos:** `2`
* **Timeout Padrão por Peça:** `900s` (ajuste aprovado no Stop-Gate 03: todos os `validation_cmd` têm teto de 300 s a 900 s)
* **Política de Rollback:** global `abort_processo`; por nó `stash_changes`

---

## 2. Mapa Geral de Épicos & Rastreabilidade de Critérios

| Épico ID | Nome do Épico | Total Tickets | Critérios de Aceite Cobertos | Natureza Dominante |
|---|---|---|---|---|
| **E01** | Épico E01 | 2 | `AC-E10.5`, `AC-E10.1`, `AC-E10.2`, `AC-E10.3`, `AC-E10.4` | `micro` |
| **E02** | Épico E02 | 5 | `AC-E01.4`, `AC-E01.9`, `AC-E01.10`, `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4`, `AC-E02.5`, `AC-E04.1`, `AC-E04.2`, `AC-E04.3`, `AC-E04.4`, `AC-E04.5`, `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4`, `AC-NF.1` | `micro` |
| **E03** | Épico E03 | 4 | `AC-E01.7`, `AC-E01.8`, `AC-E01.7`, `AC-E01.2`, `AC-E01.7`, `AC-E01.7` | `micro` |
| **E04** | Épico E04 | 7 | `AC-E01.1`, `AC-E01.3`, `AC-E01.5`, `AC-E01.6`, `AC-E02.6`, `AC-E02.7`, `AC-E05.1`, `AC-E05.2`, `AC-E05.3`, `AC-E05.4`, `AC-NF.2`, `AC-E07.1`, `AC-E07.2`, `AC-E07.3`, `AC-E07.4`, `AC-E07.5`, `AC-E08.1`, `AC-E08.2`, `AC-E08.3`, `AC-E08.4`, `AC-E09.1`, `AC-E09.2`, `AC-E09.3`, `AC-E09.4`, `AC-E09.5` | `micro` |
| **E05** | Épico E05 | 1 | `AC-E05.5`, `AC-E05.6`, `AC-E05.7`, `AC-E05.8` | `micro` |
| **E06** | Épico E06 | 2 | `AC-E07.6`, `AC-E07.7`, `AC-E07.8`, `AC-E10.6`, `AC-E10.8` | `micro` |
| **E07** | Épico E07 | 1 | `AC-E06.5`, `AC-E06.6`, `AC-E06.7` | `micro` |
| **E08** | Épico E08 | 1 | `AC-E01.3`, `AC-E08.5`, `AC-E10.7` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SB-01` — Bootstrap do modulo Go studio-brain (go 1.24, modernc.org/sqlite) com cmd/server, platform config/errs/uuid/database (WAL, migrations embed, VACUUM INTO), migrations/0001_init.sql, AGENTS.md, MAPA_MODULOS.md e arch_test.go
* **Iniciativa:** `SB` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/go.mod, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/database/database.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0001_init.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/AGENTS.md, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E10.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/arch_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/go.mod, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/database/database.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/migrations/0001_init.sql, C:/Users/trcnologia/Desktop/APPS/studio-brain/arch_test.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/AGENTS.md, C:/Users/trcnologia/Desktop/APPS/studio-brain/MAPA_MODULOS.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./... < /dev/null')`
* **Spec Ref:** `AC-E10.5`

#### Ticket `TICK-SB-02` — Platform httpkit e auth local: bind so loopback, token local do primeiro boot trocado por cookie studio_brain_session em /entrar, CSP sem origem externa, anti-CSRF, /health, /ready e POST /api/backup
* **Iniciativa:** `SB` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/auth/auth.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E10.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/auth/auth.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/platform/httpkit/httpkit_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/platform/... < /dev/null')`
* **Spec Ref:** `AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SB-03` — Fatia ingestao: modelo canonico (Unidade, Turno, Evento, Lote), chave harness:id, normalizacao de pedido (USER_REQUEST) e projeto por cwd com raiz .git sem executar git
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/projeto.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/projeto.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E01.4, AC-E01.9, AC-E01.10`

#### Ticket `TICK-SB-08` — Fatia redacao: camadas de contexto, formato e valor (minimo 6, token inteiro, 2 classes ate 11, sufixos _USER/_USERNAME/_LOGIN/_EMAIL), listas de inclusao e excecao so por SHA-256
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/repository.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/redacao/... < /dev/null')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5`

#### Ticket `TICK-SB-09` — Fatia cofre: segmentos gzip so de acrescimo (acrescimo, base, linhas), leitura reconstituida e comando cofre ler, sem rota HTTP
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/repository.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/cofre/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/cofre/... < /dev/null')`
* **Spec Ref:** `AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5`

#### Ticket `TICK-SB-10` — Fatia sessao: repositorio de sessao, turno, evento e marcacao; parser de marcacoes (#anticorpo, #padrao, #lei, #aprendizado) so em mensagem do usuario, inicio de linha e fora de bloco de codigo
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/marcacao.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/model.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/marcacao.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/sessao/... < /dev/null')`
* **Spec Ref:** `AC-E03.1, AC-E03.2, AC-E03.3`

#### Ticket `TICK-SB-11` — Fatia busca: tabela trecho com FTS5 unicode61 remove_diacritics 2, BM25 com snippet, recall CLI com teto 4 KB (max 12 KB), filtros e escape de sintaxe FTS5; BenchmarkRecall p95 < 300 ms
* **Iniciativa:** `SB` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/repository.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E06.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/busca/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 600s go test -run . -bench BenchmarkRecall ./internal/busca/... < /dev/null')`
* **Spec Ref:** `AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SB-04` — Adaptadores jsonl claude (com subagents/ ligados a sessao-mae, is_error, cwd, gitBranch) e omp (aninhados, toolResult isError) sobre fixtures sinteticas
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_claude.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_omp.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/claude, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/omp` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_claude.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_omp.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/claude, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/omp`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E01.7, AC-E01.8`

#### Ticket `TICK-SB-05` — Adaptador agy: transcript_full.jsonl, workspace por history.jsonl, pasta sem transcript como so_metadado, erro em status=ERROR ou type=ERROR_MESSAGE
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/agy` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_agy.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/testdata/agy`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E01.7`

#### Ticket `TICK-SB-06` — Adaptadores SQLite opencode (uniao session e session_v2) e mimo em mode=ro, parent_id como sessao-mae, part tool com state.status=error
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_mimo.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_opencode.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_mimo.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E01.2, AC-E01.7`

#### Ticket `TICK-SB-07` — Adaptador hermes em mode=ro: sessions e messages, parent_session_id, erro de tool por error nao nulo, success=false ou exit_code diferente de 0
* **Iniciativa:** `SB` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-03","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/fonte_hermes.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E01.7`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SB-12` — Orquestracao do ingest: carga inicial com interfaces Redator, GravadorCofre, GravadorSessao e GravadorBusca injetadas no main, fontes intactas, gate de mode=ro e doctor --contagem
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-04","TICK-SB-05","TICK-SB-06","TICK-SB-07","TICK-SB-08","TICK-SB-09","TICK-SB-10","TICK-SB-11","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/repository.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/cmd/server/main.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./... < /dev/null')`
* **Spec Ref:** `AC-E01.1, AC-E01.3, AC-E01.5, AC-E01.6`

#### Ticket `TICK-SB-13` — Corpus de 50 segredos plantados com zero vazamento em todas as tabelas de texto e reindexacao a partir do cofre (POST /api/redacao/reindexar 202)
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/reindexar.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E02.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/corpus_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/redacao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/reindexar.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/corpus_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/... < /dev/null')`
* **Spec Ref:** `AC-E02.6, AC-E02.7`

#### Ticket `TICK-SB-14` — Cursor por fonte e varredura incremental (tamanho e mtime, deslocamento em bytes, marca SQLite) a cada 60 s com testing/synctest e comando ingest --varrer sem porta HTTP
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/cursor.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/cursor.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/varredura_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4`

#### Ticket `TICK-SB-16` — Jobs de ingest assincronos: POST /api/ingest/jobs 202 com jobId, GET do job, SSE de progresso por harness e GET /api/ingest/estado
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","TICK-SB-02","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-NF.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/ingestao/handler_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/ingestao/... < /dev/null')`
* **Spec Ref:** `AC-NF.2`

#### Ticket `TICK-SB-17` — API das abas na fatia sessao: painel, projetos com linha do tempo por cursor, harness, calendario, sessao turno a turno, exportacao Markdown com cerca dinamica e marca de fonte apagada
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-12","TICK-SB-02","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E07.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/sessao/handler_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/sessao/... < /dev/null')`
* **Spec Ref:** `AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5`

#### Ticket `TICK-SB-18` — Fatia lancador: modelos por harness e perfil com {id} {cwd} {model} {effort}, padroes dos 6 harnesses, cd no cwd com aspas seguras, botao inativo sem binario no PATH ou com fonte apagada
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-02","TICK-SB-10","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/handler.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E08.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/lancador/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/lancador/... < /dev/null')`
* **Spec Ref:** `AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4`

#### Ticket `TICK-SB-19` — Fatia retencao: sentinela de cleanupPeriodDays, fonte apagada, disco do cofre abaixo de 10 GB e gatilho mudo por 24 h, sem alerta duplicado
* **Iniciativa:** `SB` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-14","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/handler.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E09.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/handler.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/retencao/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/retencao/... < /dev/null')`
* **Spec Ref:** `AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-SB-15` — Fatia gatilho: comando ingest --harness --sessao com teto de 5 s e saida 0; instalar, testar e remover o gatilho dos 6 harnesses com copia de seguranca datada; tarefa agendada do Windows para ingest --varrer
* **Iniciativa:** `SB` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-14","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/harness.go` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E05.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/harness.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/internal/gatilho/service_test.go`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test ./internal/gatilho/... < /dev/null')`
* **Spec Ref:** `AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-SB-20` — Frontend Modo A: tokens Orchid com brand-text AAA, cabecalho 56 px com busca e 3 icon-btn, 5 abas, gaveta 440 px (Manual, Configuracoes, Conta & Backup), barra inferior mobile, rodape MIT, modais proprios
* **Iniciativa:** `SB` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-16","TICK-SB-17","TICK-SB-18","TICK-SB-19","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/web/index.html, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/tokens/tokens.css, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/app.js, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/manifest.webmanifest` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E07.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/web/index.html, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/tokens/tokens.css, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/app.js, C:/Users/trcnologia/Desktop/APPS/studio-brain/web/manifest.webmanifest`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 300s go test -tags=gate ./... < /dev/null')`
* **Spec Ref:** `AC-E07.6, AC-E07.7, AC-E07.8`

#### Ticket `TICK-SB-21` — Quality Gate e pacote: gate_test.go (modais, emojis, hex, mode=ro, cofre fora do HTTP, contraste), studio-app.json estrito, Dockerfile, docker-stack.yml, build.bat, build.sh, .env.example e excecao D4 no AGENTS.md
* **Iniciativa:** `SB` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-20","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-app.json, C:/Users/trcnologia/Desktop/APPS/studio-brain/Dockerfile, C:/Users/trcnologia/Desktop/APPS/studio-brain/docker-stack.yml, C:/Users/trcnologia/Desktop/APPS/studio-brain/build.bat` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E10.6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `C:/Users/trcnologia/Desktop/APPS/studio-brain/gate_test.go`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/gate_test.go, C:/Users/trcnologia/Desktop/APPS/studio-brain/studio-app.json, C:/Users/trcnologia/Desktop/APPS/studio-brain/Dockerfile, C:/Users/trcnologia/Desktop/APPS/studio-brain/docker-stack.yml, C:/Users/trcnologia/Desktop/APPS/studio-brain/build.bat`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 600s go vet ./... < /dev/null && timeout 600s go test -race -tags=gate ./... < /dev/null && timeout 300s govulncheck ./... < /dev/null')`
* **Spec Ref:** `AC-E10.6, AC-E10.8`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-SB-22` — Portas universais: skill legoloop-brain no Cofre do LegoLoop chamando studio-brain recall, /brain nativo gerado para os harnesses com pasta provada e linha de instrucao global so com aprovacao
* **Iniciativa:** `SB` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-11","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-brain/SKILL.md` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E06.5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-brain/SKILL.md`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: timeout 60s legoloop espinha verificar < /dev/null')`
* **Spec Ref:** `AC-E06.5, AC-E06.6, AC-E06.7`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-SB-23` — Aceite real: carga inicial das 6 fontes com doctor --contagem saida 0, teste manual do lancador nos 6 harnesses, prints 1280 px e 390 px nos dois temas e docs/caderno-auditoria.html
* **Iniciativa:** `SB` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SB-15","TICK-SB-21","TICK-SB-22","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `900s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `C:/Users/trcnologia/Desktop/APPS/studio-brain/docs/caderno-auditoria.html` · Spec Anchor `docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md#AC-E01.3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `C:/Users/trcnologia/Desktop/APPS/studio-brain/docs/caderno-auditoria.html`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: cd C:/Users/trcnologia/Desktop/APPS/studio-brain && timeout 900s ./studio-brain.exe doctor --contagem < /dev/null')`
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
*Plano de execução fatiado com 23 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
