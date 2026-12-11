---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-14
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-14]
covers: [AC-F01.1, AC-F02.1, AC-F03.1, AC-F04.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 14 (executor v5 porteiro)

> Status: APPROVED em 2026-12-11 pelo usuário ("APROVADO!" à recomendação do executor porteiro).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-14.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-14.md)
> Consome: INTENT APPROVED (P1 a P8) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 14

## 1. Regras fixas

- Nenhum DAG, Processo, baseline ou oráculo muda.
- O porteiro não chama agente nem modelo de linguagem.
- A API pública da memória da onda (`IniciarMemoria`, `MarcarPasso`, `LerMemoria`, `EncerrarMemoria`) não muda.
- Sem commit e sem push.

## 2. Decisões

- D1 Pacote `internal/trava`: `Com(arquivo, fn)` guarda o código hoje em `internal/studioapps/memoria.go` (trava com dono, roubo serializado, acesso negado do Windows tratado como ocupado). `studioapps` passa a chamar `trava.Com`.
- D2 `internal/runtimev5/execucao.go` traz o estado `Execucao` (run_id, dag_id, versão, nós com estado e tentativas, falhas seguidas e hora da última falha) e as operações `Iniciar`, `Proximos`, `Abrir`, `Concluir` e `Status`. Toda operação que escreve lê, muda e grava sob `trava.Com`.
- D3 Erros do porteiro são valores: `ErrDependenciaAberta`, `ErrNoJaConcluido`, `ErrEstadoInvalido` e `ErrChaveRepetida`. Os de aprovação, disjuntor e linter vêm das peças existentes.
- D4 O disjuntor é refeito a cada chamada com `NovoDisjuntor(3, 60s)`, repetindo as falhas guardadas com o relógio fixo na hora da última falha.
- D5 A chave de idempotência é `Chave(run, nó, versão do DAG, hash do nó)`. O `Armazem` fica em `<dir>/.legoloop/idempotencia.db`.
- D6 `internal/cli/dag_executar_porteiro.go` traz `legoloop dag executar iniciar|proximos|abrir|concluir|status|aprovar`. Saída JSON de auditoria na saída padrão. Código 0, 1 ou 2.

## 3. Critérios de aceite

- AC-F01.1 `internal/trava` passa nos testes movidos e `studioapps` passa sem mudar de comportamento (INTENT AC-6).
- AC-F02.1 O estado persiste entre chamadas e `Proximos` lista os nós prontos por onda (INTENT AC-1).
- AC-F03.1 `Abrir` recusa dependência aberta, aprovação ausente e disjuntor aberto. `Concluir` recusa chave repetida e bloqueia com linter reprovado (INTENT AC-2 e AC-3).
- AC-F04.1 Chamadas paralelas não perdem estado, e o DAG real de `legoloop-dossie-pdf` fecha pelo comando (INTENT AC-4 e AC-5).
- AC-NF.1 `go test -count=1 ./...` verde em grupos. `funclen` exit 0, `go vet`, `gofmt` e `espinha verificar` limpos (INTENT AC-7).

## 4. Tickets previstos

- TICK-01.1 Pacote `internal/trava` e `studioapps` usando ele (D1).
- TICK-02.1 Estado e operações do porteiro em `runtimev5` (D2 a D5).
- TICK-03.1 Comando `dag executar` (D6).
- TICK-04.1 Prova com o DAG real e chamadas paralelas (AC-F04.1).
- TICK-05.1 Prova final (AC-NF.1).
- TICK-06.1 REPORT.
