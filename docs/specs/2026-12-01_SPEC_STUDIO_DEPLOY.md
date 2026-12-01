---
id: SPEC-STUDIO-DEPLOY-01
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTENT-STUDIO-DEPLOY]
covers: [Q1, Q2, Q3, Q4]
---

# 📋 SPEC: Processo Canonizado legoloop-studio-deploy

> **Status:** Aprovado pelo Usuário  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity (Google DeepMind)  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_STUDIO_DEPLOY.md](../intents/2026-12-01_INTENT_STUDIO_DEPLOY.md)  
> **Alvo Primário:** `internal/studiodeploy`, `internal/kraften`, `internal/cli`, `skills/legoloop-studio-deploy`, `processos/legoloop-studio-deploy`  
> **Consome:** INTENT aprovada · **Produz:** PLAN, ROUTE e DAG  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas
1. Go conforme `go.mod` do repositório usando apenas stdlib e pacotes internos já existentes (`internal/kraften`, `internal/jail`), sem novas dependências externas.
2. O arquivo `.env` local armazena perfis (`PESSOAL`, `EMPRESARIAL` ou customizado); o Processo lê apenas na máquina local e nunca transmite, aceita ou imprime valores secretos no chat, stdout ou recibos JSON.
3. Todo pacote `.zip` válido contém `Dockerfile` e `docker-stack.yml` (ou YAML equivalente de stack Swarm), sendo agnóstico à linguagem da aplicação.
4. O Launcher `studio-launcher-go` autentica via `POST /api/auth/login` (cookie de sessão) e recebe pacotes em `POST /api/admin/apps/install-zip` (campo `"package"`) ou `POST /api/admin/apps/{id}/update-zip`.
5. O deploy direto no Swarm e o provisionamento de um novo Launcher operam via `ssh`/`scp` nativo do sistema usando o host/usuário/chave definidos no perfil `.env`.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* Desenvolver via TDD estrito (teste unitário falhando antes do código de produção), mantendo cobertura >= 95% em `internal/studiodeploy`.
* Manter funções com no máximo 35 linhas (`go run ./tools/funclen internal`), zero stubs e zero `TODO`.
* Mascarar ou omitir qualquer segredo (`TOKEN`, `PASS`, `PASSWORD`, `SECRET`, `KEY`, `PRIVATE KEY`) em resumos, logs e JSON (`DEFINIDO` / `AUSENTE`).
* Reaproveitar `internal/kraften` (preflight anti-zip-slip, Cloudflare, gates) sem quebrar seus testes existentes.
* Recompilar `bin/legoloop.exe` após qualquer alteração em Go (`go build -o bin/legoloop.exe ./cmd/legoloop`).

### Perguntar Antes
* Adicionar qualquer dependência externa no `go.mod`.
* Executar alterações reais na VPS, Cloudflare ou GitHub quando `--dry-run` não estiver ativo (Stop-Gate antes de publicar).

### Nunca Fazer
* Pedir, aceitar ou imprimir chaves de API, senhas, tokens ou chaves privadas no chat ou em stdout.
* Editar o `.env` com segredos fornecidos via chat; somente o usuário edita o `.env` seguindo o guia passo a passo e o Processo revalida.
* Hardcodar domínios específicos (`vpsconexao.org`) como regra obrigatória.
* Quebrar `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .` ou `git diff --exit-code -- go.mod go.sum`.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

### Diagrama de Fronteiras (Mermaid)
```mermaid
flowchart TD
    subgraph Entrada ["Env e Pacotes"]
        E1["Arquivo .env local"] --> P1["Leitor Seguro e Guias"]
        E2["Pacote ZIP em para-deploy"] --> P2["Preflight Agnóstico"]
    end

    subgraph Nucleo ["Motor studiodeploy"]
        P1 --> O1["Orquestrador"]
        P2 --> O1
        O1 --> GH["GitHub Satelite"]
        O1 --> D1["Modo Launcher Cookie"]
        O1 --> D2["Modo Swarm Direto SSH"]
        D2 --> L1["Provisionar Launcher Novo"]
    end

    subgraph Saida ["Gates e Esteira"]
        D1 --> G1["Gates Binarios CF TLS HTTP"]
        D2 --> G1
        L1 --> G1
        G1 --> M1["Mover para em-producao"]
        G1 --> R1["DEPLOY_RECEIPT.json"]
    end
```

### Costuras de Teste
* **Costura Primária:** `internal/studiodeploy.Executar(ctx, cfg, deps)` — coordena leitura segura do `.env`, pré-voo agnóstico do `.zip`, provisionamento opcional de Launcher, GitHub satélite, deploy (Launcher ou Swarm), gates e movimentação de pasta.
* **Costuras Secundárias:**
  * `CarregarPerfilEnv(caminho, perfil)` e `ResumoSeguro()` — garante zero vazamento de segredos.
  * `GerarGuiaEdicao(provedor, caminhoEnv)` — gera passo a passo para `cloudflare`, `github`, `vps`, `launcher` e `tudo`.
  * `ClienteLauncherCookie` (HTTP injetável), `ClienteGitHubSatelite` (HTTP injetável) e `ExecutorSSH` (função injetável).

---

## 4. Contratos de Dados & Schemas Formais

```go
package studiodeploy

import "errors"

var (
	ErrConfigIncompleta   = errors.New("studiodeploy: configuracao incompleta no .env")
	ErrPacoteInvalido     = errors.New("studiodeploy: pacote zip invalido ou sem Dockerfile e stack YAML")
	ErrAutenticacaoFalhou = errors.New("studiodeploy: falha ao autenticar no Launcher")
	ErrDeployFalhou       = errors.New("studiodeploy: falha na publicacao ou nos gates")
)

type ModoDeploy string

const (
	ModoLauncher ModoDeploy = "launcher"
	ModoSwarm    ModoDeploy = "swarm"
)

type ProvedorGuia string

const (
	GuiaCloudflare ProvedorGuia = "cloudflare"
	GuiaGitHub     ProvedorGuia = "github"
	GuiaVPS        ProvedorGuia = "vps"
	GuiaLauncher   ProvedorGuia = "launcher"
	GuiaTudo       ProvedorGuia = "tudo"
)

type PerfilEnv struct {
	Nome             string `json:"perfil"`
	DominioBase      string `json:"dominio_base"`
	LauncherURL      string `json:"launcher_url"`
	LauncherUser     string `json:"launcher_user"`
	LauncherPass     string `json:"-"`
	CFToken          string `json:"-"`
	CFZoneID         string `json:"cf_zone_id"`
	CFMasterRecord   string `json:"cf_master_record"`
	GitHubUser       string `json:"github_user"`
	GitHubToken      string `json:"-"`
	VPSHost          string `json:"vps_host"`
	VPSPort          string `json:"vps_port"`
	VPSUser          string `json:"vps_user"`
	VPSSSHKeyPath    string `json:"vps_ssh_key_path"`
	SSOSecret        string `json:"-"`
	TraefikNetwork   string `json:"traefik_network"`
	CertResolver     string `json:"cert_resolver"`
	TemLauncherPass  bool   `json:"tem_launcher_pass"`
	TemCFToken       bool   `json:"tem_cf_token"`
	TemGitHubToken   bool   `json:"tem_github_token"`
	TemSSOSecret     bool   `json:"tem_sso_secret"`
}

type ReciboDeploy struct {
	AppSlug       string     `json:"app_slug"`
	Modo          ModoDeploy `json:"modo"`
	Perfil        string     `json:"perfil"`
	URLPublica    string     `json:"url_publica"`
	RepoSatelite  string     `json:"repo_satelite,omitempty"`
	OrigemZip     string     `json:"origem_zip"`
	DestinoZip    string     `json:"destino_zip,omitempty"`
	LauncherNovo  bool       `json:"launcher_novo,omitempty"`
	HTTPCode      int        `json:"http_code"`
	Status        string     `json:"status"` // "sucesso" | "dry-run" | "erro"
	Timestamp     string     `json:"timestamp"`
}
```

---

## 5. Critérios Binários de Aceite por Épico

### Épico 01: Leitura Segura de `.env` e Guias Passo a Passo
* [ ] `AC-E01.1`: **Extração de perfis (`PESSOAL` / `EMPRESARIAL`) sem vazamento de segredos**
  * **Dado que:** Um arquivo `.env` com chaves `PESSOAL` e `EMPRESARIAL` contendo tokens, senhas e chaves SSH.
  * **Quando:** `CarregarPerfilEnv` e `json.Marshal(perfil)` são executados.
  * **Então:** Retorna os campos públicos (`DominioBase`, `CFMasterRecord`, `VPSHost`, `GitHubUser`) e sinalizadores booleanos (`TemCFToken`, `TemGitHubToken`), garantindo que nenhum token, senha ou chave apareça no JSON ou no resumo em texto.
* [ ] `AC-E01.2`: **Guias passo a passo por provedor (`cloudflare`, `github`, `vps`, `launcher`, `tudo`)**
  * **Dado que:** O operador informa `--guia <provedor>`.
  * **Quando:** `GerarGuiaEdicao` é chamado.
  * **Então:** Produz instruções claras com o caminho exato do `.env`, onde gerar a chave no painel oficial, os nomes exatos das variáveis a editar e o aviso para não colar segredos no chat.

### Épico 02: Preflight Agnóstico e Cliente Launcher por Cookie
* [ ] `AC-E02.1`: **Validação agnóstica de `.zip` (`Dockerfile` + stack YAML)**
  * **Dado que:** Um `.zip` de aplicação em qualquer linguagem (ex.: Node, Python, Go) com `Dockerfile` e `docker-stack.yml` (ou YAML de stack) sem path traversal.
  * **Quando:** `InspecionarEValidarZip` é executado.
  * **Então:** Extrai metadados (`Slug`, `Nome`, `DockerfilePath`, `StackPath`) sem exigir código Go; rejeita `.zip` com Zip Slip ou sem `Dockerfile`/YAML com `ErrPacoteInvalido`.
* [ ] `AC-E02.2`: **Login por cookie e upload no campo `"package"`**
  * **Dado que:** `studio-launcher-go` respondendo `POST /api/auth/login` com `Set-Cookie` e `POST /api/admin/apps/install-zip` (ou `/update-zip`).
  * **Quando:** `ClienteLauncherCookie.Publicar` é executado.
  * **Então:** Autentica via JSON `{email,password}`, reutiliza o cookie de sessão, envia multipart com arquivo no campo `"package"` e `url` explícita (`https://<slug>.<dominio_base>`), acompanhando o job até concluir.

### Épico 03: Provisionamento de Launcher Novo, Swarm Direto e GitHub Satélite
* [ ] `AC-E03.1`: **Criação de Launcher ausente e deploy direto Swarm via SSH**
  * **Dado que:** Um novo estúdio sem Launcher publicado (ex.: `laucher-marketing.hevertonperes.org`) ou serviço standalone fora do Launcher.
  * **Quando:** `ProvisionarLauncher` ou `PublicarSwarmDireto` é chamado.
  * **Então:** Garante CNAME na Cloudflare, gera YAML de stack conforme padrão `multi-launchers-stack.yml` (sem segredos hardcoded) e executa `docker build` / `docker stack deploy` via `ExecutorSSH` injetável.
* [ ] `AC-E03.2`: **Sincronização do repositório satélite GitHub por estúdio**
  * **Dado que:** Conta GitHub configurada no perfil `.env` e nome do repositório satélite (ex.: `studio-apps-analistas`).
  * **Quando:** `SincronizarRepoSatelite` é chamado com os arquivos extraídos do `.zip`.
  * **Então:** Verifica/cria repositório privado via API GitHub (`POST /user/repos` se 404), envia os arquivos para `apps/<slug>/` e atualiza `apps/index.json` e `README.md`.

### Épico 04: Esteira de Pastas, CLI `studio-deploy`, Alias e Canonização 5 de 5
* [ ] `AC-E04.1`: **Movimentação `para-deploy` -> `em-producao` e recibo**
  * **Dado que:** Deploy executado com gates binários verdes (`CF`, `TLS`, `HTTP 200`) e origem em `pacotes\para-deploy`.
  * **Quando:** `Executar` conclui o ciclo.
  * **Então:** Move o `.zip` para `pacotes\em-producao` e grava `DEPLOY_RECEIPT.json` sem segredos.
* [ ] `AC-E04.2`: **Subcomando `studio-deploy`, alias `kraften-deploy`, cobertura >= 95% e portões verdes**
  * **Dado que:** CLI atualizada com `studio-deploy` (principal) e `kraften-deploy` (alias depreciado).
  * **Quando:** Rodam `go test -count=1 -cover ./internal/studiodeploy/...`, `go test -count=1 ./...`, `go vet ./...`, `funclen`, `taxlinter` e `gofmt -l .`.
  * **Então:** Cobertura >= 95% em `internal/studiodeploy`, zero violações, `processos/legoloop-studio-deploy/` 5 de 5 e `skills/legoloop-studio-deploy/SKILL.md` criados.

---

## 6. Comandos Operacionais & Critério de Conclusão Global
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop` e `go install ./cmd/legoloop`
* **Testes:** `go test -count=1 -cover ./internal/studiodeploy/...` (>= 95%) e `go test -count=1 ./internal/kraften/... ./internal/cli/...`
* **Estática e Governança:** `go vet ./...`, `gofmt -l .`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal/studiodeploy internal/cli/studio_deploy.go skills/legoloop-studio-deploy processos/legoloop-studio-deploy`
* **Dependências:** `git diff --exit-code -- go.mod go.sum`

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A especificação técnica (`2026-12-01_SPEC_STUDIO_DEPLOY.md`) atende à sua expectativa para gerarmos o PLAN, ROUTE e DAG e executarmos os Tickets via TDD?*
