# 2026-12-03 Análise do faz-session e proposta do BIG BRAIN

Origem do pedido: verificar o faz-session, o que entrega e como usar o script para um BIG BRAIN indexado.
Erro registrado: na primeira resposta eu procurei só no repositório e afirmei que o script não existia.
Causa: não consultei o PATH (`type -a faz-session`). Anticorpo: comando citado pelo usuário se procura primeiro com `type -a`.

## Cadeia real de execução

1. `~/.local/bin/faz-session` (bash, 3 linhas) executa `python faz_session.py`.
2. `~/.local/bin/faz_session.py` (36 linhas) procura `session_sync.py` em 5 lugares e roda o primeiro com `runpy`.
3. Os candidatos 1 a 4 não existem neste host (teste com `[ -f ]`). O script real é o candidato 5:
   `~/orca/workspaces/proj_stepo/feature-matt-penny/aidd-skills/aidd-orchestrate-session-sync/scripts/session_sync.py` (1.627 linhas, lido inteiro).

## Fontes que o script lê (6 harnesses)

| Harness | Fonte |
|---|---|
| agy | `~/.gemini/antigravity-cli/brain/<id>/.system_generated/logs/transcript_full.jsonl` + `history.jsonl` |
| claude | `~/.claude/projects/*/*.jsonl` |
| opencode | `~/.local/share/opencode/opencode.db` (somente leitura) |
| mimo | `~/.local/share/mimocode/mimocode.db` (somente leitura) |
| omp | `~/.omp/agent/sessions/*/*.jsonl` |
| hermes | `~/AppData/Local/hermes/state.db` (somente leitura) |

## O que entrega

- `~/Desktop/sessoes-agentes/<projeto>/<AAAA-MM>/<data>_<harness>_<id>.md` (e `.json` com `--format json|all`).
- Por projeto: `historico_sessoes.json` + `INDICE_PROJETO.md`. Na raiz: `historico_geral.json` + `INDICE_GERAL.md`.
- Telemetria de tokens (input, thinking, output, cache) e comandos de retomada por harness.
- Cache por mtime; `--resume` gera `RESUMO_SESSOES.md`.
- Estado atual no disco: 61 sessões em 3 projetos (`INDICE_GERAL.md`), 65 arquivos `.md`, 876 KB.
- Fonte disponível e não sincronizada: 526 transcrições Claude (943 MB) e 662 pastas no brain do agy.

## Limites do script para virar cérebro

1. Os parsers guardam só texto de prompt e de resposta. Descartam `tool_use`, `tool_result`, erros e `thinking`
   (`parse_claude_transcript`, ramo `is_tool_result: continue`). Os anticorpos nascem justamente de erro de ferramenta e de correção do usuário.
2. `--update` existe no argparse e o `main()` nunca lê `args.update`. `clean_legacy_json` também não é usado.
3. `--resume` reescreve os `.md` (chama `sync_session_to_disk`), não é só leitura.
4. O nome de projeto Claude remove prefixos de caminho fixos no código (acoplado a este host).
5. Saída é Markdown com tabelas; não há índice de busca (sem FTS, sem embeddings).

## Achado extra

Já existe `~/.aidd-bigbrain/bin/bigbrain.exe` (Go, "AIDD meta-orchestrator": doctor, registry, route, run, hooks secret-guard e leak-scan).
O novo índice deve morar nele (subcomandos `ingest` e `recall`), e não num binário paralelo com nome igual.

## Proposta

1. Ingestão: `faz-session --all --format json` como camada de normalização dos 6 harnesses.
   Ajuste no parser: guardar também erros de ferramenta (`tool_result` com `is_error`) e o texto do usuário que corrige o agente.
2. Índice: `~/.aidd-bigbrain/brain.db` (SQLite 3.50.4, FTS5 confirmado com `unicode61 remove_diacritics 2`).
   Tabelas: `sessao`, `turno` (FTS5 externo), `anticorpo`, `padrao`. Ranking BM25. Embeddings (sqlite-vec) só numa fase 2, busca híbrida.
3. Destilação: anticorpo = erro + causa + regra + prova + sessão de origem. Padrão = acerto + prova + sessão.
   Gatilhos determinísticos: frases de correção do usuário ("errado", "COMPROVE", "de novo"), erro de ferramenta seguido de correção, gate reprovado.
   Toda nota destilada passa por aprovação humana antes de virar regra ativa.
4. Uso: `bigbrain recall "<pedido>"` devolve os top-k anticorpos; um gancho UserPromptSubmit injeta esse recorte no contexto.
5. NoteGen (`~/AppData/Local/NoteGen/note-gen.exe`, workspace atual `Desktop\APPS`): vitrine de leitura e curadoria.
   Recebe só `anticorpos/` e `padroes/` em Markdown, numa pasta própria. Nunca as transcrições cruas (943 MB).
   O SQLite continua sendo a fonte de verdade; o NoteGen não indexa nem decide.

## Ocorrência de segurança

O gancho `bigbrain leak-scan` acusou o valor de `CONTABO_SECRET_USER` em saídas de leitura de caminhos durante esta análise.
O valor não foi copiado para este arquivo. Ação: rotacionar a credencial ou confirmar falso positivo.

## Medição 2 (2026-12-03, tarde)

Uso do bigbrain.exe hoje: os ganchos rodaram junto com 4.258 chamadas de ferramenta em 5 sessões Claude; o leak-scan alertou 38 vezes.
O comando `run` (orquestrador) tem 1 uso registrado na vida, simulado, em 2026-10-20.

| Fonte | Sessões | Mais antiga | Tamanho bruto |
|---|---|---|---|
| omp | 330 | 2026-07-15 | - |
| hermes | 23 | 2026-08-18 | 20 MB |
| opencode | 243 | 2026-09-21 | 250 MB |
| mimo | 452 | 2026-10-05 | 618 MB |
| claude | 526 | 2026-10-20 | 943 MB |
| agy | 662 pastas | 2026-11-04 | du passou de 120 s |

Nada de 2024 ou 2025 existe neste computador. A janela real é de cerca de 4,5 meses.
Fontes fora do faz-session: `.gemini/tmp` (desde 2026-05-17), Cline (4 tarefas), Cursor.
`cleanupPeriodDays` não está definido no settings: definir alto para o Claude Code não apagar transcrições.

Espaço: o faz-session gerou 876 KB para 61 sessões (cerca de 14 KB por sessão).
Cerca de 2.236 sessões dão cerca de 32 MB de texto; o índice FTS5 soma uma fração disso.

Projetos parecidos (API do GitHub, 2026-12-03):
- Dicklesworthstone/coding_agent_session_search (cass): 1.305 estrelas, indexa 30+ harnesses, busca híbrida, saída JSON para agentes.
- thedotmack/claude-mem: 121.539 estrelas, captura sessões, comprime com IA e injeta contexto nas próximas.
Diferencial do nosso: linha do tempo por projeto, marcações de anticorpo/padrão/lei/aprendizado e a governança do LegoLoop.

Proposta de produto: Studio Brain (spec v8, Tier 2): Go, SQLite WAL `modernc.org/sqlite` com FTS5/BM25, vetores na fase 2.
Marcações na sessão: o usuário escreve `#anticorpo`, `#padrao`, `#lei` ou `#aprendizado`; o ingest detecta e cria o registro.
Automático: gancho Stop chama o ingest incremental da sessão ao fim de cada turno.
Consulta do agente: `brain recall "<pergunta>" --projeto X` devolve só os trechos relevantes, sem estourar o contexto.
