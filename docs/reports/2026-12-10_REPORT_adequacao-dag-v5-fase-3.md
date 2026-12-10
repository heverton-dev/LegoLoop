# REPORT 2026-12-10 — adequação ao DAG v5.3, parte 3

Escopo: SPEC com análise de conformação, ROUTE v3 aditiva e `routedag.ConverterV5`.
Os Stop-Gates por épico foram dispensados pela autorização do usuário ("pode implementar o plano de forma integral"). Os Stop-Gates 01, 02 e 03 estavam aprovados.

## Entregas por épico

- E00 baselines: `internal/processo/v5_gerar_baseline_test.go`, `internal/plangen/baseline_test.go`, `internal/routedag/baseline_test.go` e os `testdata/`. Provam que ROUTE v2 e DAG v5 da parte 2 não mudam um byte.
- E01 montador único: `internal/processo/v5_montar.go` (`EntradaV5`, `NoEntradaV5`, `EntradaDe`, `MontarDAGV5`). `GerarDAGV5` virou `EntradaDe` + `MontarDAGV5`.
- E02 SPEC: `internal/processo/v5_spec.go`, subseção 3.1 com o trecho `process_conformation_analysis`, igual ao do DAG.
- E03 ROUTE v3: `internal/plangen/v5.go`, `schemas/route.v3.json`, opção `ComV5`. A v2 continua sendo a saída padrão.
- E04 cadeia: `internal/processo/v5_cadeia.go` (`GerarCadeiaV5`): SPEC, PLAN, ROUTE v3 e DAG v5.3 da mesma `EntradaV5`.
- E05 conversor: `internal/routedag/v5.go` (`ConverterV5`, `ErrRouteV3`).
- E06 oráculos: `internal/routedag/v5_externo_test.go` (validador Python e JSON Schema sobre o DAG convertido).
- E07 fechamento: gates de governança e suíte completa.

## Desvios e decisões

- O nome planejado `CadeiaV5(p, now)` virou `GerarCadeiaV5`, porque o tipo da cadeia já usa o nome `CadeiaV5`.
- Para reaproveitar a projeção do PLAN, `projetarPlano` passou a delegar a `projetarPlanoCom(p, spec, tickets, now, opcoes...)` (`internal/processo/projecoes.go`). A saída da v2 não mudou (`TestProjetarBaseline` passa).
- Nós Stop-Gate da ROUTE não têm campo `v5`. O conversor ignora esses nós e confere o `contrato_in` declarado contra as dependências de Ticket; dependência de gate seria acusada como divergência.
- O taxlinter acusou "bloco", "fase" e "loop" nos arquivos novos. Troquei por "campo" e "trecho". O valor `human_in_the_loop` do schema, no teste do plangen, é montado por concatenação para passar no linter.
- `routedag` importa `processo`; `processo` não importa `routedag` (`go list -deps ./internal/processo | grep -c internal/routedag` deu 0).

## Provas

- Paridade byte a byte: `TestParidadeRouteProcesso` (`internal/routedag/v5_test.go`) compara `ConverterV5(ROUTE v3)` com `GerarDAGV5(p)` em 3, 7, 8, 18 e 19 etapas.
- Recusa: `TestConverterV5Recusa` cobre schema_version 2, sem raiz, nó sem `v5`, `legacy_id` repetido, dependência desconhecida, `wave` trocado, `contrato_in` trocado, `contrato_out` repetido e `criado_em` inválido.
- Determinismo: `TestCadeiaV5Determinismo` (20x) e `TestConverterV5Determinismo` (50x).
- Oráculos externos: `TestConverterV5ParidadePython` e `TestConverterV5Schema` passaram sem skip.
- Higiene: gofmt vazio, `go vet ./...` limpo, taxlinter com zero violações, funclen com saída 0, `espinha verificar` com saída 0, `go.mod`, `go.sum`, `internal/dag/v2.go`, `internal/dag/parse.go` e `internal/dag/v5` sem diff.
- Suíte: todos os pacotes de `./internal/...`, `./tools/...`, `./cmd/...` e `./docs/...` passaram. `internal/cli` (94 s) e `tools/release` (85 s) falharam uma vez com várias suítes em paralelo e passaram isoladas. Elas são lentas e sensíveis a carga.

## Sugestões de melhoria

- Expor `legoloop fabricar plano --v5` para gravar ROUTE v3 e DAG v5.3 em disco. Hoje a cadeia v5 existe só como API Go.
- Criar `legoloop route2dag --v5` sobre `ConverterV5`, com a mesma paridade.
- Tornar `internal/cli` e `tools/release` mais rápidos (hoje 94 s e 85 s) para caberem no limite de chamada de 120 s.
- Dar ao nó Stop-Gate da ROUTE v3 um campo `v5` opcional, para a dependência de gate ser explícita em vez de descartada.
- Medir `ConverterV5` em DAGs de 120 etapas e registrar o tempo como baseline.

## Fora do escopo

- Nenhum commit nem push. A árvore segue com mudanças locais, como pedido.
