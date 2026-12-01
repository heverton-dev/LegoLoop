---
id: INTENT-GEMINI-CREATOR
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [INTERVIEW-GEMINI-CREATOR]
covers: [Q1, Q2, Q3]
---

# 🎯 INTENT: Processo Canonizado legoloop-gemini-creator

> **Status:** APPROVED  
> **Data:** 2026-11-30  
> **Autor:** Antigravity (Google DeepMind)  
> **Iniciativa:** Automação de Fábrica de Aplicações via Gemini (`legoloop-gemini-creator`)  
> **Alvo:** `internal/geminicreator`, `internal/browser`, `cmd/legoloop`, `skills/legoloop-studio-creator`, `processos/legoloop-studio-creator`  
> **Sessão:** f7a2daf8-b229-450e-bb8f-58d8a0e2c749  
> **Confiança da Entrevista:** 96%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** O operador cria aplicações da Suíte Studio no Gemini uma a uma, manualmente, todos os dias. Em cada sessão ele precisa abrir um novo chat, anexar três arquivos (bastão de handoff, especificação individual e especificação mestre), copiar o prompt pronto da seção `0.2` do bastão, aguardar a geração completa e baixar os artefatos resultantes (preview HTML, pacote `.zip` e próximo bastão de handoff).
* **Quem Sofre:** O operador da Suíte Studio (`Apps Analistas`), diariamente, ao executar ondas de 10 aplicações sequenciais (atualmente Onda 3 — Finanças, com 6 aplicações pendentes do `#37 Studio Terminal` ao `#42 Studio SPED`).
* **O Porquê:** Eliminar o trabalho manual repetitivo de anexo, envio, espera e coleta, permitindo rodar uma aplicação isolada ou toda a fila restante de uma onda com rastreabilidade, recibo auditável e suporte aos dois clientes usados pelo operador: navegador Chrome via CDP 9222 e aplicativo desktop `Gemini.exe` via Windows UI Automation.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** O envio dos 3 arquivos, a colagem do prompt do bastão e a coleta da entrega tripla são feitos manualmente no navegador ou no `Gemini.exe`, sem orquestração, retomada automática ou recibo de execução.
  * **Amanhã:** O comando `legoloop gemini-creator --alvo chrome|gemini-app --bastao <arquivo> --spec <arquivo> --mestre <arquivo> [--saida <dir>] [--lote]` lê o bastão, extrai o prompt da seção `0.2`, valida os 3 arquivos, abre/conecta ao alvo escolhido (`chrome` via CDP 9222 ou `gemini-app` via Windows UI Automation), cria um novo chat, anexa os 3 arquivos, envia o prompt, aguarda o término da geração, coleta/salva os artefatos e emite um recibo estruturado (`CREATOR_RECEIPT.json`), podendo encadear o próximo item da onda em modo `--lote`.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Criar o motor `internal/geminicreator` com parser determinístico do bastão de handoff (extração do prompt da seção `0.2`, slug, nome, próxima aplicação e fila pendente) e validação pré-voo dos 3 arquivos de entrada.
* [ ] Objetivo 2: Implementar dois drivers de execução sob uma interface única (`ExecutorGemini`): driver `chrome` (CDP na porta 9222 reaproveitando `internal/browser`, com criação de chat, upload dos 3 arquivos, envio do prompt, detecção de fim de geração e coleta de resposta/downloads) e driver `gemini-app` (lançamento e controle do `Gemini.exe` via Windows UI Automation sem modificar binários nem burlar proteções).
* [ ] Objetivo 3: Expor o subcomando CLI `legoloop gemini-creator` com seleção explícita de `--alvo chrome|gemini-app` (padrão `chrome`), modo `--dry-run`, modo unitário e modo `--lote`, gravando recibo auditável `CREATOR_RECEIPT.json`.
* [ ] Objetivo 4: Canonizar o Processo 5 de 5 em `processos/legoloop-studio-creator/`, criar a Skill em `skills/legoloop-studio-creator/SKILL.md`, manual, livro e fechar com todos os portões verdes (`go test`, `go vet`, `funclen`, `taxlinter`, `espinha verificar`, `gofmt`).

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas pesadas além da stdlib Go e automação nativa do SO (CDP via WebSocket/HTTP e PowerShell/UIA no Windows).
* ⛔ Não modificaremos, patchearemos ou burlaremos o binário `Gemini.exe`, seus fuses do Electron ou qualquer mecanismo de autenticação/CAPTCHA do Google (a sessão autenticada do usuário é pré-requisito).

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/legoloop-studio-creator` | Interface de orquestração e contrato de execução do Processo. |
| `PECA-02` | `unit_no` | `internal/geminicreator` | Motor Go de parser do bastão, fila, drivers `chrome` (CDP 9222) e `gemini-app` (UIA) e recibo. |
| `PECA-03` | `unit_no` | `cmd/legoloop` | Subcomando CLI `legoloop gemini-creator` com flags `--alvo`, `--bastao`, `--spec`, `--mestre`, `--lote` e `--dry-run`. |
| `PECA-04` | `script` | `go test -count=1 ./...` | Regressão mecânica, cobertura e integridade hermética. |
| `PECA-05` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` via CLI (`legoloop gemini-creator`) ou via DAG (`legoloop run processos/legoloop-studio-creator/dag.json`).
* **Nível de Risco & Blast Radius:** `Baixo (workspace local e sessão local do navegador/app)`.
* **Política de Privacidade & Orçamento Cognitivo:** Motor 100% determinístico em Go (zero chamadas LLM locais extras); o envio ocorre exclusivamente na sessão Gemini já autenticada pelo usuário. Nenhum segredo ou credencial é armazenado pelo Processo.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** Execução real validada com os arquivos de referência (`roadmap_suite_studio_financas_handoff_05_terminal.md`, `spec_05_studio_terminal.md`, `spec_suite_studio_apps-v2.md`), testes unitários herméticos com cobertura >= 90%, `CREATOR_RECEIPT.json` gerado e portões do LegoLoop verdes.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  1. O usuário já mantém sessão Google autenticada no perfil do Chrome 9222 e no aplicativo `Gemini.exe`.
  2. O bastão de handoff segue a convenção da seção `## 0.2` contendo o bloco de código com o prompt pronto e a lista `- [ ]` da onda.
  3. Quando houver bloqueio de login ou CAPTCHA, o Processo interrompe com erro claro e devolve o controle ao usuário sem tentar contornar.
* **Riscos e Perguntas em Aberto:**
  1. Mudanças de seletor DOM em `gemini.google.com` ou na árvore UIA do `Gemini.exe`: mitigado isolando seletores configuráveis e expondo diagnóstico claro em caso de falha.
  2. Tempo variável de geração do Gemini Canvas (pode levar minutos por app): mitigado por timeout configurável (`--timeout`, padrão 15m) e detecção de estabilidade da resposta.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e auditoria da espinha | `go test -count=1 ./...` e `legoloop espinha verificar` com exit code 0 |
| 2 | Cobertura de testes >= 90% em `internal/geminicreator` (TDD Red-Green). | Teste novo falhando antes do código e relatório de cobertura | `go test -cover ./internal/geminicreator/...` |
| 3 | Parser extrai corretamente prompt, slug e fila do bastão real da Onda 3 (`studio-terminal`). | Teste automatizado sobre o formato real do bastão e `--dry-run` | `legoloop gemini-creator --dry-run --bastao ... --spec ... --mestre ...` |
| 4 | Ambos os alvos (`chrome` via CDP 9222 e `gemini-app` via UIA) são selecionáveis e testados. | Testes de contrato dos dois drivers e validação real no ambiente | `legoloop gemini-creator --alvo chrome ...` e `--alvo gemini-app ...` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-11-30_SPEC_GEMINI_CREATOR.md`](../specs/2026-11-30_SPEC_GEMINI_CREATOR.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (Stop-Gate 01) no chat, com status atualizado para `APPROVED`, antes de gerar a SPEC.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 96% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`2026-11-30_SPEC_GEMINI_CREATOR.md`).*
