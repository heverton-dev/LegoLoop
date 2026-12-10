# REPORT 2026-12-10 — adequação ao DAG v5.3, parte 4

Escopo: fábrica e fechamento no DAG v5.3: `fabricar plano --dialeto`, `fabricar --dialeto`, `fechar` com validação do DAG v5 e triagem por alias.
Os Stop-Gates 01 (INTENT) e 02 (SPEC) foram aprovados com "1". Só o TICK-05.2 tem gate humano.

## Entregas por épico

- E00 baseline: `internal/cli/baseline_f4_test.go` e `internal/fechar/baseline_f4_test.go` com hashes SHA-256 em `testdata/baseline_f4.json`. Provam que o legado não mudou.
- E01 validação e alias: `internal/triagem/alias.go` (`ConferirAlias`) e `internal/cli/validate_v5.go` (`validate` despacha a versão maior 5 para `v5.Validar`).
- E02 `fabricar plano --dialeto legado|v5 --processo`: `internal/cli/fabricar_plano_v5.go`. Grava PLAN, ROUTE v3, DAG legado e o sidecar `<data>_DAG_<NOME>.v5.json`. Falha ao gravar o v5 limpa tudo.
- E03 `fabricar --dialeto`: `fabricar.Request.Dialeto` (`internal/fabricar/request.go`), `projetarDialeto` e `PlannedFile{Kind: "dag_v5"}` (`internal/fabricar/camada4.go`), `Artifacts.DagV5Path` e a flag em `internal/cli/fabricar.go`.
- E04 fechamento: `internal/fechar/dag_v5.go` (`auditDAGV5`, `exigirLegacyID`), chamada em `fecharDAG`. Paridade Skill×DAG aceita `id` ou `legacy_id` (`NoDAG.LegacyID`).
- E05 gates mecânicos e fechamento.

## Desvios e decisões

- `CadeiaV5` ganhou `Raiz plangen.RaizV5` além de `Tickets` (a D29 previa só `Tickets`). O campo evita recalcular a raiz na CLI.
- `--processo` com `--dialeto legado` é recusa com código 2. A SPEC não dizia o que fazer.
- Processo com menos de 3 etapas não tem DAG v5. A fábrica grava o legado e avisa (`fabricar.v5_pequeno`).
- O build do Go falhou de forma intermitente (cache `go-build` e Temp perdiam arquivos). Usei `GOCACHE` numa pasta da sessão. A causa raiz não foi investigada.
- `GOTMPDIR` longo quebra dois testes: barra `/` no caminho (`TestFabricar_IsDeterministic...`) e "Filename too long" no git (`TestStudioAppsHarness...`). Com o Temp padrão ambos passam.

## Achados corrigidos

- `taxlinter` acusava 4 termos em `internal/cli/studio_caderno_test.go` ("card", "tarefa") e `video_rea_test.go` ("pipeline"). São contratos externos (variável CSS, rota, nome de arquivo). Entraram em `tools/taxlinter/exceptions.go`.
- `funclen` acusava 3 funções antigas: `executeForensics` (36), `studioAppsIniciar` (40) e `studioAppsAdaptarSpec` (43). Extraí `transcreverSeVazio`, `executarIniciar` e `executarAdaptarSpec`, sem mudar comportamento. Os testes de Studio Apps e vídeo passaram.
- `funclen` aceita um diretório só. O `validation_cmd` do TICK-05.1 passa cinco, e a ferramenta olha só o primeiro. Rodei os cinco um a um, todos limpos.
- `gofmt -w` em `internal/fechar/baseline_f4_test.go` (alinhamento).

## Provas

- Legado intacto: `TestBaselineF4` passa em `cli` e `fechar`; as suites de `fabricar`, `processo`, `plangen` e `routedag` passaram.
- Novos testes: `TestValidateV5*`, `TestConferirAlias*`, `TestFabricarPlanoV5*` (inclui determinismo 20x), `TestCamada4V5*`, `TestFabricarDialetoFlag*`, `TestFecharDAGV5*`, `TestParidadeSkillDAGV5`.
- Núcleo imutável: `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5` saiu 0.
- Higiene: `taxlinter` zero, `funclen` limpo nos cinco pacotes, `go vet` dos cinco pacotes limpo, `gofmt -l` vazio, nenhum `_ =` novo, nenhum arquivo novo cita "5.2".
- Suíte global em lotes (`./internal/...`, `./tools/...`, `./cmd/...`, `./docs/...`): todos os pacotes passaram. `tools/release` precisa de ~35 a 110 s por causa da compilação cruzada e estoura o limite de 118 s quando concorre com outros.

## Sugestões de melhoria

- Fazer o `funclen` aceitar vários diretórios, para o `validation_cmd` dos tickets valer de verdade.
- Expor `--dialeto v5` em `legoloop compor` e `legoloop refinar`, que ainda projetam só o legado.
- Fazer `fechar` gravar o sidecar v5 quando o processo já nasceu em v5, em vez de só validar.
- Investigar a perda de arquivos no cache `go-build` e no Temp do host (causa raiz aberta).
- Trocar `GOTMPDIR` longo por um caminho curto nos scripts de teste, para não estourar `MAX_PATH`.
