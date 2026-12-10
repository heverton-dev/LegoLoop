---
id: INTENT-adequacao-dag-v5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2]
covers: [Q1]
---

# 🎯 INTENT: Fase 0 da adequação do LegoLoop à DAG IR-First v5 (decisões e oráculo)

> **Status:** Aprovada (Stop-Gate 01, 2026-12-10)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code (sessão com o usuário)  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 0  
> **Alvo:** `docs/intents`, `docs/specs`, `internal/dag/v5/oraculo/`, `schemas/dag.v5.3.schema.json`  
> **Sessão:** 6006bf89-2228-4d8e-bd8f-a5e0ed36f30f  
> **Confiança da Entrevista:** não se aplica. Não houve entrevista; a origem é o REPORT `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (16 seções). Por isso o status fica DRAFT até a aprovação humana explícita.  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** o LegoLoop não executa uma DAG v5. O `dag.Parse` falha em 5 pontos independentes (REPORT, Seção 3): `DisallowUnknownFields` (`internal/dag/parse.go:78`), `majorVersion` só aceita 1 e 2, `name` obrigatório, nó sem `type` e nó sem `output` e `routing`.
* **Quem Sofre:** a criação de novas DAGs e a refatoração de 152 DAGs legados (1209 nós). Sem um oráculo fixo e sem decisões aprovadas, cada fase seguinte decide sozinha e diverge.
* **O Porquê:** a v5 traz contexto hermético, contratos IR versionados, orçamento de tokens por nó e ondas calculadas. O agente externo entregou a Tríade v5.3 (validador, schema, regras, template). Ela corrige A1-A6 da v5.2 e inclui D4 e D6, mas o validador tem 6 lacunas provadas (REPORT, Seção 14).
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** os 4 arquivos da v5.3 vivem fora do repositório, em `Desktop/OUTROS/2026-12-10/DAG--v5.0`. As decisões D1-D7 e os 3 ajustes do parecer externo estão só no REPORT.
  * **Amanhã:** os 4 arquivos estão congelados no repositório com sha256 verificado por teste. As decisões estão aprovadas numa SPEC datada. Nenhum código de parser ou runtime mudou.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: congelar o oráculo v5.3 em `internal/dag/v5/oraculo/` com teste que falha se um byte mudar.
* [ ] Objetivo 2: registrar D1-D7, os 3 ajustes do parecer (AJ1-AJ3), as lacunas L1-L7 e as inclusões I1-I5 na SPEC, para aprovação humana.
* [ ] Objetivo 3: provar que a Fase 0 não alterou o parser nem o runtime.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Não implementaremos o validador Go (é a Fase 1), nem o gerador (Fase 2), nem migraremos legados (Plano B).
* ⛔ Não portaremos os demais scripts Python do repositório. Só o validador entra no plano (D5).
* ⛔ Não haverá commit nem push sem pedido do usuário.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `script` | `sha256sum` sobre os 4 arquivos de origem | Provar que a origem é a mesma versão aceita no REPORT, Seção 14. |
| `PECA-02` | `unit_no` | Go (`internal/dag/v5/oraculo`) | Teste de hash escrito antes (Red), depois a cópia dos arquivos (Green). |
| `PECA-03` | `script` | `go test ./...` | Regressão mecânica e integridade. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5), pois entra Go novo. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`.
* **Nível de Risco & Blast Radius:** Baixo (workspace local). Só entram arquivos novos; `parse.go`, `v2.go` e o runtime ficam intactos.
* **Política de Privacidade & Orçamento Cognitivo:** nuvem autorizada. Nenhum dado sensível nem segredo envolvido.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** `go test -count=1 ./internal/dag/...` com exit code 0, mais `git diff --exit-code internal/dag/parse.go internal/dag/v2.go` vazio, mais `git status --porcelain` listando só os caminhos do `Alvo`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  * A v5.3 serve de oráculo de paridade só onde o validador Python é completo (REPORT, Seção 13.2 e Seção 14).
  * Uma única fonte de origem: `Desktop/OUTROS/2026-12-10/DAG--v5.0` (4 arquivos com sha256 gravado).
  * O nome do arquivo `mandatory-rules.md` (plural) da v5.3 substitui o `mandatory-rule.md` da v5.2.
* **Riscos e Perguntas em Aberto:**
  * O agente externo pode publicar uma v5.4. O teste de hash bloqueia o uso silencioso e exige novo aceite.
  * As lacunas L1-L7 do validador seguem para a suíte `endurecida-go` da Fase 1. Não esperam correção na origem.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Os 4 arquivos da v5.3 estão no repositório com o sha256 do REPORT, Seção 14. | Teste de hash verde | `go test -count=1 ./internal/dag/v5/oraculo/` com exit code 0 |
| 2 | O teste falha quando um byte do oráculo muda (TDD Red-Green). | Teste com diretório temporário alterado | O mesmo comando, caso `AC-E01.2` |
| 3 | D1-D7, AJ1-AJ3, L1-L7 e I1-I5 estão registrados na SPEC. | Contagem de linhas por `grep -c` | Comandos do `AC-E02.1` a `AC-E02.3` |
| 4 | O parser e o runtime ficaram intactos. | Diff vazio e suíte verde | `git diff --exit-code internal/dag/parse.go internal/dag/v2.go` e `go test -count=1 ./internal/dag/...` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md`](../specs/2026-12-10_SPEC_adequacao-dag-v5.md)
* **Gate de Transição:** esta INTENT só é considerada aprovada após a validação humana explícita (Stop-Gate) no chat. A SPEC já existe em DRAFT por pedido do usuário e não vale até a aprovação.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada (sem entrevista; origem no REPORT de 16 seções) atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, a SPEC deixa o status DRAFT.*
