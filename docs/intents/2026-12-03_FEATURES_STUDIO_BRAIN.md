# 2026-12-03 Features propostas para o Studio Brain

Base: pedido do usuário (sessões por projeto, por harness, por data e painel) e análise em `2026-12-03_ANALISE_FAZ_SESSION_BIGBRAIN.md`.
Status: proposta para aprovação. Nada foi construído.

## Abas pedidas pelo usuário

| Aba | Conteúdo |
|---|---|
| Painel | Totais de sessões, turnos e tokens; mapa de calor de atividade por dia (estilo GitHub); top projetos; top harnesses; alertas |
| Projetos | Lista de projetos; cada projeto abre a linha do tempo completa, do nascimento até hoje |
| Harness | Sessões por ferramenta (claude, agy, mimo, opencode, omp, hermes) e por modelo |
| Calendário | Navegação por dia, semana e mês; clique no dia abre as sessões daquele dia |
| Sessão | Leitura turno a turno, com pedido, resposta, erros de ferramenta e arquivos tocados |

## Features que proponho somar

| # | Feature | Valor |
|---|---|---|
| 1 | Pergunte ao projeto | Pergunta em linguagem natural; a resposta cita a sessão e o turno de origem. Resolve o caso Studio Pipe |
| 2 | Mapa de arquivos tocados | Extrai `Edit`/`Write` dos transcripts. Responde "quem mexeu neste arquivo, quando e por quê" |
| 3 | Máquina do tempo | Linha do tempo de decisões do projeto: o que entrou, o que saiu, o que foi revertido |
| 4 | Pacote de retomada | Gera um HANDOFF do projeto em 1 clique para colar numa sessão nova, com teto de tamanho |
| 5 | Detector de reincidência | Mesmo erro em sessões diferentes vira alerta e sugestão de anticorpo |
| 6 | Curadoria de anticorpos | Fila de marcações `#anticorpo`, `#padrao`, `#lei`, `#aprendizado`; aprovar, editar ou rejeitar |
| 7 | Promoção para governança | Anticorpo aprovado gera proposta de linha para `CLAUDE.md`/`AGENTS.md`, sempre com aprovação humana |
| 8 | Placar de harness | Taxa de correções do usuário por harness e modelo; mostra qual ferramenta erra mais em cada tipo de tarefa |
| 9 | Custo por projeto | Tokens por projeto, por mês e por harness |
| 10 | Sentinela de retenção | Avisa quando uma fonte pode apagar sessões (ex.: `cleanupPeriodDays` ausente no Claude Code) e faz cópia antes |
| 11 | Redação de segredos | Na ingestão, troca valores de segredo por `[REDACTED:NOME]`; reusa a lógica do leak-scan |
| 12 | Servidor MCP | Ferramentas `brain_recall`, `brain_timeline`, `brain_files`; qualquer harness consulta o cérebro |
| 13 | Comando de retomada | Botão que copia o comando exato para retomar a sessão no harness de origem |
| 14 | Exportação NoteGen | Exporta só anticorpos, padrões e leis aprovados para uma pasta de workspace do NoteGen |
| 15 | Lançador de retomada (pedido do usuário) | Cadastro de lançadores por harness com modelos de comando editáveis; botão copia o comando pronto para retomar a sessão pelo ID |

## Feature 15: lançador de retomada (verificado em 2026-12-03)

Opção de retomada por ID confirmada no `--help` de cada harness instalado:

| Harness | Binário | Retomar por ID |
|---|---|---|
| claude | `~/.local/bin/claude` (+ `claude-gateway`, `claude-9router`) | `--resume <id>` |
| agy | `~/.local/bin/agy` | `--conversation <id>` (`-r`) |
| opencode | `~/.opencode/bin/opencode` (+ `opencode-9router`) | `--session <id>` (`-s`) |
| mimo | `~/.local/bin/mimo` | `--session <id>` (`-s`), `--fork` para ramificar |
| omp | `~/.local/bin/omp` | `--resume <id>` (`-r`), `--restore` retoma o turno interrompido |
| hermes | `~/AppData/Local/hermes/bin/hermes` | `--resume <id>` (`-r`) |

`gemini` e `codex` não estão instalados.

Regras do lançador:
1. Mostrar só o comando do harness de origem. O faz-session hoje imprime os 6 comandos em toda sessão, e 5 deles não funcionam para aquela sessão.
2. Prefixar `cd "<cwd da sessão>"`. O Claude guarda a sessão por pasta de projeto (`~/.claude/projects/<pasta>`), e o transcript traz o campo `cwd`.
3. Usar o perfil de origem. Sessão gravada por `claude-gateway` volta por `claude-gateway`; sessão do `claude` puro volta pelo `claude`.
4. Modelo de comando editável por lançador, com variáveis `{id}`, `{cwd}`, `{model}`, `{effort}`.
   Exemplo do usuário: `claude-gateway --dangerously-skip-permissions --model sonnet --effort medium --resume {id}`.
   A opção é `--effort <level>` com dois hífens (`claude --help`).
5. O botão só aparece ativo se o binário existir no PATH e a fonte da sessão ainda existir no disco.

## Fases sugeridas

1. Fase 1: ingestão dos 6 harnesses, FTS5, abas Painel, Projetos, Harness, Calendário e Sessão, features 10, 11, 13 e 15.
2. Fase 2: features 2, 6, 12 e marcações na sessão com gancho Stop.
3. Fase 3: features 1, 3, 4, 5, 7, 8, 9 e 14; vetores para busca híbrida.
