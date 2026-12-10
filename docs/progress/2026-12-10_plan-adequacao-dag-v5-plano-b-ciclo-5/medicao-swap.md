# Medição do swap real (TICK-00.2, ciclo 5)

Data: 2026-12-10. Método: `migrar-v5 legoloop-fabricar --swap`, `go test -count=1` em 5 blocos dos 102 pacotes, `--reverter` no fim.
Resultado: 24 testes vermelhos em 6 pacotes. Os outros 96 pacotes passaram ou não têm teste.
Reverter: SHA-256 do legado igual a `0f9feca635fa44c1333dfa590cc4d10ac61db83159ff0e6c1fac3b83ae92289b`.

| Pacote | Testes vermelhos | Causa provável |
| :-- | :-- | :-- |
| `internal/artefato` | `TestDAGsDoCicloContinuamValidos` | `padrao_test.go:49` usa `dag.Parse` no DAG do piloto |
| `internal/cli` | `TestLegadosRecebemNivelSemMudarArquivo` | `validate` do v5 não imprime `nivel:` |
| `internal/dag` | `TestLegadosBaseline`, `TestDAGsDoRepositorioValidam` | `Parse` recusa o major 5 |
| `internal/dagbruto` | `TestDoLegadoDeixaOLegadoIgual`, `TestDoLegadoConverteOV5` | lêem o piloto como legado (teste escrito no ciclo 4) |
| `internal/gate` | `TestSchemaV2AceitaDialetos` | a verificar |
| `internal/migrar` (17) | `TestBaselineB1`, `TestBaselineB2`, `TestBaselineB3`, `TestEstadoPilotoSobreviveAoSwap`, `TestEstadoPilotoReverterDevolveOsBytes`, `TestOndaZeroV5`, `TestParidadeV5Piloto`, `TestParidadeV5`, `TestPequenosForaDeOnda`, `TestSentinelaV5`, `TestFidelidadeV5`, `TestSwapV5FazLerDevolverOV5`, `TestReverterV5DevolveOsBytesOriginais`, `TestSwapV5SemV5Recusa`, `TestSwapV5DuasVezesRecusa`, `TestReverterV5ComV5NoCaminhoRecusa` | esperam o legado no caminho do piloto |

A D2 da SPEC permite até 3 testes novos além dos 2 conhecidos. A medição achou 22 novos. O ciclo para e pergunta ao usuário.
