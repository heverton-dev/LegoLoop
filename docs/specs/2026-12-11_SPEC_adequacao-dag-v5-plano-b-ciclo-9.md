---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-9
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-9]
covers: [AC-F00.1, AC-F01.1, AC-F02.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 9 (funções curtas em `internal/studioapps`)

> Status: APPROVED (o usuário respondeu "1"; as decisões abaixo detalham as sugeridas na INTENT)
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-9.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-9.md)
> Consome: INTENT APPROVED (P1 a P7) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 9

## 1. Regras do ciclo

1. Teste verde no código antigo antes de todo refactor. Os testes novos passam antes e depois.
2. Só mudam, fora de testes, `internal/studioapps/adaptar_spec.go`, `adaptar_spec_render.go` e `iniciar.go`. Arquivos novos de teste ficam em `internal/studioapps/` e `internal/studioapps/testdata/`.
3. Assinatura pública, texto de pergunta, campo de JSON, rota da API gerada e ordem das chamadas não mudam.
4. `internal/cli`, `processos/`, `internal/runtimev5` e `internal/migrar/migrar.go` não mudam.
5. Cada função nova e cada função alterada tem no máximo 30 linhas. O gate (`tools/funclen`) aceita menos de 35.
6. Todo comando de shell usa `timeout` e `< /dev/null`. Edição só com `edit_file` ou `write_file`.
7. Os textos do ciclo não levam os termos proibidos pelo taxlinter.
8. Um refactor por ticket. Depois de cada um, `go test ./internal/studioapps/` passa.

## 2. Medições que sustentam as decisões

- M1 `go run ./tools/funclen` lista 4 funções: `AdaptarSpecProcesso` (37), `montarStudioAppJSON` (39), `Iniciar` (40), `obterDadosReversa` (37).
- M2 Cobertura do pacote: 86,2%. Por função: 81,8%, 87,5%, 92,9% e 55,0% (`go test -coverprofile` e `go tool cover -func`).
- M3 `obterDadosReversa` tem três passos: alvo, base legal e tipo. Os dois primeiros perguntam ao usuário quando o campo da configuração vem vazio. O terceiro usa `inferirTipoAlvoReversa`.
- M4 `montarStudioAppJSON` monta a lista de operações (2 fixas mais 1 por nó do grafo) e depois a struct `manifestoAppStudio`.
- M5 `Iniciar` chama `obterOrigem`, depois `obterProcessoEHashes` (origem Processo) ou `obterDadosReversa` (origem Reversa), depois `obterModo` e `obterChatEConta` (modo Automação).
- M6 `AdaptarSpecProcesso` termina com a montagem de `ResultadoAdaptarSpec` (10 linhas).
- M7 Chamadores de fora do pacote: `internal/cli/studio_apps.go` e `internal/cli/studio_apps_adaptar.go`.

## 3. Decisões (cada uma com sugestão)

- D1 Teste de caracterização de `obterDadosReversa` em `internal/studioapps/iniciar_reversa_test.go`. Casos: (a) alvo e base informados; (b) alvo vazio, o perguntador responde; (c) base vazia, o perguntador responde; (d) tipo informado; (e) tipo inferido; (f) pergunta que encerra a execução no alvo; (g) pergunta que encerra a execução na base. O perguntador é um duplo de teste do pacote.
- D2 Teste de ouro de `montarStudioAppJSON` em `internal/studioapps/adaptar_spec_ouro_test.go`. Grafo fixo com 2 nós. A saída de referência fica em `internal/studioapps/testdata/studio_app.ouro.json`, gravada a partir do código antigo. O teste compara byte a byte.
- D3 Refactor de `obterDadosReversa`: duas funções privadas, `alvoDaReversa(ctx, cfg, d)` e `baseLegalDaReversa(ctx, cfg, d)`. Cada uma devolve `(valor string, fim *Resultado, err error)`. A função principal só encadeia, preenche `Escolha` e devolve.
- D4 Refactor de `montarStudioAppJSON`: função privada `operacoesDoApp(grafo *dag.DAG) []map[string]any` com as 2 operações fixas e o laço dos nós. A função principal fica com versão, struct e serialização.
- D5 Refactor de `AdaptarSpecProcesso`: função privada `resultadoAdaptado(cfg, app, manifest, porte, tier, recibo, arqSpec, arqHandoff)` que devolve `ResultadoAdaptarSpec`. A função principal chama e retorna.
- D6 Refactor de `Iniciar`: função privada `obterDadosDaOrigem(ctx, cfg, d, e, origem) (*Resultado, error)` com os dois `if` de origem. Erro e `fim` seguem o mesmo caminho de antes.
- D7 Prova final: `funclen` com exit 0, `go vet`, `gofmt -l` vazio, `go build ./...`, cobertura do pacote igual ou maior que 86,2%, cobertura de `obterDadosReversa` de 90% ou mais, os 102 pacotes (5 grupos), `espinha verificar` com 0 linhas, hashes de `processos/` iguais aos de antes.
- D8 Gates humanos: depois do TICK-01.2 (testes verdes no código antigo, antes de refatorar) e depois do TICK-03.2 (final).

## 4. Critérios de aceite

- AC-F00.1 Referência gravada antes do ciclo: hash dos arquivos de `internal/studioapps`, saída do `funclen` e cobertura.
- AC-F01.1 Os testes de D1 e D2 existem e passam no código antigo. A cobertura de `obterDadosReversa` chega a 90% ou mais.
- AC-F02.1 As quatro funções ficam abaixo do limite e os testes de D1 e D2 continuam verdes sem mudar o arquivo de ouro.
- AC-NF.1 Prova final do D7. `git status` mostra só arquivos do ciclo e de `internal/studioapps`. `processos/` mantém os 600 hashes.

## 5. Tickets previstos

- TICK-00.1 Referência antes do ciclo.
- TICK-01.1 Testes de caracterização de `obterDadosReversa` (D1).
- TICK-01.2 Teste de ouro de `montarStudioAppJSON` (D2). Gate humano depois.
- TICK-02.1 Refactor de `obterDadosReversa` (D3).
- TICK-02.2 Refactor de `montarStudioAppJSON` (D4).
- TICK-02.3 Refactor de `AdaptarSpecProcesso` (D5).
- TICK-02.4 Refactor de `Iniciar` (D6).
- TICK-03.1 Prova final (D7).
- TICK-03.2 REPORT e código protegido intacto. Gate final.
