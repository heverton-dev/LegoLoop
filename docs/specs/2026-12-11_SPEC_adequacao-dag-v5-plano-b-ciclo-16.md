---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-16
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-16]
covers: [AC-F01.1, AC-F02.1, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 16 (guarda de parada do porteiro)

> Status: APPROVED em 2026-12-11 (autorização permanente do usuário).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-16.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-16.md)
> Consome: INTENT APPROVED (P1 a P6) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 16

## 1. Regras fixas

- Nenhum DAG, schema, oráculo ou baseline muda.
- O estado do porteiro não muda de formato.
- Sem commit e sem push.

## 2. Decisões

- D1 `runtimev5.NosAbertos(dir string) ([]string, error)` lê `dir/.legoloop/execucao-*.json` e devolve `execução:nó` de cada nó `aberto`, ordenado. Arquivo ilegível é ignorado. Pasta ausente devolve lista vazia.
- D2 `internal/cli/dag_guarda.go` implementa `cmdDagGuardar`. O `cmdDagExecutar` o despacha antes de ler as flags de DAG, porque `guardar` não usa `--dag` nem `--run`.
- D3 O payload vem da entrada padrão (`d.Stdin`). O campo `stop_hook_active` verdadeiro libera a parada.
- D4 A mensagem de bloqueio usa uma frase por linha e termina com a ordem de rodar `legoloop dag executar concluir`.
- D5 `.claude/settings.local.json` ganha, no `Stop`, o comando `"$CLAUDE_PROJECT_DIR/bin/legoloop.exe" dag executar guardar --dir "$CLAUDE_PROJECT_DIR"`.
- D6 `dagUso` e `porteiroUso` citam `guardar`.

## 3. Critérios de aceite

- AC-F01.1 `NosAbertos` cumpre o AC-1 da INTENT.
- AC-F02.1 `guardar` cumpre os AC-2 e AC-3 da INTENT, em teste do comando.
- AC-F03.1 O gancho cumpre o AC-4 da INTENT, com teste que lê o JSON do arquivo.
- AC-NF.1 Prova final (AC-5 da INTENT).

## 4. Tickets previstos

- TICK-01.1 `NosAbertos` e seus testes (D1).
- TICK-02.1 Pedido `guardar` no comando (D2, D3, D4, D6).
- TICK-03.1 Gancho em `settings.local.json` e teste do JSON (D5).
- TICK-04.1 Prova final.
- TICK-05.1 REPORT.
