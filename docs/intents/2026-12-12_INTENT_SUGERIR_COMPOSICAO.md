---
id: INTENT-SUGERIR-COMPOSICAO
status: APPROVED
date: 2026-12-12
schema_version: 2
upstream: []
covers: [Q1, Q2, Q3]
---

# 🎯 INTENT: Processo `legoloop-sugerir-composicao` (Descoberta, Pontuação e Composição Automática)

> **Status:** APPROVED  
> **Data:** 2026-12-12  
> **Autor:** Usuário + Antigravity  
> **Iniciativa:** I-SUGERIR-COMPOSICAO  
> **Alvo:** `internal/suggest`, `internal/matriz`, `internal/reputation`, `internal/combo`, `internal/listar`, `internal/cli`, `processos/legoloop-sugerir-composicao`  
> **Sessão:** 4881b19b-1452-4c64-a814-8f7d4868f31e  
> **Confiança da Entrevista:** 98%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Hoje o pacote `internal/suggest` sugere apenas vizinhos, gates e scripts isolados por peça, enquanto `legoloop compor` exige que o usuário já saiba quais dois processos quer ligar. Não há um processo que descubra novas composições sinérgicas a partir de todo o acervo do LegoLoop e as execute ponta a ponta.
* **Quem Sofre:** Usuários e construtores de processos no LegoLoop que precisam descobrir combinações eficientes de peças e processos existentes, seja explorando o catálogo inteiro ou buscando um tema específico.
* **O Porquê:** Permitir descoberta ativa de novas composições com nome, propósito, peças envolvidas, nota de 0 a 10 e fabricação/canonização automática transforma o acervo instalado em um motor evolutivo de novos processos.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** O usuário consulta peças avulsas ou precisa imaginar manualmente quais processos combinar antes de rodar `legoloop fabricar` ou `legoloop compor`.
  * **Amanhã:** O usuário executa `legoloop-sugerir-composicao` (modo geral ou direcionado por tema), recebe sugestões ranqueadas (nome, peças, parágrafo único de propósito e resultado, nota 0-10 e custo estimado), escolhe o número desejado e o processo fabrica e canoniza a nova composição automaticamente.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Gerar sugestões de novas composições em dois modos: varredura global do acervo (`geral`) e busca direcionada por tema (`tema`).
* [ ] Objetivo 2: Entregar cada sugestão com nome sugerido, lista de peças/processos envolvidos, explicação em um parágrafo (para que serve e resultado entregue), nota de 0 a 10, estimativa de custo/latência e deduplicação contra o acervo existente.
* [ ] Objetivo 3: Permitir que o usuário escolha uma sugestão pelo número para disparar automaticamente a composição (`fabricar` ou `compor`), canonização (`legoloop-canonizar`) e verificação (`legoloop espinha verificar`).

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON de `suggest` existente sem manter retrocompatibilidade.
* ⛔ Não criaremos dependências externas novas no `go.mod`.
* ⛔ Não executaremos fabricação ou canonização automática sem escolha explícita do usuário (ou flag explícita de aprovação em automação).

---

## 3. Mapeamento Preliminar de Peças
Identificação das Skills e Peças que o futuro Processo precisará acionar.

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | `internal/suggest` + `internal/matriz` | Ler matriz e listar peças/processos filtrados por modo (`geral` ou `tema`). |
| `PECA-02` | `unit_no` | `internal/reputation` + `internal/combo` + `internal/listar` | Validar compatibilidade, deduplicar contra acervo, estimar custo e calcular nota 0-10. |
| `PECA-03` | `unit_no` | `internal/cli` + `internal/fabricar` | Apresentar sugestões numeradas, capturar escolha e disparar fabricação, `legoloop-canonizar` e `espinha verificar`. |
| `PECA-04` | `stop_gate` | `go test -count=1 ./...` + `go build -o bin/legoloop.exe ./cmd/legoloop` | Garantir suíte verde, zero stubs e binário atualizado. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` (CLI `legoloop sugerir-composicao` ou execução do processo `legoloop-sugerir-composicao`).
* **Nível de Risco & Blast Radius:** `Baixo (workspace local)` na etapa de sugestão (somente leitura); `Médio` na etapa de escolha (grava novo processo e executa canonização).
* **Política de Privacidade & Orçamento Cognitivo:** `Teto: modelos Flash/Fast` quando houver síntese textual de propósito; cálculo estrutural e nota 100% determinísticos em Go. Dados sensíveis envolvidos: nenhum.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** Saída JSON e terminal listando sugestões válidas com nota 0-10, nome e peças reais da matriz, além de teste E2E comprovando a escolha disparando fabricação e canonização.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** A matriz (`registry_matrix.json`) já está populada e os processos existentes estão indexados por `internal/listar`.
* **Riscos e Perguntas em Aberto:** Nenhum bloqueio em aberto; personalização de tema e escolha interativa seguem o padrão STE-PT do `internal/ste`.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test -count=1 ./...` com exit code 0 |
| 2 | Sugestões retornam nome, peças reais, 1 parágrafo e nota 0-10 sem duplicar acervo. | Testes unitários determinísticos | `go test -count=1 ./internal/suggest/...` |
| 3 | Escolha de sugestão aciona composição, canonização e verificação da espinha. | Teste de integração/binário | `go test -count=1 ./internal/cli/...` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md`](../specs/2026-12-12_SPEC_SUGERIR_COMPOSICAO.md)
* **Gate de Transição:** Aprovado pelo usuário em conversa (`autorizado!`) em 2026-12-12.
