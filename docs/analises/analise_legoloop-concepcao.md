# Análise • processo `legoloop-concepcao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-concepcao/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-concepcao/SKILL.md` e `comandos/legoloop-legoloop-concepcao.md`.
- Código: `internal/cli/fabricar_entrevista.go`, `internal/interview/engine.go` (`MaterializeIntent`), `intent_render.go`, `internal/orchestrix/orchestrix.go`, `unit_run.go`, `backends.go` (`runScript`), `subloop.go`, `internal/runner/runner.go`, `isolated.go`, `retry.go`, `internal/upstream/upstream.go`, `internal/brain/antibodies.go`, `internal/fabricar/sexteto.go`.
- Pai que o chama: `legoloop-ciclo` (ver `analise_legoloop-ciclo.md`).

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-concepcao/pipeline.dag.json` → válido, 4 camadas (`entrevista_socratica`, `interview_gravada`, `materializar_intent`, `stop_gate_01`).
- `cd /tmp && legoloop fabricar entrevista iniciar` → `Uso: legoloop fabricar entrevista iniciar "<ideia>" ...`, exit 2.
- `cd /tmp && legoloop fabricar entrevista intent` → mesma mensagem de uso.
- `git rev-parse --show-toplevel` numa pasta temporária nova → `fatal: not a git repository`.
- `legoloop concepcao` → `comando desconhecido "concepcao"`.
- `tasklist /FI "PID eq 27912"` → nenhuma tarefa.

Limite: não conduzi uma entrevista real (exige LLM e humano). A seqüência de turnos e a recusa a unit_no em pasta sem git são provadas por leitura de código e por comando isolado.

## 1. Como o processo funciona hoje (resumo)

Quatro nós em fila:
1. `entrevista_socratica` • `script` • `legoloop fabricar entrevista iniciar` • timeout 3600 s • gate `exit_code == 0` • artefato `..._INTERVIEW_...md`.
2. `interview_gravada` • `unit_no` (sem `command`) • gate `file_exists` do `..._ESPELHO_CANONICO_...md`.
3. `materializar_intent` • `script` • `legoloop fabricar entrevista intent` • gate `file_exists` da INTENT.
4. `stop_gate_01` • `stop_gate` • gate `prompt('Aprovar a INTENT ...?')` • artefato `..._INTENT_APROVADA_...md`.

Todos os nós usam `execution.mode: isolated` (`pipeline.dag.json:84,135,192,242`). Quem chama: `legoloop exec legoloop-concepcao` ou o nó `concepcao` do `legoloop-ciclo`.

A entrevista real do motor é por turno: cada chamada de `iniciar`, `responder`, `concluir`, `intent` faz um passo e grava a sessão `intv_*` no cofre (`fabricar_entrevista.go:78-99`).

```mermaid
flowchart LR
  A[entrevista_socratica] --> B[interview_gravada unit_no]
  B --> C[materializar_intent]
  C --> D[stop_gate_01]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Os dois nós `script` chamam o motor sem o argumento obrigatório
O gap encontrado: `iniciar` exige a ideia e `intent` exige o id da sessão. O DAG não passa nenhum.
Onde está: `processos/legoloop-concepcao/pipeline.dag.json:45-50` (`command: [legoloop, fabricar, entrevista, iniciar]`) e `:150-155` (`... intent`); `internal/cli/fabricar_entrevista.go:87,93`.
Evidência real:
- `fabricar_entrevista.go:87`: `case verb == "iniciar" && len(rest) == 1`; `:93`: `case verb == "intent" && len(rest) == 1`. Sem argumento cai em `usoEntrevista`.
- `cd /tmp && legoloop fabricar entrevista iniciar` → exit 2 com a linha de uso.
- `expandArgs` (`backends.go:284`) só troca `$VAR`; não há `$IDEIA` nem `$SESSAO` no comando.
Como interfere no resultado final: o nó 1 falha duas vezes (`MaxNodeRetries = 2`) e o processo para no começo. O nó 3 também falharia. Hoje nenhum caminho do DAG produz INTENT sem intervenção manual fora dele.
Como eliminar, passo a passo:
1. No nó 1, usar `command: [legoloop, fabricar, entrevista, iniciar, "${IDEIA}", "--json"]` (confirmar os flags em `newEntrevistaFlags`) e declarar a variável `IDEIA` na partida.
2. No nó 3, usar `[... intent, "${SESSAO}"]` com `SESSAO` lido do artefato do nó 1 (ver G02).
3. Teste em `internal/cli/fabricar_entrevista_test.go`: ler o DAG e executar cada `command` com `$IDEIA`/`$SESSAO` fictícios; esperar exit 0.
4. Verificar: `go test ./internal/cli -run Entrevista` e `legoloop validate`.

### G02 • CRÍTICO • Entrevista por turnos não cabe num nó `script` único e o id da sessão não passa entre nós
O gap encontrado: o nó 1 modela a entrevista inteira como UM comando com `exit_code == 0` e 3600 s. O motor faz só o primeiro turno por chamada. Não existe nó de `responder`/`concluir`, e nenhum artefato carrega o `intv_*`.
Onde está: `pipeline.dag.json:42-93` (nó 1); `fabricar_entrevista.go:78-99`; `internal/orchestrix/backends.go:261-263`.
Evidência real:
- Verbos: `iniciar`, `responder <sessao> "<texto>"`, `concluir <sessao>`, `intent <sessao>` (`fabricar_entrevista.go:21`).
- `runScript`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }`. O stdout do `iniciar` (JSON do 1º passo) vira o "INTERVIEW". O arquivo não tem a entrevista inteira.
- `internal/fabricar/sexteto.go:23` grava `_INTERVIEW_` por outro caminho (`legoloop fabricar`), que o SKILL proíbe usar aqui.
Como interfere no resultado final: mesmo corrigindo G01, o DAG não conduz a entrevista. A pergunta que o humano precisa responder não tem nó. O artefato "INTERVIEW" é só o primeiro turno.
Como eliminar, passo a passo:
1. Substituir o nó 1 por um nó `skill`/`unit_no` conduzido por agente (o SKILL já descreve a conversa) que chama `responder` até `confianca >= meta` e grava `INTERVIEW` completa (turnos) e `SESSAO.json` com o `intv_*`.
2. Gate do nó: `has_pattern('docs/intents/${DATA}_INTERVIEW_${TEMA}.md','confianca: *(9[5-9]|100)')` e `file_exists` de `SESSAO.json`.
3. O nó 3 declara `context_in: [SESSAO.json]` e usa `${SESSAO}`.
4. Verificar: teste com cliente LLM fake (`d.Fabricar.LLM`) rodando `iniciar`+`concluir`+`intent` e conferindo o arquivo.

### G03 • CRÍTICO • `unit_no` `interview_gravada` não roda como subprocesso (pasta sem git)
O gap encontrado: `runUnitTask` exige que o `workdir` seja a raiz de um repositório git. A pasta estéril do sub-loop é `os.MkdirTemp`.
Onde está: `internal/orchestrix/unit_run.go:71,424-436` (`requireRepoRoot`); `internal/orchestrix/subloop.go:22` (`MkdirTemp`).
Evidência real:
- `unit_run.go:425`: `gitRun(ctx, workdir, "rev-parse", "--show-toplevel")`; erro vira `workdir não é repositório git`.
- `git rev-parse --show-toplevel` numa pasta temporária nova → `fatal: not a git repository`.
- O nó não tem `command` nem `prompt`; o gate é só `file_exists`.
- Além disso o nó exige `--allow-unit-no` (`unit_run.go:83-85`; flag em `internal/cli/commands.go:221`).
Como interfere no resultado final: dentro do `legoloop-ciclo` o nó 2 sempre falha. Em execução direta o gate aprova qualquer arquivo com esse nome, sem prova de que o Espelho tem os 6 campos.
Como eliminar, passo a passo:
1. Trocar o nó por `script` determinístico (`legoloop fabricar entrevista espelho <sessao>`, comando novo) que lê o espelho da sessão (`sess.Mirror`) e grava o arquivo.
2. Gate: `has_pattern` para os 6 campos (`resultado_esperado`, `quem_se_beneficia`, `por_que_agora`, `criterio_de_sucesso`, `restricoes_inegociaveis`, `fora_de_escopo`) ou `output.schema`.
3. Se o nó continuar `unit_no`, tornar o sub-loop um repositório git (`git init` na pasta estéril) ou não usar subprocesso.
4. Verificar: `go test ./internal/orchestrix -run Unit` e `legoloop validate`.

### G04 • CRÍTICO • Nada aprova a INTENT; `stop_gate_01` falha depois do "sim" humano
O gap encontrado: o Stop-Gate 01 pergunta, mas não grava `APPROVED` e o artefato `..._INTENT_APROVADA_...` nunca nasce.
Onde está: `pipeline.dag.json:236-237,242`; `orchestrix.go:116-118`; `intent_render.go:40-45,70`; `upstream.go:59-67`.
Evidência real:
- `Execute` de `stop_gate` não escreve arquivo. Com `mode: isolated`, `postExecAndPromote` chama `promoteArtifact`, que falha com `artefato declarado "..." não foi gerado no ambiente isolado` (`isolated.go:323-325`).
- `intentStatus` só devolve `DRAFT` ou `UNDER_REVIEW`. `grep -rniE 'status: *(approved|%s)' internal --include=*.go` (sem testes) acha só `intent_render.go:70`.
- `IntencaoAprovada` exige `APPROVED` (`upstream.go:64`). Logo a INTENT nunca vira aprovada por este processo.
- INTENTs reais com cabeçalho `status: DRAFT`: `docs/intents/2026-11-14_INTENT_SWARM.md:3`, `..._DESIGN_UI.md:3`.
Como interfere no resultado final: o produto final do processo (INTENT aprovada) não existe. Toda a cadeia `SPEC → PLAN → DAG` fica bloqueada pela trava `upstream` (`specgen.go:81`).
Como eliminar, passo a passo:
1. Criar `legoloop fabricar entrevista aprovar <sessao> --por <nome>` que troca o `status` do cabeçalho para `APPROVED` e grava o recibo `..._INTENT_APROVADA_...md` (quem, quando, hash).
2. Inserir o nó `aprovar_intent` (script) depois do `stop_gate_01`, com `depends_on: [stop_gate_01]`, e mover o `output.artifact` para ele. O `stop_gate_01` fica sem artefato.
3. Gate do `aprovar_intent`: `has_pattern('docs/intents/${DATA}_INTENT_${TEMA}.md','^status: APPROVED')`.
4. Teste: INTENT aprovada passa em `upstream.VerificarSpec`. `go test ./internal/upstream`.

### G05 • ALTO • O nome da INTENT vem do tema da sessão e da data de hoje, não de `${DATA}`/`${TEMA}`
O gap encontrado: `intent` grava `YYYY-MM-DD_INTENT_<tema sanitizado da sessão>.md`. O gate do DAG espera `${DATA}_INTENT_${TEMA}`.
Onde está: `internal/interview/engine.go:128-129,147-150`; `internal/cli/fabricar_entrevista.go:200` (`MaterializeIntent(sess.ID, base, "")`, nome vazio).
Evidência real: `date := time.Now().Format("2006-01-02")` e `fileName = fmt.Sprintf("%s_INTENT_%s.md", date, sanitizeFileName(theme))`. Nenhuma leitura de `Vars`. Se `--var DATA` for outro dia, ou `TEMA` diferir do tema extraído da ideia, o arquivo tem outro nome.
Como interfere no resultado final: o gate `file_exists` falha e o nó repete. O arquivo certo fica solto em `docs/intents/` com nome diferente (lixo).
Como eliminar, passo a passo:
1. Adicionar flag `--nome <arquivo>` a `intent` (já existe o parâmetro `fileName` em `MaterializeIntent`).
2. No DAG: `command: [..., intent, "${SESSAO}", "--nome", "${DATA}_INTENT_${TEMA}.md"]`.
3. Teste: `intent --nome` grava o nome pedido. `go test ./internal/interview ./internal/cli`.

### G06 • ALTO • O nó 1 não é idempotente: cada nova tentativa abre outra sessão
O gap encontrado: `iniciar` cria uma sessão `intv_*` por chamada e o motor repete o nó uma vez.
Onde está: `fabricar_entrevista.go` (`runIniciar`); `internal/runner/retry.go:10-31`; `limits.max_attempts: 3` do nó.
Evidência real: o SKILL descreve "O motor cria a sessão `intv_*`" no `iniciar` (SKILL.md passo 1). `ExecuteWithAndon` repete qualquer erro não permanente até `MaxNodeRetries = 2`; `grep -rn "max_attempts" internal --include=*.go` (sem testes) não acha leitura do campo.
Como interfere no resultado final: sessões órfãs no cofre `~/.aidd/canonical/sessions` e o humano responde numa sessão que o nó seguinte não conhece.
Como eliminar, passo a passo:
1. Marcar falha do nó de entrevista como `permanent` (`runner/permanent.go`).
2. Ler `n.Limits.MaxAttempts` em `ExecuteWithAndon`.
3. Teste: nó com `max_attempts: 1` executa 1 vez. `go test ./internal/runner -run Andon`.

### G07 • ALTO • Como subprocesso, o Stop-Gate não tem `Prompter` (defeito do motor, relatório irmão)
O gap encontrado: `subRunnerOptions` não repassa `Prompter`.
Onde está: `internal/orchestrix/subloop.go:56-67`; `internal/gate/builtins.go:213-215`.
Evidência real: veja `analise_legoloop-ciclo.md` G02. Sem `--yes` o gate devolve `gate: interactive exige prompter configurado`; com `--yes` aprova sem humano.
Como interfere no resultado final: dentro do ciclo, a aprovação da INTENT não acontece ou é automática.
Como eliminar, passo a passo: 1. Repassar `Prompter` em `subRunnerOptions`. 2. Injetá-lo no `Orchestrix` em `internal/cli/commands.go`. 3. Teste com `Prompter` fake `false`. 4. `go test ./internal/orchestrix`.

### G08 • MÉDIO • Os arquivos ESPELHO e INTERVIEW do DAG são decorativos
O gap encontrado: nenhum código lê `..._ESPELHO_CANONICO_...md` nem o `..._INTERVIEW_...md` do DAG. A INTENT nasce da sessão no cofre.
Onde está: `pipeline.dag.json:96-143`; `internal/interview/engine.go:119-126`.
Evidência real: `grep -rn 'ESPELHO_CANONICO' internal --include=*.go` (sem testes) → zero linhas. `MaterializeIntent` usa `sess.Mirror` e exige `sess.Mirror != nil`.
Como interfere no resultado final: o gate `file_exists` do espelho não prova que o espelho foi usado. Dois registros podem divergir.
Como eliminar, passo a passo: 1. Gerar o arquivo ESPELHO a partir de `sess.Mirror` (G03 passo 1). 2. Fazer `intent` conferir que o arquivo ESPELHO existe e tem o mesmo hash. 3. Teste de divergência.

### G09 • MÉDIO • SKILL, triagem e comandos não batem com o DAG e com a CLI
O gap encontrado: a tabela de nós do SKILL lista 2 dos 4 nós; a triagem aponta comandos que não existem.
Onde está: `skills/legoloop-concepcao/SKILL.md` seção 6; `processos/legoloop-concepcao/triagem.json`.
Evidência real: a tabela cita `entrevista_socratica` e `materializar_intent` e omite `interview_gravada` e `stop_gate_01`. `legoloop concepcao` → `comando desconhecido`. `ls skills/legoloop-concepcao/comandos` → só `legoloop-legoloop-concepcao.md`; os 4 `slash_command` da triagem (`/legoloop-concepcao-entrevista-socratica`, ...) não têm arquivo. O SKILL ensina A2UI/MCP (`sessao_criar`, `sessao_aguardar`) e `responder`, que o DAG não usa.
Como interfere no resultado final: o roteador de triagem aponta para vazio; quem lê o SKILL espera um fluxo diferente do DAG.
Como eliminar, passo a passo: 1. Completar a tabela do SKILL a partir do DAG. 2. Remover da triagem comandos inexistentes ou criá-los. 3. Teste: cada `slash_command` tem arquivo em `comandos/`.

### G10 • MÉDIO • `memoria_execucao.json` guarda sessão morta como "executando"
O gap encontrado: `sess_1` com `pid: 27912`, `etapa_atual: executando`, `proximo_passo: verificar_operador`.
Onde está: `processos/legoloop-concepcao/memoria_execucao.json`.
Evidência real: `tasklist /FI "PID eq 27912"` → `nenhuma tarefa em execução`. `atualizado_em: 2026-12-02T17:50:25Z`.
Como interfere no resultado final: uma retomada lê estado falso; quem consulta acha que há execução ativa.
Como eliminar, passo a passo: 1. Limpar sessões cujo PID não existe ao abrir o processo (`internal/runner/memoria_runtime.go`). 2. Teste com PID inexistente. 3. Verificar com `legoloop` do status do processo.

### G11 • BAIXO • Banco de anticorpos grande, misturado e cortado
O gap encontrado: 25 regras, todas de `dominio` e 0 `globais`; muitas tratam de outros pacotes (`operacao`, `internal/plangen`, `internal/mcp`). Os antídotos do front matter do `ANTICORPOS.md` terminam em `...`.
Onde está: `processos/legoloop-concepcao/ANTICORPOS.md:1-60`, `anticorpos.json` (25 `assinatura`).
Evidência real: `total_anticorpos: 25`, `globais: 0`; `antidoto: "internal/interview/espelho_campos.go lê o realce antes ou depois dos dois-pontos e as linhas seguintes; testes espelh..."`. Regras como "codebase-memory-mcp não resolvia pelo nome no bash" não dizem respeito à concepção. Nenhum anticorpo cobre G01-G05 (falta de argumento, nome divergente, aprovação não gravada).
Como interfere no resultado final: o prompt dos nós recebe ruído; as regras certas ficam diluidas.
Como eliminar, passo a passo: 1. Mover as regras de operação para `globais`. 2. Registrar anticorpos novos para G01-G05. 3. Regenerar `ANTICORPOS.md` pelo comando de sincronização (`legoloop anticorpos sync`).

## 3. Melhorias e sugestões

### M01 • Nó `espelho` determinístico e `schema` do Espelho
Qual é a melhoria/sugestão: um `output.schema` com os 6 campos do Espelho.
Onde deve ser implementada: `schemas/espelho.v1.json` e o nó 2 do DAG.
Como vai interferir no resultado final: o gate passa a provar conteúdo, não só existência.
Plano passo a passo: 1. Escrever o schema. 2. `output.schema` no nó. 3. Teste com Espelho incompleto.

### M02 • Recibo de aprovação com hash
Qual é a melhoria/sugestão: `INTENT_APROVADA` leva `sha256` da INTENT aprovada. Mudar a INTENT depois invalida a aprovação.
Onde deve ser implementada: `internal/upstream`.
Como vai interferir no resultado final: impede editar a INTENT após o aceite.
Plano passo a passo: 1. Gravar hash no recibo. 2. `IntencaoAprovada` compara. 3. Teste de adulteração.

### M03 • Teste que executa o DAG com LLM fake
Qual é a melhoria/sugestão: rodar os 4 nós com `Prompter` e `LLM` fake.
Onde deve ser implementada: `internal/cli/concepcao_dag_test.go`.
Como vai interferir no resultado final: pega G01-G05 no CI.
Plano passo a passo: 1. Executor fake. 2. Rodar o DAG real. 3. Afirmar INTENT `APPROVED`.

## 4. Hipóteses a verificar

H1 • Se `iniciar` aceita ideia por `$IDEIA` no Windows com aspas e acentos. Provar: rodar com texto acentuado e ler o JSON.
H2 • Se o cofre de sessões (`~/.aidd/canonical`) é acessível pelo ambiente estéril (`sterileEnv` repassa `HOME`?). Provar: ler `sterileEnv` em `backends.go` e rodar `intent` dentro de um sub-loop de teste.
H3 • `has_pattern` com acentos em PT-BR. Provar: teste do gate.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Scripts sem argumento obrigatório | `pipeline.dag.json:45,150` |
| G02 | CRÍTICO | Entrevista por turnos não cabe no nó; sessão não passa | `pipeline.dag.json:42`, `backends.go:261` |
| G03 | CRÍTICO | `unit_no` sem git em sub-loop | `unit_run.go:424` |
| G04 | CRÍTICO | Nada grava `APPROVED`; stop_gate falha | `intent_render.go:40`, `isolated.go:323` |
| G05 | ALTO | Nome da INTENT diverge de `${DATA}`/`${TEMA}` | `engine.go:128` |
| G06 | ALTO | Retry abre sessões órfãs | `retry.go:10` |
| G07 | ALTO | Stop-Gate sem `Prompter` no sub-loop | `subloop.go:56` |
| G08 | MÉDIO | ESPELHO/INTERVIEW decorativos | `pipeline.dag.json:96` |
| G09 | MÉDIO | SKILL/triagem/comandos divergentes | `SKILL.md` seção 6, `triagem.json` |
| G10 | MÉDIO | Memória com sessão morta | `memoria_execucao.json` |
| G11 | BAIXO | Anticorpos misturados e cortados | `ANTICORPOS.md` |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 3 • BAIXO 1 • Melhorias 3 (M01-M03).
