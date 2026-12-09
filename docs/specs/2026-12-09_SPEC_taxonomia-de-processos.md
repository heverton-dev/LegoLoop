---
id: SPEC-1796832371897247700
status: APPROVED
date: 2026-12-09
schema_version: 2
upstream: [INTENT-intv_1796832371897247700]
covers: [R1, R2, R3, R4, R5, R6]
---

# 📋 SPEC: Taxonomia de Processos por Composição (campo `nivel`)

> **Status:** DRAFT, aguardando o Stop-Gate 02  
> **Data:** 2026-12-09  
> **Versão:** 1.1.0  
> **Origem:** o motor `legoloop fabricar spec` gerou a v1.0.0. O texto foi reescrito contra o código real, porque o motor inventou tipos, comandos e funções.  
> **Referência da Intenção:** [docs/intents/2026-12-09_INTENT_taxonomia-de-processos.md](../intents/2026-12-09_INTENT_taxonomia-de-processos.md) (APPROVED)  
> **Alvo Primário:** `internal/dag`, `internal/taxonomy`, `internal/fabricar`, `internal/cli`, `internal/orchestrix`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  

---

## 1. Requisitos

* R1: o DAG aceita o campo opcional `nivel` com os valores NANO, MICRO, MACRO, HIPER e MEGA.
* R2: o validador calcula o nível pela composição do grafo, e o cálculo vence a declaração.
* R3: divergência entre nível declarado e calculado, e contagem de etapas fora da faixa, geram só aviso.
* R4: os 75 DAGs legados recebem nível calculado, sem nenhuma edição de arquivo.
* R5: o dicionário canônico aceita os termos de nível antes do uso.
* R6: a entrevista do fabricar propõe o nível, e o stop-gate o confirma ou o ajusta.

## 2. Fatos verificados no código

1. O parser rejeita campo desconhecido (`internal/dag/parse.go:78`). Sem o campo na struct, um DAG com `nivel` falha.
2. A struct `DAG` fica em `internal/dag/types.go:196`. Hoje não há campo de nível.
3. O nó `subprocesso` guarda o nome do processo filho em `Ref` (`internal/dag/types.go`, constante `TypeSubprocesso`).
4. O orquestrador resolve o filho por `LoopStore.Get(n.Ref)` (`internal/orchestrix/subloop.go:49`).
5. `parseSubDAG` copia a lista de campos do DAG à mão (`internal/orchestrix/subloop.go:69`, função `parseSubDAG`). Um campo novo precisa entrar ali, senão se perde no filho.
6. `internal/dag/parse.go` importa `internal/taxonomy`. Logo `taxonomy` não pode importar `dag` (ciclo). O cálculo fica em `dag`.
7. O dicionário proíbe "macro" como sinônimo de Skill (`internal/taxonomy/dictionary.json:32`).
8. Há 75 arquivos `*.dag.json` em `processos/`, e 17 deles usam nó `subprocesso`. Logo 58 são planos, sem composição.
9. A entrevista infere natureza em `internal/fabricar/natureza.go:57-68`. O nível segue o mesmo padrão.

## 3. Decisões que esta SPEC assume e o Stop-Gate 02 deve confirmar

* D1: nível de um processo composto = 1 + o maior nível entre os filhos. Profundidade 5 ou mais é MEGA. Um processo sem nó `subprocesso` recebe o nível da faixa de etapas (D3, revisada em 2026-12-09).
* D2: a faixa de etapas conta os nós folha, expandindo os subprocessos. Faixas: 1 a 3 NANO, 4 a 5 MICRO, 6 a 10 MACRO, 11 a 15 HIPER, 16 ou mais MEGA. As faixas do pedido original se sobrepõem em 3, 5, 10 e 15, e esta decisão fecha a sobreposição.
* D3 (revisada): um processo plano, sem nó `subprocesso`, recebe o nível da faixa de etapas (D2). A composição só sobe o nível de quem compõe. A revisão veio da medição nos legados: a regra original gerava 45 avisos em 73 DAGs; a revisada gera 8.

## 4. Fronteiras de Ação

### Sempre Fazer:
* Escrever o teste que falha antes do código de produção (TDD Red-Green).
* Manter o `Parse` estrito. O campo novo entra na struct, e o parser não relaxa.
* Injetar o resolvedor de filhos, e o cálculo não faz E/S.

### Perguntar Antes:
* Mudar as faixas de D2.
* Gravar `nivel` em qualquer DAG legado.

### Nunca Fazer:
* Editar um DAG legado.
* Ler arquivo externo no cálculo do nível.
* Usar o nome `natureza` para o campo (já existe em `internal/processo/processo.go`).
* Deixar stub ou `TODO` em código de produção.

## 5. Arquitetura e Costuras de Teste

```mermaid
flowchart TD
    P[Parse do DAG] --> C[CalcularNivel com Resolver]
    L[LoopStore.Get] --> C
    C --> V[legoloop validate: nivel e avisos]
    E[Entrevista do fabricar] --> N[nivel proposto]
    N --> S[Stop-Gate: proposto x calculado]
    C --> S
```

* Costura primária: `CalcularNivel` em `internal/dag/nivel.go`, com o resolvedor injetado.
* Costura secundária: `Parse` (`internal/dag/parse.go`) para o valor do campo.
* Costura terciária: o resumo do stop-gate em `internal/fabricar`.

## 6. Contrato (assinaturas)

```go
// internal/dag/nivel.go
package dag

type Nivel string

const (
	NivelNano  Nivel = "NANO"
	NivelMicro Nivel = "MICRO"
	NivelMacro Nivel = "MACRO"
	NivelHiper Nivel = "HIPER"
	NivelMega  Nivel = "MEGA"
)

var (
	ErrNivelInvalido     = errors.New("dag: nivel desconhecido")
	ErrRefNaoResolvida   = errors.New("dag: subprocesso sem filho resolvido")
	ErrCicloComposicao   = errors.New("dag: ciclo na composição de subprocessos")
)

// Resolver devolve os nós do processo filho pelo nome em Ref.
type Resolver func(ref string) ([]Node, error)

func CalcularNivel(nodes []Node, r Resolver) (Nivel, error)
func ContarEtapas(nodes []Node, r Resolver) (int, error)
func FaixaPorEtapas(etapas int) Nivel
```

Campo novo na struct `DAG`: `Nivel Nivel \`json:"nivel,omitempty"\``.

## 7. Critérios Binários de Aceite

### Épico 01: campo `nivel` no DAG

* [ ] `AC-E01.1`: Dado um DAG válido com `"nivel":"MICRO"`, quando `dag.Parse` roda, então não há erro e `d.Nivel == NivelMicro`.
* [ ] `AC-E01.2`: Dado um DAG com `"nivel":"GIGA"`, quando `dag.Parse` roda, então o erro satisfaz `errors.Is(err, ErrNivelInvalido)`.
* [ ] `AC-E01.3`: Dado um DAG sem `nivel`, quando `dag.Parse` roda, então o resultado é idêntico ao de antes da mudança.
* [ ] `AC-E01.4`: Dado um nó `subprocesso` em `parseSubDAG`, quando o filho traz `nivel`, então o campo chega ao `dag.DAG` filho.

### Épico 02: cálculo pela composição

* [ ] `AC-E02.1`: Dado um DAG sem nó `subprocesso`, então `CalcularNivel` devolve o nível de `FaixaPorEtapas` (1 a 3 NANO, 4 a 5 MICRO, 6 a 10 MACRO, 11 a 15 HIPER, 16 ou mais MEGA).
* [ ] `AC-E02.2`: Dado um DAG com 2 nós `subprocesso` cujos filhos são NANO, então devolve MICRO.
* [ ] `AC-E02.3`: Dados filhos MICRO, MACRO ou HIPER, então devolve MACRO, HIPER ou MEGA nessa ordem.
* [ ] `AC-E02.4`: Dada profundidade de composição 5 ou mais, então devolve MEGA e nunca passa disso.
* [ ] `AC-E02.5`: Dado um `Ref` que o resolvedor não acha, então devolve `ErrRefNaoResolvida`, sem pânico.
* [ ] `AC-E02.6`: Dado um ciclo entre processos, então devolve `ErrCicloComposicao`, sem laço infinito.
* [ ] `AC-E02.7`: Dada a mesma entrada, então duas chamadas devolvem o mesmo nível, sem E/S além do resolvedor.

### Épico 03: avisos

* [ ] `AC-E03.1`: Dado nível declarado diferente do calculado, quando `legoloop validate` roda, então imprime `aviso: nivel declarado X, calculado Y` e sai com código 0.
* [ ] `AC-E03.2`: Dada contagem de etapas fora da faixa do nível calculado, então imprime aviso e sai com código 0.
* [ ] `AC-E03.3`: Dado um DAG com nível coerente, então `legoloop validate` imprime `nivel: <NIVEL>` sem aviso.

### Épico 04: legados

* [ ] `AC-E04.1`: Quando `legoloop validate` roda nos 75 `*.dag.json`, então todos que passavam antes continuam passando e cada um imprime `nivel: <NIVEL>`.
* [ ] `AC-E04.2`: O SHA-256 dos 75 arquivos é idêntico antes e depois da execução.

### Épico 05: dicionário

* [ ] `AC-E05.1`: O dicionário tem o termo "Nível" com os cinco valores, e "macro" sai da lista proibida de Skill.
* [ ] `AC-E05.2`: `taxonomy.ValidateText("processo macro")` devolve zero violações.
* [ ] `AC-E05.3`: `go test ./internal/taxonomy/...` sai com código 0.

### Épico 06: entrevista e stop-gate

* [ ] `AC-E06.1`: Dada uma entrevista concluída, o plano do fabricar traz o campo `nivel_proposto`.
* [ ] `AC-E06.2`: O resumo do stop-gate mostra `nivel proposto` e `nivel calculado` lado a lado.
* [ ] `AC-E06.3`: Dado `proposto` diferente de `calculado`, então o valor gravado é o calculado e o resumo avisa a divergência.

### Não funcional

* [ ] `AC-NF.1`: `CalcularNivel` com 1000 nós e resolvedor em memória termina em até 100 ms, medido com `time.Since` no teste.

### Rastreabilidade

| Requisito | Critérios |
| :--- | :--- |
| R1 | AC-E01.1 a AC-E01.4 |
| R2 | AC-E02.1 a AC-E02.7, AC-NF.1 |
| R3 | AC-E03.1 a AC-E03.3 |
| R4 | AC-E04.1, AC-E04.2 |
| R5 | AC-E05.1 a AC-E05.3 |
| R6 | AC-E06.1 a AC-E06.3 |

## 8. Comandos e Critério de Conclusão Global

* Build: `go build -o bin/legoloop.exe ./cmd/legoloop` (recompilação fresca, AGENTS.md regra 5).
* Teste: `go test ./internal/dag/... ./internal/taxonomy/... ./internal/fabricar/... ./internal/cli/... ./internal/orchestrix/...`.
* Estático: `go vet ./...` e `gofmt -l .`.
* Legados: `legoloop validate <cada DAG>` e comparação de SHA-256.
* Espinha: `legoloop espinha verificar`.

A SPEC conclui quando todos os `AC-*` passam, `go test ./...` sai com 0, `go vet` e `gofmt -l` saem limpos, e o SHA-256 dos 75 legados não muda.

---
🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas, as decisões D1 a D3, os contratos e os critérios binários atendem à expectativa?*  
*Somente após a aprovação explícita do usuário, gerar PLAN, ROUTE e DAG.*
