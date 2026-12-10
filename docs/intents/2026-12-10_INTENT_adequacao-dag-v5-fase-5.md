---
id: INTENT-adequacao-dag-v5-fase-5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-4]
covers: [D2, D6]
---

# INTENT: adequação ao DAG v5.3, Fase 5 (runtime, honestidade primeiro)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1" e aceitou as sugestões P1 a P8).
> Origem: REPORT mestre `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seção 8, Fase 5) e REPORT da Fase 4.
> Base: commit `553129a1` (Fase 4 concluída, 14/14 tickets).

## 1. Objetivo

Cada promessa de runtime do DAG v5.3 ganha um contrato testado em Go.
O campo `runtime_binding.status` só vira `implemented` quando o teste de contrato do item está verde.
O que não tiver teste continua `requires_runtime_adapter`, dito com clareza.

## 2. Itens do plano mestre

- A5.1 `wave` e `max_parallel_workers`: conferir `wave` declarado contra a camada real do grafo.
- A5.2 `context_budget` e `llm_tokens_budget=0`: nó determinístico que tente chamar LLM aborta (andon cord).
- A5.2b Contexto hermético: o prompt do nó traz só `ContextIn`, `Inputs`, ferramentas autorizadas e o prompt mínimo. `inherit_parent_history:false` e `allow_full_repo_scan:false` recusam nó que tente o contrário. `max_input_tokens` é respeitado.
- A5.3 Idempotência: chave `sha256(run_id:node_id:contract_version:input_ir_digest)` com cache em SQLite WAL.
- A5.4 HITL com `hash_pinned`: a aprovação grava o sha256 do artefato; mudar o artefato invalida a aprovação.
- A5.5 Circuit breaker e retry exponencial com jitter por nó.
- A5.6 Observabilidade: começar pelo exportador `structured_jsonl_audit_log`; OpenTelemetry só com decisão sobre dependência nova.
- Aceite por item: teste de contrato que prova o comportamento.

## 3. Achados verificados no código

- F1. O runner executa `*dag.DAG` legado (`internal/runner/runner.go:112`, `Run(ctx, d *dag.DAG, ...)`). `dag.Parse` não aceita major 5. Um DAG v5 hoje não roda.
- F2. O gerador marca todo nó com `runtime_binding.status = requires_runtime_adapter` (`internal/processo/v5_montar.go:173`). Mudar isso altera os hashes dos baselines das Fases 2 e 3.
- F3. O validador v5 já lê `wave`, `max_parallel_workers`, `idempotency`, `inherit_parent_history`, `allow_full_repo_scan`, `max_input_tokens` e `hash_pinned` (`internal/dag/v5/documento.go`, `contexto.go`, `governanca.go`). Ele só confere forma. Nenhum desses campos tem efeito em execução. O validador é imutável.
- F4. O orçamento de tokens vive em `internal/runner/token_budget.go` e lê `max_prompt_tokens` de um `dag.Node` legado (`:45`, `:111`). Não existe leitura de `llm_tokens_budget` nem de `max_input_tokens`.
- F5. O `go.mod` tem `modernc.org/sqlite v1.64.0` e não tem OpenTelemetry. A5.3 não exige dependência nova. A5.6 em OTel exigiria.
- F6. `runner/retry.go` tem `ExecuteWithAndon` (retry com SBAR). Não há circuit breaker nem jitter.
- F7. Não existe idempotência nem cache de execução por chave no runner.

## 4. Decisões abertas (cada uma com sugestão)

- P1. Onde mora o runtime v5? Sugestão: novo pacote `internal/runtimev5`, que lê `v5.Document` e traz os contratos como funções pequenas (`ConferirOndas`, `ConferirOrcamento`, `MontarPrompt`, `Chave`, `Aprovar`, `Disjuntor`, `Auditoria`). Não muda `dag.Parse`, `runner.Run` nem o validador. A ligação ao `runner.Run` fica para a Fase 7.
- P2. Como o `implemented` fica honesto sem mexer no gerador? Sugestão: o gerador continua emitindo `requires_runtime_adapter` (baselines intactos). O pacote expõe `runtimev5.Vinculos()`, com o status por contrato e o nome do teste que o prova. Um teste confere que todo `implemented` aponta um teste existente e verde.
- P3. A5.2b hermético: onde testar? Sugestão: em `internal/orchestrix` (`prompt.go`), com histórico pai plantado que não pode aparecer no prompt. A função v5 de `runtimev5` reaproveita o construtor de prompt, sem copiar.
- P4. A5.3 SQLite: usar `modernc.org/sqlite` já presente, banco em `<projeto>/.legoloop/idempotencia.db`, modo WAL. Sugestão: sim, sem dependência nova.
- P5. A5.4 HITL: onde grava a aprovação? Sugestão: arquivo `aprovacoes.json` ao lado do DAG, com sha256 do artefato por nó. Mudar o artefato invalida e exige nova aprovação.
- P6. A5.5: onde entra? Sugestão: `runtimev5.Disjuntor` e `runtimev5.Espera(tentativa, semente)` determinísticos para teste, sem alterar `ExecuteWithAndon`.
- P7. A5.6 OpenTelemetry. Sugestão: não adicionar dependência agora. Entregar `structured_jsonl_audit_log` e registrar OTel como adiado, com motivo (`go.mod` sem OTel, custo alto). Você decide se quer OTel já.
- P8. Ordem e tamanho. Sugestão: um único ciclo com 6 épicos em ordem A5.1, A5.2, A5.2b, A5.3, A5.4, A5.5 e A5.6 (JSONL), um gate humano só no último ticket, como na Fase 4.

## 5. Fora do escopo

- Ligar o runtime v5 ao `runner.Run` e virar o padrão (Fase 7).
- Studio, templates e docs (Fase 6).
- Migração dos legados (Plano B).
- Alterar `dag.Parse`, `internal/dag/v2.go`, `internal/dag/v5` ou o gerador de DAG v5.
- OpenTelemetry (ver P7).

## 6. Riscos

- Prometer `implemented` sem prova: mitigar com P2 (teste que cruza o status com o teste).
- Regressão no runner e no `orchestrix`: mitigar com a suíte atual e com a regra de não editar `runner.Run`.
- SQLite e Windows (arquivo preso em teste): mitigar com `t.TempDir()` e fechamento explícito.
- Testes lentos: `internal/cli` leva cerca de 90 s e `tools/release` até 110 s; rodar em lotes.

## 7. Próximo passo

Após o Stop-Gate 01: gerar SPEC, TICKETS, PLAN, ROUTE e DAG da Fase 5 com `legoloop fabricar plano`, como na Fase 4.
