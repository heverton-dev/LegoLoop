---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-16
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-16]
---

# REPORT: Plano B, ciclo 16 (guarda de parada do porteiro)

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-16.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-16.md)

## 1. Resultado

- Novo pedido `legoloop dag executar guardar [--dir DIR]` (`internal/cli/dag_guarda.go`). Ele serve de gancho `Stop` do harness.
- Com nó `aberto` em qualquer execução de `DIR/.legoloop`, sai com 2 e cita `execução:nó`. O harness devolve o motivo ao modelo, e o agente não pára sem rodar `concluir`.
- Sem nó aberto, sai com 0. Payload com `stop_hook_active` verdadeiro, pasta ausente, estado ilegível e payload ilegível também saem com 0.
- `runtimev5.NosAbertos(dir)` (`internal/runtimev5/guarda.go`) lê os arquivos `execucao-*.json` e ignora lixo.
- O gancho entrou em `.claude/settings.local.json`, ao lado de `stept lint --hook`. Os dois rodam em toda parada.
- `bin/legoloop.exe` foi recompilado antes da edição do gancho, porque um binário sem `guardar` sairia com 2 por uso errado e travaria toda parada.

## 2. Provas

- `TestNosAbertosListaEOrdena` e `TestNosAbertosIgnoraPastaAusenteEArquivoIlegivel` passam (`internal/runtimev5/guarda_test.go`).
- `TestGuardarBloqueiaNoAbertoELiberaDepoisDeConcluir` usa o DAG real de `legoloop-dossie-pdf` e o `taxlinter` real: sem execução libera, com nó aberto dá 2, depois de `concluir` libera.
- `TestGuardarNuncaTravaASessao` cobre `stop_hook_active`, payload ilegível, payload vazio e argumento sobrando.
- `TestGanchoGuardarEstaNoSettingsLocal` lê o JSON do gancho e exige as duas guardas. Ele pula se o arquivo não existir, porque o arquivo fica fora do git.
- `echo '{}' | bin/legoloop.exe dag executar guardar --dir .` sai com 0 no repositório.
- `funclen`, `go vet ./...`, `gofmt -l`, `go build`, `espinha verificar` saem limpos. `dag linters --auditar` mostra 0 lacunas em 53 DAGs.
- `go test -count=1` em grupos: 102 dos 104 pacotes passaram na rodada. Os 2 restantes passam depois da correção da seção 3.

## 3. Falhas fora do ciclo

- `internal/assets` (`TestSkillsSemTermoProibido`) e `internal/cli` (`TestInstalarSkills`) falham por causa da pasta nova `skills/legoloop-layers-extract/`.
- A pasta não está no git e foi criada às 11:52 de hoje, fora deste ciclo. O `SKILL.md` usa um termo proibido pelo `taxlinter` na linha 3, e a contagem de funções nativas passou de 99 para 100.
- Corrigido a pedido do usuário: o termo na linha 3 virou "Processos" e a contagem esperada subiu para 100 em `internal/cli/instalar_skills_test.go:18`.
- Depois da correção, `go test -count=1 ./internal/assets ./internal/skills` e `-run TestInstalarSkills ./internal/cli` passam.
- Os dois testes passaram na rodada do ciclo 15, antes de a pasta existir.

## 4. Desvios e limites

- A guarda só bloqueia a parada. Ela não obriga a abrir o nó antes do trabalho: quem não chama `abrir` não tem nó aberto e não é barrado.
- Nó aberto e abandonado bloqueia a primeira parada de cada ciclo do harness. A segunda passa por causa de `stop_hook_active`.
- Sem comando para abandonar nó. O agente só sai do bloqueio com `concluir`.
- `settings.local.json` fica fora do git. Outro clone precisa repetir a edição.
- A guarda lê a entrada padrão até o fim. Rodada à mão no terminal, ela espera o fim da entrada. Use `< /dev/null`.

## 5. Sugestões de melhoria

- Gancho `PreToolUse` que recuse gravar o artefato de um nó não aberto, para obrigar o `abrir`.
- Comando `abandonar` para fechar nó aberto sem concluir, com motivo no estado.
- Mover o gancho para um `.claude/settings.json` versionado, para valer em todo clone.
- Subcomando `rodar` para executar nós determinísticos, como a geração do PDF.
