---
id: SPEC-studio-brain-01
status: APPROVED
date: 2026-12-03
schema_version: 2
upstream: [INTENT-intv_1796320026344882800]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, R9, R10, R11, R12, R13, R14, R15, R16, R17, R18]
---

# 📋 SPEC: Studio Brain • memória de longuíssimo prazo das sessões dos 6 harnesses (fase 1)

> **Status:** UNDER_REVIEW (Stop-Gate 02)  
> **Data:** 2026-12-03  
> **Versão:** 1.0.0  
> **Autor:** Claude (Opus 5.5) + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md](C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-12-03_INTENT_STUDIO_BRAIN.md) (APPROVED)  
> **Decisões:** D1 a D12 em `docs/intents/2026-12-03_INTERVIEW_STUDIO_BRAIN.md`  
> **REA do legado:** `docs/intents/2026-12-03_REA_STUDIO_BRAIN.md` (28 funções do `session_sync.py`)  
> **Alvo Primário:** `C:\Users\trcnologia\Desktop\APPS\studio-brain\` (pasta nova; não existe hoje)  
> **Consome:** INTENT aprovada • **Produz:** PLAN, ROUTE e DAG  
> **Template:** TEMPLATE_SPEC.md v2.2.0  

Nota de correção: `legoloop fabricar spec` gerou um rascunho com erros que invertiam a INTENT.
Exemplos: banco próprio em modo só leitura, AC de redação que exigia o segredo em claro, harness `claudex`, reuso de `internal/dag` do LegoLoop.
Este documento substitui o rascunho e mantém o mesmo `id` e o mesmo `upstream`.

---

## 1. Premissas Técnicas Assumidas

Cada premissa traz a prova colhida em 2026-12-03.

1. **Runtime:** Go 1.24+ no `go.mod` (`go 1.24`); a máquina tem `go1.27.0 windows/amd64` (`go version`). `CGO_ENABLED=0`.
2. **Dependências:** só `modernc.org/sqlite` (pré-aprovada Tier 2). UUIDv7 por `internal/platform/uuid` próprio, como no `studio-control` (`ls internal/platform`). gzip pela stdlib `compress/gzip`.
3. **Classificação:** Tier 2, frontend Modo A (`web/` embutido), tags `[CORE] [TIER-DB] [REFACTOR]` (o REFACTOR vale só para a paridade com o faz-session).
4. **Banco próprio:** `DATA_DIR/brain.db`, SQLite WAL, leitura e escrita. PRAGMAs da spec v8 4.5. As fontes dos harnesses abrem em `mode=ro`.
5. **FTS5:** disponível com `tokenize='unicode61 remove_diacritics 2'`; o teste `acucar` achou `Sessão açúcar` (SQLite 3.50.4). O build com `modernc.org/sqlite` repete o teste em `service_test.go` antes de qualquer outro AC de busca.
6. **Formatos reais das fontes (sondagem em modo leitura):**
   - claude: registros com `cwd`, `gitBranch`, `isSidechain`, `sessionId`; conteúdo com `tool_use`, `tool_result`, `thinking`, `text`; erro em `tool_result.is_error=true`. Subagentes em `<projeto>/<sessão-mãe>/subagents/*.jsonl` (76 arquivos).
   - agy: `transcript_full.jsonl` com `source`, `type`, `status`, `content`, `tool_calls[{name,args}]`, tokens; erro em `status=ERROR` ou `type=ERROR_MESSAGE`. Workspace por `history.jsonl`. 653 de 662 pastas têm transcript.
   - opencode: tabelas `session` (243) e `session_v2` (245), `message`, `part`; `session.parent_id` (33 filhas); part `tool` com `state.status` (`completed`, `error`, `running`).
   - mimo: `session` (452), `message`, `part`; `parent_id` (207 filhas); part `tool` com `state.status=error` (1.040).
   - omp: `sessions/<pasta-projeto>/*.jsonl` (101) e aninhados em pasta de sessão (229); registros `session` (com `cwd`), `message` com `role` `user`, `assistant`, `toolResult`; erro em `isError=true`.
   - hermes: `sessions` (23, `cwd`, `git_repo_root`, `git_branch`, `parent_session_id` em 12), `messages` com `role` `user`, `assistant`, `tool`; erro quando o JSON do conteúdo `tool` tem `error` não nulo, `success=false` ou `exit_code` diferente de 0.
7. **Mecanismos de gatilho:** Claude `Stop`; omp `--hook=<arquivo>`; hermes `hooks` em `config.yaml`; opencode, mimo e agy `plugin` (`--help` de cada binário). O MCP do LegoLoop está configurado nos 6 (grep `legoloop`).
8. **Volume:** bruto cerca de 2,7 GB; texto de pedido e resposta cerca de 32 MB; gzip a 46% numa amostra aleatória de 40 transcrições; disco C: com 48 GB livres.
9. **Sem reuso de código do LegoLoop nem do bigbrain.** O app é um módulo Go independente (`module studio-brain`). O código-fonte do bigbrain não está nesta máquina (D9).

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries)

### Sempre Fazer
- TDD: o teste falha antes do código de produção. Testes table-driven, sem `time.Sleep` (spec v8 4.1).
- Abrir as fontes só em leitura: SQLite com `file:<p>?mode=ro`; jsonl com `os.Open`. Nenhuma chamada de escrita, renome ou remoção fora de `DATA_DIR` e do diretório do cofre.
- Redigir o texto antes de qualquer `INSERT` no índice ou nas tabelas de turno.
- Todo caminho em `DATA_DIR` e no cofre por `os.OpenRoot`.
- Todo comando de shell da execução com `timeout Ns` e `< /dev/null`; teste de servidor só com `httptest` (AC-PROC-002/003).
- Fixtures sintéticas em `testdata/` para os 6 formatos. Nunca copiar transcrição real para o repositório.

### Perguntar Antes
- Qualquer dependência além de `modernc.org/sqlite`.
- Instalar gatilho em configuração de harness (`~/.claude/settings.json`, `config.yaml` do hermes, plugins). Cada instalação pede aprovação e faz cópia de segurança antes.
- Editar instruções globais (`CLAUDE.md`, `AGENTS.md` e equivalentes) para a porta de linguagem natural.
- Criar a tarefa agendada do Windows.

### Nunca Fazer
- Alterar, mover ou apagar transcrição original.
- Gravar segredo em claro no índice, em log ou em resposta HTTP.
- Servir o cofre por HTTP ou indexá-lo.
- Aceitar bind fora do loopback.
- Carregar script externo (widget.js ou CDN).
- Usar `alert`, `confirm`, `prompt`, emoji ou hex fora de `tokens.css`.
- Subagente, commit ou push sem pedido do usuário.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

### 3.1 Árvore VSA (spec v8 3.1)

```text
studio-brain/
├── cmd/server/main.go            # composition root: tzdata, config, DB, migrations, eventbus, fatias, CLI e HTTP
├── internal/platform/            # config, errs, database, eventbus, audit, httpkit, auth, svckit, uuid
├── internal/ingestao/            # 6 adaptadores, cursor, varredura, carga inicial, comando de gatilho
├── internal/cofre/               # segmentos gzip só de acréscimo e leitura
├── internal/redacao/             # 2 camadas, lista de inclusão e de exceção
├── internal/sessao/              # sessão, turno, evento, marcação; abas Painel, Projetos, Harness, Calendário, Sessão
├── internal/busca/               # FTS5, BM25, recall e campo de busca
├── internal/lancador/            # modelos de comando e comando de retomada
├── internal/retencao/            # sentinela: retenção, fonte apagada, disco, gatilho mudo
├── internal/gatilho/             # instalar, testar e remover o gatilho de cada harness
├── migrations/0001_init.sql      # tabelas e índices de todas as fatias
├── web/                          # Modo A: index.html, tokens/tokens.css, app.js, sw.js, ícones
├── arch_test.go  gate_test.go  AGENTS.md  MAPA_MODULOS.md  studio-app.json
├── Dockerfile  docker-stack.yml  .env.example  build.bat  build.sh  COMO_INSTALAR.md
```

As fatias não importam umas às outras. A `ingestao` declara as interfaces `Redator`, `GravadorCofre`, `GravadorSessao` e `GravadorBusca` com tipos primitivos e DTOs próprios. O `main.go` injeta as implementações.

### 3.2 Fluxo

```mermaid
flowchart LR
  F["6 fontes (só leitura)"] --> A["ingestao: adaptador do harness"]
  G["gatilho nativo / varredura 1 min / tarefa agendada"] --> A
  A --> C["cofre: bytes novos em membro gzip"]
  A --> R["redacao: 2 camadas"]
  R --> S["sessao: sessão, turno, evento, marcação"]
  R --> B["busca: FTS5"]
  B --> RC["recall CLI (teto 4 KB)"]
  B --> UI["web: busca no cabeçalho"]
  S --> UI2["web: 5 abas"]
  S --> L["lancador: comando de retomada"]
  T["retencao: sentinela"] --> UI2
```

### 3.3 Interfaces de linha de comando

| Comando | Efeito |
| :--- | :--- |
| `studio-brain serve [--addr 127.0.0.1:47321]` | Sobe o servidor local; recusa endereço fora do loopback. |
| `studio-brain ingest --harness <h> --sessao <id>` | Ingestão de 1 sessão (chamado pelo gatilho). Teto de 5 s, saída sempre 0. |
| `studio-brain ingest --varrer` | Varredura incremental de todas as fontes (tarefa agendada). |
| `studio-brain ingest --carga-inicial` | Carga completa com progresso. |
| `studio-brain recall "<pergunta>" [--projeto] [--harness] [--limite 5] [--bytes 4096] [--json]` | Top-k trechos com citação. |
| `studio-brain cofre ler --harness <h> --sessao <id>` | Devolve o bruto reconstituído. |
| `studio-brain gatilho instalar\|testar\|remover --harness <h>` | Gerencia o gatilho com cópia de segurança. |
| `studio-brain doctor [--contagem]` | Diagnóstico e contagem fonte contra índice. |

A CLI usa o mesmo banco que o servidor. A concorrência segue WAL, `busy_timeout=5000` e uma transação `BEGIN IMMEDIATE` por sessão.

### 3.4 Rotas HTTP (`http.NewServeMux`, padrão `METHOD /path`)

| Rota | Fatia |
| :--- | :--- |
| `GET /health`, `GET /ready` | platform |
| `GET /entrar?t=<token>` (troca o token local por cookie `studio_brain_session`) | platform/auth |
| `GET /api/painel` | sessao |
| `GET /api/projetos`, `GET /api/projetos/{id}/linha-do-tempo?cursor=` | sessao |
| `GET /api/harness` | sessao |
| `GET /api/calendario?mes=AAAA-MM`, `GET /api/calendario/{dia}` | sessao |
| `GET /api/sessoes/{id}`, `GET /api/sessoes/{id}/turnos?cursor=`, `GET /api/sessoes/{id}/exportar.md` | sessao |
| `GET /api/busca?q=&projeto=&harness=&de=&ate=&cursor=` | busca |
| `GET /api/lancadores`, `POST /api/lancadores`, `PUT /api/lancadores/{id}`, `DELETE /api/lancadores/{id}`, `GET /api/sessoes/{id}/retomada` | lancador |
| `GET /api/alertas`, `POST /api/alertas/{id}/resolver` | retencao |
| `POST /api/ingest/jobs` (202), `GET /api/ingest/jobs/{id}`, `GET /api/ingest/jobs/{id}/eventos` (SSE), `GET /api/ingest/estado` | ingestao |
| `GET/POST/DELETE /api/redacao/inclusoes`, `GET/POST/DELETE /api/redacao/excecoes`, `POST /api/redacao/reindexar` (202) | redacao |
| `GET /api/gatilhos`, `POST /api/gatilhos/{harness}/testar` | gatilho |
| `POST /api/backup` (`VACUUM INTO`), `GET /api/v1/ping` (svckit) | platform |

### 3.5 Costuras de Teste
- **Primária:** `ingestao.Adaptador` (`Descobrir(ctx) iter.Seq2[Unidade, error]` e `Ler(ctx, Unidade, Cursor) (Lote, Cursor, error)`). Cada um dos 6 adaptadores roda sobre fixture em `testdata/<harness>/`.
- **Secundárias:** `redacao.Redator.Redigir(texto) (string, []Achado)`; `busca.Service.Recall(ctx, actor, Pedido)`; `cofre.Service.Acrescentar(ctx, actor, chave, []byte)`; `lancador.Service.Comando(ctx, actor, sessaoID)`.

---

## 4. Contratos de Dados & Schemas Formais

### 4.1 Tabelas (migrations/0001_init.sql), donas por fatia

```sql
-- sessao
CREATE TABLE sessao (
  id TEXT PRIMARY KEY,                 -- UUIDv7
  chave TEXT NOT NULL UNIQUE,          -- '<harness>:<id nativo>' (corrige a colisão de ID do legado)
  harness TEXT NOT NULL CHECK (harness IN ('claude','agy','opencode','mimo','omp','hermes')),
  id_nativo TEXT NOT NULL,
  mae_chave TEXT,                      -- sessão-mãe (subagente, filha, aninhada)
  projeto_chave TEXT NOT NULL,         -- cwd normalizado ou raiz git
  projeto_nome TEXT NOT NULL,
  cwd TEXT, git_branch TEXT, perfil TEXT, modelo TEXT, titulo TEXT,
  inicio_utc TEXT, fim_utc TEXT,       -- RFC 3339
  turnos INTEGER NOT NULL DEFAULT 0,
  so_metadado INTEGER NOT NULL DEFAULT 0,
  tokens_entrada INTEGER NOT NULL DEFAULT 0, tokens_saida INTEGER NOT NULL DEFAULT 0,
  tokens_raciocinio INTEGER NOT NULL DEFAULT 0, tokens_cache INTEGER NOT NULL DEFAULT 0,
  tokens_estimados INTEGER NOT NULL DEFAULT 0,
  fonte_caminho TEXT NOT NULL, fonte_estado TEXT NOT NULL DEFAULT 'presente' CHECK (fonte_estado IN ('presente','apagada')),
  version INTEGER NOT NULL DEFAULT 1, atualizado_utc TEXT NOT NULL
);
CREATE INDEX ix_sessao_projeto_inicio ON sessao(projeto_chave, inicio_utc);
CREATE INDEX ix_sessao_harness_inicio ON sessao(harness, inicio_utc);
CREATE INDEX ix_sessao_inicio ON sessao(inicio_utc);
CREATE INDEX ix_sessao_mae ON sessao(mae_chave);

CREATE TABLE turno (
  id TEXT PRIMARY KEY, sessao_id TEXT NOT NULL REFERENCES sessao(id) ON DELETE CASCADE,
  ordem INTEGER NOT NULL, inicio_utc TEXT,
  pedido TEXT NOT NULL, resposta TEXT NOT NULL,   -- já redigidos
  UNIQUE (sessao_id, ordem)
);
CREATE TABLE evento (
  id TEXT PRIMARY KEY, turno_id TEXT NOT NULL REFERENCES turno(id) ON DELETE CASCADE,
  ordem INTEGER NOT NULL,
  tipo TEXT NOT NULL CHECK (tipo IN ('chamada','erro')),
  ferramenta TEXT, resumo TEXT NOT NULL           -- redigido; teto 2 KB
);
CREATE INDEX ix_evento_turno ON evento(turno_id, ordem);
CREATE TABLE marcacao (
  id TEXT PRIMARY KEY, turno_id TEXT NOT NULL REFERENCES turno(id) ON DELETE CASCADE,
  tipo TEXT NOT NULL CHECK (tipo IN ('anticorpo','padrao','lei','aprendizado')),
  corpo TEXT NOT NULL, contexto TEXT NOT NULL,
  estado TEXT NOT NULL DEFAULT 'candidato' CHECK (estado IN ('candidato','aprovado','rejeitado','editado')),
  origem TEXT NOT NULL DEFAULT 'usuario', version INTEGER NOT NULL DEFAULT 1, criado_utc TEXT NOT NULL
);
CREATE INDEX ix_marcacao_estado ON marcacao(estado, criado_utc);

-- busca (cópia redigida própria; a fatia não lê tabelas de sessao)
CREATE TABLE trecho (
  id INTEGER PRIMARY KEY, sessao_chave TEXT NOT NULL, harness TEXT NOT NULL, projeto_chave TEXT NOT NULL,
  turno_ordem INTEGER NOT NULL, inicio_utc TEXT, campo TEXT NOT NULL CHECK (campo IN ('pedido','resposta','erro')),
  texto TEXT NOT NULL
);
CREATE INDEX ix_trecho_sessao ON trecho(sessao_chave, turno_ordem);
CREATE INDEX ix_trecho_filtros ON trecho(projeto_chave, harness, inicio_utc);
CREATE VIRTUAL TABLE trecho_fts USING fts5(texto, content='trecho', content_rowid='id',
  tokenize='unicode61 remove_diacritics 2');

-- cofre
CREATE TABLE cofre_segmento (
  id TEXT PRIMARY KEY, chave TEXT NOT NULL, ordem INTEGER NOT NULL,
  bytes_brutos INTEGER NOT NULL, bytes_gzip INTEGER NOT NULL, sha256_bruto TEXT NOT NULL,
  tipo TEXT NOT NULL CHECK (tipo IN ('acrescimo','base','linhas')), criado_utc TEXT NOT NULL,
  UNIQUE (chave, ordem)
);

-- ingestao
CREATE TABLE fonte_cursor (
  chave TEXT PRIMARY KEY, caminho TEXT NOT NULL, tamanho INTEGER NOT NULL, mtime_utc TEXT NOT NULL,
  deslocamento INTEGER NOT NULL DEFAULT 0, marca_sqlite TEXT, atualizado_utc TEXT NOT NULL
);
CREATE TABLE ingest_execucao (
  id TEXT PRIMARY KEY, origem TEXT NOT NULL CHECK (origem IN ('gatilho','varredura','carga','manual')),
  harness TEXT, inicio_utc TEXT NOT NULL, fim_utc TEXT, sessoes INTEGER NOT NULL DEFAULT 0,
  falhas INTEGER NOT NULL DEFAULT 0, estado TEXT NOT NULL CHECK (estado IN ('rodando','concluido','falhou'))
);
CREATE INDEX ix_ingest_harness_inicio ON ingest_execucao(harness, origem, inicio_utc);

-- redacao
CREATE TABLE redacao_hash (
  id TEXT PRIMARY KEY, lista TEXT NOT NULL CHECK (lista IN ('inclusao','excecao')),
  nome TEXT NOT NULL, sha256 TEXT NOT NULL, tamanho INTEGER NOT NULL, criado_utc TEXT NOT NULL,
  UNIQUE (lista, sha256)
);

-- lancador
CREATE TABLE lancador (
  id TEXT PRIMARY KEY, harness TEXT NOT NULL, perfil TEXT NOT NULL, binario TEXT NOT NULL,
  modelo_comando TEXT NOT NULL, padrao INTEGER NOT NULL DEFAULT 0, version INTEGER NOT NULL DEFAULT 1,
  UNIQUE (harness, perfil)
);

-- retencao
CREATE TABLE alerta (
  id TEXT PRIMARY KEY, tipo TEXT NOT NULL CHECK (tipo IN ('retencao','fonte_apagada','disco','gatilho_mudo','redacao')),
  alvo TEXT NOT NULL, mensagem TEXT NOT NULL, estado TEXT NOT NULL DEFAULT 'aberto' CHECK (estado IN ('aberto','resolvido')),
  criado_utc TEXT NOT NULL, UNIQUE (tipo, alvo, estado)
);
CREATE INDEX ix_alerta_estado ON alerta(estado, criado_utc);
-- platform/audit: tabela audit_log append-only (spec v8 4.3)
```

### 4.2 Modelo canônico do adaptador (internal/ingestao/model.go)

```go
type Harness string // "claude" | "agy" | "opencode" | "mimo" | "omp" | "hermes"

type Unidade struct {
	Harness   Harness
	IDNativo  string
	MaeID     string // vazio quando não há sessão-mãe
	Caminho   string // arquivo jsonl ou banco SQLite
	Tamanho   int64
	Mtime     time.Time
}

type Evento struct {
	Tipo       string // "chamada" | "erro"
	Ferramenta string
	Resumo     string // bruto; a redação roda antes de gravar
}

type Turno struct {
	Ordem    int
	Inicio   time.Time
	Pedido   string
	Resposta string
	Eventos  []Evento
}

type Lote struct {
	Unidade     Unidade
	Cwd, Branch string
	Perfil      string // ex.: "claude-gateway"; vazio quando a fonte não informa
	Modelo      string
	Titulo      string
	Turnos      []Turno // só os novos desde o cursor
	Bruto       []byte  // bytes novos (jsonl) ou linhas JSON cruas (SQLite) para o cofre
	Reescrita   bool    // a fonte encolheu ou mudou antes do cursor: reprocessa a sessão inteira
	Tokens      Tokens
}
```

### 4.3 Saída do `recall --json`

```json
{"pergunta":"cabecalho studio pipe","bytes":3810,"cortado":false,
 "trechos":[{"harness":"claude","sessao":"<id nativo>","turno":12,"data":"2026-11-30T14:02:11Z",
             "projeto":"studio-pipe","campo":"resposta","trecho":"... [cabeçalho] de 56px ...","score":-7.42}]}
```

---

## 5. Requisitos (EARS) e Critérios Binários de Aceite

### Épico E01 • Ingestão, fontes e projeto

**R1 Cobertura.** O sistema deve descobrir todas as unidades das 6 fontes, incluindo subagentes do Claude, sessões aninhadas do omp, filhas do opencode, do mimo e do hermes, e pastas do agy sem transcript.

* [ ] `AC-E01.1` Dado fixtures dos 6 formatos com 2 sessões-mãe, 1 subagente, 1 aninhada e 1 pasta agy sem transcript, quando `ingest --carga-inicial` roda, então cada unidade vira 1 linha em `sessao`, a pasta sem transcript tem `so_metadado=1`, e filhas têm `mae_chave` preenchida.
* [ ] `AC-E01.2` Dado o opencode com IDs em `session` e em `session_v2`, quando o adaptador descobre, então o total é a união sem repetição dos IDs.
* [ ] `AC-E01.3` Dado as fontes reais, quando `studio-brain doctor --contagem` roda após a carga, então, para cada harness, unidades na fonte = linhas em `sessao`, com saída 0; diferença dá saída 1 e lista as chaves faltantes.

**R2 Chave canônica.** O sistema deve identificar a sessão por `<harness>:<id nativo>`.

* [ ] `AC-E01.4` Dado o mesmo ID nativo em dois harnesses, quando ambos são ingeridos, então existem 2 linhas em `sessao` com chaves diferentes.

**R3 Fontes só leitura.** Enquanto ingere, o sistema não deve escrever em nenhum arquivo das fontes.

* [ ] `AC-E01.5` Dado o SHA-256 e o mtime de cada fixture antes da carga, quando a carga e 3 varreduras terminam, então SHA-256 e mtime são iguais.
* [ ] `AC-E01.6` Dado o código de `internal/ingestao`, quando `gate_test.go` roda, então nenhum `sql.Open` de fonte aparece sem `mode=ro` e nenhum `os.Create`, `os.WriteFile`, `os.Rename` ou `os.Remove` recebe caminho de fonte.

**R4 Turnos e eventos.** O sistema deve montar turnos (pedido do usuário até o próximo pedido) e guardar chamadas e erros de ferramenta.

* [ ] `AC-E01.7` Dado uma fixture por harness com 1 erro de ferramenta, quando a sessão é ingerida, então existe 1 `evento` de tipo `erro` com a regra do harness: claude `is_error=true`; agy `status=ERROR` ou `type=ERROR_MESSAGE`; opencode e mimo `state.status=error`; omp `isError=true`; hermes `error` não nulo, `success=false` ou `exit_code` diferente de 0.
* [ ] `AC-E01.8` Dado um registro Claude `user` que só contém `tool_result`, quando o turno é montado, então ele não abre turno novo (paridade com `parse_claude_transcript`).
* [ ] `AC-E01.9` Dado um pedido com `<USER_REQUEST>` e `<ADDITIONAL_METADATA>`, quando normalizado, então o pedido guarda só o conteúdo de `<USER_REQUEST>` (paridade com `clean_user_prompt`).

**R5 Projeto.** O sistema deve derivar o projeto do `cwd` da sessão, subindo até a pasta com `.git` quando ela existir, sem executar `git` e sem prefixo fixo de host.

* [ ] `AC-E01.10` Dado `cwd` `C:\Users\x\Desktop\LegoLoop\docs` com `.git` em `LegoLoop`, quando o projeto é derivado, então `projeto_chave` é `c:/users/x/desktop/legoloop` e `projeto_nome` é `LegoLoop`.

### Épico E02 • Redação de segredos (feature 11)

**R6 Redação.** Antes de gravar texto em `turno`, `evento`, `marcacao` ou `trecho`, o sistema deve trocar cada segredo por `[REDACTED:<NOME>]`.

* [ ] `AC-E02.1` Camada de contexto, qualquer tamanho: dado `senha: ab1`, `password=x9`, `--password q`, `PGPASSWORD=k`, `"password":"z"`, `https://u:p@h`, quando redigido, então nenhum dos valores sobra no texto.
* [ ] `AC-E02.2` Camada de formato: dado um exemplo sintético de `sk-`, `ghp_`, `github_pat_`, `AKIA`, JWT, bloco `PRIVATE KEY` e `Authorization: Bearer`, quando redigido, então nenhum valor sobra.
* [ ] `AC-E02.3` Camada de valor: dado `API_TOKEN=Abc123!x` no ambiente de teste, quando o texto contém o token `Abc123!x`, então vira `[REDACTED:API_TOKEN]`; dado `X_SECRET=palavras` (8 letras, 1 classe), então o texto `palavras` fica intacto.
* [ ] `AC-E02.4` Dado `CONTA_SECRET_USER=fulano`, quando o texto contém `fulano`, então fica intacto (sufixo `_USER` é identificador).
* [ ] `AC-E02.5` Dado o SHA-256 de `q7` na lista de inclusão, quando o texto contém o token `q7`, então vira `[REDACTED:MANUAL]`; o banco não contém `q7` em nenhuma tabela.
* [ ] `AC-E02.6` Corpus: dado 50 segredos plantados nas 3 camadas, quando a carga termina, então uma busca por cada valor em todas as tabelas de texto retorna 0 linhas, e o log tem só contagens por nome.
* [ ] `AC-E02.7` Dado uma regra nova de inclusão, quando `POST /api/redacao/reindexar` conclui, então o índice é refeito a partir do cofre e o valor novo não sobra.

### Épico E03 • Marcações

**R7 Marcações.** Quando uma mensagem do usuário tem linha que começa com `#anticorpo`, `#padrao`, `#padrão`, `#lei` ou `#aprendizado` seguida de texto, fora de bloco de código, o sistema deve criar `marcacao` em estado `candidato`.

* [ ] `AC-E03.1` Dado `#anticorpo nunca usar heredoc` no início de linha do usuário, então 1 `marcacao` com corpo `nunca usar heredoc` e `contexto` igual à resposta anterior do agente (redigida).
* [ ] `AC-E03.2` Dado o mesmo texto no meio de frase, dentro de bloco de código, em resposta do agente, ou `#lei` sem texto, então 0 marcações.
* [ ] `AC-E03.3` Dado o texto do pedido inicial deste ciclo ("#anticorpo, #padrao, #lei e #aprendizado" no meio de frase), então 0 marcações.

### Épico E04 • Cofre bruto (D6)

**R8 Cofre.** O sistema deve acrescentar ao cofre só os bytes novos de cada sessão, como membro gzip, e nunca apagar nem reescrever segmento.

* [ ] `AC-E04.1` Dado um jsonl ingerido em 3 etapas (100, 50 e 30 linhas), quando `cofre ler` roda, então a saída é byte a byte igual ao arquivo de 180 linhas e existem 3 segmentos `acrescimo`.
* [ ] `AC-E04.2` Dado uma fonte SQLite com 1 linha alterada, quando a varredura roda, então um segmento `linhas` traz só a linha alterada, e a leitura devolve a versão mais recente.
* [ ] `AC-E04.3` Dado um jsonl que encolheu, quando a varredura roda, então um segmento `base` guarda o arquivo inteiro, a sessão é reprocessada e os segmentos antigos continuam.
* [ ] `AC-E04.4` Dado o agy, quando ingerido, então o cofre recebe só `transcript_full.jsonl`.
* [ ] `AC-E04.5` Dado qualquer rota HTTP, quando `gate_test.go` roda, então nenhuma rota lê do diretório do cofre e nenhum texto do cofre entra em `trecho`.

### Épico E05 • Atualização (D5)

**R9 Varredura.** O sistema deve varrer as fontes a cada 1 minuto com o servidor de pé, no boot e por comando, comparando tamanho e mtime e processando só o que mudou.

* [ ] `AC-E05.1` Dado 100 unidades sem mudança, quando a varredura roda, então 0 adaptadores fazem parse e `ingest_execucao.sessoes=0`.
* [ ] `AC-E05.2` Dado 1 jsonl com 5 linhas novas, quando a varredura roda, então só essa unidade é lida a partir de `deslocamento` e os turnos novos aparecem no índice.
* [ ] `AC-E05.3` Dado o relógio controlado (`testing/synctest`), quando passam 60 s, então a varredura dispara 1 vez.
* [ ] `AC-E05.4` Dado uma sessão nova numa fixture, quando a varredura seguinte termina, então a sessão é encontrada por `recall`.

**R10 Gatilho nativo.** O sistema deve oferecer o gatilho de cada harness. O gatilho chama `ingest --harness <h> --sessao <id>` com teto de 5 s e sai sempre com código 0.

* [ ] `AC-E05.5` Dado o banco travado por outra escrita, quando o gatilho roda, então ele termina em até 5 s, sai com 0 e grava a falha no log.
* [ ] `AC-E05.6` Dado `gatilho instalar --harness <h>`, quando roda, então cria cópia de segurança datada da configuração, só depois escreve, e `gatilho remover` restaura o conteúdo anterior byte a byte.
* [ ] `AC-E05.7` Dado `gatilho testar --harness <h>` numa sessão real curta, quando o harness termina 1 turno, então `ingest_execucao` tem 1 linha `origem=gatilho` daquele harness em até 5 s. O gatilho só fica `ativo` com esse teste aprovado; sem aprovação, fica `sem_evento_provado` e a varredura cobre o harness.
* [ ] `AC-E05.8` Dado `ingest --varrer` registrado como tarefa agendada (ação com aprovação), quando a tarefa roda com o servidor parado, então a varredura conclui sem abrir porta HTTP.

### Épico E06 • Busca e recall (D8)

**R11 Recall.** O sistema deve devolver os top-k trechos por BM25 com `snippet()`, citando harness, sessão, turno, data e projeto, dentro do teto de bytes.

* [ ] `AC-E06.1` Dado o índice com `Sessão açúcar`, quando `recall "acucar"`, então 1 trecho volta (FTS5 sem acento sob `modernc.org/sqlite`).
* [ ] `AC-E06.2` Dado 50 trechos relevantes, quando `recall` roda sem `--bytes`, então a saída tem no máximo 4.096 bytes e `cortado=true`; com `--bytes 20000`, o teto aplicado é 12.288.
* [ ] `AC-E06.3` Dado `--projeto` e `--harness`, então todos os trechos devolvidos têm esse projeto e esse harness.
* [ ] `AC-E06.4` Dado `-`, `"`, `*` ou `NEAR` na pergunta, quando o recall monta a consulta FTS5, então não há erro de sintaxe (os termos vão entre aspas).

**R17 Desempenho.** O recall deve responder com p95 abaixo de 300 ms sobre um índice do tamanho real.

* [ ] `AC-NF.1` Dado um índice sintético de 2.300 sessões e 35 MB de texto, quando `BenchmarkRecall` roda 1.000 perguntas com `b.ReportAllocs()`, então o p95 medido fica abaixo de 300 ms.
* [ ] `AC-NF.2` Dado a carga inicial, quando roda pela UI, então `POST /api/ingest/jobs` responde 202 com `jobId` e o SSE emite progresso por harness.

**R18 Portas universais.** A consulta deve existir nos 6 harnesses por 4 portas.

* [ ] `AC-E06.5` A skill `legoloop-brain` existe no Cofre do LegoLoop, chama `studio-brain recall` e passa em `legoloop validate`.
* [ ] `AC-E06.6` Para cada harness com pasta de comandos ou skills provada (claude, opencode, agy, hermes, omp), existe o `/brain` gerado da skill; para o mimo, o gerador prova a pasta ou registra "só MCP".
* [ ] `AC-E06.7` A linha de instrução global de cada harness só é gravada após aprovação do usuário, com cópia de segurança.

### Épico E07 • Interface (5 abas e busca)

**R12 Telas.** O sistema deve oferecer Painel, Projetos, Harness, Calendário e Sessão, e um campo de busca no cabeçalho.

* [ ] `AC-E07.1` Painel: totais de sessões, turnos e tokens; mapa de calor diário; top projetos; top harnesses; último ingest por harness; alertas abertos.
* [ ] `AC-E07.2` Projetos: lista paginada por cursor; o projeto abre a linha do tempo da primeira à última sessão, com filhas agrupadas sob a sessão-mãe.
* [ ] `AC-E07.3` Harness: sessões por harness e por modelo.
* [ ] `AC-E07.4` Calendário: mês, semana e dia; o clique no dia lista as sessões do dia (fuso America/Sao_Paulo na tela, UTC no banco).
* [ ] `AC-E07.5` Sessão: turno a turno com pedido, resposta, chamadas e erros; exportação Markdown com cerca de crases dinâmica (paridade com `wrap_in_copyable_block`); marca `fonte apagada, cópia no cofre` quando for o caso.
* [ ] `AC-E07.6` Busca: filtros de projeto, harness e intervalo de datas; o resultado abre a sessão no turno citado.
* [ ] `AC-E07.7` Spec v8 7.x: cabeçalho de 56 px com logo Orchid, abas no desktop e 3 `.icon-btn` (Tema, Roteador com lista local, Menu); rodapé MIT fixo; barra inferior só no mobile com SVG e palavra; `100dvh`; scrollbar de até 3 px; gaveta de 440 px com Manual, Configurações (lançadores, redação, gatilhos) e Conta & Backup; zero `alert/confirm/prompt`; modais com `role=dialog`, foco preso e `Esc`.
* [ ] `AC-E07.8` Tokens: `--kf-app-brand: #F0ABFC`; `--kf-app-brand-text` `#5B4160` no claro e `#F0ABFC` no escuro; script de contraste no gate confirma `>= 7:1` nas 8 superfícies.

### Épico E08 • Lançador de retomada (feature 15)

**R13 Lançador.** O sistema deve gerar só o comando do harness de origem, com `cd` no `cwd` e o perfil de origem.

* [ ] `AC-E08.1` Dado o modelo `claude-gateway --dangerously-skip-permissions --model {model} --effort {effort} --resume {id}` e uma sessão com perfil `claude-gateway`, então o comando é `cd "<cwd>" && claude-gateway ... --resume <id>` com as variáveis trocadas.
* [ ] `AC-E08.2` Padrões: claude `--resume {id}`; agy `--conversation {id}`; opencode `--session {id}`; mimo `--session {id}`; omp `--resume {id}`; hermes `--resume {id}`.
* [ ] `AC-E08.3` Dado o binário ausente do PATH (`exec.LookPath`) ou `fonte_estado=apagada`, então o botão fica inativo com o motivo visível.
* [ ] `AC-E08.4` Dado `cwd` com espaço, aspas ou `&`, então o comando sai com aspas corretas e sem injeção.
* [ ] `AC-E08.5` Teste manual registrado: o comando copiado retoma a sessão nos 6 harnesses.

### Épico E09 • Sentinela (feature 10)

**R14 Sentinela.** O sistema deve criar alerta quando:

* [ ] `AC-E09.1` `cleanupPeriodDays` está ausente ou abaixo de 3650 em `~/.claude/settings.json` (alerta `retencao`).
* [ ] `AC-E09.2` uma sessão ingerida some da fonte (alerta `fonte_apagada`, `fonte_estado=apagada`, sessão legível pelo cofre).
* [ ] `AC-E09.3` o disco do cofre tem menos de 10 GB livres (alerta `disco`).
* [ ] `AC-E09.4` um gatilho `ativo` fica mais de 24 h sem execução com sessões novas na fonte (alerta `gatilho_mudo`).
* [ ] `AC-E09.5` alerta repetido do mesmo tipo e alvo não duplica (índice único).

### Épico E10 • Segurança local e conformidade

**R15 Local.** O sistema deve rodar só no loopback, com token local e sem script externo.

* [ ] `AC-E10.1` `serve --addr 0.0.0.0:47321` ou IP de rede sai com 1 e mensagem; `127.0.0.1` e `[::1]` sobem.
* [ ] `AC-E10.2` Sem cookie válido, `/api/*` responde 401; `/entrar?t=` com token errado responde 401 sem revelar o token.
* [ ] `AC-E10.3` A CSP não libera origem externa; o HTML não tem `<script src="http`.
* [ ] `AC-E10.4` Mutation com `Origin` diferente responde 403 (anti-CSRF).

**R16 Conformidade spec v8.**

* [ ] `AC-E10.5` `arch_test.go` reprova import cruzado entre fatias e pasta horizontal.
* [ ] `AC-E10.6` `go vet ./...`, `go test -race ./...`, `go test -tags=gate ./...` e `govulncheck ./...` saem com 0.
* [ ] `AC-E10.7` Prints reais em 1280 px e 390 px nos dois temas; `docs/caderno-auditoria.html` gerado como última etapa.
* [ ] `AC-E10.8` `studio-app.json` estrito, `Dockerfile` e `docker-stack.yml` válidos no gate, com a exceção D4 registrada em `AGENTS.md` (sem deploy, sem SSO, sem widget.js).

### Matriz de paridade com o legado (AC-REA)

A tabela completa das 28 funções está em `2026-12-03_REA_STUDIO_BRAIN.md`. Os ACs acima cobrem: itens 6 e 13 (`AC-E01.8`, `AC-E01.9`), 12 a 16 (`AC-E01.7`), 3 e 4 (`AC-E01.10`), 11 (coluna `tokens_estimados`), 20 (`AC-E07.5`), 22 (`inicio_utc`), 23 (`AC-E08.*`), 25 (`AC-E05.*`) e 26 (`AC-E09.*`). Itens descartados: 5 e 27, com motivo no REA.

### Fora desta SPEC

Features 1 a 9, 12 e 14, curadoria de marcações, vetores, injeção automática, aba Identidade, deploy na VPS, SSO, widget.js e as fontes `.gemini/tmp`, Cline e Cursor. A exclusão LGPD apaga o projeto do índice; o cofre não é apagado por nenhuma rota (D6).

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação (cada um com `timeout` e `< /dev/null`)
- Build: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o studio-brain.exe ./cmd/server`
- Testes: `go test -race ./...` e `go test -tags=gate ./...`
- Estática: `go vet ./...` e `gofmt -l .` sem saída
- Vulnerabilidades: `govulncheck ./...`
- Contagem real: `studio-brain doctor --contagem` com saída 0

### Critério de Done Global
1. Todos os `AC-E*` e `AC-NF.*` marcados `[x]` com a prova (comando e resultado) ao lado.
2. Gates e testes com saída 0.
3. Carga inicial real concluída e `doctor --contagem` com saída 0.
4. Teste manual do lançador nos 6 harnesses registrado.
5. Caderno de auditoria gerado.
6. Nenhum processo de teste deixado rodando.

---
🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**
*As premissas, fronteiras, contratos e critérios binários atendem à INTENT aprovada?*
*Somente após a aprovação explícita do usuário, o planejamento (PLAN, ROUTE e DAG) começa.*
