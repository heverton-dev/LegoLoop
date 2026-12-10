# REPORT: Fase 6 da adequação à DAG IR-First v5.3 (Studio, templates e docs)

Data: 2026-12-10
SPEC: docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-6.md (APPROVED)
PLAN: docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-6.md
Tickets: 12 (TICK-00.1 a TICK-09.2). Os 12 ficaram PASSED por `legoloop progresso validar` (`progresso status`: 12/12 PASSED). O gate humano final (TICK-09.2) foi liberado pelo usuário com a resposta "[1]".

## 1. Entregas

| Item | Entrega | Arquivo | Teste |
| :-- | :-- | :-- | :-- |
| E00 | Baseline por hash do Studio legado (3 DAGs) e de 7 arquivos de template | internal/processo/testdata/baseline_f6.json, docs/templates/testdata/baseline_f6.json | TestBaselineF6 (2 pacotes) |
| A6.1 | `TEMPLATE_DAG_V5.json`, gerado por `GerarDAGV5` de um Processo de 4 etapas (uma humana); acessor `templates.DAGV5()` | docs/templates/TEMPLATE_DAG_V5.json, templates.go | TestTemplateDAGV5 |
| A6.1 | Exceção dos dois literais de contrato nos testes de taxonomia | docs/templates/templates_test.go | TestPalavraSoltaAindaReprova |
| A6.2 | `DerivarStudio` e `ParidadeStudio` despacham pelo major da versão; v5 mapeia `execution_type` para o tipo de nó do Studio | internal/processo/paridade_studio_v5.go | TestDerivarStudioV5, TestDerivarStudioV5DependenciasEmIdDoStudio, TestParidadeStudioV5 |
| P6 | `TEMPLATE_ROUTE_V3.json` da mesma cadeia; `ConverterV5` devolve o DAG do template v5; acessor `templates.RouteV3()` | docs/templates/TEMPLATE_ROUTE_V3.json | TestTemplateRouteV3 |
| I3 | `schema_version` 2 no `TEMPLATE_ROUTE_LEGOPRESS.json` (parcial, ver desvio 2) | docs/templates/TEMPLATE_ROUTE_LEGOPRESS.json | TestTemplateRouteLegopressDeclaraSchemaVersion |
| A6.3 | Lei 20 no AGENTS.md, skill, PIPELINE_CRIACAO, `docs/dags/README.md` e `docs/templates/README.md` (seção 10) | AGENTS.md (3226 B, teto 24000) | TestDocsDialetoV5, TestAgentsTeto, `tools/skillgate` |
| A6.3 | Lei 20 registrada na espinha | espinha/registro.json, internal/espinha/leis_test.go | TestTodaLeiTemVerificador |
| Gate | Exceção do taxlinter para os dois templates v5 | tools/taxlinter/exceptions.go | taxlinter: zero violações |

## 2. Desvios da SPEC

1. D48: `depends_on` não passa direto. O DAG v5 usa ids `n01_e001` e o Studio usa o `legacy_id`. A conversão mapeia cada dependência para o id do Studio (`TestDerivarStudioV5DependenciasEmIdDoStudio`).
2. D50 e AC-E03.1: só o `TEMPLATE_ROUTE_LEGOPRESS.json` ganhou `schema_version` 2. Os dois DAG de LEGOPRESS e VIDEOREA e a peça de laço reprovaram em `dag.Parse`: o `schema_version` 2 exige `date`, `execution_strategy`, `upstream_signatures` e 16 campos por nó (`internal/dag/schema_v2.go:44`). Preencher isso muda o conteúdo do template, e a SPEC manda perguntar antes. Os três arquivos voltaram ao estado original e o baseline do diretório os protege. O teste `TestTemplatesDagLegadosSeguemSemSchemaVersion` registra o estado.
3. D46: a exceção cobre dois literais, não um. O `TEMPLATE_ROUTE_V3.json` carrega o nome do DAG em disco, `internal/caminhos/nomes.go:13`, e os testes de taxonomia o reprovavam. O `tools/taxlinter/exceptions.go` ganhou duas linhas por arquivo, no padrão das exceções v5 existentes.
4. A6.3: a Lei 20 exigiu verificador na espinha (`lei-sem-verificador`) e a lista esperada em `internal/espinha/leis_test.go`. A SPEC não previa os dois arquivos.
5. Ticket 05.1: o teste foi escrito antes do texto. No 05.2 e no 02.3 o teste já passava no primeiro run (o código de 02.1 e 02.2 cobria o requisito), então não houve vermelho.

## 3. Achados e correções

1. O comando de validação do TICK-03.1 rodou só `go test ./docs/templates/`, e a falha só apareceu nele depois do ajuste. Corrigido na hora (desvio 2).
2. O ticket 04.1 validou só `TestTemplateRouteV3`, mas o pacote inteiro reprovava na taxonomia. Achei ao rodar o pacote e corrigi (desvio 3). Sugestão: o `validation_cmd` dos tickets de template deve rodar o pacote inteiro.
3. Meu texto de comentário e o nome `AC-E05.2` num comentário batiam na regra de citação de versão; reescrevi.
4. `TestCadeiaV5Pequeno` (internal/processo) conta pastas temporárias do sistema e falha quando outro pacote roda em paralelo. Passa isolado (`go test -run TestCadeiaV5Pequeno`). Não corrigi: fora do escopo e ele já existia na Fase 4. Registrado.
5. `TestMarcarPassoEmParaleloNaoPerdeNenhumPasso` (internal/studioapps) falhou com `Access is denied` no `.lock` sob concorrência e passou isolado. Sem diff em `internal/studioapps`. Registrado.
6. `go run ./tools/taxlinter internal cmd loops skills docs/templates` reprova em 3 skills que esta fase não tocou (legoloop-mega-pipeline, legoloop-conexao-artes, legoloop-kraften-deploy). `git diff HEAD` nelas dá vazio. Registrado, não corrigido.

## 4. Provas

Tickets: `legoloop progresso status`: 12/12 PASSED.
Núcleo intacto: `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner internal/runtimev5` saiu 0.
Gates: `taxlinter internal/processo docs/templates` zero violações; `funclen` limpo nos dois diretórios; `go vet ./...` saiu 0; `gofmt -l` vazio.
Build e espinha: `go build -o bin/legoloop.exe ./cmd/legoloop` e `legoloop espinha verificar` saíram 0.
Suíte: `go test -count=1` em 2 lotes (99 pacotes), `internal/cli` (59 s) e `tools/release` (39 s). Verde, exceto os dois testes intermitentes dos achados 4 e 5, que passam isolados.
Sem commit e sem push.

## 5. Sugestões de melhoria

1. Migrar os três templates legados para `schema_version` 2 num ticket próprio do Plano B, com as variantes v5 de LEGOPRESS e VIDEOREA.
2. Tornar o `TestCadeiaV5Pequeno` hermético: medir só a pasta temporária do próprio teste (por `t.TempDir()` como base).
3. Trocar o lock do `studioapps` por espera com nova tentativa no Windows.
4. Limpar as 3 skills do achado 6 para o gate de lei 12 voltar a fechar sobre `skills`.
5. Fazer `progresso validar` imprimir a saída do comando que reprovou. Hoje só diz "reprovado no Gate" e custa um diagnóstico à parte.
6. Mostrar no Studio o orçamento de contexto e as ondas do nó v5. Hoje a projeção só leva id, nome, tipo, dependências, referência e gate.
