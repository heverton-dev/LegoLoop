---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-4
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-4]
covers: [R1, R2, R3, R4, R5, R6, AC-E00.1, AC-E01.1, AC-E02.1, AC-E02.2, AC-E03.1, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-E06.1, AC-NF.1, AC-NF.2]
---

# SPEC: Plano B, ciclo 4 (IDs, ferramentas e swap real do piloto)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D1 a D10)
> **Data:** 2026-12-10
> **Autor:** Claude Code
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-4.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-plano-b-ciclo-4.md)
> **Alvo Primário:** `internal/processo` (só `idV5`), `internal/migrar` (backup numerado, swap real) e `tools/` (3 ferramentas)
> **Consome:** INTENT APPROVED (P1 a P8 aceitas, mudança em `internal/processo` e swap real autorizados) · **Produz:** TICKETS, PLAN, ROUTE e DAG do ciclo 4

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova.
2. `idV5` monta o ID do nó como `nNN_slug` a partir do ID legado (`internal/processo/v5_ondas.go:42`). Quando o ID legado já começa com `nNN_`, o v5 repete o prefixo: `n01_n01_entrevista_escopo`. O montador compara o ID declarado com o calculado (`internal/processo/v5_montar.go:119`). Os dois lados usam `idV5`, então corrigir `idV5` corrige os dois.
3. `idV5` tem 1 chamada de produção (`internal/processo/v5_contratos.go:9`) e 1 teste (`internal/processo/v5_ondas_test.go:26`). O ciclo 3 documentou 87 nós com prefixo duplicado (`TestIDsSemPrefixoDuplicado`).
4. O estado do piloto guarda IDs do legado: `triagem.json` tem 14 ocorrências de `"nNN_`, e `memoria_execucao.json` e `anticorpos.json` têm 0. `dag.Ler` devolve o nó legado inteiro (`runtime_binding.legacy_node`), com o ID legado. O estado continua válido sem alias, e a prova por hash confirma.
5. **Achado da SPEC: a segunda regravação colide com o backup.** Os 32 v5 do ciclo 2 já têm `*.v5.json.legoloop-bak`. `RegravarV5` dá `ErrConflitoV5` quando o backup existe com conteúdo diferente (`internal/migrar/v5_regrava.go`, `conferirBackup`). Regravar os 32 de novo falha sem uma regra nova de backup (D3).
6. Três ferramentas chamam `dag.Parse`: `tools/adequar5por5/main.go:58`, `tools/ajuste5por5/main.go:48`, `tools/route2dag/main.go:41`. `TestConsumidoresUsamLer` varre só `internal` e `cmd` (`internal/migrar/consumidores_test.go:62`).
7. O swap e o reverter existem (`internal/migrar/v5_swap.go`) e passaram em cópia temporária. O piloto é `legoloop-fabricar`.
8. Pacotes que não mudam: `internal/dag`, `internal/runtimev5`, `internal/migrar/migrar.go`. Em `internal/processo` muda só `v5_ondas.go` e o teste dele.
9. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash antes e depois: DAG legado, os 4 arquivos de estado do piloto e os v5 gravados.
* Backup antes de qualquer troca de arquivo gerado.

### Perguntar antes
* O swap real do piloto (gate humano imediatamente antes do comando, D6).
* Qualquer mudança fora dos pacotes das premissas 6 e 8.

### Nunca
* Editar ou sobrescrever o DAG legado ou os arquivos de estado de um Processo.
* Apagar um v5 ou um backup.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | As 3 ferramentas de `tools/` leem pelo `dag.Ler`. A guarda `TestConsumidoresUsamLer` cobre `tools/`. | P6 |
| R2 | Os IDs v5 não repetem o prefixo `nNN_` do legado. O alias `ids.v5.json` continua íntegro. | P2 |
| R3 | `--regravar` guarda o v5 e o `ids.v5.json` antigos em backup numerado, sem nunca perder um backup anterior. | P2, premissa 5 |
| R4 | Os 52 v5 são regravados com os IDs novos e passam nos três validadores, no montador, no alias e na paridade. | P2 |
| R5 | O estado do piloto segue válido depois do swap, provado por hash e por leitura dos IDs. | P3 |
| R6 | O swap real do piloto e o reverter real são provados no acervo vivo, com o gate humano antes. | P4, P5 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D1 | `idV5` tira o prefixo `^n\d{2,3}_` do ID legado antes de aplicar `slugV5`. O índice continua dando a unicidade. Exemplo: `n01_entrevista_escopo` na posição 1 vira `n01_entrevista_escopo`. | R2 | Muda uma função só, e o montador e o validador usam a mesma. |
| D2 | O teste `TestIDsSemPrefixoDuplicado` passa de "documenta 87" para "exige 0". O teste de `idV5` ganha casos com prefixo de 2 e de 3 dígitos e sem prefixo. | R2 | O teste nasce vermelho e prova a correção. |
| D3 | Backup numerado: o primeiro backup é `<arquivo>.legoloop-bak`. Se ele existe com conteúdo diferente, o novo vai para `.legoloop-bak.2`, depois `.3`, e assim por diante. Backup existente nunca é tocado. Arquivo igual ao novo continua sendo no-op. | R3 | Resolve a colisão da premissa 5 sem apagar histórico. |
| D4 | O baseline B3 aceita backups numerados no glob e confere o hash de cada um contra o v5 que ele guarda. | R3 | O teste atual só conhece o sufixo simples. |
| D5 | A regravação dos 52 usa o binário com `migrar-v5 onda <0\|1\|2\|3> --gravar --regravar`, onda por onda, e roda a prova de cada onda antes da seguinte. Entre o ticket 02.1 e a regravação, `TestOndaZeroV5`, `TestOndaUmV5`, `TestOndaDoisV5`, `TestOndaTresV5` e `TestParidadeV5` ficam vermelhos por desenho, porque comparam o v5 gravado com o montador novo. Eles voltam verdes onda por onda. | R4 | Mesmo padrão do ciclo 3. |
| D6 | O gate humano abre depois da prova do estado (ticket 04.1) e antes do swap real. A resposta decide: [1] executar o swap real do piloto, [2] personalizar, [0] cancelar. O swap real roda `migrar-v5 legoloop-fabricar --swap`. | R6 | Cumpre a pausa antes de ação com efeito no acervo vivo. |
| D7 | Depois do swap real: rodar `legoloop espinha verificar` (código 0), `go test` de `internal/espinha` e de `cmd/legoloop`, e um teste que lê o DAG trocado do piloto por `dag.Ler`. Em seguida, `--reverter`, e provar o hash do legado igual ao baseline. A decisão de manter o v5 no lugar fica no REPORT, para o usuário. | R6, P5 | O reverter real é a prova de que o piloto volta ao estado de antes. |
| D8 | Os 23 Processos pequenos não migram. Um teste fixa a lista e o motivo "pequeno demais para o DAG v5 (mínimo 3 etapas)". Se a lista mudar, o teste falha. | P7 | Registro mecânico, sem mudar o contrato do v5. |
| D9 | Uma busca por leitura do DAG sem `dag.Ler` (`json.Unmarshal` de `dag.DAG` e `os.ReadFile` do nome do DAG legado) em código de produção entra como teste de guarda com lista de exceções justificadas. O resultado vai para o REPORT. | R5, P8 | Cobre o risco da premissa 4 do REPORT do ciclo 3. |
| D10 | Um ciclo único: baseline, ferramentas, IDs, backup numerado, regravação dos 52, busca de leitura bruta, prova do estado, swap real, pequenos, gates e REPORT. Gate humano antes do swap real e no último ticket. | P8 | Mesmo padrão dos ciclos anteriores. |

---

## 5. Contratos

### 5.A `idV5`

```go
func idV5(indice, total int, id string) string
```

O ID do nó continua `n<índice>_<slug>`. O `<slug>` não carrega o prefixo `nNN_` ou `nNNN_` que o ID legado trouxer. Se sobrar string vazia, o resultado usa `etapa`, como hoje.

### 5.B Backup numerado

```
<arquivo>.legoloop-bak      primeiro backup
<arquivo>.legoloop-bak.2    segundo backup, se o primeiro já existe
<arquivo>.legoloop-bak.N    e assim por diante
```

O nome livre mais baixo recebe o backup. A recusa por conflito deixa de existir para backup. Ela continua para o v5 e para o `ids.v5.json` sem `--regravar`.

### 5.C Comandos

```
legoloop migrar-v5 <slug> [--dir processos] [--gravar [--regravar]]
legoloop migrar-v5 <slug> --swap [--dir processos]
legoloop migrar-v5 <slug> --reverter [--dir processos]
legoloop migrar-v5 onda <0|1|2|3> [--dir processos] [--gravar [--regravar]]
```

Nenhuma flag nova. Códigos de saída: 0 sucesso, 1 reprovação ou conflito, 2 uso errado.

---

## 6. Arquivos

| Arquivo | Ação |
| :-- | :-- |
| `internal/processo/v5_ondas.go` | edição: `idV5` sem prefixo duplicado |
| `internal/processo/v5_ondas_test.go` | edição: casos de prefixo |
| `internal/migrar/ids_alias_test.go` | edição: `TestIDsSemPrefixoDuplicado` passa a exigir 0 (linha 38) |
| `internal/migrar/v5_regrava.go` | edição: backup numerado |
| `internal/migrar/v5_regrava_test.go` | edição: testes do backup numerado |
| `internal/migrar/baseline_b3_test.go` | edição: glob e hash dos backups numerados |
| `internal/migrar/consumidores_test.go` | edição: cobre `tools/` |
| `internal/migrar/leitura_bruta_test.go` | novo: guarda de leitura sem `dag.Ler` |
| `internal/migrar/estado_piloto_test.go` | novo: prova do estado depois do swap |
| `internal/migrar/pequenos_test.go` | novo: lista fixa dos 23 |
| `tools/adequar5por5/main.go`, `tools/ajuste5por5/main.go`, `tools/route2dag/main.go` | edição: `dag.Parse` vira `dag.Ler` |
| `processos/<slug>/*.v5.json`, `ids.v5.json` e backups | regravados nos 52; backups novos são arquivos novos |
| DAG legado de `processos/legoloop-fabricar/` | movido pelo swap real e devolvido pelo reverter (D6, D7) |

---

## 7. Critérios de Aceite e Testes

### Épico 00: baseline
* **AC-E00.1** O baseline cobre o DAG legado, os 4 arquivos de estado do piloto e os 52 v5. Depois de cada épico, 0 diferença no legado e no estado.

### Épico 01: ferramentas
* **AC-E01.1** `grep -rln 'dag\.Parse('` em `tools/`, fora de testes, dá 0 arquivos. `TestConsumidoresUsamLer` varre `internal`, `cmd` e `tools`. Os testes de cada ferramenta passam.

### Épico 02: IDs e backup
* **AC-E02.1** `idV5` não repete prefixo: casos com 2 dígitos, 3 dígitos e sem prefixo. `TestIDsSemPrefixoDuplicado` exige 0 nós com prefixo duplicado. Os testes de `internal/processo` passam.
* **AC-E02.2** `RegravarV5` com backup `.legoloop-bak` já existente e diferente grava o novo em `.legoloop-bak.2` e não toca o primeiro. A segunda execução igual é no-op. O baseline B3 aceita os numerados.

### Épico 03: regravação dos 52
* **AC-E03.1** Os 52 v5 têm IDs sem prefixo duplicado e passam nos três validadores, no montador e no alias. `TestParidadeV5` passa nos 52, com a lista de diferenças vazia. Cada v5 antigo existe em backup, e `git status --short processos` não mostra modificação em arquivo versionado.

### Épico 04: leitura bruta e estado
* **AC-E04.1** A guarda de leitura bruta lista os pontos de produção que leem o DAG sem `dag.Ler`. Cada ponto está corrigido ou tem exceção com motivo.
* **AC-E04.2** Em cópia do piloto com o swap feito, os hashes de `triagem.json`, `memoria_execucao.json` e `anticorpos.json` não mudam, e cada ID de `triagem.json` existe em `Ler` do DAG trocado.

### Épico 05: swap real
* **AC-E05.1** Depois do gate, `migrar-v5 legoloop-fabricar --swap` sai com código 0. `Ler` do nome do DAG legado devolve o piloto. `legoloop espinha verificar` sai com código 0, e os testes de `internal/espinha` e `cmd/legoloop` passam.
* **AC-E05.2** `--reverter` sai com código 0 e o hash do DAG legado volta igual ao baseline. O estado do piloto segue com o mesmo hash.

### Épico 06: pequenos
* **AC-E06.1** O teste lista os 23 Processos C1 que o dry-run reprova por "pequeno demais" e falha se a lista mudar. O REPORT cita a lista.

### Não funcionais
* **AC-NF.1** `taxlinter`, `funclen`, `gofmt -l`, `go vet` e `espinha verificar` sem violação no código novo. `_ =` em `internal/cli` não passa de 37. O taxlinter sobre `processos/` não passa de 81.
* **AC-NF.2** `git diff --exit-code` em `internal/dag`, `internal/runtimev5` e `internal/migrar/migrar.go` dá 0 neste ciclo. Em `internal/processo`, só `v5_ondas.go` e `v5_ondas_test.go` mudam.

---

## 8. Riscos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| Outro código de `internal/processo` ou `cli` depende do ID duplicado | Médio | Os testes dos pacotes que usam v5 rodam depois do ticket 02.1. A regravação só começa com os outros testes verdes (as provas das ondas ficam vermelhas por desenho, ver D5). |
| Regravar mexe nos 52 v5 e perde um original | Alto | D3: backup numerado, nunca sobrescrito. Hash de cada backup no baseline. |
| O swap real afeta o piloto vivo | Alto | D6: gate humano antes. D7: reverter provado logo depois. Backup em `.legoloop-bak/`. |
| Algum comando do dia a dia lê o piloto trocado de outro jeito (o `--dry-run` do fabricar cria Processo novo e não serve de prova) | Médio | A prova usa a espinha, os testes dos pacotes e a leitura por `dag.Ler`. O ticket 04.1 lista os pontos de leitura bruta antes do gate. |
| Pré-checagens da espinha (`dagBruto`) divergem no v5 trocado | Baixo | Já provado nos 52 v5 por `TestVerificarUmDAGLeOV5ComoOLegado`. |

---

## 9. Handoff de Governança

* Próximo: `legoloop fabricar plano` gera TICKETS, PLAN, ROUTE e DAG. O gate humano abre depois do ticket 04.1 (antes do swap real) e no último ticket.
* Tickets previstos: 00.1 baseline; 01.1 ferramentas e guarda; 02.1 `idV5`; 02.2 backup numerado; 03.1 a 03.4 regravação das ondas 0 a 3; 04.1 leitura bruta; 04.2 estado do piloto; 05.1 swap real e reverter; 06.1 pequenos; 07.1 gates; 07.2 núcleo intacto e REPORT. A numeração segue a ordem de execução.
* Fica para o ciclo 5: swap das ondas 1 a 3, espelhos C2, exemplos C4 e a virada do `fabricar`.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D1 a D10 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, os tickets do ciclo 4 podem ser gerados.*
