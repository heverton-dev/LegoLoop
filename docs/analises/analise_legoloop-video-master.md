# Análise • processo `legoloop-video-master`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-master/`: `pipeline.dag.json` (5 nós), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-video-master/SKILL.md` e `comandos/legoloop-legoloop-video-master.md`.
- Motor: `internal/cli/cli.go` (mapa de verbos, linhas 160-190), `internal/cli/video_rea.go` (`cmdVideoRea`), `internal/cli/video_motion.go`, `internal/orchestrix/backends.go` (`runScript`), `internal/runner/runner.go`, `retry.go`, `isolated.go`, `internal/dag/provenance.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-master/pipeline.dag.json` → `✓ ... sem ciclos`, 4 camadas.
- `bin/legoloop.exe video rea|whiteboard|reels|book x` → `comando desconhecido "video"` (4 vezes).
- `ls`/`jq`/`grep` e teste de existência dos 5 caminhos de entrada/saída.
- Experimento fora do repositório (scratchpad `exp2/pipeline.dag.json`): 1 nó `legoloop video rea docs/dossie.json` com gate `file_exists`. O processo `video-master` em si NÃO foi executado.

Limite honesto: não foi possível conferir as 3 assinaturas `upstream_signatures` (`intent`, `spec`, `plan` são hashes SHA-256, não caminhos). A rota `docs/routes/2026-11-07_ROUTE_VIDEO_MASTER.json` existe.

## 1. Como o processo funciona hoje (resumo)

5 nós `script`, sem `skill` nem `subprocesso`, todos `execution.mode: isolated`:
- `n01_forensics_intake`: `legoloop video rea docs/videorea/2026-11-07_DOSSIER_VIDEO_MASTER.json`.
- `n02_motion_3d_engine`: `legoloop video motion docs/videorea/2026-11-07_CURATION_VIDEO_MASTER.json` (depende de n01).
- `n03_whiteboard_svg_engine`: `legoloop video whiteboard scratch/videomaster/whiteboard_preview.svg` (depende de n01).
- `n04_auto_editor_reels`: `legoloop video reels testdata/fixtures/video_master_fixture_3s.mp4` (n02 e n03).
- `n05_channel_clone_book`: `legoloop video book docs/books/video-master/livro.json` (n04).

Em cada nó o único argumento é o PRÓPRIO caminho do artefato de saída. Nenhum nó declara `inputs`. Gates: `file_exists(<artefato>)`. A SKILL descreve outro contrato (produz `processo.dag.json`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Os 5 nós chamam `legoloop video <sub>`, verbo que não existe, e o processo "passa" com 5 arquivos vazios

O gap encontrado: o mapa de verbos da CLI não tem `video`. Existem `video-rea`, `video-motion`, `video-render` etc. Os subcomandos `whiteboard` e `reels` não existem em lugar nenhum. O motor grava o stdout do comando como artefato quando o artefato não existe e, com gate `file_exists`, aprova mesmo com exit code 2.

Onde está: `processos/legoloop-video-master/pipeline.dag.json` campo `command` dos 5 nós; `internal/cli/cli.go:160-190` (mapa); `internal/orchestrix/backends.go:261`; `internal/runner/runner.go:387,506`.

Evidência real:
- `bin/legoloop.exe video rea` → `comando desconhecido "video"` seguido do uso geral (idem para `whiteboard`, `reels`, `book`).
- `grep -n '"video"' internal/cli/*.go` só acha uma flag em `video_distribuicao.go:71`, nenhum verbo.
- Experimento `exp2`: DAG de 1 nó com `["legoloop","video","rea","docs/dossie.json"]` e gate `file_exists('docs/dossie.json')`. Saída real: `{"ok":true,"n":[{"id":"n01","status":"passed","exit_code":2,"model":"script/legoloop"}]}`, e `docs/dossie.json` criado com 0 byte.

Como interfere no resultado final: o macroprocesso reporta sucesso sem produzir dossiê, curadoria, SVG, vídeo ou livro. A SKILL ("Stopping Checklist", todos marcados `[x]`) afirma o contrário.

Como eliminar, passo a passo:
1. Mapear cada nó para um verbo real: n01 → `legoloop video-rea forensics` (ou `run`); n02 → `legoloop video-motion run`; n05 → `legoloop video-rea book`. Para `whiteboard` e `reels` não há comando; criar (G02) ou remover os nós.
2. Corrigir o motor: `runScript` só grava stdout como artefato quando `code == 0` e `runner.go` reprova nó com exit ≠ 0 (ver G03).
3. Teste em `internal/cli`: todo `command[0:2]` de processo no repositório resolve para verbo registrado em `mapaComandos()` (`Verbos()` em `cli.go`).
4. Verificação: repetir o experimento `exp2` e esperar `status` diferente de `passed`.

---

### G02 • CRÍTICO • Pilares "Whiteboard SVG" e "Auto-Editor de Reels" não têm código

O gap encontrado: dos 4 pilares prometidos, "Motion 3D", "Whiteboard SVG" e "Auto-Editor de Reels" não têm implementação. `video-motion` existe, mas seus subcomandos são stubs (ver o relatório `analise_legoloop-video-motion.md`, G02).

Onde está: `skills/legoloop-video-master/SKILL.md` (seção 5, tabela de nós); `internal/cli/video_motion.go:60-110`.

Evidência real:
- `ls internal/` não tem pacote `whiteboard` nem `reels`; `internal/videomotion` existe com `silence.go`, `kinetic.go`, `motion_glass.go`.
- `runMotionSilence` (`video_motion.go:58-73`) só grava `{"status":"silence_removed","input":...}`; não detecta silêncio.
- A SKILL cobra "NUNCA gere ... mocks simulados (Zero Stubs)" (seção 2, regra 1).

Como interfere no resultado final: mesmo corrigindo o G01, n02 grava um JSON de status e n03/n04 não têm o que executar.

Como eliminar, passo a passo:
1. Decidir por pilar: implementar em `internal/videomotion`/novo pacote, ou delegar para processos que já existem (`legoloop-video-motion`, `legoloop-cartoon-shorts`).
2. Registrar o verbo em `cli.go` e escrever teste de golden.
3. Só depois liberar o nó no DAG. Verificar com `go test ./internal/cli ./internal/videomotion`.

---

### G03 • ALTO • Script com exit ≠ 0 é aprovado; stdout (inclusive vazio) vira o artefato

O gap encontrado: defeito do motor que amplifica o G01. Depois de 2 tentativas o runner avalia o gate com o exit code real. Gate `file_exists` ignora o exit code.

Onde está: `internal/orchestrix/backends.go:243-266`; `internal/runner/runner.go:387-410,506-520`; `internal/runner/retry.go:34`.

Evidência real: `exp1` (comando `ffmpeg -flag_inexistente_xyz`): `"status": "passed", "exit_code": 2880417800` e nota `andon_cord: limite de 2 tentativas esgotado ...: %!w(<nil>)`. `exp2`: `exit_code: 2`, `passed`.

Como interfere no resultado final: qualquer falha de CLI vira sucesso com artefato vazio.

Como eliminar, passo a passo: 1. `execNode` marca `StatusError` se `ExitCode != 0` e não há erro de execução. 2. `runScript` só grava stdout se `code == 0`. 3. Corrigir `%w` nulo em `retry.go:34`. 4. Teste em `internal/runner` e repetir `exp1`/`exp2`.

---

### G04 • ALTO • O nó `n04` sobrescreve o golden fixture do repositório e os artefatos não existem

O gap encontrado: `n04_auto_editor_reels` tem como saída `testdata/fixtures/video_master_fixture_3s.mp4`, que a SKILL chama de "Golden Fixture". Esse arquivo não existe. Os demais artefatos também não: dossiê, curadoria, livro.

Onde está: `pipeline.dag.json` nó `n04`; `SKILL.md` seção 4 ("[x] Golden Fixture de 3s presente").

Evidência real: `ls` → `AUSENTE` para `docs/videorea/2026-11-07_DOSSIER_VIDEO_MASTER.json`, `docs/videorea/2026-11-07_CURATION_VIDEO_MASTER.json`, `testdata/fixtures/video_master_fixture_3s.mp4`, `docs/books/video-master/livro.json`. O `ls docs/videorea` lista outros projetos (`lucas-leite-edicao-claude-code`, etc.).

Como interfere no resultado final: o checklist da SKILL está marcado como cumprido sem prova; um fixture de teste seria sobrescrito por stdout do comando.

Como eliminar, passo a passo: 1. Desmarcar o checklist até existir prova. 2. Gravar a saída de render em `scratch/videomaster/` (não em `testdata/`). 3. Se o fixture é golden, tirá-lo da árvore de escrita do nó. 4. Verificar com `ls` e `git status`.

---

### G05 • ALTO • Contrato da SKILL é outro processo: produz `processo.dag.json`, que não existe

O gap encontrado: a SKILL declara `artifact: processos/legoloop-video-master/processo.dag.json`, `produces: Artifact:Code`, e manda validar esse arquivo. O arquivo real é `pipeline.dag.json`. O DAG, por sua vez, produz dossiê, SVG, MP4 e livro.

Onde está: `skills/legoloop-video-master/SKILL.md` (front matter e seção 3); `internal/caminhos` (`CaminhoDAGLeitura`).

Evidência real: `ls processos/legoloop-video-master/processo.dag.json` → `AUSENTE`; `ls processos/legoloop-video-master/` → só `pipeline.dag.json`. `legoloop validate processos/legoloop-video-master/processo.dag.json` não encontra o arquivo.

Como interfere no resultado final: a verificação recomendada pela skill falha ou valida o alvo errado; o `consumes` (dossiê e curadoria) não bate com o DAG (que gera os dois).

Como eliminar, passo a passo: 1. Corrigir `artifact`, `gate`, `produces` e os comandos de verificação da SKILL para o contrato real. 2. Tirar `consumes` de arquivos que o próprio DAG produz. 3. Verificar com `legoloop validate processos/legoloop-video-master/pipeline.dag.json`.

---

### G06 • MÉDIO • `status: COMPLETED` gravado nos nós sem execução e `memoria_execucao.json` vazia

O gap encontrado: os nós carregam `status: COMPLETED` (ex.: `n02_motion_3d_engine`), mas os artefatos não existem e `memoria_execucao.json` tem `etapa_atual: ""`. Os únicos anticorpos são `0`.

Onde está: `pipeline.dag.json` campo `status`; `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `jq` no nó 2 → `"status":"COMPLETED"`; `cat memoria_execucao.json` → `"atualizado_em": "2026-11-14T12:19:57.3223842Z"`.

Como interfere no resultado final: o Studio e o relatório de progresso podem mostrar etapas concluídas que nunca rodaram.

Como eliminar, passo a passo: 1. Voltar `status` para `PENDING`. 2. Registrar anticorpo para G01 e G03. 3. Verificar com `legoloop progresso` (verbo existe em `cli.go:168`).

---

### G07 • BAIXO • Nomes e entradas de triagem divergentes

O gap encontrado: `triagem.json` usa `legoloop legoloop-video-master` e `/legoloop-legoloop-video-master` (prefixo duplicado). `pontos_entrada` são genéricos (`cli`, `chat`, `studio`). `artefatos_ativos` é `null`. `limits` dos nós (`max_duration_sec: 300`) usam campos que o motor não lê.

Onde está: `triagem.json`; `comandos/legoloop-legoloop-video-master.md`.

Evidência real: `jq` em `triagem.json` (saída acima); `legoloop legoloop-video-master` não é verbo em `cli.go`.

Como interfere no resultado final: a triagem determinística aponta comando que não existe.

Como eliminar, passo a passo: 1. Trocar por `legoloop exec legoloop-video-master`. 2. Preencher `artefatos_ativos` com os 5 artefatos. 3. Verificar com `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Teste global: todo `command` de nó script resolve para verbo ou binário real

Qual é a melhoria: varrer `processos/*/pipeline.dag.json`, e para `command[0] == "legoloop"` conferir `command[1]` em `Verbos()`.
Onde deve ser implementada: `internal/cli` (teste) e `legoloop validate`.
Como vai interferir no resultado final: G01 vira falha de CI.
Plano passo a passo: 1. `Verbos()` já existe (`cli.go`). 2. Carregar todos os DAGs. 3. Falhar com lista. 4. `go test ./internal/cli`.

### M02 • `argumento = artefato` deve virar `--out`

Qual é a melhoria: passar a saída por `--out <caminho>` e as entradas por `--input`, como `video-motion` faz, em vez de repetir o artefato como argumento posicional.
Onde deve ser implementada: DAG e CLI de cada pilar.
Como vai interferir no resultado final: o nó passa a ler o artefato do nó anterior.
Plano passo a passo: 1. Definir flags por subcomando. 2. Ajustar `command`. 3. Teste de ponta a ponta com fixture de 3 s.

### M03 • Unificar com `legoloop-video-rea` e `legoloop-video-motion`

Qual é a melhoria: o master repete a lista de pilares dos processos irmãos. Compor por `subprocesso` com `sub_artifact` explícito.
Onde deve ser implementada: `pipeline.dag.json`.
Como vai interferir no resultado final: menos código duplicado.
Plano passo a passo: 1. Mapear nós ↔ processos. 2. Trocar nós por `subprocesso`. 3. `go test ./internal/artefato`.

## 4. Hipóteses a verificar

- H1: `legoloop video-rea forensics` produz dossiê válido com vídeo real. Prova: rodar com fixture curta e `timeout`.
- H2: assinaturas `upstream_signatures` batem com os arquivos do ciclo. Prova: calcular SHA-256 dos arquivos `docs/intents|specs|plans` correspondentes.
- H3: `git worktree add` isolado inclui `testdata/fixtures`. Prova: `git ls-files testdata/fixtures`.

Verificado e sem gap: `legoloop validate` aprova o DAG; a rota `docs/routes/2026-11-07_ROUTE_VIDEO_MASTER.json` existe.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Verbo `legoloop video` não existe; processo "passa" vazio | `pipeline.dag.json`; `cli.go:160-190` |
| G02 | CRÍTICO | Pilares Whiteboard e Reels sem código | `SKILL.md`; `video_motion.go:58` |
| G03 | ALTO | Script com exit ≠ 0 aprovado | `backends.go:261`; `runner.go:387,506` |
| G04 | ALTO | Golden fixture sobrescrito e artefatos ausentes | `pipeline.dag.json` n04 |
| G05 | ALTO | SKILL aponta `processo.dag.json` inexistente | `SKILL.md` |
| G06 | MÉDIO | `COMPLETED` sem execução; memória vazia | `pipeline.dag.json`; `memoria_execucao.json` |
| G07 | BAIXO | Triagem com nomes divergentes | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 1 • BAIXO 1 • Melhorias 3.
