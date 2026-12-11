---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-15
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-15]
---

# REPORT: Plano B, ciclo 15 (porteiro lê o artefato do nó)

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-15.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-15.md)

## 1. Resultado

- `concluir` sem argumentos extras agora confere o artefato do nó. O caminho vem de `runtime_binding.artifact_path` no DAG (`internal/runtimev5/artefato.go`).
- A flag `--var NOME=valor`, repetível, troca `${NOME}` nesse caminho. Variável sem valor dá exit 1 e não conta falha no disjuntor.
- O caminho precisa ser relativo e ficar dentro de `--raiz`. Caminho absoluto ou com `..` é recusado.
- Só o nó agêntico recebe o artefato, porque só ele roda linter. Nó determinístico e nó fixado por hash seguem sem argumento.
- Argumentos posicionais de `concluir` continuam valendo e têm prioridade sobre o artefato.
- O estado do nó ganhou o campo `motivo`. O bloqueio o grava, `abrir` e a conclusão o limpam, e `status` o mostra.
- O `resumo` das mensagens de linter agora pula a linha de título (`===`). A mensagem de bloqueio cita o termo violado, e não o cabeçalho do `taxlinter`.

## 2. Provas

- `go test -count=1` verde nos 104 pacotes, em lotes. O `cli` levou 84,3 s.
- `TestPorteiroUsaOArtefatoDoNo` usa o DAG real de `legoloop-dossie-pdf` com o `taxlinter` real. Cobre: sem `--var`, caminho absoluto, texto com termo proibido, texto limpo e `status` com o motivo.
- `TestArtefatoDoNo*` (4 testes) cobre a troca de variáveis, a variável sem valor, o caminho fora da raiz e a troca sem repetição.
- `TestPorteiroGravaOMotivoDoBloqueio` prova gravar, mostrar e limpar o motivo. `TestResumoPulaOTituloDoLinter` prova o novo `resumo`.
- Fixtures: `internal/cli/testdata/porteiro/limpo.json` e `ruim.json`. O `taxlinter` lê `.json` e ignora `.txt`.
- `funclen`, `go vet ./...`, `gofmt -l`, `go build`, `espinha verificar` saem limpos. `dag linters --auditar` mostra 0 lacunas em 53 DAGs.
- `bin/legoloop.exe` recompilado. Nenhum arquivo de `processos/` nem baseline mudou neste ciclo.

## 3. Desvios e limites

- Desvio da direção original: não criei o campo `output_files` nem o DAG 5.5. O `artifact_path` já existia e bastava. O campo novo exigiria oráculo novo e migração de 53 DAGs.
- O `artifact_path` tem um só caminho por nó. Nó com vários arquivos de saída ainda precisa de argumentos posicionais.
- O mesmo caminho vai para todos os linters do nó. Um linter que espera outro tipo de arquivo reprova.
- O porteiro não obriga o agente a usá-lo, e `aprovar` não confere quem pede. Os dois limites do ciclo 14 seguem.
- O disjuntor vale por execução, não por nó.
- No lote 2 da suíte completa, `TestMutacaoFileWatcherCriaELogErro` (`internal/runner`) falhou uma vez sob carga. Passou 3 de 3 isolado e o pacote passou inteiro na repetição. O teste depende de tempo e o pacote não mudou.

## 4. Sugestões de melhoria

- Ciclo 16 com `output_files` (DAG 5.5), se você quiser vários artefatos por nó e linter por arquivo.
- Gancho no harness que chame `abrir` e `concluir` sozinho, para o agente não poder pular o porteiro.
- Subcomando `rodar` para executar nós determinísticos, como a geração do PDF.
- Disjuntor por nó, em vez de por execução.
- Estabilizar `TestMutacaoFileWatcherCriaELogErro` com espera por evento em vez de tempo fixo.
