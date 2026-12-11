---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-16
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-15]
covers: [porteiro-guarda-de-parada]
---

# INTENT: Plano B, ciclo 16 (guarda de parada do porteiro)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 pelo usuário ("aprovado" à recomendação do ciclo 15: gancho no harness) e pela autorização permanente de seguir sem interrupção.
> Origem: o REPORT do ciclo 15 (seção 3) mostrou que o porteiro não obriga o agente a usá-lo.

## 1. Fatos medidos

- F1 O projeto já tem um gancho `Stop`: `.claude/settings.local.json` chama `legoloop.exe stept lint --hook`.
- F2 O contrato do gancho está em `internal/cli/stept_gancho.go`: o payload entra pela entrada padrão e exit 2 bloqueia a parada com o motivo na saída de erro.
- F3 O porteiro grava o estado em `DIR/.legoloop/execucao-<run>.json` (`internal/runtimev5/execucao.go:76`). Nó aberto e não concluído fica com estado `aberto`.

## 2. Decisões

- P1 Novo pedido `legoloop dag executar guardar [--dir DIR]`. Ele lê o payload do gancho e todos os arquivos `execucao-*.json` de `DIR/.legoloop`.
- P2 Com ao menos um nó `aberto`, sai com exit 2 e lista `execução:nó` na saída de erro, com a ordem de rodar `concluir`. Sem nó aberto, sai com 0.
- P3 Payload com `stop_hook_active` verdadeiro sai com 0. O harness já bloqueou uma vez, e repetir causaria laço sem fim.
- P4 Pasta `.legoloop` ausente, arquivo de estado ilegível ou payload ilegível nunca travam a sessão: exit 0.
- P5 O gancho entra em `.claude/settings.local.json`, ao lado do gancho `stept lint --hook`.
- P6 O pedido `guardar` não exige `--dag` nem `--run`.

## 3. Fora do escopo

- Obrigar a abertura do nó antes do trabalho (gancho de ferramenta).
- Comando para abandonar nó aberto.
- Rodar nó determinístico ou chamar agente.
- Commit e push.

## 4. Critérios de aceite

- AC-1 `runtimev5.NosAbertos(dir)` lista os nós abertos de todas as execuções, em ordem estável, e ignora arquivo ilegível.
- AC-2 `guardar` sai com 2 e cita o nó aberto. Depois de `concluir`, sai com 0.
- AC-3 `guardar` sai com 0 com `stop_hook_active` verdadeiro, sem pasta `.legoloop` e com payload ilegível.
- AC-4 O gancho está em `.claude/settings.local.json`, e o JSON continua válido.
- AC-5 `go test -count=1 ./...` em grupos, `funclen`, `go vet`, `gofmt` e `espinha verificar` limpos.
