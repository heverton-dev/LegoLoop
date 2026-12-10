---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-6
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-5]
covers: [swap-dos-51-restantes, testes-por-estado, espinha-e-consumidores]
---

# INTENT: Plano B, ciclo 6 (swap dos Processos restantes)

> Data: 2026-12-10
> Status: APPROVED (o usuário respondeu "1" e aceitou P1 a P8 como sugeridas)
> Origem: o ciclo 5 trocou o piloto sem teste vermelho. Este ciclo estende o swap ao acervo.

## 1. Objetivo

Os Processos que já têm v5 gravado passam a usar o v5 no nome do DAG legado.
O legado de cada um fica em `.legoloop-bak/`, com o mesmo hash de antes.
Nenhum teste fica vermelho e nenhuma função nova de produção entra.

## 2. Fatos medidos (comando: `ls` em `processos/`)

- F1 O acervo tem 75 Processos. 1 está trocado (o piloto). 51 têm `pipeline.dag.v5.json` ao lado do legado.
- F2 Os outros 23 são pequenos e não têm v5. `processo.ErrV5Pequeno` os recusa (ciclo 4, `pequenos_test.go`).
- F3 Os testes do ciclo 5 já leem o piloto nos dois estados (`caminhoDoLegado`, `caminhoDoV5`). Eles cobrem os 52 Processos gravados.
- F4 O baseline B3 foi regravado no ciclo 5. Ele fixa o estado atual de 52 v5 e 52 ids.
- F5 A espinha ignora `.legoloop-bak/` (`pastaBackupSwap`). `bin/legoloop.exe` já tem essa correção.

## 3. Decisões abertas (cada uma com sugestão)

- P1 Escopo: sugestão medir, ajustar testes, swap em lotes com prova, REPORT. Motivo: o ciclo 5 seguiu esse caminho e funcionou.
- P2 Medir primeiro: sugestão trocar os 51 em cópia temporária do acervo e rodar `go test` nos 102 pacotes. Motivo: não toca `processos/` real e lista todo teste vermelho antes do swap.
- P3 Lotes: sugestão 4 lotes (onda 1: 31, onda 2: 8, onda 3: 12, e o piloto já feito). Cada lote roda `go test` e `espinha verificar`. Se algo ficar vermelho, reverter o lote.
- P4 Testes novos: sugestão só ajustar os que a medição acusar, usando os auxiliares existentes. Sem código de produção.
- P5 Os 23 pequenos: sugestão ficar fora. Motivo: não têm v5 e a decisão sobre eles é outra.
- P6 Baseline B3: sugestão regravar só se a medição mostrar mudança legítima, com diff mostrado ao usuário antes. Motivo: no ciclo 5 a regravação foi mais ampla que o avisado.
- P7 Fora do ciclo: unificar `idV5` e `TabelaIDs`, mover `.legoloop-bak` para fora de `processos/`, tratar os 23 pequenos.
- P8 Gates: sugestão dois, um antes do primeiro swap em lote e um no fim.

## 4. Restrições herdadas

- Sem commit nem push sem pedido do usuário.
- Teste vermelho antes do código, funções com até 35 linhas, taxlinter limpo nos arquivos tocados.
- `internal/runtimev5` e `internal/migrar/migrar.go` sem diff.
- Nenhum DAG legado nem arquivo de estado muda de hash. O swap só move o legado e o reverter o devolve.
- Qualquer regravação de baseline mostra o diff completo ao usuário antes.
