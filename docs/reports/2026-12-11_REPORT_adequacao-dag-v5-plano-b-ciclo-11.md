# REPORT: adequação ao DAG v5 (Plano B), ciclo 11

Data: 2026-12-11. Intenção: `docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-11.md`. Especificação: `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-11.md`.

## Resultado

- 6 de 6 tickets em PASSED.
- O acervo tem 53 DAGs na versão 5.4.0 e 23 DAGs legados 1.0.0 (comando: `jq -r .version` sobre o DAG ativo de cada pasta de `processos/`, com `sort | uniq -c`).
- `legoloop dag linters --auditar` sai com "0 nós agênticos sem linter em 53 DAGs v5 (118 nós agênticos no total)". Antes eram 118 lacunas.
- Cada DAG novo passou no validador Go e no validador Python 5.4 (53 de 53 com `aceito`, `valido_go` e `valido_python` PASS).
- Fora dos 53 DAGs, os hashes de `processos/` não mudaram (`sha256sum -c` contra a referência: só 53 diferenças, todas no DAG ativo de cada Processo).
- O backup 5.3 de cada Processo está no arquivo `.v5.json.legoloop-bak` ao lado do DAG. O legado em `.legoloop-bak/` manteve o hash original (provado na cópia de ensaio).
- Testes: `internal/migrar` (inclui `TestOnda*V5` contra o oráculo 5.4), `internal/cli`, dag, processo, runtimev5, routedag, studioapps, cmd e os outros 91 pacotes, todos verdes. `funclen`, `go vet`, `gofmt` e build limpos. `espinha verificar` com 0 linhas.

## O que mudou no código

- `internal/migrar/v5_monta.go`: `MontarEntradaV5` grava `VersaoDag` 5.4.0.
- `internal/migrar/v5_dry.go` e 3 testes: o oráculo Python passou a ser o 5.4.
- `internal/migrar/v5_monta_linters_test.go` (novo): prova versão 5.4.0 e `taxlinter` em todo nó agêntico.
- `internal/cli/ciclo_contrato_test.go`: o teste reconhecia só `v5.3.0`. Agora reconhece qualquer `v5.`.
- DAG ativo de 53 pastas de `processos/`: arquivos regravados.

## Desvios

- `--gravar --regravar` sozinho não troca um DAG já trocado: grava o 5.4 ao lado e deixa o ativo em 5.3. A cadeia correta por Processo é `--reverter`, `--gravar --regravar`, `--swap`. Ensaiei na cópia e apliquei no acervo real.
- `TestCicloContratoEncadeia` falhou depois da migração, porque o teste fixava `v5.3.0`. Corrigi o teste, não o acervo.
- O linter padrão `taxlinter` entrou em todo nó agêntico, sem escolha por tipo de artefato. A escolha por tipo fica para o ciclo 13.

## Sugestões

- Ciclo 12: etapa final de PDF no `legoloop-ciclo` e no `fabricar`, com `verificar_dossie` como primeiro linter.
- Ciclo 13: ligar `ExecutarLinters` ao executor de DAG. Hoje nenhum executor chama essa função.
- Avulso: corrigir a corrida do lock em `internal/studioapps/memoria.go`.
- Trocar a cadeia de 3 passos por um comando único `migrar-v5 <slug> --atualizar`.

## Aceite

Aceito por autorização geral do usuário (execução sem interrupção). Sem commit e sem push.
