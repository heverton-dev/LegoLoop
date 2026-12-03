---
schema: progresso.v1
iniciativa: "SB"
plano: "docs/plans/2026-12-03_PLAN_STUDIO_BRAIN.md"
atualizado_em: "2026-12-03T00:00:00Z"
---

# Progresso Vivo: SB

> Gerado automaticamente a partir do estado validado por Gate. Não edite à mão.

## Resumo

| Total | Aprovados (PASSED) | Em andamento (IN_PROGRESS) | Reprovados (FAILED) | Bloqueados (BLOCKED) | Pendentes (PENDING) |
|---:|---:|---:|---:|---:|---:|
| 23 | 0 | 0 | 0 | 0 | 23 |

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
| `TICK-SB-01` | E01 | Bootstrap do modulo Go studio-brain (go 1.24, modernc.org/sqlite) com cmd/server, platform config/errs/uuid/database (WAL, migrations embed, VACUUM INTO), migrations/0001_init.sql, AGENTS.md, MAPA_MODULOS.md e arch_test.go | AC-E10.5 |
| `TICK-SB-02` | E01 | Platform httpkit e auth local: bind so loopback, token local do primeiro boot trocado por cookie studio_brain_session em /entrar, CSP sem origem externa, anti-CSRF, /health, /ready e POST /api/backup | AC-E10.1, AC-E10.2, AC-E10.3, AC-E10.4 |
| `TICK-SB-03` | E02 | Fatia ingestao: modelo canonico (Unidade, Turno, Evento, Lote), chave harness:id, normalizacao de pedido (USER_REQUEST) e projeto por cwd com raiz .git sem executar git | AC-E01.4, AC-E01.9, AC-E01.10 |
| `TICK-SB-08` | E02 | Fatia redacao: camadas de contexto, formato e valor (minimo 6, token inteiro, 2 classes ate 11, sufixos _USER/_USERNAME/_LOGIN/_EMAIL), listas de inclusao e excecao so por SHA-256 | AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5 |
| `TICK-SB-09` | E02 | Fatia cofre: segmentos gzip so de acrescimo (acrescimo, base, linhas), leitura reconstituida e comando cofre ler, sem rota HTTP | AC-E04.1, AC-E04.2, AC-E04.3, AC-E04.4, AC-E04.5 |
| `TICK-SB-10` | E02 | Fatia sessao: repositorio de sessao, turno, evento e marcacao; parser de marcacoes (#anticorpo, #padrao, #lei, #aprendizado) so em mensagem do usuario, inicio de linha e fora de bloco de codigo | AC-E03.1, AC-E03.2, AC-E03.3 |
| `TICK-SB-11` | E02 | Fatia busca: tabela trecho com FTS5 unicode61 remove_diacritics 2, BM25 com snippet, recall CLI com teto 4 KB (max 12 KB), filtros e escape de sintaxe FTS5; BenchmarkRecall p95 < 300 ms | AC-E06.1, AC-E06.2, AC-E06.3, AC-E06.4, AC-NF.1 |
| `TICK-SB-04` | E03 | Adaptadores jsonl claude (com subagents/ ligados a sessao-mae, is_error, cwd, gitBranch) e omp (aninhados, toolResult isError) sobre fixtures sinteticas | AC-E01.7, AC-E01.8 |
| `TICK-SB-05` | E03 | Adaptador agy: transcript_full.jsonl, workspace por history.jsonl, pasta sem transcript como so_metadado, erro em status=ERROR ou type=ERROR_MESSAGE | AC-E01.7 |
| `TICK-SB-06` | E03 | Adaptadores SQLite opencode (uniao session e session_v2) e mimo em mode=ro, parent_id como sessao-mae, part tool com state.status=error | AC-E01.2, AC-E01.7 |
| `TICK-SB-07` | E03 | Adaptador hermes em mode=ro: sessions e messages, parent_session_id, erro de tool por error nao nulo, success=false ou exit_code diferente de 0 | AC-E01.7 |
| `TICK-SB-12` | E04 | Orquestracao do ingest: carga inicial com interfaces Redator, GravadorCofre, GravadorSessao e GravadorBusca injetadas no main, fontes intactas, gate de mode=ro e doctor --contagem | AC-E01.1, AC-E01.3, AC-E01.5, AC-E01.6 |
| `TICK-SB-13` | E04 | Corpus de 50 segredos plantados com zero vazamento em todas as tabelas de texto e reindexacao a partir do cofre (POST /api/redacao/reindexar 202) | AC-E02.6, AC-E02.7 |
| `TICK-SB-14` | E04 | Cursor por fonte e varredura incremental (tamanho e mtime, deslocamento em bytes, marca SQLite) a cada 60 s com testing/synctest e comando ingest --varrer sem porta HTTP | AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4 |
| `TICK-SB-16` | E04 | Jobs de ingest assincronos: POST /api/ingest/jobs 202 com jobId, GET do job, SSE de progresso por harness e GET /api/ingest/estado | AC-NF.2 |
| `TICK-SB-17` | E04 | API das abas na fatia sessao: painel, projetos com linha do tempo por cursor, harness, calendario, sessao turno a turno, exportacao Markdown com cerca dinamica e marca de fonte apagada | AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.5 |
| `TICK-SB-18` | E04 | Fatia lancador: modelos por harness e perfil com {id} {cwd} {model} {effort}, padroes dos 6 harnesses, cd no cwd com aspas seguras, botao inativo sem binario no PATH ou com fonte apagada | AC-E08.1, AC-E08.2, AC-E08.3, AC-E08.4 |
| `TICK-SB-19` | E04 | Fatia retencao: sentinela de cleanupPeriodDays, fonte apagada, disco do cofre abaixo de 10 GB e gatilho mudo por 24 h, sem alerta duplicado | AC-E09.1, AC-E09.2, AC-E09.3, AC-E09.4, AC-E09.5 |
| `TICK-SB-15` | E05 | Fatia gatilho: comando ingest --harness --sessao com teto de 5 s e saida 0; instalar, testar e remover o gatilho dos 6 harnesses com copia de seguranca datada; tarefa agendada do Windows para ingest --varrer | AC-E05.5, AC-E05.6, AC-E05.7, AC-E05.8 |
| `TICK-SB-20` | E06 | Frontend Modo A: tokens Orchid com brand-text AAA, cabecalho 56 px com busca e 3 icon-btn, 5 abas, gaveta 440 px (Manual, Configuracoes, Conta & Backup), barra inferior mobile, rodape MIT, modais proprios | AC-E07.6, AC-E07.7, AC-E07.8 |
| `TICK-SB-21` | E06 | Quality Gate e pacote: gate_test.go (modais, emojis, hex, mode=ro, cofre fora do HTTP, contraste), studio-app.json estrito, Dockerfile, docker-stack.yml, build.bat, build.sh, .env.example e excecao D4 no AGENTS.md | AC-E10.6, AC-E10.8 |
| `TICK-SB-22` | E07 | Portas universais: skill legoloop-brain no Cofre do LegoLoop chamando studio-brain recall, /brain nativo gerado para os harnesses com pasta provada e linha de instrucao global so com aprovacao | AC-E06.5, AC-E06.6, AC-E06.7 |
| `TICK-SB-23` | E08 | Aceite real: carga inicial das 6 fontes com doctor --contagem saida 0, teste manual do lancador nos 6 harnesses, prints 1280 px e 390 px nos dois temas e docs/caderno-auditoria.html | AC-E01.3, AC-E08.5, AC-E10.7 |

## Aprovados com Prova

| Ticket | Épico | Exit | Prova | Atualizado em |
|---|---|---:|---|---|
| nenhum | - | - | - | - |
