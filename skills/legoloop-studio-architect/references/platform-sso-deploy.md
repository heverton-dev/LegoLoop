# Plataforma Studio Apps: Taxonomia, SSO, Manifesto, Swarm/Traefik e Supply Chain

Modulo `[CORE-OPS]` da Especificacao Mestre Studio Apps v8.0 Gold Master.

---

## 1. Taxonomia Canonica e Identificadores Imutaveis (`AC-TAXONOMY-001`)

- **Nome Visivel:** Rigorosamente `Studio <Palavra>` (ex.: `Studio Rota`, `Studio Direct`, `Studio Ponto`).
- **Slug Tecnico:** `studio-<palavra>` (ASCII minusculas sem acentos).
- **Pacote `.zip`:** `studio-<palavra>.zip` (sem sufixos `-v5` e sem pasta wrapper).
- **Cookie de Sessao:** `studio_<palavra>_session`.
- **Rodape obrigatorio:** `© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`.

**Identificadores tecnicos legados que NUNCA podem ser renomeados:**
- Tokens `--kf-*`, headers `X-KF-SSO-Secret`, `X-KF-Client-IP`, `X-KF-Service-*`, `X-KF-User-Email`.
- Variaveis `KF_LAUNCHER_URL`, `KF_SSO_SECRET`, `KF_DRAWER_APPS`, `KF_E2E`, `KF_APPS_SMOKE`, `KF_ZIPS_DIR`.
- Objeto `window.KF`, cookie `kf_launcher_session`.
- Instalador Windows: `%LOCALAPPDATA%\KraftenSuite\<slug>`, `Uninstall\Kraften_<slug>`, `<slug>-KraftenSetup.exe` (Menu Iniciar e Publisher exibem "Studio Apps").

---

## 2. Sessao, Conta Unica (SSO) e Login Universal (`AC-AUTH-001`)

- **Cookie:** `HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000`; `Secure` quando `X-Forwarded-Proto: https`; assinado com `HMAC-SHA256` (`sessionSecret` persistido em `DATA_DIR`). Nunca usar HTTP Basic em `/`.
- **Senhas locais:** Hash iterado seguro (Argon2id ou PBKDF2/SHA-256 iterado com salt de 16 bytes) e comparacao com `crypto/subtle.ConstantTimeCompare`.
- **Rotas obrigatorias:**
  - `POST /api/auth/login`: deve aceitar indiferentemente `email`, `username` ou `identifier` e `password` ou `senha`.
  - `POST /api/auth/register`: cria conta local (ou retorna `403` com `registerUrl` quando SSO ativo via `kfsso.go`); e-mail duplicado retorna `409`.
  - `POST /api/auth/logout`, `GET /api/auth/me`, `GET /api/auth/sso-config`, `GET /api/admin/users`.
- **Seed:** Superadmin semeado via `ADMIN_USER` e `ADMIN_PASS`.
- **Integracao Launcher:** Incluir `kfsso.go` e `kfsso_config.go` no app, com `KF_LAUNCHER_URL=` e `KF_SSO_SECRET=` vazios no `.env.example`. Para apps que exigem username simples sem ponto, aplicar `kfSafeUser` (`<email-limpo<=23>-<hash8>`).

---

## 3. Interoperabilidade, Manifesto `studio-app.json` e `svckit` (`AC-MANIFEST-001`)

- **Rede privada:** Comunicacao entre apps ocorre via `network_conexao` em JSON usando `<APP>_INTERNAL_URL` (servidor-a-servidor) e `<APP>_URL` (navegador). Um app nunca le o arquivo/banco de outro app.
- **Manifesto estrito (`studio-app.json` na raiz do `.zip`):** O validador do Launcher usa `DisallowUnknownFields()`. Chaves permitidas na raiz exclusivamente:
  `schema`, `slug`, `name`, `version`, `category`, `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`.
  Qualquer chave extra (como `description`, `color`, `icon`, `url`) causa rejeicao imediata no deploy.
- **Autenticacao servico-a-servico (`/api/v1/*` via `svckit`):**
  Validar headers `X-KF-Service-From`, `X-KF-Service-To`, `X-KF-Timestamp` (janela max `+/- 60s`), `X-KF-User-Email` e `X-KF-Service-Token` (`HMAC-SHA256(KF_SSO_SECRET, "svc:"+from+":"+to+":"+timestamp+":"+sha256(body))`).
- **Rota obrigatoria de contrato:** `GET /api/v1/ping` protegido por `svckit`.
- **Idempotencia:** Toda operacao de escrita exposta em `operations` exige `idempotent: true` e `idempotencyKey`.
- **Gateway do Launcher:** A partir do manifesto, o Launcher gera automaticamente OpenAPI (`/api/apps/{slug}/openapi.json`), ferramentas MCP (`/mcp`) e tipagens TypeScript para Code Mode (`/api/apps/{slug}/codemode.d.ts`).

---

## 4. Empacotamento `.zip`, Docker Swarm e Traefik v3 (`AC-STACK-001`)

### 4.1 Regras do Pacote `studio-<palavra>.zip`
- `Dockerfile` e `docker-stack.yml` obrigatoriamente na raiz direta do `.zip` (sem subpasta wrapper).
- Arquivos obrigatorios: codigo Go, `go.mod`, `studio-app.json`, `web/`, `Dockerfile`, `docker-stack.yml`, `.env.example`, `AGENTS.md`, `build.bat`, `build.sh`, `COMO_INSTALAR.md`.
- Arquivos proibidos: `.env`, `master.env`, `*.key`, `*.pem`, `*.pfx`, `*_data.json`, `_kf_harness.html`.
- `.env.example` declara: `HOST=127.0.0.1`, `PORT=8080`, `DATA_DIR=/data`, `APP_HOST=<subdominio>.vpsconexao.org`, `ADMIN_USER=`, `ADMIN_PASS=`, `KF_LAUNCHER_URL=`, `KF_SSO_SECRET=`.
- `Dockerfile` declara `ENV HOST=0.0.0.0 PORT=8080 DATA_DIR=/data` e o servidor Go usa `HOST` com padrao `127.0.0.1` (`net.JoinHostPort(host, port)`) para nunca disparar pop-up do Windows Firewall em execucoes locais.

### 4.2 Regras Inviolaveis do `docker-stack.yml`
1. Todas as labels `traefik.*` obrigatoriamente dentro de `services.<slug>.deploy.labels:` (Docker Swarm ignora labels no nivel do servico).
2. Exatamente uma ocorrencia literal de `traefik.http.routers.<slug>.rule=Host(\`<subdominio>.vpsconexao.org\`)` (sem `${...}`).
3. `traefik.docker.network=network_conexao`, servico anexado a `networks: [network_conexao]` e `networks.network_conexao.external: true`.
4. Nome do servico igual a `<slug>`, imagem literal `image: <slug>:latest`, `PORT=8080` igual a `loadbalancer.server.port=8080` e `EXPOSE 8080`.
5. `entrypoints=websecure`, `tls=true`, `tls.certresolver=letsencryptresolver`, `placement.constraints: ["node.role == manager"]` e `restart_policy.condition: on-failure`.

---

## 5. Supply Chain, Build Reprodutivel e Backups (`AC-SUPPLY-001` e `AC-BACKUP-001`)

- **Compilacao limpa:** `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=<ver>" -o /app/server ./cmd/server`.
- **Container Non-Root:** Estagio final do `Dockerfile` cria/usa usuario nao-privilegiado (`USER 65532:65532`) com permissao de escrita restrita a `/data` e `ENV GOMEMLIMIT=48MiB` (ou `256MiB` para Macro Apps).
- **Vulnerabilidades:** Executar `govulncheck ./...` no pipeline de validacao antes do empacotamento.
- **Backup seguro de SQLite WAL:** Nunca copiar arquivo `.db` diretamente com o servidor ativo; gerar snapshot consistente via `VACUUM INTO`.
- **Importacao com Dry-Run:** Importacao `.json` na gaveta valida `schemaVersion`, integridade referencial e tamanho maximo em memoria, cria backup automatico de rollback e so entao realiza a troca atomica.
- **Snapshot Cambial (apps multimoeda):** Persistir `currency`, `fxRateMicros` (inteiro) e `baseAmountCents` (`int64`) na transacao para impedir alteracao retroativa em relatorios historicos.
- **Desktop & GitHub:** `build.bat` (`-ldflags="-H windowsgui -s -w -trimpath"`) e `build.sh` para binarios locais; repositorio agregador privado `studio-apps` com `.gitignore` blindado e bloqueio de segredos (`AC-GH-001`).
