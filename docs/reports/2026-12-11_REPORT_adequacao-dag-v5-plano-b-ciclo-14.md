---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-14
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-14]
---

# REPORT: Plano B, ciclo 14 (executor v5 porteiro)

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-14.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-14.md)

## 1. Resultado

- O DAG v5 agora tem executor: `legoloop dag executar iniciar|proximos|status|abrir|aprovar|concluir --dag ARQ.json --run ID [--dir DIR]` (`internal/cli/dag_porteiro.go`).
- O porteiro não chama agente. O agente faz o trabalho do nó por fora e pede ao porteiro para abrir e para concluir.
- `abrir` confere dependências concluídas, aprovação do hash (nó `hash_pinned`) e disjuntor (3 falhas seguidas, janela de 60 s).
- `concluir` roda os linters do nó. Com todos aprovados, o nó vira concluido e a chave de idempotência fica gravada. Com um reprovado, o nó vira bloqueado, o disjuntor conta a falha e o nó seguinte não abre.
- O estado fica em `DIR/.legoloop/execucao-<run>.json`, com gravação atômica e trava de arquivo. Os linters rodam fora da trava.
- A trava de arquivo virou o pacote `internal/trava`. A memória da onda (`internal/studioapps/memoria.go`) a usa sem mudar de comportamento.
- `.legoloop/` entrou no `.gitignore`, porque o comando grava lá.

## 2. Provas

- `go test -count=1` verde nos 104 pacotes do repositório, em grupos (cli 88,9 s, migrar 81,6 s, release 98,9 s).
- `TestPorteiroDagRealDoDossie` fecha o DAG real de `legoloop-dossie-pdf` pelo comando, com o `taxlinter` real. O nó `n03_aprovacao` só abre depois de `aprovar`.
- `TestPorteiroLinterRealLiberaEBloqueia` prova o bloqueio por termo proibido, a recusa do nó seguinte e a reabertura do nó bloqueado.
- `TestExecucaoParalela` roda 20 pedidos de abrir ao mesmo tempo, sem perder atualização. `TestComComTravaVelhaNaoPerdeSoma` roda 24 gravadores sobre trava velha, 8 rodadas.
- `TestPorteiroChaveRepetida` prova que o mesmo nó da mesma execução não conclui duas vezes, nem com o estado apagado.
- `funclen`, `go vet ./...`, `gofmt -l internal`, `go build` e `espinha verificar` saem limpos. `dag linters --auditar` mostra 0 lacunas em 53 DAGs.
- Nenhum arquivo de `processos/` nem baseline mudou neste ciclo.

## 3. Desvios e limites

- O porteiro não obriga o agente a usá-lo. Quem não pedir `abrir` e `concluir` trabalha sem recibo. A obrigação precisa de gancho no harness.
- `aprovar` não confere quem pede. A aprovação é decisão humana por regra, e o comando não a impõe.
- O disjuntor vale por execução, não por nó.
- Os argumentos extras de `concluir` vão para todos os linters do nó. O nó não declara os arquivos de saída, e isso exige DAG 5.5 e oráculo novo.
- Nó determinístico conclui sem linter, porque `ExecutarLinters` só confere nó agêntico. O porteiro não roda o nó determinístico.
- O comando valida o DAG por inteiro (`v5.Decodificar`). DAG inválido sai com código 1.
- Nenhum PDF real foi gerado neste ciclo.

## 4. Sugestões de melhoria

- Ciclo 15: campo opcional `output_files` no nó (DAG 5.5) para o porteiro passar os arquivos ao linter sem argumento manual.
- Gancho no harness que recusa a escrita do artefato de um nó que não está aberto.
- Subcomando `dag executar rodar` que executa nós determinísticos e `command` do DAG.
- Disjuntor por nó e relatório `status` com a causa do último bloqueio.
