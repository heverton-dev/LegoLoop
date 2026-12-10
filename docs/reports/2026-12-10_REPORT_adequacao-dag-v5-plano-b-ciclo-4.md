# REPORT: adequação ao DAG v5.3, Plano B, ciclo 4

Data: 2026-12-10. Estado: aceito pelo usuário no gate humano final (resposta "1"). Decisão: manter o legado no piloto.

## Resultado

Os 14 tickets chegaram a PASSED (TICK-07.2 fecha com este REPORT e o gate).
Os 52 v5 e os 52 `ids.v5.json` foram regravados com IDs `nNN_<slug>` sem prefixo duplicado. A regra existe em duas implementações espelhadas (`idV5` em `internal/processo/v5_ondas.go` e `TabelaIDs` em `internal/migrar/ids.go`) e há paridade nos 52.
A regravação cria backup numerado (`.legoloop-bak`, `.legoloop-bak.2`, ...) e nunca toca um backup existente diferente.
O swap real do piloto `legoloop-fabricar` foi feito e revertido. Os 5 hashes do piloto voltaram idênticos (legado `0f9feca6...2289b`).
Nenhum DAG legado nem arquivo de estado mudou (`git status --short processos` sem linha fora de `*.v5.json`).
Núcleo intacto: `git diff --stat HEAD -- internal/dag internal/runtimev5 internal/migrar/migrar.go` devolve 0 linhas (AC-NF.2).

## Critérios da SPEC

- Baseline B3: `TestBaselineB3CobreOsCinquentaEDois` (52 v5, 52 ids, 75 legados, 3 arquivos de estado) e `TestBaselineB3AceitaBackupNumerado`, verdes.
- IDs: `TestIDsSemPrefixoDuplicado` exige 0 duplicados, com a exceção do segundo prefixo real (`n03_n10_frontier_engines`).
- Backup numerado e regravação: `internal/migrar/v5_regrava_test.go`.
- Leitura bruta: `TestLeituraBrutaDoDAG` e o pacote `internal/dagbruto` (`DoLegado`, conversão tolerante sem validar).
- Estado do piloto: `TestEstadoPilotoSobreviveAoSwap` e `TestEstadoPilotoReverterDevolveOsBytes`, em cópia temporária.
- Swap real: feito e revertido com prova de hash (D7).
- Pequenos: `TestPequenosForaDeOnda` fixa os 23 e `TestPequenosSaoPequenosDeVerdade` exige `ErrV5Pequeno`. Prova de sensibilidade: sem um item da lista o teste falhou.
- Gates: `go vet` (10 pacotes) rc 0, `gofmt -l` vazio, `go build ./...` rc 0. `funclen` e `taxlinter` não apontam nenhum arquivo tocado no ciclo. Os achados que eles mostram (4 do funclen em `internal/studioapps`, 387 do taxlinter) são anteriores e ficam em arquivos que o ciclo não alterou.

## Leitura bruta do DAG (D9)

A guarda `TestLeituraBrutaDoDAG` encontrou 5 leitores brutos em código de produção. Todos foram corrigidos com `internal/dagbruto.DoLegado`: `internal/prevoo/agregador.go`, `internal/assets/loops.go`, `internal/migrar/inventario.go`, `internal/migrar/v5_dry.go`, `internal/espinha/regras_extras.go`. Os leitores tolerantes não usam `dag.Ler`, porque ele valida e mudaria o comportamento deles.
Três exceções justificadas: `internal/cli/validate_studio.go`, `internal/migrar/migrar.go` e `internal/renomear/arquivos.go`.
Três ferramentas passaram a usar `dag.Ler`: `tools/adequar5por5`, `tools/ajuste5por5`, `tools/route2dag`.

## Decisão sobre manter o v5 do piloto

Decisão recomendada: reverter e manter o legado no caminho do piloto. O piloto já está revertido.
Motivo: com o swap ativo, dois testes falham e um deles está em `internal/dag`, que não pode mudar neste ciclo.
`internal/dag/legados_baseline_test.go:67` reprova com "desfecho mudou: dag: documento de major 5 não vira *DAG".
`internal/cli/legados_nivel_test.go:54` reprova com "passou sem imprimir nivel nem avisar".
Com o swap ativo, `espinha verificar` saiu com código 0 e linhas vazias (depois da correção 1 abaixo). Os pacotes `cmd/legoloop`, `internal/processo`, `internal/studio`, `internal/studioapps`, `internal/studiodoc`, `internal/mcp`, `internal/golden`, `internal/matriz`, `internal/assets` e `internal/prevoo` ficaram verdes.
Os pacotes `internal/espinha`, `internal/migrar`, `internal/dag` e `internal/cli` ficaram verdes depois do reverter (a correção 2 abaixo também foi conferida aí).
Para manter o v5 no futuro, um ciclo próprio precisa ajustar esses dois testes para o novo nome.

## Achados e correções durante o swap real

1. A espinha acusou `processo-duplicado`, porque a coleta varria `.legoloop-bak/` e via o legado guardado com o mesmo nome. Corrigi `coletarDAGsProcessos` (`internal/espinha/verificar.go`, constante `pastaBackupSwap`) com o teste vermelho `TestColetarDAGsIgnoraBackupDoSwap` antes.
2. `TestProcessosSemComandoExclusivoDoSO` (`internal/espinha/so_test.go`) usava `dag.Parse` direto e passou a usar `dag.Ler`.

## Desvios

- Os baselines dourados do gerador (`internal/processo/testdata/baseline_f5.json` e `testdata/v5/gerar_baseline.json`) foram regravados. A AC-NF.2 previa só `v5_ondas.go` e seu teste. O hash do `legoloop_fabricar` mudou porque os IDs mudaram.
- `internal/migrar/ids.go` entrou no escopo, porque `TabelaIDs` duplicava a regra de `idV5`.
- `TestIDsSemPrefixoDuplicado` ficou estrito só no TICK-03.4.
- `TestOndasV5AcervoReal` também ficou vermelho por desenho até a regravação.
- O piloto tem 3 arquivos de estado, não 4 (AC-E00.1 corrigida no baseline).
- `dagbruto`, `estado_piloto` e `pequenos` nasceram sem vermelho prévio (testes de registro, sem código novo a forçar). O `pequenos` teve prova de sensibilidade.
- `ErrConflitoV5` segue usado no swap, mas não mais na regravação.
- `internal/espinha/verificar.go`, `so_test.go` e `verificar_v5_test.go` entraram no escopo pelos achados do swap real.

## Riscos

- O acervo guarda backups numerados em `processos/`. Eles crescem a cada regravação (limite 1000 por arquivo).
- Duas implementações espelhadas da regra de IDs. A paridade é testada nos 52, mas uma terceira cópia quebraria a regra.
- O baseline B3 assume o legado no caminho do piloto. Um swap permanente exige ciclo próprio.

## Sugestões de melhoria

- Unificar `idV5` e `TabelaIDs` em uma função só, exportada por um pacote pequeno.
- Mover a pasta `.legoloop-bak` para fora de `processos/` ou ignorá-la por padrão em todo varredor, não só na espinha.
- Ensinar `legados_baseline_test.go` e `legados_nivel_test.go` a ler o legado por `dag.Ler` para liberar o swap permanente.
- Tratar os 23 Processos pequenos com um perfil v5 mínimo, se o contrato aceitar menos de 3 etapas.
- Limpar os 387 achados antigos do taxlinter e os 4 do funclen em um ticket de higiene.
