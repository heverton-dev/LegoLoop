MISSAO: Implementar e concluir `studio-brain` v2 (8 harnesses: claude, agy, opencode, mimo, omp, hermes, orca, legoloop + monitoramento custos/alerta 120k/resgate).

RAIZ SPEC/PLANO: `C:\Users\trcnologia\Desktop\LegoLoop`
ALVO CODIGO: `C:\Users\trcnologia\Desktop\APPS\studio-brain` (Go 1.24+ / stdlib `net/http` + `modernc.org/sqlite` apenas; VSA estrito).
REF PLATFORM (SO LEITURA): `C:\Users\trcnologia\Desktop\APPS\studio-control\internal\platform`
REF DESIGN/V8: `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`

FONTES DE VERDADE (LER ANTES DE CODAR):
1. `docs/reports/2026-12-05_ANALISE_REVISAO_TICKETS_STUDIO_BRAIN.md` (diagnostico real do codigo atual + schemas Orca/LegoLoop).
2. `docs/specs/2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md` (`SPEC-studio-brain-02`, ACs binarios `AC-E01.1..AC-E10.10`).
3. `docs/plans/2026-12-05_TICKETS_STUDIO_BRAIN_REVISAO.json` (28 tickets + `validation_cmd` em `argv` puro).
4. `docs/plans/2026-12-05_PLAN_STUDIO_BRAIN_REVISAO.md`, `docs/routes/2026-12-05_ROUTE_STUDIO_BRAIN_REVISAO.json`, `docs/dags/2026-12-05_DAG_STUDIO_BRAIN_REVISAO.json`.
5. Rastreio vivo: `docs/progress/2026-12-05_plan-studio-brain-revisao/progresso.json` (atualizar via `legoloop` ou ao validar cada camada).

ESTADO ATUAL DO ALVO (JA CONSTRUIDO - NAO REFAZER DO ZERO, CORRIGIR/COMPLETAR):
- Ja existem e passam em `go test -count=1 ./...` (13 pkgs): `platform/database`, `platform/auth`, `platform/httpkit`, `ingestao` (6 fontes base), `cofre`, `redacao`, `sessao`, `busca` (FTS5 39.85ms p95), `gatilho` (STUB!).
- DEFEITOS CRITICOS A CORRIGIR JÁ:
  1. REMOVER pacote intruso `internal/browser/` (`cardapio.go` quebra `govulncheck` com `undefined: Par`).
  2. REESCREVER `internal/gatilho/service.go` (remover `time.Sleep(10ms)` e `return nil` stub; criar `harness.go`, `handler.go`, backup/restore byte-a-byte, execucao <= 5s real).
  3. CORRIGIR `internal/ingestao/fonte_agy.go` (ler `PLANNER_RESPONSE` em vez de `AGENT_RESPONSE`, extrair `tool_calls` e `input_tokens`/`cache_read_tokens`/`output_tokens`, aumentar buffer `Scanner` > 64KB, remover hardcode `"sessao_sem_transcript"`, cobrir `.gemini/antigravity/brain` e `.gemini/antigravity-cli/brain`).
  4. CONECTAR `cmd/server/main.go` (hoje passa `nil` em `httpkit.NewRouter`; ligar DB, migrations, fatias, HTTP routes e CLI: `serve`, `ingest`, `recall`, `cofre ler`, `gatilho`, `doctor --contagem`).

NOVOS MODULOS OBRIGATORIOS (EXPANSAO):
- `TICK-SB-24`: Completar `internal/platform/{config,errs,uuid,eventbus,audit,svckit}` + `migrations/0002_expansao.sql` (SQLite puro! Ampliar `CHECK harness` para 8 harnesses, add `adotada_por_nativo`, `custo_estimado_usd`, `max_tokens_turno`, `alerta.tipo='contexto_alto'`, `tarifa_modelo`; `audit_log` ja existe em `0001_init.sql`). Remover `internal/browser/`.
- `TICK-SB-25` (`fonte_orca.go`): Ler em `mode=ro` `C:\Users\trcnologia\AppData\Roaming\orca\agent-session-domain.db` (`agent_session_records`, `journal_items`, `journal_chat_state`), `orchestration.db` (`runs`, `messages`, `worker_dispatches`, `worker_dock_facts`), `orca-usage-worktree-history.json` (`workspaceId`->`cwd`), `orca-*-usage-token-usage.json`. Preservar `adotada_por_nativo = adopted_native_id` (evitar dupla soma financeira).
- `TICK-SB-26` (`fonte_legoloop.go`): Ler somente-leitura `~/.aidd/execucoes/*/estado.json`, `LegoLoop/docs/progress/*/progresso.json`, `LegoLoop/projetos/**/MEMORIA.json`, `*memoria-execucao.json`, `~/.legoloop/chats/*.json`. Chave `legoloop:<id>`, `mae_chave` por `pai`, erros por `status=falhou`/`FAILED` ou `exit_code != 0`.
- `TICK-SB-27` (`sessao/custo.go`): Calculo local `custo_estimado_usd` (sem dupla soma qdo `adotada_por_nativo` existir), alerta automatico `contexto_alto` quando `max_tokens_turno >= 120000` (anti-TDAH agentico), card de resgate (ultimo prompt, ultimo erro, curva tokens, comando retomada).
- `TICK-SB-28`: Build final `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o studio-brain.exe ./cmd/server` + smoke CLI + atualizar `MAPA_MODULOS.md`.

ORDEM DE EXECUCAO (CAMADAS DO DAG `2026-12-05_DAG_STUDIO_BRAIN_REVISAO.json`):
- E01: `TICK-SB-01` (validar) -> `TICK-SB-02` (validar) -> `TICK-SB-24` -> **SG-E01**
- E02: `TICK-SB-03`, `08`, `09`, `10`, `11` -> **SG-E02**
- E03: `TICK-SB-04`, `05`, `06`, `07`, `25`, `26` -> **SG-E03**
- E04: `TICK-SB-12`, `18` -> `TICK-SB-13`, `14`, `16`, `17` -> `TICK-SB-19` -> `TICK-SB-27` -> **SG-E04**
- E05: `TICK-SB-15` -> **SG-E05**
- E06: `TICK-SB-20` (Frontend Modo A Orchid `#F0ABFC`/`#5B4160`, 5 abas, seletor 8 harnesses, custos, alerta 120k, card resgate, 440px drawer, `100dvh`, zero alert/confirm/prompt, zero hex fora `tokens.css`) -> `TICK-SB-21` (`gate_test.go`, `studio-app.json`, `Dockerfile`, `docker-stack.yml`, `build.bat`, `build.sh`) -> `TICK-SB-28` -> **SG-E06**
- E07: `TICK-SB-22` (`C:\Users\trcnologia\Desktop\LegoLoop\skills\legoloop-brain\SKILL.md`, `/brain` nos harnesses, instrucao global so c/ aprovacao) -> **SG-E07**
- E08: `TICK-SB-23` (`studio-brain.exe doctor --contagem` = 0, prints 1280px/390px claro+escuro, `docs/caderno-auditoria.html`) -> **SG-FINAL**

LEIS INEGOCIAVEIS:
1. TDD estrito (Red -> Green -> Refactor) em cada ticket. Zero stubs, zero `TODO`, zero `time.Sleep` em testes (`testing/synctest` no timer 60s).
2. Fontes 100% `mode=ro` / `os.Open`. Nunca alterar/apagar transcricoes reais. Testes usam apenas fixtures sinteticas em `testdata/`.
3. Redacao de segredos obrigatoria ANTES de gravar `turno`, `evento`, `marcacao` ou `trecho` FTS5. Cofre gzip append-only via `os.OpenRoot`, nunca servido/indexado via HTTP.
4. `arch_test.go`: zero import cruzado entre fatias `internal/*`; `platform` nao importa fatia de dominio.
5. Nunca subir servidor bloqueante no shell (usar `httptest`). Bind loopback exclusivo (`127.0.0.1`), token local + cookie HttpOnly, CSP sem origem externa, anti-CSRF.
6. Stop-Gates (`SG-E01..E07`, `SG-FINAL`) e instalacao de gatilhos reais em configs de harness exigem pausa e aprovacao explicita do operador. Sem commit/push sem pedido.
7. Portao por camada: `go -C C:/Users/trcnologia/Desktop/APPS/studio-brain vet ./...`, `go -C ... test -race -tags=gate ./...`, `govulncheck -C ... ./...`, `gofmt -l .` vazio.

ACAO IMEDIATA: Ler `2026-12-05_ANALISE_REVISAO_TICKETS_STUDIO_BRAIN.md` e `2026-12-05_SPEC_STUDIO_BRAIN_REVISAO.md`, validar E01 (`TICK-SB-01`, `02`) e iniciar `TICK-SB-24` em TDD Red-Green.
