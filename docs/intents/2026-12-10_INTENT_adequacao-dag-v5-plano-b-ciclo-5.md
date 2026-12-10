---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-4]
covers: [swap-permanente-piloto, testes-legados-v5, B3-dois-estados]
---

# INTENT: Plano B, ciclo 5 (swap permanente do piloto)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "[1]" e aceitou P1 a P8 como sugeridas)
> Origem: o REPORT do ciclo 4 recomenda manter o legado no piloto por causa de dois testes. Este ciclo remove esse bloqueio.

## 1. Objetivo

O piloto `legoloop-fabricar` pode ficar com o v5 no nome do DAG legado, sem teste vermelho e sem função nova de produção.
A decisão de manter o swap é do usuário, em gate, depois da prova.

## 2. Achados do ciclo 4 que o INTENT usa

- F1 `internal/dag/legados_baseline_test.go:67` chama `Parse` em `desfechoLegado` (linha 40). `Parse` recusa o major 5, então o piloto trocado vira "desfecho mudou".
- F2 `internal/cli/legados_nivel_test.go:54` cai no caso `default`. O `validate` do v5 imprime "✓ legoloop-fabricar-ir-v5 v5.3.0 — 7 nós, ondas 7" e não imprime `nivel:`.
- F3 O baseline B3 (`TestBaselineB3CobreOsCinquentaEDois`) exige o legado no caminho do piloto. O swap move o legado para `.legoloop-bak/` por desenho.
- F4 Com o swap ativo, só rodei 11 pacotes. Os pacotes `internal/e2e`, `internal/runner`, `internal/studio*` completos e `tools/*` não rodaram com o piloto trocado.
- F5 A espinha já ignora `.legoloop-bak/` (corrigido no ciclo 4, `pastaBackupSwap`).
- F6 Os IDs da triagem do piloto coincidem com os IDs v5. O estado sobrevive ao swap (provado no ciclo 4).

## 3. Decisões abertas (cada uma com sugestão)

- P1 Escopo: sugestão cinco passos, nesta ordem: medir, ajustar os testes, B3 com dois estados, swap permanente com gate, REPORT. Motivo: ciclo curto, sem trabalho de higiene.
- P2 Medir primeiro: sugestão rodar `go test ./...` com o swap real e reverter logo depois, para listar todo teste que depende do legado no piloto. Motivo: F4 mostra que a lista de 2 pode estar incompleta.
- P3 `internal/dag`: sugestão liberar só `legados_baseline_test.go`, trocando `Parse` por `Ler` em `desfechoLegado`. `Ler` manda o legado para `Parse` e devolve o mesmo erro. Código de produção de `internal/dag` segue sem diff.
- P4 Teste do `validate`: sugestão aceitar o caso v5 de forma explícita em `legados_nivel_test.go` (saída com "v5." e sem aviso) e contar o v5 no log. Motivo: não muda produção. Alternativa: o `validate` imprimir `nivel:` para v5, o que muda produção.
- P5 Baseline B3: sugestão aceitar dois estados do piloto, "legado no caminho" ou "v5 no caminho com o legado em `.legoloop-bak/`", sempre com o mesmo hash do legado. Motivo: o hash do legado segue sendo a prova.
- P6 Swap permanente: sugestão só o piloto, com gate [1]/[2]/[0] imediatamente antes e reverter pronto. Se qualquer teste ficar vermelho, reverter e registrar.
- P7 Fora do ciclo (adiado): unificar `idV5` e `TabelaIDs`, mover `.legoloop-bak` para fora de `processos/` e tratar os 23 Processos pequenos. Motivo: o objetivo é só liberar o swap.
- P8 Gates: sugestão dois, um antes do swap permanente e um no fim, como no ciclo 4.

## 4. Restrições herdadas

- Sem commit nem push sem pedido do usuário.
- Teste vermelho antes do código, funções com até 35 linhas, taxlinter limpo nos arquivos tocados.
- `internal/runtimev5` e `internal/migrar/migrar.go` sem diff.
- Nenhum DAG legado nem arquivo de estado muda de hash (o swap só move o legado e o reverter o devolve).
