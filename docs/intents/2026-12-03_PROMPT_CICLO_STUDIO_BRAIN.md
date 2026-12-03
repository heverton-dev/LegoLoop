Execute a skill `legoloop-ciclo` com `--var DATA=2026-12-03 --var TEMA=STUDIO_BRAIN`.
O objetivo é conceber, especificar e planejar o app Studio Brain (slug `studio-brain`).
O Studio Brain é a memória de longuíssimo prazo de todas as sessões de agentes de IA deste computador.
Ele organiza as sessões por projeto, por harness e por data, com busca e anticorpos.
O agente consulta o cérebro e recebe só os trechos relevantes, sem estourar o contexto.

Leia por inteiro, antes de qualquer pergunta:
1. `docs/intents/2026-12-03_ANALISE_FAZ_SESSION_BIGBRAIN.md` (fontes, números, limites do faz-session).
2. `docs/intents/2026-12-03_FEATURES_STUDIO_BRAIN.md` (5 abas, 15 features, 3 fases, lançador de retomada).
3. `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md` (constituição do app, inteira).
4. `~/orca/workspaces/proj_stepo/feature-matt-penny/aidd-skills/aidd-orchestrate-session-sync/scripts/session_sync.py`, bit a bit (1.627 linhas).
   Este é o motor real do comando `faz-session`. Monte a tabela "função original -> destino no Studio Brain" (AC-REA).

Fatos já provados (confira por comando antes de usar):
- Fontes: claude 526, mimo 452, opencode 243, omp 330, hermes 23 e agy 662 pastas. A mais antiga é de 2026-07-15.
- Texto extraído: cerca de 14 KB por sessão, ou cerca de 32 MB no total.
- FTS5 funciona (SQLite 3.50.4, `unicode61 remove_diacritics 2`).
- Os 6 harnesses retomam sessão por ID; o Claude precisa da pasta `cwd` original.
- O faz-session descarta erros de ferramenta; o Studio Brain precisa deles para os anticorpos.

Regras:
- Siga os 3 Stop-Gates do ciclo. Nunca avance sem minha aprovação explícita.
- Siga a spec v8: Go 1.24+, Tier 2, SQLite WAL `modernc.org/sqlite`, Modo A, 14 Leis do design system.
- Redação de segredos obrigatória antes de gravar qualquer texto no índice.
- Fontes dos harnesses só em modo leitura. Nunca alterar nem apagar transcrições originais.
- Todo comando com `timeout Ns` e `< /dev/null`. Nunca subir servidor pelo shell (AC-PROC-002/003).
- Sem subagentes. Sem commit ou push sem meu pedido. Comunicação em STE-PT.
- Artefatos só com nome datado `2026-12-03_<TIPO>_STUDIO_BRAIN`.

Perguntas para o Stop-Gate 01, cada uma com sua sugestão:
- Escopo da fase 1. Sugestão: ingestão dos 6 harnesses, 5 abas e features 10, 11, 13 e 15.
- Onde o app roda. Sugestão: só local, em 127.0.0.1, porque as sessões contêm dados sensíveis.
- Atualização. Sugestão: ingestão incremental por gancho Stop ao fim de cada turno.
- Marcações na sessão. Sugestão: `#anticorpo`, `#padrao`, `#lei` e `#aprendizado`.
