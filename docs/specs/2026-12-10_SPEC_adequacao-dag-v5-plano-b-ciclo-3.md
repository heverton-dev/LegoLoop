---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-3
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-3]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, AC-E00.1, AC-E01.1, AC-E02.1, AC-E02.2, AC-E03.1, AC-E04.1, AC-E05.1, AC-E05.B, AC-E06.1, AC-E07.1, AC-E08.1, AC-NF.1, AC-NF.2]
---

# SPEC: Plano B, ciclo 3 (leitura do v5, paridade e swap)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D1 a D12)
> **Data:** 2026-12-10
> **Autor:** Claude Code
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-3.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-3.md)
> **Alvo Primário:** `internal/dag` (ponto único de leitura) e `internal/migrar` (fidelidade e swap)
> **Consome:** INTENT APPROVED (P1 a P9 aceitas e mudança em `internal/dag` autorizada) · **Produz:** TICKETS, PLAN, ROUTE e DAG do ciclo 3

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova.
2. `dag.Parse` recusa o major 5 com `ErrMajor5` (`internal/dag/parse.go:74`). `dag.ParseV5` lê o v5 e devolve `*v5.Document` (`internal/dag/parse_v5.go:37`). Nenhum código de produção o chama.
3. Quinze arquivos de `internal/` chamam `dag.Parse` (`grep -rln 'dag\.Parse('`): `cli/commands.go`, `cli/fabricar_plano.go`, `cli/validate_nivel.go`, `espinha/verificar.go`, `fabricar/interview_bridge.go`, `mcp/swarm_tools.go`, um arquivo de sub-Processo em `orchestrix`, `processo/projecoes.go`, `studio/compose.go`, `studio/pecas.go`, `studio/run_api.go`, `studioapps/adaptar_spec.go`, `studioapps/catalogo_processos.go`, `studiodoc/ports.go`, `studiodoc/store.go`.
4. **Achado da SPEC: o v5 do ciclo 2 perde dados do legado.** No piloto, o legado tem 3 chaves `command` e o v5 tem 0. O legado tem 8 ocorrências de `routing`, `trigger`, `requisitos` e `entradas`, e o v5 tem 1. Sobrevivem a referência de skill (`runtime_binding.script_ref`) e o caminho do artefato (`runtime_binding.artifact_path`). Um adaptador não recupera o que o v5 não guarda. Por isso o ciclo enriquece o v5 antes de ligar a leitura.
5. O modelo v5 já tem os destinos: `Node.Command`, `Node.LegacyID`, `Politica.Trigger` e `runtime_binding` aberto (`internal/dag/v5/documento.go`). O enriquecimento roda em `internal/migrar`, como `ancorarArtefatos` já faz, sem tocar `internal/processo`.
6. O swap em massa não entra. O swap real do piloto só ocorre depois do gate humano final (D9).
7. Pacotes que não mudam: `internal/runtimev5`, `internal/migrar/migrar.go`, `internal/processo` (exceto a troca de chamada em `projecoes.go`) e `tools/`.
8. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos. Nenhum arquivo novo cita a versão anterior do dialeto.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash antes e depois, com o DAG legado e o estado.
* Um lote de consumidores por vez, com os testes do pacote verdes antes do lote seguinte.

### Perguntar antes
* O swap real do piloto (gate humano final, D9).
* Qualquer mudança fora dos pacotes das premissas 3 e 7.

### Nunca
* Editar ou sobrescrever o DAG legado ou os arquivos de estado de um Processo.
* Apagar um v5 gerado sem backup `.legoloop-bak`.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `dag.Ler(data)` devolve `*DAG` para o legado e para o v5. O major 5 passa por `ParseV5` e por `dag.DeV5`. `dag.Parse` não muda. | P2 |
| R2 | `dag.DeV5(doc)` reconstrói o `*DAG` pelo `legacy_id`. Dado que o v5 não guarda vira erro explícito, nunca valor vazio em silêncio. | P2 |
| R3 | O montador guarda no v5 o que o legado tem: `command`, `routing`, trigger, requisitos e entradas. O v5 enriquecido passa no validador Go, no oráculo Python e na cobertura. | P3 |
| R4 | Paridade: `Parse(legado)` e `Ler(v5)` dão o mesmo `*DAG`, salvo uma lista curta de diferenças declaradas, cada uma com motivo. | P3 |
| R5 | Os IDs v5 não repetem o prefixo do legado. O alias em `ids.v5.json` continua íntegro. | P6 |
| R6 | `migrar-v5 <slug> --regravar` substitui o v5 gerado por um novo, depois de mover o antigo para `.legoloop-bak`. Sem a bandeira, o conflito continua sendo erro. | P4 |
| R7 | Os 15 consumidores chamam `dag.Ler`, em lotes. Depois, nenhum arquivo de produção de `internal/` fora de `internal/dag` chama `dag.Parse`. | P2 |
| R8 | `migrar-v5 swap <slug>` troca o DAG legado pelo v5 com backup. `migrar-v5 reverter <slug>` desfaz, com os bytes originais de volta. | P4 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D1 | A leitura é aditiva: `dag.Ler` é novo e `dag.Parse` fica igual. O sentinela `TestSentinelaV5` passa a provar as duas coisas: `Parse` ainda recusa o major 5 e `Ler` o lê. | R1 | Troca pequena por consumidor e nenhum comportamento antigo muda. |
| D2 | A fidelidade sobe no montador de `internal/migrar`, em passo posterior ao do ciclo 1, no mesmo estilo de `ancorarArtefatos`. | R3, premissa 5 | Não toca `internal/processo`, que está fora da autorização. |
| D3 | A paridade compara o JSON canônico dos dois `*DAG`. As diferenças aceitas ficam em uma lista no teste, cada uma com motivo. Lista vazia é a meta. | R4 | Prova o fixture dourado nos dois dialetos que o ciclo 2 adiou. |
| D4 | O prefixo duplicado sai em `internal/migrar` (tabela de IDs), não em `internal/processo`. Se a tabela depender de `internal/processo`, o ciclo para e reporta. **Resultado: ADIADO.** O montador exige o formato `nNN_slug` (`internal/processo/v5_montar.go:119`), e a regra mora em `internal/processo/v5_ondas.go:42`. O usuário respondeu [1] e adiou R5 e AC-E03.1 para um ciclo com autorização nesse pacote. | R5 | Mantém a fronteira da premissa 7. |
| D5 | Os 32 v5 do ciclo 2 ficam obsoletos (sem `command`). Eles são gerados, não legado. `--regravar` os move para `.legoloop-bak` e grava os novos. | R6 | `GravarV5` não sobrescreve, e a regra continua valendo. |
| D6 | Os 15 consumidores trocam em 4 lotes: cli (3); espinha, fabricar, orchestrix e processo (4); mcp e studio (4); studioapps e studiodoc (4). Cada lote roda `go test` dos pacotes que tocou. | R7 | Risco menor que trocar tudo de uma vez. |
| D7 | O swap move o DAG legado para `.legoloop-bak/` e renomeia o v5 para o nome do DAG legado. `ids.v5.json` fica. `reverter` faz o caminho inverso. | R8 | Cada passo é um `mv`, como o plano mestre pede. |
| D8 | Os testes de swap e de reverter rodam em cópia no diretório temporário. O ciclo não troca nenhum Processo real antes do gate. | R8 | Prova sem risco ao acervo vivo. |
| D9 | O gate humano final decide o swap real do piloto `legoloop-fabricar`: [1] aceitar o ciclo e executar o swap, [2] personalizar, [0] cancelar. | P4 | Cumpre a pausa antes de ação com efeito no acervo vivo. |
| D10 | As ondas 2 (8 Processos) e 3 (12 com subprocesso) só gravam ao lado, sem swap, com os mesmos três validadores. A contagem vem do inventário e o teste a confere. | P7 | Subprocesso fica por último. |
| D11 | As ferramentas de `tools/` (3 usam `dag.Parse`) ficam fora. O REPORT lista as três para o ciclo 4. | P8 | Escopo aprovado. |
| D12 | Um ciclo único: baseline, leitura, fidelidade, paridade, IDs, regravar, 4 lotes, swap em cópia, ondas 2 e 3, gates e REPORT. Só o último ticket tem gate humano. | P9 | Mesmo padrão dos ciclos anteriores. |

---

## 5. Contratos

### 5.A API de leitura

```go
func Ler(data []byte) (*DAG, error)
func DeV5(doc *v5.Document) (*DAG, error)
```

`Ler` testa o major pelo mesmo `ehMajor5`. Major 5 vai a `ParseV5` e depois a `DeV5`. O resto vai a `Parse`.
`DeV5` devolve o erro `ErrV5SemDado` com o nome do campo quando falta dado que o `*DAG` exige.

### 5.B Comandos

```
legoloop migrar-v5 <slug> [--dir processos] [--gravar] [--regravar]
legoloop migrar-v5 swap <slug> [--dir processos]
legoloop migrar-v5 reverter <slug> [--dir processos]
```

Códigos de saída: 0 sucesso, 1 reprovação ou conflito, 2 uso errado.
`--regravar` só vale junto com `--gravar`.

### 5.C Onde o v5 guarda o legado

- `nodes[].command`: o argv do nó `script` (destino nativo do modelo v5).
- `nodes[].runtime_binding.legacy_node`: o nó legado inteiro, com `routing`, `output`, `inputs` e o resto.
- `metadata.legacy`: o Processo legado sem os nós, com trigger, requisitos e entradas, mais `node_order` (a ordem original dos nós).

Revisão feita na execução do TICK-02.1: guardar o nó e o Processo inteiros evita lista de campos que envelhece. `dag.DeV5` reconstrói o JSON legado e chama `Parse`, e a paridade vale por construção.

O oráculo Python precisa continuar em PASS com essas chaves. O ticket de fidelidade prova isso antes de qualquer outro passo.

---

## 6. Arquivos

| Arquivo | Ação |
| :-- | :-- |
| `internal/dag/ler.go` | novo: `Ler` |
| `internal/dag/de_v5.go` | novo: `DeV5` e `ErrV5SemDado` |
| `internal/migrar/v5_fidelidade.go` | novo: enriquecimento do v5 |
| `internal/migrar/v5_swap.go` | novo: swap e reverter |
| `internal/migrar/v5_grava.go` | edição: `--regravar` com backup |
| `internal/migrar/ids.go` | edição: sem prefixo duplicado |
| `internal/migrar/sentinela_v5_test.go` | edição: prova as duas leituras |
| `cmd/legoloop/migrar_v5.go` | edição: `swap`, `reverter` e `--regravar` |
| 15 consumidores da premissa 3 | edição: troca de `dag.Parse(` por `dag.Ler(` |
| `processos/<slug>/*.v5.json`, `ids.v5.json` | regerados nos 32 e gerados nas ondas 2 e 3 |

---

## 7. Critérios de Aceite e Testes

### Épico 00: baseline
* **AC-E00.1** O baseline cobre o DAG legado, o estado e os v5 gravados. Depois dos lotes, 0 diferença no legado e no estado.

### Épico 01: leitura
* **AC-E01.1** `Ler` devolve o mesmo `*DAG` que `Parse` para os 161 DAGs legados. O v5 do piloto vira `*DAG` válido. Major desconhecido devolve erro. `Parse` do v5 ainda dá `ErrMajor5`.

### Épico 02: fidelidade e paridade
* **AC-E02.1** O v5 enriquecido guarda `command`, `routing`, trigger, requisitos e entradas. O validador Go, o oráculo Python e a cobertura continuam em PASS.
* **AC-E02.2** No piloto, `Parse(legado)` e `Ler(v5)` dão o mesmo `*DAG`, com a lista de diferenças declaradas do D3. A mesma prova roda nos 32 Processos gravados.

### Épico 03: IDs
* **AC-E03.1** (revisado pelo adiamento da D4) O alias é íntegro nos 32. O prefixo repetido só aparece quando o ID legado já começa com `nNN_`. A remoção do prefixo fica para o ciclo seguinte.

### Épico 04: regravar
* **AC-E04.1** `--regravar` move o v5 antigo para `.legoloop-bak` e grava o novo. A segunda execução igual é idempotente. Sem a bandeira, o conflito dá código 1.

### Épico 05: consumidores
* **AC-E05.1** Cada um dos 4 lotes troca as chamadas e passa em `go test` dos pacotes tocados.
* **AC-E05.B** No fim, `grep -rln 'dag\.Parse('` em `internal/`, fora de `internal/dag` e dos testes, dá 0 arquivos.

### Épico 06: swap
* **AC-E06.1** Em cópia temporária, `swap` faz `Ler` do nome do DAG legado devolver o v5. `reverter` devolve os bytes originais, com hash igual ao do baseline.

### Épico 07: ondas 2 e 3
* **AC-E07.1** Os 8 Processos da onda 2 e os 12 da onda 3 passam nos três validadores e na paridade. O REPORT conta aceitos e reprovados.

### Não funcionais
* **AC-NF.1** `taxlinter`, `funclen`, `gofmt -l`, `go vet` e `espinha verificar` sem violação no código novo. No máximo 24 `_ =` em `internal/cli` pelo método do ciclo 2 (37 sem testes, valor que já existia). O taxlinter sobre `processos/` não ganha violação nova.
* **AC-NF.2** `git diff --exit-code` em `internal/runtimev5` e em `internal/migrar/migrar.go` dá 0. Em `internal/processo`, só `projecoes.go` muda, e só a chamada.

---

## 8. Riscos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| O oráculo Python recusa `command` ou `metadata.legacy` | Alto | O ticket de fidelidade roda o oráculo primeiro. Se recusar, o ciclo para e reporta. |
| `DeV5` não recupera algum campo e o consumidor muda de comportamento | Alto | Paridade R4 nos 32 Processos e erro explícito em vez de vazio. |
| Trocar 15 consumidores quebra um pacote | Médio | 4 lotes com teste por lote. |
| O prefixo de ID depende de `internal/processo` | Médio | D4: parar e reportar. |
| `--regravar` perde um v5 | Baixo | Backup `.legoloop-bak` antes de qualquer troca. |
| O swap real afeta o piloto vivo | Médio | D8 e D9: prova em cópia e gate humano. |

---

## 9. Handoff de Governança

* Próximo: `legoloop fabricar plano` gera TICKETS, PLAN, ROUTE e DAG. Só o último ticket tem `human_gate_after: true`.
* Tickets previstos: 00.1 baseline; 01.1 IDs; 02.1 fidelidade; 03.1 `--regravar`; 04.1 `Ler` e `DeV5`; 05.1 paridade; 06.1 a 06.4 lotes de consumidores; 07.1 swap e reverter; 08.1 onda 2; 08.2 onda 3; 09.1 gates; 09.2 núcleo intacto e REPORT. A numeração segue a ordem de execução, porque o gerador recusa épicos fora de ordem.
* Fica para o ciclo 4: as 3 ferramentas de `tools/`, espelhos C2, exemplos C4, swap em massa e a virada do `fabricar`.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D1 a D12 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, os tickets do ciclo 3 podem ser gerados.*
