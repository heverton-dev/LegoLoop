# REPORT: Fase 0 da adequação à DAG IR-First v5 (oráculo v5.3 e decisões)

Data: 2026-12-10. Autor: Claude Code. Upstream: INTENT, SPEC, PLAN e ROUTE `adequacao-dag-v5` (2026-12-10).

## Resultado

Os 6 tickets do PLAN foram executados e os 10 critérios da SPEC passam. Nenhum commit foi feito.

| Ticket | Entrega | Critérios |
| :-- | :-- | :-- |
| TICK-01.1 | `internal/dag/v5/oraculo/oraculo.go` e `oraculo_test.go` | AC-E01.2, AC-E01.3 |
| TICK-01.2 | 4 arquivos da v5.3 copiados; `oraculo_real_test.go` | AC-E01.1 |
| TICK-01.3 | `schemas/dag.v5.3.schema.json`; `schema_espelho_test.go` | AC-E01.4 |
| TICK-01.4 | exceções de taxonomia em `tools/taxlinter/exceptions.go`; `exceptions_oraculo_test.go` | AC-E01.5 |
| TICK-02.1 | `decisoes_test.go` (D=7, AJ=3, L=11, I=14) | AC-E02.1 a E02.3 |
| TICK-03.1 | parser, runtime e dependências intactos | AC-NF.1, AC-NF.2 |

## Provas

- `go test -count=1 ./...`: 91 pacotes `ok`, zero `FAIL` (exit 0).
- `go vet ./...`: exit 0. `gofmt -l .`: vazio. `go build -o bin/legoloop.exe ./cmd/legoloop`: exit 0.
- `git diff --exit-code internal/dag/parse.go internal/dag/v2.go go.mod go.sum`: exit 0.
- `git status --porcelain`: só `docs/*`, `internal/dag/v5/`, `schemas/dag.v5.3.schema.json` e `tools/taxlinter` (AC-NF.2).
- `legoloop validate docs/dags/2026-12-10_DAG_adequacao-dag-v5.json`: 9 nós válidos, sem ciclos.
- `legoloop espinha verificar`: exit 0.
- `sha256sum` dos 4 arquivos copiados: idêntico aos 4 hashes da SPEC.
- `go run ./tools/taxlinter internal/dag/v5/oraculo`: zero violações.

## Achados corrigidos durante a execução

1. `Esperado` como variável global foi recusado pela espinha (`global-mutavel-nao-justificada`; testes `TestVerificarRepositorioReal`, `TestGlobaisDaEspinhaEstaoJustificados`, `TestCmdEspinhaVerificarRepositorioReal`). Correção: `Esperado()` agora é função que devolve mapa novo. A SPEC foi ajustada e o PLAN, a ROUTE e o DAG foram regerados.
2. O `taxlinter` acusou `fase` em nome de constante e comentário de teste. Correção: renomeado para `caminhoSpecInicial` e `SPEC inicial`.
3. O CI roda o `taxlinter` sobre `internal`; o oráculo traz `pipeline`, `loop` e `task`. Correção: ticket `TICK-01.4` (exceção por arquivo e por termo; nenhum byte do oráculo muda).
4. `go vet` falhou uma vez por erro transitório de cache do Go (`could not import slices`); a repetição passou com exit 0.
5. O comando `legoloop rota` não gera a ROUTE a partir do PLAN (ele resolve harness sobre tickets). O fluxo correto é `legoloop fabricar plano --spec --tickets`. Uma ROUTE vazia gerada por engano foi apagada.

## Falhas preexistentes (fora do escopo, nenhum arquivo meu envolvido)

- `go run ./tools/taxlinter internal cmd loops skills docs/templates` acusa `pipeline` em `skills/legoloop-mega-pipeline/comandos/legoloop-legoloop-mega-pipeline.md` e em outros arquivos de `skills/`. O CI já falha neste passo sem a Fase 0.
- `go run ./tools/funclen internal` acusa `internal/studioapps/iniciar.go:22` (40 linhas) e `:120` (37 linhas).
- Esses arquivos não aparecem em `git status`.

## Estado dos Stop-Gates

Stop-Gate 01 (INTENT), 02 (SPEC) e 03 (PLAN) aprovados pelo usuário em 2026-12-10. `SG-E01`, `SG-E02` e `SG-FINAL` foram tratados com a autorização do usuário para executar o plano de forma integral.

## Insumo da Fase 1

A Fase 1 (validador em Go) parte de: oráculo congelado, lacunas L1-L11, inclusões I6-I14 (fixtures negativos de `testdata/`, tabela de testes com as 51 mutações, fuzz curto, códigos `ErrV5A1`..`ErrV5A6`). Fonte: Seção 17 de `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md`.
