---
id: INTENT-STUDIO-APPS-EXPANSAO
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTENT-STUDIO-ARCHITECT]
covers: [Q1, Q2, Q3, Q4]
---

# INTENT: Expansão do Macroprocesso legoloop-studio-apps (modo, chat, conta, design v8 e auditorias)

> **Status:** APPROVED (Stop-Gate 01 aprovado pelo operador no chat de 2026-12-02)
> **Data:** 2026-12-02
> **Iniciativa:** Tornar o macroprocesso `legoloop-studio-apps` independente de um único chat, executável dentro do harness, alinhado à spec v8 e com auditorias antes do deploy.
> **Origem:** conversa de 2026-12-02 com o operador, mais a comparação entre `studio-apps-go-architect.zip`, `spec-v8-go-architect.md`, `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md` e `docs/dags/2026-12-02_DAG_STUDIO_ARCHITECT.json`.
> **Alvo:** `processos/legoloop-studio-apps/`, `processos/legoloop-studio-architect/`, `processos/legoloop-studio-creator/`, `internal/studioarchitect`, `internal/geminicreator`, `internal/browser`, `internal/cli`, `docs/references/ref-legoloop-studio-apps`
> **Entrevista:** feita no chat de 2026-12-02 (9 decisões do operador, listadas na seção 2)
> **Template:** TEMPLATE_INTENT.md v2.0.0

---

## 1. Contexto e Motivação
* **O Problema Real:**
  1. O macroprocesso só funciona por automação. O n01 abre o Chrome 9222, o n02 consome `BROWSER_SESSION.json` e o n03 envia 3 arquivos ao Gemini (DAG em `processos/legoloop-studio-apps/`; `internal/geminicreator/chrome_driver.go`, `gemini_app.go`). Não existe driver de harness.
  2. A automação só conhece o Gemini Web. O CDP é genérico (`internal/browser`), mas os seletores estão fixos em `chrome_driver.go` (linhas 215 e 302, entre outras).
  3. O estado do navegador guarda uma conta ativa e a porta (`internal/browser/perfis.go:27`). Não existe cardápio de conta e chat.
  4. A spec v8 não foi registrada como fonte do `legoloop-studio-architect` (grep por `spec-v8` no repositório: vazio). Ela diverge do zip em IDs de anticorpo e exige itens que o gate de 13 checks não cobre.
  5. O macroprocesso vai direto da fabricação ao deploy, sem auditoria de UI/UX, de cibersegurança e de estresse de funcionamento.
* **Quem Sofre:** o operador da Suíte Studio, que tem planos diferentes em contas e chats diferentes e quer escolher onde cada execução roda.
* **O Porquê:** dar ao operador o controle do modo, do chat e da conta, e impedir que um app sem auditoria chegue à produção.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** 4 nós (browser, discovery, creator, deploy), só Gemini Web, uma conta ativa, sem harness, sem auditoria.
  * **Amanhã:** o n00 pergunta o modo (harness ou automação). A automação mostra o cardápio de contas e chats. O harness gera os apps com o `legoloop-studio-architect`. Três auditorias, um smoke test e um registro de catálogo fecham o ciclo.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo
* [ ] Objetivo 1 (Épico A, spec v8 e design): registrar a spec v8 como referência do Processo e aplicar as regras de design decididas pelo operador:
  * Cabeçalho: logo, nome do app e, se necessário, um botão de ação. O botão muda por tamanho de tela: desktop com ícone e rótulo, tablet com ícone e rótulo compacto, mobile só com ícone. Em desktop, as abas ficam no cabeçalho. Nunca badge no cabeçalho.
  * Scrollbar: invisível no mobile. Quando visível, no máximo 3 px e opacidade de 30%.
  * Rodapé de créditos: Licença MIT à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita. Nunca botão nem badge no rodapé.
  * Barra de navegação inferior (mobile): separada do rodapé de créditos. Cada botão traz um ícone SVG e uma palavra que indica a função.
  * PDF: todo PDF gerado leva no cabeçalho o logo e o nome do app em preto e branco. Todo PDF sai em preto e branco ou em escala de cinza, nunca colorido.
* [ ] Objetivo 2 (Épico A, alinhamento do architect): reconciliar spec v8, zip, SPEC e DAG do `legoloop-studio-architect`:
  * Go 1.24+ (hoje o zip e o manual dizem 1.22+).
  * `gate_test.go` com `-tags=gate` (AC-GATE-001) e `MAPA_MODULOS.md` nos Tiers 2 e 3.
  * Referências `[TIER-DB]` e `[EDGE-OFFLINE]` na carga lazy.
  * Novos checks no gate: `border-left` de 2 px ou mais, aderência das rotas do ServeMux ao `studio-app.json`, `/health` e `/ready`, `aria-live`, e as regras de design do Objetivo 1.
  * Reconciliar os IDs que só existem em um dos lados (só no zip: AC-CACHE, AC-DNS, AC-ENV, AC-GH, AC-GO, AC-ICON, AC-PHONE; só na spec v8: AC-AIDD, AC-CTX).
  * Corrigir a SPEC do architect: `status: APPROVED` no cabeçalho e `DRAFT` no corpo.
* [ ] Objetivo 3 (Épico B, modo): nó n00 com Stop-Gate `[1] automação externa (Chrome 9222) | [2] dentro do harness | [0] cancelar`. A escolha grava `MODO.json`. Vale nas três vias: linha de comando, agente de IA e Studio LegoLoop. O motor não tem desvio condicional (grep por condition, when e run_if em `internal/*.go`: vazio), então o modo escolhe entre dois DAGs irmãos.
* [ ] Objetivo 4 (Épico C, harness): no modo harness, o agente do harness recebe a spec v8, a especificação individual e o bastão, e gera cada app com o `legoloop-studio-architect` (n02 e n04 por LLM do harness). O n01 e o Chrome 9222 não rodam. O discovery roda sem `BROWSER_SESSION.json`.
* [ ] Objetivo 5 (Épico D, perfis de chat): um perfil de chat em JSON declarativo com URL, seletores de caixa de texto, envio, parada, resposta, login, anexo e download, mais os recursos do chat. Um comando `mapear chat` abre a URL já logada, grava o perfil e roda um teste de fumaça (enviar "ok" e ler a resposta). Sem anexo, o perfil cola o texto. Sem zip, extrai os trechos de código. O Gemini migra para o formato de perfil. O ChatGPT Web entra como prova da camada.
* [ ] Objetivo 6 (Épico E, cardápio de conta e chat): no modo automação, o n00 mostra o cardápio de contas e de chats já usados e o operador escolhe um par para aquela execução.
  * As contas vêm do `Local State` da pasta de automação (`internal/browser/perfis.go:51`). Não há clonagem de cookies nem de senha.
  * Cada par guarda o plano que o operador declara (por exemplo Ultra ou Plus). O cardápio mostra só as contas com login confirmado no chat escolhido.
  * Flags `--chat <id>` e `--conta <nome>` pulam o cardápio. Para o agente de IA, o macroprocesso devolve o cardápio como lista e o agente pergunta ao operador. O Studio LegoLoop faz as mesmas perguntas.
  * Chat novo: o operador informa a URL uma vez, faz o login na pasta de automação, e o chat entra no cardápio depois do `mapear chat`.
* [ ] Objetivo 7 (Épico F, novas etapas do macroprocesso). Ordem final: n00 modo, chat e conta; browser; discovery; creator; gate do architect; auditoria de UI/UX; auditoria de cibersegurança; teste de estresse de funcionamento; deploy; smoke test em produção com rollback automático; registro no catálogo da Suíte.
  * Cada etapa nova tem gate binário e recibo JSON. O deploy só roda com os três recibos de auditoria aprovados. Um defeito achado volta ao creator como correção e vira anticorpo.
  * UI/UX: validação visual em 1280 e 390 px, contraste AAA (7:1) calculado, regras de design do Objetivo 1, acessibilidade, e o check de PDF em cinza por geração e medição de pixels. Determinístico primeiro, LLM só para o parecer de UX.
  * Cibersegurança: `govulncheck`, arquivos proibidos, segredos, CSP, anti-CSRF, anti-SSRF, SBOM e licenças.
  * Estresse de funcionamento: o app sobe, responde 200 em `GET /`, `/health` e `/ready`, e aguenta carga e rotas principais, com `exec.CommandContext`, timeout e kill no fim.
  * Smoke test pós-deploy: HTTP 200, TLS e rota Traefik, com rollback automático em falha. Teste de backup e restauração para apps Tier 2 e Tier 3.

### O que NÃO ESTÁ no Escopo
* Não clonar cookies, senhas nem perfil do Chrome do sistema. O login acontece uma vez, na pasta de automação.
* Não gravar credencial em arquivo, log ou recibo.
* Não fundir `legoloop-studio-architect` com `studio-creator`, `studio-deploy` ou `studio-discovery` (SPEC do architect, seção Nunca Fazer).
* Não gerar um app real neste ticket. Este ticket entrega o macroprocesso, os perfis, o cardápio e as etapas.
* Não garantir compatibilidade permanente com a interface de sites de terceiros. O perfil de chat quebra se o site mudar, e o teste de fumaça detecta isso.
* Não fazer commit nem push sem pedido do operador.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `stop_gate` | `processos/legoloop-studio-apps` (n00) | Pergunta de modo, chat e conta nas três vias. |
| `PECA-02` | `unit_no` | `internal/browser` | Cardápio de contas e estado por par conta e chat. |
| `PECA-03` | `unit_no` | `internal/geminicreator` | Driver genérico guiado por perfil de chat; Gemini vira perfil. |
| `PECA-04` | `script` | comando `mapear chat` | Descoberta de seletores e teste de fumaça. |
| `PECA-05` | `skill` | `skills/legoloop-studio-architect` | Referências atualizadas pela spec v8 e regras de design. |
| `PECA-06` | `unit_no` | `internal/studioarchitect` | Novos checks do gate e do `gate_test.go`. |
| `PECA-07` | `script` | auditorias UI/UX, cibersegurança e estresse | Gate binário e recibo JSON por auditoria. |
| `PECA-08` | `script` | smoke test, rollback e catálogo | Fechamento pós-deploy. |
| `PECA-09` | `unit_no` | `internal/cli` | Flags `--modo`, `--chat`, `--conta` e subcomandos novos. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho:** `manual`, pelas três vias: linha de comando, agente de IA e Studio LegoLoop.
* **Nível de Risco:** Médio. A automação opera contas reais em sites de terceiros, e o deploy toca a VPS. Os termos de uso de cada chat são responsabilidade do operador.
* **Orçamento Cognitivo:** n00, auditorias determinísticas, smoke test e catálogo sem LLM. LLM só no `studio-architect` (n02 e n04), no parecer de UX e no modo harness.
* **Regras fixas:** sem subagentes, TDD estrito com cobertura >= 95% nos pacotes tocados, `exec.CommandContext` com timeout para todo servidor, nenhum servidor pelo shell (AC-PROC-002/003), zero `alert`, `confirm` e `prompt` (AC-UI-001/002).
* **Taxonomia:** termos canônicos da Lei #15 (`AGENTS.md:27`).
* **Contrato de Evidência:** `legoloop validate` com exit 0 nos DAGs, `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .`, `git diff --exit-code -- go.mod go.sum` e `bin/legoloop.exe` recompilado.
* **Decisões do operador (entrevista de 2026-12-02):**
  1. O cabeçalho desktop mantém as abas.
  2. A barra inferior da imagem 4 é a navegação mobile, separada do rodapé de créditos.
  3. A scrollbar visível usa opacidade de 30%.
  4. O n00 pergunta o modo primeiro. O cardápio de contas e chats só aparece no modo automação.
  5. Qualquer chat web pode entrar, por perfil declarativo.
  6. O operador escolhe conta e chat por flag, por chat do agente ou pelo Studio LegoLoop.
  7. A spec v8 é enviada em ambos os modos.
  8. As regras de design entram neste mesmo INTENT.
  9. As auditorias de UI/UX, cibersegurança e estresse são obrigatórias antes do deploy.
* **Riscos e Perguntas para a SPEC (cada uma com sugestão):**
  1. Motor sem ramificação. Sugestão: dois DAGs irmãos, escolhidos pelo `MODO.json`.
  2. A spec v8 vive em `C:\Users\trcnologia\Downloads`. Sugestão: copiar para `docs/references/ref-legoloop-studio-apps` e registrar o hash.
  3. Versão do Go. Sugestão: adotar 1.24+ (exigência do `os.Root` na spec v8) e conferir o `go.mod`.
  4. Chats sem anexo ou sem download de zip. Sugestão: os recursos declarados no perfil escolhem o fallback.
  5. O modo batalha de sites como Arena esconde o modelo. Sugestão: o perfil marca o recurso `modelo_visivel: false` e o recibo registra isso.
  6. O escopo é grande para um contexto. Sugestão: o PLAN quebra os 6 épicos em tickets, um por contexto, na ordem A, B, C, D, E, F.
  7. O check de PDF em cinza mede pixels. Sugestão: renderizar a primeira página em bitmap e exigir canais R, G e B iguais.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | A spec v8 está registrada e reconciliada com o zip, a SPEC e o DAG do architect. | Comparação de IDs e gate | `legoloop anticorpos status legoloop-studio-architect` (exit 0) e relatório de diferenças vazio |
| 2 | As regras de design viram checks binários no gate. | Teste do check | `go test -count=1 -cover ./internal/studioarchitect/...` (>= 95%) |
| 3 | O n00 pergunta o modo e grava `MODO.json` nas três vias. | Teste hermético por via | `go test -count=1 ./internal/cli/...` |
| 4 | O modo harness fabrica um app sem abrir o Chrome. | Execução com driver de teste | Recibo sem `BROWSER_SESSION.json` |
| 5 | O Gemini e o ChatGPT Web rodam por perfil de chat. | Teste de fumaça por perfil | `legoloop mapear chat` e recibo do teste de fumaça |
| 6 | O cardápio mostra pares conta e chat com login confirmado, e as flags o pulam. | Teste hermético | `go test -count=1 ./internal/browser/...` |
| 7 | O deploy só roda com os 3 recibos de auditoria aprovados. | DAG | `legoloop validate` nos DAGs irmãos (exit 0) |
| 8 | O smoke test reverte um deploy com falha. | Teste com falha simulada | Recibo com status `revertido` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md`
* **Gate de Transição:** esta INTENT está aprovada. A SPEC deve responder às 7 perguntas da seção 4 antes do PLAN.

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*Aprovado pelo operador em 2026-12-02 ("APROVADO!") para a expansão do macroprocesso `legoloop-studio-apps`.*
