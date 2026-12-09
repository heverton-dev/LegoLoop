# Análise • processo `legoloop-cadeia-fabricacao`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-cadeia-fabricacao/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`; não existem `anticorpos.json`, `memoria_execucao.json`, `.processo.json`), `skills/legoloop-cadeia-fabricacao/SKILL.md`, `comandos/legoloop-legoloop-cadeia-fabricacao.md`.
Lido dos filhos: `legoloop-ciclo` (3 nós `subprocesso`: concepcao, especificacao, planejamento), `legoloop-homologacao` (DAG de 14+ nós `unit_no`, `memoria_execucao.json`, SKILL), os 3 filhos de concepcao/especificacao/planejamento (cabeçalhos de DAG), e os filhos `fabricar-pecas`, `fabricar-processos`, `fabricar-apps` (ver relatórios irmãos).
Lido do motor: `internal/orchestrix/subloop.go`, `internal/studiodoc/hierarchy.go:10-22`, `internal/orchestrix/unit_run.go:83`, `internal/runner/runner.go:112-135`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-cadeia-fabricacao/pipeline.dag.json` (✓ 5 nós válidos, sem ciclos), `ls` de arquivos citados, `grep`, `sed`.
Limite: não executei a cadeia (LLM, Chrome, VPS, gate humano). Defeitos de execução vêm de leitura de código e estão marcados "por código"; o resto vai para "Hipóteses".

## 1. Como o processo funciona hoje (resumo)

Cinco nós `subprocesso` em sequência: n01 `legoloop-ciclo` (PLAN), n02 `legoloop-fabricar-pecas`, n03 `legoloop-fabricar-processos`, n04 `legoloop-fabricar-apps`, n05 `legoloop-homologacao` (relatório). Cada nó roda em sub-loop estéril (`subloop.go:17-43`), copia só `n.Inputs`, grava 1 artefato e apaga a pasta (`subloop.go:26`).
A profundidade chega a 4 níveis (cadeia → fabricar-processos → legoloop-fabricar...; cadeia → ciclo → concepcao). O limite `MaxSubprocessoDepth = 8` (`hierarchy.go:10`) cobre isso.
O teste `internal/artefato/cadeia_fabricacao_test.go:13-47` confere refs, triagem e frontmatter.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O artefato final de 3 dos 5 nós não bate com o que o filho entrega

O gap encontrado: n02 espera `out/01_pecas_veredito.md` (filho entrega `out/05_veredito.md`), n03 espera `out/02_processos_veredito.md` (filho entrega `out/04_auditoria_processo_veredito.json`, outra extensão), n04 espera `out/03_apps_veredito.md` (filho entrega `out/05_veredito.md`). Nenhum nó define `sub_artifact`.
Onde está: `pipeline.dag.json` nós `n02_fabricar_pecas`, `n03_fabricar_processos`, `n04_fabricar_apps` (`output.artifact`); `internal/orchestrix/subloop.go:223-231` e `243-251`.
Evidência real: `grep -c sub_artifact processos/legoloop-cadeia-fabricacao/pipeline.dag.json` → 0. `subloop.go:225-230` `subArtifact(n)` devolve `Output.SubArtifact` ou, se vazio, `Output.Artifact`. `finalizeSubloop` lê esse caminho no sub-loop e devolve `artefato final %q não produzido pelo sub-loop` se não existir. Artefato final do filho conferido nos DAGs: `fabricar-pecas` n03 `out/05_veredito.md`; `fabricar-processos` n03 `out/04_auditoria_processo_veredito.json`; `fabricar-apps` n03 `out/05_veredito.md`.
Como interfere no resultado final: mesmo que o filho funcione, o pai marca falha e a cadeia pára no n02. A homologação (n05) nunca roda.
Como eliminar:
1. n02: `"output": {"artifact": "out/01_pecas_veredito.md", "sub_artifact": "out/05_veredito.md", ...}`.
2. n03: `sub_artifact: out/04_auditoria_processo_veredito.json` e `artifact: out/02_processos_veredito.json` (extensão igual); ajustar `context_in` do n04.
3. n04: `sub_artifact: out/05_veredito.md`.
4. Teste em `cadeia_fabricacao_test.go`: o `subArtifact` do pai igual ao artefato final do filho (usando `studiodoc.DerivePorts`). Verificação: `go test ./internal/artefato -run Cadeia`.

### G02 • CRÍTICO • O n05 `legoloop-homologacao` é o plano de reparo do motor (14+ tickets `unit_no` de 2026-11-14), não uma homologação do que a cadeia fabricou

O gap encontrado: o DAG do filho tem 14 nós `unit_no` que editam `internal/runner/isolated.go`, `internal/dag/parity_v2_test.go`, `internal/studio/static/style.css`, `bin/legoloop.exe`, etc. O artefato final é `docs/reports/2026-11-14_REPORT_HOMOLOGACAO_ECOSISTEMA.md` (data e tema fixos). O pai espera `docs/reports/${DATA}_REPORT_HOMOLOGACAO_${TEMA}.md`.
Onde está: `processos/legoloop-homologacao/pipeline.dag.json` (nome `DAG-HOMOLOGACAO-ECOSISTEMA`, TICK-01.1..TICK-07.2; último `artifact` na linha 1254); `pipeline.dag.json` nó `n05_homologacao`.
Evidência real: `grep -c '"type": "unit_no"' processos/legoloop-homologacao/pipeline.dag.json` → 14. `grep -n artifact` mostra artefatos como `internal/runner/isolated.go` (linha 60), `internal/studio/static/palette.js` (1080) e `bin/legoloop.exe` (1171). Ver `skills/legoloop-homologacao/SKILL.md`: "auditoria, correção, verificação cega e fechamento do repositório LegoLoop".
Como interfere: o n05 não homologa nenhuma peça, processo ou app fabricados. Mesmo se rodasse, o filho grava `2026-11-14_REPORT...` e o pai lê `${DATA}_REPORT_..._${TEMA}`. Ele também pode reescrever código-fonte do motor (`unit_no` com `workspace: share`). O "relatório do ecossistema fabricado" não existe.
Como eliminar:
1. Criar `legoloop-homologacao-fabricacao`, processo pequeno que lê os 3 vereditos e valida a entrega (`legoloop validate`, `espinha verificar`, `go test` do que foi fabricado) e grava `docs/reports/${DATA}_REPORT_HOMOLOGACAO_${TEMA}.md`.
2. Trocar o `ref` do n05 e declarar `inputs` (3 vereditos).
3. Manter `legoloop-homologacao` (motor) como processo separado, fora da cadeia.
4. Teste: o artefato final do filho do n05 casa com o do pai. Verificação: `go test ./internal/artefato`.

### G03 • CRÍTICO • `context_in` e `inputs` não movem dados: os filhos rodam em pasta estéril sem os arquivos da etapa anterior

O gap encontrado: nenhum dos 5 nós declara `inputs`. O PLAN gerado pelo n01 não chega ao n02; os vereditos não chegam ao n03, n04, n05.
Onde está: todos os nós do `pipeline.dag.json`; `internal/orchestrix/subloop.go:127-158`.
Evidência real: `grep -c '"inputs"' processos/legoloop-cadeia-fabricacao/pipeline.dag.json` → 0. `collectSubloopInputs` (`subloop.go:141-158`) copia `n.Inputs` e, se vazio, os `Consumes` do catálogo sem `:`; `ports.go:86-96` devolve `Artifact:...` ou `Artifact:Any` (todos com `:`). Nada é copiado. O n05 filho cita `context_in` com arquivos inexistentes no repositório (`ls RELATORIO_AUDITORIA_GEMINI4.md AUDITORIA_FONTE.txt legoloop.exe docs/specs/2026-11-14_SPEC_HOMOLOGACAO_ECOSISTEMA.md` → 4 × `No such file or directory`).
Como interfere: cada filho trabalha sem a saída do anterior. Não há corrente: "cadeia" é só uma lista de execuções independentes. O n02 (`fabricar-pecas`) pede o PLAN, mas ele não chega (ver `analise_legoloop-fabricar-pecas.md` G02).
Como eliminar:
1. n02: `"inputs": {"plano": "docs/plans/${DATA}_PLAN_${TEMA}.md"}`; n03: `"inputs": {"plano": ..., "veredito_pecas": "out/01_pecas_veredito.md"}`; n04 e n05 de forma análoga.
2. Fazer `legoloop validate` falhar quando `context_in` do nó `subprocesso` não estiver em `inputs` (ver M01).
3. Teste com executor fake que confere os arquivos na pasta estéril.

### G04 • ALTO • Dois nós do ciclo não fecham o contrato interno: `concepcao` grava `_INTERVIEW_`, o `ciclo` espera `_INTENT_`

O gap encontrado: o filho `legoloop-concepcao` entrega `docs/intents/${DATA}_INTERVIEW_${TEMA}.md`; o nó `n01` de `legoloop-ciclo` declara `docs/intents/${DATA}_INTENT_${TEMA}.md` e o nó seguinte (`especificacao`) lê `docs/intents/${DATA}_INTENT_${TEMA}.md`.
Onde está: `processos/legoloop-ciclo/pipeline.dag.json:69-70` e `111-113`; `processos/legoloop-concepcao/pipeline.dag.json:78`.
Evidência real: `grep -n artifact processos/legoloop-concepcao/pipeline.dag.json` → `"docs/intents/${DATA}_INTERVIEW_${TEMA}.md"`; `grep -n artifact processos/legoloop-ciclo/pipeline.dag.json` (n01) → `_INTENT_`. Sem `sub_artifact`, `subArtifact(n)` lê `_INTENT_` no sub-loop de `concepcao`, e esse arquivo não é produzido por ele.
Como interfere: o n01 da cadeia falha no primeiro filho do ciclo (por código), e o PLAN não existe. Todos os nós seguintes ficam sem entrada.
Como eliminar: em `legoloop-ciclo` n01, `sub_artifact: docs/intents/${DATA}_INTERVIEW_${TEMA}.md`; e o nó de geração de INTENT converte INTERVIEW em INTENT, ou renomear o artefato do filho. Teste do contrato ciclo. (Este processo não está na minha lista; o gap vem da cadeia que o chama.)

### G05 • ALTO • Timeouts menores que a soma dos filhos; n04 de 3600 s com filho de ~4890 s

O gap encontrado: n01 900 s para 3 sub-loops; n02 1800 s; n03 1800 s (contém o stop-gate de 86400 s do `legoloop-fabricar`); n04 3600 s; n05 1800 s para 14 tickets.
Onde está: `pipeline.dag.json` `timeout_sec` e `limits.timeout_seconds`.
Evidência real: soma dos `timeout_sec` do `studio-apps` = 4890 s (relatório `analise_legoloop-fabricar-apps.md` G08), mais 900 + 900 do `fabricar-apps`; `processos/legoloop-fabricar/pipeline.dag.json` n06 `timeout_sec: 86400`; `processos/legoloop-homologacao/pipeline.dag.json` tem nós de 300 s × 14.
Como interfere: o pai cancela o filho no meio de um deploy ou de um gate humano. O rastro é apagado (G07).
Como eliminar: `timeout_pai >= soma(timeout_filho) * 1,2`; teste de contrato (M01).

### G06 • ALTO • Não existe passagem do `${TEMA}` da cadeia ao `legoloop-ciclo` e a obrigação `--var DATA/TEMA` está só na SKILL

O gap encontrado: a SKILL diz "Informe `--var DATA=AAAA-MM-DD --var TEMA=<TEMA>`". O DAG não declara essas variáveis. `upstream_signatures.ideia` é o texto "entrada em linguagem natural do usuário", que não é arquivo.
Onde está: `pipeline.dag.json` `upstream_signatures`; `SKILL.md` regra 3.
Evidência real: `runner.go:117` (`expandirArtefatos(d, opts.Vars)`) devolve erro se `${VAR}` não tiver valor (`internal/runner/artefatos_vars.go`); `internal/orchestrix/backends.go` `expandArgs` aceita variável ausente (vazio). A ideia do usuário não tem canal: `context_in: []` do n01.
Como interfere: o n01 não recebe a ideia; sem `--var`, a partida falha cedo (bom), mas o motivo é só erro de variável.
Como eliminar: declarar variáveis obrigatórias no DAG; `inputs: {"ideia": "docs/ideias/${DATA}_IDEIA_${TEMA}.md"}` no n01; teste de partida sem variável.

### G07 • ALTO • Evidência dos 5 filhos apagada; `preserve_artifacts: true` ignorado

O gap encontrado: `defer os.RemoveAll(subWorkdir)`.
Onde está: `internal/orchestrix/subloop.go:26`; `pipeline.dag.json` `rollback_policy.preserve_artifacts`.
Evidência real: `grep -n RemoveAll internal/orchestrix/subloop.go` → linha 26.
Como interfere: o relatório de homologação não pode citar recibos de peça, processo ou app, porque desapareceram.
Como eliminar: `retain_artifacts` por nó (cópia para `out/<run_id>/<nó>/`); teste.

### G08 • ALTO • `max_attempts: 3` ignorado; repetições de macroprocesso inteiro (2 vezes)

O gap encontrado: `limits.max_attempts: 3` em todos os nós; motor repete 2 vezes (`retry.go:11`).
Onde está: `pipeline.dag.json`; `internal/runner/retry.go:11`.
Evidência real: `const MaxNodeRetries = 2`.
Como interfere: uma falha no n04 repete o deploy de app (nó com efeito colateral) e refaz custos de LLM de todo o nó.
Como eliminar: ler `Limits.MaxAttempts` e marcar n04 como `max_attempts: 1`.

### G09 • MÉDIO • Todos os gates são `file_exists`; veredito reprovado passa

O gap encontrado: os 5 gates (`output.gate`, `verification.gate`) são `file_exists`.
Onde está: `pipeline.dag.json`.
Evidência real: leitura (5 gates).
Como interfere: com arquivos de vereditos obsoletos em `out/` (`ls out/fechamento_result.json`), a cadeia aceita resultado antigo.
Como eliminar: `has_pattern` do veredito e do `slug`; `out/${RUN_ID}/`.

### G10 • MÉDIO • Falta stop-gate humano entre fases com efeito externo

O gap encontrado: a cadeia fabrica peças, grava processos no cofre e publica app, sem nó `stop_gate` no pai.
Onde está: `pipeline.dag.json` (5 nós, nenhum `stop_gate`).
Evidência real: `grep -c stop_gate processos/legoloop-cadeia-fabricacao/pipeline.dag.json` → 0. A SKILL regra 1 só cita "artefatos datados aprovados".
Como interfere: nada pede aprovação do plano antes de fabricar; a regra é só texto. (O stop-gate do `legoloop-fabricar` não tem prompter no sub-loop, ver `analise_legoloop-fabricar-processos.md` G04.)
Como eliminar: `n01b_aprovar_plano` (`stop_gate`) entre n01 e n02, gravando `PLAN.approved.json`.

### G11 • MÉDIO • Faltam `anticorpos.json`, `memoria_execucao.json`, manifesto; anticorpo de profundidade não tem teste

O gap encontrado: só `ANTICORPOS.md` com 1 regra sobre `internal/studiodoc`.
Onde está: `processos/legoloop-cadeia-fabricacao/`.
Evidência real: `ls` → `ANTICORPOS.md pipeline.dag.json triagem.json`. `grep -rn MaxSubprocessoDepth internal --include=*_test.go` não cobre a cadeia real.
Como interfere: a regra "profundidade abaixo de 8" não é provada para este processo.
Como eliminar: teste que carrega a cadeia e calcula a profundidade máxima (`studiodoc/hierarchy.go`).

### G12 • MÉDIO • Triagem aponta para 5 slash commands inexistentes e para CLI `legoloop cadeia-fabricacao` que não existe

O gap encontrado: a triagem cita `/legoloop-cadeia-fabricacao-ciclo`, `-pecas`, `-processos`, `-apps`, `-homologar`. A pasta de comandos tem só `legoloop-legoloop-cadeia-fabricacao.md`.
Onde está: `triagem.json`; `skills/legoloop-cadeia-fabricacao/comandos/`.
Evidência real: `ls skills/legoloop-cadeia-fabricacao/comandos` → `legoloop-legoloop-cadeia-fabricacao.md`.
Como interfere: roteamento para o vazio; nome duplicado.
Como eliminar: criar os comandos ou remover da triagem; renomear.

### G13 • BAIXO • Roteamento `via 9router` nos 5 nós `subprocesso`; `upstream_signatures` sem hash

O gap encontrado: `runSubloop` não usa `routing`; `template_plan` é string sem `sha256`.
Onde está: `pipeline.dag.json`.
Evidência real: `subloop.go:17-43` sem `o.routes`.
Como interfere: ruído.
Como eliminar: `routing: {mode: manual, model: none}`; `{path, sha256}`.

## 3. Melhorias e sugestões

### M01 • Verificador de contratos pai→filho no `legoloop validate`
Qual é a melhoria/sugestão: para nó `subprocesso`: `sub_artifact`, `inputs`, timeout e variáveis conferidos contra o filho (recursivo até `MaxSubprocessoDepth`).
Onde deve ser implementada: `internal/dag/contratos.go` e `internal/cli/validate`.
Como vai interferir: pega G01, G03, G04, G05 antes da execução; `validate` hoje dá ✓ (saída real acima).
Plano: 1. percorrer filhos; 2. comparar; 3. teste; 4. `go test ./internal/dag ./internal/artefato`.

### M02 • Teste de ponta a ponta com executor fake para a cadeia inteira
Qual é a melhoria/sugestão: executor fake que grava cada artefato final e confere a corrente de dados n01→n05.
Onde deve ser implementada: `internal/artefato/cadeia_e2e_test.go`.
Como vai interferir: cumpre `tdd_enforced: true`.
Plano: 1. fake por `ref`; 2. afirmar inputs; 3. afirmar relatório final.

### M03 • Relatório consolidado da cadeia
Qual é a melhoria/sugestão: `out/<run_id>/RELATORIO_CADEIA.md` com tempo, custo, vereditos e caminhos de cada fase.
Onde deve ser implementada: nó script final.
Como vai interferir: uma página de prova.
Plano: depende de G07.

### M04 • Retomada por checkpoint
Qual é a melhoria/sugestão: `CHECKPOINT.json` por nó e `exec --retomar`.
Onde deve ser implementada: `internal/runner` e `internal/cli/exec.go`.
Como vai interferir: falha no n04 não refaz n01..n03.
Plano: gravar checkpoint, pular nós com recibo válido, teste.

## 4. Hipóteses a verificar

H1: n02 falha com "artefato final ... não produzido pelo sub-loop" (G01). Provar com executor fake que grava `out/05_veredito.md` no filho.
H2: `legoloop-homologacao` exige `--allow-unit-no` (`internal/cli/commands.go:221`; `internal/orchestrix/unit_run.go:83`). Provar com `legoloop run` sem a flag.
H3: a cadeia chega a profundidade 4 sem erro. Provar com `legoloop validate` recursivo e `go test ./internal/studiodoc`.
H4: `concepcao` produz `_INTERVIEW_` e `ciclo` o lê como `_INTENT_` (G04). Provar com executor fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | artefato final de n02/n03/n04 não bate | pipeline.dag.json; subloop.go:223-251 |
| G02 | CRÍTICO | homologação é o plano de reparo do motor | legoloop-homologacao/pipeline.dag.json |
| G03 | CRÍTICO | sem `inputs`; cadeia sem corrente de dados | pipeline.dag.json; subloop.go:127-158 |
| G04 | ALTO | `_INTERVIEW_` × `_INTENT_` no ciclo | legoloop-ciclo/pipeline.dag.json:69 |
| G05 | ALTO | timeouts abaixo da soma | pipeline.dag.json |
| G06 | ALTO | variáveis e ideia sem canal | pipeline.dag.json; SKILL.md |
| G07 | ALTO | evidência apagada | subloop.go:26 |
| G08 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G09 | MÉDIO | gates `file_exists` | pipeline.dag.json |
| G10 | MÉDIO | sem stop-gate no pai | pipeline.dag.json |
| G11 | MÉDIO | pasta incompleta | processos/legoloop-cadeia-fabricacao/ |
| G12 | MÉDIO | slash commands inexistentes | triagem.json |
| G13 | BAIXO | roteamento inútil, assinatura sem hash | pipeline.dag.json |

Contagem: CRÍTICO 3 • ALTO 5 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
