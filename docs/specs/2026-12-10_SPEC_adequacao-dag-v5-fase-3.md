---
id: SPEC-adequacao-dag-v5-fase-3
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-3]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, R9, AC-E00.1, AC-E00.2, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E04.1, AC-E04.2, AC-E04.3, AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5, AC-E06.1, AC-E06.2, AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4]
---

# 📋 SPEC: Fase 3 da adequação à DAG IR-First v5.3 (SPEC, PLAN e ROUTE v3)

> **Status:** Rascunho (aguarda Stop-Gate 02)  
> **Data:** 2026-12-10  
> **Versão:** 0.1.0  
> **Autor:** Claude Code  
> **Iteração:** Adequação à DAG IR-First v5, Plano A, Fase 3  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-3.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-3.md)  
> **Alvo Primário:** `internal/processo` (montador único, SPEC v5 e cadeia v5), `internal/plangen` (Ticket e ROUTE v3), `internal/routedag` (`ConverterV5`), `schemas/route.v3.json`  
> **Consome:** INTENT APPROVED (Stop-Gate 01; P1 a P4 aceitas; o usuário exigiu que tudo siga a referência da v5.3) · **Produz:** PLAN e ROUTE da Fase 3  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`, só biblioteca padrão. Nenhuma dependência nova.
2. **A referência é a v5.3.** O oráculo congelado (`internal/dag/v5/oraculo/`) e o schema (`schemas/dag.v5.3.schema.json`) mandam. Todo documento emitido tem `version` e `registry_version` iguais a `5.3.0`. Nenhum arquivo novo cita v5.2 (AC-NF.4).
3. O validador `internal/dag/v5` é a autoridade. Todo DAG emitido passa em `v5.Validar(dados, v5.Opcoes{})` antes de sair.
4. O pacote `routedag` passa a importar `processo` (para o montador único, D18). Não há ciclo hoje: o único ponto de chamada de `routedag` fora do pacote é `internal/cli/fabricar_plano.go:164`. O AC-NF.2 prova que `processo` não importa `routedag`.
5. A saída é determinística: sem relógio, sem `math/rand`, sem depender da ordem de mapa.
6. Sem variável global mutável e sem `regexp` global novo. Funções com até 35 linhas. Sem os termos proibidos pela taxonomia em código e comentários (`fase`, `pipeline`, `loop`, `fluxo`, `task`, `bloco`, `capacidade`, `estágio`, `módulo`).
7. O valor real de `dag_id` que a Fase 2 emite é `<nome do processo>-ir-v5` e o de `status` é `generated_from_process` (`internal/processo/v5_gerar.go`, `documentoV5`). A SPEC da Fase 2 dizia `dag_id` igual ao nome; vale o código, e esta fase não muda esse valor.

---

## 2. Fronteiras de Ação

### ✅ Sempre
* Todo teste novo nasce vermelho antes do código (Red, depois Green).
* Todo campo novo do `Ticket`, da ROUTE e da `Projecoes` é aditivo, com `omitempty`.
* A ROUTE v2 e o DAG legado seguem como padrão. O v3 e o v5 nascem só por caminho novo e explícito.
* O baseline por hash (Épico 00) é gravado antes de qualquer mudança de código.

### ⚠️ Perguntar antes
* Mudar a assinatura de `Projetar`, `ProjetarV5`, `Converter` ou dos pontos de chamada de `plangen.Render`.
* Ligar `ConverterV5` a `fabricar` ou `fechar` (Fase 4).

### 🚫 Nunca
* Editar `internal/dag/v5/`, `internal/dag/parse.go`, `internal/dag/v2.go`, o oráculo ou o schema v5.3.
* Mudar um byte da saída atual de `Projetar`, de `plangen.Render` sem opção e de `routedag.Converter`.
* Inventar `execution_type`, contrato ou nó que o `Processo` não declara.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | Existe um montador único `MontarDAGV5(EntradaV5)` em `processo`. `GerarDAGV5` passa a usá-lo e a saída dele não muda um byte. | F5, D18 |
| R2 | A SPEC da cadeia v5 traz o bloco `process_conformation_analysis`, igual ao do DAG. A SPEC de `Projetar` não muda. | A3.1, P1, D21 |
| R3 | O `Ticket` aceita o bloco `V5` (contrato de entrada, contrato de saída, onda e demais dados do nó). JSON antigo continua lendo. | A3.2, F2, D19 |
| R4 | `plangen.Render` emite ROUTE v3 só com a opção `ComV5`. Sem a opção, a saída é a v2 de hoje. Existe `schemas/route.v3.json`. | A3.2, P2, F3, D20 |
| R5 | `processo.CadeiaV5(p, now)` produz SPEC v5, PLAN, ROUTE v3 e DAG v5.3 do mesmo `Processo`, com os campos v5 vindos da mesma `EntradaV5`. | P4, D22 |
| R6 | `routedag.ConverterV5(raw)` converte ROUTE v3 em DAG v5.3 válido, confere a coerência dos campos declarados e recusa ROUTE incoerente. | A3.3, D23 |
| R7 | `ConverterV5(CadeiaV5(p).RouteV3)` gera os mesmos bytes de `GerarDAGV5(p)`. | F5, P3, D24 |
| R8 | Determinismo: mesma entrada e mesma data geram os mesmos bytes (ROUTE v3 e DAG). | A3 aceite |
| R9 | Tudo segue a v5.3: o Python e o schema do oráculo aprovam o DAG de `ConverterV5`. | Exigência do usuário, F4 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D18 | Montador único | Novo `EntradaV5` (`Nome`, `Versao`, `Objetivo`, `Dominio`, `Nivel`, `CriadoEm` e `Nos`) e `NoEntradaV5` (`ID`, `LegacyID`, `Nome`, `Execucao`, `Gate`, `ScriptRef`, `Contrato`, `Esquema`, `Depende` em ids legados e `Onda`). `EntradaDe(p Processo) (EntradaV5, error)` calcula tudo com as funções da Fase 2. `MontarDAGV5(e EntradaV5) ([]byte, error)` monta a árvore, serializa e valida. `GerarDAGV5(p)` vira `EntradaDe` mais `MontarDAGV5`. O contrato de entrada de cada nó não é campo da `EntradaV5`: o montador o deriva das dependências. | Um só caminho de montagem torna a paridade (R7) verdadeira por construção. Dois montadores divergiriam (F5). |
| D19 | Bloco `V5` do `Ticket` | `Ticket.V5 *TicketV5` com `json:"v5,omitempty"`. Campos: `no_id`, `legacy_id`, `nome`, `execution_type`, `wave` (inteiro; 0 é válido), `contrato_in` (lista), `contrato_out`, `schema_ref` (`omitempty`), `script_ref`. Nil mantém o JSON de hoje. | Agrupar evita 9 campos soltos. A onda 0 da raiz sumiria com `omitempty` num inteiro solto. |
| D20 | ROUTE v3 | `schema_version` 3 e `$schema` `https://legoloop.dev/schemas/route.v3.json`. Raiz ganha `v5` (`processo_nome`, `processo_versao`, `objetivo`, `dominio`, `nivel`, `criado_em` em RFC 3339 UTC). Cada nó ganha `v5` (o `TicketV5`). `plangen.Render` ganha parâmetro variadic `opcoes ...RenderOpcao` e a opção `ComV5(RaizV5)`. Sem opção e sem `V5` nos tickets, a saída é igual à de hoje. Opção sem `V5` em todo ticket, ou `V5` em ticket sem opção, devolve `ErrV5Misto`. | Chamadas atuais compilam sem mudança. A raiz precisa de `criado_em` e do nome, que o `Render` não recebe hoje. Falhar alto evita ROUTE v3 pela metade. |
| D21 | SPEC v5 | `projetarSpecV5(p, ord)` devolve `projetarSpec` mais a subseção `### 3.1 Análise de conformação do processo (DAG v5.3)`, dentro da Seção 3, antes da Seção 4. A subseção traz um bloco JSON cercado com as 6 chaves de `process_conformation_analysis` (`analiseV5`, Fase 2). Processo com menos de 3 etapas não tem SPEC v5 (`ErrV5Pequeno`). | O bloco da SPEC e o do DAG saem da mesma função e são iguais. `projetarSpec` fica intacta. |
| D22 | Cadeia v5 | `CadeiaV5(p, now) (*CadeiaV5, error)` devolve `Spec`, `Plan`, `RouteV3`, `DAGV5` e os quatro nomes (`SpecNome`, `PlanNome`, `RouteNome`, `DAGNome`, este com sufixo `.v5.json`). Usa pasta temporária e `plangen.Render` com `ComV5`, como `projetarPlano`. `ProjetarV5` (Fase 2) não muda. | `CadeiaV5` não chama `routedag`: isso criaria ciclo (R6 depende de `processo`). A conferência fica nos testes de `routedag`. |
| D23 | `ConverterV5` | `ConverterV5(raw []byte) ([]byte, string, error)`. Exige `schema_version` 3, raiz `v5` e `v5` em todo nó. Monta a `EntradaV5` (dependência de ticket vira `legacy_id` pelo mapa dos nós), chama `MontarDAGV5` e devolve `<data>_DAG_<NOME>.v5.json`. Antes de montar confere: `legacy_id` único, dependência existente, `wave` declarado igual ao recalculado do grafo, `contrato_in` declarado igual às saídas das dependências, `contrato_out` único. Qualquer divergência devolve `ErrRouteV3` (com o nó e o campo). Não lê disco e não verifica a cadeia de assinaturas (`VerificarCadeia` segue separada). | Campo declarado vira entrada, e o que o montador recalcula vira conferência. Edição manual da ROUTE não passa em silêncio. |
| D24 | Paridade byte a byte | O critério é igualdade de bytes entre `ConverterV5(CadeiaV5(p).RouteV3)` e `GerarDAGV5(p)`. | Mais forte que a P3 da INTENT, que pedia só paridade estrutural. O montador único (D18) torna isso possível; se algum campo não couber na ROUTE, o teste mostra o campo faltante e a correção vai para o `V5` do `Ticket`. |
| D25 | Schema da ROUTE v3 | `schemas/route.v3.json` copia o v2 e acrescenta `v5` na raiz e no nó, `schema_version` com `const` 3 e `$schema` com o URL novo. Não veda chaves extras (como o v2). O teste valida a ROUTE gerada com `gate.ValidateJSONSchema` e confere os campos `v5` por teste próprio, porque esse validador ignora `enum`, `pattern` e `const`. | `gate.ValidateJSONSchema` não cobre tudo (Fase 0, I6). |

### 4.1 Ajustes em relação à INTENT (declarados para o Stop-Gate 02)

| # | INTENT | SPEC | Motivo |
| :-- | :-- | :-- | :-- |
| A1 | O `Ticket` ganha `contrato_in`, `contrato_out` e `wave` soltos. | Os três ficam dentro do bloco `V5`, junto com `no_id`, `legacy_id`, `nome`, `execution_type`, `schema_ref` e `script_ref`. | Sem esses seis campos o conversor não reconstrói o nó e a paridade (R7) falha. |
| A2 | A ROUTE sai v3 quando algum ticket traz contrato. | Sai v3 só com a opção `ComV5` e todos os tickets com `V5`. | A raiz precisa de dados que não vivem no ticket. Mistura é erro, não v3 parcial. |
| A3 | Paridade estrutural (P3). | Paridade byte a byte (D24). | Consequência do montador único. |
| A4 | O plano A3.1 diz que o `specgen` emite o bloco. | O bloco nasce em `projetarSpecV5` (P1, aprovada). | O `specgen` roda antes de existir `Processo`. |
| A5 | A INTENT não previa refatorar `GerarDAGV5`. | O refator é o D18, protegido por baseline de hash (AC-E00.1). | Evita dois montadores. |

---

## 5. Contratos

### 5.1 `TicketV5` (JSON no nó da ROUTE v3)

```json
"v5": {
  "no_id": "n01_entrevista_escopo", "legacy_id": "n01_entrevista_escopo", "nome": "Entrevista e Escopo",
  "execution_type": "agentic_cluster", "wave": 0,
  "contrato_in": [], "contrato_out": "N01N01EntrevistaEscopoIR@1.0.0",
  "schema_ref": "", "script_ref": "skills/legoloop-concepcao"
}
```

`schema_ref` some quando vazio (`omitempty`). Os valores saem de `EntradaDe`; o nome do contrato segue a regra da Fase 2 (`pascalV5(no_id) + "IR@" + versao do processo`).

### 5.2 Raiz `v5` da ROUTE v3

`processo_nome`, `processo_versao`, `objetivo` (limpo), `dominio` (natureza limpa), `nivel` e `criado_em` (RFC 3339, UTC). Mais nada: o tier, a justificativa e as ondas o montador recalcula da lista de nós.

### 5.3 Erros

| Sentinela | Pacote | Quando |
| :-- | :-- | :-- |
| `ErrV5Misto` | `plangen` | Opção `ComV5` sem `V5` em todo ticket, ou `V5` sem a opção. |
| `ErrRouteV3` | `routedag` | ROUTE que não é v3, sem raiz ou nó `v5`, ou com campo incoerente (D23). A mensagem traz o nó e o campo. |
| `ErrV5Pequeno` e `ErrV5Invalido` | `processo` (existentes) | Menos de 3 nós; DAG montado reprovou em `v5.Validar`. O `ConverterV5` repassa os dois. |

### 5.4 Subseção da SPEC v5

Texto fixo `### 3.1 Análise de conformação do processo (DAG v5.3)`, uma frase de abertura e um bloco cercado com a linguagem `json`. O JSON tem as chaves `source_process_summary`, `complexity_tier`, `atomic_decomposition_rationale`, `parallelism_opportunities_detected`, `requires_human_approval_gates` e `requires_independent_qa`, com os mesmos valores do DAG.

---

## 6. Arquivos

| Arquivo | Conteúdo |
| :-- | :-- |
| `internal/processo/v5_montar.go` | `EntradaV5`, `NoEntradaV5`, `EntradaDe`, `MontarDAGV5` (extraídos de `v5_gerar.go`). |
| `internal/processo/v5_gerar.go` | `GerarDAGV5` reduzido a `EntradaDe` mais `MontarDAGV5` (alteração interna, mesma saída). |
| `internal/processo/v5_spec.go` | `projetarSpecV5` e o bloco da subseção 3.1. |
| `internal/processo/v5_cadeia.go` | `CadeiaV5`, preenchimento dos tickets e da raiz a partir da `EntradaV5`. |
| `internal/plangen/v5.go` | `TicketV5`, `RaizV5`, `RenderOpcao`, `ComV5`, `ErrV5Misto`. |
| `internal/plangen/plangen.go`, `route.go` | `Ticket.V5`, `routeNode.V5`, `routeDoc.V5` e a opção variadic em `Render` (alteração aditiva). |
| `internal/routedag/v5.go` | `ConverterV5`, `ErrRouteV3` e as conferências da D23. |
| `schemas/route.v3.json` | Schema aditivo (D25). |
| `internal/gate/schemas_dir_test.go` | Inclui `route.v3.json` na lista de conformidade dos schemas. |
| `internal/*/*_test.go`, `testdata/` | Testes da Seção 7 e baselines por hash. |

---

## 7. Critérios de Aceite e Testes

Regra de leitura: "reprova com X" significa que o erro devolvido atravessa `errors.Is` com X. Corpus: os testes montam `Processo` de 3, 7, 8, 18 e 19 etapas, mais um caso misto (subprocesso, `human_in_the_loop` e `deterministic`) e o `processos/legoloop-fabricar.processo.json` real (7 etapas, tier `micro`, válido desde a Fase 2).

### Épico 00: Baseline antes de qualquer mudança

* [ ] `AC-E00.1`: **O DAG v5 da Fase 2 tem baseline por hash**
  * **Dado que:** o corpus e `GerarDAGV5` ainda sem refator.
  * **Quando:** o teste calcula o sha256 do DAG de cada caso.
  * **Então:** os hashes ficam gravados em `internal/processo/testdata/v5/gerar_baseline.json` (com `GRAVAR_BASELINE=1`) e o teste compara na execução normal. `go test -count=1 -run TestGerarBaseline ./internal/processo/`
* [ ] `AC-E00.2`: **O caminho legado tem baseline por hash**
  * **Dado que:** `routedag.Converter` e 3 ROUTEs de `docs/routes/`, e `plangen.Render` sobre 2 conjuntos de tickets sem `V5`.
  * **Quando:** o teste calcula o sha256 de cada saída.
  * **Então:** os hashes ficam gravados em `testdata/` de cada pacote e o teste compara. `go test -count=1 -run 'TestConverterBaseline|TestRenderBaseline' ./internal/routedag/ ./internal/plangen/`

### Épico 01: Montador único (R1)

* [ ] `AC-E01.1`: **`GerarDAGV5` não muda depois do refator**
  * **Dado que:** o baseline do `AC-E00.1`.
  * **Quando:** `GerarDAGV5` passa a usar `EntradaDe` e `MontarDAGV5`.
  * **Então:** os hashes são iguais e os testes da Fase 2 (`TestDAGV5Valido`, `TestDeterminismoV5`, `TestGeradorParidadePython`, `TestGeradorSchema`) seguem verdes. `go test -count=1 ./internal/processo/`
* [ ] `AC-E01.2`: **`MontarDAGV5` recusa entrada ruim**
  * **Dado que:** `EntradaV5` com 2 nós, com onda errada, com dependência desconhecida e com contrato repetido.
  * **Quando:** chama `MontarDAGV5`.
  * **Então:** a de 2 nós devolve `ErrV5Pequeno`; as outras devolvem `ErrV5Invalido` ou `ErrInvalido`, sem nenhum byte. `go test -count=1 -run TestMontarRecusa ./internal/processo/`

### Épico 02: SPEC v5 (R2)

* [ ] `AC-E02.1`: **A SPEC v5 traz o bloco correto**
  * **Dado que:** processos de 3, 7, 8, 18 e 19 etapas.
  * **Quando:** chama `projetarSpecV5` e lê o JSON do bloco da subseção 3.1.
  * **Então:** o tier é `micro`, `micro`, `standard`, `standard` e `enterprise`, e o bloco é igual ao `process_conformation_analysis` do DAG de `GerarDAGV5`. Processo de 2 etapas devolve `ErrV5Pequeno`. `go test -count=1 -run TestSpecConformacao ./internal/processo/`
* [ ] `AC-E02.2`: **A SPEC legada não muda e o plangen aceita a v5**
  * **Dado que:** o baseline de `Projetar` (`TestProjetarBaseline`) e uma SPEC v5.
  * **Quando:** `plangen.Render` lê a SPEC v5.
  * **Então:** o hash da SPEC legada não muda, e o `Render` gera PLAN e ROUTE sem erro e sem aviso novo. `go test -count=1 -run 'TestProjetarBaseline|TestSpecV5Render' ./internal/processo/`

### Épico 03: Ticket e ROUTE v3 (R3, R4)

* [ ] `AC-E03.1`: **O `Ticket` aceita o bloco `V5` e lê JSON antigo**
  * **Dado que:** JSON de ticket sem `v5`, com `v5` e com `wave` 0.
  * **Quando:** faz ida e volta por `encoding/json`.
  * **Então:** o sem `v5` volta igual ao original; o com `v5` guarda todos os campos; a onda 0 não some. `go test -count=1 -run TestTicketV5 ./internal/plangen/`
* [ ] `AC-E03.2`: **`Render` sem opção gera a v2 de hoje**
  * **Dado que:** o baseline do `AC-E00.2`.
  * **Quando:** `Render` roda sem opção (como os chamadores atuais).
  * **Então:** a ROUTE tem `schema_version` 2 e o hash não muda. `go test -count=1 ./internal/plangen/`
* [ ] `AC-E03.3`: **`Render` com `ComV5` gera a ROUTE v3**
  * **Dado que:** tickets com `V5` e a opção `ComV5(raiz)`; e os dois casos de mistura.
  * **Quando:** `Render` roda.
  * **Então:** a ROUTE traz `schema_version` 3, o `$schema` de `route.v3.json`, a raiz `v5` e `v5` em todo nó, na ordem dos tickets; opção sem `V5` e `V5` sem opção devolvem `ErrV5Misto`. `go test -count=1 -run TestRenderComV5 ./internal/plangen/`
* [ ] `AC-E03.4`: **O schema `route.v3.json` existe e a ROUTE gerada o cumpre**
  * **Dado que:** `schemas/route.v3.json` e uma ROUTE v3 gerada.
  * **Quando:** o teste a valida com `gate.ValidateJSONSchema` e confere os campos `v5` e `const` 3 por teste próprio.
  * **Então:** a ROUTE passa; ROUTE com `v5` sem `legacy_id` não passa na checagem própria; `route.v3.json` consta em `TestSchemasDirectoryConformity`. `go test -count=1 -run 'TestRouteV3Schema|TestSchemasDirectoryConformity' ./internal/plangen/ ./internal/gate/`

### Épico 04: Cadeia v5 no `processo` (R5, R8)

* [ ] `AC-E04.1`: **A cadeia v5 usa a mesma `EntradaV5` em tudo**
  * **Dado que:** o corpus e uma data fixa.
  * **Quando:** chama `CadeiaV5`.
  * **Então:** `RouteV3` tem um nó por etapa; `wave`, `contrato_in`, `contrato_out` e `execution_type` de cada nó são iguais aos do nó correspondente em `DAGV5` (por `legacy_id`); `DAGV5` é igual a `GerarDAGV5(p)`; `Spec` é a SPEC v5. `go test -count=1 -run TestCadeiaV5 ./internal/processo/`
* [ ] `AC-E04.2`: **Processo pequeno falha com erro tipado**
  * **Dado que:** processos de 0, 1 e 2 etapas.
  * **Quando:** chama `CadeiaV5`.
  * **Então:** devolve `ErrV5Pequeno` e nenhum documento, e não deixa arquivo na pasta temporária. `go test -count=1 -run TestCadeiaV5Pequeno ./internal/processo/`
* [ ] `AC-E04.3`: **A cadeia é determinística**
  * **Dado que:** um processo de 8 etapas e uma data fixa.
  * **Quando:** chama `CadeiaV5` 20 vezes.
  * **Então:** `Spec`, `Plan`, `RouteV3` e `DAGV5` têm hash igual nas 20 chamadas. `go test -count=1 -run TestCadeiaV5Determinismo ./internal/processo/`

### Épico 05: `ConverterV5` (R6, R7, R8)

* [ ] `AC-E05.1`: **O DAG convertido passa no validador v5.3**
  * **Dado que:** a ROUTE v3 de cada caso do corpus.
  * **Quando:** chama `ConverterV5`.
  * **Então:** `v5.Validar` aprova, o nome termina em `.v5.json` e `version` é `5.3.0`. `go test -count=1 -run TestConverterV5Valido ./internal/routedag/`
* [ ] `AC-E05.2`: **Paridade byte a byte com o gerador**
  * **Dado que:** `CadeiaV5(p)` para cada caso do corpus.
  * **Quando:** compara `ConverterV5(RouteV3)` com `GerarDAGV5(p)`.
  * **Então:** os bytes são iguais. `go test -count=1 -run TestParidadeRouteProcesso ./internal/routedag/`
* [ ] `AC-E05.3`: **ROUTE incoerente é recusada**
  * **Dado que:** uma ROUTE v3 íntegra e variantes: v2, sem raiz `v5`, nó sem `v5`, `legacy_id` repetido, dependência desconhecida, `wave` trocado, `contrato_in` trocado e `contrato_out` repetido.
  * **Quando:** chama `ConverterV5`.
  * **Então:** a íntegra passa; cada variante devolve `ErrRouteV3` com o nó e o campo na mensagem, sem nenhum byte. `go test -count=1 -run TestConverterV5Recusa ./internal/routedag/`
* [ ] `AC-E05.4`: **A conversão é determinística**
  * **Dado que:** a ROUTE v3 de um processo de 8 etapas.
  * **Quando:** chama `ConverterV5` 50 vezes.
  * **Então:** os 50 hashes são iguais. `go test -count=1 -run TestConverterV5Determinismo ./internal/routedag/`
* [ ] `AC-E05.5`: **O caminho legado segue intacto**
  * **Dado que:** o baseline do `AC-E00.2`.
  * **Quando:** `routedag.Converter`, `tools/route2dag` e `fabricar_plano` rodam depois das mudanças.
  * **Então:** os hashes não mudam e as suítes passam. `go test -count=1 ./internal/routedag/ ./tools/route2dag/ ./internal/cli/`

### Épico 06: Oráculos externos da v5.3 (R9)

* [ ] `AC-E06.1`: **O validador Python da v5.3 aprova o DAG convertido**
  * **Dado que:** o DAG de `ConverterV5` para o corpus e o `validate_dag_ir_v5.3.py` do oráculo.
  * **Quando:** o teste roda `python -I` com tempo máximo de 60 s (padrão de `internal/processo/v5_externo_test.go`).
  * **Então:** o veredicto é PASS em todo caso; `skip` se faltar o Python. `go test -count=1 -run TestConverterV5ParidadePython ./internal/routedag/`
* [ ] `AC-E06.2`: **O schema v5.3 aprova o DAG convertido**
  * **Dado que:** o DAG de `ConverterV5` e `oraculo_schema.py` com `jsonschema`.
  * **Quando:** o teste roda o script sobre cada documento.
  * **Então:** nenhum erro de schema; `skip` se faltar Python ou `jsonschema`. `go test -count=1 -run TestConverterV5Schema ./internal/routedag/`

### Requisitos não funcionais

* [ ] `AC-NF.1`: **Sem dependência nova e sem toque no núcleo**
  * **Dado que:** o diff do trabalho (a Fase 1 e a Fase 2 já têm commit).
  * **Quando:** roda `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5`.
  * **Então:** sai com 0.
* [ ] `AC-NF.2`: **Gates mecânicos e sem ciclo de importação**
  * **Dado que:** os arquivos novos e alterados de `processo`, `plangen` e `routedag`.
  * **Quando:** roda `taxlinter`, `funclen`, `go vet`, `gofmt -l` e `go list -deps ./internal/processo | grep -c internal/routedag`.
  * **Então:** zero violação nova nos pacotes tocados, `gofmt` vazio, e a contagem de `routedag` entre as dependências de `processo` é 0.
* [ ] `AC-NF.3`: **Build, espinha e suíte global verdes**
  * **Dado que:** todos os Tickets concluídos.
  * **Quando:** roda `go build -o bin/legoloop.exe ./cmd/legoloop`, `legoloop espinha verificar` e `go test -count=1 ./...` (em lotes de pacotes).
  * **Então:** todos saem com 0.
* [ ] `AC-NF.4`: **Tudo segue a referência da v5.3**
  * **Dado que:** os arquivos novos desta fase e os documentos gerados.
  * **Quando:** roda `grep -rn '5\.2' internal/routedag/v5.go internal/processo/v5_montar.go internal/processo/v5_spec.go internal/processo/v5_cadeia.go internal/plangen/v5.go schemas/route.v3.json` e confere `version` e `registry_version` do DAG de `ConverterV5`.
  * **Então:** o `grep` não acha nada (saída 1), e os dois campos valem `5.3.0`.

---

## 8. Riscos

| Risco | Mitigação |
| :-- | :-- |
| O refator de `GerarDAGV5` (D18) muda um byte da Fase 2. | Baseline por hash gravado antes (AC-E00.1) e a suíte da Fase 2 inteira (AC-E01.1). Se o hash mudar, o refator volta. |
| O `plangen` ou outro validador de SPEC recusa a subseção 3.1 ou o bloco cercado. | AC-E02.2 roda `plangen.Render` sobre a SPEC v5. O teste de SPEC dos pacotes `fabricar` e `docs/templates` roda na suíte global (AC-NF.3). |
| A ROUTE v3 não carrega algum campo e a paridade byte a byte falha. | AC-E05.2 aponta o campo. A correção entra no `TicketV5` ou na raiz `v5`, não no conversor. |
| `routedag` importar `processo` criar ciclo ou arrastar dependências pesadas. | AC-NF.2 prova que `processo` não importa `routedag`. Se o ciclo aparecer, o montador sobe para pacote próprio (decisão a levar ao usuário). |
| Mudar a assinatura variadic de `Render` quebrar quem a atribui a uma variável de função. | A busca por usos de `Render` fica no PLAN; hoje o ponto de chamada é `projetarPlano` (`projecoes.go:243`). |
| O arquivo `legoloop-fabricar.processo.json` só tem 7 etapas (tier `micro`) e não exercita o `standard`. | O corpus montado em teste cobre 8, 18 e 19 etapas. |

---

## 9. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-3.md` (e TICKETS, ROUTE e DAG), depois do Stop-Gate 02.
* **Gate de Transição:** esta SPEC só vale após a validação humana explícita no chat.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D18 a D25 e os ajustes A1 a A5 (ou aceite como estão).*  
*Somente após a aprovação explícita do usuário, o PLAN da Fase 3 pode ser escrito.*
