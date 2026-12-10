---
id: INTENT-adequacao-dag-v5-fase-1
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, SPEC-adequacao-dag-v5]
covers: [Q1]
---

# 🎯 INTENT: Fase 1 da adequação do LegoLoop à DAG IR-First v5 (contrato e validador em Go)

> **Status:** Aprovada (Stop-Gate 01, 2026-12-10; P1, P2 e P3 aceitas)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code (sessão com o usuário)  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 1  
> **Alvo:** `internal/dag/v5/` (pacote novo, ao lado de `oraculo/`), `internal/dag/v5/testdata/`, `internal/dag/parse.go` (só o ponto de entrada do major 5, no último épico)  
> **Sessão:** 6006bf89-2228-4d8e-bd8f-a5e0ed36f30f  
> **Confiança da Entrevista:** não se aplica. Não houve entrevista; a origem é o REPORT `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seções 8, 13, 14, 16 e 17) e o REPORT da Fase 0 `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-fase-0.md`.  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** a Fase 0 congelou o oráculo v5.3 (4 arquivos com sha256 verificado), mas o LegoLoop ainda não lê nem valida um DAG de major 5. O `dag.Parse` rejeita o documento em 5 pontos (`internal/dag/parse.go:78`, `DisallowUnknownFields`, entre outros; REPORT, Seção 3). O único validador v5 existe em Python, e ele cai com traceback em 5 casos e aprova 6 casos malformados (REPORT, Seção 17, lacunas L8 e L9).
* **Quem Sofre:** o gerador de DAG v5 (Fase 2), o `fechar` (Fase 4) e a migração dos 152 DAGs legados (Plano B). Todos precisam de um validador que rode dentro do binário Go, sem Python, sem dependência nova e sem pânico.
* **O Porquê:** a decisão D5 manda portar só o validador. O ajuste AJ1 manda separar paridade com o Python de endurecimento próprio. O ajuste AJ2 manda validar o fluxo de contrato por ancestral transitivo.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** o pacote `internal/dag/v5` só tem `oraculo/`. O `go.mod` não tem biblioteca de JSON Schema, e `gate.ValidateJSONSchema` ignora `enum`, `pattern`, `minItems`, `maximum` e `if/then/allOf` (I6). Nenhum DAG de major 5 passa no `dag.Parse`.
  * **Amanhã:** existe um validador Go que decide PASS ou FAIL como o Python nas regras em que o Python está certo (suite `base-v5.3`). Ele corrige as lacunas L1 a L11 (suite `endurecida-go`) e nunca entra em pânico. O `Parse` reconhece major 5 e delega a ele. Os 152 DAGs legados continuam parseando sem mudança.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1 (A1.1): structs do documento v5.3 em `internal/dag/v5` (`Document`, `Node`, `Cluster`, `Contract`, `RuntimePolicy`), com `legacy_id`, `subprocess_call`, `mcp_call` e `runtime_execution_policy.trigger`.
* [ ] Objetivo 2 (A1.2, A1.2b): validador Go com as regras A1 a A6 do `mandatory-rules.md`, incluindo o fluxo de contrato transitivo, e códigos de erro estáveis `ErrV5A1` a `ErrV5A6` (I12).
* [ ] Objetivo 3 (A1.3, I7, I8): fixtures negativos versionados em `internal/dag/v5/testdata/` (as 51 mutações do harness) e tabela de testes Go. Duas suites: `base-v5.3` (mesma decisão PASS ou FAIL do Python) e `endurecida-go` (lacunas L1 a L11, só Go).
* [ ] Objetivo 4 (I11): o validador nunca entra em pânico. Teste de fuzz curto (`testing.F`) sobre o documento v5 com mutações aleatórias.
* [ ] Objetivo 5 (I9): oráculo opcional do schema via Python `jsonschema`, só em teste, com `skip` quando o Python faltar.
* [ ] Objetivo 6 (A1.4, D1): o `Parse` detecta `major 5` e delega ao pacote `v5`. O dialeto legado fica intacto. Teste: os 152 DAGs atuais continuam parseando e os 4 JSON do oráculo passam ou falham como esperado.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não implementamos o gerador v5 a partir do `Processo` (Fase 2), SPEC, PLAN e ROUTE v3 (Fase 3), `fabricar` e `fechar` (Fase 4), runtime (Fase 5) nem templates (Fase 6).
* ⛔ Não migramos nenhum DAG legado (Plano B).
* ⛔ Não usamos `gate.ValidateJSONSchema` com o schema v5.3 (I6) e não criamos dependência nova em `go.mod`.
* ⛔ Não editamos os 4 arquivos do oráculo nem `schemas/dag.v5.3.schema.json` (hash fixado na Fase 0).
* ⛔ Não corrigimos as falhas preexistentes do CI (`taxlinter` em `skills/legoloop-mega-pipeline`, `funclen` em `internal/studioapps/iniciar.go`).
* ⛔ Não portamos os demais scripts Python do repositório (D5).
* ⛔ Sem refatorações oportunistas fora do `Alvo`. Sem commit nem push sem pedido do usuário.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | Go (`internal/dag/v5`) | Structs e decodificador tolerante a JSON incompleto (Red, depois Green). |
| `PECA-02` | `unit_no` | Go (`internal/dag/v5`) | Regras estruturais (L2, L3, L4, L9) e de contagem (tier, L7), sem biblioteca de schema. |
| `PECA-03` | `unit_no` | Go (`internal/dag/v5`) | Regras semânticas: A1, A2, A3, A5 transitivo, A6, onda, ciclo (Kahn), HITL, remediação. |
| `PECA-04` | `unit_no` | Go (`testdata` e tabela de testes) | 51 fixtures e as duas suites. |
| `PECA-05` | `unit_no` | Go (`testing.F`) e Python `jsonschema` | Fuzz e oráculo opcional do schema. |
| `PECA-06` | `unit_no` | Go (`internal/dag/parse.go`) | Delegação do major 5 e teste dos 152 DAGs legados. |
| `PECA-07` | `script` | `go test`, `go vet`, `gofmt`, `taxlinter`, `funclen`, `espinha verificar` | Regressão e gates mecânicos. |
| `PECA-08` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`.
* **Nível de Risco & Blast Radius:** Médio. Os épicos de pacote novo têm risco baixo. O épico de `Parse` (Objetivo 6) toca `internal/dag/parse.go`, usado em 17 pontos do repositório. Por isso fica no último épico, depois de um Stop-Gate, e só acrescenta um ramo para `major 5`.
* **Política de Privacidade & Orçamento Cognitivo:** nuvem autorizada. Nenhum segredo envolvido.
* **Contrato de Evidência Factual (Definition of Done):** `go test -count=1 ./...` com exit code 0, `go vet ./...`, `gofmt -l .` vazio, `go run ./tools/taxlinter internal/dag/v5` com zero violações, `go run ./tools/funclen internal/dag/v5` limpo, `legoloop espinha verificar` com exit 0, e `git diff --exit-code go.mod go.sum`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  * O oráculo é a v5.3, não a v5.2. A suite que o REPORT chamava `base-v5.2` passa a chamar-se `base-v5.3`.
  * Onde o Python cai ou aprova errado (L1 a L11), a regra correta vem do `mandatory-rules.md` e do schema, e o Go diverge do Python de propósito. Cada divergência fica num caso da suite `endurecida-go`, com o motivo.
  * O código Go novo segue as regras já aprendidas na Fase 0: funções com até 35 linhas, sem variável global mutável (a espinha recusa), sem os termos proibidos pela taxonomia (`fase`, `pipeline`, `loop`, `fluxo`, `task`) em código e comentários, exceto nos 4 arquivos do oráculo.
* **Riscos e Perguntas em Aberto:**
  * **P1:** a delegação no `Parse` (Objetivo 6) entra na Fase 1 ou numa Fase 1b? Sugestão: na Fase 1, no último épico, atrás de Stop-Gate, para a Fase 2 já poder gerar e reler DAG v5.
  * **P2:** o fuzz roda no CI? Sugestão: só as sementes (`f.Add`) rodam no `go test`; a busca aleatória de 30 s roda sob demanda, para não alongar o CI.
  * **P3:** a regra L7 (`micro` exige 3 nós ou mais) deixa 46 DAGs legados sem tier. Sugestão: o validador Go segue o schema v5.3 e reporta `micro` com menos de 3 nós como FAIL só para o dialeto v5. O Plano B decide a migração desses 46.
  * **Risco:** a v5.3 pode ganhar uma v5.4. O teste de hash da Fase 0 bloqueia o uso silencioso.
  * **Risco:** as 51 mutações usam o template v5.3 resolvido com `abcd` no lugar dos marcadores de chaves duplas. O fixture versionado deve gravar esse template resolvido, não o original.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | O validador Go dá a mesma decisão PASS ou FAIL do Python nos casos da suite `base-v5.3`. | Tabela de testes sobre os fixtures | `go test -count=1 -run TestSuiteBase ./internal/dag/v5/...` |
| 2 | O validador Go reprova os casos das lacunas L1 a L11 que o Python aprova ou em que cai. | Tabela de testes da suite `endurecida-go` | `go test -count=1 -run TestSuiteEndurecida ./internal/dag/v5/...` |
| 3 | O validador nunca entra em pânico. | Fuzz com sementes | `go test -count=1 -run FuzzValidar ./internal/dag/v5/...` |
| 4 | O fluxo de contrato é transitivo (pai+avô passa; contrato de descendente falha). | Casos A5 | Os casos `A5_*` das duas suites |
| 5 | O template v5.3 resolvido passa no validador Go e no Python. | Teste de paridade com `skip` sem Python | `go test -count=1 -run TestTemplateResolvido ./internal/dag/v5/...` |
| 6 | Os 152 DAGs legados continuam parseando e o `Parse` reconhece major 5. | Teste de regressão sobre `processos/` e `docs/dags/` | `go test -count=1 ./internal/dag/...` |
| 7 | Sem dependência nova e sem regressão global. | Diff vazio e suíte verde | `git diff --exit-code go.mod go.sum` e `go test -count=1 ./...` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-1.md` (ainda não existe; nasce depois da aprovação desta INTENT).
* **Gate de Transição:** esta INTENT só vale após a validação humana explícita (Stop-Gate) no chat.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada (sem entrevista; origem nos REPORTs da adequação) atende à sua expectativa? Responda também P1, P2 e P3 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, a SPEC da Fase 1 pode ser escrita.*
