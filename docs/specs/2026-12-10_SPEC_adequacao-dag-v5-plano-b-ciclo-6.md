---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-6
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-6]
covers: [AC-F00.1, AC-F00.2, AC-F01.1, AC-F02.1, AC-F02.2, AC-F02.3, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 6 (swap dos Processos restantes)

> Status: APPROVED (o usuário respondeu "1" e aceitou D1 a D8 como sugeridas)
> Data: 2026-12-10
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-6.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-6.md)
> Consome: INTENT APPROVED (P1 a P8) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 6

## 1. Premissas técnicas

1. Go conforme o `go.mod`, sem dependência nova e sem `.go` de produção alterado.
2. O swap por Processo é `migrar-v5 <slug> --swap`. O `--reverter` desfaz. O binário com os dois comandos é `legoloop-b4.exe` (scratchpad do ciclo 5).
3. Os 51 alvos são os Processos com o arquivo `*.dag.v5.json` ao lado do legado. O piloto já está trocado. Os 23 pequenos ficam fora.
4. Os testes do ciclo 5 já usam `caminhoDoLegado` e `caminhoDoV5`. Os testes que leem o v5 ou o legado dos outros 51 por caminho fixo vão acusar na medição.
5. `internal/runtimev5` e `internal/migrar/migrar.go` ficam sem diff.
6. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos pelo taxlinter.

## 2. Decisões (cada uma com sugestão)

- D1 Medição: copiar `processos/` e os arquivos que os testes leem para uma pasta temporária, trocar os 51 lá, rodar os testes e registrar a lista. Sugestão: só se a cópia for viável. Se não for (os testes usam `../..`), trocar no acervo real em lote pequeno e reverter logo depois.
- D2 Ajustes: tickets de teste por pacote, no número que a medição pedir. A medição pode replanejar, como no ciclo 5. O usuário aprova a lista antes dos ajustes.
- D3 Lotes do swap: onda 1 (31), onda 2 (8), onda 3 (12). Cada lote termina com `go test` dos 102 pacotes em grupos e `espinha verificar` rc 0 sem linhas.
- D4 Falha: se um lote ficar vermelho, `--reverter` em todo o lote e registro no REPORT. Não trocar o lote seguinte.
- D5 Prova de hash: antes e depois de cada lote, o SHA-256 de cada legado em `.legoloop-bak/` igual ao do baseline B1.
- D6 Baseline B3: não regravar sem mostrar o diff completo ao usuário. Se os hashes dos 52 v5 e ids não mudarem, não há regravação.
- D7 Os 23 pequenos: um teste confere que continuam sem swap e que `ErrV5Pequeno` os recusa.
- D8 Gates: depois da medição e dos ajustes (antes do primeiro lote) e no fim (depois do REPORT).

## 3. Critérios de aceite

- AC-F00.1 Hash de referência: legados, estados, v5 e ids dos 75 Processos antes de qualquer swap.
- AC-F00.2 Medição: lista de testes vermelhos com os 51 trocados, por pacote.
- AC-F01.1 Todos os testes da lista passam nos dois estados (legado ao lado e trocado) sem código de produção novo.
- AC-F02.1, F02.2, F02.3 Lotes das ondas 1, 2 e 3 trocados, com `go test` dos 102 pacotes e espinha limpa.
- AC-F03.1 REPORT com desvios, lista de testes ajustados, riscos e sugestões; produção intacta (`git diff` sem `.go` de produção).
- AC-NF.1 `go vet`, `gofmt -l` e `tools/funclen` limpos nos arquivos tocados.

## 4. Tickets previstos

- TICK-00.1 Hash de referência dos 75 Processos.
- TICK-00.2 Medição com os 51 trocados e lista de vermelhos.
- TICK-01.x Ajuste de testes por pacote (replanejado pela medição). Gate de aprovação da lista antes de ajustar.
- TICK-02.1 Lote onda 1 (31). Gate humano antes.
- TICK-02.2 Lote onda 2 (8).
- TICK-02.3 Lote onda 3 (12).
- TICK-03.1 vet, gofmt, funclen, build.
- TICK-03.2 REPORT e produção intacta. Gate final.

## 5. Emenda de 2026-12-11 (decisao do usuario)

- O commit 8291bcee trouxe o Processo `legoloop-dossie-pdf`, sem v5. A regra de piloto (R4) passou a escolhe-lo e a onda 1 mudou de tamanho.
- O usuario escolheu incluir o Processo no ciclo 6 (opcao 2), em vez de fixar os 52 slugs nos testes.
- Efeito: o TICK-01.4 grava o v5 e os ids do dossie-pdf; o TICK-01.5 ajusta os testes e regrava os baselines B1 a B3 para 53 Processos gravados, com o diff mostrado ao usuario antes (D6).
- Os lotes do swap passam a incluir o dossie-pdf na onda que a regra de ondas indicar. Total esperado: 52 swaps novos, alem do piloto.
- O piloto da regra R4 muda de `legoloop-fabricar` para `legoloop-dossie-pdf`. O piloto ja trocado (`legoloop-fabricar`) continua trocado.
