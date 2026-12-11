---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-9
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-8]
covers: [funcoes-curtas-studioapps]
---

# INTENT: Plano B, ciclo 9 (funções curtas em `internal/studioapps`)

> Data: 2026-12-11
> Status: APPROVED (o usuário respondeu "1" e aceitou P1 a P7 como sugeridas)
> Origem: o REPORT do ciclo 8 deixou 4 funções longas para este ciclo (P8 do ciclo 8). O commit `20a12bd6` fechou o ciclo 8.

## 1. Objetivo

- `go run ./tools/funclen` sai com 0. Nenhuma função de `internal` passa do limite de 35 linhas.
- O comportamento das 4 funções não muda. Só a estrutura muda.

## 2. Fatos medidos

- F1 O limite do gate é 35 linhas (`tools/funclen/main.go:20`, AGENTS: menos de 35).
- F2 `go run ./tools/funclen` lista 4 violações, todas em `internal/studioapps`:
  - `adaptar_spec.go:48` `AdaptarSpecProcesso`, 37 linhas.
  - `adaptar_spec_render.go:150` `montarStudioAppJSON`, 39 linhas.
  - `iniciar.go:22` `Iniciar`, 40 linhas.
  - `iniciar.go:120` `obterDadosReversa`, 37 linhas.
- F3 Cobertura atual do pacote: 86,2%. Por função: `AdaptarSpecProcesso` 81,8%, `montarStudioAppJSON` 87,5%, `Iniciar` 92,9%, `obterDadosReversa` 55,0%.
- F4 `obterDadosReversa` tem 3 trechos parecidos (alvo, base legal, tipo). Só os 2 primeiros perguntam. O tipo vem de `inferirTipoAlvoReversa`.
- F5 `Iniciar` repete o padrão `obter... err != nil || fim != nil` 5 vezes, com `resultadoDe(fim)`.
- F6 `montarStudioAppJSON` monta a lista de operações dentro do laço. A struct `manifestoAppStudio` é montada na mesma função.
- F7 Chamadores de fora do pacote: `internal/cli/studio_apps.go` e `studio_apps_adaptar.go`. As assinaturas públicas (`Iniciar`, `AdaptarSpecProcesso`) não mudam.
- F8 O ciclo 8 não tocou nenhum arquivo de `internal/studioapps` (`git diff` contra o `HEAD` vazio antes do ciclo).

## 3. Decisões abertas (cada uma com sugestão)

- P1 Técnica: sugestão extrair funções auxiliares privadas, sem mudar assinatura pública, campo, texto de pergunta nem ordem das chamadas. Alternativa: reescrever a lógica. Descarto, porque o risco sobe e o ganho é zero.
- P2 Rede de segurança: sugestão teste de caracterização antes de mexer. Cobre `obterDadosReversa` (55%): alvo e base informados, alvo perguntado, base perguntada, tipo inferido, tipo informado, pergunta que encerra a execução. Os testes devem passar no código atual (verde antes e verde depois).
- P3 `montarStudioAppJSON`: sugestão teste de ouro. Ele grava a saída atual (bytes do JSON) para um grafo fixo de 2 nós. Depois do refactor a saída fica idêntica byte a byte.
- P4 `AdaptarSpecProcesso`: sugestão extrair o trecho final que monta `ResultadoAdaptarSpec` em `resultadoAdaptado(...)`. Basta tirar 3 linhas.
- P5 `Iniciar`: sugestão extrair o trecho de origem (`origem == OrigemProcesso` e `OrigemReversa`) em `obterDadosDaOrigem`. O tratamento de erro continua igual.
- P6 Prova final: sugestão `funclen` com exit 0, `go test ./internal/studioapps/ ./internal/cli/` verdes, cobertura do pacote igual ou maior que 86,2%, e os 102 pacotes verdes. `processos/` não muda.
- P7 Gates humanos: sugestão dois. Depois dos testes de caracterização verdes no código antigo (antes de refatorar) e no fim do ciclo.

## 4. Fora do escopo

- Mudar texto de pergunta, campo de JSON, rota da API gerada ou assinatura pública.
- Tocar outros pacotes além de `internal/studioapps` e dos testes dele.
- Mover arquivos ou mudar o formato v5.
- Commit e push (só se o usuário pedir).

## 5. Critérios de aceite

- AC-1 `go run ./tools/funclen` sai com 0 e não lista nenhuma função.
- AC-2 O teste de ouro do `montarStudioAppJSON` passa antes e depois, com a mesma saída.
- AC-3 Os testes de caracterização de `obterDadosReversa` passam antes e depois. Cobertura da função sobe de 55,0% para 90% ou mais.
- AC-4 `go test ./internal/studioapps/ ./internal/cli/` passa. Os 102 pacotes passam. `espinha verificar` sai com 0 linhas.
- AC-5 `git status` mostra só arquivos do ciclo e de `internal/studioapps`. `processos/` não muda.
