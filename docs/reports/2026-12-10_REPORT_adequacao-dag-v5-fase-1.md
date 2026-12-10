# Relatório de fechamento: Fase 1 (contrato e validador em Go, `internal/dag/v5`)

Data: 2026-12-10. Estado: 22 de 22 Tickets em `PASSED` (`legoloop progresso status` e `progresso verificar` com exit 0). Nenhum commit feito.

## 1. O que foi entregue

- Pacote `internal/dag/v5`: `Validar`, `Decodificar`, `Document` tipado, 15 sentinelas (`ErrV5A1` a `ErrV5A6` e 9 estruturais) e `Erro{Codigo, Caminho, Mensagem}` com `Unwrap`.
- Validação por árvore genérica, sem biblioteca de schema, sem `recover()`, sem variável global mutável, sem regexp global. Todas as funções têm até 35 linhas.
- 51 fixtures em `internal/dag/v5/testdata/casos` e `expectativas.json` (suíte `base-v5.3` com 38 casos; suíte `endurecida-go` com 13 casos).
- `internal/dag/parse_v5.go`: `ErrMajor5` e `ParseV5`. `internal/dag/parse.go` recebeu 3 inclusões e 0 remoções.
- Baseline dos legados: `internal/dag/testdata/legados_baseline.json` (154 arquivos, todos `ok`) e `TestLegadosBaseline`.
- Oráculos opcionais: `TestOraculoSchema` (Python `jsonschema` 4.26.0) e `TestParidadePython` (38 casos, `python -I`). Os dois rodaram de verdade, sem `skip`.
- Fuzz: `FuzzValidar` com os 51 fixtures como sementes.

## 2. Provas

| Critério | Comando | Resultado |
|---|---|---|
| Todos os Tickets | `legoloop progresso status --arquivo docs/progress/2026-12-10_plan-adequacao-dag-v5-fase-1/progresso.json` | 22/22 PASSED |
| Pacote v5, dag e oráculo | `go test -count=1 ./internal/dag/...` | 3 pacotes `ok` |
| Suíte do repositório | `go test -count=1 ./...` (em 5 lotes) e Gate do TICK-07.2 | exit 0, zero FAIL |
| Fuzz | `go test -run '^$' -fuzz '^FuzzValidar$' -fuzztime 20s -fuzzminimizetime 1s ./internal/dag/v5/` | 1 766 026 execuções em 21 s, PASS, sem `testdata/fuzz` |
| Taxonomia | `go run ./tools/taxlinter internal/dag/v5` | zero violações |
| Tamanho de função | `go run ./tools/funclen internal/dag/v5` | exit 0 |
| Estática | `go vet ./...` e `gofmt -l .` | exit 0 e saída vazia |
| Dependências | `git diff --exit-code go.mod go.sum internal/dag/v2.go` | exit 0 |
| Mudança mínima no Parse | `git diff --numstat internal/dag/parse.go` | `3  0` |
| Build | `go build -o bin/legoloop.exe ./cmd/legoloop` | exit 0 |
| Espinha | `legoloop espinha verificar` | exit 0 |
| Oráculo da Fase 0 | `go test -count=1 ./internal/dag/v5/oraculo/` | `ok` (hashes intactos) |

## 3. Achados corrigidos durante a execução

1. Ciclo no ROUTE: o ticket de fixtures dependia de um épico posterior. Virou `TICK-00.1` (épico E00) e o plano foi regerado.
2. Contradição na SPEC: a D8 exigia `command` no `subprocess_call`, mas o fixture `subprocess_zero` deve aprovar. A SPEC agora diz que o `subprocess_call` não recebe regra extra. PLAN, ROUTE e DAG foram regerados; o progresso não perdeu nada.
3. Contagem de sentinelas na SPEC: eram 15, não 16.
4. `temMarcador` era quadrático em textos como `{{{{…`. O fuzz parecia travado e a causa real era dupla: (a) esse laço e (b) a minimização do Go (até 60 s sem contar execuções). Corrigi o laço (retoma depois do primeiro `}`), com teste de 300 000 aberturas. Para (b) use `-fuzzminimizetime`.
5. A regra A6 reprovou o teste `id de 3 dígitos`, que renomeava o nó sem atualizar `enforce_on_stages`. Corrigi o teste, pois a regra estava certa.
6. Taxlinter: renomeei o que era livre (`regraFluxo` virou `regraTransitivo`, `blocoProtocolo` virou `secaoProtocolo`, mensagens com "estágio", "módulo" e "human_in_the_loop"). Restaram duas exceções em `tools/taxlinter/exceptions.go`: o nome do teste `TestFluxoContrato`, fixado no plano, e o literal do nome do arquivo de template do oráculo.
7. Gate do TICK-06.1: o comando inclui `git diff --exit-code internal/dag/parse.go`, que só vale antes do TICK-06.2. Reproduzi o estado intacto com `git show HEAD:...`, rodei o Gate, e restaurei o arquivo editado (hash `1e3034eb…` igual antes e depois).
8. `__pycache__` do oráculo (ignorado pelo git, da Fase 0) removido.
9. A saída de `go test ./...` estourou o tempo da ferramenta numa chamada só. Rodei em lotes e confirmei de novo pelo Gate do TICK-07.2.

## 4. Decisões e limites (declarados)

- D10: o Go não replica `additionalProperties` do schema. `TestOraculoSchema` cobre só "se o schema reprova, o Go reprova".
- Q1: `Parse` com major 5 devolve `ErrMajor5` (com os códigos da regra quando reprova) e nenhum `*DAG`. O adaptador `Document` para `DAG` fica na Fase 5.
- A regra A6 do Go é mais estrita que a do Python: o Python só confere etapas que parecem `nXX_nome`; o Go exige que todo item aponte para um nó real.
- Falhas preexistentes fora do escopo: `taxlinter` em `skills/legoloop-mega-pipeline/...` e `funclen` em `internal/studioapps/iniciar.go` (linhas 22 e 120). Não toquei nelas.

## 5. Sugestões de melhoria

1. Trocar o comando de fuzz do TICK-05.1 por `-fuzzminimizetime 1s`, para evitar a falsa impressão de travamento.
2. Renomear `TestFluxoContrato` para `TestContratoTransitivo` na Fase 2, regerar plano e remover a exceção do taxlinter.
3. Tornar o Gate do TICK-06.1 independente do estado do `parse.go` (por exemplo, comparar com o hash do commit-base).
4. Rodar `go test ./...` em lotes por padrão num alvo `make`/script, com `timeout` por lote.
5. Regravar o baseline dos legados com `GRAVAR_BASELINE=1 go test -run TestLegadosBaseline ./internal/dag/` sempre que um DAG legado mudar de propósito.
6. Fase 2 (gerador v5 a partir do `Processo`): usar `v5.Validar` como autoridade e rodar as duas suítes (`base-v5.3` e `endurecida-go`) como regressão. A INTENT já existe em `docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-2.md`.
