---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-13
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-12]
covers: [ligar-executar-linters-ao-comando-dag]
---

# INTENT: Plano B, ciclo 13 (ligar `ExecutarLinters` a um ponto de entrada real)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 por autorização geral do usuário (execução sem interrupção). A direção D2 vem do INTENT do ciclo 10, seção 3.1: o runtime executa o linter e bloqueia o nó se falhar.
> Origem: o REPORT do ciclo 12 deixou 120 nós agênticos com linter declarado, mas nada os executa.

## 1. Fatos medidos

- F1 `runtimev5.ExecutarLinters` (`internal/runtimev5/linters.go`) roda os linters do nó e bloqueia o nó no primeiro que reprovar. Só os testes dele a chamam.
- F2 Nenhum código fora de `internal/runtimev5` importa o pacote (`grep -rln internal/runtimev5`: só arquivos `_test.go` do próprio pacote).
- F3 Não existe executor de DAG v5 no repositório. `internal/dag/executor.go` só valida a coerência entre tipo e executor. `internal/studioapps/harness.go` roda ondas de apps, não nós de DAG.
- F4 O comentário de `v5.Linter` diz que o comando recebe os argumentos do nó no fim. `ExecutarLinters` não passa argumento nenhum, então um linter que precisa de arquivo não roda.
- F5 O comando `legoloop dag linters --auditar` (`internal/cli/dag_linters.go`) já lê os DAGs v5 e só audita.

## 2. Decisões (automáticas, dentro da autorização geral)

- P1 Sem executor de DAG para ligar, o ponto de entrada real passa a ser o comando `legoloop dag linters --executar --dag ARQ.json --no ID [--raiz DIR] [ARGS...]`. Ele lê o nó, chama `ExecutarLinters` com o executor real e grava a auditoria em JSON, um evento por linha, na saída padrão.
- P2 Código de saída: 0 libera o nó, 1 bloqueia (linter ausente ou reprovado, nó inexistente, DAG ilegível), 2 é erro de uso.
- P3 `runtimev5.ExecutorEm(dir, extras)` roda o comando na pasta `--raiz` e acrescenta os argumentos do nó ao fim, como o cadastro já documenta. `ExecutorReal` continua igual para quem o usa.
- P4 O `trace_id` da auditoria é `<pasta do Processo>:<id do nó>`.
- P5 Nenhum DAG, Processo ou baseline muda neste ciclo.

## 3. Fora do escopo

- Criar um executor de DAG v5 completo (ondas, orçamento, disjuntor, aprovação). Isso é um projeto à parte e precisa de decisão do usuário.
- Gerar o PDF do dossiê.
- Commit e push.

## 4. Critérios de aceite

- AC-1 `ExecutorEm` roda na pasta pedida, acrescenta os extras e não altera a lista de comando original.
- AC-2 `dag linters --executar` libera nó com linter aprovado, bloqueia nó sem linter, bloqueia nó com linter reprovado e não roda linter em nó determinístico.
- AC-3 Uma execução real do `taxlinter` aprova texto limpo e reprova termo proibido.
- AC-4 `go test -count=1 ./...` em grupos, funclen, vet, gofmt e espinha limpos.
