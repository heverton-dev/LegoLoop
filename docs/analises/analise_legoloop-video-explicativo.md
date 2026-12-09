# Análise • processo `legoloop-video-explicativo`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-explicativo/`: `pipeline.dag.json` (6 nós), `triagem.json`, `anticorpos.json` (4 itens), `ANTICORPOS.md` (2 itens), `memoria_execucao.json`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-video-explicativo/SKILL.md` e `comandos/legoloop-legoloop-video-explicativo.md`.
- Os 6 subprocessos: `legoloop-video-roteiro` (e seus 3 filhos), `legoloop-video-render-voz`, `-cortes`, `-timeline`, `-mix`, `legoloop-motion-style` (4 nós `script`).
- Motor: `internal/orchestrix/subloop.go`, `orchestrix.go`, `backends.go`; `internal/runner/runner.go`, `artefatos_vars.go`, `retry.go`, `isolated.go`; `internal/dag/provenance.go`; `internal/studiodoc/ports.go`; `internal/cli/motion_style.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-explicativo/pipeline.dag.json` → `✓ ... sem ciclos`, 6 camadas.
- `bin/legoloop.exe validate processos/legoloop-video-explicativo` (comando exato da SKILL, seção 4) → `erro: read processos/legoloop-video-explicativo: Incorrect function.`
- `grep -c sub_artifact` nos DAGs do processo e dos filhos → `0`.
- `ls` de `docs/motion-style/pronuncia_ptbr.json`, `library/AppScreenShowcase.tsx`, `brands/` → existem.
- Experimento fora do repositório (scratchpad `exp1`/`exp2`): comportamento de script com exit ≠ 0 e de Stop-Gate. O processo NÃO foi executado.

Limite honesto: TTS neural, Remotion e mux não foram exercitados (exigem rede, Edge-TTS e render real). Veja a seção 4.

## 1. Como o processo funciona hoje (resumo)

6 nós, todos `subprocesso`, `execution.mode: isolated`, `limits.max_attempts: 2`:
- n01 `legoloop-video-roteiro` → `docs/video-explicativo/${TEMA}/scratch/${DATA}_ROTEIRO_${TEMA}.json`.
- n02 `legoloop-video-render-voz` → `.../audio/narracao_48k.wav`.
- n03 `legoloop-video-render-cortes` → `.../cortes.json`.
- n04 `legoloop-video-render-timeline` → `.../timeline_sincronizada.json`.
- n05 `legoloop-motion-style` → `.../out/video_motion_crf14.mp4`.
- n06 `legoloop-video-render-mix` → `.../out/showcase-${TEMA}.mp4` (depende de n02, n04, n05).

As variáveis `${TEMA}` e `${DATA}` são expandidas pelo runner (`artefatos_vars.go:51`) e precisam vir de `--var`. Nenhum nó declara `inputs`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Nenhum dos 6 nós declara `sub_artifact`; o motor procura o artefato do pai dentro do filho e não o encontra

O gap encontrado: `finalizeSubloop` lê, dentro da pasta do filho, o caminho `output.sub_artifact` ou, se vazio, o próprio `output.artifact` do pai. Os caminhos do pai (`docs/video-explicativo/${TEMA}/scratch/...`) não existem no filho, cujo último nó grava nomes próprios.

Onde está: `pipeline.dag.json` nós n01 a n06; `internal/orchestrix/subloop.go:225-231` (`subArtifact`), `:243-251` (`finalizeSubloop`).

Evidência real:
- `grep -c sub_artifact processos/legoloop-video-explicativo/pipeline.dag.json` → `0`.
- Artefato final de cada filho (`jq`): `legoloop-video-roteiro` termina em `script.json`; `render-voz` em `timings.json`; `render-cortes` em `renders/shorts/manifesto.json`; `render-timeline` em `timeline_aprovada.json`; `legoloop-motion-style` em `${DATA}_MOTION_RECEIPT_${TEMA}.json`; `render-mix` em `legenda.srt`. O pai espera `..._ROTEIRO_...json`, `narracao_48k.wav`, `cortes.json`, `timeline_sincronizada.json`, `video_motion_crf14.mp4`, `showcase-${TEMA}.mp4`.
- `subloop.go:247-249`: erro `artefato final %q não produzido pelo sub-loop`.

Como interfere no resultado final: o primeiro nó que chegar ao fim falha; nenhum vídeo `showcase-${TEMA}.mp4` é gerado.

Como eliminar, passo a passo:
1. Em cada nó, acrescentar `output.sub_artifact` com o caminho real do último nó do filho, ou alinhar o filho para produzir o artefato esperado.
2. Preferir alinhar o filho: `render-voz` deve terminar produzindo `audio/narracao_48k.wav`, e assim por diante (ver G02 sobre o Stop-Gate).
3. Teste em `internal/artefato`: para todo `subprocesso`, `subArtifact` do pai == artefato final do filho (`studiodoc.DerivePorts`).
4. Verificação: `go test ./internal/artefato` e `legoloop validate`.

---

### G02 • CRÍTICO • Os Stop-Gates das folhas exigem arquivos que ninguém cria e não pedem aprovação

O gap encontrado: `render-voz`, `render-cortes`, `render-timeline`, `render-mix` e os 3 filhos do roteiro terminam em `stop_gate` com gate `file_exists(<arquivo>)`. O motor não grava nada em `stop_gate`. Sem `prompt(...)`, a barreira não é humana.

Onde está: `processos/legoloop-video-render-voz/pipeline.dag.json` nó `n02_stop_gate_voz` (`timings.json`); `...-cortes` (`renders/shorts/manifesto.json`); `...-timeline` (`timeline_aprovada.json`); `...-mix` (`legenda.srt`); `legoloop-video-roteiro-*` (`marca.json`, `pauta.json`, `plano.md`). Motor: `internal/orchestrix/orchestrix.go:116-118`.

Evidência real: `jq` nos DAGs (ver acima). Experimento `exp1` (scratchpad): `stop_gate` com gate `file_exists('aprovado.json')` → `"status": "gate_failed", "error": "gate não satisfeito: file_exists('aprovado.json')"`.

Como interfere no resultado final: cada filho falha no último nó, então n01, n02, n03, n04 e n06 falham mesmo se tudo antes funcionar. Se o arquivo existisse, nenhum humano teria aprovado nada.

Como eliminar, passo a passo: 1. Trocar o gate por `file_exists('<entrada>') && prompt('Aprovar ...?')`. 2. Fazer o runner gravar o carimbo de aprovação ou o nó anterior gravar o arquivo (`internal/runner/runner.go`, `postExecAndPromote`). 3. Teste: todo `stop_gate` tem `prompt(`. 4. `legoloop validate` e `legoloop run --yes` em projeto descartável.

---

### G03 • CRÍTICO • Os filhos não recebem as entradas do pai e rodam em pasta vazia

O gap encontrado: `collectSubloopInputs` copia apenas `n.Inputs` ou o `Consumes` derivado. Os 6 nós não têm `inputs` e o `Consumes` derivado é `Artifact:Any` (descartado). O `context_in` do pai não é usado para isso.

Onde está: `pipeline.dag.json` nós n02 a n06 (exemplo n02: `context_in` = roteiro, `inputs` ausente); `internal/orchestrix/subloop.go:127-156`; `internal/studiodoc/ports.go:84-97`.

Evidência real: `jq` → `inputs: null` nos 6 nós. `grep -n 'video-render\|legoloop-video' internal/graph/*.go` não acha nada, então `matchConsumes` devolve `Artifact:Any` (`ports.go:97`). As folhas rodam `legoloop video-render executar --projeto .` numa pasta estéril sem `projeto.json` (`render_exec.go:51` `CarregarContratos`).

Como interfere no resultado final: a voz neural não recebe o roteiro; o motion não recebe a timeline; o mix não recebe áudio nem vídeo. Cada etapa produziria saída vazia ou falharia.

Como eliminar, passo a passo: 1. Em cada nó, declarar `inputs` com os caminhos do `context_in` (o motor copia cada valor como caminho relativo). 2. Garantir que o filho leia esses caminhos (hoje lê `projeto.json`, `audio/`, etc.). 3. Teste que compara `context_in` do pai com `inputs`. 4. Verificar com `go test ./internal/orchestrix`.

---

### G04 • ALTO • O nó de motion entrega um recibo JSON, não o vídeo; e usa variáveis de ambiente que ninguém define

O gap encontrado: o pai espera `.../out/video_motion_crf14.mp4`. O filho `legoloop-motion-style` encadeia 4 nós `script` de `legoloop motion-style --source $SOURCE --brand $BRAND --style ... --script $SCRIPT --out $OUT --json` e termina em `${DATA}_MOTION_RECEIPT_${TEMA}.json`. As variáveis `$SOURCE`, `$BRAND`, `$SCRIPT` e `$OUT` não são declaradas no explicativo.

Onde está: `processos/legoloop-motion-style/pipeline.dag.json` nós n01 a n04; `internal/orchestrix/backends.go:284-295` (`expandArgs`: usa `Vars`, depois `os.Getenv`); `internal/cli/motion_style.go:15,37` (`--source` obrigatório).

Evidência real: `jq` no filho (comando acima). `expandArgs` troca `$SOURCE` por vazio quando não há `Vars` nem ambiente. `Validate()` do `motion.MotionInput` rejeita `--source` vazio (mensagem de uso em `motion_style.go:15`). Detalhe da CLI está em `analise_legoloop-motion-style.md`.

Como interfere no resultado final: a etapa n05 não produz o vídeo CRF 14 que o n06 precisa para o mux `-c:v copy`.

Como eliminar, passo a passo: 1. Declarar `SOURCE`, `BRAND`, `SCRIPT`, `OUT` como variáveis do processo e passar por `--var`, ou fixar os caminhos nos `command`. 2. Fazer o filho gravar o MP4 como último artefato (ou `sub_artifact` apontando para o MP4). 3. Verificação: `legoloop motion-style --help` e `legoloop validate`.

---

### G05 • ALTO • Script que falha (exit ≠ 0) é aprovado quando o gate é `file_exists`

O gap encontrado: todos os nós `script` das folhas (`video-render executar`) usam gate `file_exists`. O motor grava o stdout como artefato quando o arquivo não existe e aprova.

Onde está: `internal/orchestrix/backends.go:243-266`; `internal/runner/runner.go:387-410,506-520`; `internal/runner/retry.go:34`.

Evidência real: experimento `exp1`: `ffmpeg -flag_inexistente_xyz` → `"status": "passed", "exit_code": 2880417800`, `saida.txt` com 0 byte e nota `andon_cord: ... %!w(<nil>)`. `exp2`: `legoloop video rea ...` (verbo inexistente) → `"ok": true`, `exit_code: 2`.

Como interfere no resultado final: uma falha de voz, corte ou mix passa como sucesso e grava texto no lugar de áudio ou vídeo.

Como eliminar, passo a passo: 1. `execNode` reprova exit ≠ 0 sem erro de execução. 2. `runScript` não grava stdout quando `code != 0`. 3. Nos DAGs, usar `file_exists(...) && exit_code == 0`. 4. Repetir `exp1`.

---

### G06 • MÉDIO • As regras do processo (CRF 14, `-c:v copy`, áudio primeiro) existem só em texto; anticorpos nunca são aplicados

O gap encontrado: a SKILL e os anticorpos proíbem re-codificar o vídeo e exigem `--crf=14`. Nenhum nó verifica isso (gates são `file_exists`). O motor só injeta anticorpos em nós `skill` (`orchestrix.go:156`); este processo não tem nós `skill`. Além disso `ANTICORPOS.md` lista 2 itens e `anticorpos.json` tem 4.

Onde está: `anticorpos.json` (4 itens: `sfx-dessincronizado...`, `banding-em-fundo-escuro-remotion`, `pronuncia-incorreta-siglas-ingles-tts`, `thalita-multilingual-troca-idioma-em-dominios`); `ANTICORPOS.md` (2 itens); `orchestrix.go:154-158`.

Evidência real: `cat ANTICORPOS.md` (2 itens) e `cat anticorpos.json` (4 itens); `grep -n InjectPreventiveContext internal/orchestrix/*.go` → só `orchestrix.go:29,156`.

Como interfere no resultado final: erros que já custaram horas (pronúncia, idioma da voz, banding) voltam sem aviso.

Como eliminar, passo a passo: 1. Acrescentar gates mecânicos: `ffprobe` do nó mix conferindo `codec_name` do vídeo copiado e `pix_fmt`. 2. Regenerar `ANTICORPOS.md` a partir do JSON (`legoloop anticorpos`). 3. Verificar com `legoloop anticorpos` e `ffprobe`.

---

### G07 • BAIXO • Comando de validação da SKILL falha; `--var TEMA/DATA` não documentado; triagem genérica

O gap encontrado: a SKILL manda `legoloop validate processos/legoloop-video-explicativo` (pasta). O `validate` quer o arquivo e devolve erro. Também não diz que `--var TEMA=... --var DATA=...` são obrigatórias (sem elas o runner recusa, `artefatos_vars.go`). A triagem tem `artefatos_ativos: []` e `pontos_entrada: ["n01_roteiro_copy"]`.

Onde está: `SKILL.md` seção 4; `triagem.json`.

Evidência real: `legoloop validate processos/legoloop-video-explicativo` → `erro: read processos/legoloop-video-explicativo: Incorrect function.`

Como interfere no resultado final: quem segue a SKILL tem erro na primeira verificação e não sabe quais variáveis passar.

Como eliminar, passo a passo: 1. Corrigir para `legoloop validate processos/legoloop-video-explicativo/pipeline.dag.json`. 2. Documentar `legoloop exec legoloop-video-explicativo --var TEMA=<tema> --var DATA=<AAAA-MM-DD>`. 3. Preencher `artefatos_ativos`.

---

### G08 • CRÍTICO • Os 6 subprocessos não são encontrados: o acervo de sub-loops é o cofre `~/.aidd/canonical/processos`, não a pasta `processos/` do repositório

O gap encontrado: `runSubloop` busca o `ref` no `LoopStore`, aberto em `newOrchestrix` no primeiro acervo do cofre (`caminhos.DirsLeitura(<cofre>)[0]`). O cofre padrão é `~/.aidd/canonical`. Nele só existem `legoloop-canonizar` e `legoloop-diagram-design`. Os 6 processos citados (`legoloop-video-roteiro`, `-render-voz`, `-render-cortes`, `-render-timeline`, `legoloop-motion-style`, `-render-mix`) estão só no repositório.

Onde está: `internal/cli/commands.go:343-360` (`newOrchestrix`, `resolveVault`); `internal/canon/linker.go:36-42`; `internal/caminhos/nomes.go:71-80`; `internal/orchestrix/subloop.go:45-54`; nós n01 a n06 do `pipeline.dag.json`; `comandos/legoloop-legoloop-video-explicativo.md` (sem `--skills`).

Evidência real:
- `ls ~/.aidd/canonical/processos` → só `legoloop-canonizar` e `legoloop-diagram-design`.
- Experimento (scratchpad `exp3`): nó `subprocesso` com `ref: legoloop-video-roteiro` → `"status":"error",... sub-loop \"legoloop-video-roteiro\" não encontrado: Processo não encontrado`.
- O mesmo `ref` existe em `processos/legoloop-video-roteiro/pipeline.dag.json`.

Como interfere no resultado final: com o comando documentado, o n01 falha antes de G01 a G07. O `validate` não acusa (não resolve `ref`).

Como eliminar, passo a passo: 1. Fazer o `LoopStore` incluir a pasta `processos/` do projeto (`internal/cli/commands.go`, `newOrchestrix`). 2. Ou documentar `--skills <raiz>` nos `comandos/*.md`. 3. Fazer o `validate` resolver todo `ref` de `subprocesso`/`skill`. 4. Repetir `exp3`.

## 3. Melhorias e sugestões

### M01 • Teste de contrato pai e filho para todo macroprocesso

Qual é a melhoria: teste Go que confere `sub_artifact`, `inputs` e `stop_gate` com `prompt(` em todo DAG com `subprocesso`.
Onde deve ser implementada: `internal/artefato` (junto de `cadeia_fabricacao_test.go`).
Como vai interferir no resultado final: G01 a G03 deixam de reaparecer.
Plano passo a passo: 1. Carregar todos os DAGs. 2. Usar `studiodoc.DerivePorts`. 3. Listar divergências. 4. `go test ./internal/artefato`.

### M02 • Gate de qualidade de vídeo

Qual é a melhoria: validar com `ffprobe` resolução, fps (30), codec do vídeo copiado e LUFS no `showcase-${TEMA}.mp4`.
Onde deve ser implementada: nó n06 e `scripts/verificar_video.py` (existe, com teste).
Como vai interferir no resultado final: as regras de anticorpo viram verificação.
Plano passo a passo: 1. Expor o verificador como comando. 2. Gate no n06. 3. Teste de golden.

### M03 • Subir a cascata para um nível

Qual é a melhoria: chamar direto os subcomandos `video-render voz|timeline|mix|cortes` em vez de 4 sub-DAGs com o mesmo `executar`.
Onde deve ser implementada: DAG deste processo e `internal/cli/video_alias.go`.
Como vai interferir no resultado final: menos níveis de isolamento, falhas mais fáceis de achar.
Plano passo a passo: 1. Mapear etapa ↔ subcomando. 2. Trocar nós por `script`. 3. Teste.

## 4. Hipóteses a verificar

- H1: o `video-render voz` aceita o roteiro com `texto_voz` e aplica `pronuncia_ptbr.json`. Prova: rodar com roteiro curto e `timeout`.
- H2: `git worktree add` por nó isolado em Windows funciona com 6 nós seguidos. Prova: medir tempo de `runner/isolated.go:21`.
- H3: Edge-TTS e Remotion estão instalados. Prova: `legoloop video-animado prevoo` e `ls docs/motion-style/5w1MaQHh-xc/scratch/out/remotion`.

Verificado e sem gap: `legoloop validate` aprova o DAG; `docs/motion-style/library/catalog.json`, `pronuncia_ptbr.json`, `AppScreenShowcase.tsx` e `brands/*.json` existem; `limits.max_attempts: 2` coincide com o motor (`retry.go:11`).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Sem `sub_artifact`: artefato do pai não existe no filho | `pipeline.dag.json`; `subloop.go:225,243` |
| G02 | CRÍTICO | Stop-Gates das folhas sem prompt e sem arquivo | `processos/legoloop-video-render-*`; `orchestrix.go:116` |
| G03 | CRÍTICO | Filhos sem `inputs`, pasta vazia | `pipeline.dag.json`; `subloop.go:127` |
| G04 | ALTO | Motion entrega recibo JSON; variáveis `$SOURCE` etc. indefinidas | `legoloop-motion-style/pipeline.dag.json`; `backends.go:284` |
| G05 | ALTO | Script com exit ≠ 0 aprovado | `backends.go:261`; `runner.go:387,506` |
| G06 | MÉDIO | Regras só em texto; anticorpos não aplicados; `.md` ≠ `.json` | `anticorpos.json`; `ANTICORPOS.md` |
| G07 | BAIXO | Validação da SKILL falha; `--var` não documentado | `SKILL.md` |
| G08 | CRÍTICO | Sub-loops buscados no cofre, não em `processos/` | `commands.go:343`; `subloop.go:45` |

Contagem: CRÍTICO 4 • ALTO 2 • MÉDIO 1 • BAIXO 1 • Melhorias 3.
