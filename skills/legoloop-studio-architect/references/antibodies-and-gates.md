# Catalogo de Anticorpos, Quality Gate Nativo em Go e Protocolo Operacional

Modulo `[QUALITY]` da Especificacao Mestre Studio Apps v8.0 Gold Master.

---

## 1. Memoria Imunologica (Catalogo Completo de Anticorpos)

| ID | Titulo | Regra de Bloqueio / Defesa |
| :--- | :--- | :--- |
| **AC-001** | UTF-8 sem BOM | Gravar arquivos em UTF-8 sem BOM; tolerar `utf-8-sig` na leitura. |
| **AC-002** | Hex fora do SSOT | Zero cor literal em CSS de componentes fora de `var(--kf-*)`. |
| **AC-003** | Traco SVG | `stroke-width <= 2.0px`, `fill="none"`, zero emojis. |
| **AC-MODAL-001** | Modais Nativos | Zero ocorrencias de `alert(`, `confirm(`, `prompt(` no frontend. |
| **AC-ICON-001** | Squircle Repouso | Em catalogos, `stroke="currentColor"` em repouso; cor apenas no `:hover`. |
| **AC-SLOP-001** | Borda Lateral Espessa | Proibida `border-left` colorida `>= 2px` (excecao: `0.8px` estrutural da gaveta). |
| **AC-UI-001/002/003** | Interface 100dvh | Densidade compacta, `100dvh` sem scroll global, olho em senha, validar 1280px e 390px. |
| **AC-VSA-001** | Isolamento VSA | Zero import cruzado direto entre `internal/<domA>` e `internal/<domB>`; zero pastas globais `controllers/`/`models/`. |
| **AC-ARCH-001** | Fitness Function | `arch_test.go` valida regras VSA e anti-IDOR automaticamente no `go test`. |
| **AC-GO-001** | Go Limpo | Zero variavel/import orfao; `go vet ./...` limpo. |
| **AC-GO-MODERN-001** | Go 1.24-1.26 | `os.Root` em `DATA_DIR`, `synctest` em testes concorrentes, `GOMEMLIMIT`, `time/tzdata`. |
| **AC-DB-001** | Persistencia Tiered | JSON atomico, SQLite WAL ou PostgreSQL `pgx/v5` sem ORM. Dinheiro em `int64` centavos. |
| **AC-MIGRATE-001** | Migracoes Seguras | `schemaVersion` + backup automatico no JSON; SQL embutido transacional (+ advisory lock Postgres). |
| **AC-TENANT-001** | Anti-IDOR por Tipo | Todo metodo de repositorio recebe `actor auth.Actor`; metodos globais exigem sufixo `AsAdmin`. |
| **AC-ERR-001** | Erros de Dominio | Erros sentinela em `internal/platform/errs` traduzidos em `httpkit.WriteError`; zero SQL cru na API. |
| **AC-API-001** | API Alta Escala | `UUIDv7`, paginacao cursor em Macro Apps, `version`/`ETag` otimista, `202` + SSE em jobs longos. |
| **AC-SEC-001** | Hardening HTTP | Headers seguranca + CSP, anti-CSRF (`Origin`/`Sec-Fetch-Site`), anti-SSRF (`DialContext`), magic bytes upload. |
| **AC-RESIL-001** | Resiliencia & Outbox | Proibido `http.DefaultClient`; timeouts, backoff+jitter com `idempotencyKey` e fila Outbox local. |
| **AC-LIFE-001** | Ciclo de Vida | Graceful shutdown `SIGINT/SIGTERM`, `context.Context` em todo I/O, zero goroutines orfas. |
| **AC-OBS-001** | Observabilidade LGPD | `log/slog` JSON com mascara automatica de PII + `/health` vs `/ready` + exclusao/exportacao do titular. |
| **AC-AUDIT-001** | Auditoria & Estados | Trilha append-only sem PII e maquina de estados explicita no `service.go` em Macro Apps. |
| **AC-PERF-001** | Performance Budget | Pre-alocacao, `strings.Builder`, streaming em exportacoes, `Benchmark*`, indices SQL validados. |
| **AC-HTTP-001** | Loop 301 FileServer | Nunca reescrever `/` para `/index.html` antes do `FileServer`; usar `fs.ReadFile`. |
| **AC-FE-001** | Modos Frontend | Modo A Zero-Build (`web/`) ou Modo B SPA Compilada (`frontend/` -> `web/dist/`). |
| **AC-EDGE-001** | Edge PWA Hardware | Feature detection + fallback manual, compressao WebP cliente e guarda `storage.estimate()`. |
| **AC-OFFLINE-001** | Offline IndexedDB | Fila IndexedDB com `idempotencyKey` UUIDv7 e reconciliacao ordenada na reconexao. |
| **AC-CACHE-001** | Cache PWA | Versionar `sw.js` e assets para evitar tela antiga apos update. |
| **AC-PRINT-001** | Contrato Print | `@media print` forcando claro alto contraste, `break-inside: avoid` e rodape MIT + paginacao. |
| **AC-A11Y-001** | Acessibilidade | Teclado integral, `:focus-visible`, `aria-live`, `prefers-reduced-motion`, `Intl.*`. |
| **AC-TAXONOMY-001** | Taxonomia Universal | `Studio <Palavra>`, `studio-<palavra>`, `studio-<palavra>.zip`, `studio_<palavra>_session`. |
| **AC-CAT-001** | Categoria Unica | Categoria composta por estritamente uma palavra. |
| **AC-AUTH-001** | Login Universal | `/api/auth/login` aceita `email`/`username`/`identifier` e `password`/`senha`. |
| **AC-MANIFEST-001** | Manifesto Estrito | Zero campos extras na raiz de `studio-app.json` (`DisallowUnknownFields`). |
| **AC-STACK-001** | Swarm & Traefik v3 | Labels em `deploy.labels`, `network_conexao`, `tls=true`, 1 `Host(...)` literal, `PORT=8080`. |
| **AC-SUPPLY-001** | Supply Chain | `govulncheck`, `-trimpath -ldflags="-s -w"`, `USER 65532:65532`, `time/tzdata`. |
| **AC-BACKUP-001** | Backup & Cambio | `VACUUM INTO` no SQLite WAL, importacao dry-run com rollback, `fxRateMicros` em multimoeda. |
| **AC-PHONE-001** | Telefone BR | Mascara `(00) 00000-0000` e `https://wa.me/55...` sem duplicar digito `9`. |
| **AC-DNS-001** | DNS Sincrono | CNAME Cloudflare sincrono antes de marcar `DeployedHost`. |
| **AC-ENV-001** | Env POSIX | Fusao `.env.example` + `.env` + `master.env` com escape POSIX. |
| **AC-GH-001** | Segredos Git | Bloquear arquivos sensiveis e garantir `.gitignore` blindado. |
| **AC-REA-001/002** | Refatoracao Legada | Leitura 100% + matriz rastreabilidade + Strangler Fig + Golden Diff + Fuzzing. |
| **AC-GATE-001** | Quality Gate Go | Validacao binaria executavel 100% em Go independente de SO/shell. |
| **AC-HARNESS-001** | Multi-Harness | `AGENTS.md` enxuto na raiz; usar `go doc` antes de APIs incomuns; justificar `go get`. |
| **AC-PROC-002/003** | Shell Seguro | Todo comando com `timeout` e `< /dev/null`; zero servidor background no shell; zero heredoc de interpretador. |

---

## 2. Quality Gate Nativo em Go (`AC-GATE-001`)

Para independizar a validacao de Windows/Linux/macOS, todo projeto expoe `go test -race ./...` (com `arch_test.go` e `gate_test.go`) cobrindo:

1. `go vet ./...` e `go test -race ./...` (retorna `0` ou `1`).
2. `arch_test.go`: verifica isolamento VSA, ausencia de pastas horizontais e assinatura `auth.Actor`.
3. `gate_test.go`:
   - Decodifica `studio-app.json` com `DisallowUnknownFields()` e valida se as rotas declaradas respondem no `ServeMux`.
   - Varre `web/` verificando ausencia de `alert(`, `confirm(`, `prompt(`, emojis e hex literal fora de `tokens.css`.
   - Valida `docker-stack.yml` confirmando labels Traefik apenas sob `deploy.labels`, `network_conexao`, `tls=true` e 1 unico `Host(...)` literal.
   - Verifica ausencia de arquivos proibidos (`.env`, `*.key`, `*.pem`, `*_data.json`).
   - Testa `GET /` retornando HTTP `200` (sem loop `301`).
4. `govulncheck ./...` quando disponivel no ambiente.

---

## 3. Protocolos Operacionais de Agente

### 3.1 Shell Seguro (`AC-PROC-002/003`)
- Sempre usar `timeout Ns <comando> < /dev/null`.
- Proibido subir servidores ou processos longos no shell (`Start-Process`, `nohup`, `start /B`, `&`).
- Proibido heredoc de interpretador (`python3 - <<EOF`). Edite arquivos apenas com ferramentas dedicadas.
- Um comando pequeno por tarefa.

### 3.2 Comunicacao com o Usuario (ASD-STE100 PT-BR)
- Frases curtas em voz ativa, com provas tecnicas entre parenteses (`arquivo:linha` ou comando e resultado).
- Antes de deploy ou acao destrutiva/irreversivel, pausar com: `[1] seguir | [2] personalizar | [0] cancelar`.
- Encerrar entregas com `Recomendacao:` e sugestoes concretas de melhoria.

### 3.3 Definition of Done (Checklist Final)
- [ ] Arquitetura VSA + `arch_test.go` + `AGENTS.md` (e `MAPA_MODULOS.md` em Macro Apps).
- [ ] `go vet ./...`, `go test -race ./...`, `gate_test.go` e `CGO_ENABLED=0 go build -trimpath` aprovados.
- [ ] Persistencia adequada ao Tier, `int64` centavos, RFC 3339, `UUIDv7`, `actor auth.Actor` e migracoes seguras.
- [ ] Hardening HTTP (headers, CSRF, anti-SSRF, `log/slog` PII, graceful shutdown).
- [ ] Design System 85/15 AAA, `100dvh`, zero emojis, zero modais nativos, `widget.js`, olho em senhas, validado em 1280px e 390px.
- [ ] SSO (`kfsso.go` + `AC-AUTH-001`), `studio-app.json` estrito, `/api/v1/ping` HMAC, categoria em 1 palavra.
- [ ] `studio-<palavra>.zip` sem segredos, `Dockerfile` non-root e `docker-stack.yml` Swarm na raiz.
- [ ] Cor marcada em `PALETA_CORES_SUITE.md` e bastao de handoff atualizado (quando aplicavel).
