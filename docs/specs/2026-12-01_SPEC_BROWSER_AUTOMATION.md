---
id: SPEC-BROWSER-AUTOMATION-01
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTENT-BROWSER-AUTOMATION]
covers: [Q1, Q2, Q3, Q4]
---

# 📋 SPEC: Processo Canonizado legoloop-browser-automation

> **Status:** APPROVED  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity (Google DeepMind)  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_BROWSER_AUTOMATION.md](../intents/2026-12-01_INTENT_BROWSER_AUTOMATION.md)  
> **Alvo Primário:** `internal/browser`, `internal/geminicreator`, `internal/cli`, `skills/legoloop-browser-automation`, `processos/legoloop-browser-automation`, `docs/manuals`  
> **Consome:** INTENT aprovada · **Produz:** PLAN, ROUTE e DAG  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas
1. Go conforme `go.mod` do repositório, usando apenas stdlib e pacotes internos existentes, sem novas dependências externas.
2. O Chrome/Edge bloqueia `--remote-debugging-port=9222` sobre a pasta padrão do Windows; portanto, o Processo opera exclusivamente na pasta de automação (`~/.chrome-automation-profile` se existir, ou `~/.legoloop/chrome-profile`).
3. As contas já cadastradas na pasta de automação ficam descritas em `<perfilDir>/Local State` sob `profile.info_cache` (nome visível, `user_name` e diretório interno como `Default` ou `Profile 1`).
4. A conta ativa escolhida pelo usuário é persistida em `~/.legoloop/browser_state.json` (sem senhas ou cookies, apenas metadados do perfil selecionado e porta padrão).
5. O primeiro login em cada conta Google é sempre realizado pelo humano na janela aberta na porta 9222; em caso de bloqueio (`accounts.google.com` ou tela de login), o Processo retorna `ErrSessaoBloqueada` sem tentar contornar.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* Desenvolver via TDD estrito (teste unitário falhando antes do código de produção).
* Manter funções com no máximo 35 linhas (`go run ./tools/funclen internal`), zero stubs e zero débito marcado.
* Usar erros sentinela (`errors.Is`) para perfil inexistente (`ErrPerfilNaoEncontrado`), navegador fechado (`ErrNavegadorFechado`) e sessão bloqueada (`ErrSessaoBloqueada`).
* Tratar caminhos com `filepath.Join` e `filepath.ToSlash`, e gravar arquivos JSON atomicamente.
* Recompilar `bin/legoloop.exe` após qualquer alteração em Go (`go build -o bin/legoloop.exe ./cmd/legoloop`).

### Perguntar Antes
* Adicionar qualquer dependência externa no `go.mod`.
* Alterar o contrato JSON de `BROWSER_SESSION.json` ou `browser_state.json`.

### Nunca Fazer
* Ler, gravar ou solicitar senhas de conta Google em `.env` ou variáveis de ambiente.
* Contornar telas de login, 2FA, CAPTCHA ou verificações anti-robô.
* Matar processos globais com `taskkill /IM legoloop.exe`.

---

## 3. Arquitetura e Contratos de Dados

### 3.1 `PerfilConta` (descoberta via `Local State`)
```json
{
  "diretorio": "Profile 4",
  "nome": "Claudia",
  "email": "claudia@exemplo.com",
  "ativo": true
}
```

### 3.2 `EstadoNavegador` (`~/.legoloop/browser_state.json`)
```json
{
  "schema_version": "browser_state.v1",
  "perfil_diretorio": "Profile 4",
  "perfil_nome": "Claudia",
  "porta": 9222,
  "atualizado_em": "2026-12-01T16:00:00Z"
}
```

### 3.3 `ReciboSessao` (`BROWSER_SESSION.json`)
```json
{
  "schema_version": "browser_session.v1",
  "pasta_automacao": "C:/Users/usuario/.chrome-automation-profile",
  "perfil_diretorio": "Profile 4",
  "perfil_nome": "Claudia",
  "porta": 9222,
  "cdp_url": "http://127.0.0.1:9222",
  "url_verificada": "https://gemini.google.com/app",
  "autenticado": true,
  "status": "pronto",
  "verificado_em": "2026-12-01T16:00:00Z"
}
```

### 3.4 Interface `SessaoCDP` em `internal/browser`
- `Navegar(ctx context.Context, destino string) error`
- `AnexarArquivos(ctx context.Context, seletor string, arquivos []string) error`
- `Avaliar(ctx context.Context, expressao string) (string, error)`
- `Fechar() error`

---

## 4. Requisitos Funcionais (EARS)

- **RF-01 (Listar contas):** Quando o usuário executar `legoloop browser-automation listar [--json]`, o sistema deve ler `<perfilDir>/Local State`, ordenar os perfis de forma determinística por nome visível e exibir nome, e-mail, diretório interno e indicador da conta ativa. Se `Local State` não existir, deve retornar lista vazia com orientação de primeiro uso sem erro fatal.
- **RF-02 (Selecionar e trocar conta):** Quando o usuário executar `legoloop browser-automation selecionar --perfil "<nome|email|diretorio>"`, o sistema deve casar a conta (sem diferenciar maiúsculas/minúsculas) contra os perfis descobertos, persistir em `~/.legoloop/browser_state.json` e falhar com `ErrPerfilNaoEncontrado` se não houver correspondência.
- **RF-03 (Consultar conta ativa):** Quando o usuário executar `legoloop browser-automation atual [--json]`, o sistema deve exibir a conta ativa persistida (ou informar que nenhuma conta foi fixada e indicar o padrão `Default`).
- **RF-04 (Abrir Chrome na conta escolhida):** Quando `AbrirPersistente` ou `legoloop browser-automation abrir` for chamado com perfil definido (via flag `--perfil` ou estado salvo), `ConstruirArgs` deve incluir `--profile-directory=<diretorio>` junto de `--user-data-dir`, `--remote-debugging-port=9222` e `--remote-allow-origins=*`.
- **RF-05 (Verificar login sem burlar):** Quando `legoloop browser-automation verificar [--url URL] [--saida DIR] [--json]` for executado, o sistema deve garantir a porta 9222 aberta no perfil escolhido, conectar via `browser.SessaoCDP`, verificar se a página exige login Google e gravar `BROWSER_SESSION.json`. Se exigir login, deve retornar `status: "login_necessario"` e `ErrSessaoBloqueada` (exit 1) instruindo o humano a entrar na janela aberta.
- **RF-06 (Reuso em `internal/geminicreator`):** O pacote `internal/geminicreator` deve reutilizar `browser.SessaoCDP`, `browser.ConectarAlvoCDP` e o perfil ativo salvo em `internal/browser`, removendo código WebSocket CDP duplicado sem regressão nos testes existentes.

---

## 5. Critérios de Aceitação por Épico

### Épico 01: Descoberta de Perfis e Estado da Conta Ativa
* [ ] `AC-E01.1`: **Leitura determinística de `Local State`**
  * **Dado que:** Existe um arquivo `Local State` com múltiplos perfis em `profile.info_cache`.
  * **Quando:** `browser.ListarPerfis(perfilDir)` é chamado.
  * **Então:** Retorna todos os perfis ordenados por nome visível, com `Diretorio`, `Nome` e `Email`, e retorna lista vazia sem erro se o arquivo não existir.
* [ ] `AC-E01.2`: **Persistência e resolução da conta ativa**
  * **Dado que:** Um usuário seleciona a conta pelo nome visível, e-mail ou diretório interno.
  * **Quando:** `browser.SelecionarPerfil` e `browser.CarregarEstado` são chamados.
  * **Então:** Grava atomicamente `~/.legoloop/browser_state.json` e resolve a conta corretamente; retorna `ErrPerfilNaoEncontrado` para conta inexistente.

### Épico 02: Abertura Direcionada, `SessaoCDP` e Verificação de Login
* [ ] `AC-E02.1`: **`--profile-directory` em `ConstruirArgs` e `AbrirPersistente`**
  * **Dado que:** `OpcoesAbertura.PerfilDiretorio` está preenchido (ou há estado salvo).
  * **Quando:** `ConstruirArgs` gera os argumentos do navegador.
  * **Então:** Inclui `--profile-directory=<diretorio>` e mantém compatibilidade quando vazio.
* [ ] `AC-E02.2`: **Cliente `SessaoCDP` e `VerificarSessao` em `internal/browser`**
  * **Dado que:** Um servidor CDP/WebSocket simulado em teste hermético.
  * **Quando:** `browser.VerificarSessao` conecta na URL alvo.
  * **Então:** Retorna `Autenticado=true` e grava `BROWSER_SESSION.json` quando logado, ou retorna `ErrSessaoBloqueada` com `Status="login_necessario"` quando detecta `accounts.google.com` ou botão de login.

### Épico 03: Integração com `internal/geminicreator`
* [ ] `AC-E03.1`: **Reuso de `browser.SessaoCDP` e perfil ativo**
  * **Dado que:** `internal/geminicreator` usa `DriverChrome`.
  * **Quando:** Executa `go test -count=1 ./internal/geminicreator/...`.
  * **Então:** 100% dos testes passam usando `browser.SessaoCDP` sem código WebSocket duplicado.

### Épico 04: Subcomando CLI `legoloop browser-automation`
* [ ] `AC-E04.1`: **Subcomandos `listar`, `selecionar`, `atual`, `abrir` e `verificar`**
  * **Dado que:** A CLI recebe qualquer uma das 5 subações com ou sem `--json`.
  * **Quando:** Os testes de `internal/cli` executam cada subação.
  * **Então:** Retornam exit code 0 nos caminhos válidos, exit code 1 em erro operacional e exit code 2 em flag/ação inválida, com JSON válido quando `--json` é informado.

### Épico 05: Canonização 5 de 5, Manual Leigo e Portões
* [ ] `AC-E05.1`: **Processo, Skill, Manual em Linguagem Simples e Portões Verdes**
  * **Dado que:** Implementação concluída em `internal/browser`, `internal/geminicreator` e `internal/cli`.
  * **Quando:** Rodam `go test -count=1 ./internal/browser/... ./internal/geminicreator/... ./internal/espinha/...`, `go vet ./...`, `go run ./tools/funclen internal`, `gofmt -l .`, `taxlinter` nos pacotes alterados e `legoloop espinha verificar`.
  * **Então:** Todos os portões passam com exit code 0, cobertura em `internal/browser` >= 90%, `processos/legoloop-browser-automation/` tem manifesto 5 de 5, `skills/legoloop-browser-automation/SKILL.md` existe e o manual didático em `docs/manuals/` explica o uso em linguagem simples.

### Rastreabilidade Requisito para Critério
| R | Requisito | AC |
| :--- | :--- | :--- |
| Q1 | Listar contas do `Local State` pelo nome humano | `AC-E01.1`, `AC-E04.1` |
| Q2 | Selecionar, consultar e trocar conta ativa | `AC-E01.2`, `AC-E04.1` |
| Q3 | Abrir Chrome 9222 na conta escolhida e checar login sem senha | `AC-E02.1`, `AC-E02.2`, `AC-E04.1` |
| Q4 | Reuso em `studio-creator`, Processo 5 de 5 e manual leigo | `AC-E03.1`, `AC-E05.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Testes:** `go test -count=1 ./internal/browser/... ./internal/geminicreator/... ./internal/cli/... ./internal/espinha/...` e `go test -cover ./internal/browser/...`
* **Estática e Governança:** `go vet ./...`, `gofmt -l .`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal/browser internal/geminicreator skills/legoloop-browser-automation processos/legoloop-browser-automation`, `legoloop espinha verificar`
* **Dependências:** `git diff --exit-code -- go.mod go.sum`

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A especificação técnica (`2026-12-01_SPEC_BROWSER_AUTOMATION.md`) atende à sua expectativa para avançarmos para o PLAN, ROUTE, DAG e implementação TDD?*
