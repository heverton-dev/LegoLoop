---
id: INTENT-intv_1796223611279646600
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTERVIEW-intv_1796223611279646600]
covers: [Q1, Q2, Q3]
---

# 🎯 INTENT: Evolucao de Fluxo, Gateway, Estado Unico e Painel Ao Vivo no LegoLoop.

> **Status:** APPROVED (Stop-Gate 01 aprovado pelo operador via A2UI sess_3 em 2026-12-02)  
> **Data:** 2026-12-02  
> **Autor:** Antigravity AI + Usuário (via Entrevista Socrática Addy Osmani)  
> **Alvo:** A definir na SPEC  
> **Sessão:** intv_1796223611279646600  
> **Confiança da Entrevista:** 95% (mínimo de 95% para sair de DRAFT)  
> **Template:** TEMPLATE_INTENT.md v2.2.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Evolucao de Fluxo, Gateway, Estado Unico e Painel Ao Vivo no LegoLoop. Consolidar as seis melhorias levantadas na auditoria: (1) via expressa oficial para micro-mudancas mantendo testes e gates; (2) padronizacao do despacho de executores atras de gateway unico; (3) estado unico entre JSON da DAG e progresso vivo; (4) descomplicacao da governanca via pre-voo deterministico enxuto; (5) painel unico em tempo real agnostico de harness, LLM e SO com visualizacao colorida via A2UI e alerta sonoro para Stop-Gates; (6) calibracao de roteamento e fallback por telemetria real.
* **Quem Sofre:** Quem opera o LegoLoop: desenvolvedores e operadores que executam fluxos, fazem micro-mudanças e acompanham Stop-Gates e progresso no painel. Você não definiu personas explícitas, então deduzi este campo da auditoria.
* **O Porquê:** Consolidar as seis melhorias levantadas na auditoria em uma única iniciativa coerente.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Conforme a ideia inicial da entrevista (ver O Problema Real).
  * **Amanhã:** Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop, consolidando as seis melhorias da auditoria: 1. Via expressa oficial: vale só para demandas de natureza micro ou nano, com no máximo 3 arquivos alvo. Mantém obrigatórios `go test`, `go vet`, `funclen`, `gofmt` e zero stubs. 2. Gateway único: o despacho de executores é padronizado atrás de um gateway, via protocolo unificado com telemetria Harness/Via/Notes (`runner.go:41-43`). 3. Estado único: o JSON da DAG e o progresso vivo passam a compartilhar um único estado. 4. Pré-voo enxuto: a governança fica mais simples, com pré-voo determinístico de regras. 5. Painel único em tempo real: agnóstico de harness, LLM e SO, com visualização colorida via A2UI e alerta sonoro para Stop-Gates. 6. Calibração de roteamento e fallback: guiada por telemetria real e histórico. O fallback e a calibração são acionados por erro de executor, HTTP 429/quota, timeout excedido ou falha repetida de gate em runtime (campo Notes em `runner.go:43`).

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop, consolidando as seis melhorias da auditoria: 1. Via expressa oficial: vale só para demandas de natureza micro ou nano, com no máximo 3 arquivos alvo. Mantém obrigatórios `go test`, `go vet`, `funclen`, `gofmt` e zero stubs. 2. Gateway único: o despacho de executores é padronizado atrás de um gateway, via protocolo unificado com telemetria Harness/Via/Notes (`runner.go:41-43`). 3. Estado único: o JSON da DAG e o progresso vivo passam a compartilhar um único estado. 4. Pré-voo enxuto: a governança fica mais simples, com pré-voo determinístico de regras. 5. Painel único em tempo real: agnóstico de harness, LLM e SO, com visualização colorida via A2UI e alerta sonoro para Stop-Gates. 6. Calibração de roteamento e fallback: guiada por telemetria real e histórico. O fallback e a calibração são acionados por erro de executor, HTTP 429/quota, timeout excedido ou falha repetida de gate em runtime (campo Notes em `runner.go:43`).
* [ ] Objetivo 2: critérios de sucesso:
  * A via expressa rejeita demandas que não sejam micro/nano ou que tenham mais de 3 arquivos alvo, e exige `go test`, `go vet`, `funclen`, `gofmt` e zero stubs.
  * Todo despacho de executor passa pelo gateway único, com telemetria Harness/Via/Notes.
  * Existe uma única fonte de estado para DAG e progresso vivo.
  * O painel exibe o estado em tempo real, com cores via A2UI e alerta sonoro ao ocorrer um Stop-Gate, sem depender de harness, LLM ou SO.
  * Os quatro gatilhos (erro de executor, HTTP 429/quota, timeout, falha repetida de gate) acionam o fallback e a calibração por histórico.
  * Cobertura de testes ≥ 95%.
* [ ] Objetivo 3 (EMENDA 2026-12-02): Evoluir a superfície A2UI de espera e envio com: (a) `LegoLogStream` ao vivo e estilizado dentro do modal/painel de espera com altura vertical ampliada para feedback contínuo durante subprocessos e LLM; (b) trava imediata anti-duplo-clique nos botões de envio/Stop-Gate até o próximo evento SSE de retorno.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Qualquer alteração em arquivos da iniciativa SX ou em apps e código da suite Studio em SX.
* ⛔ Não acoplaremos A2UI dentro de renderizações fechadas de chats proprietários de harnesses externos (a interface portátil permanece A2UI web SSE + TUI terminal).

---

## 3. Mapeamento Preliminar de Peças
Identificação das Skills que o futuro Processo precisará acionar. Tipos permitidos: os tipos de nó do DAG e do ROUTE, descritos no README, seção 6.

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/aidd-spec` | Elaborar a especificação formal com critérios BDD. |
| `PECA-02` | `unit_task` | Código de produção | Implementação da lógica via TDD Red-Green. |
| `PECA-03` | `script` | `go test ./...` | Regressão mecânica e integridade. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`  
  *(Define como este Processo acordará no dia a dia quando estiver construído.)*
* **Nível de Risco & Blast Radius:** A definir no Stop-Gate 01
* **Política de Privacidade & Orçamento Cognitivo:** A definir no Stop-Gate 01
* **Contrato de Evidência Factual (Definition of Done Visual/Real):**
  * A via expressa rejeita demandas que não sejam micro/nano ou que tenham mais de 3 arquivos alvo, e exige `go test`, `go vet`, `funclen`, `gofmt` e zero stubs.
  * Todo despacho de executor passa pelo gateway único, com telemetria Harness/Via/Notes.
  * Existe uma única fonte de estado para DAG e progresso vivo.
  * O painel exibe o estado em tempo real, com cores via A2UI e alerta sonoro ao ocorrer um Stop-Gate, sem depender de harness, LLM ou SO.
  * Os quatro gatilhos (erro de executor, HTTP 429/quota, timeout, falha repetida de gate) acionam o fallback e a calibração por histórico.
  * Cobertura de testes ≥ 95%.
  * Emenda 2026-12-02: modal A2UI de espera exibe `LegoLogStream` ao vivo estilizado com altura vertical ampliada e trava anti-duplo-clique nos botões até o retorno SSE.
* **Restrições Inegociáveis:**
  * Zero stubs.
  * Cobertura ≥ 95%.
  * `funclen` ≤ 35 linhas (`AGENTS.md:23`).
  * Isolamento total da iniciativa SX em curso.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** Nenhuma premissa registrada na entrevista.
* **Riscos e Perguntas em Aberto:** Confiança de 95%: as lacunas restantes devem ser tratadas no Stop-Gate 01.

---

## 5. Critérios de Sucesso de Alto Nível
Cada critério precisa ter uma forma mecânica de prova.

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test ./...` com exit code 0 |
| 2 | Cobertura de testes mantida ou expandida (TDD Red-Green). | Teste novo falhando antes do código | Relatório de testes do ticket |
| 3 | (1) A via expressa rejeita demandas que não sejam micro/nano ou que tenham mais de 3 arquivos alvo, e exige `go test`, `go vet`, `funclen`, `gofmt` e zero stubs. (2) Todo despacho de executor passa pelo gateway único, com telemetria Harness/Via/Notes. (3) Existe uma única fonte de estado para DAG e progresso vivo. (4) O painel exibe o estado em tempo real, com cores via A2UI e alerta sonoro ao ocorrer um Stop-Gate, sem depender de harness, LLM ou SO. (5) Os quatro gatilhos (erro de executor, HTTP 429/quota, timeout, falha repetida de gate) acionam o fallback e a calibração por histórico. (6) Cobertura de testes ≥ 95%. | Critério de sucesso acordado na entrevista | A definir na SPEC como `AC-XX` binário |
| 4 | Emenda 2026-12-02: A2UI exibe `LegoLogStream` ao vivo estilizado na espera com altura ampliada e trava anti-duplo-clique imediata após envio até o próximo SSE. | Critério da emenda aprovada | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md`](../specs/2026-12-02_SPEC_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (*Gate Humano*) no chat e com confiança da entrevista ≥ 95%, antes de qualquer linha de especificação ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 95% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
