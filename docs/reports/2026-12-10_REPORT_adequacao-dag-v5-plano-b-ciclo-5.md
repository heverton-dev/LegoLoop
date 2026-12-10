# REPORT: adequação ao DAG v5.3, Plano B, ciclo 5 (swap permanente do piloto)

Data: 2026-12-10. Estado: 9/9 tickets PASSED. Gate humano final pendente.

## Resultado
- O piloto `legoloop-fabricar` está trocado: o v5 ocupa `pipeline.dag.json`; o legado está em `processos/legoloop-fabricar/.legoloop-bak/pipeline.dag.json`.
- Hash do legado no backup: `0f9feca635fa44c1333dfa590cc4d10ac61db83159ff0e6c1fac3b83ae92289b` (igual ao de antes do swap).
- `go test -count=1` nos 102 pacotes, em 5 blocos, com o piloto trocado: rc 0 em todos (após corrigir dois testes novos, ver desvios).
- `espinha verificar` com o binário atual (`legoloop-b4.exe`): rc 0 e zero linhas.
- `go build ./...`, `go vet` dos 6 pacotes tocados e `gofmt -l internal`: limpos.
- `tools/funclen`: só acusa 4 funções em `internal/studioapps`, que este ciclo não tocou.
- Produção intacta: `internal/runtimev5` e `internal/migrar/migrar.go` sem diff; nenhum `.go` de produção é mais novo que o INTENT do ciclo 5. Os 8 `.go` de produção modificados no `git status` vêm do ciclo 4 e já estavam sujos no início da sessão.

## Os 24 testes ajustados (todos `_test.go`)
- artefato: `TestDAGsDoCicloContinuamValidos`.
- cli: `TestLegadosRecebemNivelSemMudarArquivo`.
- dag: `TestLegadosBaseline`, `TestDAGsDoRepositorioValidam`.
- dagbruto: `TestDoLegadoDeixaOLegadoIgual`, `TestDoLegadoConverteOV5`.
- gate: `TestSchemaV2AceitaDialetos`.
- migrar (17): `TestBaselineB1`, `B2`, `B3`, `TestEstadoPilotoSobreviveAoSwap`, `TestEstadoPilotoReverterDevolveOsBytes`, `TestOndaZeroV5`, `TestParidadeV5Piloto`, `TestParidadeV5`, `TestPequenosForaDeOnda`, `TestSentinelaV5`, `TestFidelidadeV5`, `TestSwapV5FazLerDevolverOV5`, `TestReverterV5DevolveOsBytesOriginais`, `TestSwapV5SemV5Recusa`, `TestSwapV5DuasVezesRecusa`, `TestReverterV5ComV5NoCaminhoRecusa`.
- Novos auxiliares e testes: `internal/migrar/piloto_estados_test.go` (`caminhoDoLegado`, `caminhoDoV5`, `temV5`, `TestPilotoEstadosDoisEstados`, `TestPilotoEstadosSemV5`), `restaurarEstadoLegado` em `v5_swap_test.go`, `TestSchemaV2AceitaV5Convertido`, `TestValidateAceitaV5DoPiloto`.

## Desvios
- D5: as provas vermelhas dos tickets de ajuste são a medição do TICK-00.2 (o vermelho já existia).
- Progresso regenerado após replanejar (D2); 00.1 e 00.2 refeitos com nota.
- A medição achou 24 testes vermelhos; a D2 previa até 3. O usuário aprovou ajustar todos em 4 tickets.
- Dois testes novos (`cli` e `gate`) liam `pipeline.dag.v5.json` por nome e falharam sob o swap. Corrigi no TICK-02.1 para ler o v5 nos dois estados.
- O baseline B1 e o B3 só provaram o estado trocado no swap real do 02.1.

## Riscos
- `bin/legoloop.exe` está defasado: com o piloto trocado, `espinha verificar` acusa `processo-duplicado` (`.legoloop-bak`). O binário `legoloop-b4.exe` tem a correção. Ganchos que chamam `bin/legoloop.exe` acusarão falso positivo até recompilar.
- Restam resíduos em `processos/legoloop-fabricar/`: `ids.v5.json.legoloop-bak`, `pipeline.dag.v5.json.legoloop-bak` e `.2`. Não apaguei (regra: nunca sobrescrever estado). Eles vêm de ensaios de swap anteriores.
- Qualquer teste novo que leia o piloto por caminho fixo quebra num dos dois estados. Use `caminhoDoLegado` e `caminhoDoV5`.

## Sugestões
- Recompilar `bin/legoloop.exe` a partir do HEAD de trabalho.
- Revisar e apagar os três resíduos `.legoloop-bak` com autorização.
- Refatorar as 4 funções longas de `internal/studioapps` em ticket próprio.
- Mover os auxiliares de dois estados para um pacote de teste compartilhado, se outros pacotes passarem a precisar.
- Estender o swap às 23 Processos pequenos só com decisão própria (hoje recusam com `ErrV5Pequeno`).

## Reversão
`legoloop-b4.exe migrar-v5 legoloop-fabricar --reverter` devolve os bytes originais (hash acima).

## Encerramento (aceite do usuário)
- Ciclo 5 aceito. O `bin/legoloop.exe` foi recompilado e `espinha verificar` sai com rc 0 e sem linhas.
- O baseline B3 foi regravado (`GRAVAR_BASELINE=1`) com os hashes atuais. O diff tocou cerca de 50 Processos (v5 e ids), mais a linha do DAG do ciclo 5. O usuário aprovou manter o novo baseline.
- Os três resíduos `.legoloop-bak` do piloto saíram da pasta e estão em `scratchpad/residuos-piloto/`.
- O baseline anterior está em `scratchpad/baseline_b3.antes.txt`.
- `go test ./internal/migrar/` verde (rc 0) depois dessas mudanças.
