---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-2
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-2]
covers: [R1, R2, R3, R4, R5, R6, R7, AC-E00.1, AC-E01.1, AC-E02.1, AC-E02.2, AC-E03.1, AC-E04.1, AC-E05.1, AC-E06.1, AC-NF.1, AC-NF.2]
---

# SPEC: Plano B, ciclo 2 (gravar o v5 ao lado do legado)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "siga" e aceitou D1 a D11)
> **Data:** 2026-12-10
> **Autor:** Claude Code
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-2.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-2.md)
> **Alvo Primário:** `internal/migrar` (código novo) e `cmd/legoloop/migrar_v5.go`
> **Consome:** INTENT APPROVED (P1 a P10 aceitas) · **Produz:** TICKETS, PLAN, ROUTE e DAG do ciclo 2

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova.
2. O ciclo 1 entregou o montador (`MontarDocumentoV5`), a tabela de IDs (`TabelaIDs`), a cobertura (`ConferirCobertura`), o oráculo (`ValidarComPython`) e o dry-run (`SimularV5`). O ciclo 2 reusa esse código.
3. Medida do ciclo 1: 75 Processos vivos, 52 aceitos e 23 reprovados (`docs/reports/2026-12-10_MEDIDA_REAL_DAG_V5.json`).
4. **Bloqueio do swap (achado na SPEC).** `dag.Parse` rejeita documento de major 5 e devolve `ErrMajor5` (`internal/dag/parse.go:74`). Nenhum código de produção chama `dag.ParseV5` nem importa `internal/runtimev5` (`grep -rln` em `internal` e `cmd` não achou nada fora de testes). Quinze arquivos de produção chamam `dag.Parse`. Trocar o DAG legado pelo v5 quebraria todos eles.
5. Por isso, com a prova P8 da INTENT, o ciclo 2 NÃO faz o swap e NÃO roda o fixture dourado nos dois dialetos. Os dois dependem de ligar o v5 aos consumidores, e isso muda `internal/dag`, fora do escopo aprovado.
6. `dag.Parse`, `internal/dag`, `internal/processo`, o runner, `internal/runtimev5` e `internal/migrar/migrar.go` não mudam.
7. Escrita permitida: arquivos NOVOS ao lado do legado em `processos/<slug>/` e relatórios em `docs/reports/`. Nenhum arquivo legado é editado nem sobrescrito.
8. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos. Nenhum arquivo novo cita a versão anterior do dialeto.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash antes e depois, agora também dos arquivos de estado.
* Gravar só com `--gravar`. Sem a bandeira, o comando continua dry-run.

### Perguntar antes
* Qualquer mudança em `internal/dag` ou em outro pacote da premissa 6.
* Swap de qualquer Processo.

### Nunca
* Sobrescrever ou editar o DAG legado, `triagem.json`, `memoria_execucao.json`, `anticorpos.json` ou `progresso.json`.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `legoloop migrar-v5 <slug> --gravar` grava `processos/<slug>/<nome do DAG>.v5.json` e `ids.v5.json` ao lado do legado, só se o Processo for aceito. | P3, P4 |
| R2 | A gravação nunca sobrescreve. Arquivo existente com bytes iguais é aceito (idempotente). Com bytes diferentes, o comando sai com código 1. | P10 |
| R3 | `legoloop migrar-v5 onda <0\|1> [--gravar]` escolhe os Processos por regra mecânica e roda cada um. | P1, P2 |
| R4 | A onda 0 escolhe 1 piloto: o menor Processo vivo aceito com `script`, `skill` e `stop_gate`, sem `subprocesso`. Empate pelo slug. | P2 |
| R5 | A onda 1 escolhe os Processos vivos aceitos de 3 a 7 nós, sem `subprocesso`, menos o piloto. | P1 |
| R6 | `docs/reports/2026-12-10_EXCECAO_DAG_V5.json` lista os Processos reprovados com o motivo. Um teste falha se a lista divergir da medida real. | P9 |
| R7 | Um teste sentinela prova que `dag.Parse` ainda devolve `ErrMajor5` para o v5 do piloto. Ele documenta o bloqueio do swap e falha quando o consumo do v5 for ligado. | P8 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D1 | O swap fica FORA do ciclo 2. O ciclo termina com o v5 gravado ao lado e provado nos dois validadores. | Premissas 4 e 5 | O swap quebraria 15 consumidores de `dag.Parse`. |
| D2 | Nome do v5: o nome do DAG legado com `.v5` antes de `.json`. Tabela de IDs: `ids.v5.json`. | P3, P4 | Segue o B3 passo 2 do plano mestre. |
| D3 | O piloto sai da regra R4. Pelo inventário, o escolhido é `legoloop-fabricar` (7 nós: 3 `script`, 3 `skill`, 1 `stop_gate`). Como não há swap, o piloto não corre risco. | P2 | Regra mecânica, sem escolha manual. |
| D4 | A onda 1 tem 31 Processos (32 de 3 a 7 nós sem `subprocesso`, menos o piloto). A contagem vem do inventário e o teste a confere. | P1 | Maior grupo de menor risco. |
| D5 | A paridade com o fixture dourado vira paridade estática: cobertura 100%, validador Go e oráculo Python em todo Processo gravado. O fixture dourado nos dois dialetos fica para o ciclo que ligar o v5 ao runner. | P6, premissa 5 | O runner não lê o v5. |
| D6 | O estado de execução não muda. O baseline passa a cobrir também `triagem.json`, `memoria_execucao.json`, `anticorpos.json` e `progresso.json` existentes. | P5 | Prova a regra em vez de só declará-la. |
| D7 | O alias é íntegro quando `ids.v5.json` e o DAG legado têm os mesmos `legacy_id`, um a um. Um teste confere em todos os Processos gravados. | P5 | Substitui o teste de ID inexistente, que sem reescrita de estado não tem o que provar. |
| D8 | A lista de exceção nasce do dry-run. Um teste a grava quando `GRAVAR_EXCECAO=1`, como o baseline faz. | P9 | Mesmo padrão já aceito. |
| D9 | Arquivos novos em `processos/` não podem quebrar `espinha verificar`, o inventário nem o taxlinter. Se quebrarem, o ciclo registra o achado e corrige no código novo. | Risco | Primeira escrita em `processos/`. |
| D10 | O inventário e a medida continuam lendo só o DAG legado. Arquivos `.v5.json` não entram como Processo novo. | Determinismo | Evita contar o mesmo Processo duas vezes. |
| D11 | Um ciclo único: baseline primeiro, onda 0, prova, onda 1, gates e REPORT. Só o último ticket tem gate humano. | P10 | Mesmo padrão do ciclo 1. |

---

## 5. Contratos

### 5.A Comando

```
legoloop migrar-v5 <slug> [--dir processos] [--gravar]
legoloop migrar-v5 onda <0|1> [--dir processos] [--gravar]
```

Códigos de saída: 0 tudo aceito, 1 reprovação ou conflito de arquivo, 2 uso errado.
Sem `--gravar`, nada é escrito.

### 5.B `ids.v5.json`

```json
[{"legacy_id": "coleta", "id": "n01_coleta"}]
```

A ordem é a topológica de `TabelaIDs`. O arquivo termina com uma quebra de linha.

### 5.C Lista de exceção

```json
{"total": 23, "processos": [{"slug": "x", "motivo": "pequeno_demais"}]}
```

---

## 6. Arquivos

| Arquivo | Ação |
| :-- | :-- |
| `internal/migrar/v5_ondas.go` | novo: regra do piloto e da onda 1 |
| `internal/migrar/v5_grava.go` | novo: gravação ao lado, idempotente e sem sobrescrever |
| `internal/migrar/excecao_test.go` | novo: gera e confere a lista de exceção |
| `internal/migrar/baseline_b2_test.go` | novo: baseline de DAGs e de estado |
| `internal/migrar/sentinela_v5_test.go` | novo: prova P8 do bloqueio do swap |
| `cmd/legoloop/migrar_v5.go` | edição: `--gravar` e o subcomando `onda` |
| `processos/<slug>/*.v5.json` e `ids.v5.json` | gerados: 1 piloto e 31 da onda 1 |
| `docs/reports/2026-12-10_EXCECAO_DAG_V5.json` | gerado |

---

## 7. Critérios de Aceite e Testes

### Épico 00: baseline
* **AC-E00.1** O baseline cobre DAGs legados e arquivos de estado existentes. Depois da gravação, 0 diferença nos arquivos já gravados.

### Épico 01: seleção
* **AC-E01.1** O piloto sai pela regra R4 e a onda 1 tem a contagem de D4. Duas execuções dão a mesma lista.

### Épico 02: gravação
* **AC-E02.1** Com `--gravar`, o Processo aceito ganha `.v5.json` e `ids.v5.json`. Sem a bandeira, nada muda no disco.
* **AC-E02.2** Segunda gravação igual é aceita. Arquivo existente diferente sai com código 1 e não muda.

### Épico 03: exceção
* **AC-E03.1** A lista tem os 23 reprovados com motivo e o teste falha se um Processo entrar ou sair sem registro.

### Épico 04: prova de leitura
* **AC-E04.1** `dag.Parse` do v5 do piloto devolve `ErrMajor5`, e `dag.ParseV5` o lê sem erro.

### Épico 05: onda 0
* **AC-E05.1** O piloto gravado passa em `v5.Decodificar`, no oráculo Python e na cobertura 100%. O alias é íntegro (D7).

### Épico 06: onda 1
* **AC-E06.1** Os 31 Processos da onda 1 passam nos mesmos três validadores. O REPORT conta aceitos e reprovados.

### Não funcionais
* **AC-NF.1** `taxlinter`, `funclen`, `gofmt -l`, `go vet` e `espinha verificar` sem violação nos arquivos novos. No máximo 24 `_ =` em `internal/cli`. O taxlinter sobre `processos/` não ganha violação nova.
* **AC-NF.2** `git diff --exit-code` nos pacotes da premissa 6 e em `internal/migrar/migrar.go` dá 0. Nenhum arquivo rastreado de `processos/` aparece como modificado, só como novo.

---

## 8. Riscos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| Arquivo novo em `processos/` quebra `espinha verificar`, o índice do MCP ou o taxlinter | Médio | D9: provar no épico 05 com o piloto antes da onda 1. |
| O v5 gravado vira referência errada para quem lê a pasta | Médio | D10 e nome com `.v5`. O REPORT avisa que o v5 ainda não é lido pelo runner. |
| O swap fica adiado e o Plano B não fecha | Alto | O REPORT propõe o ciclo 3: ligar o v5 aos consumidores, com autorização para mexer em `internal/dag`. |
| Ancoragem em `runtime_binding` diverge de evolução do gerador | Baixo | Registrado no REPORT. |
| Trigger legado sem destino no v5 | Baixo | O relatório de cada Processo lista a perda. |

---

## 9. Handoff de Governança

* Próximo: `legoloop fabricar plano` gera TICKETS, PLAN, ROUTE e DAG. Só o último ticket tem `human_gate_after: true`.
* Fica para o ciclo 3: ligar o v5 aos consumidores de `dag.Parse`, swap, fixture dourado nos dois dialetos, ondas 2 e 3, espelhos C2 e exemplos C4.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D1 a D11 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, os tickets do ciclo 2 podem ser gerados.*
