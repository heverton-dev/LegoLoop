# 2026-12-03 REA do faz-session para o Studio Brain (AC-REA-001)

Alvo: `~/orca/workspaces/proj_stepo/feature-matt-penny/aidd-skills/aidd-orchestrate-session-sync/scripts/session_sync.py`.
SHA-256: `d6a70ace851f5cfe31ab94ce325454d9c221308af6c5c7c3e69daa782967612c`. Linhas: 1.627. Lidas: 1.627 (sed 1-330, 331-700, 701-1080, 1081-1400, 1401-1627).
Funções de nível superior: 28 (`grep -c '^def '`). Arquivos do alvo: 1. files_read == files_total.
Destinos são fatias provisórias; a árvore VSA final sai na SPEC.

## Função original -> destino no Studio Brain

| # | Função (linha) | O que faz | Destino | Status |
|---|---|---|---|---|
| 1 | `time_iso` (35) | Data UTC ISO | `time.Now().UTC().Format(time.RFC3339)` na stdlib | Migrado |
| 2 | `format_number_ptbr` (39) | Milhar pt-BR | Front: `Intl.NumberFormat('pt-BR')` (AC-A11Y-001) | Migrado (front) |
| 3 | `sanitize_project_name` (46) | Último segmento do caminho vira nome de pasta | `ingest`: chave de projeto = cwd normalizado; nome visível = último segmento | Migrado com mudança |
| 4 | `detect_git_info` (61) | `git rev-parse` no cwd atual | `ingest`: raiz git do cwd da sessão, sem executar git do cwd do processo | Migrado com mudança |
| 5 | `date_ddmmyyyy` (95) | Data ddmmaaaa | Nunca chamada (grep mostra só a definição) | Descartado: código morto |
| 6 | `clean_user_prompt` (100) | Extrai `<USER_REQUEST>`, tira `<ADDITIONAL_METADATA>` | `ingest/normaliza` | Migrado |
| 7 | `detect_harness` (110) | Harness por substring do caminho | `ingest`: harness vem do adaptador da fonte, nunca do caminho | Substituído |
| 8 | `normalize_harness_name` (135) | Apelidos de harness | `sessao`: enum fixo de 6 harnesses | Migrado |
| 9 | `match_harness` (154) | Filtro por harness | `sessao` / `busca`: filtro SQL indexado | Migrado |
| 10 | `parse_date_filter` (163) | Data em 6 formatos | API aceita só RFC 3339 / AAAA-MM-DD; front converte | Migrado com mudança |
| 11 | `calculate_telemetry` (174) | Soma tokens; thinking = chars/4 | `ingest/telemetria`, coluna `tokens_estimados` marca a estimativa | Migrado |
| 12 | `parse_antigravity_transcript` (205) | agy: só USER_INPUT e PLANNER_RESPONSE | Adaptador agy; guarda também chamadas e erros de ferramenta | Migrado e ampliado |
| 13 | `parse_claude_transcript` (260) | Claude: pula `tool_result`, deduplica respostas iguais | Adaptador claude; guarda `tool_use`, `tool_result` com `is_error`, `cwd`, `gitBranch`, modelo | Migrado e ampliado |
| 14 | `parse_opencode_or_mimo_session` (372) | SQLite ro; só parts `text` | Adaptador opencode/mimo; guarda parts de ferramenta e erro | Migrado e ampliado |
| 15 | `parse_omp_transcript` (453) | jsonl; `cwd` do registro `session` | Adaptador omp; inclui sessões aninhadas | Migrado e ampliado |
| 16 | `parse_hermes_session` (522) | SQLite ro `sessions`/`messages` | Adaptador hermes; guarda mensagens `tool` | Migrado e ampliado |
| 17 | `detect_active_session_file` (571) | Acha o transcript por ID ou o mais recente | Gancho Stop recebe `session_id` e `transcript_path` no payload; busca por ID fica no `ingest` | Migrado com mudança |
| 18 | `atualizar_indice_projeto` (687) | JSON + INDICE_PROJETO.md por projeto | Tabela `projeto` + agregados SQL; aba Projetos | Substituído |
| 19 | `atualizar_indice_geral` (763) | JSON + INDICE_GERAL.md | Aba Painel (consultas agregadas) | Substituído |
| 20 | `wrap_in_copyable_block` (871) | Cerca de crases dinâmica | Exportação Markdown da sessão (aba Sessão) | Migrado |
| 21 | `get_harness_slug` (891) | Slug curto do harness | Enum do item 8 | Fundido |
| 22 | `extract_session_datetime` (908) | Primeiro timestamp ou mtime | `ingest`: `inicio_utc` e `fim_utc` dos turnos; mtime só como reserva | Migrado |
| 23 | `render_markdown_session` (922) | Markdown + 6 comandos de retomada fixos | Exportação Markdown; retomada passa ao lançador (feature 15) com 1 comando do harness de origem | Migrado com mudança |
| 24 | `sync_session_to_disk` (1003) | Parse, grava .md/.json, réplica em `secoes/`, índices | `ingest` grava no SQLite; sem réplica `secoes/` no cwd | Migrado com mudança |
| 25 | `sync_all_sessions` (1176) | Varre 6 fontes, filtros, cache por mtime, `--resume` | `ingest` em lote (job 202 + SSE) com cursor por fonte | Migrado com mudança |
| 26 | `check_doctor` (1520) | Diagnóstico de ambiente | `/ready` + feature 10 (sentinela de retenção) | Migrado com mudança |
| 27 | `run_audit` (1541) | Conta palavras do SKILL.md | Fora do domínio do app | Descartado: governança de skill |
| 28 | `main` (1576) | argparse e despacho | `cmd/server` + subcomando CLI de ingestão | Migrado com mudança |

## Defeitos do original provados nesta leitura

1. Claude: o glob `*/*.jsonl` ignora `subagents/`. Hoje: 448 sessões + 76 subagentes = 524 arquivos (`find .claude/projects -name '*.jsonl'`).
2. omp: o glob `*/*.jsonl` lê 101 de 330 arquivos; 229 ficam aninhados em pastas de sessão (`find ... | awk NF`).
3. agy: 653 das 662 pastas têm transcript; 9 pastas não têm (`ls -d */.system_generated/logs/transcript_full.jsonl`).
4. `transcripts_encontrados` usa só o ID como chave; IDs iguais em harnesses diferentes se sobrescrevem (linha 1259).
5. Nome de projeto Claude remove prefixos fixos deste host e força `proj_stepo` (linhas 1290-1294).
6. `--update` e `clean_legacy_json` não têm efeito; `date_ddmmyyyy` é código morto.
7. `--resume` regrava os `.md` (linha 1409), apesar do nome.
8. Réplica em `secoes/` escreve no cwd de quem chamou (linha 1145).
9. O Claude não lê o campo `cwd`; o lançador precisa dele para retomar.
10. Filtros de data usam mtime local e não o horário do primeiro turno (linha 1371).

## Fatos conferidos por comando em 2026-12-03

- opencode 243, mimo 452, hermes 23 sessões (`select count(*)` em modo ro).
- agy 662 pastas; omp 330 arquivos; mais antigo 2026-07-15 (`find .omp ... -printf`).
- Claude 524 arquivos agora, contra 526 na medição anterior; mais antigo 2026-10-20.
- `cleanupPeriodDays` ausente em `~/.claude/settings.json` (`grep -c` = 0).
- SQLite 3.50.4; FTS5 com `unicode61 remove_diacritics 2` acha `acucar` em `Sessão açúcar`.
