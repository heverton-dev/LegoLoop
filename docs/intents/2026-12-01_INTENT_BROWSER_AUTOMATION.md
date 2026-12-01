---
id: INTENT-BROWSER-AUTOMATION
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTERVIEW-BROWSER-AUTOMATION]
covers: [Q1, Q2, Q3, Q4]
---

# 🎯 INTENT: Processo Canonizado legoloop-browser-automation

> **Status:** APPROVED  
> **Data:** 2026-12-01  
> **Autor:** Antigravity (Google DeepMind)  
> **Iniciativa:** Processo universal e reutilizável de sessão Chrome/Edge via porta 9222 (`legoloop-browser-automation`)  
> **Alvo:** `internal/browser`, `internal/geminicreator`, `internal/cli`, `skills/legoloop-browser-automation`, `processos/legoloop-browser-automation`, `docs/manuals`  
> **Sessão:** 6a327f95-70e5-4071-bd51-22f9c190a1ac  
> **Confiança da Entrevista:** 96%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Processos que operam ferramentas web autenticadas (como `legoloop-studio-creator`, `legoloop-studio-discovery` e futuros Macro Processos) precisam abrir o Chrome na porta 9222 em uma conta específica e garantir que o login está ativo. Hoje, a abertura ignora a escolha de perfil interno (`--profile-directory`), exibindo a gaveta de contas, e o cliente WebSocket CDP (`SessaoCDP`) está preso dentro de `internal/geminicreator`, impedindo reuso limpo.
* **Quem Sofre:** O operador do LegoLoop (incluindo usuários leigos), toda vez que inicia um Processo web ou precisa alternar entre múltiplas contas Google na máquina.
* **O Porquê:** Transformar o preparo e a verificação da sessão do navegador em um Processo canônico único, reutilizável por qualquer Processo ou Macro Processo (`legoloop-studio-apps`, `legoloop-video-animado`, etc.), com linguagem simples, troca de conta a qualquer momento e zero exposição de senhas.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** `internal/browser` apenas sonda a porta 9222 e abre o Chrome sem `--profile-directory`, sem listar contas do `Local State`, sem guardar conta padrão ativa e sem expor `SessaoCDP` compartilhada.
  * **Amanhã:** O comando `legoloop browser-automation` lista as contas pelo nome humano da gaveta, permite consultar ou escolher a conta ativa, abre o Chrome na porta 9222 direto na conta escolhida, valida se o login está ativo (pausando só se o humano precisar entrar) e entrega um recibo `BROWSER_SESSION.json` e uma `SessaoCDP` reutilizável por qualquer Processo.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Evoluir `internal/browser` para ler os perfis do arquivo `Local State` da pasta de automação (nome visível, e-mail e diretório interno), persistir a conta padrão escolhida em arquivo de estado local, suportar `--profile-directory` em `ConstruirArgs`/`AbrirPersistente` e promover a interface/cliente `SessaoCDP` para `internal/browser`.
* [ ] Objetivo 2: Refatorar `internal/geminicreator` para consumir `browser.SessaoCDP` e o perfil selecionado por `internal/browser`, eliminando duplicação de código CDP sem quebrar nenhum teste existente.
* [ ] Objetivo 3: Criar o subcomando CLI `legoloop browser-automation` com ações claras (`listar`, `selecionar`, `atual`, `abrir`, `verificar`) e saída `--json`, emitindo `BROWSER_SESSION.json` e detectando bloqueio de login sem burlar autenticação.
* [ ] Objetivo 4: Canonizar o Processo 5 de 5 em `processos/legoloop-browser-automation/`, criar a Skill em `skills/legoloop-browser-automation/SKILL.md`, gerar manual didático em linguagem simples (`docs/manuals/`) e livro LegoPress, fechando com todos os portões verdes (`go test`, `go vet`, `funclen`, `taxlinter`, `espinha verificar`, `gofmt`).

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não armazenaremos nem leremos senhas da conta Google em `.env` ou variáveis de ambiente.
* ⛔ Não tentaremos burlar tela de login, 2FA ou CAPTCHA do Google (o primeiro login por conta é sempre humano).
* ⛔ Não abriremos a porta 9222 sobre a pasta padrão do Chrome do Windows (`AppData\Local\Google\Chrome\User Data`), respeitando a restrição de segurança do próprio Chrome.
* ⛔ Não alteraremos outros Processos além de `internal/browser`, `internal/geminicreator` e a CLI necessária.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | `internal/browser` | Leitura de perfis (`Local State`), persistência de conta ativa, abertura com `--profile-directory`, `SessaoCDP` e verificação de login. |
| `PECA-02` | `unit_no` | `internal/geminicreator` | Reuso da `browser.SessaoCDP` e do perfil padrão configurado. |
| `PECA-03` | `unit_no` | `internal/cli` | Subcomando `legoloop browser-automation` (`listar`, `selecionar`, `atual`, `abrir`, `verificar`). |
| `PECA-04` | `skill` | `skills/legoloop-browser-automation` | Contrato de uso para agentes e encadeamento em Macro Processos. |
| `PECA-05` | `dag` | `processos/legoloop-browser-automation` | Manifesto canônico 5 de 5 reutilizável como subprocesso. |
| `PECA-06` | `manual` | `docs/manuals/` | Manual didático em linguagem simples para usuários leigos. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` via CLI (`legoloop browser-automation`) ou como subprocesso inicial em DAGs (`legoloop-studio-apps`, `legoloop-studio-discovery`, `legoloop-studio-creator`).
* **Nível de Risco & Blast Radius:** `Baixo (perfil local isolado do navegador e leitura somente-leitura de Local State)`.
* **Política de Privacidade & Orçamento Cognitivo:** Motor 100% determinístico em Go (zero chamadas LLM). Nenhuma senha é coletada, salva ou exibida.
* **Contrato de Evidência Factual:** Testes herméticos com cobertura >= 90% em `internal/browser`, validação real listando os 28 perfis locais, abertura direcionada na porta 9222, verificação de sessão e todos os portões da Lei 8 verdes.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Lista contas pelo nome humano a partir do `Local State`. | Teste unitário + execução real | `legoloop browser-automation listar --json` |
| 2 | Permite selecionar, consultar e trocar a conta ativa a qualquer momento. | Teste unitário + arquivo de estado | `legoloop browser-automation selecionar --perfil "<nome>"` e `atual` |
| 3 | Abre Chrome na porta 9222 direto na conta escolhida e verifica login sem burlar segurança. | Teste hermético + validação real | `legoloop browser-automation verificar --url https://gemini.google.com/app --json` |
| 4 | `internal/geminicreator` reutiliza `browser.SessaoCDP` sem regressão. | Suíte verde e zero duplicação | `go test -count=1 ./internal/browser/... ./internal/geminicreator/...` |
| 5 | Processo 5 de 5, Skill, manual leigo e espinha dorsal verdes. | Portões da Lei 8 | `legoloop espinha verificar`, `go vet`, `funclen`, `gofmt`, `taxlinter` |
