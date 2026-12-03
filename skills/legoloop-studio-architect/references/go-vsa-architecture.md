# Arquitetura Go: Monolito Modular + VSA, Persistencia e Engenharia de Producao

Modulo `[CORE-GO]` da Especificacao Mestre Studio Apps v8.0 Gold Master.

---

## 1. Topologia de Diretorios Canonica (Monolito Modular + VSA)

Todo projeto Go organiza o codigo por dominios de negocio (fatias verticais), aproveitando o encapsulamento nativo de `internal/` e a proibicao de ciclos de importacao do compilador.

```text
studio-<palavra>/
├── AGENTS.md                       # Adaptador enxuto multi-harness (<= 60 linhas)
├── MAPA_MODULOS.md                 # Obrigatorio em Macro Apps: fatias, contratos e rotas
├── arch_test.go                    # Fitness Function VSA executavel (AC-ARCH-001)
├── cmd/
│   └── server/
│       └── main.go                 # Entrypoint: config, DB/migrations, bus, DI, HTTP + Graceful Shutdown
├── internal/
│   ├── platform/                   # Infraestrutura transversal (ZERO regra de negocio)
│   │   ├── config/                 # Configuracao tipada via env
│   │   ├── database/               # JSONStore, SQLite WAL ou pgxpool + runner de migracoes
│   │   ├── errs/                   # Taxonomia de erros sentinela de dominio (AC-ERR-001)
│   │   ├── eventbus/               # Barramento interno assincrono (Go channels + ctx)
│   │   ├── httpkit/                # Middlewares: Recover, RequestID, slog PII, CSRF, Security Headers, JSON
│   │   ├── httpclient/             # Cliente HTTP seguro anti-SSRF, timeouts, retry/backoff (AC-RESIL-001)
│   │   ├── auth/                   # Actor, kfsso.go, sessao HMAC-SHA256, RBAC, ownerId/tenantId
│   │   ├── audit/                  # Trilha de auditoria append-only sem PII (AC-AUDIT-001)
│   │   ├── jobs/                   # Fila assincrona (202 Accepted) + progresso via SSE (AC-API-001)
│   │   └── svckit/                 # Validacao HMAC-SHA256 inter-servicos (/api/v1/*)
│   │
│   ├── <dominio_a>/                # FATIA VERTICAL 1 (ex.: pedidos)
│   │   ├── handler.go              # Rotas HTTP, parse/validacao de DTOs
│   │   ├── service.go              # Regras de negocio puras, maquina de estados, interfaces externas
│   │   ├── repository.go           # Persistencia exclusiva do dominio (recebe actor auth.Actor)
│   │   ├── model.go                # Entidades, DTOs e tipos do dominio
│   │   └── service_test.go         # Testes unitarios com mocks em memoria (synctest)
│   │
│   └── <dominio_b>/                # FATIA VERTICAL 2 (ex.: faturamento)
│       └── ...
├── migrations/                     # SQL versionado (embutido via //go:embed em Tier 2/3)
├── web/                            # Frontend embutido via //go:embed web
├── frontend/                       # Opcional (Modo B SPA compilada no Dockerfile multi-stage)
├── studio-app.json                 # Manifesto estrito (AC-MANIFEST-001)
├── Dockerfile                      # Multi-stage estatico + USER 65532:65532
├── docker-stack.yml                # Swarm + Traefik v3 (AC-STACK-001)
├── .env.example
├── build.bat / build.sh
└── COMO_INSTALAR.md
```

---

## 2. Regras de Isolamento VSA (`AC-VSA-001` e `AC-ARCH-001`)

- **Isolamento estrito:** `internal/<dominioA>` nunca importa `internal/<dominioB>` diretamente.
- **Inversao de dependencia:** Para chamadas sincronas entre fatias, o consumidor define uma interface pequena em seu proprio pacote (ex.: `type Cobrador interface { Cobrar(ctx context.Context, actor auth.Actor, pedidoID string, centavos int64) error }`) e recebe a implementacao injetada no `cmd/server/main.go`.
- **Eventos internos (`platform/eventbus`):** Efeitos colaterais desacoplados (notificacoes, auditoria, metricas) usam publicacao de eventos em memoria com `context.Context`.
- **Proibicao de pastas horizontais globais:** Nunca crie `internal/controllers`, `internal/models` ou `internal/services`.
- **Fitness Function (`arch_test.go`):** Todo projeto inclui `arch_test.go` usando `go/parser` que falha `go test` caso exista import cruzado entre dominios, import de dominio por `internal/platform`, pasta horizontal proibida ou metodo de repositorio sem `auth.Actor`.

---

## 3. Go Moderno (1.24-1.26) e Tuning de Container (`AC-GO-MODERN-001`)

- **`os.Root` obrigatorio:** Toda leitura/escrita em `DATA_DIR` e extracao de arquivos usa `os.OpenRoot(dataDir)` para prevenir Path Traversal e ZipSlip no nivel do kernel/stdlib.
- **Testes concorrentes deterministicos:** Proibido `time.Sleep` em testes de timeouts, expiracao de sessao/cache ou workers; utilize `testing/synctest` ou relogio injetavel (`clock func() time.Time`).
- **Stdlib moderna:** Prefira `slices`, `maps`, `cmp`, `errors.Join`, `iter.Seq` e `log/slog` em vez de dependencias externas.
- **Fuso horario embutido:** Inclua `import _ "time/tzdata"` no `main.go` para garantir `America/Sao_Paulo` em containers `scratch` e Windows.
- **Tuning de memoria em container:** Configure `ENV GOMEMLIMIT=48MiB` (Micro Apps) ou `ENV GOMEMLIMIT=256MiB` (Macro Apps) no `Dockerfile` para evitar `OOMKill` no Docker Swarm.

---

## 4. Camada HTTP, Erros de Dominio e Anti-IDOR

### 4.1 Roteamento e Limites (`net/http` stdlib)
- Use exclusivamente `http.NewServeMux()` com padroes `METHOD /rota/{param}` e `r.PathValue("param")`. Proibidos Gin, Fiber e Echo.
- Configure `http.Server` com: `ReadHeaderTimeout: 5s`, `ReadTimeout: 15s`, `WriteTimeout: 30s`, `IdleTimeout: 60s`.
- Limite leitura de corpo com `http.MaxBytesReader(w, r.Body, 2<<20)` (ou teto especifico de upload).
- `GET /health` (liveness: processo de pe) separado de `GET /ready` (readiness: banco acessivel e migracoes concluidas).
- Proibido loop 301 do `http.FileServer` (`AC-HTTP-001`): sirva `index.html` via `fs.ReadFile` para fallback SPA.
- **Bind local seguro no Windows:** Leia `HOST` com padrao `127.0.0.1` e configure `Addr: net.JoinHostPort(host, port)` (nunca `":"+port` fixo) para evitar bloqueio/pop-up do Firewall do Windows; defina `ENV HOST=0.0.0.0` no `Dockerfile` para producao em container.

### 4.2 Taxonomia de Erros (`AC-ERR-001`)
Pacote `internal/platform/errs` define erros sentinela canonicos:
- `ErrValidation` (422)
- `ErrUnauthorized` (401)
- `ErrForbidden` (403)
- `ErrNotFound` (404)
- `ErrConflict` (409)
- `ErrPreconditionFailed` (412)
- `ErrRateLimited` (429)

Regras:
- Encapsule erros com `fmt.Errorf("modulo.operacao: %w", errs.ErrNotFound)`.
- Apenas `httpkit.WriteError` traduz via `errors.Is`/`errors.As` para JSON padronizado `{ "error": { "code": "...", "message": "...", "details": [] } }`.
- Nunca vaze mensagens brutas de SQL (`pgx.ErrNoRows`, `UNIQUE constraint failed`) na resposta HTTP; registre a causa tecnica apenas no `slog`.

### 4.3 Prevencao de IDOR por Assinatura (`AC-TENANT-001`)
- Todo metodo de repositorio de entidade de usuario recebe `actor auth.Actor` (`UserID`, `TenantID`, `Role`) como segundo parametro apos `ctx`:
  `GetByID(ctx context.Context, actor auth.Actor, id string) (Item, error)`
- Proibido expor metodos "cegos" como `GetByID(ctx, id)` para dados privados.
- Consultas globais de superadmin existem apenas em metodos nomeados explicitamente com sufixo `AsAdmin` (ex.: `ListAllAsAdmin`).

---

## 5. Matriz de Persistencia e Migracoes (`AC-DB-001` e `AC-MIGRATE-001`)

| Tier / Porte | Motor | Regras Obrigatorias |
| :--- | :--- | :--- |
| **Tier 1 (Micro App)** | JSON Atomico (`DATA_DIR/<slug>_data.json`) | `sync.RWMutex`, `os.Root`, escrita em arquivo temporario + `Sync()` + `Rename()`. Raiz contem `schemaVersion`. No boot, se versao em disco < binario, salva backup `.vN.bak.json` e aplica migracoes puras. |
| **Tier 2 (Medio / Desktop)** | SQLite Puro (`modernc.org/sqlite`, `CGO_ENABLED=0`) | `PRAGMA journal_mode=WAL;`, `PRAGMA busy_timeout=5000;`, `PRAGMA foreign_keys=ON;`, `SetMaxOpenConns(1)` para escritas serializadas. Migracoes via `//go:embed migrations/*.sql` em transacao. |
| **Tier 3 (Macro / Enterprise)** | PostgreSQL (`jackc/pgx/v5/pgxpool`) | SQL puro tipado (com ou sem `sqlc`), placeholders `$1, $2`, transacoes explicitas, zero ORM pesado. Migracoes com `pg_advisory_lock` no startup para evitar corrida entre replicas. |

### Contratos de Dados de Alta Escala (`AC-API-001`)
- **Dinheiro:** Sempre `int64` em centavos (nunca `float32`/`float64`).
- **Datas:** Sempre UTC em RFC 3339 (`time.RFC3339`).
- **Chaves Primarias:** `UUIDv7` (ordenavel por timestamp) para evitar fragmentacao B-Tree.
- **Paginacao:** Por cursor opaco (`?limit=30&cursor=<base64>`) em listagens de Macro Apps, evitando `OFFSET`.
- **Concorrencia Otimista:** Entidades editaveis mantem `version int64` (ou header `If-Match`), retornando `409`/`412` em edicoes concorrentes obsoletas.
- **Jobs Assincronos:** Operacoes longas (importacoes em lote, relatorios pesados) respondem `202 Accepted` com `jobId` e reportam progresso em `GET /api/jobs/{id}` ou SSE (`text/event-stream`).

---

## 6. Hardening HTTP, Resiliencia e Outbox (`AC-SEC-001` e `AC-RESIL-001`)

- **Headers Obrigatorios:** `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `Permissions-Policy` e `Content-Security-Policy` liberando explicitamente a origem do `widget.js` do Launcher.
- **Anti-CSRF:** Validar `Origin` e `Sec-Fetch-Site` em toda mutacao autenticada por cookie (`POST`, `PUT`, `PATCH`, `DELETE`).
- **Anti-SSRF:** Proibido `http.DefaultClient`. Todo cliente HTTP externo usa construtor em `internal/platform/httpclient` com `Timeout`, `Dialer.Timeout`, `TLSHandshakeTimeout` e `DialContext` bloqueando ranges privados/loopback/metadata (`127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.169.254`, `::1`), liberando apenas hosts de `<APP>_INTERNAL_URL`.
- **Uploads Seguros:** Validar magic bytes via `http.DetectContentType`, aplicar `MaxBytesReader` e nunca servir uploads de usuarios no mesmo dominio como `text/html` ou `image/svg+xml` sem sanitizacao.
- **Retry + Outbox:** Retentativas com backoff exponencial + jitter apenas para `429/502/503/504` e somente quando houver `idempotencyKey`. Integracoes inter-apps criticas gravam na fila/tabela Outbox local e drenam via worker controlado por `ctx`.

---

## 7. Ciclo de Vida, Observabilidade, Auditoria e Performance

- **Graceful Shutdown (`AC-LIFE-001`):** `signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)`, `srv.Shutdown(shutdownCtx)` com timeout de 10s, `sync.WaitGroup` para drenar workers e fechamento limpo de banco. Zero goroutines orfas.
- **Observabilidade e LGPD (`AC-OBS-001`):** `log/slog` JSON com `request_id`, `app`, `module`, `user_id`, `duration_ms` e middleware `ReplaceAttr` que mascara automaticamente chaves sensiveis (`password`, `token`, `secret`, `cpf`, `authorization`). Prover rotina de exportacao e exclusao completa de dados do titular.
- **Auditoria Imutavel & Maquina de Estados (`AC-AUDIT-001`):** Em Macro Apps/financeiros, manter trilha `audit_events` append-only (`actor_id`, `action`, `resource_type`, `resource_id`, `request_id`, `timestamp_utc`, sem PII crua) e validar transicoes explicitas de estado no `service.go` (ex.: `draft -> submitted -> approved -> settled`).
- **Performance & Profiling (`AC-PERF-001`):** Pre-alocar slices (`make([]T, 0, n)`), usar `strings.Builder` em loops, fazer streaming (`json.NewEncoder` / CSV writer) em exportacoes grandes, criar `Benchmark*` com `b.ReportAllocs()` nos hot paths, habilitar `net/http/pprof` apenas sob `ENABLE_PPROF=1` em `127.0.0.1` e garantir indices SQL para todo `WHERE`/`ORDER BY` (validado com `EXPLAIN QUERY PLAN`).
