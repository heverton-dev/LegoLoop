---
id: SPEC-intv_1795885040202209700
status: APPROVED
date: 2026-11-28
schema_version: 2
upstream: [INTENT-intv_1795885040202209700]
covers: [R1, R2, R3, R4, R5]
---

# 📋 SPEC: Autonomia por graduação de Stop-Gates

> **Status:** Proposta para Revisão (Stop-Gate 02)  
> **Data:** 2026-11-28  
> **Versão:** 1.1.0  
> **Referência da Intenção:** [docs/intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md](../intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md) (`status: APPROVED`)  
> **Alvo Primário:** novo pacote `internal/graduacao`; ligação em `internal/matriz/generate.go:214`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Origem do texto:** motor `legoloop fabricar spec`, revisado à mão contra a INTENT (a versão do motor citava `afero` e omitia 5 decisões da INTENT).

---

## 1. Premissas Técnicas Assumidas

1. Runtime Go conforme `go.mod`, tipos nativos, zero dependências externas novas.
2. O registro é o arquivo `graduacao.json`, na pasta do Processo (`processos/<slug>/graduacao.json`). O arquivo NÃO nasce com o Processo. O sistema o cria na primeira execução de um Stop-Gate.
3. O arquivo guarda recibos em modo só de acréscimo. O sistema nunca edita nem remove um recibo gravado. O estado de cada Stop-Gate é derivado dos recibos.
4. As 3 vias (CLI, agentes e Studio) chamam o mesmo motor `internal/graduacao`. A origem do pedido fica no recibo.
5. A memória de execução (`internal/triagem`) e os anticorpos (`internal/brain`) NÃO servem de base. Eles continuam como estão.
6. O ponto de ligação com a pontuação é `internal/matriz/generate.go:214`, hoje `ScorePiece(ref, nome, texto, 0, 0)`. Essa linha passa a ler o histórico do Processo.

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries)

* **Sempre Fazer:**
  * Desenvolver via TDD estrito (teste falhando antes do código de produção).
  * Manter funções com menos de 35 linhas e uma responsabilidade.
  * Validar o `slug` do Processo e todo caminho (sem `..`, sem caminho absoluto fora da raiz). Usar `filepath.Join` e `filepath.ToSlash`.
  * Gravar o arquivo de forma atômica (arquivo temporário e renomear) com lock, como `internal/triagem`.
  * Recompilar o binário ao final de todo ticket que altera Go (AGENTS.md, regra 5).
* **Perguntar Antes:**
  * Adicionar qualquer dependência externa no `go.mod`.
  * Alterar o contrato público da CLI, da API do Studio, do DAG ou de `ROUTE.json`.
  * Mudar o N=7 ou a concordância de 100%.
  * Modificar regras globais no `AGENTS.md`.
* **Nunca Fazer:**
  * Criar funções vazias, `TODO` ou mocks em código de produção (Lei #1). Dúblês ficam em `_test.go`, só nas bordas (disco e relógio).
  * Criar `graduacao.json` no nascimento do Processo.
  * Editar ou remover recibo gravado.
  * Graduar Stop-Gate de instalação de dependências ou de publicação externa (`--confirmo-publico`), nem por pedido explícito.
  * Usar banco relacional.
  * Alterar o motor de agentes LLM ou o ciclo de fechamento da memória.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams)

O pacote `internal/graduacao` recebe o resultado de cada execução de um Stop-Gate, atualiza os recibos e devolve o estado. O pacote `internal/matriz` lê o histórico e o entrega a `ScorePiece`.

```mermaid
flowchart TD
    In1["Execução de Stop-Gate"] --> E["graduacao.Avaliar"]
    In2["Pedido explícito: CLI, agentes ou Studio"] --> P["graduacao.Pedir"]
    E --> F["processos/slug/graduacao.json"]
    P --> F
    F --> H["graduacao.Historico"]
    H --> G["matriz.Generate (generate.go:214)"]
    G --> S["ScorePiece(successRuns, totalRuns)"]
```

### Costuras de Teste
* **Costura primária:** `Avaliar(ctx, dir string, exec Execucao) (Estado, error)` em `internal/graduacao`.
* **Costura de pedido:** `Pedir(ctx, dir, gateID string, acao Acao, origem Origem) (Estado, error)`.
* **Costura de leitura:** `Historico(fs processo.FS, dir string) (aprovadas, total int, err error)`.
* **Justificativa:** as três funções isolam a regra de contagem, concordância e reversão. A leitura não depende de UI.
* **Dúblês permitidos (só nas bordas):** `processo.FS` (já existe em `internal/processo`) e o relógio injetável. Nada de `afero`.

---

## 4. Contratos de Dados & Schemas Formais

```go
// Contrato formal: tipos, erros sentinela e regras de validação.
package graduacao

import (
	"errors"
	"strings"
	"time"
)

const (
	VersaoSchema     = "graduacao.v1"
	NGraduacao       = 7 // execuções seguidas aprovadas, sem correção humana e com concordância de 100%
	ModoHumano       = "humano"
	ModoMecanico     = "mecanico"
	CategoriaComum   = "comum"
	CategoriaInstala = "instalacao_dependencias"
	CategoriaPublica = "publicacao_externa"
)

var (
	ErrGraduacaoInvalida = errors.New("graduacao: dados inválidos")
	ErrGateImune         = errors.New("graduacao: este Stop-Gate nunca gradua")
)

// Execucao é o resultado de uma execução de Stop-Gate, medido pelo motor.
type Execucao struct {
	GateID        string
	Categoria     string
	AprovadoHumano bool   // o humano aprovou
	Corrigiu      bool   // o humano precisou corrigir antes de aprovar
	SombraConcorda bool  // o teste mecânico em sombra concordou com o humano
	FalhaMecanica bool   // o teste mecânico falhou com o gate já graduado
	ContratoHash  string // hash do contrato de entrada e saída do Processo
}

// Recibo é uma linha imutável do registro.
type Recibo struct {
	Seq          int       `json:"seq"`
	Em           time.Time `json:"em"`
	GateID       string    `json:"gate_id"`
	Evento       string    `json:"evento"`  // execucao | graduou | reverteu | recusou
	Origem       string    `json:"origem"`  // automatico | cli | agente | studio
	Motivo       string    `json:"motivo"`  // falha_mecanica | contrato_mudou | pedido | discordancia | correcao_humana | n_atingido | imune
	Consecutivas int       `json:"consecutivas_apos"`
}

// Estado é derivado dos recibos de um Stop-Gate.
type Estado struct {
	GateID       string `json:"gate_id"`
	Modo         string `json:"modo"`
	Consecutivas int    `json:"consecutivas"`
	Aprovadas    int    `json:"aprovadas"`  // execuções aprovadas sem correção
	Execucoes    int    `json:"execucoes"`  // total de execuções
	ContratoHash string `json:"contrato_hash"`
}

type Registro struct {
	Schema  string   `json:"schema_version"`
	Processo string  `json:"processo"`
	Gates   map[string]Estado `json:"gates"`
	Recibos []Recibo `json:"recibos"`
}

func (r Registro) Validate() error {
	if r.Schema != VersaoSchema || strings.TrimSpace(r.Processo) == "" {
		return ErrGraduacaoInvalida
	}
	for id, e := range r.Gates {
		if strings.TrimSpace(id) == "" || e.Execucoes < e.Aprovadas || e.Consecutivas < 0 {
			return ErrGraduacaoInvalida
		}
	}
	return nil
}
```

Regra de histórico: `successRuns` é a soma de `aprovadas` e `totalRuns` é a soma de `execucoes` de todos os Stop-Gates do Processo. Processo sem `graduacao.json` mantém `(0, 0)` e o histórico neutro de 0,50.

---

## 5. Critérios Binários de Aceite (BDD)

### Épico 01 — Registro e contagem

* [x] `AC-E01.1`: **O arquivo nasce tarde.**
  * **Dado que:** um Processo novo não tem `graduacao.json`.
  * **Quando:** o primeiro Stop-Gate executa.
  * **Então:** o sistema cria `graduacao.json` com 1 recibo `execucao`. A criação do Processo não cria o arquivo.
* [x] `AC-E01.2`: **Conta execução limpa.**
  * **Dado que:** o Stop-Gate está em modo `humano` com 3 execuções seguidas.
  * **Quando:** uma execução tem `AprovadoHumano`, `Corrigiu=false` e `SombraConcorda=true`.
  * **Então:** `consecutivas` passa a 4 e `aprovadas` e `execucoes` aumentam em 1.
* [x] `AC-E01.3`: **Gradua na sétima.**
  * **Dado que:** o Stop-Gate tem 6 execuções seguidas limpas.
  * **Quando:** a 7ª execução é limpa.
  * **Então:** `modo` vira `mecanico` e o sistema grava o recibo `graduou` com origem `automatico`.
* [x] `AC-E01.4`: **Seis não bastam.**
  * **Dado que:** o Stop-Gate tem 5 execuções seguidas limpas.
  * **Quando:** a 6ª execução é limpa.
  * **Então:** `modo` continua `humano` e `consecutivas` vale 6.
* [x] `AC-E01.5`: **Discordância zera a sequência.**
  * **Dado que:** o Stop-Gate tem 6 execuções seguidas limpas.
  * **Quando:** a próxima execução tem `SombraConcorda=false`.
  * **Então:** `consecutivas` volta a 0 e `modo` continua `humano`.
* [x] `AC-E01.6`: **Correção humana zera a sequência.**
  * **Dado que:** o Stop-Gate tem 4 execuções seguidas limpas.
  * **Quando:** a próxima execução tem `Corrigiu=true`.
  * **Então:** `consecutivas` volta a 0.

### Épico 02 — Pedido explícito e reversão

* [x] `AC-E02.1`: **Pedido explícito gradua.**
  * **Dado que:** o Stop-Gate comum está em modo `humano` com contador 0.
  * **Quando:** `Pedir` recebe a ação `graduar` com origem `cli`, `agente` ou `studio`.
  * **Então:** `modo` vira `mecanico` e o recibo `graduou` guarda a origem e o motivo `pedido`.
* [x] `AC-E02.2`: **Falha mecânica reverte.**
  * **Dado que:** o Stop-Gate está em modo `mecanico`.
  * **Quando:** uma execução tem `FalhaMecanica=true`.
  * **Então:** `modo` vira `humano`, `consecutivas` vira 0 e o recibo `reverteu` traz o motivo `falha_mecanica`.
* [x] `AC-E02.3`: **Mudança de contrato reverte.**
  * **Dado que:** o Stop-Gate está em modo `mecanico` com `contrato_hash` "A".
  * **Quando:** uma execução chega com `ContratoHash` "B".
  * **Então:** `modo` vira `humano`, `consecutivas` vira 0 e o recibo traz o motivo `contrato_mudou`.
* [x] `AC-E02.4`: **Pedido explícito reverte.**
  * **Dado que:** o Stop-Gate está em modo `mecanico`.
  * **Quando:** `Pedir` recebe a ação `reverter`.
  * **Então:** `modo` vira `humano`, `consecutivas` vira 0 e o recibo traz o motivo `pedido`.
* [x] `AC-E02.5`: **Contador recomeça do zero.**
  * **Dado que:** um Stop-Gate acabou de reverter.
  * **Quando:** 6 execuções limpas ocorrem em seguida.
  * **Então:** `modo` continua `humano`. A 7ª execução limpa gradua de novo.

### Épico 03 — Recibo e pontuação

* [x] `AC-E03.1`: **Só de acréscimo.**
  * **Dado que:** `graduacao.json` tem N recibos.
  * **Quando:** qualquer operação grava um novo recibo.
  * **Então:** os N recibos anteriores ficam idênticos byte a byte e o novo recibo tem `seq` igual a N+1.
* [x] `AC-E03.2`: **A pontuação lê o histórico.**
  * **Dado que:** o Processo tem `aprovadas`=7 e `execucoes`=8 somadas.
  * **Quando:** `matriz.Generate` pontua a peça desse Processo.
  * **Então:** `Rating.Dimensions.History` vale 0,88.
* [x] `AC-E03.3`: **Sem arquivo, nota neutra.**
  * **Dado que:** o Processo não tem `graduacao.json`.
  * **Quando:** `matriz.Generate` pontua a peça.
  * **Então:** `Rating.Dimensions.History` vale 0,50, como hoje.

### Requisitos não funcionais

* [x] `AC-NF.1`: **Stop-Gate crítico nunca gradua.**
  * **Dado que:** um Stop-Gate de categoria `instalacao_dependencias` ou `publicacao_externa` tem 100 execuções limpas.
  * **Quando:** `Avaliar` roda ou `Pedir` recebe `graduar`.
  * **Então:** `modo` continua `humano`. `Pedir` devolve `ErrGateImune` e o comando sai com exit code 2. O sistema grava o recibo `recusou` com o motivo `imune`.
* [x] `AC-NF.2`: **Caminho seguro.**
  * **Dado que:** o `slug` do Processo contém `..` ou caminho absoluto.
  * **Quando:** o sistema resolve o caminho de `graduacao.json`.
  * **Então:** a operação falha com erro e nenhum arquivo é gravado.
* [x] `AC-NF.3`: **Arquivo corrompido não perde recibos.**
  * **Dado que:** `graduacao.json` tem JSON inválido.
  * **Quando:** o sistema lê o arquivo.
  * **Então:** o sistema copia o arquivo para `graduacao.json.legoloop-bak`, devolve erro claro e não grava por cima.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Registro `graduacao.json` criado na primeira execução, só de acréscimo | `AC-E01.1`, `AC-E03.1`, `AC-NF.2`, `AC-NF.3` |
| `R2` | Graduação por 7 execuções seguidas, sem correção e com 100% de concordância | `AC-E01.2` a `AC-E01.6` |
| `R3` | Graduação e reversão por pedido explícito, nas 3 vias | `AC-E02.1`, `AC-E02.4` |
| `R4` | Reversão por falha ou mudança de contrato, com contador zerado | `AC-E02.2`, `AC-E02.3`, `AC-E02.5` |
| `R5` | Histórico alimenta a pontuação; Stop-Gates críticos nunca graduam | `AC-E03.2`, `AC-E03.3`, `AC-NF.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./...`
* **Estática e formatação:** `go vet ./...` e `gofmt -l .` (saída vazia).
* **Dependências intactas:** `git diff --exit-code go.mod go.sum`
* **Busca de não autorizados:** `grep -nE "alert\(|confirm\(|prompt\("` no front do Studio deve dar zero.

### Critério de Done Global
A especificação é **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios `AC-E{N}.{M}` e `AC-NF.{K}` estiverem atendidos (`[x]`).
- [ ] O comando de **Test** passar com exit code 0.
- [ ] `go vet ./...` e `gofmt -l .` não reportarem nada.
- [ ] O comando de **Build** recompilar com sucesso `bin/legoloop.exe`.
- [ ] Zero arquivos temporários ou órfãos residuais.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas, as fronteiras, os contratos e os critérios binários acima atendem à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar o PLAN e a ROUTE.*
