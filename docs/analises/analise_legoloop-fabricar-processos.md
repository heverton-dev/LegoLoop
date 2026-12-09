# Análise • processo `legoloop-fabricar-processos`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-fabricar-processos/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`; não existem `anticorpos.json`, `memoria_execucao.json`, `.processo.json`), `skills/legoloop-fabricar-processos/SKILL.md`, `comandos/legoloop-legoloop-fabricar-processos.md`.
Lido dos filhos: `legoloop-fabricar` (7 nós; ver `analise_legoloop-fabricar.md`), `legoloop-canonizar` (2 nós), `legoloop-auditoria-processos` (4 nós, `pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `skills/legoloop-auditoria-processos/SKILL.md`).
Lido do motor: `internal/orchestrix/subloop.go`, `backends.go` (runScript), `internal/runner/runner.go:112-135`, `internal/gate/builtins.go:212-222`, `internal/cli/espinha.go`, `internal/dag/provenance.go`.
Comandos executados (leitura): `bin/legoloop.exe validate processos/legoloop-fabricar-processos/pipeline.dag.json` (✓ 3 nós válidos), `bin/legoloop.exe espinha verificar --json` dentro de pasta temporária vazia, `ls`, `grep`, `sed`.
Limite: não executei o processo completo (LLM e gate humano). O que depende dele está em "Hipóteses".

## 1. Como o processo funciona hoje (resumo)

Três nós `subprocesso` em sequência. n01 `legoloop-fabricar` (7 nós) → artefato `processos/legoloop-fabricar/dag.json`. n02 `legoloop-canonizar` → `out/fechamento_result.json`. n03 `legoloop-auditoria-processos` (3 skills e 1 script `legoloop espinha verificar --json`) → `out/04_auditoria_processo_veredito.json`.
Cada nó roda em pasta estéril temporária (`subloop.go:17-43`), copia só `n.Inputs`, grava 1 artefato no pai e apaga a pasta (`subloop.go:26`). Está registrado em `espinha/registro.json` (linha 612).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O n04 do filho de auditoria roda `espinha verificar` numa pasta vazia e sai com código 2

O gap encontrado: `legoloop espinha verificar --json` usa `--raiz .` por padrão. No sub-loop, o diretório de trabalho é a pasta temporária estéril, que não tem `espinha/registro.json`.
Onde está: `processos/legoloop-auditoria-processos/pipeline.dag.json` nó `n04_gates_validacao` (`command`, gate `exit_code == 0`); `internal/cli/espinha.go:32`; `internal/orchestrix/backends.go` `runScript` (usa `workdir`).
Evidência real: dentro de pasta temporária vazia, `legoloop.exe espinha verificar --json` devolveu `[{"regra":"registro-invalido","alvo":"espinha/registro.json","motivo":"open espinha\\registro.json: The system cannot find the path specified."}]` e `exit=2`.
Como interfere no resultado final: o n03 de `fabricar-processos` falha em toda execução, mesmo com o processo perfeito. O veredito `out/04_auditoria_processo_veredito.json` nunca é entregue, e a cadeia não chega à homologação.
Como eliminar:
1. Em `legoloop-auditoria-processos/pipeline.dag.json` n04, trocar `command` por `["legoloop","espinha","verificar","--json","--raiz","$LEGOLOOP_ROOT"]` (a variável já existe em `sterileEnv`, ver relatório de `fabricar-apps` H1) ou passar a raiz real por `Vars`.
2. Declarar a variável no pai e exigir na partida.
3. Teste em `internal/orchestrix` com executor real do `espinha` em pasta estéril esperando exit 0 com raiz válida.
4. Verificação: `legoloop espinha verificar --raiz <repo> --json` → `[]`.

### G02 • CRÍTICO • O n01 de `legoloop-fabricar` e o n01 de `auditoria-processos` abortam por "arquivo fantasma" na pasta estéril (por código)

O gap encontrado: o filho `legoloop-fabricar` n01 declara `context_in: docs/templates/TEMPLATE_INTENT.md`, e `auditoria-processos` n01 declara `docs/templates/TEMPLATE_DAG.json`. O pai não declara `inputs`. A pasta estéril não tem esses arquivos, e `runner.Run` valida a proveniência na pasta estéril.
Onde está: `pipeline.dag.json` nós n01 e n03 (sem `inputs`); `processos/legoloop-fabricar/pipeline.dag.json` n01 `context_in`; `processos/legoloop-auditoria-processos/pipeline.dag.json:64-65`; `subloop.go:141-158`; `runner.go:129`; `provenance.go:21-34`.
Evidência real: `ls docs/templates/TEMPLATE_INTENT.md docs/templates/TEMPLATE_DAG.json` existem no repositório. `collectSubloopInputs` só copia `n.Inputs` e, sem eles, `Consumes` sem `:` (o catálogo devolve `Artifact:...` ou `Artifact:Any`, `ports.go:86-96`). Nenhum é copiado. `provenance.go:30` devolve `arquivo fantasma` para `context_in` ausente.
Como interfere: n01 e n03 abortam na partida do sub-loop, antes de qualquer skill. Mesmo defeito do relatório irmão `analise_legoloop-fabricar-pecas.md` (G01).
Como eliminar:
1. n01 do pai: `"inputs": {"intencao": "docs/intents/${DATA}_INTENT_${TEMA}.md", "template": "docs/templates/TEMPLATE_INTENT.md"}`.
2. n03 do pai: `"inputs": {"template": "docs/templates/TEMPLATE_DAG.json", "fechamento": "out/fechamento_result.json", "dag": "processos/<novo>/pipeline.dag.json"}`.
3. Teste com executor fake: cada `context_in` do filho existe na pasta estéril.
4. Verificação: `go test ./internal/orchestrix -run Subloop`.

### G03 • CRÍTICO • O artefato final do n01 aponta para o próprio processo-fábrica e o arquivo não existe

O gap encontrado: `output.artifact` do n01 é `processos/legoloop-fabricar/dag.json`. O filho `legoloop-fabricar` n07 usa o mesmo caminho como artefato, e esse arquivo não existe e não é gravado por nó nenhum (ver `analise_legoloop-fabricar.md` G01 e G02).
Onde está: `pipeline.dag.json` nó `n01_fabricar` (`context_out`, `output.artifact`, `gate`).
Evidência real: `ls processos/legoloop-fabricar/dag.json` → `No such file or directory`. `finalizeSubloop` (`subloop.go:243-267`) lê `subArtifact(n)` = o próprio `output.artifact` (não há `sub_artifact`). `grep -c sub_artifact processos/legoloop-fabricar-processos/pipeline.dag.json` → 0.
Como interfere: no melhor caso o artefato é o stdout do `validate`; no pior, o n01 falha. Se funcionasse, gravaria dentro da pasta do próprio `legoloop-fabricar` no repositório e o n02 canonizaria o processo errado. O processo novo (tema) não é citado em nenhum nó.
Como eliminar:
1. Corrigir o n07 do `legoloop-fabricar` (G01/G02 do relatório irmão).
2. Em `fabricar-processos` n01, `output.artifact: processos/legoloop-${TEMA}/pipeline.dag.json` e `sub_artifact` com o caminho dentro do filho.
3. Gate: `has_pattern(...,'"schema_version"')`.
4. Verificação: `bin/legoloop.exe validate processos/legoloop-<tema>/pipeline.dag.json`.

### G04 • ALTO • O stop-gate humano do filho `legoloop-fabricar` não tem prompter no sub-loop

O gap encontrado: `subRunnerOptions` copia `AutoApprove` e `NonInteractive` do pai, mas não `Prompter`. O n06 do filho avalia `prompt('Aprovar a gravação...')`.
Onde está: `internal/orchestrix/subloop.go:56-67`; `internal/runner/runner.go:598-606`; `internal/gate/builtins.go:212-214`.
Evidência real: `subloop.go:58-66` define `Workdir, Parallelism, DefaultTimeout, Executor, AllowScripts, AutoApprove, NonInteractive, Vars` e nada de `Prompter`. `builtins.go:213` → `if env.Prompter == nil { return ..., errors.New("gate: interactive exige prompter configurado") }`.
Como interfere: sem `--auto-approve`, a aprovação humana do filho falha com erro; com `--auto-approve`, passa sem humano (ver `analise_legoloop-fabricar.md` G12). Nenhum caminho garante um humano real. A regra "Stop-Gate humano" fica sem uso prático.
Como eliminar:
1. Em `subRunnerOptions`, repassar `Prompter` do runner pai (`opts.Prompter`).
2. Teste: sub-loop com nó `stop_gate` e prompter fake que nega, esperando falha do pai.
3. Verificação: `go test ./internal/orchestrix`.

### G05 • ALTO • O veredito "de auditoria" é o stdout de `espinha verificar`; é aprovado por `exit_code == 0`

O gap encontrado: o artefato final do filho `auditoria-processos` (`out/04_auditoria_processo_veredito.json`) é gravado pelo motor com o stdout do comando, quando o script não grava o arquivo. O gate é `exit_code == 0`. Nenhuma skill n02/n03 do filho entra no veredito.
Onde está: `processos/legoloop-auditoria-processos/pipeline.dag.json` n04 (`output.artifact`, `gate`); `backends.go:261-262`.
Evidência real: `backends.go:261-262` `if !artifactExists(...) { err = writeArtifact(root, n.Output.Artifact, out) }`. A saída `[]` (sem violações) também passa. A SKILL diz "veredito estruturado da auditoria".
Como interfere: a "auditoria assistida" que o n02/n03 produzem (`out/02_achados_nos.md`, `out/03_lote_aplicado.md`) não aparece no veredito. O veredito diz só que as regras da espinha passaram no repositório, não que o processo fabricado está bom.
Como eliminar:
1. Acrescentar nó `n05_veredito` skill/script que consolida `out/02_achados_nos.md`, `out/03_lote_aplicado.md` e a saída da espinha em `out/04_auditoria_processo_veredito.json` com schema `{processo, veredito, achados[], violacoes[]}`.
2. `output.schema` e gate `has_pattern(...,'"veredito": "APROVADO"')`.
3. Teste com achados críticos esperando REPROVADO.

### G06 • ALTO • O processo fabricado não chega à canonização nem à auditoria

O gap encontrado: `context_in` não move dados (n02: `processos/legoloop-fabricar/dag.json`; n03: `out/fechamento_result.json`). Não há `inputs`.
Onde está: nós n02 e n03; `subloop.go:141-158`.
Evidência real: `grep -n '"inputs"' processos/legoloop-fabricar-processos/pipeline.dag.json` não acha nada; `canonizar` n01 lê `docs/templates/TEMPLATE_PIECE_UNIT.json` (relatório `analise_legoloop-fabricar-pecas.md` G01) e aborta antes.
Como interfere: ainda que passem pelos G01..G03, n02 canoniza uma "peça" (template de peça) e n03 audita sem alvo.
Como eliminar: `inputs` por nó (como em G02); não reutilizar `legoloop-canonizar` de peça para processo sem parâmetro de alvo (`--alvo processo`).

### G07 • ALTO • `legoloop-canonizar` mede peça, não processo

O gap encontrado: `canonizar` usa o template `TEMPLATE_PIECE_UNIT.json` e o `legoloop-piece-upgrader`, que eleva peças (`skills/legoloop-piece-upgrader/SKILL.md`: "Eleva qualquer peça... Skill, Script, Hook, MCP, Gate ou Processo").
Onde está: `processos/legoloop-canonizar/pipeline.dag.json:57-59`; `pipeline.dag.json` n02.
Evidência real: cabeçalho do piece-upgrader inclui "Processo" como tipo, mas o template do DAG de canonizar é de peça; o `fechar` pede `consumes: Artifact:ProcessSlug` e `artifact: docs/books/<slug>/<slug>.pdf` (`skills/legoloop-fechar/SKILL.md`).
Como interfere: o `fechamento_result.json` descreve 9 etapas de fechamento, mas o gate do pai só olha existência. O resultado mistura sem prova qual alvo foi fechado (ver G08).
Como eliminar: parametrizar `canonizar` com `--alvo` e gravar `slug` em `fechamento_result.json`.

### G08 • ALTO • Gates `file_exists` e colisão de nomes em `out/`

O gap encontrado: os três gates do pai são `file_exists`. `out/fechamento_result.json` é usado também por `fabricar-pecas` e `fabricar-apps`.
Onde está: `pipeline.dag.json` (gates); `out/`.
Evidência real: leitura; `ls out/fechamento_result.json` existe de uma execução antiga (ver relatório de `fabricar-apps` G11). O gate do n03 é `file_exists('out/04_auditoria_processo_veredito.json')`.
Como interfere: um veredito JSON `{"veredito":"REPROVADO"}` passa; um arquivo antigo passa.
Como eliminar: `output.schema` + `has_pattern` do `slug`; namespace `out/${RUN_ID}/processos/`; limpeza do `out/` na partida.

### G09 • MÉDIO • Toda a evidência dos filhos é apagada

O gap encontrado: `defer os.RemoveAll(subWorkdir)`. `preserve_artifacts: true` é ignorado.
Onde está: `subloop.go:26`.
Evidência real: `grep -n RemoveAll internal/orchestrix/subloop.go` → linha 26.
Como interfere: caderno de auditoria `docs/sessions/${DATA}_CADERNO_AUDITORIA_${TEMA}.md`, `02_achados_nos.md` e `03_lote_aplicado.md` somem. Nenhuma prova do lote de correções aplicado fica no repositório.
Como eliminar: `retain_artifacts` no motor; o n03 declara a lista; teste.

### G10 • MÉDIO • Correções em lote (n03 do filho) rodam numa pasta temporária e não chegam ao processo real

O gap encontrado: `n03_refatoracao_lote` do filho aplica correções, mas o sub-loop é estéril; qualquer edição fica na pasta que o motor apaga.
Onde está: `processos/legoloop-auditoria-processos/pipeline.dag.json` n03; `subloop.go:26`.
Evidência real: o n03 tem `context_out: out/03_lote_aplicado.md` (só um relatório); o filho não declara `write_boundary` sobre o repositório real.
Como interfere: o relatório diz "lote aplicado", mas nada foi alterado no cofre.
Como eliminar: decidir o contrato (auditoria só lê; ou o nó devolve um patch `out/03_lote.patch` que o pai aplica após stop-gate).

### G11 • MÉDIO • Timeouts abaixo da soma dos filhos

O gap encontrado: cada nó do pai tem 900 s; n01 envolve 7 nós (inclui stop-gate de 86400 s).
Onde está: `pipeline.dag.json` `timeout_sec`; `processos/legoloop-fabricar/pipeline.dag.json` n06 `timeout_sec: 86400`.
Evidência real: leitura; o sub-runner herda `ctx` (`subloop.go:34`).
Como interfere: o pai cancela o filho em 900 s, mas o gate humano do filho pode levar horas.
Como eliminar: tirar o stop-gate do filho (levar para o pai) e ajustar timeouts; teste de contrato (M01).

### G12 • MÉDIO • `limits.max_attempts: 3` ignorado; repete 2 vezes

O gap encontrado: ver `analise_legoloop-fabricar-pecas.md` G04.
Onde está: `pipeline.dag.json` `limits`; `internal/runner/retry.go:11`.
Evidência real: `const MaxNodeRetries = 2`.
Como interfere: n03 do filho refaz 3 skills; um nó que escreve no cofre pode repetir.
Como eliminar: ler `Limits.MaxAttempts`.

### G13 • MÉDIO • Faltam `anticorpos.json`, `memoria_execucao.json` e manifesto; anticorpo genérico

O gap encontrado: só há `ANTICORPOS.md` com 1 regra genérica de `internal/dag`.
Onde está: `processos/legoloop-fabricar-processos/`.
Evidência real: `ls` → `ANTICORPOS.md pipeline.dag.json triagem.json`; não existe `processos/legoloop-fabricar-processos.processo.json`.
Como interfere: nenhum erro real do `legoloop-fabricar` (G01..G12 do relatório irmão) vira anticorpo.
Como eliminar: gerar `anticorpos.json` e herdar os 4 anticorpos de `legoloop-fabricar`.

### G14 • MÉDIO • Triagem aponta para comandos inexistentes

O gap encontrado: a triagem cita `/legoloop-fabricar-processos-fabricar`, `-canonizar`, `-auditar` e o CLI `legoloop fabricar-processos`.
Onde está: `triagem.json`; `skills/legoloop-fabricar-processos/comandos/`.
Evidência real: `ls skills/legoloop-fabricar-processos/comandos` → `legoloop-legoloop-fabricar-processos.md`.
Como interfere: roteamento para comando vazio.
Como eliminar: criar ou remover; renomear o arquivo.

### G15 • BAIXO • `upstream_signatures` sem hash e roteamento "9router" inútil

O gap encontrado: `intencao` e `template_dag` são strings; os 3 nós `subprocesso` declaram `routing` de LLM.
Onde está: `pipeline.dag.json`.
Evidência real: leitura; `runSubloop` não chama `o.routes`.
Como interfere: ruído.
Como eliminar: `{path, sha256}`; `routing: {mode: manual, model: none}`.

## 3. Melhorias e sugestões

### M01 • Verificador de contrato pai→filho no `validate`
Qual é a melhoria/sugestão: conferir `inputs` ⊇ `context_in` do filho, artefato, timeout e variáveis.
Onde deve ser implementada: `internal/dag/contratos.go` e `internal/cli/validate`.
Como vai interferir: pega G02, G03, G11 antes de rodar.
Plano: 1. carregar filho; 2. comparar; 3. teste; 4. `go test ./internal/dag`.

### M02 • Executar `espinha verificar` com `--raiz` real e sem filho estéril
Qual é a melhoria/sugestão: nó `script` no pai chamando `legoloop espinha verificar --raiz $LEGOLOOP_ROOT --json` em vez de sub-loop.
Onde deve ser implementada: `pipeline.dag.json` n03 (pai).
Como vai interferir: elimina G01 sem mudar o motor.
Plano: 1. nó script; 2. gate `has_pattern('[]')`; 3. teste.

### M03 • Teste de ponta a ponta com executor fake
Qual é a melhoria/sugestão: rodar n01→n03 com executor fake, sem LLM, cobrindo entradas, prompter e artefato.
Onde deve ser implementada: `internal/orchestrix/subloop_artefato_test.go`.
Como vai interferir: cumpre `tdd_enforced: true`.
Plano: 1. fake; 2. afirmar; 3. rodar.

### M04 • Relatório consolidado do processo fabricado
Qual é a melhoria/sugestão: `out/<run_id>/RELATORIO_PROCESSO.md` com nome, DAG, fechamento, achados e veredito.
Onde deve ser implementada: novo nó script no pai.
Como vai interferir: uma página de prova.
Plano: depende de G09.

## 4. Hipóteses a verificar

H1: n01 e n03 falham com `arquivo fantasma`. Provar com executor fake no helper de `subloop_artefato_test.go`.
H2: `legoloop` resolvido por `os.Executable` no sub-loop mantém `LEGOLOOP_ROOT`. Provar lendo `sterileEnv` e rodando o n04 em pasta estéril com a variável.
H3: o stop-gate do filho sem prompter erra "interactive exige prompter". Provar com teste de sub-loop e `stop_gate`.
H4: o `legoloop-fabricar` n07 grava stdout em `dag.json` (G03). Provar com executor fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `espinha verificar` em pasta vazia (exit 2) | auditoria-processos/pipeline.dag.json n04 |
| G02 | CRÍTICO | templates ausentes na pasta estéril | pipeline.dag.json n01/n03 |
| G03 | CRÍTICO | artefato final aponta para `legoloop-fabricar/dag.json` inexistente | pipeline.dag.json n01 |
| G04 | ALTO | sem prompter no sub-loop | subloop.go:56-67 |
| G05 | ALTO | veredito = stdout da espinha | auditoria-processos n04 |
| G06 | ALTO | processo fabricado não chega aos filhos | pipeline.dag.json |
| G07 | ALTO | canonizar mede peça | canonizar/pipeline.dag.json |
| G08 | ALTO | gates `file_exists` e colisão em `out/` | pipeline.dag.json |
| G09 | MÉDIO | evidência apagada | subloop.go:26 |
| G10 | MÉDIO | correções em pasta temporária | auditoria-processos n03 |
| G11 | MÉDIO | timeouts e stop-gate de 86400 s | pipeline.dag.json |
| G12 | MÉDIO | `max_attempts` ignorado | retry.go:11 |
| G13 | MÉDIO | faltam arquivos e anticorpos reais | pasta do processo |
| G14 | MÉDIO | triagem aponta para o vazio | triagem.json |
| G15 | BAIXO | assinaturas sem hash, roteamento inútil | pipeline.dag.json |

Contagem: CRÍTICO 3 • ALTO 5 • MÉDIO 6 • BAIXO 1 • Melhorias 4.
