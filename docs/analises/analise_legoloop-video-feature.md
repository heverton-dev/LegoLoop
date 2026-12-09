# Análise • processo `legoloop-video-feature`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-feature/`: `pipeline.dag.json` (3 nós), `legoloop-video-feature.studio.json`, `triagem.json`, `anticorpos.json` (2 itens), `ANTICORPOS.md`, `memoria_execucao.json`.
- `skills/legoloop-video-feature/SKILL.md` e `comandos/legoloop-legoloop-video-feature.md`.
- Código: `internal/cli/video_feature.go`, `internal/videofeature/engine.go`, `runner.go`, `safezone.go`, `viewport.go`, `types.go`.
- Motor: `internal/orchestrix/backends.go` (`runScript`), `internal/runner/runner.go`, `retry.go`, `isolated.go`, `artefatos_vars.go`; `internal/dag/provenance.go`.
- Insumos reais: `docs/video-feature/studio-racha/pix/scratch/2026-11-30_SPEC_FEATURE_PIX.json`, `.gitignore`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-feature/pipeline.dag.json` → `✓ ... sem ciclos`, 3 camadas.
- `git check-ignore -v` em `docs/motion-style/5w1MaQHh-xc/scratch/out` e em `docs/video-feature/studio-racha/pix/scratch/out` → ignorados (`.gitignore:28` e `.gitignore:40`).
- `grep -rn 'ValidateSafeZone('` (sem testes) e `ls` dos 4 documentos de `upstream_signatures` (existem).
- Experimento fora do repositório (scratchpad `exp1`) para o comportamento do motor. O processo NÃO foi executado (exige Edge-TTS, Remotion e ffmpeg reais).

## 1. Como o processo funciona hoje (resumo)

3 nós `script`, sequenciais, `execution.mode: isolated`, gate `exit_code == 0`, `limits.max_attempts: 2`:
- `n01_captura_mobile` (timeout 180 s) → `${DATA}_CAPTURA_${TEMA}.json`.
- `n02_voz_e_timeline_3atos` (180 s) → `${DATA}_TIMELINE_${TEMA}.json`.
- `n03_render_mux_probe_9x16` (420 s) → `${DATA}_RECEIPT_${TEMA}.json`.

Os 3 nós têm o MESMO `command`: `legoloop video-feature --spec ${DATA}_SPEC_FEATURE_${TEMA}.json --json`. A CLI chama `videofeature.Engine.Run` uma vez, e essa chamada faz tudo: valida as capturas, sintetiza voz, monta a timeline, renderiza no Remotion, faz o mux e confere o MP4 (`engine.go:44-57`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Os 3 nós executam o mesmo comando que faz o trabalho inteiro; "captura mobile" não existe no código

O gap encontrado: n01, n02 e n03 chamam `legoloop video-feature` com os mesmos argumentos. O motor não separa etapas. `Engine.Run` só valida PNGs mobile já existentes (`validateStepScreens`); nada captura tela. A captura real é um script Python avulso dentro da pasta `scratch` do projeto-exemplo.

Onde está: `pipeline.dag.json` campo `command` dos 3 nós; `internal/cli/video_feature.go:23-42`; `internal/videofeature/engine.go:44-100`; `docs/video-feature/studio-racha/pix/scratch/capturar_mobile.py`.

Evidência real:
- `jq` nos 3 nós → `command: [legoloop, video-feature, --spec, ${DATA}_SPEC_FEATURE_${TEMA}.json, --json]` repetido.
- `engine.go:44-57`: `Run` chama `resolveAndValidatePaths`, `prepareAudioAndTimeline` e `renderMuxAndVerify` em sequência.
- `ls docs/video-feature/studio-racha/pix/scratch` → `2026-11-30_SPEC_FEATURE_PIX.json`, `capturar_mobile.py`, `gerar_painel.py`, `out`.

Como interfere no resultado final: o n01 (timeout 180 s) já tenta sintetizar voz e renderizar no Remotion, e estoura o tempo; se passar, o n02 e o n03 repetem voz e render (custo ×3). Se o n01 falhar, o `ExecuteWithAndon` roda tudo de novo (`retry.go:19`).

Como eliminar, passo a passo:
1. Dividir o motor em subcomandos (`video-feature capturar|voz|render`) ou em flags `--etapa`, cada um gravando só o seu artefato.
2. Incorporar a captura mobile (`capturar_mobile.py`) como nó `script` real, com `command` próprio.
3. Trocar os `command` dos 3 nós pelas etapas correspondentes.
4. Teste em `internal/videofeature` com `MediaRunner` falso para cada etapa. Verificar com `go test ./internal/videofeature`.

---

### G02 • CRÍTICO • O MP4, a timeline e o recibo reais ficam no worktree isolado e são apagados; o "artefato" promovido é só o texto do stdout

O gap encontrado: o motor escreve em `output_dir` do manifesto (`docs/video-feature/.../scratch/out/`), dentro do diretório isolado do nó. Ao terminar, `promoteArtifact` copia só o artefato declarado e o worktree é removido. O artefato declarado (`${DATA}_RECEIPT_${TEMA}.json`) não é gravado pelo motor, então `runScript` grava o stdout nele.

Onde está: `pipeline.dag.json` (`output.artifact` dos 3 nós); `internal/orchestrix/backends.go:261`; `internal/runner/isolated.go:21-35,70-95,298-317`; `internal/videofeature/engine.go:142,165`.

Evidência real:
- `engine.go:142`: `finalMP4 := filepath.Join(outAbs, fmt.Sprintf("feature-%s-%s.mp4", ...))`; `engine.go:165`: `recPath := filepath.Join(outAbs, "FEATURE_RECEIPT.json")`. Ambos ficam sob `outAbs`.
- `isolated.go:70-95`: `createGitWorktree` usa `git worktree add --detach` e o `cleanup` faz `worktree remove --force` e `RemoveAll`.
- `backends.go:261`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }`.
- A SKILL declara `artifact: docs/video-feature/${TEMA}/scratch/out/${DATA}_RECEIPT_${TEMA}.json`; o DAG declara `${DATA}_RECEIPT_${TEMA}.json` (raiz).

Como interfere no resultado final: o vídeo 9:16 nunca chega ao usuário. O que sobra na raiz é um JSON de stdout que aponta para caminhos do worktree já apagado.

Como eliminar, passo a passo:
1. Declarar como `output.artifact` o MP4 real (`.../feature-<app>-<feature>.mp4`) ou o recibo real (`FEATURE_RECEIPT.json`), com os mesmos caminhos da SKILL.
2. Se o nó continuar isolado, listar todos os artefatos em `context_out` e garantir a promoção (hoje só `output.artifact` é promovido, `runner.go:432-470`).
3. Alinhar o artefato da SKILL e do DAG.
4. Verificação: rodar com manifesto de teste curto e conferir `ls` + `ffprobe` do MP4 na raiz.

---

### G03 • CRÍTICO • O processo aborta na proveniência: o manifesto `${DATA}_SPEC_FEATURE_${TEMA}.json` não existe na raiz

O gap encontrado: n01 declara `context_in = [${DATA}_SPEC_FEATURE_${TEMA}.json]`. Não existe nenhum nó ancestral e o arquivo não está na raiz. O manifesto real fica em `docs/video-feature/<app>/<feature>/scratch/<data>_SPEC_FEATURE_<tema>.json`, e a SKILL cita `.../scratch/manifesto.json`. São três caminhos diferentes.

Onde está: `pipeline.dag.json` nó n01 (`context_in`, `command`); `internal/runner/runner.go:129`; `internal/dag/provenance.go:26-30`; `SKILL.md` seção 2; `.gitignore:40`.

Evidência real:
- `ls *_SPEC_FEATURE_*` na raiz → `No such file or directory`.
- Manifesto real: `docs/video-feature/studio-racha/pix/scratch/2026-11-30_SPEC_FEATURE_PIX.json` (existe).
- `.gitignore:40` ignora `docs/video-feature/**/scratch/`; num worktree git (`createGitWorktree`) esse arquivo não seria copiado, só o `context_in` o traria.

Como interfere no resultado final: `legoloop exec legoloop-video-feature --var TEMA=PIX --var DATA=2026-11-30` na raiz falha antes do n01 com `arquivo fantasma`.

Como eliminar, passo a passo:
1. Usar caminho completo com variáveis: `docs/video-feature/${APP}/${TEMA}/scratch/${DATA}_SPEC_FEATURE_${TEMA}.json` em `context_in` e `--spec`.
2. Documentar as variáveis (`APP`, `TEMA`, `DATA`) na SKILL e usar o mesmo caminho nas duas pontas.
3. Verificação: `legoloop exec legoloop-video-feature --var ...` num projeto descartável; ver que a proveniência passa.

---

### G04 • ALTO • O bundle Remotion e as capturas vivem numa pasta ignorada pelo git; o worktree isolado não as tem

O gap encontrado: o padrão de `--remotion` é `docs/motion-style/5w1MaQHh-xc/scratch/out/remotion` e o de `--public` é `<remotion>/public`. Essa pasta é ignorada (`.gitignore:28`). O nó roda em worktree criado de `HEAD`, que não traz arquivos ignorados.

Onde está: `internal/cli/video_feature.go:46-47`; `.gitignore:28`; `internal/runner/isolated.go:70-95`.

Evidência real: `git check-ignore -v docs/motion-style/5w1MaQHh-xc/scratch/out` → `.gitignore:28:docs/motion-style/**/scratch/`. Na árvore principal o bundle existe (`ls` → `node_modules`, `package.json`, `package-lock.json`).

Como interfere no resultado final: o Remotion não é encontrado no nó isolado; render e validação de PNG falham (ou, quando o isolamento cai em cópia temporária, a cópia leva `node_modules` inteiro e fica lenta).

Como eliminar, passo a passo:
1. Tornar o bundle um diretório versionado ou passar o caminho absoluto por `--remotion`/`--public` via variável.
2. Listar o bundle no `context_in` (o motor copia o conteúdo) ou rodar o nó `inline`.
3. Teste de integração curto com bundle mínimo. Verificar com `ls` dentro do worktree em uma execução de teste.

---

### G05 • MÉDIO • Repetição de etapa pesada sem idempotência

O gap encontrado: `ExecuteWithAndon` roda o nó até 2 vezes. Como cada execução sintetiza voz e renderiza de novo, falhas tardias (n03) custam tudo outra vez. O motor não reaproveita `audio/*.wav` já gerados.

Onde está: `internal/runner/retry.go:15-36`; `internal/videofeature/engine.go:103-127`.

Evidência real: `engine.go:104-108` recria `audio/act_NN.wav` em cada execução; `retry.go:11` fixa 2 tentativas (o DAG também declara 2, então aqui não há divergência).

Como interfere no resultado final: tempo e consumo de TTS dobrados em falha; risco de timeout (180 s).

Como eliminar, passo a passo: 1. Cachear áudio por hash do texto e voz. 2. Separar etapas (G01). 3. Teste de reuso com runner falso.

---

### G06 • MÉDIO • Anticorpo de Safe Zone não é aplicado pelo motor

O gap encontrado: `anticorpos.json` e a SKILL afirmam que a Safe Zone é validada por `ValidateSafeZone`. A função existe, mas nenhum código de produção a chama.

Onde está: `anticorpos.json` (item `colisao-com-icones-e-legendas-de-redes-sociais`); `SKILL.md` seção 3; `internal/videofeature/safezone.go:22`.

Evidência real: `grep -rn 'ValidateSafeZone(' --include=*.go internal | grep -v _test` → apenas a definição `safezone.go:22`.

Como interfere no resultado final: textos e botões podem ficar sob os ícones do Reels sem que o processo avise, apesar do anticorpo afirmar o contrário.

Como eliminar, passo a passo: 1. Chamar `ValidateSafeZone` em `Engine.Run` antes do render para cada elemento da timeline. 2. Teste com caixa fora da zona. 3. `go test ./internal/videofeature`.

---

### G07 • BAIXO • Triagem, nomes e memória

O gap encontrado: `triagem.json` tem `artefatos_ativos: []` e `pontos_entrada: ["n01_captura_mobile"]`. A SKILL manda `legoloop validate processos/legoloop-video-feature` (pasta; falha como no explicativo). `memoria_execucao.json` está vazio.

Onde está: `triagem.json`; `SKILL.md` seção 4; `memoria_execucao.json`.

Evidência real: `jq` em `triagem.json`; o comando de validação por pasta devolve `Incorrect function.` (confirmado para o processo irmão `legoloop-video-explicativo`).

Como interfere no resultado final: descoberta de comando e validação por quem segue a SKILL.

Como eliminar, passo a passo: 1. Corrigir o comando de validação para o `pipeline.dag.json`. 2. Preencher `artefatos_ativos`. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Uma etapa por nó, um artefato por etapa

Qual é a melhoria: separar captura, voz+timeline e render em subcomandos com artefatos próprios.
Onde deve ser implementada: `internal/videofeature/engine.go`, `internal/cli/video_feature.go`, DAG.
Como vai interferir no resultado final: cada nó faz o que o nome diz; retry barato.
Plano passo a passo: 1. Extrair `prepareAudioAndTimeline` e `renderMuxAndVerify` em comandos. 2. Atualizar o DAG. 3. Testes por etapa.

### M02 • Pré-voo do bundle e das capturas

Qual é a melhoria: conferir Remotion, `ffmpeg`, `ffprobe`, voz e PNGs mobile antes do primeiro nó.
Onde deve ser implementada: `internal/prevoo` e `legoloop video-feature --prevoo`.
Como vai interferir no resultado final: falha em segundos, não após 180 s.
Plano passo a passo: 1. Listar requisitos. 2. Reaproveitar `prevoo.DetectorPadrao`. 3. Gate de saída.

### M03 • Teste de ponta a ponta com `MediaRunner` falso

Qual é a melhoria: `engine_test.go` já existe; acrescentar um teste que roda os 3 nós do DAG com runner falso.
Onde deve ser implementada: `internal/videofeature/engine_test.go` e `internal/cli`.
Como vai interferir no resultado final: G01 a G03 viram falha de CI.
Plano passo a passo: 1. Injetar `d.VideoFeatureRunner` (existe em `cli.go:63`). 2. Rodar o DAG. 3. Conferir artefatos.

## 4. Hipóteses a verificar

- H1: o nó isolado cai em `git worktree` ou em cópia temporária. Prova: ler `createIsolationEnv` (`isolated.go:41-55`) e medir uma execução de teste.
- H2: o `exit_code == 0` do motor reflete falha de `ffprobe`. Prova: `ProbeVideo` com MP4 corrompido.
- H3: Edge-TTS e Remotion rodam no Windows deste host. Prova: `legoloop video-feature --spec <manifesto de teste>` com `timeout 120s`.

Verificado e sem gap: o gate `exit_code == 0` está correto para scripts (não sofre o defeito do `file_exists`, ver `analise_legoloop-video-master.md` G03); `limits.max_attempts: 2` coincide com o motor; as 4 `upstream_signatures` existem; `legoloop validate` aprova.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | 3 nós com o mesmo comando; captura inexistente | `pipeline.dag.json`; `engine.go:44` |
| G02 | CRÍTICO | MP4 e recibo reais descartados com o worktree | `backends.go:261`; `isolated.go:70`; `engine.go:142,165` |
| G03 | CRÍTICO | Manifesto fantasma na proveniência | `pipeline.dag.json` n01; `provenance.go:30` |
| G04 | ALTO | Bundle Remotion ignorado pelo git, ausente no worktree | `video_feature.go:46`; `.gitignore:28` |
| G05 | MÉDIO | Retry repete voz e render sem cache | `retry.go:15`; `engine.go:104` |
| G06 | MÉDIO | `ValidateSafeZone` nunca chamada | `safezone.go:22`; `anticorpos.json` |
| G07 | BAIXO | Triagem, validação da SKILL e memória | `triagem.json`; `SKILL.md` |

Contagem: CRÍTICO 3 • ALTO 1 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
