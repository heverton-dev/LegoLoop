---
id: INTENT-STUDIO-ARCHITECT
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: []
covers: [Q1, Q2, Q3, Q4]
---

# INTENT: Processo Canonizado legoloop-studio-architect

> **Status:** DRAFT (aguarda Stop-Gate 01)
> **Data:** 2026-12-02
> **Iniciativa:** Canonizar a skill externa `studio-apps-go-architect` v8.0 como Processo do LegoLoop
> **Origem:** `C:\Users\trcnologia\Downloads\studio-apps-go-architect.zip` (SKILL.md, 5 módulos em `references/`, 5 arquivos em `templates/`)
> **Alvo:** `processos/legoloop-studio-architect/`, `skills/legoloop-studio-architect/`, `internal/studioarchitect`, `internal/cli`
> **Entrevista:** feita no chat de 2026-12-02 (clarificação do `legoloop fabricar` não convergiu; 4 execuções, 85% de confiança)
> **Template:** TEMPLATE_INTENT.md v2.0.0

---

## 1. Contexto e Motivação
* **O Problema Real:** A skill `studio-apps-go-architect` vive fora do cofre. Ela descreve 5 etapas AIDD, mas não tem DAG, gates executáveis nem registro no LegoLoop. Cada agente a segue de forma diferente.
* **Quem Sofre:** O operador da Suíte Studio, ao criar, evoluir ou refatorar apps em Go.
* **O Porquê:** Transformar a skill em Processo com nós, gates binários e anticorpos. O resultado fica auditável e repetível.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Texto livre em 5 etapas. O Quality Gate depende de o agente lembrar de cada comando.
  * **Amanhã:** `legoloop studio-architect` executa o Processo com 5 nós. Os nós 1, 3 e 5 são determinísticos (Go). Os nós 2 e 4 usam LLM.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo
* [ ] Objetivo 1: **Nó n01 (determinístico):** classificar o porte. O operador declara o porte (Micro, Médio/Desktop, Macro ou Refatoração Legada). O porte decide o motor: Tier 1 JSON, Tier 2 SQLite WAL, Tier 3 PostgreSQL (`references/go-vsa-architecture.md:108-112`).
* [ ] Objetivo 2: **Nó n02 (LLM + Stop-Gate humano):** especificar antes de codificar. Saída: árvore VSA, entidades, persistência, rotas e `studio-app.json`. Pausa `[1] seguir | [2] personalizar | [0] cancelar`.
* [ ] Objetivo 3: **Nó n03 (determinístico):** copiar e parametrizar os 5 templates (`AGENTS.md`, `arch_test.go`, `docker-stack.yml`, `studio-app.json`, `tokens.css`).
* [ ] Objetivo 4: **Nó n04 (LLM):** implementar uma fatia vertical por vez, com `go vet` e `go test -race`.
* [ ] Objetivo 5: **Nó n05 (determinístico):** Quality Gate binário em Go e empacotamento de `studio-<palavra>.zip`.
* [ ] Objetivo 6 (EMENDA 2026-12-02): Manter as 44 linhas do catálogo `AC-*` como regras em `references/antibodies-and-gates.md`, sem conversão. O `anticorpos.json` do Processo guarda erros aprendidos (`legoloop anticorpos registrar`) e começa vazio. Motivo: o esquema `anticorpos.v1` tem erro, causa e antídoto por pacote, e o catálogo do zip tem regra por ID (`processos/legoloop-kraften-deploy/anticorpos.json`).
* [ ] Objetivo 7: Manter os 5 módulos de referência como carga lazy, com carga por etapa.

### O que NÃO ESTÁ no Escopo
* Não substituir nem fundir `legoloop-studio-creator`, `legoloop-studio-deploy` ou `legoloop-studio-discovery`. O `studio-creator` só consome a saída, como base do arquivo `--mestre`.
* Não gerar o código de um app real neste ticket. Este ticket entrega o Processo.
* Não apagar nem alterar o alias `kraften-deploy`.
* Não adicionar dependência externa ao `go.mod` além da stdlib.
* Não fazer commit sem pedido do operador.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/legoloop-studio-architect` | Contrato operacional, módulos `references/` e `templates/`. |
| `PECA-02` | `unit_no` | `internal/studioarchitect` | Motor Go dos nós n01, n03 e n05. |
| `PECA-03` | `unit_no` | `internal/cli` | Subcomando `legoloop studio-architect`. |
| `PECA-04` | `script` | `go test -count=1 ./...` | Regressão hermética, cobertura >= 95%. |
| `PECA-05` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho:** `manual` via CLI ou via DAG `processos/legoloop-studio-architect/pipeline.dag.json`.
* **Nível de Risco:** Baixo. O Processo só escreve em pasta de projeto e não toca VPS, Cloudflare nem GitHub.
* **Orçamento Cognitivo:** LLM só nos nós n02 e n04. Os outros 3 nós têm zero chamada LLM.
* **Nome:** `legoloop-studio-architect`, no padrão dos irmãos `studio-discovery`, `studio-creator` e `studio-deploy`. O prefixo `studio-<palavra>` do zip nomeia apps, não Processos.
* **Taxonomia:** termos canônicos da Lei #15 (`AGENTS.md:27`).
* **Contrato de Evidência:** `legoloop validate` com exit 0 no DAG, `go test -count=1 -cover` >= 95% em `internal/studioarchitect`, `go vet` limpo.
* **Premissas (a confirmar no Stop-Gate 01):**
  1. O operador declara o porte; o Processo não adivinha o porte.
  2. O Quality Gate do n05 roda 100% em Go, sem depender de shell (`AC-GATE-001`).
  3. Os `AC-*` do zip entram como anticorpos do Processo, sem edição de conteúdo.
* **Riscos e Perguntas em Aberto:**
  1. Os `AC-*` do zip podem colidir com anticorpos já existentes no LegoLoop (`AC-PROC-002/003` e `AC-UI-001/002/003` aparecem no `CLAUDE.md` global). A SPEC deve checar duplicidade.
  2. O n05 usa `govulncheck`, que pode faltar no ambiente. A SPEC deve definir o comportamento (falhar ou dispensar com aviso).

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | DAG válido com 5 nós, 3 determinísticos e 2 com LLM. | Validação estrutural | `legoloop validate processos/legoloop-studio-architect/pipeline.dag.json` (exit 0) |
| 2 | Nós n01, n03 e n05 cobertos por testes herméticos. | Cobertura | `go test -count=1 -cover ./internal/studioarchitect/...` (>= 95%) |
| 3 | Skill e Processo registrados no cofre e nos harnesses. | Fechamento canônico | `legoloop fechar legoloop-studio-architect` |
| 4 | 44 linhas `AC-*` preservadas em `references/antibodies-and-gates.md` e `legoloop anticorpos status` com exit 0. | Contagem | `grep -c '^| \*\*AC-'` (44) e `legoloop anticorpos status legoloop-studio-architect` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/specs/2026-12-02_SPEC_STUDIO_ARCHITECT.md`
* **Gate de Transição:** Esta INTENT só vale após aprovação humana explícita (Stop-Gate 01).

---

**STOP-GATE 01 DE AUDITORIA HUMANA:**
*A intenção para `legoloop-studio-architect` (5 nós, 3 determinísticos e 2 com LLM, porte declarado pelo operador) atende à sua expectativa?*
