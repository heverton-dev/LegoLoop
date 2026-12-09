# Análise • processo `legoloop-ciclo`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:

- `processos/legoloop-ciclo/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`).
- Não existe `processos/legoloop-ciclo.processo.json`.
- `skills/legoloop-ciclo/SKILL.md` e `comandos/legoloop-legoloop-ciclo.md`.
- Os 3 filhos que o DAG referencia: `legoloop-concepcao` (4 nós), `legoloop-especificacao` (2 nós), `legoloop-planejamento` (2 nós).
- Motor: `internal/orchestrix/subloop.go`, `orchestrix.go`, `backends.go` (`runScript`, `expandArgs`), `unit_run.go`, `internal/runner/runner.go`, `isolated.go`, `retry.go`, `internal/gate/builtins.go`, `internal/studiodoc/ports.go`, `internal/upstream/upstream.go`, `internal/specgen/specgen.go:81`, `internal/interview/intent_render.go`, `internal/cli/fabricar_spec.go`, `fabricar_plano.go`, `fabricar_entrevista.go`, `ciclo_contrato_test.go`.

Comandos executados (só leitura):

- `bin/legoloop.exe validate processos/legoloop-ciclo/pipeline.dag.json` → `✓ legoloop-ciclo v1.0.0 — 3 nós válidos, sem ciclos` (camadas: concepcao, especificacao, planejamento). Os 3 filhos também validam (`✓ ... 2 nós válidos` para especificacao e planejamento; concepcao lista 4 camadas, uma por nó).
- `go test ./internal/cli -run Ciclo -count=1` → `ok`. O teste só confere ordem, nomes de artefato e `produces/consumes` de texto das SKILLs.
- `legoloop ciclo` → `comando desconhecido "ciclo"`, exit 2.
- `ls docs/plans/tickets.json` → `No such file or directory`.
- `ls docs/templates/TEMPLATE_PLAN.md` → existe.

Limite: não executei o processo de ponta a ponta (exigiria LLM e aprovação humana). Onde a evidência vem do código, o texto diz "por código". As dúvidas ficam na seção 4.

## 1. Como o processo funciona hoje (resumo)

Três nós `type: subprocesso`, em fila: `concepcao` → `especificacao` → `planejamento`. Todos têm `execution.mode: isolated`, `max_attempts: 3` e gate `file_exists` do artefato final (INTENT, SPEC, PLAN).

Cada nó chama `runSubloop` (`internal/orchestrix/subloop.go:17`): cria pasta temporária estéril, copia só `n.Inputs`, roda o sub-DAG, lê UM artefato e apaga a pasta (`defer os.RemoveAll`, linha 27).

Os filhos usam `script` (`legoloop fabricar entrevista|spec|plano`), um `unit_no` (`interview_gravada`) e `stop_gate` humano.

O pai declara `context_in/context_out`, mas o motor só usa `context_in` para injetar arquivos na cópia isolada do PRÓPRIO nó pai (`isolated.go:229 injectContextIn`). Ele não move esses arquivos para dentro do filho. Quase todos os defeitos abaixo vêm daí.

```mermaid
flowchart LR
  H[ideia do usuário] --> C[concepcao: entrevista, INTENT, stop_gate_01]
  C -->|INTENT| E[especificacao: gerar_spec, stop_gate_02]
  E -->|SPEC| P[planejamento: gerar_plano, stop_gate_03]
  P --> R[PLAN]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • A INTENT e a SPEC não chegam aos subprocessos seguintes

O gap encontrado: os nós `especificacao` e `planejamento` declaram `context_in`, mas nenhum nó do pai declara `inputs`. O sub-DAG roda numa pasta estéril vazia, sem a INTENT nem a SPEC.
Onde está: `processos/legoloop-ciclo/pipeline.dag.json` nós `especificacao` (linhas 111-113) e `planejamento` (linhas 162-164); `internal/orchestrix/subloop.go:127-159` (`collectSubloopInputs`).
Evidência real:

- `collectSubloopInputs` copia `n.Inputs`; se vazio, usa `DerivePorts(lp).Consumes` e descarta `Artifact:Any` e qualquer valor com `:` (`subloop.go:150-156`).
- `ports.go:matchConsumes` só acha entrada no catálogo `graph.DefaultCatalog()` por `ref`. `grep -rn "legoloop-concepcao\|legoloop-ciclo" internal/graph` devolve zero linhas e o nó raiz do filho tem `ref: "legoloop fabricar spec"`. Resultado por código: `Artifact:Any`, nada é copiado.
- O filho `gerar_spec` roda `legoloop fabricar spec --intent docs/intents/${DATA}_INTENT_${TEMA}.md` (`legoloop-especificacao/pipeline.dag.json:46-51`). `copySubloopInput` ignora arquivo ausente sem erro (`subloop.go:188-191`). O comando falha por INTENT inexistente.
  Como interfere no resultado final: o ciclo para na etapa 2. A INTENT aprovada nunca vira SPEC dentro do ciclo. A etapa 3 sofre o mesmo com a SPEC.
  Como eliminar, passo a passo:

1. Em `ciclo/pipeline.dag.json`, nó `especificacao`, acrescentar `"inputs": ["docs/intents/${DATA}_INTENT_${TEMA}.md"]`. No nó `planejamento`, `"inputs": ["docs/specs/${DATA}_SPEC_${TEMA}.md", "docs/plans/tickets.json"]` (ver G04). Confirme antes que `n.Inputs` expande `${DATA}`: `expandirNo` em `runner/artefatos_vars.go:51` trata `caminhosDoNo`; se `Inputs` não entrar nessa lista, inclua-o.
2. Em `subloop.go` `copySubloopInput`, trocar o `return nil` de arquivo ausente por erro explícito quando o caminho vem de `n.Inputs`.
3. Teste em `internal/orchestrix/subloop_artefato_test.go` com executor fake: afirmar que o arquivo de `inputs` existe na pasta estéril. Rode `go test ./internal/orchestrix -run Subloop`.
4. Verificar: `legoloop validate processos/legoloop-ciclo/pipeline.dag.json`.

### G02 • CRÍTICO • Stop-Gates humanos dentro dos subprocessos não têm quem pergunte

O gap encontrado: o sub-runner é criado sem `Prompter`. Os três Stop-Gates (`stop_gate_01/02/03`) usam `prompt('...')`.
Onde está: `internal/orchestrix/subloop.go:56-67` (`subRunnerOptions` não copia `Prompter`); `internal/gate/builtins.go:213-215`; `internal/runner/runner.go:598-607`.
Evidência real:

- `subRunnerOptions` lista `Workdir, Parallelism, DefaultTimeout, Executor, AllowScripts, AutoApprove, NonInteractive, Vars`. Não existe `Prompter`. A CLI põe `Prompter: prompter` só no runner de nível 1 (`internal/cli/commands.go:338`).
- Sem `--yes`: `interactivePrompt` devolve `gate: interactive exige prompter configurado`. O Stop-Gate sempre falha.
- Com `--yes`: `autoPrompter` aprova tudo. O "gate humano" vira aprovação automática sem leitura.
  Como interfere no resultado final: ou o ciclo nunca passa da primeira aprovação, ou passa sem nenhuma revisão humana. A regra do SKILL ("NUNCA execute a especificação sem a INTENT aprovada") vira letra morta.
  Como eliminar, passo a passo:

1. Em `subloop.go`, o struct `Orchestrix` guarda o `Prompter` recebido; `subRunnerOptions` o repassa (`Prompter: o.Prompter`).
2. Em `internal/cli/commands.go:325-340`, injetar o mesmo `prompter` no `Orchestrix`.
3. Teste: sub-DAG com `stop_gate` e `Prompter` fake que devolve `false`; esperar `gate_failed`.
4. Verificar com `go test ./internal/orchestrix ./internal/runner`.

### G03 • CRÍTICO • Nenhuma etapa grava `status: APPROVED` na INTENT; a SPEC recusa a partida

O gap encontrado: `fabricar spec` exige INTENT com `status: APPROVED` no cabeçalho. A concepção grava `DRAFT` ou `UNDER_REVIEW`. O Stop-Gate 01 só pergunta; não altera o arquivo.
Onde está: `internal/interview/intent_render.go:40-45` (`intentStatus`); `internal/specgen/specgen.go:81`; `internal/upstream/upstream.go:59-67`.
Evidência real:

- `intentStatus` devolve `"UNDER_REVIEW"` (confiança ≥ 95) ou `"DRAFT"`.
- `grep -rniE 'status: *(approved|%s|aprov)' internal --include=*.go` (sem testes) só acha `intent_render.go:70` (`status: %s` com `intentStatus`). Nenhum código escreve `APPROVED` em INTENT.
- `IntencaoAprovada` exige `StatusDoDocumento(b) == "APPROVED"` e `specgen.go:81` chama essa função.
- Efeito já visível: `grep '^status:' docs/intents/*.md` mostra INTENTs reais em `DRAFT` (`2026-11-14_INTENT_DESIGN_UI.md:3`, `..._SWARM.md:3`).
  Como interfere no resultado final: mesmo com G01 e G02 corrigidos, `gerar_spec` recebe `ErrIntencaoNaoAprovada` (exit 2). A trava upstream, desenhada para proteger, bloqueia o ciclo inteiro.
  Como eliminar, passo a passo:

1. Criar o comando `legoloop fabricar entrevista aprovar <sessao>` (ou nó `script` após o stop_gate) que reescreve `status: UNDER_REVIEW` para `status: APPROVED` no cabeçalho e grava quem e quando aprovou.
2. Em `concepcao/pipeline.dag.json`, o nó `stop_gate_01` passa a ser seguido do nó `aprovar_intent` (script) que produz `docs/intents/${DATA}_INTENT_${TEMA}.md` aprovada. Mesmo padrão para SPEC e PLAN.
3. Teste em `internal/upstream`: INTENT aprovada pelo novo comando passa em `VerificarSpec`.
4. Verificar: `go test ./internal/upstream ./internal/specgen`.

### G04 • CRÍTICO • O planejamento exige `docs/plans/tickets.json`, que nenhum nó produz

O gap encontrado: `gerar_plano` roda `legoloop fabricar plano --spec ... --tickets docs/plans/tickets.json`. O arquivo de tickets não vem de nenhum nó anterior.
Onde está: `processos/legoloop-planejamento/pipeline.dag.json:46-54` e `context_in` (linhas 73-76); `internal/cli/fabricar_plano.go:37-38`.
Evidência real: `ls docs/plans/tickets.json` → `No such file or directory`. O flag `--tickets` é obrigatório (`fabricar_plano.go:37`, `o.tickets == ""` devolve uso e exit 2). `grep tickets.json` nos DAGs do ciclo não mostra produtor. Além disso, `fabricar plano` chama `upstream.VerificarSpec` (`fabricar_plano.go:60`), que exige a INTENT referenciada na SPEC, também ausente na pasta estéril (G01).
Como interfere no resultado final: o PLAN, a ROUTE e o DAG não nascem. Quem decompõe a SPEC em tickets é um passo humano ou de LLM que o processo não modela.
Como eliminar, passo a passo:

1. Adicionar ao filho `legoloop-planejamento` um nó `decompor_tickets` (tipo `skill`, com gate `has_pattern` em JSON e `output.schema` de tickets) que lê a SPEC e grava `docs/plans/tickets.json`.
2. Ligar `gerar_plano` com `depends_on: [decompor_tickets]`.
3. Fazer o pai copiar a SPEC e a INTENT (G01).
4. Verificar: `legoloop validate processos/legoloop-planejamento/pipeline.dag.json` e um teste que lê o filho e confere que cada `context_in` tem produtor ou entrada do pai.

### G05 • ALTO • Só um artefato volta ao pai; ROUTE, DAG e a aprovação se perdem

O gap encontrado: `finalizeSubloop` lê UM arquivo (`subArtifact`) e apaga a pasta. O pai não declara `sub_artifact`.
Onde está: `subloop.go:225-231` e `243-267`; nó `planejamento` do ciclo (`context_out` lista só o PLAN).
Evidência real: `grep -c sub_artifact processos/legoloop-ciclo/pipeline.dag.json` → 0. O filho `planejamento` produz também `docs/routes/${DATA}_ROUTE_${TEMA}.json` e `docs/dags/${DATA}_DAG_${TEMA}.json` (`planejamento/pipeline.dag.json:77-81`). `defer os.RemoveAll(subWorkdir)` (`subloop.go:27`) apaga os dois. O artefato do pai é o PLAN não aprovado (`..._PLAN_...md`), não o `..._PLAN_APROVADO_...md` do último nó.
Como interfere no resultado final: o SKILL promete "PLAN, ROUTE e DAG formalizados", mas só o PLAN sai. Sem ROUTE e DAG não há como executar o plano. O gate `file_exists` aprova o PLAN sem prova de aprovação humana.
Como eliminar, passo a passo:

1. Estender o contrato do nó: `output.promote: ["docs/routes/...", "docs/dags/..."]` (ou usar `context_out` do pai como lista de promoção) e copiar todos no `finalizeSubloop`.
2. Trocar o gate do nó `planejamento` para `file_exists` do `..._PLAN_APROVADO_...` com `sub_artifact` apontando para ele.
3. Teste: executor fake grava 3 arquivos; esperar os 3 no pai. `go test ./internal/orchestrix`.

### G06 • ALTO • Timeouts do pai menores que a soma do filho

O gap encontrado: o pai dá 300 s a nós cujos filhos têm Stop-Gate de 3600 s.
Onde está: `ciclo/pipeline.dag.json` linhas 54 (`1800`), 101 (`300`), 152 (`300`).
Evidência real: soma dos `timeout_sec` dos filhos (lendo os DAGs): concepcao 3600+900+300+3600 = 8400 s (pai: 1800 s); especificacao 300+3600 = 3900 s (pai: 300 s); planejamento 300+3600 = 3900 s (pai: 300 s). O sub-runner herda o `ctx` do pai (`subloop.go:35`, `runner.Run(ctx, ...)`), então o prazo do pai corta o filho (`runner.go nodeContext`).
Como interfere no resultado final: a aprovação humana (minutos ou horas) estoura o prazo do pai. O nó termina como timeout e o ciclo aborta (`abort_and_pause`) no meio de uma revisão.
Como eliminar, passo a passo:

1. Ajustar `timeout_sec` e `limits.timeout_seconds` do pai para ≥ soma do filho + 20% (concepcao ≥ 10080, especificacao ≥ 4680, planejamento ≥ 4680).
2. Criar teste de contrato: para todo nó `subprocesso`, `timeout_pai ≥ soma(timeout_filho)`.
3. Verificar: `go test ./internal/cli -run Ciclo`.

### G07 • ALTO • `max_attempts` e `timeout_seconds` do DAG não são lidos; todo nó repete no máximo 2 vezes

O gap encontrado: `limits.max_attempts: 3` é falso.
Onde está: os 3 nós do ciclo; `internal/runner/retry.go:10` (`MaxNodeRetries = 2`).
Evidência real: `retry.go:10-18` usa a constante, não `n.Limits`. `ExecuteWithAndon` repete qualquer falha não permanente.
Como interfere no resultado final: o operador lê "3 tentativas" e vê 2. Um filho com Stop-Gate reabre a pergunta ao humano na 2ª tentativa sem aviso.
Como eliminar, passo a passo:

1. `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (padrão 2).
2. Marcar falha de Stop-Gate recusado como `permanent` (`runner/permanent.go`).
3. Teste: nó com `max_attempts: 1` falha 1 vez. `go test ./internal/runner -run Andon`.

### G08 • MÉDIO • Pontos de entrada da triagem não existem

O gap encontrado: a triagem promete `legoloop ciclo`, `--etapa <x>` e três slash commands por etapa.
Onde está: `processos/legoloop-ciclo/triagem.json` (linhas 195-198, 224-247).
Evidência real: `legoloop ciclo` → `comando desconhecido "ciclo"` (exit 2). `grep etapa internal/cli/exec.go` → vazio. `ls skills/legoloop-ciclo/comandos` → só `legoloop-legoloop-ciclo.md` (nome com prefixo duplicado). Não existem `/legoloop-ciclo-concepcao`, `-especificacao`, `-planejamento`. O comando real é `legoloop exec legoloop-ciclo` (`comandos/legoloop-legoloop-ciclo.md`). O texto do SKILL manda informar `--var DATA` e `--var TEMA`, mas o arquivo de comando não os cita.
Como interfere no resultado final: o operador (e o roteador de triagem) apontam para comandos que dão erro. Não há como retomar só uma etapa.
Como eliminar, passo a passo:

1. Remover `legoloop ciclo` e os slash commands da triagem, ou criar os comandos.
2. Atualizar `comandos/legoloop-legoloop-ciclo.md` para `legoloop exec legoloop-ciclo --var DATA=AAAA-MM-DD --var TEMA=<TEMA>`.
3. Teste: todo `slash_command` e `comandos_cli` da triagem existe (arquivo ou `cmdTable`).
4. Verificar: `legoloop triagem` do processo (ou o teste novo).

### G09 • MÉDIO • Banco de anticorpos de placeholder e memória vazia

O gap encontrado: 1 anticorpo genérico com assinatura sequencial inventada; `memoria_execucao.json` sem sessão.
Onde está: `processos/legoloop-ciclo/anticorpos.json:5`, `ANTICORPOS.md:22`, `memoria_execucao.json`.
Evidência real: a assinatura `sha256:4a5c6d7e8f90123456789abcdef0123456789abcdef0123456789abcdef01234` repete `0123456789abcdef`; não parece hash real. `"sessoes": {}`. O pacote citado é `internal/dag`, que o ciclo não altera. O anticorpo diz "validar encadeamento ... entre subprocessos" e nada o aplica: G01, G03, G04 e G05 são justamente quebras de handoff.
Como interfere no resultado final: a regra injetada nos prompts não previne os erros reais deste ciclo.
Como eliminar, passo a passo:

1. Recalcular a assinatura com o algoritmo de `internal/brain/antibodies.go:229-231` (`sha256` do texto do erro em minúsculas, sem espaços nas pontas). Prova de que a atual é falsa: `printf '%s' 'ciclo composto com quebra de contrato de handoff entre etapas' | sha256sum` → `685eec4c...047f`, e não `4a5c6d7e...1234`.
2. Registrar antídotos reais: "nunca depender de `context_in` para dados entre pai e filho" e "toda INTENT que entra em SPEC precisa de `status: APPROVED`".
3. Verificar: `legoloop validate` e o teste de anticorpos.

### G10 • MÉDIO • O teste de contrato só lê texto; não prova o encadeamento

O gap encontrado: `ciclo_contrato_test.go` compara strings de `produces/consumes` das SKILLs e nomes de artefato. Ele passa com todos os defeitos acima.
Onde está: `internal/cli/ciclo_contrato_test.go:95-200`.
Evidência real: `go test ./internal/cli -run Ciclo -count=1` → `ok`, com G01-G07 presentes. Nenhum teste chama `runSubloop` com os DAGs reais.
Como interfere no resultado final: o CI dá selo verde a um ciclo que não roda.
Como eliminar, passo a passo:

1. Teste novo com executor fake: roda o ciclo real, afirma entradas copiadas, 3 artefatos promovidos e `Prompter` fake chamado 3 vezes.
2. Falhar quando `context_in` de um nó `subprocesso` não aparece em `inputs`.
3. Verificar: `go test ./internal/cli ./internal/orchestrix`.

### G12 • CRÍTICO • Stop-Gate aprovado ainda falha: o artefato `*_APROVADA` nunca é gerado

O gap encontrado: os três `stop_gate` dos filhos declaram `output.artifact` (`..._INTENT_APROVADA_...`, `..._SPEC_APROVADA_...`, `..._PLAN_APROVADO_...`) e `execution.mode: isolated`. Nenhum código escreve esse arquivo.
Onde está: `legoloop-concepcao/pipeline.dag.json:236,242`; `legoloop-especificacao/pipeline.dag.json:128,135`; `legoloop-planejamento/pipeline.dag.json:135,141`; `internal/orchestrix/orchestrix.go:116-118`; `internal/runner/runner.go:postExecAndPromote` e `isolated.go:319-326`.
Evidência real: `Execute` de `stop_gate` devolve `runner.Result{Model: "stop_gate/human"}` e não grava nada. Com o gate `prompt(...)` aprovado, `postExecAndPromote` chama `promoteArtifact`, que falha com `artefato declarado %q não foi gerado no ambiente isolado`. O nó vira `StatusError` mesmo depois de o humano aprovar.
Como interfere no resultado final: mesmo com G01-G03 corrigidos, o ciclo termina em erro na primeira aprovação.
Como eliminar, passo a passo:

1. No `Execute` de `stop_gate` (`orchestrix.go:116`), gravar o recibo declarado em `output.artifact` com quem aprovou, quando e o hash do documento revisado, depois de o gate aprovar (hook `postGate`).
2. Alternativa: remover `output.artifact` dos `stop_gate` e usar só `gate`.
3. Teste: DAG de 1 `stop_gate` isolado com `Prompter` fake `true`; esperar `passed`. `go test ./internal/runner -run StopGate`.

### G11 • BAIXO • Roteamento de modelo declarado em nós que não usam modelo

O gap encontrado: os 3 nós `subprocesso` declaram `routing` sonnet/opus via 9router.
Onde está: `ciclo/pipeline.dag.json` linhas 46-53, 93-100, 144-151.
Evidência real: `runSubloop` não chama `o.routes(...)` (`subloop.go:17-43`); o roteamento só vale em nós `skill`. Os filhos usam `script`, `unit_no` e `stop_gate`.
Como interfere no resultado final: ruído e falsa expectativa de custo.
Como eliminar, passo a passo: 1. Trocar por `routing: {mode: manual, model: none}` nos 3 nós. 2. `legoloop validate`. 3. Mover a escolha de modelo para os nós `skill` do filho (G04).

## 3. Melhorias e sugestões

### M01 • Verificador de contrato pai→filho no `legoloop validate`

Qual é a melhoria/sugestão: para cada nó `subprocesso`, o validador confere `context_in ⊆ inputs`, artefato final do filho = `sub_artifact`, timeout pai ≥ soma filho e `Prompter` disponível se há `stop_gate`.
Onde deve ser implementada: `internal/dag/contratos.go` (novo) e `internal/cli/validate`.
Como vai interferir no resultado final: pega G01, G02, G05 e G06 antes da execução.
Plano passo a passo: 1. Carregar o filho por `studiodoc.Store`. 2. Aplicar as 4 regras. 3. Falhar com mensagem por nó. 4. Cobrir com teste de tabela.

### M02 • Estado aprovado como artefato de primeira classe

Qual é a melhoria/sugestão: cada Stop-Gate grava `APROVACAO_<tipo>.json` (quem, quando, hash do documento) e o próximo nó o exige.
Onde deve ser implementada: `internal/upstream` e os filhos do ciclo.
Como vai interferir no resultado final: prova auditável da aprovação e fim da aprovação por inércia.
Plano passo a passo: 1. Definir o schema do recibo. 2. Gravar o recibo no comando de aprovação (G03). 3. Gate `schema` no nó seguinte.

### M03 • Ciclo retomável por etapa

Qual é a melhoria/sugestão: `legoloop exec legoloop-ciclo --var ... --a-partir especificacao` pula etapas com artefato aprovado.
Onde deve ser implementada: `internal/cli/exec.go`, `internal/runner`.
Como vai interferir no resultado final: refazer só a etapa que falhou, sem repetir a entrevista de 1 h.
Plano passo a passo: 1. Flag `--a-partir`. 2. Validar recibo de aprovação da etapa anterior. 3. Teste de retomada.

### M04 • Relatório do ciclo

Qual é a melhoria/sugestão: artefato `docs/plans/${DATA}_CICLO_${TEMA}.json` com os caminhos de INTENT, SPEC, PLAN, ROUTE, DAG e recibos.
Onde deve ser implementada: novo nó `script` final do ciclo.
Como vai interferir no resultado final: um ponto único para o handoff ao `legoloop-forjar`.
Plano passo a passo: 1. Nó final lê os artefatos promovidos. 2. Grava o JSON. 3. Gate com schema.

## 4. Hipóteses a verificar

H1 • Com `execution.mode: isolated` o nó pai cria `git worktree` do repositório inteiro (`isolated.go:73`) e depois o sub-loop cria outra pasta estéril. Dois isolamentos por etapa custam tempo. Provar: medir a duração de uma etapa com executor fake.
H2 • Efeito de `--yes` sobre os Stop-Gates dentro do filho. Provar: rodar o ciclo com executor fake e `AutoApprove` (teste do G10).
H3 • Expansão de `${DATA}` em `n.Inputs` depois da correção do G01. Provar: teste unitário de `expandirNo` com `Inputs`.

## 5. Quadro-resumo


| ID  | Severidade | Título                                                     | Arquivo                                     |
| --- | ---------- | ----------------------------------------------------------- | ------------------------------------------- |
| G01 | CRÍTICO   | INTENT/SPEC não chegam aos filhos                          | `ciclo/pipeline.dag.json`, `subloop.go:127` |
| G02 | CRÍTICO   | Stop-Gates sem `Prompter` no sub-runner                     | `subloop.go:56`                             |
| G03 | CRÍTICO   | Ninguém grava `status: APPROVED`                           | `intent_render.go:40`, `specgen.go:81`      |
| G04 | CRÍTICO   | `tickets.json` sem produtor                                 | `planejamento/pipeline.dag.json:46`         |
| G05 | ALTO       | ROUTE/DAG perdidos; PLAN sem aprovação                    | `subloop.go:243`                            |
| G06 | ALTO       | Timeouts do pai < filho                                     | `ciclo/pipeline.dag.json:54,101,152`        |
| G07 | ALTO       | `max_attempts` não é lido                                 | `retry.go:10`                               |
| G08 | MÉDIO     | Comandos da triagem inexistentes                            | `triagem.json`                              |
| G09 | MÉDIO     | Anticorpo placeholder, memória vazia                       | `anticorpos.json:5`                         |
| G10 | MÉDIO     | Teste de contrato só textual                               | `ciclo_contrato_test.go`                    |
| G11 | BAIXO      | Roteamento em nó sem modelo                                | `ciclo/pipeline.dag.json:46`                |
| G12 | CRÍTICO   | Stop-Gate aprovado falha: artefato `*_APROVADA` não existe | `orchestrix.go:116`, `isolated.go:319`      |

Contagem: CRÍTICO 5 • ALTO 3 • MÉDIO 3 • BAIXO 1 • Melhorias 4 (M01-M04).
