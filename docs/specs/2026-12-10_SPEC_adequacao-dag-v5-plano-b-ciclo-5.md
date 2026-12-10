---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-5]
covers: [R1, R2, R3, R4, AC-E00.1, AC-E00.2, AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E02.1, AC-NF.1, AC-NF.2]
---

# SPEC: Plano B, ciclo 5 (swap permanente do piloto)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D1 a D8)
> **Data:** 2026-12-10
> **Autor:** Claude Code
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-5.md)
> **Alvo Primário:** só arquivos de teste: `internal/dag/legados_baseline_test.go`, `internal/cli/legados_nivel_test.go`, `internal/migrar/baseline_b3_test.go`
> **Consome:** INTENT APPROVED (P1 a P8) · **Produz:** TICKETS, PLAN, ROUTE e DAG do ciclo 5

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova. Nenhum arquivo `.go` de produção muda neste ciclo.
2. `internal/dag/legados_baseline_test.go:40` (`desfechoLegado`) chama `Parse`, que recusa o major 5 (`ErrMajor5`). Com o piloto trocado, o teste lê o v5 e reprova (linha 67). `Ler` (`internal/dag/de_v5.go:27`) manda o legado para `Parse`, então o desfecho dos 74 outros DAGs não muda.
3. `internal/cli/legados_nivel_test.go:54` reprova o piloto trocado no caso `default`. O `validate` do v5 imprime "✓ <nome> v5.3.0 — N nós, ondas N" e não imprime `nivel:`.
4. O baseline B3 (`internal/migrar/baseline_b3_test.go`) conta 75 legados no caminho dos Processos. Com o swap, o legado do piloto fica em `processos/legoloop-fabricar/.legoloop-bak/` e o caminho guarda o v5.
5. A espinha já ignora `.legoloop-bak/` (`pastaBackupSwap`, `internal/espinha/verificar.go`). Os testes de `internal/espinha` usam `dag.Ler` (ciclo 4).
6. Com o piloto trocado, passaram `cmd/legoloop`, `internal/processo`, `internal/studio`, `internal/studioapps`, `internal/studiodoc`, `internal/mcp`, `internal/golden`, `internal/matriz`, `internal/assets` e `internal/prevoo`. Os demais pacotes não rodaram nesse estado.
7. O legado do piloto tem SHA-256 `0f9feca635fa44c1333dfa590cc4d10ac61db83159ff0e6c1fac3b83ae92289b`. O swap e o reverter existem e foram provados no acervo vivo (ciclo 4).
8. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos pelo taxlinter.

---

## 2. Fronteiras de Ação

### Sempre
* Hash antes e depois: DAG legado do piloto, os 3 arquivos de estado, os 52 v5 e os backups.
* Todo teste novo ou alterado tem prova vermelha antes (D5 explica a prova por desenho).

### Perguntar antes
* O swap permanente do piloto (gate humano imediatamente antes do comando, D6).
* Qualquer mudança em código de produção. Se um teste achado na medição exigir isso, o ciclo para e pergunta.
* Mais de 3 testes novos achados na medição (D2).

### Nunca
* Editar o DAG legado ou os arquivos de estado fora do swap e do reverter.
* Apagar um v5, um backup ou o `.legoloop-bak/` do piloto.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | Existe a lista completa de testes que dependem do legado no caminho do piloto, medida com `go test ./...` sob swap real. | P2 |
| R2 | Cada teste da lista passa com o piloto trocado e continua passando com o piloto revertido. | P3, P4, P5 |
| R3 | O baseline B3 aceita os dois estados do piloto e exige o mesmo hash do legado em ambos. | P5 |
| R4 | O swap permanente do piloto fica ativo só depois do gate, com `go test ./...`, a espinha e o hash do legado em `.legoloop-bak/` provados. | P6, P8 |

---

## 4. Decisões (aceite ou ajuste)

| ID | Decisão | Origem | Motivo |
| :-- | :-- | :-- | :-- |
| D1 | Um ciclo de 8 tickets: baseline, medição, 3 ajustes de teste, swap permanente, gates e REPORT. | P1 | Ciclo curto, sem higiene. |
| D2 | A medição faz o swap real, roda `go test ./...` em grupos de pacotes e reverte no mesmo ticket. A lista de falhas vai para o ticket. Até 3 testes novos entram no ticket 01.3. Mais de 3 param o ciclo para pergunta. | P2 | O swap já foi provado e reverte por hash. **Resultado da medição (ticket 00.2): 24 testes vermelhos em 6 pacotes. O usuário respondeu "1" e aprovou ajustar todos neste ciclo, em 4 tickets (01.1 a 01.4). Lista em `docs/progress/2026-12-10_plan-adequacao-dag-v5-plano-b-ciclo-5/medicao-swap.md`.** |
| D3 | `desfechoLegado` passa a chamar `Ler`. O nome do teste e o baseline `testdata/legados_baseline.json` não mudam. Nenhum arquivo de produção de `internal/dag` muda. | P3 | `Ler` dá o mesmo erro do `Parse` no legado. |
| D4 | `legados_nivel_test.go` ganha um caso explícito para v5: saída com "v5.", sem `nivel:` e sem erro. O log conta os v5. O `validate` não muda. | P4 | Mantém a produção intacta. |
| D5 | Prova vermelha por desenho: o vermelho é o resultado da medição do ticket 00.2, com o piloto trocado. O verde é provado nos tickets 01.x com o piloto revertido e no ticket 02.1 com o piloto trocado. | P2 | Os testes lêem o acervo real, e o acervo só fica trocado no 00.2 e no 02.1. |
| D6 | O swap permanente vale só para o piloto `legoloop-fabricar`. Gate [1]/[2]/[0] imediatamente antes. Se qualquer teste ficar vermelho, o ciclo reverte e registra. | P6 | Risco limitado a um Processo. |
| D7 | Fora do ciclo: unificar `idV5` e `TabelaIDs`, mover `.legoloop-bak` para fora de `processos/` e tratar os 23 pequenos. | P7 | O objetivo é só liberar o swap. |
| D8 | Dois gates humanos: antes do swap permanente e no último ticket. | P8 | Mesmo padrão do ciclo 4. |

---

## 5. Contratos

### 5.A Baseline B3 com dois estados

O piloto está em um de dois estados válidos:

```
legado:  processos/legoloop-fabricar/<DAG legado>              (hash = baseline)
trocado: processos/legoloop-fabricar/<DAG legado> = v5
         processos/legoloop-fabricar/.legoloop-bak/<DAG legado> (hash = baseline)
```

O teste aceita os dois e falha em qualquer outro. O hash do legado, onde ele estiver, é sempre o do baseline.

### 5.B Comandos

Nenhum comando novo e nenhuma flag nova. Usa `migrar-v5 <slug> --swap` e `--reverter` como no ciclo 4.

---

## 6. Arquivos

| Arquivo | Ação |
| :-- | :-- |
| `internal/dag/legados_baseline_test.go` | edição: `desfechoLegado` usa `Ler` |
| `internal/cli/legados_nivel_test.go` | edição: caso v5 explícito |
| `internal/migrar/baseline_b3_test.go` | edição: dois estados do piloto |
| `internal/artefato/padrao_test.go`, `internal/dag/executor_repo_test.go`, `internal/gate/schemas_dir_test.go`, `internal/dagbruto/dagbruto_test.go` | edição: `Ler` ou conversão do v5 |
| `internal/migrar/*_test.go` (B1, B2, B3, onda real, paridade, sentinela, fidelidade, swap, estado, pequenos) | edição: auxiliar de dois estados |
| `internal/migrar/piloto_estados_test.go` | novo: auxiliar e teste dos dois estados |
| `processos/legoloop-fabricar/` | DAG legado movido para `.legoloop-bak/` e v5 no lugar (ticket 02.1) |

---

## 7. Critérios de Aceite e Testes

### Épico 00: baseline e medição
* **AC-E00.1** Baseline por hash do legado, dos 3 arquivos de estado, dos 52 v5 e dos backups. Depois de cada ticket, 0 diferença.
* **AC-E00.2** Com o swap real, `go test ./...` roda em grupos. O ticket guarda a lista de testes vermelhos (mínimo os 2 conhecidos). O reverter devolve o hash do legado e a lista fica registrada no ticket.

### Épico 01: testes
* **AC-E01.1** `internal/dag` (`TestLegadosBaseline`, `TestDAGsDoRepositorioValidam`) e `internal/artefato` (`TestDAGsDoCicloContinuamValidos`) usam `Ler`. Passam com o piloto revertido. O desfecho dos 75 DAGs do baseline não muda.
* **AC-E01.2** `internal/cli` (`TestLegadosRecebemNivelSemMudarArquivo`, com caso v5 explícito), `internal/gate` (`TestSchemaV2AceitaDialetos`) e `internal/dagbruto` (2 testes) passam com o piloto revertido e a lógica também cobre o piloto trocado, provada com arquivo v5 de entrada.
* **AC-E01.3** Um auxiliar de teste em `internal/migrar` devolve o caminho do legado e do v5 do piloto nos dois estados. `TestBaselineB1`, `B2`, `B3`, `TestOndaZeroV5` e `TestPequenosForaDeOnda` o usam. Um teste em cópia temporária cobre o estado trocado.
* **AC-E01.4** `TestEstadoPiloto*`, `TestSwapV5*`, `TestReverterV5*`, `TestParidadeV5*`, `TestSentinelaV5` e `TestFidelidadeV5` usam o mesmo auxiliar e passam com o piloto revertido. Nenhum teste de `internal/migrar` fica vermelho.

### Épico 02: swap permanente
* **AC-E02.1** Depois do gate, `migrar-v5 legoloop-fabricar --swap` sai com código 0. Com o piloto trocado: `go test ./...` sem falha, `legoloop espinha verificar` com código 0 e sem linhas, e SHA-256 de `.legoloop-bak/<DAG legado>` igual ao baseline. Se algo falhar, `--reverter` e o hash do legado volta igual.

### Não funcionais
* **AC-NF.1** `gofmt -l`, `go vet` dos pacotes tocados e `go build ./...` sem erro. `funclen` e `taxlinter` sem achado nos arquivos tocados.
* **AC-NF.2** `git diff --stat HEAD` mostra 0 arquivo `.go` de produção alterado neste ciclo. Em `internal/dag` só arquivos `_test.go` mudam (`legados_baseline_test.go` e `executor_repo_test.go`). `internal/runtimev5` e `internal/migrar/migrar.go` ficam sem diff.

---

## 8. Riscos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| A medição acha mais de 3 testes dependentes | Médio | D2: o ciclo para e pergunta. |
| Algum teste depende de produção que não lê v5 | Alto | Fronteira "Perguntar antes": nenhuma mudança de produção sem aprovação. |
| O swap permanente deixa o piloto trocado e um fluxo do dia a dia lê o legado bruto | Médio | O ciclo 4 corrigiu 5 leitores brutos e a guarda `TestLeituraBrutaDoDAG` segue verde. `go test ./...` sob swap cobre o resto. |
| `go test ./...` passa de 175 s | Baixo | Rodar em grupos de pacotes, cada um com `timeout`. |
| Esquecer o piloto trocado após a medição | Alto | O ticket 00.2 só fecha com o hash do legado igual ao baseline. |

---

## 9. Handoff de Governança

* Próximo: `legoloop fabricar plano` gera TICKETS, PLAN, ROUTE e DAG. O gate humano abre antes do ticket 02.1 e depois do último ticket.
* Tickets previstos: 00.1 baseline; 00.2 medição com swap e reverter; 01.1 `internal/dag` e `internal/artefato`; 01.2 `internal/cli`, `internal/gate` e `internal/dagbruto`; 01.3 auxiliar de dois estados, B1 a B3, onda 0 e pequenos; 01.4 demais testes de `internal/migrar`; 02.1 swap permanente com gate; 03.1 gates; 03.2 núcleo intacto e REPORT.
* Fica para o ciclo 6, se o usuário quiser: swap das ondas 1 a 3, espelhos C2, exemplos C4 e a virada do `fabricar`.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D1 a D8 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, os tickets do ciclo 5 podem ser gerados.*
