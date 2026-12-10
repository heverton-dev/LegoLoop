# REPORT: adequação ao DAG v5.3, Plano B, ciclo 3

Data: 2026-12-10. Estado: aceito pelo usuário no gate humano final (resposta "1"). O swap real do piloto segue pendente de um INTENT e uma SPEC do ciclo 4.

## Resultado

O código de produção lê v5 e legado pelo mesmo ponto: `dag.Ler`. Os 15 consumidores de `dag.Parse` foram trocados.
`dag.Parse` não mudou e segue recusando o major 5 (`ErrMajor5`).
A paridade é exata nos 52 Processos gravados: `Ler(v5)` devolve o mesmo JSON canônico que `Parse(legado)`. A lista de diferenças aceitas ficou vazia.
O swap e o reverter existem e foram provados em cópia temporária. O swap real do piloto não foi feito (D9).
As ondas 2 e 3 foram gravadas ao lado do legado: 8 e 12 Processos, todos aceitos.
O acervo tem 52 v5, 52 `ids.v5.json` e 32 backups de v5 do ciclo 2 (`*.legoloop-bak`).
Nenhum arquivo versionado em `processos/` mudou (`git status --short processos` sem linha de modificação).

## Critérios da SPEC

- AC-E00.1 baseline B3: `TestBaselineB3` verde.
- AC-E01.1 IDs: `TestIDsSemPrefixoDuplicado` documenta 87 nós. A remoção do prefixo ficou adiada (achado 2).
- AC-E02.1 e AC-E02.2 fidelidade: `TestFidelidadeV5` verde. O v5 guarda o Processo legado e cada nó legado.
- AC-E03.1 adiado por decisão do usuário (ver Desvios).
- AC-E04.1 `Ler` e `DeV5`: oito testes em `internal/dag/ler_test.go`, mais `JSONLegadoDeV5`.
- AC-E05.1 paridade: `TestParidadeV5` verde em 52 Processos.
- AC-E05.B regravação: `RegravarV5` com backup e idempotência, flag `--regravar`.
- AC-E06.1 swap e reverter: `TestSwapV5*`, `TestReverterV5*` e `TestMigrarV5Swap*`, em cópia temporária.
- AC-E07.1 ondas 2 e 3: `TestOndaDoisV5` (8) e `TestOndaTresV5` (12) verdes, com os três validadores, montador, alias e paridade.
- AC-NF.1: gofmt, vet, funclen e taxlinter sem violação no código novo. `espinha verificar` saiu com código 0. `_ =` em `internal/cli` segue em 37 (sem aumento). O taxlinter em `processos/` segue em 81 (baseline).
- AC-NF.2: `git diff --exit-code` em `internal/runtimev5` e `internal/migrar/migrar.go` deu 0. Em `internal/processo`, só `projecoes.go` mudou, uma linha: `dag.Parse` virou `dag.Ler`.

## Achados

1. O v5 do ciclo 2 perdia `command`, `routing`, `trigger`, `requisitos` e `entradas`. Corrigido pela fidelidade (`enriquecerFidelidade`).
2. O montador exige IDs no formato `nNN_slug` (`internal/processo/v5_montar.go:119`, `v5_ondas.go:42`). Por isso R5 e AC-E03.1 ficaram adiados.
3. `TestIDsSemPrefixoDuplicado` nasceu verde, porque documenta o estado atual.
4. `TestOndaZeroV5` e `TestOndaUmV5` ficaram vermelhos entre o TICK-02.1 e a regravação real. Hoje estão verdes.
5. O `omitempty` derrubava `[]` e `{}` não nulos, e o `schema_version 2` trata `nil` como ausente. Corrigido em `restaurarVazios`.
6. O glob de backup do baseline pegou `.legoloop-bak` de forma errada. O estado foi recuperado via git.
7. O taxlinter reprovava o termo "pipeline" no nome dos v5 gravados. Criada a exceção `termoDoV5Gravado`.
8. A espinha (`verificarUmDAG`) lia o v5 como legado e dava de 1 a 7 violações em cada um dos 32 v5. Corrigido com `legadoDoV5`, que usa `dag.JSONLegadoDeV5`. Teste: `TestVerificarUmDAGLeOV5ComoOLegado`.
9. O INTENT contava 8 Processos na onda 2 e 12 na onda 3 de forma sobreposta. Na realidade, 3 dos 8 têm subprocesso. A regra final: onda 2 = vivos aceitos com mais de 7 nós (com ou sem subprocesso); onda 3 = vivos aceitos com subprocesso e até 7 nós. Resultado: 8 e 12, sem sobreposição.
10. Restam 23 Processos C1 fora de qualquer onda. Todos reprovam por "pequeno demais para o DAG v5 (mínimo 3 etapas)". Total: 52 + 23 = 75 C1.
11. Violações antigas em arquivos que o ciclo não tocou: `internal/dag/testdata/legados_baseline.json`, `internal/dag/legados_baseline_test.go:17`, `internal/dag/executor_test.go:256`, `internal/dag/parse_v5.go:13`, `tools/taxlinter` (492 citações dos próprios termos), `tools/taxlinter/main.go:148`, `docs/specs/SPEC_APROVADA.md:10`.
12. Dois testes intermitentes sob concorrência: `TestCadeiaV5Pequeno` e `TestMarcarPassoEmParaleloNaoPerdeNenhumPasso`.
13. 81 violações antigas em `processos/` (conexao-artes, kraften-deploy, mega, studio-apps, motion-style). Sem aumento.
14. As ferramentas `tools/adequar5por5`, `tools/ajuste5por5` e `tools/route2dag` ficam para o ciclo 4.

## Desvios

- R5 e AC-E03.1 (remover o prefixo duplicado dos IDs v5) adiados por decisão do usuário, para um ciclo com autorização em `internal/processo`.
- TICK-01.1 nasceu verde: o teste documenta o estado, não prova uma correção.
- A etapa 5.C foi revisada: a paridade vem por construção (`DeV5` reconstrói o JSON legado), e não por comparação campo a campo.
- Autorização explícita do usuário: mudar `internal/dag` (novos `de_v5.go` e `ler_test.go`) e `internal/espinha/verificar.go`.
- O seletor da onda 2 passou a incluir Processos com subprocesso (achado 9).

## Riscos do swap real

- A espinha já lê o v5 no nome do legado (achado 8), provada nos 52 v5 gravados.
- Outros pontos que leem o DAG bruto sem `dag.Ler` podem existir. A guarda `TestConsumidoresUsamLer` cobre os 15 consumidores conhecidos de `dag.Parse`, mas não cobre leitura por `json.Unmarshal` direto (ex.: `lerDagLegado` nos testes).
- O reverter restaura os bytes exatos, mas recusa se existir `pipeline.dag.v5.json` ao lado.

## Sugestões de melhoria

1. Trocar o `json.Unmarshal` direto em pontos de leitura do DAG por `dag.Ler`, e estender `TestConsumidoresUsamLer` para essa forma.
2. Criar um comando `migrar-v5 swap-onda <n>` com prova de paridade antes de mover qualquer arquivo.
3. Tratar os 23 Processos pequenos: ou fundir em Processos maiores, ou relaxar o mínimo de 3 etapas para peça única com justificativa.
4. Corrigir os termos proibidos do `legados_baseline.json` e do `parse_v5.go:13`.
5. Estabilizar os dois testes intermitentes.

## Proposta do ciclo 4

- Remover o prefixo duplicado dos IDs v5 (R5, AC-E03.1), com autorização em `internal/processo`.
- Migrar as três ferramentas de `tools/` para `dag.Ler`.
- Fazer o swap real do piloto e o reverter real, se o usuário aprovar.
- Decidir o destino dos 23 Processos pequenos.

## Decisão pedida: swap real do piloto (D9)

O swap real do piloto `legoloop-fabricar` só ocorre depois deste gate.
Escolha:

- [1] aceitar o ciclo 3 e autorizar o swap real do piloto no ciclo 4.
- [2] personalizar: ajustar escopo, achados ou a proposta do ciclo 4.
- [0] cancelar: manter o acervo como está.
