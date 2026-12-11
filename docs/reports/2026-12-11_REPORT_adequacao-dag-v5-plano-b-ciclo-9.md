# REPORT: adequação ao DAG v5 (Plano B), ciclo 9

Data: 2026-12-11. Intenção e SPEC: `docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-9.md` e `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-9.md`.

## Resultado

- `go run ./tools/funclen` sai com 0 e não lista nenhuma função. Antes do ciclo listava 4.
- O comportamento das 4 funções não mudou. Assinatura pública, texto de pergunta, campo de JSON e ordem das chamadas ficaram iguais.
- Cobertura do pacote `internal/studioapps`: de 86,2% para 88,4%. A de `obterDadosReversa` foi de 55,0% para 100%.
- Os 102 pacotes Go passam em 5 grupos. `go vet`, `gofmt -l` e `go build ./...` saem limpos.
- `bin/legoloop.exe espinha verificar` sai com 0 linhas.
- `processos/` ficou idêntico: os 600 hashes batem com os do início do ciclo.
- `internal/cli`, `internal/runtimev5` e `internal/migrar/migrar.go` não mudaram.

## Código novo e alterado

- `iniciar.go`: `alvoDaReversa`, `baseLegalDaReversa` e `obterDadosDaOrigem`. `obterDadosReversa` e `Iniciar` ficaram abaixo do limite.
- `adaptar_spec_render.go`: `operacoesDoApp`. `montarStudioAppJSON` ficou abaixo do limite.
- `adaptar_spec.go`: `resultadoAdaptado`. `AdaptarSpecProcesso` ficou abaixo do limite.
- `iniciar_reversa_test.go`: 9 testes de caracterização de `obterDadosReversa`. Passam no código antigo e no novo.
- `adaptar_spec_ouro_test.go` e `testdata/studio_app.ouro.json` e `studio_app_sem_versao.ouro.json`: teste de ouro de `montarStudioAppJSON`, byte a byte. As referências saram do código antigo e não mudaram depois do refactor. `GRAVAR_OURO=1` regrava.

## Desvios

- O usuário pediu para executar o ciclo todo sem parar. Por isso passei pelo gate depois do TICK-01.2. Os testes de caracterização já estavam verdes no código antigo e o código de produção ainda não tinha mudado nesse ponto. O gate final continua aberto.
- Achado: `TestMarcarPassoEmParaleloNaoPerdeNenhumPasso` (`internal/studioapps/memoria_test.go:64`) falhou uma vez com "Access is denied" no arquivo `MEMORIA.json.lock`. Aconteceu quando `internal/studioapps` e `internal/cli` rodaram juntos. Repeti o teste 6 vezes isolado e o pacote 3 vezes inteiro: tudo passou. `memoria.go` não mudou neste ciclo. É uma corrida de arquivo no Windows, que já existia antes.
- Os grupos 01 a 03 e 04 dos 102 pacotes passaram na mesma execução. O grupo 04 teve que ser repetido porque a chamada foi cortada por tempo. Ele passou na repetição.

## Sugestões

- Corrigir a corrida do lock em `internal/studioapps/memoria.go` (nova tentativa com espera curta ao abrir `MEMORIA.json.lock` no Windows). Pede ciclo próprio, porque mexe em código de produção fora do escopo deste ciclo.
- Ciclo 10 (rascunho em `docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-10.md`): invariante "todo nó agêntico declara `deterministic_linters`". A análise mostrou que a regra não existe hoje, que o acervo tem 118 nós agênticos em 26 DAGs e que o `AGENTS.md` (item 20) proíbe mudar o validador.
- Rodar os grupos de pacotes em chamadas separadas e com `timeout` menor que o limite da ferramenta. O grupo 04 foi cortado quando rodei 4 grupos na mesma chamada.

## Aceite

- O usuário respondeu 1 no gate final e aceitou o ciclo 9.
- Não houve commit, porque o usuário não pediu.
