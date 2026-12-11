---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-17
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-17]
---

# REPORT: Plano B, ciclo 17 (vigia de escrita do porteiro) e fechamento da série

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-17.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-17.md)

## 1. Resultado

- Novo pedido `legoloop dag executar vigiar [--dir DIR]` (`internal/cli/dag_vigia.go`), gancho `PreToolUse` do harness.
- Com a ferramenta gravando o artefato de um nó que não está aberto, sai com 2 e manda rodar `abrir`. Nos outros casos sai com 0.
- `Iniciar` grava o `artifact_path` de cada nó agêntico em `Execucao.Artefatos`. Estado antigo, sem o campo, não barra nada.
- `runtimev5.EscritaBarrada` (`internal/runtimev5/vigia.go`) casa o caminho com o modelo do artefato. `${NOME}` casa com um nome de um nível.
- O gancho `PreToolUse` com `Write|Edit|MultiEdit` entrou em `.claude/settings.local.json`, junto dos dois ganchos `Stop`.
- O teste intermitente do `runner` foi corrigido: a criação do arquivo usa `rename`, e a escrita em duas etapas não aparece mais ao observador (`internal/runner/mutacao_test.go`).

## 2. Provas

- `TestEscritaBarradaSegueOEstadoDoNo` e `TestEscritaBarradaLiberaOQueNaoECasamento` passam em `internal/runtimev5`.
- `TestVigiarBarraOArtefatoDoNoNaoAberto` usa o DAG real `legoloop-addy-osmani`: sem execução libera, nó pendente dá 2, arquivo alheio libera, nó aberto libera.
- `TestVigiarNuncaTravaASessao` cobre payload ilegível, vazio, sem caminho, caderno e argumento sobrando.
- `TestGanchoVigiarEstaNoSettingsLocal` lê o JSON e exige o `matcher` e o comando.
- `TestMutacaoFileWatcher*` passou 40 vezes com `-cpu 1,2`, e o pacote `runner` passou nos lotes da suíte.
- `go test -count=1` verde nos 104 pacotes, sem nenhuma falha, em lotes. O `cli` levou 70,6 s.
- `funclen`, `go vet ./...`, `gofmt -l`, `go build`, `espinha verificar` saem limpos. `dag linters --auditar` mostra 0 lacunas em 53 DAGs.

## 3. Limites

- A vigia só olha as ferramentas `Write`, `Edit` e `MultiEdit`. Gravar por `Bash` não passa por ela.
- Nó cujo artefato é só `${VARIAVEL}`, sem parte fixa, não é barrado. Isso vale para o `n01_prosa` do `legoloop-dossie-pdf`.
- Nó concluído barra a reescrita do artefato, e não há comando para reabrir nó concluído.
- `settings.local.json` fica fora do git. Outro clone precisa repetir a edição.
- O porteiro não chama agente e `aprovar` não confere quem pede.

## 4. Fechamento da série

- A série do Plano B terminou. Os ciclos 8 a 13 cumpriram o plano original, e os ciclos 14 a 17 entregaram o executor porteiro, o artefato do nó, a guarda de parada e a vigia de escrita.
- Nenhum ciclo novo está aberto. Os limites da seção 3 são decisão do usuário, e não trabalho em curso.
- Nada foi commitado.
