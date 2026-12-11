---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-11
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-11]
covers: [AC-F00.1, AC-F01.1, AC-F02.1, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 11 (migrar o acervo do DAG 5.3 para 5.4)

> Status: APPROVED em 2026-12-11 por autorização geral do usuário (execução sem interrupção).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-11.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-11.md)
> Consome: INTENT APPROVED (P1 a P5) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 11

## 1. Regras fixas

- O oráculo v5.3 e os 4 hashes dele não mudam. O oráculo v5.4 (`internal/dag/v5/oraculo54/`) não muda neste ciclo.
- Só os arquivos de DAG de `processos/*/` mudam de conteúdo. Os outros arquivos de `processos/` ficam com o mesmo hash.
- O DAG 5.3 de cada Processo vai para o arquivo `.v5.json.legoloop-bak` ao lado do DAG (máquina `RegravarV5`). O legado `.legoloop-bak/` não muda.
- Sem commit e sem push.

## 2. Decisões

- D1 `MontarEntradaV5` (`internal/migrar/v5_monta.go`) grava `VersaoDag` 5.4.0. O montador põe `deterministic_linters: ["taxlinter"]` em todo nó agêntico (`declararLintersV5`).
- D2 O oráculo Python usado por `internal/migrar` (`v5_dry.go` e testes) passa a ser o 5.4.
- D3 Cadeia por Processo, a mesma dos ciclos antigos: `migrar-v5 <slug> --reverter`, depois `--gravar --regravar`, depois `--swap`. Ensaiada numa cópia: o DAG sai 5.4.0 e o backup do legado mantém o hash original.
- D4 O acervo real só muda depois do ensaio verde nos 53 DAGs, numa cópia no scratchpad.
- D5 Prova: `legoloop dag linters --auditar` sai com 0 lacunas.

## 3. Critérios de aceite

- AC-F00.1 Referência gravada antes: os 600 hashes de `processos/` (`hashes-processos.c10.antes.txt`).
- AC-F01.1 O montador da migração grava 5.4.0 com linter. `go test ./internal/migrar/...` passa com o oráculo 5.4.
- AC-F02.1 O ensaio na cópia migra os 53 DAGs sem erro. Cada DAG novo passa no Go e no Python 5.4, e cada backup legado tem o hash original.
- AC-F03.1 O acervo real tem 53 DAGs 5.4.0 e a auditoria dá 0 lacunas. Fora dos DAGs, os hashes de `processos/` batem.
- AC-NF.1 `go test -count=1 ./...` verde em grupos. `funclen` exit 0. `espinha verificar` com 0 linhas.

## 4. Tickets previstos

- TICK-00.1 Referência antes do ciclo (hashes de `processos/`). Concluído antes de mexer.
- TICK-01.1 Montador da migração em 5.4 e testes de `internal/migrar` com o oráculo 5.4 (D1, D2).
- TICK-02.1 Ensaio dos 53 DAGs numa cópia (D3, D4).
- TICK-03.1 Aplicar no acervo real, por ondas (D3).
- TICK-03.2 Prova final (AC-NF.1 e D5).
- TICK-04.1 REPORT.
