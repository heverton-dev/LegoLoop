# Análise • processo `legoloop-video-ativos`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-ativos/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-ativos/SKILL.md` e os 2 arquivos de `comandos/`.
Lido também: os 3 filhos (`legoloop-video-ativos-elenco`, `-cenarios`, `-storyboard`), `internal/orchestrix/subloop.go`, `orchestrix.go`, `prompt.go`, `backends.go`, `internal/runner/retry.go`, `internal/studiodoc/ports.go`, `internal/cli/diorama_ativos.go`, `internal/video/ativos/processo.go`, `prevoo.go`, `elenco.go`, `cenarios.go`, `storyboard.go`.
Não existe `processos/legoloop-video-ativos.processo.json` (`ls` devolveu "No such file").
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-ativos/pipeline.dag.json`, `legoloop video-ativos --help`, `ls`, `grep`, `git status --short`.
Saída do validate: `✓ legoloop-video-ativos v1.0.0 — 3 nós válidos, sem ciclos` (camadas sub01_elenco, sub02_cenarios, sub03_storyboard).
`git status --short` nos arquivos do processo e da skill: vazio (nada pendente).
Não verificado por execução: o processo não rodou de ponta a ponta (exige Chrome 9222 com Flow, rembg e créditos). Onde a prova vem do código, o texto diz "por código".

## 1. Como o processo funciona hoje (resumo)

Composto com 3 nós `subprocesso` sequenciais: `sub01_elenco` → `sub02_cenarios` → `sub03_storyboard` (`pipeline.dag.json:30-182`).
Cada nó chama `runSubloop` (`internal/orchestrix/subloop.go:17-43`): cria pasta temporária estéril, copia só `inputs`, roda o filho, lê UM artefato e apaga a pasta (`subloop.go:22-26`).
Cada filho tem 2 nós: um `script` que roda `legoloop video-ativos executar --projeto .` e um `stop_gate` de aprovação humana.
Os três filhos rodam o MESMO comando `executar`, que percorre pré-voo, fichas, elenco, cenários e storyboard (`internal/video/ativos/processo.go:48-100`).
O pai declara `context_in/context_out`, mas o motor não os usa para mover dados entre pai e filho.
Quem chama: `legoloop exec legoloop-video-ativos` (comando `comandos/legoloop-video-ativos.md`) e o ciclo `legoloop-video-animado`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Artefatos que o pai espera não existem no filho
O gap encontrado: o pai lê `elenco.json`, `cenarios.json` e `cenas.json` na pasta do filho. O filho declara `sprites/elenco_aprovado.json`, `cenarios/cenarios_aprovados.json` e `storyboard_aprovado.json` como artefato final, e o motor grava `flow/elenco.json` e `flow/cenarios.json`.
Onde está: `pipeline.dag.json:55-58, 106-109, 158-161` (pai); `processos/legoloop-video-ativos-elenco/pipeline.dag.json:24-27, 42-45` (filho); `internal/video/ativos/elenco.go:216` e `cenarios.go:64` (motor).
Evidência real: `grep -c sub_artifact` no DAG do pai devolve 0, então `subArtifact(n)` (`subloop.go:225-230`) usa `output.artifact` do pai. `finalizeSubloop` (`subloop.go:243-247`) falha com `artefato final "elenco.json" não produzido pelo sub-loop`. O motor grava `flow/elenco.json` (`elenco.go:216`), nunca `sprites/elenco.json` nem `elenco.json` na raiz (esse só existe no caminho vetorial, `elenco.go:68`). `grep -rn 'sprites/elenco\|cenarios/cenarios\|elenco_aprovado' --include=*.go` devolve zero linhas: nenhum código produz os caminhos dos DAGs filhos.
Como interfere no resultado final: o composto nunca chega a entregar `cenas.json`; o filho `elenco` falha no gate do próprio filho e o pai marca falha.
Como eliminar, passo a passo:
1. Escolher um contrato único: o do motor (`flow/elenco.json`, `flow/cenarios.json`, `cenas.json`).
2. Em cada filho, trocar `output.artifact` e o `gate` do nó `script` para esses caminhos (`processos/legoloop-video-ativos-*/pipeline.dag.json`).
3. Em cada nó do pai, acrescentar `"sub_artifact": "<artefato final do filho>"` em `output`.
4. Verificar: `legoloop validate` nos 4 DAGs e um teste Go que compare `subArtifact` do pai com `DerivePorts(filho).Artifact`.

### G02 • CRÍTICO • As entradas do pai não chegam ao filho
O gap encontrado: `executar` exige `projeto.json`, `marca.json`, `script.json` e `plano.md`. O pai declara só `context_in: [script.json]` e nenhum `inputs`.
Onde está: `pipeline.dag.json:32-34, 81-83, 132-135`; `internal/video/ativos/prevoo.go:83-96`; `subloop.go:127-159`.
Evidência real: `CarregarContratosEntrada` lê `projeto.json`, `marca.json`, `script.json` e `plano.md` (`prevoo.go:85-95`). `collectSubloopInputs` copia só `n.Inputs` e, se vazio, os `Consumes` derivados (`subloop.go:141-157`). `DerivePorts` consulta `graph.DefaultCatalog()` (`ports.go:86-97`); `grep -n 'video-ativos' internal/graph/*.go` devolve zero linhas, então o resultado é `Artifact:Any`, que `collectSubloopInputs` descarta (`subloop.go:149`). Ainda, `copySubloopInput` ignora arquivo ausente sem erro (`subloop.go:188-190`). O motor não lê `entradas` do filho no subloop: `parseSubDAG` não repassa `entradas` nem `requisitos` (`subloop.go:70-83`).
Como interfere no resultado final: o filho roda em pasta vazia e o pré-voo devolve `ErrPreVooBloqueado` por falta de `projeto.json`. Nada é gerado.
Como eliminar, passo a passo:
1. Em cada nó do pai, acrescentar `"inputs": {"projeto":"projeto.json","marca":"marca.json","script":"script.json","plano":"plano.md"}` e, no sub02/sub03, também `flow/` e `sprites/`.
2. Fazer `copySubloopInput` devolver erro quando a entrada declarada em `inputs` não existe (`subloop.go:188-190`).
3. Verificar: teste com executor fake que confirme os 4 arquivos na pasta estéril do filho.

### G03 • CRÍTICO • Ativos gerados (PNG, SVG, JSON) somem ao fim de cada nó
O gap encontrado: o motor promove 1 arquivo ao pai e apaga a pasta do filho. As imagens de `flow/fichas/`, `sprites/*.json` e os SVG ficam só no diretório temporário.
Onde está: `subloop.go:26` (`defer os.RemoveAll(subWorkdir)`) e `subloop.go:243-260`.
Evidência real: `finalizeSubloop` grava apenas `n.Output.Artifact` no pai. `rollback_policy.preserve_artifacts: true` (`pipeline.dag.json:23`) não é lido pelo subloop. `cenas.json` referencia cenários e sprites por caminho relativo (`storyboard.go:30`, `elenco.go:216`).
Como interfere no resultado final: o `cenas.json` entregue aponta para arquivos que não existem no projeto. A renderização (Ciclo 3) falha ao abrir os sprites.
Como eliminar, passo a passo:
1. Fazer os nós `subprocesso` rodarem com a pasta do projeto do pai (opção `workspace: shared`) ou copiar de volta `flow/**` e `sprites/**` antes do `RemoveAll`.
2. Registrar a lista de pastas retornadas em `output.retain` do DAG.
3. Verificar: após execução fake, `flow/elenco.json` existe na pasta do pai.

### G04 • CRÍTICO • Os 3 Stop-Gates dos filhos não têm quem aprove
O gap encontrado: o nó `stop_gate` só avalia `file_exists('..._aprovado.json')`. Nenhum nó, comando ou código grava esse arquivo.
Onde está: `processos/legoloop-video-ativos-*/pipeline.dag.json` (nós `n02_stop_gate_*`).
Evidência real: `Execute` devolve `runner.Result{Model: "stop_gate/human"}` sem fazer nada (`orchestrix.go:116-118`); o comentário do parser diz que o `stop_gate` "atua como barreira humana através de seu gate" (`internal/dag/parse.go:200`). `grep -rn 'elenco_aprovado\|cenarios_aprovados\|storyboard_aprovado'` em `*.go|*.json|*.md` devolve zero linhas fora dos DAGs. Dentro do subloop a pasta é temporária e apagada, então o humano nem consegue criar o arquivo.
Como interfere no resultado final: o filho sempre reprova no gate (ou, rodado direto, trava esperando arquivo manual). O composto nunca conclui.
Como eliminar, passo a passo:
1. Usar o gate de aprovação interativo do runner (`Prompter`, `runner.go:97-99`) ou criar o comando `legoloop video-ativos aprovar --gate <id>` que grava o `*_aprovado.json` com quem e quando.
2. Trocar o gate do `stop_gate` por `file_exists(...) && has_pattern(..., "aprovado_por")`.
3. Mover as aprovações para o nível do pai (fora da pasta estéril).
4. Verificar: teste que roda o filho com executor fake e confirma o bloqueio sem aprovação e a passagem com ela.

### G05 • ALTO • O mesmo `executar` roda 3 vezes (custo e efeito colateral)
O gap encontrado: os três filhos usam o mesmo comando `legoloop video-ativos executar --projeto .`, que já faz Etapas 3, 4 e 5.
Onde está: `processos/legoloop-video-ativos-*/pipeline.dag.json` (nó `n01_*`, `command`); `processo.go:48-100`.
Evidência real: `Executar` roda pré-voo, `ExecutarGeracaoFichas4Faixas`, `ExecutarEtapa3Elenco` e, quando `politica_gates` não exige parada, `executarEtapas4E5` (`processo.go:59-74, 77-100`). Em modo `mecanico`, o filho `elenco` já gera cenários e storyboard. A idempotência por hash vive em `flow/` do projeto, que o filho estéril não vê (G02/G03).
Como interfere no resultado final: créditos do Google Flow são gastos até 3 vezes (e 6 com o retry, ver G07); no modo `humano` o resultado depende de `--aprovar`, que nunca é passado.
Como eliminar, passo a passo:
1. Dar a cada etapa um subcomando próprio (`video-ativos etapa3`, `etapa4`, `etapa5`) em `internal/cli/diorama_ativos.go`.
2. Trocar o `command` de cada filho para o subcomando correspondente.
3. Verificar: `go test ./internal/cli -run DioramaAtivos` e contagem de chamadas ao `ClienteFlowCDP` em teste fake.

### G06 • ALTO • Parada por gate humano sai com código 0
O gap encontrado: quando `executar` para em `AguardandoGate`, a CLI responde `ok: true` e exit 0.
Onde está: `internal/cli/diorama_ativos.go:77-84`; `processo.go:70-73, 87-89, 96-98`.
Evidência real: `return responderDiorama(d, emJSON, map[string]any{"ok": true, "resultado": res}, 0)` com `res.AguardandoGate` preenchido; o nó `script` do DAG só checa `file_exists`.
Como interfere no resultado final: o runner enxerga sucesso, mas o artefato da etapa seguinte não existe. O erro aparece tarde e sem causa clara.
Como eliminar, passo a passo:
1. Em `cmdDioramaAtivosExecutar`, devolver código 3 quando `res.AguardandoGate != ""`.
2. Tratar o código 3 no nó como "pausa humana" (estado `StatusPartial` do runner).
3. Verificar: teste de CLI com `politica_gates: humano` esperando código 3.

### G07 • ALTO • `limits.max_attempts` é ignorado; nós com custo repetem
O gap encontrado: o DAG declara `max_attempts: 3` e `timeout_seconds: 600`; o motor não lê nenhum dos dois.
Onde está: `pipeline.dag.json:49-52`; `internal/runner/retry.go:11,19`.
Evidência real: `grep -rn 'MaxAttempts\|max_attempts\|timeout_seconds' internal --include=*.go` (sem testes) devolve zero linhas. `MaxNodeRetries = 2` fixo (`retry.go:11`) e `ExecuteWithAndon` repete qualquer falha que não seja "permanente" (`retry.go:19-27`).
Como interfere no resultado final: o declarado (3) é falso; o real é 2 tentativas por nó e o filho repete o nó `script` que gasta créditos do Flow.
Como eliminar, passo a passo:
1. Em `retry.go`, ler `n.Limits.MaxAttempts` (padrão 2).
2. Marcar falha de `executar` como permanente após a primeira rodada que já consumiu o Flow.
3. Verificar: teste com executor fake que falha e conta as chamadas.

### G08 • MÉDIO • A SKILL descreve nós e comandos que o DAG não tem
O gap encontrado: a SKILL cita `n01_prevoo_ciclo2`, `n02_executar_etapas_3_4_5` e `n03_validar_storyboard`; o DAG tem `sub01_elenco`, `sub02_cenarios`, `sub03_storyboard`. A SKILL diz que produz `flow/elenco.json`, `flow/cenarios.json` e `sprites/*.json`.
Onde está: `skills/legoloop-video-ativos/SKILL.md:31-36, 62-64`.
Evidência real: `grep -rn 'prevoo\|validar-storyboard' processos/legoloop-video-ativos*/pipeline.dag.json` devolve zero linhas. Os comandos `video-ativos prevoo` e `validar-storyboard` existem na CLI (`diorama_ativos.go:33-38`) mas nenhum nó os chama.
Como interfere no resultado final: o pré-voo e a validação do storyboard (100% das linhas, ≥ 4 elementos móveis) não acontecem no fluxo canônico. O gate real é só existência de arquivo.
Como eliminar, passo a passo:
1. Acrescentar ao filho `storyboard` um nó `script` `legoloop video-ativos validar-storyboard --projeto .` antes do stop-gate.
2. Acrescentar ao primeiro filho um nó `prevoo`.
3. Reescrever a SKILL a partir do DAG real.
4. Verificar: `legoloop validate` e `grep` dos IDs da SKILL contra o DAG.

### G09 • MÉDIO • Gates só testam existência de arquivo
O gap encontrado: todos os gates do pai são `file_exists('<artefato>')`.
Onde está: `pipeline.dag.json:57, 77, 108, 128, 160, 180`.
Evidência real: o gate não valida schema, cobertura de linhas nem `alfa_valido`/`despill_verde`, que a SKILL (invariante 4) exige. O script grava stdout como artefato quando o arquivo não existe (`internal/orchestrix/backends.go:261-263`), então o gate pode passar com a saída da CLI no lugar do artefato. Os nós `script` dos filhos chamam `executar` sem `--json`, então `responderDiorama` imprime `%v` de um mapa Go (`internal/cli/diorama_roteiro.go`, função `responderDiorama`). Prova real: `bin/legoloop.exe video-ativos executar --projeto <pasta vazia>` imprimiu `map[erro:diorama-ativos: pre-voo bloqueado: projeto.json: ... ok:false]` (não é JSON). Para `sprites/elenco.json` e `cenarios/cenarios.json` o motor grava esse texto como artefato (`backends.go:261-263`) e o gate `file_exists` passa.
Como interfere no resultado final: um artefato que não é JSON, ou um `cenas.json` vazio, passa no gate; o erro só aparece no stop-gate (G04) ou no Ciclo 3.
Como eliminar, passo a passo:
1. Usar `output.schema` (`runner.go:608-628`) com esquemas para `elenco.json`, `cenarios.json` e `cenas.json`.
2. Remover a escrita de stdout como artefato para nós cujo artefato é produzido pelo próprio comando.
3. Verificar: teste com stdout JSON e artefato ausente devolve falha.

### G10 • MÉDIO • Banco de anticorpos fora do domínio e sem ponto de injeção
O gap encontrado: 3 dos 4 anticorpos são de A2UI/studio (`internal/a2ui`, `internal/studio`) e não do domínio de ativos. Nenhum nó do pai é `skill`, então nada é injetado.
Onde está: `ANTICORPOS.md:7-15`, `anticorpos.json:6-41`.
Evidência real: `InjectPreventiveContext` só é chamado em `prepareSkillPrompt` (`orchestrix.go:156`), usado por `runSkill`. Só o anticorpo `internal/video/ativos` (`anticorpos.json:33-40`, `resolverEntradaSprite`) é do domínio. `memoria_execucao.json` tem `sessoes: {}` (nenhuma execução registrada).
Como interfere no resultado final: o aprendizado vive em texto que nenhum nó lê; o erro `poses_6x inexistente` pode voltar.
Como eliminar, passo a passo:
1. Mover os 3 anticorpos de A2UI para o processo dono (`legoloop-studio` ou análogo).
2. Acrescentar um teste em `internal/video/ativos` para o antídoto do sprite (já descrito em `anticorpos.json`).
3. Verificar: `grep -c pacote` por processo.

### G11 • MÉDIO • Comandos e triagem apontam para arquivos que não existem
O gap encontrado: a triagem usa `/legoloop-video-ativos-sub01_elenco`, `-sub02_cenarios`, `-sub03_storyboard`. A pasta `comandos/` tem só `legoloop-legoloop-video-ativos.md` e `legoloop-video-ativos.md` (conteúdo idêntico, prefixo duplicado).
Onde está: `triagem.json:18, 27, 36`; `skills/legoloop-video-ativos/comandos/`.
Evidência real: `ls skills/legoloop-video-ativos/comandos` mostra 2 arquivos; os dois dizem `legoloop exec legoloop-video-ativos`.
Como interfere no resultado final: o roteamento por slash leva a comando inexistente; o operador não consegue rodar uma etapa só.
Como eliminar, passo a passo:
1. Gerar um comando por etapa ou remover os `slash_command` da triagem.
2. Apagar o duplicado `legoloop-legoloop-video-ativos.md`.
3. Verificar: teste que cruza cada `slash_command` da triagem com um arquivo em `comandos/`.

### G12 • BAIXO • Roteamento de modelo declarado em nós que não usam modelo
O gap encontrado: os 3 nós `subprocesso` trazem `routing` com `sonnet`, `haiku`, `via 9router`.
Onde está: `pipeline.dag.json:61-68, 112-119, 164-171`.
Evidência real: `runSubloop` não chama `o.routes(...)` (`subloop.go:17-43`); só `runSkill` chama (`orchestrix.go:73`).
Como interfere no resultado final: gera falsa expectativa de custo e dependência de 9router.
Como eliminar, passo a passo:
1. Trocar por `routing: {mode: manual, model: none}` nos 3 nós.
2. Verificar: `legoloop validate`.

### G13 • BAIXO • Ajuda da CLI mostra o nome do alias depreciado
O gap encontrado: `legoloop video-ativos --help` imprime `Uso: legoloop diorama-ativos ...`.
Onde está: `internal/cli/diorama_ativos.go:16`.
Evidência real: saída real do comando `bin/legoloop.exe video-ativos --help`: `Uso: legoloop diorama-ativos <subcomando> [opções]`. O alias `diorama-ativos` é depreciado (`cli.go:140, 171`).
Como interfere no resultado final: o operador copia o nome depreciado.
Como eliminar, passo a passo:
1. Trocar o texto de `usoDioramaAtivos` para `legoloop video-ativos`.
2. Verificar: `bin/legoloop.exe video-ativos --help`.

### G14 • BAIXO • Sem teste do DAG nem `graduacao.json`
O gap encontrado: nenhum teste lê estes DAGs e a pasta do processo não tem `graduacao.json`.
Onde está: `processos/legoloop-video-ativos/`.
Evidência real: `ls processos/legoloop-video-ativos/graduacao.json` → "No such file"; `grep -rln 'legoloop-video-ativos' internal --include=*_test.go` devolve só `internal/graduacao/registro_test.go`, `internal/prevoo/prevoo_test.go` e `internal/videorea/curator_test.go`, nenhum sobre este DAG. `tdd_enforced: true` (`pipeline.dag.json:26`) não tem teste de processo.
Como interfere no resultado final: os defeitos G01 a G04 passam em `validate` sem alerta.
Como eliminar, passo a passo:
1. Criar `internal/artefato/video_ativos_test.go` com os contratos pai→filho.
2. Rodar a graduação do processo.
3. Verificar: `go test ./internal/artefato -run VideoAtivos`.

## 3. Melhorias e sugestões

### M01 • Verificador de contrato pai→filho no `legoloop validate`
Qual é a melhoria/sugestão: validar para cada nó `subprocesso` que `sub_artifact` existe no filho, `inputs` cobrem `entradas` do filho e o tempo do pai cobre a soma do filho.
Onde deve ser implementada: `internal/dag` (novo arquivo de contratos) e `internal/cli` (validate).
Como vai interferir no resultado final: pega G01, G02 e G07 antes da execução; hoje `validate` devolve ✓ nos 8 DAGs.
Plano passo a passo: 1. Carregar o filho por `studiodoc.Store`. 2. Comparar `subArtifact` com `DerivePorts(filho).Artifact`. 3. Falhar com mensagem por nó. 4. Cobrir com `go test`.

### M02 • Teste de ponta a ponta com executor fake
Qual é a melhoria/sugestão: rodar o composto com Flow e rembg falsos.
Onde deve ser implementada: `internal/artefato/video_ativos_e2e_test.go`, reaproveitando `internal/video/ativos` (`DepsProcesso` já aceita `Recortador` e `Cenarios.Flow` injetados).
Como vai interferir no resultado final: prova o encadeamento sem gastar créditos.
Plano passo a passo: 1. Criar projeto fixture. 2. Injetar fakes. 3. Afirmar `cenas.json` e `flow/*.json` na pasta do pai.

### M03 • Um subcomando por etapa e aprovação como comando
Qual é a melhoria/sugestão: `video-ativos etapa3|etapa4|etapa5` e `video-ativos aprovar --gate`.
Onde deve ser implementada: `internal/cli/diorama_ativos.go` e `internal/video/ativos/processo.go`.
Como vai interferir no resultado final: remove a tripla execução e dá registro de quem aprovou.
Plano passo a passo: 1. Extrair as etapas de `Executar`. 2. Criar os subcomandos. 3. Gravar `*_aprovado.json` com autor e data ISO. 4. Atualizar os 3 filhos.

### M04 • Retenção de recibos e relatório consolidado
Qual é a melhoria/sugestão: gravar `out/<run_id>/ativos/` com fichas, sprites e `cenas.json`.
Onde deve ser implementada: `subloop.go` (retenção) e novo nó `script` final.
Como vai interferir no resultado final: o Ciclo 3 recebe um pacote completo e auditável.
Plano passo a passo: 1. Opção `retain` no nó. 2. Copiar antes do `RemoveAll`. 3. Gerar resumo em Markdown.

## 4. Hipóteses a verificar

H1 • O tempo de 600 s por nó (`pipeline.dag.json:71`) pode ser curto para a fila do Flow com backoff. Provar: executar `video-ativos executar` num projeto real e medir.
H2 • Fora do subloop, `legoloop exec legoloop-video-ativos-elenco` com pasta de projeto real pode passar (a pasta tem os arquivos). Provar: rodar o filho direto com `--allow-scripts`.
H3 • O catálogo `graph.DefaultCatalog()` pode ser carregado de outro arquivo em tempo de execução. Provar: executar `DerivePorts` num teste Go e imprimir `Consumes`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Artefatos do pai não existem no filho | pipeline.dag.json:55-161 |
| G02 | CRÍTICO | Entradas do pai não chegam ao filho | pipeline.dag.json:32; subloop.go:127 |
| G03 | CRÍTICO | Ativos gerados somem ao fim do nó | subloop.go:26,243 |
| G04 | CRÍTICO | Stop-Gates sem quem aprove | orchestrix.go:116 |
| G05 | ALTO | `executar` roda 3 vezes | processo.go:48 |
| G06 | ALTO | Pausa humana sai com código 0 | diorama_ativos.go:77 |
| G07 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G08 | MÉDIO | SKILL diverge do DAG | SKILL.md:31-36 |
| G09 | MÉDIO | Gates só existência | pipeline.dag.json:57 |
| G10 | MÉDIO | Anticorpos fora do domínio | anticorpos.json |
| G11 | MÉDIO | Comandos/triagem inexistentes | triagem.json:18 |
| G12 | BAIXO | Roteamento sem modelo | pipeline.dag.json:61 |
| G13 | BAIXO | Ajuda mostra alias depreciado | diorama_ativos.go:16 |
| G14 | BAIXO | Sem teste nem graduação | processos/legoloop-video-ativos/ |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 4 • BAIXO 3 • Melhorias 4.
