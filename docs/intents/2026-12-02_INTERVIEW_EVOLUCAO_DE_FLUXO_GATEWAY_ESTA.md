---
id: INTERVIEW-intv_1796223611279646600
status: COMPLETED
date: 2026-12-02
schema_version: 2
upstream: []
covers: [Q1, Q2, Q3]
---

# INTERVIEW: Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop

> **Protocolo:** uma pergunta por vez, em prosa, via Interface A2UI (`sess_3`). A entrevista concluiu com confiança de 95%.  
> **Confiança final:** 95%  
> **Iniciativa:** Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop (`intv_1796223611279646600`)  
> **Template:** TEMPLATE_INTERVIEW.md v2.3.0

## 1. Respostas

| ID | Pergunta | Fatos | Decisão do usuário |
| :--- | :--- | :--- | :--- |
| Q1 | Na via expressa oficial para micro-mudanças, quais critérios exatos devem liberar essa rota rápida e quais Gates obrigatórios continuam travando a entrega? | F1, F2 | Permitir via expressa apenas para demandas de natureza `micro` ou `nano` com no máximo 3 arquivos alvo, mantendo obrigatórios `go test`, `go vet`, `funclen`, `gofmt` e zero stubs. |
| Q2 | No despacho unificado via gateway, na visibilidade ao vivo (cores/A2UI e som no Stop-Gate agnóstico de harness/LLM/SO) e nos limites frente à iniciativa `SX`, quais são os critérios obrigatórios e o que fica fora de escopo? | F3, F4, F5 | Obrigatório: despacho via protocolo unificado com telemetria `Harness`/`Via`/`Notes`, painel em tempo real agnóstico de harness/LLM/SO com cores e alerta sonoro para Stop-Gates via A2UI, estado único DAG+Progresso e pré-voo enxuto. Isolar totalmente da iniciativa `SX` e manter cobertura >= 95%. |
| Q3 | Quais sinais de falha em runtime devem acionar o fallback automático e calibrar o histórico de roteamento, e confirma manter `funclen` <= 35 linhas e `SX` fora de escopo? | F2, F3, F6 | Acionar fallback e calibração por histórico quando houver erro de executor, HTTP 429/quota, timeout excedido ou falha repetida de Gate em runtime (`Notes` em `runner.go:43`), mantendo `funclen` <= 35 linhas e deixando `SX` fora de escopo. |

## 2. Confiança por rodada

| Rodada | Perguntas feitas | Confiança | Motivo da variação |
| :--- | :--- | :--- | :--- |
| 1 | Q1 | 85% | Critérios da via expressa micro definidos; restaram lacunas de escopo, telemetria e painel ao vivo. |
| 2 | Q2 | 92% | Painel real-time A2UI, gateway, pré-voo, estado único e isolamento `SX` definidos; pendente detalhar gatilhos de fallback. |
| 3 | Q3 (+ conclusão `sonnet`) | 95% | Gatilhos de telemetria, limite `funclen <= 35` e `fora_de_escopo` consolidados no Espelho Canônico. |

## 3. Fatos medidos durante a entrevista

| ID | Afirmação | Prova (arquivo:linha ou comando) | Resultado |
| :--- | :--- | :--- | :--- |
| F1 | As regras determinísticas de roteamento sem custo de LLM residem em `internal/triagem`. | `internal/triagem/triagem.go:12-31` | VERIFICADO |
| F2 | A trava `upstream_ok` exige `INTENT` aprovada e o portão por Ticket exige `go test`, `go vet`, `funclen` <= 35 linhas e `gofmt`. | `AGENTS.md:23,33` | VERIFICADO |
| F3 | O runner registra `Harness`, `Via` e descartes de failover em `Notes`. | `internal/runner/runner.go:41-43,74` | VERIFICADO |
| F4 | O despacho por harness externo possui ramificações específicas de CLI e env de gateway (`9router` / `OPENAI_BASE_URL`). | `internal/orchestrix/unit_harness.go:18-63` | VERIFICADO |
| F5 | O pacote `internal/a2ui` já possui superfície de status, timer SSE e catálogo base para painel interativo. | `internal/a2ui/catalog.go:9-21`, `internal/a2ui/timer_status.go:20-42` | VERIFICADO |
| F6 | O JSON da DAG mostra `status: "PENDING"` enquanto o progresso vivo registra `IN_PROGRESS` e `PASSED` para a iniciativa `SX`. | `docs/dags/2026-12-02_DAG_STUDIO_APPS_EXPANSAO.json:640`, `docs/progress/2026-12-02_plan-studio-apps-expansao/progresso.md:16-22` | VERIFICADO |

## 4. Pendências para a SPEC

* Definir contratos de evento sonoro agnóstico de SO e esquema de cores A2UI no pacote `internal/a2ui`.
* Especificar o esquema único de leitura/sincronização entre DAG e `internal/progresso`.
* Definir critérios objetivos de elegibilidade da via expressa `micro`/`nano` em `internal/triagem` e `internal/upstream`.
