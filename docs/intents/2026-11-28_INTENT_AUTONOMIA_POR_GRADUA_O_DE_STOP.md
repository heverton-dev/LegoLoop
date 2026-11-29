---
id: INTENT-intv_1795885040202209700
status: APPROVED
date: 2026-11-28
schema_version: 2
upstream: [INTERVIEW-intv_1795885040202209700]
covers: [Q1]
---

# 🎯 INTENT: Autonomia por graduação de Stop-Gates.

> **Status:** APPROVED  
> **Data:** 2026-11-28  
> **Autor:** Antigravity AI + Usuário (via Entrevista Socrática Addy Osmani)  
> **Alvo:** A definir na SPEC  
> **Sessão:** intv_1795885040202209700  
> **Confiança da Entrevista:** 10% (mínimo de 95% para sair de DRAFT)  
> **Template:** TEMPLATE_INTENT.md v2.2.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Autonomia por graduação de Stop-Gates. Na criação e teste os Stop-Gates são humanos; depois da lapidação viram mecânicos, determinísticos e matemáticos, para o Macroprocesso entregar tudo sozinho via CLI, agentes ou Studio. DECISÕES DO USUÁRIO: (1) Critério de graduação: 7 execuções seguidas aprovadas sem correção humana, com o teste mecânico rodando em sombra e concordância com o humano; OU pedido explícito do humano por qualquer via (CLI, agentes, Studio). (2) Persistência: um graduacao.json na pasta do Processo, criado só na primeira execução de um Stop-Gate, só de acréscimo, com contador, resultado em sombra e recibo por Stop-Gate. Não nasce com o Processo. (3) Esse registro alimenta successRuns e totalRuns da pontuação: hoje ScorePiece recebe 0,0 em internal/matriz/generate.go:214 e o histórico está desligado; essa linha precisa mudar. Memória de execução e anticorpos atuais não servem de base. (4) Reversão: o Stop-Gate graduado volta a humano por falha do teste mecânico, mudança no contrato de entrada ou saída do Processo, ou pedido explícito; o contador recomeça do zero. (5) Limite: Stop-Gates de instalação de dependências e de publicação externa (--confirmo-publico) ficam sempre humanos, sem graduação. Dependência: iniciativa Elevar Etapas a Processos (14 Processos). Fora de escopo: motor de agentes LLM, banco relacional, ciclo de fechamento da memória.
* **Quem Sofre:** Desenvolvedores usando CLI, agentes ou Studio do LegoLoop.
* **O Porquê:** Transição de validações humanas para mecânicas determinísticas no Macroprocesso.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Conforme a ideia inicial da entrevista (ver O Problema Real).
  * **Amanhã:** Sistema de graduação de Stop-Gates persistido em `graduacao.json`, alimentando `ScorePiece` em `internal/matriz/generate.go:214`.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Sistema de graduação de Stop-Gates persistido em `graduacao.json`, alimentando `ScorePiece` em `internal/matriz/generate.go:214`.
* [ ] Objetivo 2: critérios de sucesso:
  * 7 execuções seguidas, aprovadas sem correção humana e com 100% de concordância entre o teste mecânico em sombra e o humano, graduam o Stop-Gate; o pedido explícito do humano (CLI, agentes ou Studio) também gradua
  * falha do teste mecânico, mudança no contrato de entrada ou saída do Processo, ou pedido explícito revertem o Stop-Gate para humano, e o contador recomeça do zero
  * os Stop-Gates de instalação de dependências e de publicação externa nunca graduam

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Motor de agentes LLM
* ⛔ banco relacional
* ⛔ ciclo de fechamento da memória.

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
  * 7 execuções em sombra com concordância ou comando explícito graduam o Stop-Gate
  * falhas ou mudança de contrato revertem para humano.
* **Restrições Inegociáveis:**
  * Stop-Gates de dependências e publicação externa (`--confirmo-publico`) sempre humanos; sem banco relacional; sem usar memória de execução/anticorpos atuais.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** Nenhuma premissa registrada na entrevista.
* **Riscos e Perguntas em Aberto:** Confiança de 10%: as lacunas restantes devem ser tratadas no Stop-Gate 01.

---

## 5. Critérios de Sucesso de Alto Nível
Cada critério precisa ter uma forma mecânica de prova.

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test ./...` com exit code 0 |
| 2 | Cobertura de testes mantida ou expandida (TDD Red-Green). | Teste novo falhando antes do código | Relatório de testes do ticket |
| 3 | (1) 7 execuções em sombra com concordância ou comando explícito graduam o Stop-Gate (2) falhas ou mudança de contrato revertem para humano. | Critério de sucesso acordado na entrevista | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md`](../specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (*Gate Humano*) no chat e com confiança da entrevista ≥ 95%, antes de qualquer linha de especificação ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 10% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
