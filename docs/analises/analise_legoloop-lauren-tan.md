# Análise • processo `legoloop-lauren-tan`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-lauren-tan/`: `pipeline.dag.json` (6 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-lauren-tan/SKILL.md`, `comandos/`.
- A skill dos nós: `~/.aidd/canonical/skills/aidd-lauren/SKILL.md` (16.802 bytes).
- Motor: `internal/orchestrix/prompt.go`, `backends.go`, `internal/dag/provenance.go`, `internal/runner/runner.go`, `retry.go`, `internal/artefato/trace.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-lauren-tan/pipeline.dag.json` → `✓ Processo Lauren Tan pstack (6 Sub-Processos) v1.0.0 — 6 nós válidos, sem ciclos`.
- `cmp` Cofre × repositório das SKILLs `legoloop-lauren-tan` → IGUAL; `aidd-lauren` existe no Cofre (verificações passaram).
- `printf '' | sha256sum`, `printf 'a' ...`, `printf '3' ...` → `e3b0c44298fc1c14…`, `ca978112ca1bbdca…`, `4e07408562bedb8b…` (iguais a `intent`, `spec`, `plan` do DAG).
- `ls docs/routes docs/specs docs/intents docs/plans | grep -i lauren` → vazio.
- `ls processos/legoloop-lauren-tan/processo.dag.json` → não existe.

Limite honesto: não executei o processo (6 chamadas de modelo). O que depende de execução está na seção 4. Este processo tem a mesma estrutura do `legoloop-addy-osmani`; repito as evidências para o relatório ser autônomo (ver `analise_legoloop-addy-osmani.md`).

## 1. Como o processo funciona hoje (resumo)

Seis nós `type: skill`, todos com `ref: skills/aidd-lauren`, em cadeia.

- 1 intenção → `docs/intents/${DATA}_INTENT_${TEMA}.md` (lê a pasta `docs/intents/`).
- 2 arquitetura → `docs/specs/${DATA}_SPEC_${TEMA}.md`.
- 3 decomposição → `docs/plans/${DATA}_PLAN_${TEMA}.md`.
- 4 TDD → `docs/reports/TDD_REPORT.md`.
- 5 verificação no artefato real → `docs/reports/REPORT.md`.
- 6 unslop e ship → `docs/reports/RETRO.md`.

Por código, cada nó envia ao modelo o `SKILL.md` inteiro da skill + `context_in` + `inputs` (`prompt.go:30-39`), sem ferramentas (`backends.go:178-184`); o motor grava o texto no artefato.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `context_in: ["docs/intents/"]` é pasta: "arquivo fantasma" na partida

O gap encontrado: o nó 1 usa uma pasta como entrada; a provência só aceita arquivo.

Onde está: `pipeline.dag.json:33-35`; `internal/dag/provenance.go:21-28, 36-39`; `internal/runner/runner.go:129`.

Evidência real: `provenance.go:38-39`: `return err == nil && !st.IsDir()`. Sem arquivo e sem nó ancestral que produza `docs/intents/`, `provenance.go:23-26` devolve o erro `... (arquivo fantasma)`. O nó 1 não tem ancestral. O `validate` (✓ acima) não chama essa checagem; o `runner.Run` chama (`runner.go:129`).

Como interfere no resultado final: `legoloop exec legoloop-lauren-tan` falha antes do nó 1, por código (H1). O `validate` verde engana.

Como eliminar, passo a passo:
1. Trocar a pasta por arquivo (`inputs: {"pedido": "var.pedido"}` ou um `pedido.md`).
2. Fazer `validate` chamar `ValidateProvenance`.
3. Teste Go: `context_in` de diretório falha no `validate`.
4. Verificar: `legoloop validate` falha antes da correção e passa depois.

### G02 • CRÍTICO • TDD, verificação "no artefato real" e unslop são texto de modelo sem ferramenta e sem código-alvo

O gap encontrado: os nós 4 (TDD), 5 (verificação formal no artefato real) e 6 (higiene de código e ship) são `skill`. O modelo não escreve nem edita código, não roda teste e não abre o artefato. `verification.command: go test -count=1 ./...` não é executado.

Onde está: `pipeline.dag.json:204-248` (nó 4), `:259-303` (nó 5), `:314-358` (nó 6); `:79-81, 134-136, 189-191, 244-246, 299-301, 354-356` (`verification`); `backends.go:178-184`.

Evidência real: `backends.go:184`: `"--tools", ""`; cwd em `MkdirTemp` (`:178`). `grep -n "Verification" internal/orchestrix/*.go` (sem testes) → só `unit_retention.go:32-62` (`diagnostic*`). O `context_in` do nó 5 é o `TDD_REPORT.md` (texto), não o artefato real.

Como interfere no resultado final: `REPORT.md` pode declarar "verificado formalmente" e `RETRO.md` "código limpo e liberado" sem que nada tenha sido executado. A aprovação é falsa e bem redigida.

Como eliminar, passo a passo:
1. nó 4: `unit_no` com `command: ["go","test","-count=1","./..."]`, `test_seam` e `write_boundary: strict` (exige `--allow-unit-no`).
2. nó 5: `script` que roda `legoloop validate`, `go vet` e `go test` e grava a saída em `REPORT.md` (modelo só resume depois).
3. nó 6: `script` com `gofmt -l` e o linter de taxonomia; reprovar se houver saída.
4. Verificar: cada relatório cita comando e exit real.

### G03 • ALTO • Mesma skill de 16,8 KB em todos os nós; nenhum nó recebe o pedido

O gap encontrado: o prompt de cada nó traz a skill inteira, o ID e o nome do artefato. O nome do nó não entra no prompt e nenhuma entrada descreve o que construir.

Onde está: `pipeline.dag.json:59, 114, 169, 224, 279, 334` (`ref` igual); `prompt.go:30-39`.

Evidência real: `grep -n '"ref"' pipeline.dag.json` → 6 linhas iguais; `prompt.go:30-32` só usa `n.ID`, `n.Output.Artifact`, `n.Output.Gate`, skill, `context_in`, `inputs`.

Como interfere no resultado final: o modelo adivinha a etapa; o tema vira pedaço de nome de arquivo.

Como eliminar, passo a passo:
1. Acrescentar `inputs: {"pedido": "var.pedido"}` e uma instrução por nó (modelo em `skills/legoloop-lauren-tan/modelos/`, lido por `inputs: file(...)`; `prompt.go:127-137` só lê `SKILL.md`).
2. Declarar `DATA`, `TEMA`, `pedido` obrigatórios.
3. Teste: os 6 prompts são diferentes.

### G04 • ALTO • Gates de existência; três relatórios com nome fixo

O gap encontrado: os 6 gates são `file_exists`. `TDD_REPORT.md`, `REPORT.md` e `RETRO.md` não têm data nem tema.

Onde está: `pipeline.dag.json:57, 112, 167, 222, 277, 332` (gates) e `:221, 276, 331` (nomes fixos).

Evidência real: `pipeline.dag.json:276`: `"artifact": "docs/reports/REPORT.md"`. Os três primeiros artefatos usam `${DATA}_..._${TEMA}`.

Como interfere no resultado final: execuções de temas diferentes se sobrescrevem; o gate aceita arquivo antigo.

Como eliminar, passo a passo:
1. Renomear para `docs/reports/${DATA}_REPORT_${TEMA}.md` etc.
2. Gates com conteúdo (`has_pattern(...,'^VEREDITO: ')`).
3. Verificar: 2 execuções → 2 conjuntos de arquivos.

### G05 • MÉDIO • `upstream_signatures` com SHA-256 de "", "a" e "3"; Spec, ROUTE e ACs inexistentes

O gap encontrado: `intent`, `spec`, `plan` são os hashes das strings `""`, `"a"`, `"3"`. A ROUTE `docs/routes/2026-11-09_ROUTE_LAUREN_TAN.json` não existe; não há Spec. Os `spec_ref` são `AC-subprocesso-N-...`.

Onde está: `pipeline.dag.json:364-367`, `:69, 124, 179, 234, 289, 344`; `internal/artefato/trace.go:25`.

Evidência real: `sha256sum` das três strings (acima); `ls docs/routes | grep -i lauren` → vazio; `trace.go:25` exige `AC-XX-N.N`. `grep -rn "sha256" internal/dag internal/runner internal/cli/exec.go` (sem testes) → 0 (nada confere hash).

Como interfere no resultado final: rastro Spec→DAG inexistente.

Como eliminar, passo a passo:
1. Escrever `docs/specs/2026-12-08_SPEC_LAUREN_TAN.md` com ACs `AC-LT-01.1`...
2. Hashes reais ou remover o bloco.
3. Alinhar `spec_ref`.

### G06 • MÉDIO • Campos declarados e não honrados; sem Stop-Gate

O gap encontrado: `commit_on_node_pass`, `git_strategy`, `rollback_strategy`, `limits.max_attempts`, `token_budget` e `test_seam` constam no DAG; o runner não os usa. Nenhum nó é `stop_gate`, embora o "ship" seja liberação.

Onde está: `pipeline.dag.json` (blocos `execution_strategy`, `limits`, `rollback_strategy`).

Evidência real: `grep -rn "commit_on_node_pass\|checkpoint_commit\|git_reset" internal --include=*.go` (sem testes) → só geradores; `retry.go:11`: `MaxNodeRetries = 2` fixo; `grep -c stop_gate pipeline.dag.json` → 0.

Como interfere no resultado final: o operador acredita em commit/rollback/retry que não existem; o nó 6 "libera" sem aprovação humana. Se o commit automático fosse implementado, violaria a regra de commit só por pedido.

Como eliminar, passo a passo:
1. Remover os campos mortos ou implementar a leitura.
2. Inserir `stop_gate` antes do nó 6.
3. Teste do runner para `max_attempts`.

### G07 • MÉDIO • Nomes e formatos inconsistentes

O gap encontrado: `id: lauren-tan` (pasta `legoloop-lauren-tan`); `ANTICORPOS.md` cita `processo: lauren-tan`; nome "6 Sub-Processos" para nós `type: skill`; a SKILL cita `processos/legoloop-lauren-tan/processo.dag.json` (inexistente); `consumes: Artifact:Idea`/`produces: Artifact:Spec` mas o artefato final é `RETRO.md`.

Onde está: `pipeline.dag.json:28-29`; `ANTICORPOS.md:3`; `SKILL.md:4-6, 15`.

Evidência real: `ls processos/legoloop-lauren-tan/processo.dag.json` → `No such file`; `SKILL.md:5-6`: `produces: Artifact:Spec`, `artifact: docs/reports/RETRO.md`.

Como interfere no resultado final: o roteador semântico e o operador seguem referências erradas.

Como eliminar, passo a passo:
1. Padronizar nomes e a referência para `pipeline.dag.json`.
2. Ajustar `produces` para o tipo real (relatório).
3. Verificar: `grep -rn processo.dag.json skills/legoloop-lauren-tan`.

### G08 • MÉDIO • Modelos heterogêneos sem justificativa; um deles é combo declarado como modelo

O gap encontrado: o nó 3 usa `model: t-chat-128k` (nome de combo do 9Router) em `mode: suggested`; o nó 6 usa `haiku` para a etapa que decide "ship".

Onde está: `pipeline.dag.json:65-66, 120-121, 175-176, 230-231, 285-286, 340-341`.

Evidência real: `orchestrix.go` `routes`: em `suggested`, cada candidato precisa existir no inventário (`Inventory.Source`); sem ele o nó falha com `nenhum modelo ... está no inventário`.

Como interfere no resultado final: dependendo do inventário local, o nó 3 pode falhar; a decisão de liberar fica com o modelo mais fraco.

Como eliminar, passo a passo:
1. Usar o combo em `routing.combo` com `mode: auto`, ou um modelo real.
2. Rotear o nó 6 pelo mesmo nível do nó 5.
3. Verificar: `legoloop doctor --json`.

### G09 • BAIXO • Triagem, anticorpos e memória

O gap encontrado: 6 `slash_command` na triagem sem arquivo (`comandos/` tem 1, prefixo duplicado); `exec` sem `--etapa`; anticorpos vazios (`total_anticorpos: 0`); memória sem sessão.

Onde está: `triagem.json`; `ANTICORPOS.md:4`; `anticorpos.json:1-5`.

Evidência real: `grep -c slash_command triagem.json` → 6; `legoloop exec --help` sem `--etapa`.

Como interfere no resultado final: ruído; G01 a G04 sem barreira.

Como eliminar, passo a passo:
1. Registrar anticorpos.
2. Criar ou remover slash commands.

## 3. Melhorias e sugestões

### M01 • Validação de provência no `legoloop validate`

Qual é a melhoria/sugestão: chamar `ValidateProvenance` no `validate`.

Onde deve ser implementada: `internal/cli` (`validate`) e `internal/dag/provenance.go`.

Como vai interferir no resultado final: pega G01 em todos os DAGs.

Plano passo a passo:
1. Chamar após o parse.
2. Rodar em todos os `processos/*/pipeline.dag.json`.
3. Corrigir os que falham.

### M02 • Unslop determinístico

Qual é a melhoria/sugestão: o nó 6 chama `gofmt -l`, o linter de taxonomia e a busca por comentários narrativos (o prompt do `unit_no` já tem a regra "Higiene de Código (lauren-unslop-ship)").

Onde deve ser implementada: nó 6 do DAG.

Como vai interferir no resultado final: higiene verificável, não declarada.

Plano passo a passo:
1. Listar os comandos.
2. Gate: saída vazia.
3. Teste com arquivo sujo.

### M03 • Teste de contrato dos 6 prompts

Qual é a melhoria/sugestão: teste que monta o prompt de cada nó e confere diferenças, presença do pedido e tamanho dentro do `token_budget`.

Onde deve ser implementada: `internal/orchestrix/` (teste de `buildPrompt`).

Como vai interferir no resultado final: G03 vira falha de CI.

Plano passo a passo:
1. Carregar o DAG.
2. Montar os 6 prompts com `Orchestrix{SkillsDir: ...}`.
3. Comparar.

## 4. Hipóteses a verificar

- H1 • `exec` falha com `arquivo fantasma` para `docs/intents/`. Prova: `timeout 60s legoloop exec legoloop-lauren-tan --var DATA=2026-12-08 --var TEMA=t` em cópia temporária.
- H2 • O prompt (skill de 16,8 KB) passa o `token_budget.input_tokens` declarado. Prova: medir `len(prompt)/4`.
- H3 • `t-chat-128k` está no inventário. Prova: `legoloop doctor --json`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `context_in` é pasta: arquivo fantasma na partida | `pipeline.dag.json`, `provenance.go` |
| G02 | CRÍTICO | TDD, verificação e unslop são texto sem ferramenta | `pipeline.dag.json`, `backends.go` |
| G03 | ALTO | Mesma skill em todos; sem pedido | `pipeline.dag.json`, `prompt.go` |
| G04 | ALTO | Gates de existência; nomes fixos | `pipeline.dag.json` |
| G05 | MÉDIO | Hashes de "", "a", "3"; Spec e ROUTE inexistentes | `pipeline.dag.json` |
| G06 | MÉDIO | Campos mortos; sem Stop-Gate | `pipeline.dag.json` |
| G07 | MÉDIO | Nomes e formatos inconsistentes | `SKILL.md`, `ANTICORPOS.md` |
| G08 | MÉDIO | Modelos heterogêneos; combo como modelo | `pipeline.dag.json` |
| G09 | BAIXO | Triagem, anticorpos, memória | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
