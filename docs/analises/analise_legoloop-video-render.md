# Análise • processo `legoloop-video-render`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-render/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `processos/legoloop-video-render.processo.json`.
- `skills/legoloop-video-render/SKILL.md` e `comandos/` (2 arquivos).
- Os 4 subprocessos referenciados: `legoloop-video-render-voz`, `-timeline`, `-mix`, `-cortes` (DAG, triagem, anticorpos, memória, SKILL, comandos).
- Motor: `internal/orchestrix/orchestrix.go` (Execute), `backends.go` (`runScript`, `expandArgs`, `sterileEnv`), `subloop.go` (`runSubloop`, `collectSubloopInputs`, `subArtifact`, `finalizeSubloop`), `internal/runner/runner.go` (`unsupportedNode`, `evalGate`, `prompter`), `internal/studiodoc/ports.go` (`deriveConsumes`, `matchConsumes`).
- CLI: `internal/cli/video_alias.go` (roteador `video-render`) e `internal/cli/video_render_etapas.go`; `internal/video/render/render_exec.go`, `internal/video/render/timeline.go` (artefatos gravados), `internal/video/motor/cortes.go`.

Comandos reais executados (leitura, todos com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/<p>/pipeline.dag.json` nos 5 DAGs: todos `✓ ... nós válidos, sem ciclos` (pai: 4 nós, camadas sub01→sub04; filhos: 2 nós cada).
- `bin/legoloop.exe exec --help`: não existe flag `--etapa`.
- `grep` por `voz.mp3`, `mix.mp3`, `manifesto.json`, `timeline_aprovada`, `legenda.srt` em `internal/` e `cmd/`.
- `git status --short` e `git log` do processo: sem modificação pendente; último commit `d8994f3 chore: sincronizar 225 arquivos`.

Limites: não executei o processo (exige edge-tts, faster-whisper, ffmpeg, Python/Playwright e projeto de vídeo real). Onde a prova vem do código do motor, o texto diz "por código". Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

O DAG tem 4 nós, todos `type: subprocesso`, em sequência: `sub01_voz` → `sub02_timeline` → `sub03_mix` → `sub04_cortes`. Cada nó referencia um filho (`ref`) e declara `context_in`, `context_out`, `output.artifact` e gate `file_exists(...)`.

O motor executa cada nó com `runSubloop` (`internal/orchestrix/subloop.go:17`): cria pasta temporária (`os.MkdirTemp`, linha 22), copia só as entradas, roda o filho nela, lê UM artefato (`subArtifact`), grava no pai e apaga a pasta (`defer os.RemoveAll`, linha 26).

Cada filho tem 2 nós: um `script` que roda `legoloop video-render executar --projeto .` e um `stop_gate` com gate `file_exists`.

A SKILL (`SKILL.md`) descreve OUTRO fluxo: `n01_prevoo`, `n02_voz`, `n03_timeline`, `n04_mix`, `n05_motor`, com saída `render.mp4` 1080x1920. Esse fluxo não existe no DAG.

Quem chama: `legoloop exec legoloop-video-render` (comando de `skills/legoloop-video-render/comandos/`). O pré-voo agregado `legoloop video-animado prevoo` lê só os 4 filhos (`internal/prevoo/agregador.go:76`), não o pai.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Artefatos do pai não batem com o que o filho e o CLI produzem

O gap encontrado: o pai espera `voz.mp3`, `timeline.json`, `mix.mp3` e `renders/shorts/corte_01.mp4`. Os filhos declaram `audio/voice.wav`, `timeline.json`, `renders/v1.mp4` e `renders/shorts/corte_01.mp4`. O CLI real grava `audio/voice.wav`, `data/timings.json`, `timeline.json`, `audio/soundtrack.wav`. Nenhum nó produz `voz.mp3` nem `mix.mp3`.

Onde está: `processos/legoloop-video-render/pipeline.dag.json`, nós `sub01_voz` (`output.artifact: voz.mp3`) e `sub03_mix` (`mix.mp3`); filhos `-voz` n01 (`audio/voice.wav`) e `-mix` n01 (`renders/v1.mp4`).

Evidência real:
- `grep -rn 'voz\.mp3'` e `grep -rn 'mix\.mp3'` em `internal/` e `cmd/` (sem testes): 0 linhas.
- `internal/video/render/render_exec.go:31`: o render lê `audio/soundtrack.wav`, não `mix.mp3`.
- Nenhum nó do pai declara `output.sub_artifact`. Por código, `subArtifact` (`subloop.go:225`) devolve então `output.artifact` do pai, e `finalizeSubloop` (`subloop.go:243`) procura `voz.mp3` dentro da pasta do filho. O filho só produziria `audio/voice.wav`. Erro esperado: `artefato final "voz.mp3" não produzido pelo sub-loop`.

Como interfere no resultado final: o primeiro nó do pai falha por contrato, mesmo que o filho funcione. Nada além de `sub01_voz` roda. O pai nunca entrega vídeo.

Como eliminar, passo a passo:
1. Em `pipeline.dag.json` do pai, ajustar `output.artifact` e `context_out` para os nomes reais: `audio/voice.wav` (sub01), `timeline.json` (sub02), `audio/soundtrack.wav` (sub03).
2. Em cada nó, acrescentar `output.sub_artifact` igual ao `output.artifact` do último nó do filho. Verificar: `legoloop validate processos/legoloop-video-render/pipeline.dag.json`.
3. Criar teste em `internal/cli` (ou `internal/artefato`) que, para cada nó `subprocesso`, compare o `sub_artifact` do pai com o artefato do último nó do filho (`studiodoc.DerivePorts`). Rodar `go test ./internal/artefato`.

### G02 • CRÍTICO • Os 4 filhos chamam o mesmo comando (`video-render executar`, o fallback 16:9) em vez da etapa que o nome promete

O gap encontrado: `-voz`, `-timeline`, `-mix` e `-cortes` têm o nó 1 com `command: [legoloop, video-render, executar, --projeto, .]`. `executar` é o master 16:9 em ffmpeg sobre imagens estáticas. Os subcomandos corretos (`voz`, `timeline`, `mix`, `cortes`, `motor`) existem e não são chamados.

Onde está: nós `n01_sintetizar_voz`, `n01_compor_timeline`, `n01_render_video_mix`, `n01_cortes_verticais` dos 4 filhos; `internal/cli/video_alias.go:48` (case `executar`) e linhas 14-25 (texto de uso: "executar ... fallback; o caminho canônico é o motor").

Evidência real:
- `video_alias.go` (`usoVideoRender`): `executar --projeto DIR  renderiza o master 16:9 em ffmpeg (fallback; o caminho canonico e o motor)`.
- `render_exec.go:31`: `preparar` exige `audio/soundtrack.wav` e `timeline.json` já prontos (`lerTimelineSalva`). Em `sub01_voz` nada disso existe: o comando falha antes de sintetizar voz.
- O CLI tem `cmdVideoRenderVoz` (`video_render_etapas.go:45`), `cmdVideoRenderMix` (`:69`), `cmdVideoRenderCortes` (`:157`) e `cmdVideoRenderTimeline` (`video_alias.go`).

Como interfere no resultado final: a etapa de voz não sintetiza voz; a etapa de timeline não compõe timeline; a etapa de mix não mixa; a etapa de cortes não corta. O `ANTICORPOS.md` pede 9:16 e o fallback gera 16:9, repetindo o erro já registrado.

Como eliminar, passo a passo:
1. `-voz` n01: trocar `command` por `[legoloop, video-render, voz, --projeto, ${PROJETO}]`.
2. `-timeline` n01: `video-render timeline`; `-mix` n01: `video-render mix`; `-cortes` n01: `video-render cortes`.
3. Mover `ref` de cada nó para o nome real do subcomando.
4. Teste em `internal/cli/video_render_etapas_test.go`: percorrer os 4 DAGs e afirmar que o subcomando do `command` é distinto e existe em `usoVideoRender`.
5. Verificar: `legoloop validate` nos 4 filhos e `go test ./internal/cli -run VideoRender`.

### G03 • CRÍTICO • Nenhuma entrada chega ao sub-loop e `--projeto .` aponta para uma pasta vazia

O gap encontrado: os 4 nós do pai têm `context_in` e nenhum tem `inputs`. O sub-loop roda numa pasta temporária vazia e o comando usa `--projeto .`.

Onde está: pai, nós `sub01..sub04` (sem `inputs`); `internal/orchestrix/subloop.go:127` (`collectSubloopInputs`); `internal/studiodoc/ports.go:86` (`matchConsumes`).

Evidência real:
- `collectSubloopInputs` copia só `n.Inputs` (linha 141) e, se vazio, os `Consumes` do filho. `context_in` não é lido ali.
- `matchConsumes` busca o `ref` no catálogo `graph.DefaultCatalog()`; `grep -n 'video-render' internal/graph/*.go` devolve 0 linhas. Por código, o resultado é `AnyArtifact`, descartado em `collectSubloopInputs` (linhas 148-150): nada é copiado.
- O projeto real tem muitos arquivos de entrada: `projeto.json`, `marca.json`, `script.json`, `cenas.json`, `elenco.json`, `inventario/video/estilos/<estilo>/` (SKILL, seção 1). Nenhum é copiado.

Como interfere no resultado final: cada comando roda em pasta vazia e falha em `render.CarregarContratos`, ou grava lixo fora do projeto real. Mesmo que G01 e G02 fossem corrigidos, o filho não encontra o projeto.

Como eliminar, passo a passo:
1. Declarar `inputs` em cada nó do pai com os arquivos que o filho lê (voz: `projeto.json`, `marca.json`, `script.json`; timeline: `cenas.json`, `elenco.json`, `data/timings.json`, `audio/voice.wav`; mix: `timeline.json`, `audio/voice.wav`; cortes: `timeline.json`, `data/timings.json`, `audio/soundtrack.wav`).
2. Para subpastas (estilo, ativos), avaliar rodar o filho com `--projeto ${PROJETO}` no diretório real em vez do sub-loop estéril (ver M01).
3. Teste com executor fake (helper em `internal/orchestrix/subloop_artefato_test.go`): cada `context_in` do pai existe na pasta do filho.

### G04 • CRÍTICO • O render real (MP4, WAV, timeline) é apagado ao fim de cada subprocesso

O gap encontrado: o motor grava no pai só UM arquivo por nó (`subArtifact`). Todo o resto (`audio/voice.wav`, `data/timings.json`, `renders/*.mp4`, `renders/shorts/*`) fica na pasta temporária e é apagado.

Onde está: `internal/orchestrix/subloop.go:26` (`defer os.RemoveAll(subWorkdir)`) e `:243-267` (`finalizeSubloop`); `pipeline.dag.json` do pai (`rollback_policy.preserve_artifacts: true`).

Evidência real: `finalizeSubloop` faz `readSubArtifact` de um caminho e `writeArtifact` no pai de um único arquivo. A política `preserve_artifacts: true` do DAG não é lida pelo subloop (`grep -c 'preserve_artifacts\|PreserveArtifacts' internal/orchestrix/subloop.go` devolve 0; o único uso do campo em `internal/` é `internal/plangen/route.go:125` e `:176`, que apenas o grava ao gerar rota).

Como interfere no resultado final: os cortes `renders/shorts/*.mp4` de `sub04_cortes` somem; só `corte_01.mp4` sobrevive. Os demais shorts, o `manifesto.json` e o `timings.json` do filho se perdem, e a distribuição (P4) não os encontra. Ninguém prova depois o que foi gerado.

Como eliminar, passo a passo:
1. No motor, criar opção de nó `retain_artifacts` (lista de globs) que copia, antes do `RemoveAll`, os arquivos para o diretório do pai (`internal/orchestrix/subloop.go`).
2. No pai, `sub01` retém `audio/*`, `data/timings.json`; `sub02` retém `timeline.json`, `renders/legenda.srt`; `sub03` retém `audio/soundtrack.wav`; `sub04` retém `renders/shorts/*`.
3. Teste: após execução fake, os arquivos retidos existem no diretório do pai.

### G05 • ALTO • Os `stop_gate` não pedem aprovação humana e testam arquivos que ninguém produz

O gap encontrado: o pai não tem `stop_gate`; os filhos têm, mas o gate é `file_exists(...)` de artefatos que nenhum nó grava.

Onde está: filhos `-voz` n02 (`timings.json`), `-timeline` n02 (`timeline_aprovada.json`), `-mix` n02 (`legenda.srt`), `-cortes` n02 (`renders/shorts/manifesto.json`).

Evidência real:
- `grep -rn 'timeline_aprovada' internal cmd`: 0 linhas. `grep -rn 'manifesto\.json'`: 0 linhas. `timings.json` real fica em `data/timings.json` (`internal/cli/video_render_etapas.go:53`). `legenda.srt` real fica em `renders/legenda.srt` (`internal/video/render/timeline.go:264`) e é gravado por `timeline`, não por `executar`.
- `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`): `Execute` devolve `Model: "stop_gate/human"` sem fazer nada. O gate vem de `evalGate` (`internal/runner/runner.go:577`), que só avalia `file_exists`. O `Prompter` (linha 598) só é consultado por gates com pergunta; `file_exists` não usa.

Como interfere no resultado final: por código, todos os `stop_gate` reprovam por arquivo ausente (e o processo trava), ou, se alguém criar o arquivo à mão, passam sem aprovação humana. O ritual "o usuário assistiu e aprovou" (SKILL, seção 6) não é imposto.

Como eliminar, passo a passo:
1. Trocar o gate dos 4 `stop_gate` por um gate com pergunta ao operador (o tipo de gate que usa `Prompter`) e, depois da aprovação, gravar `<etapa>_APROVADO.json` (quem, quando, hash do artefato).
2. Corrigir os caminhos para os reais (`data/timings.json`, `renders/legenda.srt`, `renders/shorts/` + manifesto gerado pelo comando).
3. Teste do runner com `Prompter` fake: negar → nó `gate_failed`; aprovar → `passed`.
4. Verificar: `legoloop exec ... --non-interactive` deve falhar no stop_gate (comportamento esperado de `nonIntPrompter`, `runner.go:594`).

### G06 • ALTO • O caminho canônico (pré-voo → … → motor 9:16) e os anticorpos registrados não estão no DAG

O gap encontrado: a SKILL e o `anticorpos.json` exigem a ordem `prevoo, voz, timeline, mix, motor` e `--formato 9:16`. O DAG não tem nó de pré-voo nem nó `motor`. O resultado final prometido (`render.mp4`, 1080x1920, com voz) não é produzido por nenhum nó.

Onde está: `SKILL.md` seções 2 e 5 (nós n01..n05) e front-matter (`artifact: render.mp4`, `gate: exit_code == 0`); `anticorpos.json` (4 regras de domínio); `pipeline.dag.json` (4 nós `sub0N`).

Evidência real:
- `grep -c n05_motor processos/legoloop-video-render/pipeline.dag.json`: 0.
- `anticorpos.json` regra 2: "Rodar na ordem prevoo, voz, timeline, mix, motor; o motor grava por ultimo". O DAG termina em `cortes`.
- `internal/cli/video_render_etapas.go:17`: `const formatoMotorPadrao = "16:9"`. O 9:16 só sai se `projeto.json` tiver `formatos[0]` ou `formato` (`internal/video/motor/executar.go:98-110`, `FormatoPrimarioProjeto`) ou se alguém passar `--formato`.

Como interfere no resultado final: o produto principal (vídeo 9:16 com voz) nunca sai deste processo. Os anticorpos 1 e 2 (16:9 em vez de 9:16; timeline sobrescrita por dois produtores) são registrados mas não aplicados: a recorrência é garantida.

Como eliminar, passo a passo:
1. Reescrever o DAG com os nós reais: `n01_prevoo` (script `video-render prevoo`), `n02_voz`, `n03_timeline`, `n04_mix`, `n05_motor` (`video-render motor --formato 9:16`), `n06_cortes`.
2. Gates reais: `n05_motor` com `file_exists('render.mp4')`; verificação de 1080x1920 por script (`ffprobe`).
3. Alinhar front-matter da SKILL, `triagem.json` e `ANTICORPOS.md`.
4. Verificar: `legoloop validate` e teste de contrato SKILL↔DAG (M02).

### G07 • MÉDIO • A SKILL contradiz o DAG e o próprio CLI

O gap encontrado: a SKILL (seção 4) diz que os cortes 9:16 estão "adiados" (BL-03). O DAG tem `sub04_cortes` e o CLI tem `video-render cortes` implementado (`internal/video/motor/cortes.go`, `PrepararCortes` linha 79, `RenderizarCortes` linha 250). A SKILL também lista `legoloop video-render --help` e `fechar` como verificação.

Onde está: `skills/legoloop-video-render/SKILL.md` seção 4; `pipeline.dag.json` nó `sub04_cortes`.

Evidência real: `sed` da seção 4 da SKILL ("Cortes verticais ... adiado") e `grep -n 'func PrepararCortes' internal/video/motor/cortes.go` (linha 79).

Como interfere no resultado final: o operador acredita que cortes não existem; um agente que lê a SKILL ignora o nó 4.

Como eliminar, passo a passo:
1. Atualizar a seção 4 da SKILL (remover "adiado" ou apontar o backlog BL-03 como fechado).
2. Registrar o fechamento no backlog `docs/backlog/BACKLOG_VIDEO_ANIMADO.md`.
3. Teste de contrato (M02): cada nó citado na SKILL existe no DAG.

### G08 • MÉDIO • `limits.max_attempts: 3` e `timeout_seconds` não são lidos; retry real é fixo

O gap encontrado: os 4 nós declaram `limits: {max_attempts: 3, timeout_seconds: 600}`. O motor ignora esse bloco.

Onde está: `pipeline.dag.json` do pai, nós `sub01..sub04`.

Evidência real: `grep -rn 'max_attempts\|MaxAttempts' internal --include=*.go` (sem testes): 0 linhas (mesmo resultado do relatório `2026-12-08_ANALISE_legoloop-fabricar-apps.md`, G09). O retry vem de constante em `internal/runner/retry.go` (`MaxNodeRetries = 2`, citado no relatório irmão).

Como interfere no resultado final: o operador lê "3 tentativas" e o motor faz 2 (o nó de síntese de voz, com custo de provedor, pode ser repetido). O timeout efetivo do nó vem de `timeout_sec`.

Como eliminar, passo a passo:
1. Fazer `ExecuteWithAndon` ler `n.Limits.MaxAttempts`.
2. Ajustar o DAG para `max_attempts: 1` nos nós de síntese de voz (efeito com custo) se não se quer repetição.
3. Teste: nó com `max_attempts: 1` e executor fake que falha chama `Execute` uma vez.

### G09 • MÉDIO • Rastreio de spec incorreto: `AC-E02.1` em todos os nós

O gap encontrado: os 4 nós usam `spec_ref: AC-E02.1`. Na SPEC deste processo (`docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md`), `AC-E02.1` é "Síntese por provedor plugável gera áudio por linha" (só a voz). Timeline é `AC-E03.*`, mix é `AC-E04.*`, cortes é `AC-E05.4/E05.5`.

Onde está: `pipeline.dag.json` do pai, `spec_ref` dos nós sub02, sub03, sub04.

Evidência real: `grep -n 'AC-E0' docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md` mostra `AC-E02.1` (linha 236), `AC-E03.1..5` (273-293), `AC-E04.1..5` (300-320), `AC-E05.4` (342). Os filhos não têm `spec_ref`. `upstream_signatures` (intent, plan, route, spec) existem: `ls` confirmou os 4 arquivos.

Como interfere no resultado final: o rastro AC→nó fica falso: auditoria de cobertura de spec mostra 4 nós cobrindo o mesmo AC e nenhum nó cobrindo AC-E03/E04/E05.

Como eliminar, passo a passo:
1. `sub01` mantém `AC-E02.1`; `sub02` → `AC-E03.1`; `sub03` → `AC-E04.3`; `sub04` → `AC-E05.4`.
2. Acrescentar `spec_ref` nos nós dos filhos.
3. Teste: cada `spec_ref` existe como `AC-...` na spec apontada em `upstream_signatures.spec`.

### G10 • MÉDIO • Triagem aponta comandos e flag que não existem

O gap encontrado: `triagem.json` define `flag_cli: --etapa subNN_...` e `slash_command: /legoloop-video-render-subNN_...`. O `exec` não tem `--etapa` e a pasta `comandos/` tem só `legoloop-video-render.md` e `legoloop-legoloop-video-render.md`.

Onde está: `processos/legoloop-video-render/triagem.json`; `skills/legoloop-video-render/comandos/`.

Evidência real: `bin/legoloop.exe exec --help` lista `-allow-scripts ... -yes`, sem `-etapa`. `ls skills/legoloop-video-render/comandos` mostra 2 arquivos, nenhum com `sub01..sub04`. Os dois arquivos têm o mesmo conteúdo, com nome duplicado (`legoloop-legoloop-...`). `pontos_entrada` cita `cli:legoloop legoloop-video-render`, comando que não existe (o real é `legoloop exec legoloop-video-render`).

Como interfere no resultado final: a triagem roteia o operador para comandos inexistentes; retomada por etapa não funciona.

Como eliminar, passo a passo:
1. Remover `flag_cli`/`slash_command` falsos da triagem ou implementar `--etapa` no `exec`.
2. Gerar os 4 comandos `comandos/legoloop-video-render-sub0N.md` ou remover os slashes.
3. Apagar o arquivo duplicado `legoloop-legoloop-video-render.md`.
4. Teste: cada `slash_command` da triagem tem arquivo em `comandos/`.

### G11 • MÉDIO • Requisitos de pré-voo incompletos e não obrigatórios

O gap encontrado: o pai não declara `requisitos`. Os filhos declaram um requisito cada e três como `obrigatorio: false`: `edge-tts` (voz), `ffmpeg` (mix, cortes). Faltam `faster-whisper`, Python/Playwright/Chromium do motor e `ffprobe`.

Onde está: filhos `-voz`, `-mix`, `-cortes` (bloco `requisitos`); `internal/prevoo/agregador.go:76` (lista de slugs lida pelo pré-voo agregado, sem o pai).

Evidência real: `internal/video/render/edge.go:47` executa `edge-tts` via `exec.CommandContext`; `internal/video/render/whisper.go:250` importa `faster_whisper` em Python; `video-render prevoo` (SKILL, nó n01) já checa ambos, mas o DAG não chama o pré-voo.

Como interfere no resultado final: a falha por ferramenta ausente aparece no meio do processo, depois de gastar tempo, em vez de na partida.

Como eliminar, passo a passo:
1. Marcar `edge-tts` e `ffmpeg` como `obrigatorio: true` nos filhos.
2. Acrescentar requisitos `faster-whisper`, `python`, `ffprobe` com `deteccao` e `instalacao` para 3 SO.
3. Incluir `legoloop-video-render` na lista de `SlugsProcessosVideoAnimado` ou ligar `n01_prevoo` do G06.

### G12 • BAIXO • Ruído de configuração

O gap encontrado: `routing` (sonnet, via 9router, fallback haiku) declarado em nós `subprocesso`/`script`/`stop_gate` que não chamam modelo; `memoria_execucao.json` com `sessoes: {}` e data `2026-11-27T00:00:00Z`; `nature: micro` e `supervision_level: micro` em um composto.

Onde está: `pipeline.dag.json` (`routing`), `memoria_execucao.json`.

Evidência real: `runSubloop` (`subloop.go:17-43`) não chama `o.routes(...)`; `runScript` (`backends.go:243`) também não. A memória está vazia desde a criação.

Como interfere no resultado final: falsa expectativa de custo e dependência de chave; nenhum aprendizado de execução acumulado.

Como eliminar, passo a passo:
1. Trocar `routing` por `{mode: manual, model: none}` nesses nós.
2. Gravar a primeira execução real na `memoria_execucao.json`.

## 3. Melhorias e sugestões

### M01 • Rodar o filho no diretório real do projeto (modo `inline`) para etapas de vídeo
Qual é a melhoria: o vídeo gera arquivos grandes (WAV, MP4) e lê dezenas de arquivos. Copiar para pasta temporária e apagar não serve.
Onde deve ser implementada: `internal/orchestrix/subloop.go` (modo `workspace: project` para o nó) e `pipeline.dag.json` do pai.
Como vai interferir: elimina G03 e G04 de uma vez; o resultado fica em `projetos/video-animado/<nome>/`, como a SKILL manda.
Plano: 1) Adicionar `execution.workspace: project` ao nó. 2) Em `runSubloop`, usar `workdir` do pai como `subWorkdir` e não apagar. 3) Manter `write_boundary: strict` (`os.Root`). 4) Teste com executor fake.

### M02 • Teste de contrato SKILL ↔ DAG ↔ triagem ↔ CLI
Qual é a melhoria: um teste único que verifica nomes de nós, artefatos, subcomandos e slashes.
Onde deve ser implementada: `internal/cli/video_render_etapas_test.go` (hoje só testa a ajuda e exit code 2).
Como vai interferir: pega G01, G02, G06, G07, G10 antes de qualquer execução.
Plano: 1) Ler os 5 DAGs. 2) Para cada `command`, afirmar subcomando em `usoVideoRender`. 3) Para cada `output.artifact`, afirmar que o CLI o grava (lista central). 4) Para cada nó da SKILL, afirmar existência no DAG.

### M03 • Manifesto e relatório do vídeo
Qual é a melhoria: ao fim do processo, gravar `render_manifest.json` com hash e duração de cada artefato, WER, LUFS, formato e comandos usados.
Onde deve ser implementada: nó final `script` do DAG (sem LLM).
Como vai interferir: dá prova de execução e alimenta o P4 (distribuição).
Plano: 1) Definir schema `render-manifest.v1`. 2) Gerar com `ffprobe` e arquivos de relatório do CLI. 3) Usar `output.schema` do runner no gate.

### M04 • Gate de formato 1080x1920 por `ffprobe`
Qual é a melhoria: gate que mede o MP4 final em vez de só `file_exists`.
Onde deve ser implementada: nó `n05_motor` (G06) e `n06_cortes`.
Como vai interferir: impede o erro já registrado (16:9 saindo no lugar de 9:16).
Plano: 1) Script `legoloop video-render verificar --formato 9:16`. 2) Gate `exit_code == 0`. 3) Teste com MP4 de 1920x1080 esperando falha.

## 4. Hipóteses a verificar

H1 • `matchConsumes` devolve `AnyArtifact` para os 4 filhos (nada copiado). Provar: teste que chama `studiodoc.DerivePorts` para cada filho e imprime `Consumes`; ou dry-run com executor fake.
H2 • `legoloop exec legoloop-video-render --allow-scripts` falha em `sub01_voz` por `voz.mp3` ausente. Provar: rodar em projeto de teste vazio com executor fake do `subloop_artefato_test.go` (sem edge-tts).
H3 • O pré-voo do pai passa mesmo sem edge-tts, ffmpeg ou faster-whisper (`obrigatorio: false`). Provar: `legoloop video-animado prevoo` em máquina sem as ferramentas.
H4 • O tempo de 600 s é suficiente para 4K/1080p no `mix` e nos cortes em CPU. Provar: medir em projeto real do `diorama-demo`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Artefatos do pai não batem com filho e CLI | `processos/legoloop-video-render/pipeline.dag.json` |
| G02 | CRÍTICO | Filhos chamam `video-render executar` (fallback 16:9) | `processos/legoloop-video-render-*/pipeline.dag.json` |
| G03 | CRÍTICO | Entradas não chegam ao sub-loop; `--projeto .` vazio | `internal/orchestrix/subloop.go:127` |
| G04 | CRÍTICO | Render real apagado ao fim do subprocesso | `internal/orchestrix/subloop.go:26` |
| G05 | ALTO | `stop_gate` sem aprovação humana e com artefato fantasma | filhos n02 |
| G06 | ALTO | Caminho canônico e anticorpos fora do DAG | `SKILL.md`, `pipeline.dag.json` |
| G07 | MÉDIO | SKILL contradiz DAG e CLI (cortes "adiado") | `SKILL.md` seção 4 |
| G08 | MÉDIO | `max_attempts` e `timeout_seconds` ignorados | `pipeline.dag.json` |
| G09 | MÉDIO | `spec_ref` AC-E02.1 em todos os nós | `pipeline.dag.json` |
| G10 | MÉDIO | Triagem com `--etapa` e slashes inexistentes | `triagem.json` |
| G11 | MÉDIO | Requisitos de pré-voo incompletos e opcionais | filhos, `agregador.go:76` |
| G12 | BAIXO | Ruído de `routing` e memória vazia | `pipeline.dag.json`, `memoria_execucao.json` |

Contagem: CRÍTICO 4 • ALTO 2 • MÉDIO 5 • BAIXO 1 • Melhorias 4.
