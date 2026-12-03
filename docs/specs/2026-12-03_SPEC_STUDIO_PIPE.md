---
id: SPEC-STUDIO-PIPE-01
status: APPROVED
date: 2026-12-03
schema_version: 2
upstream: [INTENT-STUDIO-PIPE]
covers: [R1, R2, R3, R4]
---

# 📋 SPEC: Studio Pipe — Reconstrução Híbrida Clean-Room MIT (Daemon Rust + App Go)

> **Status:** Aprovado pelo Usuário  
> **Data:** 2026-12-03  
> **Versão:** 1.0.0  
> **Autor:** Heverton Eduardo Peres / Antigravity  
> **Iniciativa:** Studio Pipe (Licença MIT)  
> **Referência da Intenção:** [docs/intents/2026-12-03_INTENT_STUDIO_PIPE.md](../intents/2026-12-03_INTENT_STUDIO_PIPE.md)  
> **Alvo Primário:** `projetos/studio-apps/studio-pipe/daemon` (Rust) e `projetos/studio-apps/studio-pipe/app` (Go 1.24+ Tier 2)  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Valide todas as premissas no Stop-Gate 02 antes da geração do PLAN e do código:
1. **Runtime e Compilação:** App principal em Go 1.24+ com `CGO_ENABLED=0` e stdlib `net/http` (zero frameworks web); daemon nativo em Rust (`cargo` instalado em `~/.cargo/bin`) compilado para binário autônomo `studio-pipe-daemon.exe`.
2. **Armazenamento Local:** Banco SQLite em modo WAL em `%LOCALAPPDATA%\studio-pipe\db.sqlite` (ou diretório configurável via `STUDIO_PIPE_DATA_DIR`), com tabelas FTS5 (`frames_fts`, `audio_fts`) e mídia em subpasta `media/`. O app Go acessa o banco via `modernc.org/sqlite` (exceção Tier 2 da `spec_suite_studio_apps_v8.md`).
3. **Comunicação e Segurança:** Loopback exclusivo `127.0.0.1` (daemon em `127.0.0.1:3035`, app Go em `127.0.0.1:8090`), zero exposição em `0.0.0.0`, sem telemetria externa, lista padrão de janelas sensíveis bloqueadas antes da gravação no banco.
4. **Licença e Origem Limpa:** 100% do código escrito do zero sob licença MIT (`LICENSE` na raiz de `projetos/studio-apps/studio-pipe/`). Nenhum arquivo é copiado de `Desktop\screenpipe-main` ou de repositórios sob licença comercial.

---

## 2. Fronteiras de Ação & Regras de Governança

* **Sempre Fazer:**
  * Desenvolver com TDD Red-Green em Go (`go test -count=1 ./...`) e em Rust (`cargo test`).
  * Seguir a arquitetura VSA da `spec_suite_studio_apps_v8.md` em Go (`internal/<dominio>/{handler,service,repository,model,service_test}.go`, funções <= 35 linhas, `arch_test.go`, `go test -tags=gate ./...`).
  * Validar caminhos com `filepath.Join` e `os.Root` para evitar traversal fora de `STUDIO_PIPE_DATA_DIR`.
  * Registrar o servidor MCP próprio (`studio-pipe-mcp`) no `~/.legoloop/mcp-registry.json` em modo lazy ao final do ciclo.
* **Perguntar Antes:**
  * Adicionar qualquer dependência externa no `go.mod` além de `modernc.org/sqlite` e `github.com/google/uuid`.
  * Alterar o schema SQLite WAL depois de publicada a migração inicial `001_init.sql`.
  * Alterar portas padrão ou nomes das ferramentas MCP.
* **Nunca Fazer:**
  * Copiar código de `Desktop\screenpipe-main` ou de repositórios sob licença comercial.
  * Criar stubs, funções vazias ou `TODO` em código de produção (Lei #1).
  * Usar `CGO_ENABLED=1` no binário Go, `alert/confirm/prompt` ou emojis na interface web.
  * Gravar credenciais, segredos ou arquivos de build na raiz do repositório `LegoLoop`.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

O `Studio Pipe` separa captura nativa de baixo nível (Rust) da camada de interface, busca, retenção e integração com agentes (Go):
- **`daemon/` (Rust MIT):** captura periódica/por evento de janelas ativas no Windows (título, processo, texto de acessibilidade UIA e fallback OCR), captura de áudio/transcrição local, filtro de janelas sensíveis, escrita concorrente no SQLite WAL e endpoint `GET /health` + `POST /control`.
- **`app/` (Go 1.24+ MIT, VSA):** supervisiona o processo `studio-pipe-daemon.exe`, lê o SQLite WAL via `modernc.org/sqlite`, executa busca FTS5 unificada, aplica política de retenção por dias e piso de 20 GB livres, serve a interface web acromática AAA (`Leis 1-14` da spec v8) e expõe servidor MCP STDIO (`studio-pipe mcp`) para o `legoloop mcp-router`.

### Diagrama de Fronteiras (Mermaid)

```mermaid
flowchart TD
    subgraph DaemonRust ["Daemon Rust (studio-pipe-daemon)"]
        D1["Captura Tela e UIA"] --> D2["Filtro Privacidade"]
        D3["Captura Audio Local"] --> D2
        D2 --> D4["Gravador SQLite WAL"]
    end

    subgraph Storage ["Armazenamento Local"]
        DB["db.sqlite (WAL e FTS5)"]
        Media["Pasta media local"]
    end

    subgraph AppGo ["App Go VSA (studio-pipe)"]
        G1["Dominio Busca FTS5"]
        G2["Dominio Retencao"]
        G3["Dominio Daemon"]
        G4["Servidor MCP STDIO"]
        G5["Interface Web AAA"]
    end

    D4 --> DB
    D4 --> Media
    DB --> G1
    DB --> G2
    Media --> G2
    G3 -->|"HTTP loopback"| DaemonRust
    G1 --> G5
    G1 --> G4
    G2 --> G5
    G3 --> G5
```

### Costuras de Teste (Test Seams)
* **Costura Primária Go:** `internal/busca.Service.Buscar(ctx, actor, filtro)` e `internal/retencao.Service.ExecutarLimpeza(ctx, actor, politica)` com banco SQLite WAL temporário real (`t.TempDir()`).
* **Costura Primária Rust:** `daemon::pipeline::CapturePipeline::process_event(event)` com repositório SQLite em diretório temporário e capturador injetável por trait (`ScreenSource`, `AudioSource`).
* **Costura MCP:** `internal/mcp.Server.HandleJSONRPC(ctx, req)` validando despacho das ferramentas de busca, contexto, saúde e fluxos sem rede externa.
* **Dublês Permitidos:** apenas fontes de hardware (`ScreenSource`, `AudioSource`), relógio (`Clock`) e processo filho do daemon em `_test.go` / `#[cfg(test)]`.

---

## 4. Contratos de Dados & Schemas Formais

### Schema SQLite WAL (`001_init.sql`)
```sql
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS frames (
    id TEXT PRIMARY KEY,
    captured_at TEXT NOT NULL,
    app_name TEXT NOT NULL,
    window_title TEXT NOT NULL,
    ocr_text TEXT NOT NULL,
    a11y_text TEXT NOT NULL,
    media_path TEXT NOT NULL DEFAULT ''
);

CREATE VIRTUAL TABLE IF NOT EXISTS frames_fts USING fts5(
    app_name, window_title, ocr_text, a11y_text,
    content='frames', content_rowid='rowid'
);

CREATE TABLE IF NOT EXISTS audio_chunks (
    id TEXT PRIMARY KEY,
    captured_at TEXT NOT NULL,
    device_name TEXT NOT NULL,
    transcript TEXT NOT NULL,
    media_path TEXT NOT NULL DEFAULT ''
);

CREATE VIRTUAL TABLE IF NOT EXISTS audio_fts USING fts5(
    device_name, transcript,
    content='audio_chunks', content_rowid='rowid'
);

CREATE TABLE IF NOT EXISTS workflows (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    trigger_desc TEXT NOT NULL,
    steps_json TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
```

### Contratos Go (`internal/busca/model.go` e `internal/retencao/model.go`)
```go
package busca

import "errors"

var ErrFiltroInvalido = errors.New("busca: filtro invalido")

type Filtro struct {
	Query      string `json:"q"`
	Tipo       string `json:"tipo"` // all, tela, audio
	App        string `json:"app,omitempty"`
	InicioUTC  string `json:"inicio_utc,omitempty"`
	FimUTC     string `json:"fim_utc,omitempty"`
	Limite     int    `json:"limite"`
}

type ItemResultado struct {
	ID          string `json:"id"`
	Tipo        string `json:"tipo"`
	CapturedAt  string `json:"captured_at"`
	AppName     string `json:"app_name"`
	WindowTitle string `json:"window_title"`
	Trecho      string `json:"trecho"`
}
```

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

### Épico 01 — Núcleo SQLite WAL e Daemon Rust (`daemon/`)

* [ ] `AC-E01.1`: **Inicialização do banco WAL e gravação de captura limpa**
  * **Dado que:** Um diretório temporário vazio e um evento de captura de tela não sensível (`app: "Code"`, `window: "main.go"`, `text: "func main"`).
  * **Quando:** `CapturePipeline::process_event` processa o evento.
  * **Então:** O banco `db.sqlite` em modo WAL contém 1 registro em `frames` e busca FTS5 por `"func main"` retorna o mesmo `id` (`cargo test` exit 0).
* [ ] `AC-E01.2`: **Bloqueio de janela sensível antes da indexação**
  * **Dado que:** Lista de exclusão contendo `"1Password"` e `"Bitwarden"` e evento com `window_title: "1Password - Cofre"`.
  * **Quando:** `CapturePipeline::process_event` processa o evento.
  * **Então:** O evento é descartado sem erro fatal, zero linhas são gravadas em `frames` e o contador de bloqueios incrementa em 1.
* [ ] `AC-E01.3`: **Endpoint de saúde loopback do daemon**
  * **Dado que:** O daemon Rust iniciado em `127.0.0.1:<porta_efemera>`.
  * **Quando:** Um cliente envia `GET /health`.
  * **Então:** Retorna HTTP `200` com JSON contendo `status: "healthy"`, `frames_total` e `disk_free_bytes`.

### Épico 02 — Domínios Go VSA: Busca FTS5 e Retenção (`app/`)

* [ ] `AC-E02.1`: **Busca FTS5 unificada em tela e áudio**
  * **Dado que:** Um `db.sqlite` WAL contendo 2 registros em `frames` e 1 transcrição em `audio_chunks`.
  * **Quando:** `busca.Service.Buscar` executa com `Query: "chave api"`, `Tipo: "all"`, `Limite: 10`.
  * **Então:** Retorna os registros correspondentes ordenados por `captured_at DESC` com `trecho` preenchido.
* [ ] `AC-E02.2`: **Rejeição de filtro inválido na busca**
  * **Dado que:** `Filtro{Tipo: "invalido", Limite: -5}`.
  * **Quando:** `busca.Service.Buscar` é invocado.
  * **Então:** Retorna erro sentinela `busca.ErrFiltroInvalido` sem consultar o banco.
* [ ] `AC-E02.3`: **Expurgo automático por retenção em dias**
  * **Dado que:** Banco WAL com 2 registros de 40 dias atrás (com arquivos em `media/`) e 1 registro de hoje, e política `RetencaoDias: 30`.
  * **Quando:** `retencao.Service.ExecutarLimpeza` roda.
  * **Então:** Remove os 2 registros antigos e seus arquivos em `media/`, preserva o registro de hoje e retorna `Removidos: 2`.
* [ ] `AC-E02.4`: **Trava de piso de disco de 20 GB livres**
  * **Dado que:** Provedor de disco reportando `15 GB` livres e piso mínimo configurado em `20 GB`.
  * **Quando:** `retencao.Service.VerificarEspaco` roda.
  * **Então:** Retorna `PausarCaptura: true` com motivo explícito de piso mínimo atingido.

### Épico 03 — Interface Web AAA, Controle do Daemon e Servidor MCP (`app/`)

* [ ] `AC-E03.1`: **Interface web acromática AAA e API REST loopback**
  * **Dado que:** Servidor HTTP `studio-pipe` iniciado em `127.0.0.1:<porta>`.
  * **Quando:** Requisições `GET /`, `GET /api/v1/search?q=teste`, `GET /api/v1/timeline` e `GET /api/v1/status` são enviadas.
  * **Então:** Retornam HTTP `200`, cabeçalhos de segurança CSP/anti-CSRF válidos e HTML sem emojis e conforme tokens `--kf-*` da spec v8.
* [ ] `AC-E03.2`: **Servidor MCP STDIO compatível com LegoLoop**
  * **Dado que:** Comando `studio-pipe mcp` recebendo requisições JSON-RPC `initialize`, `tools/list` e `tools/call` (`search_content`, `activity_summary`, `health_check`, `list_workflows`).
  * **Quando:** As mensagens são processadas via `mcp.Server`.
  * **Então:** Retorna catálogo de ferramentas válido e resultados reais do `db.sqlite` em JSON-RPC 2.0 sem falhas.

### Épico 04 — Quality Gates, Isolamento e Build Final

* [ ] `AC-NF.1`: **Quality Gate nativo Go e isolamento VSA**
  * **Dado que:** Código Go completo em `projetos/studio-apps/studio-pipe/app/`.
  * **Quando:** Executam `go test -count=1 ./...`, `go test -tags=gate ./...`, `go vet ./...` e `gofmt -l .`.
  * **Então:** Todos passam com exit code `0`, `gofmt -l .` vazio e `arch_test.go` confirma zero importações cruzadas entre domínios.
* [ ] `AC-NF.2`: **Compilação limpa e licença MIT verificada**
  * **Dado que:** Workspace `projetos/studio-apps/studio-pipe/`.
  * **Quando:** Compilam `CGO_ENABLED=0 go build -trimpath` e `cargo build --release`.
  * **Então:** Geram `studio-pipe.exe` e `studio-pipe-daemon.exe` com arquivo `LICENSE` MIT válido e zero arquivos modificados na raiz do `LegoLoop`.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Daemon Rust clean-room MIT com captura, privacidade e WAL | `AC-E01.1`, `AC-E01.2`, `AC-E01.3` |
| `R2` | Domínios Go VSA para busca FTS5 e retenção/piso de disco | `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4` |
| `R3` | Interface web AAA da spec v8 e servidor MCP STDIO próprio | `AC-E03.1`, `AC-E03.2` |
| `R4` | Quality Gates Go/Rust, `CGO_ENABLED=0` e licença MIT pura | `AC-NF.1`, `AC-NF.2` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação Mecânica (PowerShell)
* **Testes Rust:** `cargo test --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Build Rust:** `cargo build --release --manifest-path projetos/studio-apps/studio-pipe/daemon/Cargo.toml`
* **Testes e Gates Go:** `cd projetos/studio-apps/studio-pipe/app; go test -count=1 ./...; go test -tags=gate ./...; go vet ./...`
* **Build Go:** `cd projetos/studio-apps/studio-pipe/app; $env:CGO_ENABLED="0"; go build -trimpath -o ../bin/studio-pipe.exe ./cmd/studio-pipe`

### Critério de Done Global
- [ ] 100% dos critérios `AC-E01.*`, `AC-E02.*`, `AC-E03.*` e `AC-NF.*` verdes.
- [ ] `cargo test`, `go test -count=1 ./...`, `go test -tags=gate ./...` e `go vet ./...` com exit code `0`.
- [ ] Binários `studio-pipe-daemon.exe` e `studio-pipe.exe` compilados e testados juntos localmente.
- [ ] `studio-pipe-mcp` indexado no `legoloop mcp-registry refresh` em modo lazy.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas, fronteiras, schema SQLite WAL e critérios binários acima atendem à sua expectativa para a reconstrução clean-room MIT do `Studio Pipe`?*  
*Somente após a aprovação explícita do usuário, o status passa a `APPROVED` e geram-se o PLAN, a ROUTE e o DAG.*
