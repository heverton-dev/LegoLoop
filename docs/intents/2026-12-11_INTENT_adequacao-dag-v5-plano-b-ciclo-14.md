---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-14
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-13]
covers: [executor-v5-porteiro]
---

# INTENT: Plano B, ciclo 14 (executor v5 porteiro: orquestra e bloqueia, sem chamar agente)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 pelo usuário, com a resposta "APROVADO!" à recomendação de construir o executor que orquestra e bloqueia, sem chamar agente.
> Origem: o REPORT do ciclo 13 mostrou que os linters só rodam se alguém chamar `dag linters --executar`. Nada impede um agente de pular a verificação.

## 1. Fatos medidos

- F1 `internal/runtimev5` tem as peças soltas: `ConferirOndas`, `ConferirOrcamento`, `ConferirAprovacao`, `Chave` com `Armazem` (idempotência), `Disjuntor`, `ExecutarLinters` e `Auditoria`. Nada as junta.
- F2 `v5.Node` (`internal/dag/v5/documento.go:139`) já traz `depends_on`, `wave`, `hash_pinned`, `deterministic_linters` e `context_budget`.
- F3 O repositório não tem executor de DAG v5 (REPORT do ciclo 13, desvio 1).
- F4 O oráculo 5.4 e o 5.3 estão congelados por hash. Um campo novo no nó (por exemplo, arquivos de saída) exige versão 5.5 e oráculo novo.

## 2. Decisões (dentro da aprovação do usuário)

- P1 O executor é um porteiro. Ele não chama agente. O agente faz o trabalho do nó por fora e pede ao porteiro para abrir e para concluir cada nó.
- P2 O estado da execução fica em arquivo JSON, `<dir>/.legoloop/execucao-<run_id>.json`, porque cada pedido é um comando separado. A gravação é atômica (arquivo temporário e troca).
- P3 Estados do nó: pendente, aberto, concluido, bloqueado. Um nó só abre se todas as dependências estão concluídas.
- P4 Ao abrir, o porteiro confere nesta ordem: dependências, aprovação do hash (`ConferirAprovacao`) e disjuntor. Falha em qualquer uma deixa o nó como está e grava o motivo na auditoria. O disjuntor guarda as falhas seguidas no arquivo de estado, porque cada comando é um processo novo (limiar 3 falhas, janela 60 s).
- P5 Ao concluir, o porteiro roda os linters do nó (`ExecutarLinters`). Se aprovarem, ele registra a chave de idempotência (`Chave` e `Armazem`) e o nó vira concluido. Chave repetida recusa a segunda conclusão. Se os linters reprovarem, o nó vira bloqueado e o disjuntor registra a falha. Nó bloqueado só volta a aberto por novo pedido de abrir.
- P6 Comandos: `legoloop dag executar iniciar|proximos|abrir|concluir|status|aprovar --dag ARQ --run ID [--dir DIR]`. `concluir` aceita `ARGS...` com os arquivos que o linter confere. `aprovar --no ID` grava o hash do nó `hash_pinned` (`runtimev5.Aprovar`). A pasta `--dir` guarda o estado, as aprovações e o banco de idempotência.
- P8 A trava de arquivo do ciclo avulso passa para o pacote `internal/trava`, usado pelo estado do porteiro e pela memória da onda. Isso evita duas cópias da mesma função.
- P7 A auditoria JSON de cada pedido sai na saída padrão, e o código de saída é 0 (liberado), 1 (bloqueado ou recusado) ou 2 (uso).

## 3. Fora do escopo

- Chamar agente ou modelo de linguagem. O agente continua fora do porteiro.
- Campo de arquivos de saída no nó. Ele exige DAG 5.5 e oráculo novo e fica para o ciclo 15.
- Rodar nós determinísticos, scripts ou MCP. O porteiro só libera e confere.
- Mudar DAG, Processo ou baseline do acervo.
- Commit e push.

## 4. Critérios de aceite

- AC-1 O estado persiste entre chamadas: `iniciar` cria, `proximos` lista os nós prontos por onda e `status` mostra todos.
- AC-2 `abrir` recusa nó com dependência não concluída, nó `hash_pinned` sem aprovação e disjuntor aberto. `concluir` recusa chave de idempotência repetida.
- AC-3 `concluir` marca concluido só com linter aprovado. Linter reprovado deixa o nó bloqueado e o nó seguinte não abre.
- AC-4 Duas chamadas em paralelo na mesma execução não perdem atualização de estado.
- AC-5 Uma execução completa do DAG real de `legoloop-dossie-pdf` termina com todos os nós concluídos quando os linters aprovam, e fica bloqueada quando um reprova.
- AC-6 `internal/trava` tem uma só cópia da trava de arquivo, e a memória da onda a usa sem mudar de comportamento.
- AC-7 `go test -count=1 ./...` em grupos, funclen, vet, gofmt e espinha limpos.
