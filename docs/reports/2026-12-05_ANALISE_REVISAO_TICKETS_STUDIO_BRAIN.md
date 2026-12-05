# Relatório Técnico — Auditoria, Revisão e Expansão dos Tickets do `studio-brain` (Orca + LegoLoop + 120k)

**Data:** 2026-12-05  
**Escopo:** Revisão completa dos 23 tickets originais (`2026-12-03_TICKETS_STUDIO_BRAIN.json`), análise de schema dos novos adaptadores (**Orca** e **LegoLoop**) e geração do plano revisado de **28 tickets** (`2026-12-05_TICKETS_STUDIO_BRAIN_REVISAO.json`).

---

## 1. Diagnóstico Factual do Código Atual (`C:/Users/trcnologia/Desktop/APPS/studio-brain`)

A suíte Go atual passa nos 13 pacotes existentes (`go test -count=1 ./...`, exit 0), mas a inspeção arquivo a arquivo revelou **lacunas estruturais e stubs** que impediam o app de funcionar de ponta a ponta:

| Ticket | Estado Real | Evidência e Defeitos Encontrados | Ação na Revisão |
|---|---|---|---|
| `TICK-SB-01` | **Parcial** | Tem `database.go`, `migrations/0001_init.sql`, `arch_test.go`, `cmd/server/main.go`; faltam `platform/{config,errs,uuid,eventbus,audit,svckit}`, falta tabela `audit_log` no SQL, e existe pacote intruso `internal/browser/cardapio.go` quebrando `govulncheck` (`undefined: Par`). | Dividido: `TICK-SB-01` + novo `TICK-SB-24` (saneamento, platform completo e `migrations/0002_expansao.sql`). |
| `TICK-SB-02` | **Feito** | `internal/platform/httpkit` e `auth` implementados e testados (loopback, cookie, CSP, CSRF, `/health`, `/ready`, `/api/backup`). | Mantido e validado com `go -C ... test`. |
| `TICK-SB-03` | **Feito (revisar)** | `ingestao/model.go` e `projeto.go` testados; `Harness` e SQLite `CHECK` limitados a 6 harnesses. | Expandido para 8 harnesses (`orca`, `legoloop`). |
| `TICK-SB-04` | **Feito (revisar)** | `fonte_claude.go` e `fonte_omp.go` implementados; precisam extrair `Tokens` de uso. | Revisado para preencher `Lote.Tokens`. |
| `TICK-SB-05` | **Bug Crítico** | `fonte_agy.go` tem hardcode `strings.Contains(dirPath, "sessao_sem_transcript")`, lê `AGENT_RESPONSE` em vez de `PLANNER_RESPONSE`, usa `bufio.Scanner` de 64 KB e não extrai `input_tokens`/`cache_read_tokens`/`output_tokens`/`tool_calls`. | Corrigido explicitamente (`AC-E01.13`). |
| `TICK-SB-06` | **Feito (revisar)** | `fonte_opencode.go` e `fonte_mimo.go` implementados (`mode=ro`); revisar extração de modelo/tokens. | Revisado para preencher tokens/modelo. |
| `TICK-SB-07` | **Feito (revisar)** | `fonte_hermes.go` implementado (`mode=ro`); enriquecer com `session_model_usage`. | Revisado com `session_model_usage`. |
| `TICK-SB-08` | **Feito** | `internal/redacao/service.go` e `repository.go` implementados e testados. | Mantido; API HTTP entra em `TICK-SB-13`. |
| `TICK-SB-09` | **Feito (falta CLI)** | `internal/cofre/service.go` e `repository.go` implementados; falta ligar `cofre ler` no `cmd/server/main.go`. | CLI integrado em `TICK-SB-12`. |
| `TICK-SB-10` | **Feito (revisar)** | `internal/sessao` (`model.go`, `repository.go`, `marcacao.go`) testado; precisa colunas `custo_estimado_usd`, `max_tokens_turno`, `adotada_por_nativo`. | Estendido via `TICK-SB-24` e `TICK-SB-10`. |
| `TICK-SB-11` | **Feito (falta CLI/HTTP)** | `internal/busca` FTS5 funciona (`BenchmarkRecall` `39.85 p95-ms < 300 ms`); faltam rota `GET /api/busca` e subcomando CLI `recall`. | Rota adicionada em `TICK-SB-11`; CLI em `TICK-SB-12`. |
| `TICK-SB-14` | **Parcial** | Existe apenas `cursor.go` e `varredura_test.go`; falta `varredura.go` (timer 60 s `testing/synctest`) e `ingest --varrer`. | Completar em `TICK-SB-14`. |
| `TICK-SB-15` | **Stub Crítico** | `internal/gatilho/service.go` simula execução com `time.Sleep(10ms)` e `RemoverGatilho` retorna `nil` vazio (viola Lei 1 Zero Stubs). | Reescrita real em `TICK-SB-15` (`harness.go`, teto 5s, restore byte-a-byte). |
| `TICK-SB-12, 13, 16..23` | **Pendentes** | Arquivos de handler, `lancador`, `retencao`, frontend `web/`, `gate_test.go`, `studio-app.json`, skill e caderno não existem; `main.go` passa `nil` no roteador. | Revisados e conectados aos novos tickets `TICK-SB-24`..`28`. |
| **Todos `validation_cmd`** | **Defeito de Contrato** | Comandos antigos usavam `cd ... && timeout ... < /dev/null`, gerando fallback manual `prompt('Execute manualmente...')` no ROUTE/DAG. | Reescritos com `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain ...`, gerando gates mecânicos reais (`exit_code == 0`). |

---

## 2. Análise Técnica dos Novos Adaptadores (`internal/ingestao`)

### 2.1 Adaptador **Orca** (`fonte_orca.go`, `TICK-SB-25`, `AC-E01.11`)

Fontes locais inspecionadas em `C:/Users/trcnologia/AppData/Roaming/orca/` (sempre abertas com `file:<caminho>?mode=ro`):

1. **`agent-session-domain.db`**:
   - `agent_session_records` (275 registros): `session_id`, `adopted_native_id`, `record_json` (`provider`, `location.workspaceId`, `options.model`, `options.effort`, `conversationName`).
   - `journal_items` (55.781 itens): `session_id`, `ordinal`, `kind` (`message`, `tool-call`, `turn`, `diff`, `status`), `message_role` (`user`, `assistant`, `reasoning`, `tool`, `system`), `lifecycle_state` (`failed`, etc.), `producer_agent_id`, `producer_parent_ref`, `payload_json` (`observedAt`, `body.blocks[].text`, `body.name`, `body.input`, `body.state`, `body.output`).
   - `journal_chat_state` (275 registros): `workspace_id`, `last_activity_at`.
2. **`orchestration.db`**:
   - `runs` (35 linhas): `id`, `objective`, `coordinator_orca_session_id`, `created_at`, `updated_at`.
   - `messages` (264 linhas): `run_id`, `from_handle`, `to_handle`, `subject`, `body`, `type`, `priority`, `created_at`.
   - `worker_dispatches` (60 linhas) e `worker_dock_facts` (60 linhas): `dispatch_id`, `state`, `stage`, `worktree_id`, `last_error`, `model`, `reason`.
3. **Arquivos auxiliares JSON**:
   - `orca-usage-worktree-history.json`: mapeia `workspaceId` (ex.: `uuid::C:\Users\trcnologia\Desktop\LegoLoop`) para `cwd` e nome do projeto.
   - `orca-claude-usage-token-usage.json`, `orca-opencode-usage-token-usage.json`, `orca-codex-usage.json`: snapshots de `input_tokens`, `output_tokens`, `cached_input_tokens`.
4. **Regra anti-duplicação:** gravar `adotada_por_nativo = adopted_native_id` quando a sessão Orca encapsula uma sessão nativa do Claude/OpenCode; o painel financeiro (`TICK-SB-27`) evita somar o gasto duas vezes quando o par nativo também estiver no índice.

### 2.2 Adaptador **LegoLoop** (`fonte_legoloop.go`, `TICK-SB-26`, `AC-E01.12`)

Fontes locais inspecionadas em leitura pura (`os.Open` / `filepath.WalkDir`):

1. **`~/.aidd/execucoes/*/estado.json`** (schema `aidd.quadro.estado/2`):
   - `run_id`, `pipeline`, `chave`, `titulo`, `comando`, `pai` (vira `mae_chave`), `status` (`falhou`, etc.), `historico[]` (`em`, `etapa`, `evento`, `mensagem`), `parada.motivo`, `exit_code`.
2. **`docs/progress/*/progresso.json`** (em workspaces como `C:/Users/trcnologia/Desktop/LegoLoop`):
   - `iniciativa`, `plano`, `atualizado_em`, `tickets[]` (`id`, `epico`, `titulo`, `estado`, `responsavel`, `comando`, `exit_code`, `prova`).
3. **`projetos/**/MEMORIA.json` e `projetos/**/*memoria-execucao.json`**:
   - `onda` / `projeto`, `estado`, `etapa_atual`, `passos` (`status`, `detalhe`, `inicio`, `fim`), `artefatos`, `stop_gate_*`.
4. **`~/.legoloop/chats/*.json`**:
   - Perfis web (`schema_version: chat_perfil.v1`, `id`, `nome`, `url`) registrados como metadado de contexto.

---

## 3. Novos Tickets Adicionados (Expansão 23 -> 28 Tickets)

- **`TICK-SB-24` (E01):** Completa `internal/platform/{config,errs,uuid,eventbus,audit,svckit}`, adiciona `migrations/0002_expansao.sql` (`8` harnesses, `custo_estimado_usd`, `max_tokens_turno`, `adotada_por_nativo`, `alerta.tipo = 'contexto_alto'`, `audit_log`) e remove `internal/browser/` intruso (`AC-E10.9`).
- **`TICK-SB-25` (E03):** Adaptador **Orca** completo em `mode=ro` com fixtures sintéticas (`AC-E01.11`).
- **`TICK-SB-26` (E03):** Adaptador **LegoLoop** completo em leitura pura com fixtures sintéticas (`AC-E01.12`).
- **`TICK-SB-27` (E04):** Motor de **custo estimado USD**, sentinela **`>= 120.000` tokens** (`contexto_alto` contra TDAH agêntico / *Lost in the Middle*) e **card de resgate** (último prompt, último erro, curva de tokens e comando de retomada) (`AC-E07.9`).
- **`TICK-SB-28` (E06):** Build final `CGO_ENABLED=0` (`studio-brain.exe`), smoke de todos os subcomandos CLI e atualização de `MAPA_MODULOS.md` (`AC-E10.10`).

---

## 4. Artefatos da Revisão Gerados e Validados

- SPEC revisada: `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md`
- Tickets revisados (28): `docs/plans/2026-12-05_TICKETS_STUDIO_BRAIN_REVISAO.json`
- PLAN revisado: `docs/plans/2026-12-05_PLAN_STUDIO_BRAIN_REVISAO.md`
- ROUTE revisado: `docs/routes/2026-12-05_ROUTE_STUDIO_BRAIN_REVISAO.json`
- DAG revisado: `docs/dags/2026-12-05_DAG_STUDIO_BRAIN_REVISAO.json`
- Progresso inicializado: `docs/progress/2026-12-05_plan-studio-brain-revisao/progresso.{json,md}`
