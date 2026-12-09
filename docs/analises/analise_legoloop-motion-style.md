# Análise • processo `legoloop-motion-style`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório).

## 0. Escopo, método e limites

Lido: `processos/legoloop-motion-style/` (`pipeline.dag.json` 4 nós, `triagem.json`, `anticorpos.json` 5 itens, `ANTICORPOS.md`, `memoria_execucao.json`), `skills/legoloop-motion-style/SKILL.md` e `comandos/`.
Código: `internal/cli/motion_style.go`, `internal/motion/engine.go` (`Process`, `executeProcesso`, `runAuditCycle`, `renderVideo`, `DefaultVisualAuditor`), `brand.go` (`ParseAndApplyBrand`, `validateSource`), `style.go` (`ParseStyleDecode`), `types.go`.
Motor: `internal/orchestrix/backends.go` (`runScript`, `expandArgs`), `internal/runner/retry.go`, `runner.go`, `isolated.go`.

Comandos reais executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-motion-style/pipeline.dag.json` → `✓ ... sem ciclos`, 4 camadas.
- `go test -count=1 ./internal/motion/...` → `ok` (0,689 s).
- `grep` dos testes citados nos anticorpos: `TestEngineNaoGravaMP4Placeholder`, `TestRenderRootTSXRegistraRoot`, `TestCompositionImportaFonteComNomeLimpo` existem em `internal/motion/engine_test.go:172,192,212`.
- Experimento `exp1` (scratchpad): script com exit ≠ 0 e gate `file_exists` passa.

Limite: não rodei `legoloop motion-style` (exige `npm install`, `npx remotion render`, rede). Assinaturas de `upstream_signatures` são caminhos e existem (verificado com `ls`).

## 1. Como o processo funciona hoje (resumo)

4 nós `script`, `isolated`, `routing.mode: manual`, `limits.max_attempts: 1`, timeouts 120/120/300/300 s. Os 4 nós rodam o MESMO verbo `legoloop motion-style --source $SOURCE [--brand $BRAND] --style ${DATA}_STYLE_${TEMA}.json [--script $SCRIPT] --out $OUT --json` (n01 sem `--brand`/`--script`). Gate de todos: `exit_code == 0`. Artefatos: `${DATA}_STYLE_${TEMA}.json`, `${DATA}_SCENE_PLAN_${TEMA}.json`, `${DATA}_AUDIO_MUSIC_${TEMA}.wav` (+ `SFX`), `${DATA}_MOTION_RECEIPT_${TEMA}.json`.
A CLI faz tudo numa chamada: valida entrada, aplica marca, monta o plano de cenas, gera stems de áudio, gera o bundle Remotion, audita e renderiza `output.mp4` (`engine.go:178-233`).
É chamado como subprocesso por `legoloop-video-explicativo` n05 e `legoloop-motion-audit` usa a mesma biblioteca.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Os 4 nós executam o pipeline inteiro; os artefatos declarados são o stdout da CLI com nome de outro tipo

O gap encontrado: o motor chama `Process` uma vez e nada separa etapas. Os arquivos que a CLI grava (`scene-plan.json`, `audio/music.wav`, `audio/sfx.wav`, `output.mp4`) não têm os nomes do DAG. Como o artefato não existe, `runScript` grava o stdout (JSON de `MotionOutput`) em `${DATA}_STYLE_${TEMA}.json`, `..._SCENE_PLAN_...json`, `..._AUDIO_MUSIC_...wav` e `..._MOTION_RECEIPT_...json`.
Onde está: `pipeline.dag.json` n01 a n04; `internal/cli/motion_style.go:21-36`; `internal/motion/engine.go:197-233,306-318`; `internal/orchestrix/backends.go:261`.
Evidência real: `engine.go:201` grava `scene-plan.json`; `:205` `GenerateAudioStems(outDir, ...)`; `:306` `videoPath := filepath.Join(outDir, "output.mp4")`. `backends.go:261`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }`. Os 4 `command` são idênticos exceto flags de entrada (`jq` nos nós).
Como interfere: n01 e n02 (timeout 120 s) tentam bundle Remotion e render; estouram o tempo. Se passarem, o `WAV` declarado é um JSON de texto, e o vídeo real (`$OUT/output.mp4`) fica no worktree isolado e é apagado (`isolated.go` cleanup); só o artefato declarado é promovido.
Como eliminar: 1. Dividir a CLI em etapas (`decodificar`, `planejar`, `construir`, `auditar`) com artefatos próprios, ou usar `--etapa`. 2. Declarar `output.artifact` com os arquivos reais (`$OUT/scene-plan.json`, `$OUT/audio/music.wav`, `$OUT/output.mp4`). 3. Ajustar timeouts. 4. Teste com `Renderer` falso (`Engine.Renderer` é injetável) e `go test ./internal/motion ./internal/cli`.

---

### G02 • CRÍTICO • "Decodificar estilo" e "auditoria visual multimodal" não existem no código

O gap encontrado: (a) `--source` só é validado (existe/URL) e copiado para o JSON de saída; nada analisa o vídeo (ritmo, transições). (b) `DefaultVisualAuditor` confere se 3 arquivos existem e se os 2 WAV têm 48 kHz; soma 2,5+2,5+2,0+1,5+1,5 = 10 e aprova com nota ≥ 8,0. Nenhum olhar visual.
Onde está: `SKILL.md` seções 2 (n01, n04) e 5; `internal/motion/brand.go:140-188`; `engine.go:121,456-490`.
Evidência real: `grep -n SourcePath internal/motion/*.go` → só `brand.go:157`, `engine.go:48,121`, `types.go` (atribuição e cópia). `engine.go:457`: comentário "verifica integridade estrutural do bundle Remotion e dos stems WAV 48kHz"; pontos por `os.Stat(...).Size() > 0`.
Como interfere: o `VisualScore >= 8.0` do recibo atesta presença de arquivos, não qualidade. O "estilo recriado" vem só do `BRAND.md` e do roteiro, não do vídeo de referência.
Como eliminar: 1. Implementar a extração de estilo (ffprobe + detecção de cortes) ou remover o nó n01 e a promessa da SKILL. 2. Renomear o auditor para "integridade" ou implementar auditoria por frames (stills + modelo multimodal). 3. Teste que reprova um bundle bem formado e visualmente quebrado. 4. `go test ./internal/motion`.

---

### G03 • ALTO • Variáveis `$SOURCE`, `$BRAND`, `$SCRIPT`, `$OUT` sem declaração; `--style` do n01 aponta para arquivo que ele mesmo deveria gerar

O gap encontrado: `expandArgs` troca `$X` por `Vars` ou ambiente; sem `--var`, vira vazio e `--source ""` falha (`ErrInvalidInput`). A SKILL só documenta o uso direto. No n01, `--style ${DATA}_STYLE_${TEMA}.json` é entrada que não existe.
Onde está: `pipeline.dag.json` (`command`); `backends.go:284-295`; `style.go:36-57`; `SKILL.md` seção 2.
Evidência real: `ParseStyleDecode` devolve `os.ReadFile` erro quando o caminho é informado e o arquivo não existe (`style.go:43-46`). O n01 não tem `context_in`.
Como interfere: n01 falha por arquivo de estilo ausente (gate `exit_code == 0` reprova corretamente, mas o processo não parte). Quem segue a SKILL não sabe passar `--var SOURCE=... --var OUT=...`.
Como eliminar: 1. Documentar `legoloop exec legoloop-motion-style --var SOURCE=... --var BRAND=... --var OUT=... --var TEMA=... --var DATA=...`. 2. Tirar `--style` do n01 (estilo é saída). 3. Pré-voo de variáveis. 4. `legoloop validate` e execução de teste.

---

### G04 • MÉDIO • `max_attempts: 1` declarado, motor executa 2 vezes (renderização duplicada)

O gap encontrado: todos os nós declaram `limits.max_attempts: 1`; `MaxNodeRetries = 2`.
Onde está: `pipeline.dag.json`; `internal/runner/retry.go:11,19-35`.
Evidência real: `grep -rn 'MaxAttempts\|max_attempts' --include=*.go internal` (sem testes) → nenhum uso; experimento `exp1`: `limite de 2 tentativas esgotado`.
Como interfere: um render Remotion falho roda duas vezes (custo e tempo, `npm install` repetido).
Como eliminar: 1. Ler `n.Limits.MaxAttempts` em `ExecuteWithAndon`. 2. Teste em `internal/runner`. 3. `go test ./internal/runner`.

---

### G05 • MÉDIO • Anticorpos: um fora de domínio e nenhum aplicado pelo motor

O gap encontrado: o 5º anticorpo (`manifestos 5 por 5 em schema legado`, pacote `processos`) não é de motion. O motor só injeta anticorpos em nós `skill` (`orchestrix.go:156`); este processo só tem `script`.
Onde está: `anticorpos.json`; `ANTICORPOS.md`; `orchestrix.go:154-158`.
Evidência real: `cat anticorpos.json` (5 itens, o último com `"pacote": "processos"`); `grep -n InjectPreventiveContext internal/orchestrix/*.go` → `orchestrix.go:29,156`. Os antídotos 1, 2, 3 e 4 têm código e teste (verificados: `ErrMaxRoundsExceeded` em `types.go:65`, `engine_test.go:172,192,212`).
Como interfere: lições valem como regressão de teste, não como prevenção em execução.
Como eliminar: 1. Mover o 5º anticorpo para o processo certo. 2. Manter os demais ligados a testes. 3. `legoloop anticorpos`.

---

### G06 • BAIXO • Triagem e memória

O gap encontrado: `triagem.json` tem `artefatos_ativos: []` e `pontos_entrada: [cli, chat, studio]`; `memoria_execucao.json` vazio (`sessoes: {}`); não existe `.studio.json`. A SKILL manda `go run ./tools/taxlinter skills/legoloop-motion-style`.
Onde está: arquivos citados.
Evidência real: `jq` em `triagem.json`; `ls tools/taxlinter` → `exceptions.go`, `linter_test.go` (existe).
Como interfere: ruído.
Como eliminar: 1. Preencher `artefatos_ativos`. 2. Conferir `tools/taxlinter`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Etapas como subcomandos de `motion-style`

Qual é a melhoria: `motion-style decodificar|planejar|construir|auditar`, cada um com `--out` e artefato próprio.
Onde: `internal/cli/motion_style.go`, `internal/motion/engine.go`.
Como interfere: nós fazem só o que o nome diz; retry barato.
Plano: 1. Extrair `executeProcesso` em funções. 2. Registrar subcomandos. 3. Atualizar DAG. 4. Testes.

### M02 • Auditor visual real com stills

Qual é a melhoria: renderizar 3 stills com Remotion (`remotion still`) e medir contraste, safe zone e texto cortado antes de dar nota.
Onde: `internal/motion/engine.go` (`Auditor` já é injetável).
Como interfere: `VisualScore` passa a refletir o visual.
Plano: 1. Implementar `Auditor`. 2. Teste golden. 3. Substituir o padrão.

### M03 • Pré-voo de Node, Remotion e rede

Qual é a melhoria: conferir `node`, `npx`, pacotes e fontes antes de n03.
Onde: `internal/prevoo`.
Como interfere: falha rápida.
Plano: 1. Requisitos. 2. Detector. 3. Gate.

## 4. Hipóteses a verificar

- H1: `npx remotion render` funciona offline neste host. Prova: `legoloop motion-style` com fixture curta e `timeout 300s`.
- H2: `limits.max_attempts` ausente de uso gera 2 execuções. Prova: DAG de teste com `max_attempts: 1` e comando que conta execuções.
- H3: o vídeo `$OUT/output.mp4` é perdido no nó isolado. Prova: executar n03 em projeto descartável e `ls $OUT`.

Verificado e sem gap: `legoloop validate` aprova; gates `exit_code == 0` estão corretos para scripts; `go test ./internal/motion` passa; as 4 `upstream_signatures` existem; `routing.mode: manual` coerente com ausência de LLM.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | 4 nós = pipeline inteiro; artefatos são stdout | `pipeline.dag.json`; `engine.go:197`; `backends.go:261` |
| G02 | CRÍTICO | Decodificação e auditoria "visual" não existem | `brand.go:140`; `engine.go:456` |
| G03 | ALTO | Variáveis sem declaração; `--style` do n01 inexistente | `pipeline.dag.json`; `style.go:43` |
| G04 | MÉDIO | `max_attempts: 1` ignorado | `retry.go:11` |
| G05 | MÉDIO | Anticorpo fora de domínio; não aplicados | `anticorpos.json`; `orchestrix.go:156` |
| G06 | BAIXO | Triagem e memória | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 1 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
