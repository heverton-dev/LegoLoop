---
id: SPEC-studio-brain-02
status: APPROVED
date: 2026-12-05
schema_version: 2
upstream: [INTENT-intv_1796320026344882800]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, R9, R10, R11, R12, R13, R14, R15, R16, R17, R18, R19, R20]
---

# 📋 SPEC: Studio Brain • memória universal dos 8 harnesses (revisão com Orca, LegoLoop e monitoramento 120k)

> **Status:** APPROVED (Revisão Técnica de Expansão)  
> **Data:** 2026-12-05  
> **Versão:** 2.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md](C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md)  
> **SPEC Base:** [docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md](C:/Users/trcnologia/Desktop/LegoLoop/docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md)  
> **Alvo Primário:** `C:\Users\trcnologia\Desktop\APPS\studio-brain\`  
> **Consome:** INTENT aprovada + auditoria do código atual • **Produz:** PLAN, ROUTE e DAG revisados  
> **Template:** TEMPLATE_SPEC.md v2.2.0  

---

## 1. Premissas Técnicas da Revisão (Provas de 2026-12-05)

1. **Estado do código atual em `studio-brain`:** `go test -count=1 ./...` passa em 13 pacotes (`arch_test`, `cmd/server`, `browser`, `busca`, `cofre`, `gatilho`, `ingestao`, `platform`, `platform/auth`, `platform/database`, `platform/httpkit`, `redacao`, `sessao`).
2. **Lacunas e defeitos encontrados na auditoria dos 23 tickets originais:**
   - `internal/gatilho/service.go` contém stubs proibidos (`// Simular execução bem-sucedida` com `time.Sleep(10ms)` e `RemoverGatilho` vazio).
   - `internal/ingestao/fonte_agy.go` tem hardcode `"sessao_sem_transcript"`, lê `AGENT_RESPONSE` em vez de `PLANNER_RESPONSE`, usa `bufio.Scanner` padrão limitado a 64 KB e não extrai `Tokens` (`input_tokens`, `cache_read_tokens`, `output_tokens`).
   - `cmd/server/main.go` passa `nil` em `httpkit.NewRouter(mgr, nil)` sem ligar banco, ingestão, busca, cofre ou sessões, e não expõe subcomandos CLI (`ingest`, `recall`, `cofre ler`, `gatilho`, `doctor`).
   - `internal/platform/` falta implementar `config`, `errs`, `uuid`, `eventbus`, `audit` (`audit_log`) e `svckit`; `internal/browser/cardapio.go` é código estranho fora da SPEC.
   - `2026-12-03_TICKETS_STUDIO_BRAIN.json` usa `cd ... && timeout ... < /dev/null` nos `validation_cmd`, quebrando a conversão em `argv` de `plangen/verify.go` e gerando gates manuais em vez de gates mecânicos `exit_code == 0`.
3. **Novas fontes sondadas em modo leitura:**
   - **orca (`C:\Users\trcnologia\AppData\Roaming\orca\`):** `agent-session-domain.db` (`agent_session_records`: 275 linhas com `adopted_native_id` e `record_json`; `journal_items`: 55.781 itens com `kind`, `message_role`, `lifecycle_state`, `payload_json`; `journal_chat_state`: 275 linhas), `orchestration.db` (`runs`: 35, `messages`: 264, `worker_dispatches`: 60, `worker_dock_facts`: 60), `orca-usage-worktree-history.json` (`workspaceId` -> `cwd`/projeto), `orca-*-usage-token-usage.json` e `agent-session-runtimes/*.json`.
   - **legoloop (`~/.aidd`, `~/.legoloop`, `LegoLoop/`):** `~/.aidd/execucoes/*/estado.json` (`schema aidd.quadro.estado/2`: `run_id`, `pipeline`, `titulo`, `comando`, `pai`, `status`, `historico`, `parada.motivo`, `exit_code`), `docs/progress/*/progresso.json` (`iniciativa`, `tickets`, `estado`, `comando`, `exit_code`, `prova`), `projetos/**/MEMORIA.json`, `projetos/**/*memoria-execucao.json` e `~/.legoloop/chats/*.json`.

---

## 2. Fronteiras de Ação & Regras de Governança

- Mantém todas as fronteiras de `2026-12-03_SPEC_STUDIO_BRAIN.md` (TDD Red-Green, fontes exclusivamente em `mode=ro`/`os.Open`, zero stubs, zero escrita nas fontes, redação antes do índice, loopback + token local, sem scripts externos, `os.OpenRoot` no cofre e `DATA_DIR`).
- Todos os `validation_cmd` dos tickets devem usar comando `argv` puro compatível com `dag.ValidateCommand` (`go -C C:/Users/trcnologia/Desktop/APPS/studio-brain ...`, `legoloop ...`, ou caminho absoluto do executável).

---

## 3. Evolução de Schema e Arquitetura (`migrations/0002_expansao.sql`)

- `Harness` em `internal/ingestao/model.go` passa a aceitar 8 valores: `claude`, `agy`, `opencode`, `mimo`, `omp`, `hermes`, `orca`, `legoloop`.
- `migrations/0002_expansao.sql` migra a tabela `sessao` ampliando o `CHECK (harness IN (...))` para os 8 harnesses e adicionando:
  - `adotada_por_nativo TEXT` (para rastrear `adopted_native_id` do Orca sem duplicar custo financeiro).
  - `custo_estimado_usd REAL NOT NULL DEFAULT 0`
  - `max_tokens_turno INTEGER NOT NULL DEFAULT 0` (maior consumo de entrada em um turno da sessão).
- Amplia `alerta.tipo` para aceitar `'contexto_alto'` além de `'retencao'`, `'fonte_apagada'`, `'disco'`, `'gatilho_mudo'`, `'redacao'`.
- Utiliza a tabela `audit_log` existente em `migrations/0001_init.sql` na fatia `platform/audit` e cria a tabela `tarifa_modelo` / configuração local de preços por milhão de tokens em `migrations/0002_expansao.sql`.

---

## 4. Requisitos (EARS) e Critérios Binários de Aceite

### Épico E01 • Ingestão, 8 fontes e projeto

**R1 Cobertura.** O sistema deve descobrir todas as unidades das 8 fontes (`claude`, `agy`, `opencode`, `mimo`, `omp`, `hermes`, `orca`, `legoloop`), incluindo subagentes e filhas.

* [ ] `AC-E01.1` Dado fixtures dos formatos com 2 sessões-mãe, 1 subagente, 1 aninhada e 1 pasta agy sem transcript, quando `ingest --carga-inicial` roda, então cada unidade vira 1 linha em `sessao`, a pasta sem transcript tem `so_metadado=1`, e filhas têm `mae_chave` preenchida.
* [ ] `AC-E01.2` Dado o opencode com IDs em `session` e em `session_v2`, quando o adaptador descobre, então o total é a união sem repetição dos IDs.
* [ ] `AC-E01.3` Dado as fontes reais, quando `studio-brain doctor --contagem` roda após a carga, então, para cada um dos 8 harnesses, unidades na fonte = linhas em `sessao`, com saída 0; diferença dá saída 1 e lista as chaves faltantes.
* [ ] `AC-E01.11` Dado fixtures sintéticas do Orca (`agent-session-domain.db` com `agent_session_records`, `journal_items` e `orchestration.db` com `runs`, `messages`, `worker_dispatches`, além de `orca-usage-worktree-history.json`), quando o adaptador `orca` lê em `mode=ro`, então produz sessões `orca:<id>` com turnos, erros (`state=failed`), `mae_chave` para subagentes/workers e `adotada_por_nativo` preenchido quando houver `adopted_native_id`.
* [ ] `AC-E01.12` Dado fixtures sintéticas do LegoLoop (`estado.json` `aidd.quadro.estado/2`, `progresso.json`, `MEMORIA.json`, `memoria-execucao.json` e `chats/*.json`), quando o adaptador `legoloop` lê em modo somente leitura, então produz sessões `legoloop:<id>` com `mae_chave` de `pai`, turnos reconstruídos e eventos `erro` quando `status=falhou`/`FAILED` ou `exit_code != 0`.
* [ ] `AC-E01.13` Dado o `fonte_agy.go` corrigido sobre fixtures reais de `PLANNER_RESPONSE` e linhas maiores que 64 KB e pasta vazia sem o literal `sessao_sem_transcript`, quando ingerido, então extrai respostas, `tool_calls`, `Tokens` (`input_tokens`, `cache_read_tokens`, `output_tokens`) e classifica pastas vazias corretamente como `so_metadado=1`.

**R2 Chave canônica.**
* [ ] `AC-E01.4` Dado o mesmo ID nativo em dois harnesses, quando ambos são ingeridos, então existem 2 linhas em `sessao` com chaves `<harness>:<id>` diferentes.

**R3 Fontes só leitura.**
* [ ] `AC-E01.5` Dado o SHA-256 e o mtime de cada fixture antes da carga, quando a carga e 3 varreduras terminam, então SHA-256 e mtime são iguais.
* [ ] `AC-E01.6` Dado o código de `internal/ingestao`, quando `gate_test.go` roda, então nenhum `sql.Open` de fonte aparece sem `mode=ro` e nenhum `os.Create`, `os.WriteFile`, `os.Rename` ou `os.Remove` recebe caminho de fonte.

**R4 Turnos e eventos.**
* [ ] `AC-E01.7` Dado uma fixture por harness com 1 erro de ferramenta, quando a sessão é ingerida, então existe 1 `evento` de tipo `erro` conforme a regra de cada um dos 8 harnesses.
* [ ] `AC-E01.8` Dado um registro Claude `user` que só contém `tool_result`, quando o turno é montado, então ele não abre turno novo.
* [ ] `AC-E01.9` Dado um pedido com `<USER_REQUEST>` e `<ADDITIONAL_METADATA>`, quando normalizado, então o pedido guarda só o conteúdo de `<USER_REQUEST>`.

**R5 Projeto.**
* [ ] `AC-E01.10` Dado `cwd` com `.git` ancestral, quando o projeto é derivado sem executar `git`, então `projeto_chave` e `projeto_nome` refletem a raiz do repositório.

### Épico E02 • Redação de segredos

* [ ] `AC-E02.1` Camada de contexto redigida sem vazar segredos.
* [ ] `AC-E02.2` Camada de formato (`sk-`, `ghp_`, `github_pat_`, `AKIA`, JWT, `PRIVATE KEY`, `Bearer`) redigida.
* [ ] `AC-E02.3` Camada de valor com mínimo 6 caracteres e 2 classes até 11.
* [ ] `AC-E02.4` Sufixos `_USER`, `_USERNAME`, `_LOGIN`, `_EMAIL` preservados.
* [ ] `AC-E02.5` Listas de inclusão e exceção armazenadas somente por SHA-256.
* [ ] `AC-E02.6` Corpus de 50 segredos plantados com zero vazamento em todas as tabelas de texto.
* [ ] `AC-E02.7` `POST /api/redacao/reindexar` (202) refaz o índice a partir do cofre aplicando novas regras.

### Épico E03 • Marcações

* [ ] `AC-E03.1` Linha do usuário iniciada por `#anticorpo`, `#padrao`, `#lei` ou `#aprendizado` gera `marcacao` `candidato` com contexto da resposta anterior.
* [ ] `AC-E03.2` Mesmas palavras no meio de frase, em bloco de código ou em resposta do agente geram 0 marcações.
* [ ] `AC-E03.3` Texto misto sem início de linha válido gera 0 marcações.

### Épico E04 • Cofre bruto

* [ ] `AC-E04.1` Segmentos gzip `acrescimo` reconstroem arquivo byte a byte igual.
* [ ] `AC-E04.2` Fonte SQLite alterada grava delta em segmento `linhas`.
* [ ] `AC-E04.3` Arquivo truncado/reescrito gera segmento `base` sem apagar segmentos anteriores.
* [ ] `AC-E04.4` No agy, o cofre guarda o `transcript_full.jsonl`.
* [ ] `AC-E04.5` Nenhuma rota HTTP lê do cofre e nenhum texto do cofre entra em `trecho`.

### Épico E05 • Atualização e gatilhos reais (zero stubs)

* [ ] `AC-E05.1` Varredura sem mudanças não faz parse (`sessoes=0`).
* [ ] `AC-E05.2` Varredura incremental lê apenas bytes novos a partir de `deslocamento`.
* [ ] `AC-E05.3` Ciclo automático de 60 s validado com `testing/synctest`.
* [ ] `AC-E05.4` Sessão nova aparece no `recall` após varredura.
* [ ] `AC-E05.5` Comando `ingest --harness <h> --sessao <id>` real (sem stub/sleep) termina em até 5 s e sai com 0 mesmo com banco ocupado.
* [ ] `AC-E05.6` `gatilho instalar` cria cópia de segurança datada e `gatilho remover` restaura o arquivo original byte a byte.
* [ ] `AC-E05.7` `gatilho testar` grava linha real `origem=gatilho` em `ingest_execucao` (ou marca `sem_evento_provado` quando coberto por varredura, caso do `orca`/`legoloop`).
* [ ] `AC-E05.8` `ingest --varrer` roda offline como tarefa agendada sem abrir porta HTTP.

### Épico E06 • Busca e recall

* [ ] `AC-E06.1` FTS5 `unicode61 remove_diacritics 2` encontra termos sem acento.
* [ ] `AC-E06.2` `recall` respeita teto padrão de 4.096 bytes (máximo 12.288 bytes) e sinaliza `cortado=true`.
* [ ] `AC-E06.3` Filtros `--projeto` e `--harness` restringem exatamente os trechos devolvidos.
* [ ] `AC-E06.4` Escape de sintaxe FTS5 evita erro em `-`, `"`, `*`, `NEAR`.
* [ ] `AC-NF.1` `BenchmarkRecall` p95 < 300 ms em índice de 2.300 sessões.
* [ ] `AC-NF.2` `POST /api/ingest/jobs` (202), status do job e SSE de progresso em tempo real por harness.
* [ ] `AC-E06.5` Skill `legoloop-brain` no Cofre do LegoLoop passa em `legoloop validate`.
* [ ] `AC-E06.6` Comando `/brain` gerado para os harnesses com pasta provada.
* [ ] `AC-E06.7` Instruções globais gravadas somente após aprovação com backup.

### Épico E07 • Interface, custos e alerta 120k

* [ ] `AC-E07.1` Painel: totais de sessões, turnos e tokens, mapa de calor, top projetos, top harnesses, último ingest e alertas.
* [ ] `AC-E07.2` Projetos: paginação por cursor e linha do tempo agrupando filhas sob `mae_chave`.
* [ ] `AC-E07.3` Harness: filtro e agrupamento por cada um dos 8 harnesses e por modelo.
* [ ] `AC-E07.4` Calendário: mês, semana e dia (`America/Sao_Paulo` na UI, UTC no banco).
* [ ] `AC-E07.5` Sessão: visualização turno a turno, eventos/erros, exportação Markdown e marca `fonte apagada, cópia no cofre`.
* [ ] `AC-E07.6` Busca: filtros de projeto, harness e data abrindo a sessão no turno exato.
* [ ] `AC-E07.7` Spec v8 7.x: cabeçalho 56 px, 3 `.icon-btn`, rodapé MIT, barra mobile, `100dvh`, scrollbar `<= 3 px`, gaveta 440 px, zero `alert/confirm/prompt`, modais com `role=dialog`.
* [ ] `AC-E07.8` Tokens Orchid `#F0ABFC` / `--kf-app-brand-text` `#5B4160` (claro) e `#F0ABFC` (escuro) com contraste `>= 7:1`.
* [ ] `AC-E07.9` **Painel Financeiro, Alerta `>= 120k` tokens e Resgate:** cálculo local de `custo_estimado_usd` por sessão/harness/modelo (excluindo dupla soma quando `adotada_por_nativo` já estiver indexada), emissão automática de alerta `contexto_alto` quando `max_tokens_turno >= 120000`, e card de resgate na aba Sessão exibindo último prompt, último erro, curva de tokens e comando de retomada.

### Épico E08 • Lançador de retomada

* [ ] `AC-E08.1` Geração do comando com `cd` no `cwd` e perfil de origem.
* [ ] `AC-E08.2` Padrões de retomada dos 8 harnesses (`claude`, `agy`, `opencode`, `mimo`, `omp`, `hermes`, `orca`, `legoloop`), usando comando gravado para `legoloop` e estado/workspace para `orca`.
* [ ] `AC-E08.3` Botão inativo com motivo visível quando binário ausente no PATH ou `fonte_estado=apagada`.
* [ ] `AC-E08.4` Aspas seguras para `cwd` com espaço, aspas ou `&`, sem injeção.
* [ ] `AC-E08.5` Teste registrado de geração e retomada para os harnesses com CLI local disponível.

### Épico E09 • Sentinela

* [ ] `AC-E09.1` Alerta `retencao` quando `cleanupPeriodDays` ausente ou `< 3650`.
* [ ] `AC-E09.2` Alerta `fonte_apagada` quando arquivo original some mantendo leitura pelo cofre.
* [ ] `AC-E09.3` Alerta `disco` quando espaço livre do cofre `< 10 GB`.
* [ ] `AC-E09.4` Alerta `gatilho_mudo` após 24 h sem disparo com sessões novas.
* [ ] `AC-E09.5` Índice único impede alertas abertos duplicados.

### Épico E10 • Segurança, Platform completo, Saneamento e Build Final

* [ ] `AC-E10.1` Bind exclusivo em loopback (`127.0.0.1` / `[::1]`).
* [ ] `AC-E10.2` Cookie `studio_brain_session` obrigatório em `/api/*`; `/entrar?t=` valida token local.
* [ ] `AC-E10.3` CSP sem origem externa e HTML sem script remoto.
* [ ] `AC-E10.4` Anti-CSRF bloqueia `Origin` diferente com 403.
* [ ] `AC-E10.5` `arch_test.go` aprova VSA sem import cruzado nem pasta horizontal.
* [ ] `AC-E10.6` `go vet`, `go test -race ./...`, `go test -tags=gate ./...` e `govulncheck ./...` saem com 0.
* [ ] `AC-E10.7` Prints reais em 1280 px e 390 px nos dois temas e `docs/caderno-auditoria.html`.
* [ ] `AC-E10.8` `studio-app.json`, `Dockerfile`, `docker-stack.yml`, `build.bat`, `build.sh` válidos no gate.
* [ ] `AC-E10.9` Pacotes `internal/platform/{config,errs,uuid,eventbus,audit,svckit}` e `migrations/0002_expansao.sql` implementados, pacote intruso `internal/browser` removido e zero stubs em todo o módulo.
* [ ] `AC-E10.10` Binário final compilado (`studio-brain.exe`) com CLI completo operacional (`serve`, `ingest`, `recall`, `cofre ler`, `gatilho`, `doctor --contagem`) e `MAPA_MODULOS.md` atualizado.

---
🛑 **STOP-GATE 02 DE AUDITORIA HUMANA (REVISÃO):**
*SPEC revisada (`SPEC-studio-brain-02`) pronta para gerar PLAN, ROUTE e DAG com 28 tickets.*
