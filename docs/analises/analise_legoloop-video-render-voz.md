# Análise • processo `legoloop-video-render-voz`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-render-voz/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-render-voz/SKILL.md` e `comandos/legoloop-legoloop-video-render-voz.md`.
- O pai `legoloop-video-render` (DAG, SKILL, anticorpos) e os irmãos, para checar contratos.
- Motor: `internal/orchestrix/orchestrix.go` (Execute), `backends.go:243` (`runScript`), `subloop.go` (`runSubloop`, `collectSubloopInputs`, `finalizeSubloop`), `internal/runner/runner.go` (`evalGate`, `prompter`), `internal/studiodoc/ports.go`.
- CLI e domínio: `internal/cli/video_alias.go`, `internal/cli/video_render_etapas.go`, `internal/video/render/prevoo.go` (`CarregarContratos`), `edge.go`, `whisper.go`, `schemas.go`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-render-voz/pipeline.dag.json` → `✓ legoloop-video-render-voz v1.0.0 — 2 nós válidos, sem ciclos` (camada 1 `n01_sintetizar_voz`, camada 2 `n02_stop_gate_voz`).
- `bin/legoloop.exe exec --help`: sem flag `--etapa`.
- `bin/legoloop.exe video-roteiro --help`: existe `executar` (a ajuda imprime o título antigo `diorama-roteiro`).
- `grep` em `internal/` e `cmd/` por `timeline_aprovada`, `timings.json`, `voz.mp3`.

Limites: não executei o processo (precisa de `edge-tts`, `faster-whisper` e de um projeto de vídeo com `script.json` e `cenas.json`). Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_sintetizar_voz` (`type: script`, `legoloop video-render executar --projeto .`, artefato `audio/voice.wav`, gate `file_exists('audio/voice.wav')`) e `n02_stop_gate_voz` (`type: stop_gate`, artefato `timings.json`, gate `file_exists('timings.json')`).

Declara 1 requisito (`edge-tts`, `obrigatorio: false`) e 1 entrada (`script.json`, produzido por `legoloop-video-roteiro-redacao`).

Quem chama: o pai `legoloop-video-render` (nó `sub01_voz`, tipo `subprocesso`), o pré-voo agregado (`internal/prevoo/agregador.go:76`) e o operador via `legoloop exec legoloop-video-render-voz`.

O subcomando que sintetiza voz de fato é `legoloop video-render voz` (`internal/cli/video_render_etapas.go:45`, `rodarVoz`): sintetiza, confere com o Whisper e grava `audio/voice.wav` e `data/timings.json`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó de síntese chama `video-render executar` (render ffmpeg), não `video-render voz`

O gap encontrado: `n01_sintetizar_voz` roda o fallback de render 16:9. Ele não sintetiza voz.

Onde está: `processos/legoloop-video-render-voz/pipeline.dag.json`, nó `n01_sintetizar_voz` (`command`, `ref`); `internal/cli/video_alias.go:48` (case `executar`).

Evidência real:
- `command: ["legoloop","video-render","executar","--projeto","."]` e `ref: "legoloop video-render executar"` no DAG.
- `usoVideoRender` (`video_alias.go:14-25`): `executar ... renderiza o master 16:9 em ffmpeg (fallback ...)`; `voz ... sintetiza a voz, confere com o Whisper e grava data/timings.json`.
- `internal/video/render/render_exec.go:31` (`preparar`): `executar` exige `audio/soundtrack.wav` e `timeline.json` prontos. Numa pasta sem eles o comando termina com erro antes de sintetizar.

Como interfere no resultado final: o nó falha (ou não produz `audio/voice.wav`). O gate `file_exists('audio/voice.wav')` só passa se alguém já tiver gerado o arquivo antes. A etapa 6 do vídeo (voz, WER, timings) não acontece pelo processo.

Como eliminar, passo a passo:
1. No nó n01: `"command": ["legoloop","video-render","voz","--projeto","${PROJETO}"]` e `"ref": "legoloop video-render voz"`.
2. Verificar: `legoloop validate processos/legoloop-video-render-voz/pipeline.dag.json`.
3. Acrescentar teste em `internal/cli/video_render_etapas_test.go`: o subcomando do `command` do nó `n01_sintetizar_voz` é `voz`.
4. Rodar `go test ./internal/cli -run VideoRender`.

### G02 • CRÍTICO • O pai não recebe o artefato deste filho e nenhum dado entra no sub-loop

O gap encontrado: o nó `sub01_voz` do pai espera `voz.mp3`; este filho entrega `audio/voice.wav`. O pai não declara `inputs` nem `sub_artifact`, e o sub-loop roda numa pasta estéril vazia.

Onde está: `processos/legoloop-video-render/pipeline.dag.json` nó `sub01_voz` (`output.artifact: voz.mp3`); `internal/orchestrix/subloop.go:127` (`collectSubloopInputs`), `:225` (`subArtifact`), `:243` (`finalizeSubloop`), `:26` (`defer os.RemoveAll`).

Evidência real:
- `grep -rn 'voz\.mp3' internal cmd --include=*.go` (sem testes): 0 linhas. Nenhum código produz `voz.mp3`.
- `subArtifact` devolve `output.artifact` do pai quando `sub_artifact` está vazio; `finalizeSubloop` lê esse caminho dentro da pasta do filho.
- `matchConsumes` (`internal/studiodoc/ports.go:86`) procura o `ref` em `graph.DefaultCatalog()`; `grep -n 'video-render' internal/graph/*.go`: 0 linhas; por código o resultado é `AnyArtifact` e `collectSubloopInputs` não copia nada.

Como interfere no resultado final: pelo pai, a voz nunca é gerada (pasta vazia) e, mesmo gerada, o artefato final não seria achado. `data/timings.json`, que as próximas etapas exigem, é apagado com a pasta estéril.

Como eliminar, passo a passo:
1. No pai, `sub01_voz`: `output.artifact`/`sub_artifact` = `audio/voice.wav`; `inputs` = `projeto.json`, `marca.json`, `script.json`, `cenas.json` (ver G05) e a pasta do estilo.
2. Reter também `data/timings.json` (opção `retain_artifacts` no motor, ver relatório `analise_legoloop-video-render.md`, G04/M01).
3. Verificar com executor fake (`internal/orchestrix/subloop_artefato_test.go`): `audio/voice.wav` e `data/timings.json` existem no diretório do pai após o nó.

### G03 • ALTO • O `stop_gate` não pede aprovação e testa `timings.json` na raiz, onde ele nunca é gravado

O gap encontrado: `n02_stop_gate_voz` tem gate `file_exists('timings.json')`. O CLI grava `data/timings.json`. Além disso, o gate não faz nenhuma pergunta ao operador.

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_voz`; `internal/cli/video_render_etapas.go:53` (comentário de `rodarVoz`: "grava audio/ e data/timings.json"); `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`, devolve `Model: "stop_gate/human"` sem executar); `internal/runner/runner.go:577` (`evalGate`).

Evidência real:
- `grep -rn 'timings\.json' internal cmd --include=*.go` (sem testes) acha só `data/timings.json` (`video_alias.go:20`, `video_render_etapas.go:53`, `motor/cortes.go:88`, `motor/executar.go:45`).
- `evalGate` avalia a expressão do gate. Com `file_exists`, o `Prompter` (`runner.go:598`) não é consultado.
- `--yes` (`exec --help`: "aprova automaticamente Stop-Gates interativos") não muda um gate `file_exists`.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente. Se alguém copiar `timings.json` para a raiz só para passar, o nó aprova sem ninguém ter ouvido o áudio.

Como eliminar, passo a passo:
1. Trocar o gate por um gate de pergunta ao operador (ouvir `audio/voice.wav`), e depois gravar `data/voz_APROVADA.json` (quem, quando, hash do WAV).
2. Corrigir o artefato para `data/timings.json`.
3. Teste do runner com `Prompter` fake: negar → `gate_failed`; aprovar → `passed`.
4. Verificar com `legoloop exec ... --non-interactive`: deve bloquear (`nonIntPrompter`, `runner.go:594`).

### G04 • ALTO • O gate de qualidade da voz (WER) não está no DAG

O gap encontrado: a SPEC exige WER por linha ≤ 15% e global ≤ 5% (`AC-E02.3`, `AC-E02.4`, `AC-E02.7`). O DAG só confere que o arquivo existe.

Onde está: `pipeline.dag.json` (gate de n01 e de n02); `internal/video/render/whisper.go:65` (`LimiteWERGlobal` é aplicado no código Go); `internal/video/render/schemas.go:132` (`wer_global` em `Timings`).

Evidência real: `LimiteWERGlobal = 0.05` em `schemas.go:17`. O campo `wer_global` fica gravado em `data/timings.json`. Nenhum gate do DAG lê esse campo.

Como interfere no resultado final: se o nó chamasse `video-render voz` (G01), o limite seria aplicado pelo Go. Como o nó chama outro comando, o limite fica inalcançável e o DAG não tem defesa em profundidade: um `timings.json` antigo ou editado passa.

Como eliminar, passo a passo:
1. Depois do G01, acrescentar gate `has_pattern('data/timings.json','"wer_global"')` ou melhor, `output.schema` com `wer_global` máximo 0.05 (o runner tem `evalSchema`, `runner.go:~617`).
2. Criar `schemas/timings.v1.json`.
3. Teste: `timings.json` com `wer_global: 0.2` reprova o nó.

### G05 • MÉDIO • Entradas declaradas incompletas e sem verificação

O gap encontrado: `entradas` lista só `script.json`. `CarregarContratos` exige também `projeto.json`, `marca.json`, `cenas.json` (e sprites e configuração), e valida a cobertura do roteiro pelo storyboard. O campo `entradas` não é consumido por `legoloop exec`.

Onde está: `pipeline.dag.json` (`entradas`); `internal/video/render/prevoo.go:81-98` (`CarregarContratos`, `lerJSON(projDir, "cenas.json"...)`).

Evidência real:
- `prevoo.go:86`: leitura estrita de `cenas.json`.
- `grep -rn 'Entradas:' internal cmd --include=*.go` (sem testes): nenhum chamador monta `prevoo.Config.Entradas` a partir do DAG (`internal/cli/video_alias.go` monta `Config` só com `Requisitos`). `grep -n 'prevoo' internal/cli/exec.go`: 0 linhas.
- O comando de origem `legoloop video-roteiro executar` existe (`bin/legoloop.exe video-roteiro --help` lista `executar`).

Como interfere no resultado final: um `script.json` sozinho não basta; a falha por `cenas.json` ausente aparece no meio da execução. A proveniência declarada (`produzido_por`) não é conferida.

Como eliminar, passo a passo:
1. Declarar em `entradas` também `projeto.json`, `marca.json`, `cenas.json` e `elenco.json`, com `produzido_por` e `comando` reais (`legoloop video-ativos executar`).
2. Ligar `entradas` ao pré-voo do `exec` (`internal/cli/exec.go` chama `prevoo.Executar` com `Entradas: d.Entradas`).
3. Teste: DAG com entrada ausente → `exec` recusa antes do n01.

### G06 • MÉDIO • Requisitos: `edge-tts` opcional e faltam `faster-whisper` e `ffmpeg`

O gap encontrado: o único requisito é `edge-tts` com `obrigatorio: false`. A voz precisa dele, e o gate de WER precisa de `faster-whisper` em Python; o corte de áudio e a medição precisam de `ffmpeg`.

Onde está: `pipeline.dag.json` (`requisitos`); `internal/video/render/edge.go:47` (`Executar(ctx, "edge-tts", ...)`); `internal/video/render/whisper.go:250` (`from faster_whisper import WhisperModel`).

Evidência real: leitura dos três arquivos acima; o DAG não cita `faster-whisper` nem `ffmpeg`.

Como interfere no resultado final: o pré-voo agregado passa sem as ferramentas (por código, `obrigatorio: false` não bloqueia); a falha aparece na etapa de voz.

Como eliminar, passo a passo:
1. `edge-tts` com `obrigatorio: true`.
2. Acrescentar `faster-whisper` (detecção por `python -c "import faster_whisper"`, se o tipo de detecção existir) e `ffmpeg`, com `instalacao` para windows, linux, macos.
3. Verificar: `legoloop video-animado prevoo` numa máquina sem a ferramenta deve recusar.

### G07 • MÉDIO • A SKILL manda rodar sem `--allow-scripts`

O gap encontrado: a SKILL e o comando `comandos/` mandam rodar `legoloop exec legoloop-video-render-voz`. O nó n01 é `script`, e o motor recusa script sem consentimento.

Onde está: `skills/legoloop-video-render-voz/SKILL.md` (seção Operação); `internal/orchestrix/backends.go:243-246`.

Evidência real: `runScript` começa com `if !o.AllowScripts { return ... "rode com --allow-scripts se confia neste processo" }`. O texto da SKILL não cita a flag.

Como interfere no resultado final: a instrução oficial falha na primeira chamada. O operador ou o agente tende a ligar `--allow-scripts` sem ler o que o script faz.

Como eliminar, passo a passo:
1. Corrigir SKILL e `comandos/` para `legoloop exec legoloop-video-render-voz --allow-scripts --workdir <pasta do projeto>`.
2. Documentar o que o nó executa (G01) na SKILL.
3. Teste: `exec` sem a flag termina com a mensagem acima.

### G08 • MÉDIO • Triagem, comandos e SKILL descrevem fluxo que não existe

O gap encontrado: a triagem tem `flag_cli: --etapa n01_...` e slashes `/legoloop-video-render-voz-n01_sintetizar_voz`. O `exec` não tem `--etapa`; `comandos/` tem só `legoloop-legoloop-video-render-voz.md` (nome com prefixo duplicado). A SKILL (12 linhas) não tem `consumes`, `produces`, `artifact`, `gate` no front-matter, ao contrário do pai.

Onde está: `processos/legoloop-video-render-voz/triagem.json`; `skills/legoloop-video-render-voz/`.

Evidência real: `bin/legoloop.exe exec --help` não lista `-etapa`; `ls skills/legoloop-video-render-voz/comandos` lista 1 arquivo; `pontos_entrada` cita `cli:legoloop legoloop-video-render-voz`, que não é um comando.

Como interfere no resultado final: o roteamento por triagem leva a comandos inexistentes. A SKILL não diz a outro agente o que entra e o que sai.

Como eliminar, passo a passo:
1. Remover `flag_cli` e `slash_command` falsos ou implementar `--etapa`.
2. Reescrever a SKILL com consumes/produces/artifact/gate reais e os guardrails de voz (provedor pago exige gate de créditos, `AC-E02.5`).
3. Teste: cada `slash_command` da triagem existe em `comandos/`.

### G09 • BAIXO • Rastreabilidade e configuração

O gap encontrado: sem `spec_ref` nos nós (o pai usa `AC-E02.1`, correto só para este filho), sem `upstream_signatures`, `routing: sonnet` em nós `script` e `stop_gate` que não chamam modelo, `anticorpos.json` com 0 regras, `memoria_execucao.json` com `sessoes: {}`.

Onde está: `pipeline.dag.json`, `anticorpos.json`, `memoria_execucao.json`.

Evidência real: leitura dos arquivos; `runScript` e `Execute` (`stop_gate`) não chamam `o.routes`.

Como interfere no resultado final: ruído e nenhum aprendizado acumulado; no pai o anticorpo "flow_generate saiu como vídeo" não chega a este filho.

Como eliminar, passo a passo:
1. Adicionar `spec_ref: AC-E02.1/E02.3/E02.7` aos nós.
2. Trocar `routing` por `{mode: manual, model: none}`.
3. Registrar o primeiro anticorpo real quando houver execução.

## 3. Melhorias e sugestões

### M01 • Pré-voo `video-render prevoo` como nó inicial
Qual é a melhoria: incluir nó `n00_prevoo` (`legoloop video-render prevoo --projeto ${PROJETO}`).
Onde deve ser implementada: `pipeline.dag.json` deste filho.
Como vai interferir: falha na partida por falta de `edge-tts`, `faster-whisper` ou contrato inválido, antes de gastar tempo.
Plano: 1) Acrescentar o nó (`script`, gate `exit_code == 0`). 2) Fazer `n01` depender dele. 3) `legoloop validate`.

### M02 • Preservar o relatório da voz
Qual é a melhoria: gravar `data/voz_relatorio.json` com provedor, voz, WER por linha e global, duração.
Onde deve ser implementada: `internal/cli/video_render_etapas.go` (`rodarVoz`) e gate do DAG.
Como vai interferir: dá prova de qualidade para o Stop-Gate humano e para o P4.
Plano: 1) Serializar `tm` (já existe em `rodarVoz`). 2) Declarar o arquivo como artefato. 3) Teste em `video_render_etapas_test.go`.

### M03 • Teste de contrato DAG ↔ CLI
Qual é a melhoria: teste que garante que `command`, `artifact` e gates dos 4 filhos batem com o que o CLI grava.
Onde deve ser implementada: `internal/cli/video_render_etapas_test.go`.
Como vai interferir: pega G01, G03 antes de qualquer execução.
Plano: 1) Ler os DAGs. 2) Lista central de artefatos por subcomando. 3) Afirmar igualdade.

## 4. Hipóteses a verificar

H1 • `legoloop exec legoloop-video-render-voz --allow-scripts` num projeto real falha em n01 por `timeline.json` ausente. Provar: rodar em cópia descartável do `diorama-demo`.
H2 • Por código o sub-loop do pai não copia nada. Provar: `studiodoc.DerivePorts` do filho em teste.
H3 • O Stop-Gate reprova por `timings.json` ausente. Provar: executar n02 com `video-render voz` real e conferir.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó de síntese chama `executar` (render), não `voz` | `pipeline.dag.json` n01 |
| G02 | CRÍTICO | Pai não recebe o artefato; nada entra no sub-loop | `legoloop-video-render/pipeline.dag.json`, `subloop.go` |
| G03 | ALTO | `stop_gate` sem aprovação; `timings.json` no lugar errado | `pipeline.dag.json` n02 |
| G04 | ALTO | Gate de WER ausente no DAG | `pipeline.dag.json` |
| G05 | MÉDIO | Entradas incompletas e não verificadas | `pipeline.dag.json` |
| G06 | MÉDIO | Requisitos opcionais e incompletos | `pipeline.dag.json` |
| G07 | MÉDIO | SKILL manda rodar sem `--allow-scripts` | `SKILL.md`, `backends.go:243` |
| G08 | MÉDIO | Triagem, comandos e SKILL descrevem fluxo inexistente | `triagem.json`, `SKILL.md` |
| G09 | BAIXO | Rastreio e configuração | `pipeline.dag.json`, `anticorpos.json` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
