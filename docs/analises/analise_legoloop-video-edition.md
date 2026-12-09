# Análise • processo `legoloop-video-edition`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-edition/`: `pipeline.dag.json` (12 nós, 26.808 bytes), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-video-edition/SKILL.md` e `comandos/legoloop-legoloop-video-edition.md`.
- Motor: `internal/cli/exec.go` (`cmdExec`), `internal/jail/jail.go` (`ValidarNomeProcesso`), `internal/orchestrix/backends.go` (`runScript`), `prompt.go` (`resolveInput`, `appendInputs`), `orchestrix.go` (`stop_gate`), `internal/runner/runner.go`, `retry.go`, `isolated.go`, `internal/dag/provenance.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-edition/pipeline.dag.json` → `✓ ... sem ciclos`, 11 camadas.
- `bin/legoloop.exe exec scripts/corte_silencio.py --input x` → `flag provided but not defined: -input`.
- `ls` dos 4 scripts, do vídeo bruto, de `package.json`; `which whisperx yt-dlp bun ffmpeg`.
- Experimento fora do repositório (scratchpad `exp1`): script que falha com gate `file_exists`. O processo `video-edition` NÃO foi executado.

Limite honesto: transcrição, detecção facial, Remotion/Hyperframes e render não foram exercitados (faltam o vídeo e ferramentas). As 3 assinaturas `upstream_signatures` (`intent`, `spec`, `plan`) são hashes e não foram conferidas; a rota `docs/routes/2026-11-08_ROUTE_LEGOLOOP_VIDEO_EDITION.json` NÃO existe (G07).

## 1. Como o processo funciona hoje (resumo)

12 nós, 11 camadas, em dois ramos que se juntam em `n10`:
- n01 `ffmpeg` extrai áudio; n02 `whisperx` transcreve; n03 `legoloop exec scripts/corte_silencio.py` decide cortes.
- n04 `stop_gate` (aprovar cortes); n05 `skill` (`skills/aidd-impeccable`, mapa de motion); n06 `stop_gate` (aprovar motion).
- Ramo A: n07 `legoloop exec scripts/yunet_tracking.py` (câmera). Ramo B: n08 `yt-dlp` (assets), n09 `bun run hyperframes render` (overlays).
- n10 `legoloop exec scripts/mix_sfx.py` (SFX com ducking); n11 `legoloop exec scripts/export_fcpxml.py`; n12 `stop_gate` (aprovar entrega).

Todos os caminhos estão fixos em `docs/videorea/lucas-leite-edicao-claude-code/scratch/`. Nenhuma variável de entrada é declarada no DAG.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • 4 nós usam `legoloop exec scripts/<x>.py`, mas `exec` roda processos por slug e os 4 scripts não existem

O gap encontrado: `legoloop exec` recebe o slug de um processo (`cmdExec`), não um script Python, e não tem as flags `--input`, `--threshold`, `--video` etc. Além disso `scripts/corte_silencio.py`, `yunet_tracking.py`, `mix_sfx.py` e `export_fcpxml.py` não existem.

Onde está: `pipeline.dag.json` campo `command` dos nós `n03_decisao_cortes`, `n07_camera_yunet`, `n10_efeitos_sonoros_sfx`, `n11_entrega_final_hibrida`; `internal/cli/exec.go:21-49`; `internal/jail/jail.go:81-91`.

Evidência real:
- `bin/legoloop.exe exec scripts/corte_silencio.py --input x` → `flag provided but not defined: -input` e uso do `exec` (`-allow-scripts`, `-allow-unit-no` ...).
- `ValidarNomeProcesso` rejeita nomes com `/` ou `\` (`jail.go:83-84`), logo `scripts/corte_silencio.py` não chega a ser um slug.
- `ls scripts/corte_silencio.py scripts/yunet_tracking.py scripts/mix_sfx.py scripts/export_fcpxml.py` → `AUSENTE` nos quatro. `ls scripts` lista `alinhar_roteiro.py`, `beat_detect.py`, `verificar_video.py`, `whisper_palavras.py`, entre outros, mas nenhum destes quatro.

Como interfere no resultado final: o núcleo de decisão (cortes), a câmera, o SFX e a entrega FCPXML não existem. O processo não pode entregar o que promete (cortes semânticos, enquadramento YuNet, ducking de -18 dB, FCPXML).

Como eliminar, passo a passo:
1. Decidir o dono de cada passo: implementar em Go no pacote `internal/videomotion` (já tem `silence.go`, `framing.go`, `fcpxml.go`, `loudness.go`) e expor como `legoloop video-motion <sub>`, ou criar os 4 scripts Python com testes.
2. Trocar `command` por `["legoloop","video-motion","<sub>", ...]` com as flags reais do subcomando.
3. Teste em `internal/cli`: todo `command[1]` de nó `legoloop` resolve para um verbo de `Verbos()`.
4. Verificação: `bin/legoloop.exe video-motion <sub> --help` e `legoloop validate`.

---

### G02 • CRÍTICO • Os arquivos `*_approved.json` dos Stop-Gates nunca são gravados

O gap encontrado: n04, n06 e n12 são `stop_gate` com `output.artifact` = `cuts_approved.json`, `motion_approved.json`, `delivery_approved.json`. O motor não grava nada num `stop_gate`. Os nós seguintes dependem desses arquivos.

Onde está: `pipeline.dag.json` nós n04, n06, n12 (e consumidores n05, n07, n08); `internal/orchestrix/orchestrix.go:116-118`; `internal/orchestrix/prompt.go:36,49-52,152-155`; `internal/runner/isolated.go:229-246`.

Evidência real:
- `orchestrix.go:116-118`: `case dag.TypeStopGate: // Barreira humana: o Execute não faz nada`. O gate de n04 usa `cut_decision_list.json` (entrada), não a saída.
- n05 (`skill`) tem `inputs.cuts = file('...cuts_approved.json')`. `resolveInput` lê o arquivo e devolve o erro de leitura (`prompt.go:152-155`); `appendInputs` aborta com `entrada \"cuts\": ...` (`prompt.go:49-52`).
- n07 e n08 são `isolated` e declaram `context_in` com `cuts_approved.json` e `motion_approved.json`. `injectContextIn` faz `Lstat` do arquivo e falha se não existe (`isolated.go:229-260`).
- `ValidateProvenance` aceita (`provenance.go:71-80`: `nodeProduces` olha `context_out`, que o stop_gate declara), por isso o `validate` não acusa.

Como interfere no resultado final: mesmo com a aprovação humana, o n05 falha por falta do arquivo, e n07 e n08 falham ao injetar o `context_in`. A cadeia pausa na primeira revisão aprovada.

Como eliminar, passo a passo:
1. No runner, quando um `stop_gate` com `prompt(...)` for aprovado, gravar o `output.artifact` com um carimbo JSON (`{"aprovado":true,"em":"<UTC>","gate":"..."}`). Arquivo: `internal/runner/runner.go` (`postExecAndPromote`).
2. Alternativa: o nó anterior gravar a versão final e o `stop_gate` só liberar; então trocar os `context_in` dos consumidores para o artefato do nó anterior.
3. Teste em `internal/runner`: DAG de 3 nós com `stop_gate` aprovado por `--yes` e consumidor.
4. Verificação: `bin/legoloop.exe run <dag> --yes` num projeto descartável.

---

### G03 • CRÍTICO • O processo aborta antes do primeiro nó: entrada `raw_video.mp4` não existe e nenhum nó a produz

O gap encontrado: n01 declara `context_in = [docs/videorea/lucas-leite-edicao-claude-code/scratch/raw_video.mp4]`. O arquivo não existe e não há ancestral. O runner recusa ("arquivo fantasma"). O n01 também passa `inputs.video = "var.raw_video"`, mas o DAG não declara essa variável e a SKILL fala em `input_video`.

Onde está: `pipeline.dag.json` nó `n01_iniciar_preparar`; `internal/runner/runner.go:129`; `internal/dag/provenance.go:26-30`; `SKILL.md` seção 1 e 4 (`--var input_video`).

Evidência real:
- `ls docs/videorea/lucas-leite-edicao-claude-code/scratch` → só `fluxo-de-edicao` (com `guias` e `modelos` vazios). Não há `raw_video.mp4`.
- `provenance.go:26-30`: `fileExists` falso e `isProducedByAncestors` falso → erro `arquivo fantasma`.
- A SKILL manda `legoloop run processos/video-edition/processo.dag.json --var input_video=...`; esse caminho não existe (`ls processos | grep -i edi` só acha `legoloop-video-edition`) e a variável `input_video` não aparece no DAG.

Como interfere no resultado final: `legoloop exec legoloop-video-edition` não parte. O processo só serve para o vídeo de um autor específico (`lucas-leite`) e, mesmo para ele, falta o arquivo.

Como eliminar, passo a passo:
1. Parametrizar: usar `${PROJETO}`/`${VIDEO}` nos caminhos (o runner expande `${NOME}` em `artifact`, `context_in` e `context_out`, `runner/artefatos_vars.go:51`) e documentar `--var`.
2. Alinhar o nome da variável entre SKILL e DAG.
3. Corrigir a SKILL: comando real `legoloop exec legoloop-video-edition --var ...`.
4. Verificação: `legoloop exec legoloop-video-edition --var VIDEO=<arquivo real>` em projeto descartável.

---

### G04 • ALTO • Dependências externas ausentes ou não declaradas

O gap encontrado: o DAG exige `whisperx`, `bun` + o pacote `hyperframes`, `yt-dlp` e `ffmpeg`, `asset_urls.txt` e `timeline_state.json`. Nem todos existem, e nenhum pré-voo os confere.

Onde está: nós n02, n08, n09, n11.

Evidência real: `which whisperx` → `no whisperx in (...)`; `which yt-dlp bun ffmpeg` → todos encontrados; `ls package.json` na raiz → `No such file or directory` (não há projeto Node para `bun run hyperframes`); `asset_urls.txt` e `timeline_state.json` não são produzidos por nenhum nó (`jq` nos `context_out`). `resolveExecutable` devolve erro `executable file not found` para `whisperx` (`backends.go:275-282`).

Como interfere no resultado final: o n02 falha de imediato; mesmo com ele, n08 lê uma lista de URLs que ninguém gera e n11 lê uma timeline que ninguém monta.

Como eliminar, passo a passo:
1. Instalar/declarar `whisperx` (ou usar `whisper-cli.exe` já existente, como `legoloop-video-rea-transcrever` faz).
2. Fazer o n05 (motion) gravar `asset_urls.txt` e o n03 gravar `timeline_state.json`, ou acrescentar nós para isso.
3. Criar um nó `n00_prevoo` que confira binários e pacotes (padrão `legoloop video-animado prevoo`).
4. Verificação: `which`, `ls`, `legoloop validate`.

---

### G05 • ALTO • Script que falha (exit ≠ 0) é aprovado quando o gate é `file_exists`

O gap encontrado: todos os nós script deste DAG usam gate `file_exists`. O motor grava o stdout como artefato quando o arquivo não aparece e depois avalia o gate sem olhar o exit code.

Onde está: `internal/orchestrix/backends.go:243-266`; `internal/runner/runner.go:387-410,506-520`; `internal/runner/retry.go:34`.

Evidência real: experimento `exp1` (scratchpad): `ffmpeg -flag_inexistente_xyz` → `"status": "passed", "exit_code": 2880417800`, `saida.txt` com 0 byte e a nota `andon_cord: limite de 2 tentativas esgotado ...: %!w(<nil>)`. Aqui o n01 (`ffmpeg`) pode falhar (por exemplo, áudio ausente) e o `audio_extracted.wav` ser texto vazio.

Como interfere no resultado final: um WAV vazio segue para o `whisperx`; erros se acumulam até o fim.

Como eliminar, passo a passo: 1. `execNode` reprova exit ≠ 0 sem erro de execução. 2. `runScript` não grava stdout se `code != 0`. 3. Gate `file_exists(...) && exit_code == 0` nos nós script. 4. Repetir `exp1`.

---

### G06 • MÉDIO • `status: COMPLETED` em todos os nós sem nenhuma execução registrada

O gap encontrado: os 12 nós carregam `"status": "COMPLETED"`; `memoria_execucao.json` tem `etapa_atual: ""` (atualizada em 2026-11-14); `anticorpos.json` tem 0 itens. Os artefatos não existem. `rollback_strategy: stash_changes` nos nós contradiz `rollback_on_failure: abort_processo` da estratégia.

Onde está: `pipeline.dag.json` (campos `status`, `rollback_strategy`, `execution_strategy`); `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `jq -c '[.nodes[]|{id,st:.status,rb:.rollback_strategy}]'` → 12 vezes `COMPLETED` e `stash_changes`.

Como interfere no resultado final: o Studio e o progresso mostram etapas concluídas que nunca rodaram; a retomada pode pular passos.

Como eliminar, passo a passo: 1. Voltar `status` a `PENDING`. 2. Alinhar `rollback_strategy`. 3. Registrar anticorpos para G01, G02 e G05. 4. Verificar com `legoloop progresso`.

---

### G07 • BAIXO • Referências que o repositório não resolve (rota, skill) e triagem genérica

O gap encontrado: `upstream_signatures.route` aponta para `docs/routes/2026-11-08_ROUTE_LEGOLOOP_VIDEO_EDITION.json`, que não existe (`ls` → `No such file or directory`). n05 usa `ref: skills/aidd-impeccable`. Esse `ref` resolve no cofre (`~/.aidd/canonical/skills/aidd-impeccable/SKILL.md` existe), e não no repositório, onde só há `impeccable-design` e `legoloop-impeccable-design`; o n05 depende de o cofre estar instalado. A triagem tem `artefatos_ativos: null`, `comandos_cli: legoloop legoloop-video-edition`, e não lista os gatilhos `/video-edition` da SKILL. `limits.max_completion_tokens` e `token_budget` são dados para nós `script`, que não usam LLM.

Onde está: `pipeline.dag.json` nó n05; `triagem.json`; `SKILL.md` seção 1.

Evidência real: `ls skills | grep -i impecc` → `impeccable-design`, `legoloop-impeccable-design`; `test -f ~/.aidd/canonical/skills/aidd-impeccable/SKILL.md` → existe. `readSkill` lê `<cofre>/<ref>/SKILL.md` (`internal/orchestrix/prompt.go:127-141`). `legoloop validate` aprova sem resolver o `ref`. Falta a rota do ciclo (a SPEC e o PLAN são hashes e não foram conferidos).

Como interfere no resultado final: sem a rota, a origem do DAG não é auditável; em outra máquina sem o cofre o n05 falha; a triagem não reconhece os gatilhos prometidos.

Como eliminar, passo a passo: 1. Recriar a rota datada ou corrigir o caminho. 2. Versionar a skill no repositório ou documentar a dependência do cofre. 3. Completar `triagem.json`. 4. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Parametrizar caminhos e variáveis

Qual é a melhoria: substituir o caminho fixo `docs/videorea/lucas-leite-edicao-claude-code/scratch/` por `${PROJETO}`/`${VIDEO}`.
Onde deve ser implementada: `pipeline.dag.json` e `SKILL.md`.
Como vai interferir no resultado final: o processo serve para qualquer vídeo, não só um.
Plano passo a passo: 1. Definir variáveis. 2. Substituir caminhos (o runner expande em `artifact`, `context_in`, `context_out`). 3. `legoloop exec ... --var`. 4. Teste.

### M02 • Pré-voo de ferramentas

Qual é a melhoria: um nó inicial que confira `ffmpeg`, `whisper`, `yt-dlp`, `bun`, modelo YuNet.
Onde deve ser implementada: novo nó `n00_prevoo`, padrão de `internal/prevoo`.
Como vai interferir no resultado final: falha rápida e barata.
Plano passo a passo: 1. Listar requisitos. 2. Reaproveitar `prevoo.DetectorPadrao`. 3. Gate `exit_code == 0`.

### M03 • Reaproveitar `internal/videomotion`

Qual é a melhoria: o pacote já tem `silence.go`, `framing.go`, `loudness.go`, `fcpxml.go`, `energy.go` com testes. Usar como motor dos nós n03, n07, n10, n11.
Onde deve ser implementada: `internal/cli/video_motion.go` (hoje stubs, ver `analise_legoloop-video-motion.md`).
Como vai interferir no resultado final: elimina a dependência de 4 scripts inexistentes.
Plano passo a passo: 1. Ligar cada subcomando ao pacote. 2. Teste de golden com fixture de 3 s. 3. Trocar `command` no DAG.

## 4. Hipóteses a verificar

- H1: o n09 funciona com o pacote `hyperframes` em outro diretório. Prova: `bun run hyperframes --help` no diretório do pacote, com `timeout`.
- H2: o n05 produz `motion_storyboard.json` válido (o `claude -p` roda sem ferramentas). Prova: `legoloop run` só até o n05 num projeto descartável.
- H3: o n08 baixa mídia de URLs sem lista de domínios permitidos. Prova: ler o n05 e o formato de `asset_urls.txt`; avaliar licença e allowlist.
- H4: o `ffmpeg` do n01 sem `-y` falha quando o WAV já existe. Prova: repetir o comando em diretório descartável.

Verificado e sem gap: `legoloop validate` aprova (11 camadas); n04, n06 e n12 têm `prompt(...)` no gate (aprovação humana de fato) e rodam `inline`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `legoloop exec scripts/*.py`: comando e scripts inexistentes | `pipeline.dag.json` n03, n07, n10, n11; `exec.go:21` |
| G02 | CRÍTICO | Arquivos `*_approved.json` nunca gravados | `orchestrix.go:116`; `prompt.go:152`; `isolated.go:229` |
| G03 | CRÍTICO | `raw_video.mp4` fantasma e variável divergente | `pipeline.dag.json` n01; `provenance.go:30` |
| G04 | ALTO | `whisperx`, `package.json`, `asset_urls.txt`, `timeline_state.json` ausentes | n02, n08, n09, n11 |
| G05 | ALTO | Script com exit ≠ 0 aprovado | `backends.go:261`; `runner.go:387,506` |
| G06 | MÉDIO | `COMPLETED` sem execução | `pipeline.dag.json`; `memoria_execucao.json` |
| G07 | BAIXO | Rota inexistente, `ref` de skill não resolvido, triagem genérica | `upstream_signatures`; n05; `triagem.json` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 1 • BAIXO 1 • Melhorias 3.
