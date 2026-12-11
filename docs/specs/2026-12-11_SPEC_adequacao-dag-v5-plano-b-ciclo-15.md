---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-15
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-15]
covers: [AC-F01.1, AC-F02.1, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 15 (o porteiro lê o artefato do nó)

> Status: APPROVED em 2026-12-11 (autorização permanente do usuário).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-15.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-15.md)
> Consome: INTENT APPROVED (P1 a P6) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 15

## 1. Regras fixas

- Nenhum DAG, schema, oráculo ou baseline muda.
- O porteiro não chama agente.
- Sem commit e sem push.

## 2. Decisões

- D1 `runtimev5.ArtefatoDoNo(n v5.Node, vars map[string]string) (string, error)` devolve o caminho resolvido, ou vazio se o nó não declara `artifact_path`. Erros: `ErrVariavelSemValor` e `ErrArtefatoFora`.
- D2 A troca usa o padrão `${NOME}` e não repete a troca no valor trocado.
- D3 `internal/cli/dag_porteiro.go` aceita `--var NOME=valor` repetível (tipo `flag.Value`). Em `concluir` sem argumentos posicionais, o CLI acha o nó no DAG e passa o artefato como argumento extra dos linters.
- D4 `EstadoNo` ganha o campo `Motivo` (`json:"motivo,omitempty"`). `bloquearNo` o grava e `fecharNo` e `Abrir` o limpam.
- D5 Fixtures de teste em `internal/cli/testdata/porteiro/`: `limpo.json` e `ruim.json` (o `taxlinter` lê `.json` e ignora `.txt`).

## 3. Critérios de aceite

- AC-F01.1 `ArtefatoDoNo` cumpre o AC-1 da INTENT.
- AC-F02.1 O AC-2 da INTENT passa pelo comando com o DAG real.
- AC-F03.1 O AC-3 da INTENT passa em teste de `runtimev5` e do comando.
- AC-NF.1 Prova final (AC-4 da INTENT).

## 4. Tickets previstos

- TICK-01.1 `ArtefatoDoNo` e seus testes (D1, D2).
- TICK-02.1 `--var` e artefato padrão no comando (D3, D5).
- TICK-03.1 Motivo do bloqueio no estado (D4).
- TICK-04.1 Prova final.
- TICK-05.1 REPORT.
