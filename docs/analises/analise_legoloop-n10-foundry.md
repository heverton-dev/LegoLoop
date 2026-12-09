# Análise • processo `legoloop-n10-foundry`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-n10-foundry/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-n10-foundry/SKILL.md` (inteira), `comandos/legoloop-legoloop-n10-foundry.md` (nome).
Lido do motor: `internal/orchestrix/unit.go:77-106` (`buildUnitPrompt`), `unit_run.go:1-290` (`runUnitTask`, `unitAttempt`, `unitCommand`), `internal/cli/commands.go:199-222`, `internal/runner/runner.go` (uso de `Status`), `internal/dag/provenance.go`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-n10-foundry/pipeline.dag.json` (✓ 4 nós válidos), `sha256sum` de 3 textos curtos, `ls` dos artefatos e documentos, `bin/legoloop.exe run --help`, `grep`, `git log`.
Limite: não executei o processo (4 nós `unit_no` chamam LLM e reescrevem código do motor). Onde a prova é só de código, o texto diz "por código".

## 1. Como o processo funciona hoje (resumo)

Quatro nós `unit_no` em sequência, todos com `status: "COMPLETED"`. n01 `schemas/dag.v1.json`, n02 `internal/runner/retry.go`, n03 `internal/runner/redteam_blueteam.go`, n04 `internal/cli/autopilot.go`. Cada nó tem `output.gate` = `exit_code == 0 && file_exists(<artefato>)`.
Um nó `unit_no` cria uma worktree git, chama o modelo com ferramentas de arquivo, roda o `command` (se houver), avalia o gate e aplica no workdir principal (`unit_run.go:44-77`). Exige `--allow-unit-no` (`commands.go:221`; `unit_run.go:83`).
O DAG é retrospectivo: descreve código que já existe no repositório (data do DAG: 2026-11-09).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Os 4 gates passam por inércia: os artefatos já existem e nenhum nó tem `command` de verificação

O gap encontrado: cada nó grava um arquivo que já está no repositório, e o gate é `exit_code == 0 && file_exists('<arquivo>')`. Sem `command`, o `exit_code` é sempre 0.
Onde está: `pipeline.dag.json` nós n01..n04 (`output.gate`, `verification.gate`, sem campo `command`); `internal/orchestrix/unit_run.go:276-279` (`unitCommand`).
Evidência real: `ls schemas/dag.v1.json internal/runner/retry.go internal/runner/redteam_blueteam.go internal/cli/autopilot.go` → os 4 existem. `unit_run.go:276-279`: `if len(n.Command) == 0 { return nil, 0, nil }` (código de saída 0, sem saída). `unit.go:89-93`: sem `command`, o prompt não diz "Não encerre sem editar".
Como interfere no resultado final: o nó aprova na 1ª tentativa mesmo que o modelo não edite nada ou estrague o arquivo. O "verde" não prova nada sobre o código (Andon, SBAR, Red/Blue, Autopilot).
Como eliminar:
1. Acrescentar a cada nó `command` real: n01 `legoloop validate schemas/dag.v1.json`; n02 `go test -count=1 ./internal/runner -run 'Andon|Sbar|Retry'`; n03 `go test -count=1 ./internal/runner -run 'RedTeam|BlueTeam'`; n04 `go test -count=1 ./internal/cli -run Autopilot`.
2. Trocar o gate por `exit_code == 0 && has_pattern(...)` sobre a saída do teste.
3. Teste de contrato: todo `unit_no` declara `command`.
4. Verificação: `go test -count=1 ./internal/runner` e `bin/legoloop.exe validate`.

### G02 • CRÍTICO • O nó não diz ao modelo o que construir: o prompt é gerado só com ID, `spec_ref` e gate

O gap encontrado: `buildUnitPrompt` monta o texto com o ID do nó, o `spec_ref`, o teste-alvo (`test_seam.signature`/`file`), o gate, o `command` e a lista de arquivos permitidos. Aqui o `spec_ref` é `AC-n01_contracts_and_schemas` (sem spec), o `test_seam` tem as chaves `type` e `target` (não lidas) e não há `command`.
Onde está: `pipeline.dag.json` nós n01..n04 (`spec_ref`, `test_seam`); `internal/orchestrix/unit.go:77-106`.
Evidência real: `grep -rln 'AC-n01_contracts_and_schemas' docs processos skills internal` não acha nada fora do próprio DAG. `unit.go:85` lê `n.TestSeam["signature"]` e `n.TestSeam["file"]`; o DAG usa `type`/`target`. `ls docs/specs docs/intents docs/plans | grep -i 'n10\|foundry'` → vazio. O nome do nó ("Motores de Fronteira Industrial N10") é a única descrição da tarefa.
Como interfere: o modelo recebe "edite só estes arquivos" sem objetivo. Pode reescrever `internal/runner/retry.go` (motor real) à vontade, e G01 aprova.
Como eliminar:
1. Escrever `docs/specs/2026-12-08_SPEC_N10_FOUNDRY.md` com AC-N10-01..04 (comportamento esperado de cada arquivo).
2. Em cada nó, `spec_ref: AC-N10-0X` e `test_seam: {file: <arquivo>_test.go, signature: TestX}`.
3. `internal/artefato/trace.go` deve falhar se o `spec_ref` não existir em spec (ver `analise_legoloop-fabricar-apps.md` G14).
4. Verificação: `grep -rn AC-N10 docs/specs`.

### G03 • ALTO • O nó reescreve código de produção do motor sem proteção de teste

O gap encontrado: os artefatos são arquivos vivos do motor (`internal/runner/retry.go` tem a regra `MaxNodeRetries`, usada por todos os processos). O `write_boundary: strict` permite escrever exatamente neles.
Onde está: `pipeline.dag.json` nó `n02_andon_and_sbar` (`output.artifact: internal/runner/retry.go`), n03, n04; `internal/orchestrix/unit_run.go:44-77`.
Evidência real: `git log -3 -- internal/runner/retry.go` → `0b31d4a` (2026-11-22), `36a7088` (2026-11-20), `ea75ab7` (2026-11-09): o arquivo evoluiu depois do DAG. A worktree aplica a mudança no principal se o gate passar (`w.Apply(report.Changed)`, `unit_run.go:73`).
Como interfere: uma execução acidental regrediria os 4 arquivos para o texto de um modelo, e o gate aprovaria (G01). Os commits de 2026-11-20 e 2026-11-22 seriam sobrescritos.
Como eliminar:
1. Marcar o processo como documental (`trigger: manual`, descrição "retrospectivo") e retirar os nós `unit_no` que reescrevem código existente; substituir por nós `script` que apenas verificam (`go test`).
2. Se a intenção for evoluir o código, criar DAG novo por ticket, com teste vermelho primeiro.
3. Verificação: `bin/legoloop.exe validate` e `git status` após dry-run.

### G04 • ALTO • `upstream_signatures` são hashes de textos triviais; a rota não existe

O gap encontrado: `intent`, `spec` e `plan` são, respectivamente, o sha256 da string vazia, de `a` e de `3`.
Onde está: `pipeline.dag.json` `upstream_signatures` (linhas 7-12).
Evidência real: `printf '' | sha256sum` → `e3b0c442…b855` (igual a `intent`); `printf 'a' | sha256sum` → `ca978112…e48bb` (igual a `spec`); `printf '3' | sha256sum` → `4e074085…b49fce` (igual a `plan`). `ls docs/routes/2026-11-09_ROUTE_N10_FOUNDRY.json` → `No such file or directory`.
Como interfere: viola a Lei Zero Stubs; as assinaturas passam por "rastro" sem apontar para documento nenhum. O processo não tem INTENT/SPEC/PLAN/ROUTE reais.
Como eliminar:
1. Gerar a Tríade real (INTENT, SPEC, PLAN, ROUTE) e gravar `{path, sha256}`.
2. Ou remover `upstream_signatures` do DAG.
3. Teste: nenhum hash do DAG pode ser sha256 de texto de até 8 bytes.

### G05 • ALTO • A SKILL promete 7 protocolos e 6 motores; o DAG cobre 4 nós e 1 artefato por motor agrupado

O gap encontrado: a SKILL descreve Motor I (Anti-Reward Hacking), II (AST), III (antibodies.db), IV (FinOps), V (OTel), VI (Fuzzing) e 7 protocolos (BLUF, STE, EARS, FMEA, ICAO, Jidoka, SBAR). O n03 "Motores de Fronteira" tem 1 artefato (`redteam_blueteam.go`); não existe nó para AST, antibodies, FinOps, OTel ou Fuzzing.
Onde está: `SKILL.md` seções 1 e 2; `pipeline.dag.json` nó `n03_n10_frontier_engines`.
Evidência real: `grep -c 'ast\|fuzz\|otel\|antibodies' processos/legoloop-n10-foundry/pipeline.dag.json` → 0 (os termos não aparecem no DAG).
Como interfere: a SKILL anuncia uma fábrica que o processo não executa nem verifica.
Como eliminar: um nó `script` por motor com teste (`go test -run`, `go test -fuzz` por 10 s) e gate; ou reduzir a SKILL ao escopo do DAG.

### G06 • MÉDIO • `status: "COMPLETED"` fixo nos 4 nós é afirmação sem prova

O gap encontrado: todo nó grava `status: COMPLETED`. O runner não usa esse valor para pular nem para provar execução.
Onde está: `pipeline.dag.json` (4 nós).
Evidência real: `grep -rn '"COMPLETED"' internal --include=*.go` (sem testes) acha só `internal/interview/session.go:24` (outro domínio); `runner.go` só usa `Status` do resultado (`StatusPassed`, `StatusGateFailed`, ...). `memoria_execucao.json` tem `etapa_atual: ""` e `atualizado_em: 2026-11-14`.
Como interfere: o Studio ou leitor humano vê "concluído" sem recibo; a memória de execução não confirma.
Como eliminar: voltar a `PENDING` e deixar o motor gravar o estado (`AplicarEstados`, `provenance.go:94`), com recibo por nó.

### G07 • MÉDIO • Campos do nó sem leitura no motor ou com valor inválido

O gap encontrado: `nature: "skill"` no n03 (a SKILL define `nano|micro|epic`); `limits.max_duration_sec`, `max_prompt_tokens`, `max_completion_tokens` e `verification.exit_code` não são lidos; `max_parallel_workers: 2` contradiz `concurrency.mode: sequential` e `max_parallel_subagents: 1`.
Onde está: `pipeline.dag.json` n03 (`nature`), todos os nós (`limits`, `verification`), `execution_strategy`.
Evidência real: `SKILL.md` (do `legoloop-mega-pipeline`) define `nature` como `nano|micro|epic`; no código, `unit_retention.go:32-56` só lê `diagnostic*` em `verification`. O `roteamento.PoliticaDeFalha(n.Nature)` (`unit_run.go:62`) depende da natureza: `skill` não é classe conhecida (ver hipótese H3).
Como interfere: não há teto de tokens/duração efetivo; a classe de falha do n03 é indefinida.
Como eliminar: `nature: micro` no n03; mover limites para campos lidos (`token_budget`, `timeout_sec`); teste de schema que rejeita natureza desconhecida.

### G08 • MÉDIO • `rollback_strategy: stash_changes` e `checkpoint_commit` sem implementação

O gap encontrado: os nós declaram `rollback_strategy: stash_changes`; a política global declara `git_strategy: checkpoint_commit` e `commit_on_node_pass: true`.
Onde está: `pipeline.dag.json` `execution_strategy.rollback_policy`.
Evidência real: `grep -rn 'stash_changes' internal --include=*.go` (sem testes) → só `internal/plangen/plan_md.go:51` e `route.go:276` (geradores de texto); `checkpoint_commit` não aparece. O `unit_no` usa worktree descartável, não stash.
Como interfere: o contrato promete rollback e commit automático que não existem. Se alguém os implementar, entram em conflito com a regra do projeto (commit só a pedido do usuário).
Como eliminar: remover ou trocar por `abort_and_pause`; teste que rejeita valor sem implementação.

### G09 • MÉDIO • Pasta incompleta e roteamento de triagem inexistente

O gap encontrado: faltam `.processo.json` e `.studio.json`; `anticorpos.json` vazio; a triagem cita `legoloop legoloop-n10-foundry` e `/legoloop-legoloop-n10-foundry` (prefixo duplicado) e 4 slashes `/legoloop-n10-foundry-*`; a pasta de comandos só tem `legoloop-legoloop-n10-foundry.md`.
Onde está: `processos/legoloop-n10-foundry/`; `triagem.json`; `skills/legoloop-n10-foundry/comandos/`.
Evidência real: `ls processos/legoloop-n10-foundry` → `ANTICORPOS.md anticorpos.json memoria_execucao.json pipeline.dag.json triagem.json`; `ls skills/legoloop-n10-foundry/comandos` → 1 arquivo. `espinha/registro.json:489` registra o slug.
Como interfere: o roteador sugere comandos que não existem; o Studio não enxerga o manifesto.
Como eliminar: gerar manifesto, criar ou remover slashes, renomear o comando.

### G10 • BAIXO • A SKILL não declara `consumes/produces/artifact/gate` e cita comando não ajustado

O gap encontrado: o frontmatter tem só `name` e `description`. Os comandos canônicos citam `processo.dag.json` (nome genérico; o arquivo real é `pipeline.dag.json`).
Onde está: `skills/legoloop-n10-foundry/SKILL.md` frontmatter e seção 3.
Evidência real: leitura; `ls processos/legoloop-n10-foundry/processo.dag.json` não existe (só `pipeline.dag.json`). `bin/legoloop.exe run --help` confirma `run` e `--allow-unit-no`, mas não há menção a `--allow-unit-no` na SKILL.
Como interfere: um agente que siga a SKILL copia o comando e falha, e a SKILL não avisa que os nós exigem `--allow-unit-no`.
Como eliminar: completar o frontmatter e trocar o caminho e as flags nos comandos.

## 3. Melhorias e sugestões

### M01 • Gate de `unit_no` obrigar `command` ou `test_seam` válido
Qual é a melhoria/sugestão: `legoloop validate` rejeita nó `unit_no` sem `command` e com `test_seam` sem `file`/`signature`.
Onde deve ser implementada: `internal/dag/schema_v2.go` e `internal/dag/tipos.go`.
Como vai interferir: pega G01 e G02 em todos os DAGs com `unit_no` (por exemplo `legoloop-homologacao`).
Plano: 1. regra no validador; 2. teste com nó sem `command`; 3. `go test ./internal/dag`.

### M02 • Transformar o processo em auditoria dos motores N10
Qual é a melhoria/sugestão: um DAG de scripts que roda os testes de cada motor (`go test`, `go test -fuzz`) e grava um relatório, sem reescrever código.
Onde deve ser implementada: `processos/legoloop-n10-foundry/pipeline.dag.json`.
Como vai interferir: reaproveita o nome e a SKILL, elimina o risco de G03 e cumpre os motores V e VI.
Plano: 1. nó script por motor; 2. gate `exit_code == 0`; 3. nó final de relatório.

### M03 • Relatório de First-Pass Yield
Qual é a melhoria/sugestão: gravar `flight_record.json` por execução (Motor V da SKILL).
Onde deve ser implementada: `internal/runner/telemetry.go` (já existe) e nó final.
Como vai interferir: dá prova numérica ao "N10".
Plano: 1. confirmar o formato; 2. nó que lê a telemetria; 3. teste.

## 4. Hipóteses a verificar

H1: um `unit_no` sem `command` aprova sem editar. Provar com `legoloop run --allow-unit-no` em cópia do repositório e modelo fake (`unit_run_test.go` já tem helper).
H2: o motor aceita `nature: skill` sem erro. Provar com `roteamento.PoliticaDeFalha("skill")` em teste.
H3: `legoloop validate` rejeita `status: COMPLETED`. Provar: já passou (✓ 4 nós válidos); logo o status não é validado.
H4: a worktree de `unit_no` isola de verdade os 4 arquivos de produção. Provar em cópia do repositório com `git status` após a execução.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | 4 gates passam por inércia | pipeline.dag.json; unit_run.go:276-279 |
| G02 | CRÍTICO | prompt sem objetivo (spec_ref e test_seam mortos) | pipeline.dag.json; unit.go:77-106 |
| G03 | ALTO | reescreve código de produção sem teste | pipeline.dag.json n02..n04 |
| G04 | ALTO | assinaturas = sha256 de "", "a", "3" | pipeline.dag.json:7-12 |
| G05 | ALTO | SKILL promete 6 motores, DAG cobre 1 | SKILL.md; n03 |
| G06 | MÉDIO | `COMPLETED` fixo sem recibo | pipeline.dag.json |
| G07 | MÉDIO | campos mortos e `nature: skill` | pipeline.dag.json |
| G08 | MÉDIO | `stash_changes`/`checkpoint_commit` sem implementação | pipeline.dag.json |
| G09 | MÉDIO | pasta e triagem incompletas | processos/legoloop-n10-foundry/ |
| G10 | BAIXO | SKILL sem contrato e com comando genérico | SKILL.md |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
