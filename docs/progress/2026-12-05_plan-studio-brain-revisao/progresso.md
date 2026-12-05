---
schema: progresso.v1
iniciativa: "SB"
plano: "docs/plans/2026-12-05_PLAN_STUDIO_BRAIN_REVISAO.md"
atualizado_em: "2026-12-05T00:00:00Z"
---

# Progresso Vivo: SB

> Gerado automaticamente a partir do estado validado por Gate. Não edite à mão.

## Resumo

| Total | Aprovados (PASSED) | Em andamento (IN_PROGRESS) | Reprovados (FAILED) | Bloqueados (BLOCKED) | Pendentes (PENDING) |
|---:|---:|---:|---:|---:|---:|
| 28 | 0 | 0 | 0 | 0 | 28 |

## Ponto de Retomada (Em Andamento)

| Ticket | Épico | Responsável | Último registro |
|---|---|---|---|
| nenhum | - | - | - |

## Reprovados ou Bloqueados

| Ticket | Épico | Estado | Exit | Prova |
|---|---|---|---:|---|
| nenhum | - | - | - | - |

## Pendentes

| Ticket | Épico | Título | Critérios |
|---|---|---|---|
| `TICK-SB-01` | E01 | [AUDITORIA: PARCIAL] Bootstrap do modulo Go studio-brain (go 1.24, modernc.org/sqlite), cmd/server, platform/database, migrations/0001_init.sql, AGENTS.md, MAPA_MODULOS.md e arch_test.go | AC-E10.5 |
| `TICK-SB-02` | E01 | [AUDITORIA: FEITO] Platform httpkit e auth local: bind loopback, cookie studio_brain_session em /entrar, CSP, anti-CSRF, /health, /ready e POST /api/backup | AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4 |
| `TICK-SB-24` | E01 | [NOVO - SANEAMENTO] Completar internal/platform (config, errs, uuid, eventbus, audit, svckit), migrations/0002_expansao.sql (8 harnesses, custo, contexto 120k, audit_log) e remover internal/browser intruso | AC-E10.9 |
| `TICK-SB-03` | E02 | [REVISADO] Fatia ingestao: modelo canonico com 8 harnesses (inclui orca e legoloop), chave harness:id, normalizacao USER_REQUEST e projeto por cwd/.git sem executar git | AC-E01.4, AC-E01.9, AC-E01.10 |
| `TICK-SB-08` | E02 | [AUDITORIA: FEITO] Fatia redacao: camadas de contexto, formato e valor (minimo 6, token inteiro, 2 classes ate 11, sufixos _USER/_USERNAME/_LOGIN/_EMAIL), listas por SHA-256 | AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5 |
| `TICK-SB-09` | E02 | [REVISADO] Fatia cofre: segmentos gzip so de acrescimo (acrescimo, base, linhas), leitura reconstituida com os.OpenRoot e ligar subcomando CLI cofre ler no main.go | AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5 |
| `TICK-SB-10` | E02 | [REVISADO] Fatia sessao: repositorio de sessao, turno, evento e marcacao (incluindo custo_estimado_usd, max_tokens_turno, adotada_por_nativo) e parser de marcacoes | AC-E03.1, AC-E03.2, AC-E03.3 |
| `TICK-SB-11` | E02 | [REVISADO] Fatia busca: FTS5 unicode61 remove_diacritics 2, BM25 snippet, recall teto 4 KB (max 12 KB), escape FTS5 e rota GET /api/busca; BenchmarkRecall p95 < 300 ms | AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1 |
| `TICK-SB-04` | E03 | [REVISADO] Adaptadores jsonl claude (subagents/, is_error, cwd, gitBranch, tokens usage) e omp (aninhados, toolResult isError, tokens) sobre fixtures sinteticas | AC-E01.7, AC-E01.8 |
| `TICK-SB-05` | E03 | [CORRECAO CRITICA] Adaptador agy: ler PLANNER_RESPONSE + tool_calls + Tokens, buffer Scanner > 64KB, remover hardcode sessao_sem_transcript, cobrir antigravity e antigravity-cli | AC-E01.7, AC-E01.13 |
| `TICK-SB-06` | E03 | [REVISADO] Adaptadores SQLite opencode (uniao session e session_v2) e mimo em mode=ro, parent_id, part tool state.status=error e extracao de tokens/modelo | AC-E01.2, AC-E01.7 |
| `TICK-SB-07` | E03 | [REVISADO] Adaptador hermes em mode=ro: sessions e messages, parent_session_id, erro de tool e extracao de tokens de session_model_usage | AC-E01.7 |
| `TICK-SB-25` | E03 | [NOVO] Adaptador orca em mode=ro: agent-session-domain.db (agent_session_records, journal_items), orchestration.db (runs, messages, worker_dispatches), worktree-history, tokens e adopted_native_id | AC-E01.7, AC-E01.11 |
| `TICK-SB-26` | E03 | [NOVO] Adaptador legoloop em leitura pura: .aidd/execucoes/*/estado.json, docs/progress/*/progresso.json, projetos/**/MEMORIA.json, memoria-execucao.json e .legoloop/chats/*.json | AC-E01.7, AC-E01.12 |
| `TICK-SB-12` | E04 | [REVISADO] Orquestracao e wiring completo: ingestao service/repository dos 8 harnesses, CLI (serve, ingest, recall, cofre ler, gatilho, doctor --contagem) e injecao de todas as fatias no main.go | AC-E01.1, AC-E01.3, AC-E01.5, AC-E01.6 |
| `TICK-SB-13` | E04 | Corpus de 50 segredos plantados com zero vazamento em todas as tabelas de texto e reindexacao a partir do cofre (GET/POST/DELETE /api/redacao/* e POST /api/redacao/reindexar 202) | AC-E02.6, AC-E02.7 |
| `TICK-SB-14` | E04 | [REVISADO: COMPLETAR PARCIAL] Cursor por fonte e varredura incremental (tamanho e mtime, deslocamento em bytes, marca SQLite) a cada 60 s com testing/synctest e CLI ingest --varrer | AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4 |
| `TICK-SB-16` | E04 | Jobs de ingest assincronos: POST /api/ingest/jobs 202 com jobId, GET do job, SSE de progresso por harness em tempo real e GET /api/ingest/estado | AC-NF.2 |
| `TICK-SB-17` | E04 | [REVISADO] API das abas na fatia sessao: painel, projetos com linha do tempo por cursor, 8 harnesses, calendario, sessao turno a turno, exportacao Markdown e marca de fonte apagada | AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5 |
| `TICK-SB-18` | E04 | [REVISADO] Fatia lancador: modelos por harness e perfil com {id} {cwd} {model} {effort}, padroes dos 8 harnesses (inclui orca e legoloop), cd seguro e botao inativo sem binario ou fonte apagada | AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4 |
| `TICK-SB-19` | E04 | [REVISADO] Fatia retencao: sentinelas de cleanupPeriodDays, fonte apagada, disco do cofre abaixo de 10 GB, gatilho mudo 24 h e contexto >= 120k tokens, sem duplicar alerta | AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5 |
| `TICK-SB-27` | E04 | [NOVO] Custo USD, Sentinela 120k (TDAH Agentico) e Card de Resgate: calculo de gasto por app/modelo sem dupla soma (adotada_por_nativo), alerta >= 120k tokens e resumo ultimo prompt + erros | AC-E07.9 |
| `TICK-SB-15` | E05 | [CORRECAO CRITICA - REMOVER STUBS] Fatia gatilho real: substituir time.Sleep e stubs por ingest --harness --sessao <= 5s, instalar/testar/remover com backup datado e tarefa agendada Windows | AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8 |
| `TICK-SB-20` | E06 | [REVISADO] Frontend Modo A: tokens Orchid AAA, cabecalho 56 px com busca e 3 icon-btn, 5 abas + seletor 8 harnesses + painel custo USD + alerta 120k + resgate, gaveta 440 px e modais proprios | AC-E07.6, AC-E07.7, AC-E07.8 |
| `TICK-SB-21` | E06 | [REVISADO] Quality Gate e pacote: gate_test.go (modais, emojis, hex, mode=ro, cofre fora do HTTP, zero stubs, contraste), studio-app.json, Dockerfile, docker-stack.yml, build.bat e build.sh | AC-E10.6, AC-E10.8 |
| `TICK-SB-28` | E06 | [NOVO] Build final CGO_ENABLED=0 (studio-brain.exe), smoke dos subcomandos CLI (serve, ingest, recall, cofre ler, gatilho, doctor) e atualizacao de MAPA_MODULOS.md | AC-E10.10 |
| `TICK-SB-22` | E07 | Portas universais: skill legoloop-brain no Cofre do LegoLoop chamando studio-brain recall, /brain nativo gerado para os harnesses com pasta provada e instrucao global so com aprovacao | AC-E06.5, AC-E06.6, AC-E06.7 |
| `TICK-SB-23` | E08 | [REVISADO] Aceite real: carga inicial das 8 fontes com doctor --contagem saida 0, teste do lancador, prints 1280 px e 390 px nos dois temas e docs/caderno-auditoria.html | AC-E01.3, AC-E08.5, AC-E10.7 |

## Aprovados com Prova

| Ticket | Épico | Exit | Prova | Atualizado em |
|---|---|---:|---|---|
| nenhum | - | - | - | - |
