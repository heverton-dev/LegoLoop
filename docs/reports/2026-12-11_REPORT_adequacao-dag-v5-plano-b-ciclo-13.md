---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-13
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-13]
---

# REPORT: Plano B, ciclo 13 (comando `dag linters --executar`)

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-13.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-13.md)

## 1. Resultado

- `runtimev5.ExecutarLinters` agora tem um ponto de entrada real: `legoloop dag linters --executar --dag ARQ.json --no ID [--raiz DIR] [ARGS...]` (`internal/cli/dag_executar.go`).
- `runtimev5.ExecutorEm(dir, extras)` roda o comando na pasta `--raiz` e acrescenta os argumentos do nó ao fim, como o cadastro documenta (`internal/runtimev5/linters.go`).
- Código de saída: 0 libera o nó, 1 bloqueia, 2 é erro de uso. A auditoria sai em JSON, um evento por linha.
- Prova ponta a ponta com o binário novo: o nó `n01_entrevista_escopo` do `legoloop-fabricar` saiu com código 0 e `taxlinter` aprovado sobre o REPORT do ciclo 12. O nó `n08_dossie_pdf` saiu com código 1, `verificar_dossie` reprovado, porque nenhum PDF existe.

## 2. Provas

- `go test -count=1` verde em `internal/runtimev5`, `internal/cli` e `internal/espinha`.
- `TestDagExecutarRodaOLinterReal` roda o `taxlinter` real: aprova texto limpo e reprova termo proibido.
- `funclen`, `go vet`, `gofmt -l` e `espinha verificar` saem limpos.
- Nenhum arquivo de `processos/` nem baseline mudou neste ciclo.

## 3. Desvios

- A direção D2 pede que o runtime execute o linter. O repositório não tem executor de DAG v5 (INTENT, F2 e F3). O ciclo entrega o ponto de entrada por comando e não o executor completo.
- `ExecutarLinters` não passava argumentos ao linter. O comando agora passa os argumentos extras a todos os linters do nó. Um nó com 2 linters que pedem argumentos diferentes precisa de 2 chamadas. Todos os nós do acervo têm 1 linter.
- Nenhum nó do acervo declara os arquivos que o linter confere. Quem chama o comando informa os arquivos.
- A SPEC e os TICKETS foram escritos depois do código, como no ciclo 12.

## 4. Sugestões de melhoria

- Decidir se o LegoLoop ganha um executor de DAG v5 com ondas, orçamento, disjuntor e aprovação. As peças já existem em `internal/runtimev5`, mas nada as junta. Esta decisão é do usuário.
- Adicionar ao DAG v5 um campo com os arquivos de saída do nó, para o executor passar os argumentos sozinho.
- Chamar `dag linters --executar` nos portais de aprovação dos Processos, no `n08_dossie_pdf` do fabricar.

## 5. Próximo item

- Avulso: corrida do lock em `internal/studioapps/memoria.go`.
