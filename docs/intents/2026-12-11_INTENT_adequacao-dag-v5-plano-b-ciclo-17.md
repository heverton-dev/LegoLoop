---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-17
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-16]
covers: [porteiro-vigia-de-escrita]
---

# INTENT: Plano B, ciclo 17 (vigia de escrita do porteiro)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 pelo usuário ("aprovado"). Este é o último ciclo da série.
> Origem: o REPORT do ciclo 16 (seção 4): a guarda só barra a parada e não obriga a chamar `abrir`.

## 1. Fatos medidos

- F1 O gancho `Stop` do ciclo 16 está em `.claude/settings.local.json`.
- F2 O estado do porteiro não guarda o artefato de cada nó (`internal/runtimev5/execucao.go`, tipo `Execucao`).
- F3 O harness entrega ao gancho `PreToolUse` o nome da ferramenta e `tool_input.file_path`.

## 2. Decisões

- P1 `Iniciar` grava em `Execucao.Artefatos` o `artifact_path` de cada nó agêntico. Estado antigo, sem o campo, não barra nada.
- P2 Novo pedido `legoloop dag executar vigiar [--dir DIR]` lê o payload do gancho. Com a escrita em arquivo que é o artefato de um nó não aberto, sai com 2 e manda rodar `abrir`.
- P3 `${NOME}` no caminho casa com qualquer nome de um nível. Caminho sem parte fixa, como `${X}`, não barra.
- P4 Arquivo fora do projeto, payload ilegível e ferramenta sem caminho saem com 0.
- P5 O gancho `PreToolUse` com `Write|Edit|MultiEdit` entra em `.claude/settings.local.json`.
- P6 O teste intermitente do `runner` já foi corrigido neste ciclo (`internal/runner/mutacao_test.go`): a criação do arquivo agora usa `rename`.

## 3. Fora do escopo

- Novos ciclos. A série termina aqui.
- Comando `abandonar`, nova skill e DAG novo.
- Commit e push.

## 4. Critérios de aceite

- AC-1 `EscritaBarrada` barra o artefato de nó pendente, bloqueado ou concluído e libera o de nó aberto.
- AC-2 `vigiar` dá 2 para o artefato de nó não aberto e 0 depois de `abrir`, com o DAG real do dossiê.
- AC-3 O gancho está em `settings.local.json` com JSON válido.
- AC-4 Suite completa em grupos, `funclen`, `vet`, `gofmt` e `espinha verificar` limpos.
