# Análise • processo `legoloop-video-motion`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-motion/`: `pipeline.dag.json` (6 nós), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-video-motion/SKILL.md` e `comandos/legoloop-legoloop-video-motion.md`.
- Código: `internal/cli/video_motion.go` (inteiro), `internal/cli/video_rea.go:548` (`saveJSONOutput`), `internal/videomotion/silence.go` e a lista de arquivos do pacote.
- Motor: `internal/orchestrix/backends.go` (`runScript`), `internal/runner/runner.go`, `retry.go`, `isolated.go`; `internal/dag/provenance.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-motion/pipeline.dag.json` → `✓ ... sem ciclos`, 6 camadas.
- `grep -rln 'internal/videomotion' --include=*.go internal` → só `internal/video/render/mix.go` e `mix_exec.go`.
- `ls` de `docs/specs`, `input.mp4`; `jq` nos nós.
- Experimento fora do repositório (scratchpad `exp1`, `exp2`). O processo NÃO foi executado.

Limite honesto: não há áudio ou vídeo de entrada no repositório para exercitar os subcomandos reais. As 3 assinaturas `upstream_signatures` (`intent`, `plan`, `spec`) são hashes e não foram conferidas; a rota existe em `docs/routes/`.

## 1. Como o processo funciona hoje (resumo)

6 nós `script`, cadeia linear, todos `execution.mode: isolated` e `status: COMPLETED`:
- n01 `legoloop video-motion silence --input input.mp4 --out scratch/videomotion/words.json`.
- n02 `... punch --words words.json --out punched_words.json`.
- n03 `... assets --words punched_words.json --out scratch/videomotion/assets` (artefato declarado: pasta).
- n04 `... typography --words punched_words.json --out typography.json`.
- n05 `... glass --assets scratch/videomotion/assets --out scratch/videomotion/tickets` (artefato: pasta).
- n06 `... render --tickets scratch/videomotion/tickets --out dist/motion_render.mp4`.

Gates: `file_exists(<artefato>)` em todos.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Os nós n04, n05 e n06 chamam subcomandos que não existem (`typography`, `glass`, `render`)

O gap encontrado: o `switch` do `video-motion` só conhece `silence`, `punch`, `assets`, `preview`, `bundle` e `run`. O DAG usa três nomes fora dessa lista.

Onde está: `pipeline.dag.json` nós n04, n05, n06; `internal/cli/video_motion.go:32-46`.

Evidência real:
- `video_motion.go:32-46`: `case "silence" ... case "punch" ... case "assets" ... case "preview" ... case "bundle" ... case "run" ... default: subcomando desconhecido` (exit 2).
- Uso impresso (`videoMotionUsage`, `video_motion.go:11-21`): não lista `typography`, `glass` nem `render`.
- `jq` nos nós: `[legoloop, video-motion, typography|glass|render, ...]`.

Como interfere no resultado final: o comando sai com 2. Pelo defeito do motor (G04) o nó ainda é aprovado com artefato vazio, o que esconde o problema.

Como eliminar, passo a passo:
1. Implementar os três subcomandos usando o que o pacote tem (`internal/videomotion/kinetic.go`, `motion_glass.go`, `render.go`) ou usar `preview`/`bundle`, que a SKILL cita.
2. Registrar em `video_motion.go` e no `videoMotionUsage`.
3. Teste em `internal/cli` que percorre os `command` do DAG e exige subcomando conhecido.
4. Verificação: `bin/legoloop.exe video-motion typography --help` e `go test ./internal/cli`.

---

### G02 • CRÍTICO • Os subcomandos que existem são stubs: gravam um JSON com o texto "status" e não fazem a análise

O gap encontrado: `silence`, `punch`, `assets`, `preview` e `bundle` só gravam `{"status": "..."}`. O código real (detecção de silêncio, RMS, vidro 3D, FCPXML) está em `internal/videomotion`, mas a CLI não o importa.

Onde está: `internal/cli/video_motion.go:58-72` (silence), `75-83` (punch), `86-101` (assets), `104-112` (preview), `115-123` (bundle), `126-155` (run); `internal/cli/video_rea.go:548-567` (`saveJSONOutput`).

Evidência real:
- `runMotionSilence` só chama `os.Stat` no arquivo e `saveJSONOutput(map[string]string{"status": "silence_removed", "input": *in}, ...)`.
- `runMotionPunch`: `"status": "punch_analyzed"`; `runMotionAssets`: `"status": "assets_orchestrated"`; `runMotionPreview`: `"qa_sheet_generated"`; `runMotionBundle`: `"broadcast_bundled"`.
- `runMotionRun` só imprime `[VideoMotion] Processo executado para <arquivo> (aspect=...)` e retorna 0.
- `grep -rln 'internal/videomotion' --include=*.go internal` → só `internal/video/render/mix.go` e `mix_exec.go`. A CLI não chama `DetectSilenceAndCut` (`internal/videomotion/silence.go:32`).
- `AGENTS.md` (Zero Stubs) e a própria SKILL ("NUNCA ... mocks simulados") proibem isso.

Como interfere no resultado final: `words.json` não tem palavras nem tempos. Os arquivos seguintes herdam um JSON de uma linha. `legoloop video-motion run` anuncia "Processo executado" sem executar nada. Quem lê a SKILL acredita que silêncios, punch e bundle broadcast foram gerados.

Como eliminar, passo a passo:
1. Ligar cada subcomando ao pacote: `silence` → `videomotion.DetectSilenceAndCut` (entrada: áudio decodificado em frames), `punch` → `energy.go`, `assets`/`preview` → `cache.go`, `qasheet.go`, `bundle` → `bundle.go`, `fcpxml.go`.
2. Fazer o `run` encadear os cinco, como o DAG.
3. Gravar saídas com o formato dos tipos de `internal/videomotion/types.go`.
4. Teste de golden com um WAV de 3 s (fixture) em `internal/cli`. Verificar com `go test ./internal/cli ./internal/videomotion`.

---

### G03 • CRÍTICO • O processo aborta antes do n01: `input.mp4` e a spec não existem

O gap encontrado: o n01 tem `context_in = [docs/specs/2026-11-07_SPEC_VIDEO_MOTION_PROCESSO.md]`. O arquivo não existe e não há ancestral. O comando também lê `input.mp4`, que não existe.

Onde está: `pipeline.dag.json` nó `n01_silence_clock`; `internal/runner/runner.go:129`; `internal/dag/provenance.go:26-30`; `video_motion.go:67-70` (`os.Stat` de `--input`).

Evidência real:
- `ls docs/specs | grep -i motion` → `2026-11-09_SPEC_AI_MOTION_GRAPHICS.md`, `2026-11-30_SPEC_APROVADA_MOTION_STYLE.md`. Não há `2026-11-07_SPEC_VIDEO_MOTION_PROCESSO.md`.
- `provenance.go:26-30`: arquivo ausente e sem ancestral → erro `arquivo fantasma`.
- `input.mp4` na raiz: ausente. O nó não recebe a mídia por variável.

Como interfere no resultado final: `legoloop exec legoloop-video-motion` não parte. O usuário da SKILL também não tem como informar o vídeo (a SKILL fala em `run <input_media>`, o DAG fixa `input.mp4`).

Como eliminar, passo a passo:
1. Trocar a spec por um arquivo existente ou removê-la do `context_in`.
2. Parametrizar a mídia: `--input ${MIDIA}` (o motor expande `Vars` nos argumentos) e documentar `--var MIDIA=...`.
3. Declarar a mídia como `context_in` com caminho real.
4. Verificação: `legoloop exec legoloop-video-motion --var MIDIA=<arquivo>` em projeto descartável.

---

### G04 • ALTO • Script com exit ≠ 0 é aprovado quando o gate é `file_exists`

O gap encontrado: defeito do motor que apaga os três gaps acima. O motor grava o stdout (mesmo vazio) como artefato e depois avalia o gate sem olhar o exit code.

Onde está: `internal/orchestrix/backends.go:243-266`; `internal/runner/runner.go:387-410,506-520`; `retry.go:34`.

Evidência real: `exp1` (scratchpad): `"status": "passed", "exit_code": 2880417800`, `saida.txt` com 0 byte, nota `andon_cord: ... %!w(<nil>)`. `exp2`: comando inexistente → `{"ok":true,... "exit_code":2}`.

Como interfere no resultado final: os nós n04, n05 e n06 (subcomandos inexistentes) seriam marcados como `passed`.

Como eliminar, passo a passo: 1. `execNode` reprova exit ≠ 0 sem erro de execução. 2. `runScript` não grava stdout se `code != 0`. 3. Nos DAGs, usar `file_exists(...) && exit_code == 0`. 4. Repetir `exp1` e `exp2`.

---

### G05 • ALTO • Artefatos declarados como pasta não podem ser promovidos pelo nó isolado

O gap encontrado: n03 (`scratch/videomotion/assets`) e n05 (`scratch/videomotion/tickets`) declaram uma pasta como `output.artifact`. Os nós são `isolated`, e `promoteArtifact` recusa pasta. Além disso o subcomando `assets` grava um ARQUIVO JSON nesse mesmo caminho (`--out`).

Onde está: `pipeline.dag.json` nós n03 e n05; `internal/runner/isolated.go:319-331`; `video_motion.go:86-101`.

Evidência real: `isolated.go:327-329`: `if info.IsDir() { return fmt.Errorf("artefato declarado %q é um diretório, esperado arquivo", artifactRel) }`. O gate `file_exists('scratch/videomotion/assets')` também depende de como `file_exists` trata pastas (`internal/gate`; H2).

Como interfere no resultado final: mesmo com os subcomandos reais, o n03 e o n05 falham na promoção; os nós seguintes não recebem o resultado.

Como eliminar, passo a passo: 1. Declarar um arquivo-manifesto (`assets_manifest.json`, como a SKILL descreve) como `output.artifact` e deixar a pasta em `context_out`. 2. Fazer o `assets` gravar o manifesto e os arquivos de ativos numa pasta irmã. 3. Teste de promoção. 4. `go test ./internal/runner`.

---

### G06 • MÉDIO • SKILL e DAG descrevem processos diferentes

O gap encontrado: a SKILL declara `artifact: dist/<job_id>/bundle_manifest.json`, saídas `punched_words.json`, `assets_manifest.json`, `qa_sheet.jpg`, `bundle` e `timeline.fcpxml`, e um Stop-Gate visual obrigatório antes da exportação. O DAG termina em `dist/motion_render.mp4`, não tem `preview`, `bundle` nem Stop-Gate. A SKILL também manda rodar `legoloop run processos/video-motion/processo.dag.json`, caminho que não existe.

Onde está: `skills/legoloop-video-motion/SKILL.md` (front matter e seções 1 a 4); `pipeline.dag.json`.

Evidência real: `ls processos | grep video-motion` → `legoloop-video-motion` (sem `video-motion`); `jq '.nodes[].id'` → `n01_silence_clock` a `n06_multi_aspect_render`. A regra "NUNCA realizar a exportação final sem passar pelo Stop-Gate visual" não tem nó correspondente.

Como interfere no resultado final: a proteção prometida (QA humano, -14 LUFS, +40 ms) não existe no fluxo.

Como eliminar, passo a passo: 1. Alinhar o DAG à SKILL: `preview` → `stop_gate` com `prompt(...)` → `bundle`. 2. Corrigir `artifact`/`gate` e os comandos da SKILL. 3. Verificar com `legoloop validate`.

---

### G07 • MÉDIO • `status: COMPLETED` sem execução e sem anticorpos

O gap encontrado: todos os nós estão `COMPLETED`; `memoria_execucao.json` tem `etapa_atual: ""` (2026-11-14); `anticorpos.json` tem 0 itens. Os erros G01 a G05 não estão registrados.

Onde está: `pipeline.dag.json`; `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `jq` → 6 vezes `COMPLETED`; `cat anticorpos.json` → `"dominio": []`.

Como interfere no resultado final: Studio e `progresso` mostram trabalho que não ocorreu.

Como eliminar, passo a passo: 1. Voltar a `PENDING`. 2. Registrar anticorpos (comando inexistente aprovado, stub). 3. `legoloop progresso`.

---

### G08 • BAIXO • Triagem com comando inexistente

O gap encontrado: `triagem.json` tem `comandos_cli: ["legoloop legoloop-video-motion", "/legoloop-legoloop-video-motion"]`, `artefatos_ativos: null` e `pontos_entrada: ["cli","chat","studio"]`. O verbo real é `video-motion` e o comando de execução é `legoloop exec legoloop-video-motion`.

Onde está: `triagem.json`.

Evidência real: `jq` em `triagem.json`; `legoloop legoloop-video-motion` não é chave de `mapaComandos` (`cli.go:160-190`).

Como interfere no resultado final: a triagem determinística aponta para comando que não existe.

Como eliminar, passo a passo: 1. Trocar por `legoloop video-motion` e `/legoloop-video-motion`. 2. Preencher `artefatos_ativos`. 3. `legoloop validate`.

---

### G09 • MÉDIO • A rota declarada em `upstream_signatures` não existe

O gap encontrado: `upstream_signatures.route` aponta para `docs/routes/2026-11-07_ROUTE_VIDEO_MOTION_PROCESSO.json`. O arquivo não existe, e a spec e a rota formam a cadeia INTENT, SPEC, PLAN, ROUTE do processo.

Onde está: `pipeline.dag.json` campo `upstream_signatures.route`.

Evidência real: `ls docs/routes | grep -i MOTION` → só `2026-11-09_ROUTE_AI_MOTION_GRAPHICS.json`. Junto com G03 (spec ausente), a cadeia de origem do processo está quebrada.

Como interfere no resultado final: não há como auditar a origem do DAG; ferramentas que verificam assinaturas falham ou ignoram.

Como eliminar, passo a passo: 1. Recriar a rota e a spec datadas (padrão `YYYY-MM-DD_TIPO_TEMA`) ou apontar para os arquivos reais. 2. Recalcular as assinaturas. 3. Verificar com `ls` e `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • `video-motion run` como orquestrador real

Qual é a melhoria: fazer `run` chamar as etapas em Go, em processo único, com os tipos de `internal/videomotion/types.go`.
Onde deve ser implementada: `internal/cli/video_motion.go`.
Como vai interferir no resultado final: um comando, sem 6 isolamentos de worktree.
Plano passo a passo: 1. Extrair cada etapa para função. 2. Encadear. 3. Teste de golden de 3 s.

### M02 • Golden fixture de 3 s com `ffprobe` no gate

Qual é a melhoria: gate final que mede LUFS (-14), duração e proporção com `ffprobe` e `scripts/verificar_video.py`.
Onde deve ser implementada: nó final e `testdata/`.
Como vai interferir no resultado final: as regras de anticorpo viram checagem.
Plano passo a passo: 1. Criar fixture. 2. Expor verificador. 3. Gate.

### M03 • Teste de contrato SKILL ↔ DAG

Qual é a melhoria: teste que compara `artifact` e nós da SKILL com o DAG.
Onde deve ser implementada: `internal/skills` ou `internal/artefato`.
Como vai interferir no resultado final: G06 deixa de reaparecer.
Plano passo a passo: 1. Ler front matter. 2. Comparar com `pipeline.dag.json`. 3. Falhar na divergência.

## 4. Hipóteses a verificar

- H1: `DetectSilenceAndCut` entrega os tempos esperados com WAV real. Prova: `go test ./internal/videomotion -run Silence`.
- H2: `file_exists` aceita pasta. Prova: ler o nó `file_exists` em `internal/gate/` e testar com pasta.
- H3: Anton e shaders locais estão disponíveis. Prova: `ls` das fontes e do bundle de render.

Verificado e sem gap: `legoloop validate` aprova; `internal/videomotion` tem testes para silence, energy, kinetic, glass, bundle e fcpxml.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `typography`, `glass`, `render` não existem | `video_motion.go:32`; `pipeline.dag.json` n04 a n06 |
| G02 | CRÍTICO | Subcomandos são stubs; código real não ligado | `video_motion.go:58-155` |
| G03 | CRÍTICO | Spec e `input.mp4` inexistentes (proveniência) | `pipeline.dag.json` n01; `provenance.go:30` |
| G04 | ALTO | Script com exit ≠ 0 aprovado | `backends.go:261`; `runner.go:387,506` |
| G05 | ALTO | Artefatos-pasta não promovíveis | `isolated.go:327`; n03, n05 |
| G06 | MÉDIO | SKILL e DAG divergem | `SKILL.md`; `pipeline.dag.json` |
| G07 | MÉDIO | `COMPLETED` sem execução; sem anticorpos | `pipeline.dag.json` |
| G08 | BAIXO | Triagem com comando inexistente | `triagem.json` |
| G09 | MÉDIO | Rota de `upstream_signatures` inexistente | `pipeline.dag.json` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
