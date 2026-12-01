---
id: INTENT-STUDIO-DEPLOY
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTERVIEW-STUDIO-DEPLOY]
covers: [Q1, Q2, Q3, Q4]
---

# 🎯 INTENT: Processo Canonizado legoloop-studio-deploy

> **Status:** APPROVED  
> **Data:** 2026-12-01  
> **Autor:** Antigravity (Google DeepMind)  
> **Iniciativa:** Evolução Universal do Deploy (`legoloop-studio-deploy`, sucessor de `legoloop-kraften-deploy`)  
> **Alvo:** `internal/studiodeploy`, `internal/kraften`, `internal/cli`, `skills/legoloop-studio-deploy`, `processos/legoloop-studio-deploy`  
> **Sessão:** f7a2daf8-b229-450e-bb8f-58d8a0e2c749  
> **Confiança da Entrevista:** 98%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** O Processo legado `legoloop-kraften-deploy` possui contrato defasado em relação ao `studio-launcher-go` real: usa `BasicAuth` em vez de cookie via `POST /api/auth/login`, envia campo `"file"` em vez de `"package"`, referencia o domínio empresarial legado (`vpsconexao.org`), não lê perfis do `.env`, não provisiona novos Launchers nem cria/atualiza o repositório satélite no GitHub por estúdio, e não move os pacotes publicados de `pacotes\para-deploy` para `pacotes\em-producao`.
* **Quem Sofre:** O operador da Suíte Studio e qualquer projeto containerizado (`Dockerfile` + `docker-stack.yml`), diariamente, ao publicar lotes de aplicações na VPS Pessoal (`hevertonperes.org`) ou provisionar novos nichos (ex.: Marketing, Estudantes, Negócios).
* **O Porquê:** Unificar o deploy determinístico para **qualquer linguagem** (via `Dockerfile` + `docker-stack.yml`), com conferência segura de `.env`, criação automática de Launcher ausente, sincronização com repositório satélite no GitHub e movimentação automática de `para-deploy` para `em-producao`.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** `kraften-deploy` falha contra `studio-launcher-go`, depende de flags manuais repetitivas e ignora GitHub satélite, provisionamento de Launcher novo e esteira de pastas (`para-deploy` / `em-producao`).
  * **Amanhã:** `legoloop studio-deploy` (mantendo `kraften-deploy` apenas como alias depreciado) valida localmente o `.env` sem jamais expor ou pedir segredos no chat, guia o operador passo a passo caso queira editar Cloudflare/GitHub/VPS/Launcher diretamente no `.env`, provisiona Launcher ausente quando necessário, garante o repositório satélite no GitHub (`apps/<slug>/`), executa deploy via Launcher (cookie + `install-zip`/`update-zip`) ou Swarm direto via SSH, valida os gates binários (`CF`, `TLS`, `HTTP 200`), grava `DEPLOY_RECEIPT.json` e move o `.zip` de `para-deploy` para `em-producao`.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: **Leitura segura e conferência interativa do `.env` (Zero Segredos no Chat):** ler perfis configurados no `.env` (`PESSOAL` padrão `hevertonperes.org`, `EMPRESARIAL` legado ou novo perfil), exibir apenas metadados públicos e status `DEFINIDO`/`AUSENTE` (nunca tokens, senhas ou chaves SSH), e, quando o operador escolher editar `cloudflare`, `github`, `vps`, `launcher` ou `tudo`, imprimir o **guia passo a passo completo** (onde obter cada credencial nos painéis oficiais, qual chave exata editar no `.env` e aguardar a confirmação de salvamento manual pelo usuário antes de revalidar).
* [ ] Objetivo 2: **Deploy agnóstico de linguagem (`Dockerfile` + `docker-stack.yml`) em dois modos:**
  * **Modo Launcher:** autenticar via `POST /api/auth/login` (cookie de sessão), enviar `.zip` com campo `"package"` e URL explícita (`https://<slug>.<dominio_base>`) para `/api/admin/apps/install-zip` ou `/update-zip`, sem herdar regex legada `.vpsconexao.org`.
  * **Modo Swarm Direto / Provisionamento de Launcher:** quando o nicho ainda não tiver Launcher no ar (ex.: Marketing), ou para serviços standalone fora do Launcher, criar o CNAME na Cloudflare, subir o serviço na VPS via SSH/Swarm (usando `studio-launcher:latest` e padrão `multi-launchers-stack.yml` no caso de Launcher novo) e validar saúde.
* [ ] Objetivo 3: **Repositório satélite no GitHub por projeto/estúdio:** garantir a criação ou acesso do repositório privado satélite na conta GitHub selecionada no `.env` (ex.: `studio-apps-analistas`, `studio-apps-marketing`) e publicar/atualizar o código de cada aplicação em `apps/<slug>/` com `apps/index.json` e `README.md`.
* [ ] Objetivo 4: **Esteira de pastas e alias depreciado:** validar pacote em `pacotes\para-deploy` (ou caminho `--zip`), executar gates binários (`CF_OLD=0`, `CF_NEW=1`, `TLS=0`, `HTTP=200`), gravar `DEPLOY_RECEIPT.json`, mover automaticamente o `.zip` publicado para `pacotes\em-producao`, registrar `studio-deploy` como comando principal na CLI (mantendo `kraften-deploy` como alias depreciado compatível) e canonizar 5 de 5 em `processos/legoloop-studio-deploy/`.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Nunca pedir, aceitar, registrar em log ou imprimir tokens de API, senhas ou chaves privadas SSH no chat, stdout ou `DEPLOY_RECEIPT.json`.
* ⛔ Não faremos deploy nem alteração em produção sem aprovação explícita no Stop-Gate antes de executar ações destrutivas ou reais na VPS/Cloudflare/GitHub.
* ⛔ Não quebraremos os testes existentes de `internal/kraften` enquanto mantivermos compatibilidade de transição.
* ⛔ Não criaremos dependências externas novas no `go.mod` além da stdlib Go e ferramentas nativas do SO (`ssh`/`scp`).

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/legoloop-studio-deploy` | Contrato operacional, guia passo a passo de edição do `.env` e comandos da CLI. |
| `PECA-02` | `unit_no` | `internal/studiodeploy` | Motor Go: leitura segura de `.env`, guias por provedor, cliente Launcher por cookie, GitHub satélite, Swarm direto, gates e movimentação `para-deploy` -> `em-producao`. |
| `PECA-03` | `unit_no` | `internal/cli` | Subcomando `legoloop studio-deploy` (e alias depreciado `kraften-deploy`). |
| `PECA-04` | `script` | `go test -count=1 ./...` | Regressão hermética com cobertura >= 95% e zero regressão global. |
| `PECA-05` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca e instalação obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` via CLI (`legoloop studio-deploy`) ou via DAG (`processos/legoloop-studio-deploy/pipeline.dag.json`).
* **Nível de Risco & Blast Radius:** `Médio (alteração de DNS Cloudflare, Docker Swarm em VPS e repositório GitHub privado)`. Exige conferência do perfil `.env` antes de disparar.
* **Política de Privacidade & Orçamento Cognitivo:** Motor 100% determinístico em Go (zero chamadas LLM). **Regra Inviolável de Credenciais:** tokens, senhas e chaves ficam exclusivamente no `.env` editado pelo usuário; o Processo exibe apenas status mascarado e o guia de preenchimento manual por provedor (`cloudflare`, `github`, `vps`, `launcher`, `tudo`).
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** Suíte unitária hermética em `internal/studiodeploy` >= 95% de cobertura, CLI `legoloop studio-deploy --dry-run` e `--guia <provedor>` validados sobre `.env` real sem expor segredos, gates verdes (`go test`, `go vet`, `funclen`, `taxlinter`, `gofmt`), e posteriormente deploy real validado dos pacotes de `Apps Analistas\pacotes\para-deploy` com movimentação para `em-producao`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  1. O arquivo `.env` tem seções nomeadas por perfil (`PESSOAL`, `EMPRESARIAL` ou customizado) editadas exclusivamente pelo operador.
  2. O perfil padrão ativo para novos deploys é `PESSOAL` (domínio base `hevertonperes.org`, master record `vps.hevertonperes.org`).
  3. O repositório satélite GitHub de cada estúdio segue o padrão `<prefixo>-<nicho>` (ex.: `studio-apps-analistas`, `studio-apps-marketing`) com pasta `apps/<slug>/` por aplicação.
* **Riscos e Perguntas em Aberto:**
  1. No `.env` atual (`studio-launcher-go\.env`), a seção `#-- PROJETO` ainda referencia `vpsconexao.org` e a seção `#-- PESSOAL` ainda não traz `KF_SSO_SECRET` e `DOMINIO_BASE` próprios: o guia passo a passo orientará o usuário a atualizar/completar essas chaves no `.env` sem passar segredos pelo chat.
  2. No `studio-launcher-go` (`internal/deploy/deploy.go`), o inspetor de `.zip` possui regex legada `.vpsconexao.org`: será contornado enviando `url` explícita no `install-zip` e corrigido opcionalmente no `studio-launcher-go` se o operador autorizar.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Zero segredos impressos ou aceitos no chat; leitura segura do `.env` com guias passo a passo por provedor (`cloudflare`, `github`, `vps`, `launcher`, `tudo`). | Testes herméticos validando mascaramento e saída do guia | `go test -count=1 -cover ./internal/studiodeploy/...` (>= 95%) |
| 2 | Deploy via Launcher usando cookie (`POST /api/auth/login`) e campo `"package"` + `url` explícita, além de modo Swarm direto via SSH e provisionamento de Launcher ausente. | Testes com servidor HTTP falso e executor SSH falso | `go test -count=1 ./internal/studiodeploy/...` |
| 3 | Criação/atualização de repositório satélite GitHub (`apps/<slug>/`, `apps/index.json`, `README.md`) e movimentação `para-deploy` -> `em-producao` após gates verdes. | Testes de round-trip GitHub API falsa e filesystem temporário | `go test -count=1 ./internal/studiodeploy/...` |
| 4 | Portões do LegoLoop verdes, `kraften-deploy` preservado como alias depreciado e Processo canonizado 5 de 5. | Execução completa dos portões | `go test`, `go vet`, `funclen`, `taxlinter`, `go build` com exit 0 |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md`](../specs/2026-12-01_SPEC_STUDIO_DEPLOY.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (Stop-Gate 01) no chat antes de gerar a SPEC e o PLAN.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada para `legoloop-studio-deploy` (com zero segredos no chat, guias passo a passo para edição manual do `.env`, suporte a qualquer linguagem, GitHub satélite, provisionamento de Launcher novo e movimentação `para-deploy` -> `em-producao`) atende à sua expectativa?*
