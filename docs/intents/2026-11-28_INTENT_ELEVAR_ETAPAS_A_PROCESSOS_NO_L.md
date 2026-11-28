---
id: INTENT-intv_1795871015465663000
status: APPROVED
date: 2026-11-28
schema_version: 2
upstream: [INTERVIEW-intv_1795871015465663000]
covers: [Q1]
---

# 🎯 INTENT: Elevar Etapas a Processos no legoloop-video-animado.

> **Status:** APPROVED (Stop-Gate 01)
> **Data:** 2026-11-28
> **Autor:** Antigravity AI + Usuário (entrevista no chat)
> **Alvo:** A definir na SPEC
> **Sessão:** intv_1795871015465663000
> **Confiança da Entrevista:** o motor registrou 10% por estacionar. O Espelho Canônico foi reconhecido pelo usuário e as 15 lacunas fecharam por decisão dele (`docs/intents/LACUNAS_INTENT.md`).
> **Template:** TEMPLATE_INTENT.md v2.2.0

---

## 1. Contexto e Motivação
* **O Problema Real:** o Macroprocesso `legoloop-video-animado` tem 4 Processos (roteiro, ativos, render, distribuição). Cada um concentra muitas Etapas e perde assertividade. A taxonomia é Macroprocesso, Processo e Etapa. A regra nova: toda Etapa com entrada, saída e Stop-Gate próprios vira Processo. Resultado: 14 Processos, listados em `docs/intents/TABELA_ETAPA_PROCESSO.md`. As Etapas 6 (voz) e 8 (mix e render) não tinham Stop-Gate e ganham um novo. Todo Processo nasce com pré-voo próprio, que checa o sistema operacional em milissegundos.
* **Quem Sofre:** o operador do canal e os desenvolvedores do pipeline.
* **O Porquê:** isolar cada Processo melhora o teste, a assertividade e a auditoria por Stop-Gate humano nesta fase de construção.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** 4 Processos com 14 Etapas dentro deles. Os pré-voos são código fixo, só verificam, e o do roteiro faz sonda de rede (internal/video/roteiro/prevoo.go:138). O código do Flow mistura as portas 9222 e 9333 e abre aba nova.
  * **Amanhã:** 14 Processos isolados e idempotentes, agrupados nos 4 compostos de mesmo nome e comandos. Cada um com pré-voo de requisitos em dados, Stop-Gate de instalação e validação híbrida (scripts mais humano). Todos funcionam nas 3 vias (CLI, agentes, Studio) e nos 3 sistemas (Windows, Linux, macOS).

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1 (14 Processos): elevar as Etapas da tabela aprovada. Todo Processo tem entrada, saída e Stop-Gate. Criar o Stop-Gate de voz (Etapa 6) e o de vídeo (Etapa 8). Incluir a Etapa 8b (cortes 9:16), que já existe em `internal/video/motor/cortes.go`.
* [ ] Objetivo 2 (Composição): os 4 Processos atuais viram compostos por `subprocesso`, mantêm os nomes e os comandos atuais. O macro compõe os 4. Os DAGs ficam em JSON (`pipeline.dag.json`) e os nomes seguem a Lei #15.
* [ ] Objetivo 3 (Pré-voo): cada Processo declara `requisitos` em dados no seu DAG (nome, detecção, instalação por sistema, obrigatório ou opcional). O pré-voo lê esse campo, roda em até 300 ms, só faz checagem local e confere os artefatos de entrada (existência e schema). Se tudo estiver certo, é silencioso e o Processo segue. Se faltar algo, avisa o que o Processo exige e abre um Stop-Gate: [1] eu instalo, [2] autorizo o pré-voo a instalar, [0] cancelar. Nunca instala sem resposta humana. Nunca executa sozinho o Processo anterior. Macro e compostos têm pré-voo agregador, com requisitos sem repetição e relatório único.
* [ ] Objetivo 4 (Sonda de fontes): a sonda HTTP sai do pré-voo e vira o primeiro nó (Gate de entrada) de `legoloop-video-roteiro-descoberta`. Se falhar, Stop-Gate: tentar de novo ou seguir com o acervo local.
* [ ] Objetivo 5 (Flow): o requisito de Flow declara o Chrome na porta 9222 em modo anexar, na aba do usuário. Eliminar o 9333 do código, parar de abrir aba nova (`ctx.new_page()`) e de lançar Chrome (`abrir-flow`).
* [ ] Objetivo 6 (Backlog): corrigir o BL-03 de `docs/backlog/BACKLOG_VIDEO_ANIMADO.md`, porque os cortes 9:16 já existem.
* [ ] Objetivo 7 (Molde universal de pré-voo): criar o molde genérico de pré-voo (pacote `internal/prevoo`, sem dependência de vídeo) com leitura de `requisitos`, orçamento de 300 ms, Stop-Gate [1][2][0], SO injetável e agregador. Os pré-voos de vídeo usam o molde. O molde entra no escopo por decisão do usuário em 2026-11-28, porque não existia. Ele é o primeiro ticket (T00) e bloqueia os demais.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ O motor de render (`motor-local/`): não muda.
* ⛔ Estilo palito (BL-02) e estilo bebê (BL-01).
* ⛔ O Macroprocesso de criação de canal (nome, logo, banner e descrições por rede): backlog em `docs/backlog/BACKLOG_MACRO_CANAL.md`. O kit de canal sai do escopo da vitrine.
* ⛔ A autonomia por graduação de Stop-Gates humanos em mecânicos: backlog em `docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md`.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/aidd-spec` | Elaborar a especificação formal com critérios BDD. |
| `PECA-02` | `unit_task` | Código de produção | Implementação da lógica via TDD Red-Green. |
| `PECA-03` | `script` | `go test ./...` | Regressão mecânica e integridade. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`
* **Nível de Risco & Blast Radius:** médio. Toca `internal/video/*`, `internal/cli/video_*`, `internal/browser`, `processos/legoloop-video-*`, `skills/legoloop-video-*` e `docs/`. Não toca o motor de render.
* **Política de Privacidade & Orçamento Cognitivo:** o pré-voo não lê chaves nem senhas. A instalação só ocorre com autorização humana explícita.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** os 14 Processos passam no `legoloop validate`, cada pré-voo passa no teste de 300 ms e os comandos atuais dos 4 compostos seguem funcionando.
* **Restrições Inegociáveis:**
  * Zero stubs.
  * Lei #15 (um termo por significado).
  * Pré-voo em até 300 ms, local, silencioso quando tudo está certo.
  * Idempotência e isolamento por Processo.
  * Stop-Gate humano antes de qualquer instalação.
  * Validação híbrida: scripts mais Stop-Gate humano.
  * Três vias (CLI, agentes, Studio) e três sistemas (Windows, Linux, macOS).
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** (1) o molde universal de pré-voo não existe e esta iniciativa o cria (Objetivo 7, ticket T00); (2) o código de vídeo atual já compila nos três sistemas (provado em 2026-11-28: `GOOS=linux go build` e `GOOS=darwin go build` sobre `internal/video`, `internal/browser` e `internal/cli`, sem erro).
* **Riscos e Perguntas em Aberto:** o custo de canonizar 14 Processos (cobertura, `fechar` e `upgrade` por Processo) precisa de estimativa na SPEC.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Zero stubs e zero mocks provisórios; cobertura mantida (>= 95% nos pacotes de vídeo). | Suíte verde e busca por stubs vazia | `go test -count=1 ./...` com exit code 0 |
| 2 | Os 14 Processos e os 4 compostos passam na validação. | Validação do DAG de cada Processo | `legoloop validate processos/<processo>/pipeline.dag.json` |
| 3 | Cada pré-voo termina em até 300 ms. | Teste que falha se estourar | `go test` do pré-voo de cada Processo |
| 4 | Pré-voo silencioso com tudo certo e com Stop-Gate [1][2][0] quando falta algo, em cada sistema. | Teste com SO injetado | `go test` com detecção e instalador simulados por SO |
| 5 | O código compila para os três sistemas. | Compilação cruzada | `GOOS=linux go vet ./...` e `GOOS=darwin go vet ./...` |
| 6 | Os comandos atuais dos 4 compostos seguem funcionando. | Teste de regressão | `legoloop video-roteiro executar`, `video-ativos executar`, `video-render executar`, `video-distribuicao publicar` |
| 7 | O 9333 sai do código e o driver não abre aba nem Chrome. | Busca e teste | `grep -rnw 9333 internal` sem resultado; teste do driver sem `new_page` |
| 9 | O molde universal de pré-voo existe e os pré-voos de vídeo o usam. | Teste do pacote e busca de import | `go test ./internal/prevoo/...`; `grep -rn internal/video internal/prevoo` sem resultado |
| 8 | Os 14 Processos funcionam nas 3 vias. | Execução por CLI, agente e Studio | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-11-28_SPEC_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md`](../specs/2026-11-28_SPEC_ELEVAR_ETAPAS_A_PROCESSOS_NO_L.md)
* **Gate de Transição:** esta INTENT só é aprovada após a validação humana explícita (Stop-Gate 01), antes de qualquer linha de especificação.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**
*A intensão consolidada atende à sua expectativa? As 15 lacunas estão fechadas em `docs/intents/LACUNAS_INTENT.md`.*
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
