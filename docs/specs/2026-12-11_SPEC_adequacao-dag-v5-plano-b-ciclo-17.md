---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-17
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-17]
covers: [AC-F01.1, AC-F02.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 17 (vigia de escrita do porteiro)

> Status: APPROVED em 2026-12-11.
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-17.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-17.md)
> Consome: INTENT APPROVED (P1 a P6) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 17

## 1. Regras fixas

- Nenhum DAG, schema, oráculo ou baseline muda.
- O campo novo do estado usa `omitempty`, e o estado antigo continua válido.
- Sem commit e sem push.

## 2. Decisões

- D1 `Execucao` ganha `Artefatos map[string]string` (`json:"artefatos,omitempty"`). `Iniciar` o preenche só com nós agênticos que declaram `artifact_path`.
- D2 `runtimev5.EscritaBarrada(dir, caminho string) (string, error)` devolve `execução:nó (estado)` do primeiro nó não aberto cujo artefato casa com o caminho, ou vazio. O arquivo `internal/runtimev5/vigia.go` abriga a função.
- D3 `internal/runtimev5/guarda.go` passa a usar a leitura comum `execucoesEm(dir)`.
- D4 `internal/cli/dag_vigia.go` implementa `cmdDagVigiar`. `cmdDagExecutar` despacha `guardar` e `vigiar` por um auxiliar.
- D5 O hook `PreToolUse` com `matcher` `Write|Edit|MultiEdit` chama `dag executar vigiar --dir "$CLAUDE_PROJECT_DIR"`.

## 3. Critérios de aceite

- AC-F01.1 O AC-1 da INTENT passa em teste de `runtimev5`.
- AC-F02.1 Os AC-2 e AC-3 da INTENT passam em teste do comando.
- AC-NF.1 Prova final (AC-4 da INTENT).

## 4. Tickets previstos

- TICK-01.1 Estado com artefatos e `EscritaBarrada` (D1, D2, D3).
- TICK-02.1 Pedido `vigiar` e gancho (D4, D5).
- TICK-03.1 Prova final.
- TICK-04.1 REPORT.
