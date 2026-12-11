---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-13
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-13]
covers: [AC-F01.1, AC-F02.1, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 13 (comando `dag linters --executar`)

> Status: APPROVED em 2026-12-11 por autorização geral do usuário (execução sem interrupção).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-13.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-13.md)
> Consome: INTENT APPROVED (P1 a P5) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 13

## 1. Regras fixas

- Nenhum arquivo de `processos/`, nenhum baseline e nenhum oráculo muda.
- `ExecutorReal` mantém a assinatura e o comportamento.
- Sem commit e sem push.

## 2. Decisões

- D1 `ExecutorEm(dir, extras)` em `internal/runtimev5/linters.go`, com `rodarComando` compartilhado com `ExecutorReal`.
- D2 `dagExecutar` e `lerNoDoDag` em `internal/cli/dag_executar.go`. `cmdDag` ganha as flags `--executar`, `--dag` e `--no`.
- D3 O texto de uso (`dagUso`) descreve `--executar`, o código de saída e os argumentos extras.
- D4 O verbo `dag` já está em `espinha/registro.json`. Nenhum verbo novo entra.

## 3. Critérios de aceite

- AC-F01.1 `TestExecutorEmAcrescentaArgumentosDoNo`, `TestExecutorEmRodaNaPasta` e `TestExecutorEmNaoAlteraOComando` passam.
- AC-F02.1 `TestDagExecutarUsoEErros`, `TestDagExecutarBloqueiaNoSemLinter`, `TestDagExecutarNoDeterministicoNaoRodaLinter` e `TestTraceDoNoUsaAPastaDoProcesso` passam.
- AC-F03.1 `TestDagExecutarRodaOLinterReal` passa com o `taxlinter` real.
- AC-NF.1 `go test -count=1 ./...` verde em grupos. `funclen` exit 0, `go vet` limpo, `gofmt` limpo e `espinha verificar` com 0 linhas.

## 4. Tickets previstos

- TICK-01.1 `ExecutorEm` e testes (D1).
- TICK-02.1 Comando `--executar` e testes (D2, D3).
- TICK-03.1 Prova final (AC-NF.1).
- TICK-04.1 REPORT.
