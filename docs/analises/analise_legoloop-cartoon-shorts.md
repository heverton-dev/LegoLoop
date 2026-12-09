# Análise • processo `legoloop-cartoon-shorts`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-cartoon-shorts/`: `pipeline.dag.json` (3 nós), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`, `fixture_3s.mp4` (inspecionado com `ffprobe`). Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-cartoon-shorts/SKILL.md` e `comandos/legoloop-legoloop-cartoon-shorts.md`.
- Código: `internal/cli/cartoon_shorts.go` (inteiro), `internal/videorea/cartoon_render.go` (`GenerateCartoonFixture3s`), `script_engine.go` (`BuildCartoonScript`), `tts_edge.go`, e os testes `cartoon_render_test.go`, `script_engine_test.go`, `tts_edge_test.go`.
- Motor: `internal/orchestrix/unit_run.go` (`runUnitTask`, `unitAttempt`, `writeReportIfMissing`, `unitCommand`), `internal/runner/runner.go`, `internal/dag/provenance.go`.
- Pasta de trabalho `docs/videorea/legoloop-cartoon-shorts/`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-cartoon-shorts/pipeline.dag.json` → `✓ ... sem ciclos`, 3 camadas.
- `ffprobe -show_entries stream=codec_name,width,height,duration processos/legoloop-cartoon-shorts/fixture_3s.mp4` → `h264 1080x1920 3.000000` e `aac 3.000000`.
- `ls -R docs/videorea/legoloop-cartoon-shorts` → só `scratch/kit_descompactado/cartoon-short-kit/{engine,example/soldier,tools}`, todos vazios.
- `grep -rn 'three\|Three' --include=*.go internal/videorea` → apenas uma regex em `forensics.go:85`.
- `go test -count=1 ./internal/videorea` → `ok` (11,8 s).
- `ls docs/specs/2026-11-09_SPEC_LEGOLOOP_CARTOON_SHORTS.md` e a rota `docs/routes/2026-11-09_ROUTE_LEGOLOOP_CARTOON_SHORTS.json` → existem.

Limite honesto: não rodei `legoloop cartoon-shorts` sem `--dry-run` (gravaria MP4) nem o DAG (exige `--allow-unit-no` e LLM). A conclusão sobre o comportamento sai do código lido e do `ffprobe` do fixture. As 3 assinaturas `upstream_signatures` (`intent`, `spec`, `plan`) são hashes e não foram conferidas.

## 1. Como o processo funciona hoje (resumo)

DAG de 3 nós do tipo `unit_no`, sequenciais, sem `execution.mode`:
- `n01_script_engine`: `command: go test -count=1 -run TestBuildCartoonScript ./internal/videorea/...` → artefato `docs/videorea/legoloop-cartoon-shorts/scratch/script.json`.
- `n02_edge_tts`: `go test ... -run TestSynthesizeEdgeTTS ...` → `.../scratch/voice.mp3`.
- `n03_threejs_render`: `go test ... -run TestRenderCartoonScenes ...` → `.../processo/fixture_3s.mp4`.

Um nó `unit_no` é um worker LLM com ferramentas de arquivo, rodando numa worktree git, seguido do `command` como verificação e do gate (`internal/orchestrix/unit_run.go:79-108,111-170`). Ele exige `--allow-unit-no`.

Por fora do DAG existe o comando `legoloop cartoon-shorts --theme ...` (`cmdCartoonShorts`), que a SKILL apresenta como execução completa.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • `legoloop cartoon-shorts` ignora tema, duração e voz e entrega um clipe verde mudo de 3 s

O gap encontrado: sem `--dry-run`, `executeCartoonShortsRun` só chama `GenerateCartoonFixture3s(outPath)`. Essa função roda `ffmpeg` com `color=c=0x16a34a:s=1080x1920:r=30:d=3` e `anullsrc`. O objeto `req` (tema, duração, voz) é só impresso.

Onde está: `internal/cli/cartoon_shorts.go:47-67` (`executeCartoonShortsRun`); `internal/videorea/cartoon_render.go:245-267` (`GenerateCartoonFixture3s`).

Evidência real:
- `cartoon_shorts.go`: comentário `// Fallback e geração determinística da mídia` seguido de `videorea.GenerateCartoonFixture3s(outPath)`; `req` não é passado a nenhuma função de roteiro, TTS ou render.
- `cartoon_render.go:257-261`: `-f lavfi -i color=c=0x16a34a:s=1080x1920:r=30:d=3 -f lavfi -i anullsrc=r=44100:cl=stereo:d=3 -c:v libx264 -c:a aac`.
- `ffprobe` do fixture do processo: `h264 1080x1920 3.000000` + `aac 3.000000` (uma cor só, sem voz).
- A SKILL promete personagens bean-head, Three.js, Edge-TTS, trilha a -6 dB e 20 a 30 s.

Como interfere no resultado final: o usuário recebe, a cada tema, o mesmo vídeo verde silencioso de 3 s e a mensagem `[OK] Vídeo Cartoon Short gerado`. Isso é um stub (Zero Stubs).

Como eliminar, passo a passo:
1. Encadear em `executeCartoonShortsRun` o que já existe: `BuildCartoonScript(ctx, tema, brain)` (`script_engine.go:65`), `SynthesizeEdgeTTS` (`tts_edge.go:28`) e `RenderCartoonScenes` (`cartoon_render.go`).
2. Passar `req.DurationSec` e `req.Voice` adiante e validar o limite de 60 s.
3. Gravar `script.json`, `voice.mp3` e `short_final.mp4` nos caminhos da SKILL.
4. Teste de golden com `brain` e executor falsos. Verificar com `go test ./internal/cli ./internal/videorea`.

---

### G02 • CRÍTICO • O DAG executa testes unitários como se fossem as etapas; os artefatos viram um relatório JSON

O gap encontrado: os 3 nós rodam `go test -run Test...` como `command`. Os testes usam executores falsos (`tts_edge_test.go` valida a linha de comando, não gera áudio). Quando o artefato declarado não existe, o motor grava um relatório `unitReport` nesse caminho.

Onde está: `pipeline.dag.json` nós n01, n02, n03 (`type: unit_no`, `command: go test ...`); `internal/orchestrix/unit_run.go:107,253-273` (`writeReportIfMissing`); `internal/orchestrix/unit_run.go:276-280` (`unitCommand`).

Evidência real:
- `unit_run.go:107`: `return res, writeReportIfMissing(main, n.Output.Artifact, report, true)`; `:253-273`: se o artefato não existe, grava `json.MarshalIndent(report, ...)` nele.
- `go test -run TestSynthesizeEdgeTTS` (`tts_edge_test.go:33`, `ComandoExecutadoCorretamente`) usa um executor de teste; não chama `edge_tts`.
- O gate dos nós é `file_exists(...voice.mp3)` e `file_exists(...fixture_3s.mp4)`: um relatório JSON com extensão `.mp3`/`.mp4` satisfaz.

Como interfere no resultado final: o processo pode terminar "aprovado" sem nenhuma voz ou vídeo reais. O nó ainda consome tokens de LLM (worker com ferramentas) para um resultado que um teste unitário nunca produz.

Como eliminar, passo a passo:
1. Trocar os nós por `type: script` chamando comandos reais (G01): `legoloop cartoon-shorts roteiro|voz|render`.
2. Reservar `unit_no` para etapas de construção de código, não para produção de mídia.
3. Gate com `ffprobe` (duração, resolução, fps) e `exit_code == 0`.
4. Verificação: `legoloop validate` e uma execução de teste num projeto descartável.

---

### G03 • CRÍTICO • Three.js, personagens, trilha -6 dB e LUFS não existem; o kit de motor está vazio

O gap encontrado: a SKILL e o nó `n03_threejs_render` prometem cena 2D bean-head em mundo 3D Three.js r160, trilha a -6 dB (Gated RMS) e -14 LUFS. O código não tem Three.js; o kit baixado está com todas as pastas vazias.

Onde está: `skills/legoloop-cartoon-shorts/SKILL.md` (descrição, seções 1 e 2); `pipeline.dag.json` nó `n03_threejs_render`; `docs/videorea/legoloop-cartoon-shorts/scratch/kit_descompactado/cartoon-short-kit/`.

Evidência real:
- `grep -rn 'three\|Three' --include=*.go internal/videorea` → só `forensics.go:85` (regex de texto, "step three").
- `ls -R docs/videorea/legoloop-cartoon-shorts` → `engine`, `example/soldier`, `tools`: vazios.
- `RenderCartoonScenes` (`cartoon_render.go`) monta áudio e imagens por `ffmpeg`; não há renderizador de personagens.

Como interfere no resultado final: mesmo corrigindo o G01, o vídeo não terá personagens nem mundo 3D; a SKILL cria expectativa que o código não cumpre.

Como eliminar, passo a passo: 1. Decidir o motor visual: trazer o kit (`engine`, `example`, `tools`) ou reaproveitar `motion` (Remotion). 2. Implementar o render e teste de golden. 3. Medir loudness com `internal/video/render/mix.go`/`loudness.go`. 4. Enquanto não existir, reduzir o contrato da SKILL ao que o código faz.

---

### G04 • ALTO • SKILL, DAG e CLI apontam para artefatos diferentes

O gap encontrado: três nomes para o produto final e três caminhos de execução:
- SKILL: `artifact: docs/videorea/legoloop-cartoon-shorts/scratch/short_final.mp4`, `gate: exit_code == 0`.
- CLI: saída padrão `docs/videorea/legoloop-cartoon-shorts/scratch/short.mp4` (`cartoon_shorts.go`).
- DAG: `docs/videorea/legoloop-cartoon-shorts/processo/fixture_3s.mp4`; o fixture real está em `processos/legoloop-cartoon-shorts/fixture_3s.mp4` (não no caminho do DAG).

A SKILL manda também `legoloop run processos/legoloop-cartoon-shorts/processo.dag.json`, caminho que não existe (o arquivo é `pipeline.dag.json`), e a numeração das seções pula o número 4.

Onde está: `SKILL.md`; `pipeline.dag.json` n03; `internal/cli/cartoon_shorts.go`.

Evidência real: `ls processos/legoloop-cartoon-shorts` → `fixture_3s.mp4`, `pipeline.dag.json` (sem `processo.dag.json`); `ls docs/videorea/legoloop-cartoon-shorts` → não há pasta `processo/`.

Como interfere no resultado final: quem segue a SKILL procura `short_final.mp4`; a CLI grava `short.mp4`; o DAG exige outro arquivo. Nenhum bate com o outro.

Como eliminar, passo a passo: 1. Escolher um nome final único (`short_final.mp4`) e usar em SKILL, CLI e DAG. 2. Corrigir o comando `legoloop run` da SKILL. 3. Teste que compara `artifact` da SKILL com o DAG e o padrão `--out` da CLI. 4. `legoloop validate`.

---

### G05 • MÉDIO • `--dry-run` anuncia "Contrato validado" sem validar nada

O gap encontrado: com `--dry-run` o comando só imprime `[DRY-RUN] Contrato validado com sucesso. Nenhuma mídia gerada.` e retorna 0. Não valida duração, voz, dependências nem chama o plano de roteiro.

Onde está: `internal/cli/cartoon_shorts.go:50-54`.

Evidência real: `cartoon_shorts.go`: `if dryRun { fmt.Fprintf(d.Stdout, "[DRY-RUN] Contrato validado com sucesso..."); return 0 }`. A SKILL descreve o modo como "apenas valida o plano de roteiro".

Como interfere no resultado final: aprovação falsa; `--duration 9999` ou `--voice invalida` passam.

Como eliminar, passo a passo: 1. Validar `--duration` (1 a 60), voz e `ffmpeg`/`edge_tts` no PATH. 2. Rodar `BuildCartoonScript` com `brain` quando houver provedor. 3. Teste para valores inválidos. 4. `go test ./internal/cli`.

---

### G06 • MÉDIO • `COMPLETED` sem execução, memória vazia, anticorpos zerados

O gap encontrado: os 3 nós estão `COMPLETED`; `memoria_execucao.json` tem `etapa_atual: ""` (2026-11-14); `anticorpos.json` tem 0 itens. Os artefatos não existem.

Onde está: `pipeline.dag.json`; `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `jq` → 3 vezes `COMPLETED`; `cat anticorpos.json` → `"dominio": []`; `ls docs/videorea/legoloop-cartoon-shorts/scratch` → só `kit_descompactado`.

Como interfere no resultado final: Studio e `progresso` mostram etapas concluídas que nunca produziram nada.

Como eliminar, passo a passo: 1. Voltar `status` a `PENDING`. 2. Registrar anticorpos para G01 a G03. 3. `legoloop progresso`.

---

### G07 • BAIXO • Triagem com comando inexistente

O gap encontrado: `triagem.json` tem `comandos_cli: ["legoloop legoloop-cartoon-shorts", "/legoloop-legoloop-cartoon-shorts"]`, `artefatos_ativos: null`, `pontos_entrada: ["cli","chat","studio"]`. O mapa de verbos tem `cartoon-shorts` e `legoloop-cartoon-shorts` (`cli.go:167`), mas a triagem não cita `legoloop cartoon-shorts --theme`.

Onde está: `triagem.json`; `internal/cli/cli.go:167`.

Evidência real: `jq` em `triagem.json`.

Como interfere no resultado final: a triagem determinística não conhece o comando real.

Como eliminar, passo a passo: 1. Trocar por `legoloop cartoon-shorts` e `/legoloop-cartoon-shorts`. 2. Preencher `artefatos_ativos`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Orquestrador único `cartoon-shorts` em Go

Qual é a melhoria: `executeCartoonShortsRun` encadeia roteiro, voz, render e mux, grava os três artefatos e imprime o caminho real.
Onde deve ser implementada: `internal/cli/cartoon_shorts.go`.
Como vai interferir no resultado final: o comando entrega o que a SKILL promete.
Plano passo a passo: 1. Chamar `BuildCartoonScript`. 2. Chamar `SynthesizeEdgeTTS`. 3. Chamar `RenderCartoonScenes`. 4. Teste de golden.

### M02 • Gate de mídia com `ffprobe`

Qual é a melhoria: gate que mede resolução, fps, duração entre 20 e 60 s e presença de áudio.
Onde deve ser implementada: DAG final e `scripts/verificar_video.py`.
Como vai interferir no resultado final: um vídeo de cor única e 3 s deixa de passar.
Plano passo a passo: 1. Expor o verificador. 2. Gate no nó final. 3. Teste com o fixture verde (deve reprovar).

### M03 • Remover o fixture binário da pasta do processo ou marcá-lo como golden

Qual é a melhoria: mover `fixture_3s.mp4` para `testdata/` com teste que o gera, ou documentá-lo.
Onde deve ser implementada: `processos/legoloop-cartoon-shorts/`, `testdata/`.
Como vai interferir no resultado final: não confundir fixture com produto.
Plano passo a passo: 1. Criar teste golden. 2. Mover. 3. Ajustar o DAG.

## 4. Hipóteses a verificar

- H1: o `edge_tts` do Python está instalado. Prova: `python -m edge_tts --list-voices` com `timeout 20s`.
- H2: `unit_no` com `command: go test` falha quando o teste passa mas nenhum artefato nasce. Prova: rodar o n01 com `--allow-unit-no` num projeto descartável e ler o arquivo `script.json` gerado.
- H3: o `brain` produz roteiro com 3,7 palavras/s e gancho/twist. Prova: `go test -run TestBuildCartoonScript` com provedor real (`legoloop doctor` antes).

Verificado e sem gap: `legoloop validate` aprova; `go test ./internal/videorea` passa; a spec e a rota do processo existem; os verbos `cartoon-shorts` e `legoloop-cartoon-shorts` estão no mapa de comandos (`cli.go:167`).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | CLI ignora tema/duração/voz; entrega clipe verde mudo | `cartoon_shorts.go:47`; `cartoon_render.go:245` |
| G02 | CRÍTICO | DAG roda `go test` e grava relatório JSON como mídia | `pipeline.dag.json`; `unit_run.go:107,253` |
| G03 | CRÍTICO | Three.js, personagens, -6 dB e LUFS não existem; kit vazio | `SKILL.md`; `scratch/kit_descompactado` |
| G04 | ALTO | Três nomes de saída e caminhos divergentes | `SKILL.md`; `pipeline.dag.json`; `cartoon_shorts.go` |
| G05 | MÉDIO | `--dry-run` não valida | `cartoon_shorts.go:50` |
| G06 | MÉDIO | `COMPLETED` sem execução | `pipeline.dag.json` |
| G07 | BAIXO | Triagem com comando inexistente | `triagem.json` |

Contagem: CRÍTICO 3 • ALTO 1 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
