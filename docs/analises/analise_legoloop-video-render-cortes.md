# Análise • processo `legoloop-video-render-cortes`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-render-cortes/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-render-cortes/SKILL.md` e `comandos/legoloop-legoloop-video-render-cortes.md`.
- O pai `legoloop-video-render` (DAG, SKILL, `anticorpos.json`) e os irmãos `-voz`, `-timeline`, `-mix`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_alias.go`, `internal/cli/video_render_etapas.go` (`cmdVideoRenderCortes`, `executarCortes`, `carregarEspecificacaoCortes`), `internal/video/motor/cortes.go` (`SugerirCortes`, `PrepararCortes`, `RenderizarCortes`), `internal/video/motor/ponte.go` (`Timeline`), `internal/video/render/schemas.go` (`Timeline`).

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-render-cortes/pipeline.dag.json` → `✓ legoloop-video-render-cortes v1.0.0 — 2 nós válidos, sem ciclos`.
- `bin/legoloop.exe exec --help`: sem `--etapa`.
- `ls motor-local`: existem `run_render.py`, `check_timeline.py`, `render.py`, `legendas.py`, `formato.py` etc.
- `grep` por `manifesto.json`, `corte_01`, `short-`, `minS|maxS`, e por testes de `executarCortes` em `internal/`.

Limites: não executei o processo (precisa de `python`, Playwright/Chromium do motor, `ffmpeg` e projeto com timeline do motor). Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_cortes_verticais` (`type: script`, `legoloop video-render executar --projeto .`, artefato `renders/shorts/corte_01.mp4`) e `n02_stop_gate_cortes` (`stop_gate`, artefato `renders/shorts/manifesto.json`, gate `file_exists`).

Entrada declarada: `timeline.json`. Requisito: `ffmpeg` (`obrigatorio: false`).

Quem chama: o pai (`sub04_cortes`), o pré-voo agregado e o operador.

O subcomando que corta é `legoloop video-render cortes` (`video_render_etapas.go:157`). Ele lê `cortes.json` ou sugere janelas de 15 a ~52 s com cartão final (`SugerirCortes`, `cortes.go:44`), prepara `cortes/<id>/` (timeline 9:16, `data/lines.json`, áudio recortado) e renderiza `renders/shorts/<id>.mp4` com `python motor-local/run_render.py --formato 9:16` (`cortes.go:250-270`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-render executar` (master 16:9), não `video-render cortes` (shorts 9:16)

O gap encontrado: o nó chamado "cortes verticais" executa o render 16:9 em ffmpeg. O subcomando `cortes` existe e não é chamado.

Onde está: `pipeline.dag.json`, nó `n01_cortes_verticais` (`command`, `ref`); `internal/cli/video_alias.go:48`.

Evidência real:
- `command: ["legoloop","video-render","executar","--projeto","."]`.
- `usoVideoRender`: `cortes  --projeto DIR [--min S] [--max S]  extrai cortes verticais 9:16 da timeline`; `executar ... renderiza o master 16:9 em ffmpeg`.
- `render_exec.go:31` (`preparar`): `executar` exige `audio/soundtrack.wav` e timeline pronta e grava `renders/v<N>.mp4` e `renders/legenda.ass`; não grava nada em `renders/shorts/`.

Como interfere no resultado final: o nó não gera short nenhum. O gate `file_exists('renders/shorts/corte_01.mp4')` não passa. O anticorpo do pai ("render saiu em 16:9") se repete.

Como eliminar, passo a passo:
1. No n01: `command` = `["legoloop","video-render","cortes","--projeto","${PROJETO}","--motor-dir","${MOTOR_DIR}"]`; `ref` = `legoloop video-render cortes`.
2. `legoloop validate processos/legoloop-video-render-cortes/pipeline.dag.json`.
3. Teste em `internal/cli/video_render_etapas_test.go`: o subcomando do n01 é `cortes`.

### G02 • CRÍTICO • O nome do arquivo esperado (`corte_01.mp4`) nunca é gerado: o código grava `short-NN.mp4`; `manifesto.json` também não existe

O gap encontrado: o gate do n01 (no filho e no pai) espera `renders/shorts/corte_01.mp4`. O código grava `renders/shorts/<ID>.mp4`, com `ID = short-NN`. O gate do n02 espera `renders/shorts/manifesto.json`, que nenhum código grava.

Onde está: `pipeline.dag.json` (n01 e n02, `output.artifact`/`gate`); `processos/legoloop-video-render/pipeline.dag.json` nó `sub04_cortes`; `internal/video/motor/cortes.go:69-72` (`fmt.Sprintf("short-%02d", seq)`) e `:261` (`out := filepath.Join(saidaDir, r.ID+".mp4")`).

Evidência real:
- `cortes.go:71`: `ID: fmt.Sprintf("short-%02d", seq)`.
- `grep -rn 'manifesto\.json' internal cmd --include=*.go` (sem testes): 0 linhas. `grep -rn 'corte_01' internal cmd --include=*.go` (sem testes): 0 linhas.
- Se o operador criar `cortes.json` com IDs próprios, o nome muda de novo (`espec.Cortes[i].ID`).

Como interfere no resultado final: mesmo com G01 corrigido, os dois gates reprovam. Qualquer criação manual de `corte_01.mp4` ou `manifesto.json` para "passar" produz aprovação falsa.

Como eliminar, passo a passo:
1. No código: gravar `renders/shorts/manifesto.json` ao fim de `RenderizarCortes` (lista de `{id, arquivo, duracao_s, formato, sha256}`), em `internal/video/motor/cortes.go`.
2. No DAG: artefato do n01 = `renders/shorts/manifesto.json`; gate `file_exists('renders/shorts/manifesto.json') && has_pattern('renders/shorts/manifesto.json','"9:16"')`.
3. Remover `corte_01.mp4` do pai e do filho (ou fixar `short-01` como contrato e corrigir o nome).
4. Teste em `internal/video/motor`: após `RenderizarCortes` com executor fake, o manifesto existe e lista os arquivos.

### G03 • CRÍTICO • `cortes` exige a timeline no formato do MOTOR (`shots`); a etapa anterior grava o formato de batidas e o DAG não tem o nó `motor`

O gap encontrado: `PrepararCortes` lê `timeline.json` como `motor.Timeline` (campo `shots`). O processo `-timeline` e o `-mix` gravam `render.Timeline` (campo `batidas`). Só `video-render motor` grava o formato do motor (`ponte.go:166`), e nenhum DAG do render chama `motor`.

Onde está: `internal/video/motor/cortes.go:83-86` (`lerJSONProjeto(projDir, "timeline.json", &tl)`) e `:44-66` (`SugerirCortes` percorre `tl.Shots`); `internal/video/motor/ponte.go:105-111` (tipo `Timeline` com `Shots`); `internal/video/render/schemas.go:221-225` (`Batidas []Batida \`json:"batidas"\``); `internal/cli/video_render_etapas.go:174-190` (`carregarEspecificacaoCortes`).

Evidência real:
- `schemas.go:224`: o formato de batidas não tem a chave `shots`.
- Por código, `json.Unmarshal` de um JSON de batidas em `motor.Timeline` deixa `Shots` vazio; `SugerirCortes` devolve lista vazia; `PrepararCortes` retorna `lista de cortes vazia` (`cortes.go:80-82`, `ErrCorteInvalido`).
- `grep -c n05_motor processos/legoloop-video-render/pipeline.dag.json`: 0 (nenhum nó `motor`).

Como interfere no resultado final: seguindo a ordem do pai (voz → timeline → mix → cortes), `cortes` recebe a timeline errada e falha com "lista de cortes vazia" (a confirmar em H1).

Como eliminar, passo a passo:
1. Inserir no pai o nó `motor` (`video-render motor --formato 9:16`) antes de `cortes` (ver `analise_legoloop-video-render.md`, G06), e declarar `timeline.json` do motor como entrada de `cortes`.
2. Melhor: nomes distintos por produtor (`timeline.json` só para o motor), ver `analise_legoloop-video-render-timeline.md` G04.
3. Gate de entrada em `cortes`: `has_pattern('timeline.json','"shots"')`.
4. Teste: `PrepararCortes` com timeline de batidas devolve erro claro (mensagem pedindo o `motor`).

### G04 • ALTO • Entradas do corte incompletas e sem cópia ao sub-loop; os shorts são apagados

O gap encontrado: o filho declara só `timeline.json`. O código lê também `data/timings.json`, `audio/voice.wav`, `audio/soundtrack.wav`, `marca.json`, `cortes.json` (opcional), os ativos referenciados pelos shots e `motor-local/`. O pai não declara `inputs`. O sub-loop apaga todos os arquivos gerados, e o pai recupera só um.

Onde está: `pipeline.dag.json` (`entradas`); `cortes.go:88-90` (`data/timings.json`), `:192-198` (`audio/voice.wav`, `audio/soundtrack.wav`), `:258` (`marca.json`); `internal/orchestrix/subloop.go:26`, `:127`, `:243`; pai `sub04_cortes`.

Evidência real:
- `matchConsumes` (`internal/studiodoc/ports.go:86`): `grep -n 'video-render' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- `RenderizarCortes` grava em `renders/shorts/` (`cortes.go:251`) e `PrepararCortes` em `cortes/<id>/` (`cortes.go:124`), ambos dentro da pasta estéril, apagada por `defer os.RemoveAll` (`subloop.go:26`).
- `finalizeSubloop` (`subloop.go:243`) grava no pai só `n.Output.Artifact`.

Como interfere no resultado final: pelo pai, `cortes` roda sem áudio, timings e marca; e os vários shorts vão para o lixo. O P4 (distribuição) não acha os vídeos.

Como eliminar, passo a passo:
1. Declarar `inputs` no pai com `timeline.json`, `data/timings.json`, `audio/voice.wav`, `audio/soundtrack.wav`, `marca.json`, `cortes.json` e a pasta `assets/`/`sprites` usada pelos shots.
2. Rodar o motor no diretório real do projeto ou reter `renders/shorts/*` (ver `analise_legoloop-video-render.md` M01/G04).
3. Completar `entradas` do filho.
4. Teste com executor fake: depois de `sub04`, `renders/shorts/manifesto.json` e os `short-*.mp4` existem no pai.

### G05 • ALTO • O `stop_gate` não pede aprovação humana

O gap encontrado: o gate é `file_exists('renders/shorts/manifesto.json')`, que só olha arquivo. O texto promete "aprovação humana dos cortes verticais".

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_cortes`; `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577` (`evalGate`) e `:598` (`prompter`).

Evidência real: o `Prompter` só é consultado por gates com pergunta. Com `file_exists`, `exec --yes` e `--non-interactive` não mudam o resultado.

Como interfere no resultado final: ou o nó trava por arquivo ausente (G02), ou, com o arquivo criado, aprova sem ninguém ter visto os shorts. Os shorts vão direto para a distribuição.

Como eliminar, passo a passo:
1. Gate de pergunta ao operador, listando os caminhos de `manifesto.json`.
2. Gravar `renders/shorts/APROVADO.json` (quem, quando, hash do manifesto).
3. O P4 `legoloop-video-distribuicao-revisao` só aceita shorts com esse arquivo.
4. Teste do runner com `Prompter` fake.

### G06 • MÉDIO • As flags `--min` e `--max` são mortas; a faixa real é fixa (15 a ~55 s)

O gap encontrado: `cmdVideoRenderCortes` lê `--min` (padrão 15) e `--max` (padrão 59) e repassa a `executarCortes`, que não as usa. `SugerirCortes` tem limites fixos no código (`52.0`, `15.0`, `55.5`).

Onde está: `internal/cli/video_render_etapas.go:162-163,170,193`; `internal/video/motor/cortes.go:44-66`.

Evidência real: `grep -rn 'minS\|maxS' internal/cli/video_render_etapas.go` devolve apenas as linhas 162, 163, 170 e 193 (declaração, repasse e assinatura); nenhuma leitura no corpo. A descrição do processo diz "cortes de 15 a 59s".

Como interfere no resultado final: o operador ajusta `--max 30` para shorts menores e nada muda. O limite real (~55 s) não é o documentado (59 s).

Como eliminar, passo a passo:
1. Passar `minS`/`maxS` a `carregarEspecificacaoCortes` e a `SugerirCortes(tl, minS, maxS)` (substituir as constantes `15.0`, `52.0` e `55.5`, descontando `DuracaoCartao`).
2. Validar `minS < maxS ≤ 59`.
3. Teste em `internal/video/motor`: `SugerirCortes` com `max=30` não gera janela acima de 30 s.

### G07 • MÉDIO • Requisitos incompletos: falta o motor (Python, Playwright, Chromium) e `ffmpeg` é opcional

O gap encontrado: o único requisito é `ffmpeg` (`obrigatorio: false`). `RenderizarCortes` executa `python motor-local/run_render.py` (`cortes.go:266`), e `recortarAudioJanelas` usa ffmpeg (`cortes.go:211-221`).

Onde está: `pipeline.dag.json` (`requisitos`); `internal/video/motor/cortes.go:211-221`, `:250-270`; `internal/video/motor/prevoo.go` (pré-voo do motor, não chamado pelo DAG).

Evidência real: `cmd.Rodar(ctx, "python", args...)` (`cortes.go:266`); `ls motor-local` mostra os scripts. O DAG não declara Python nem o motor.

Como interfere no resultado final: o pré-voo agregado passa sem Python/ffmpeg; a falha aparece durante o corte.

Como eliminar, passo a passo:
1. `ffmpeg` com `obrigatorio: true`; acrescentar `python` e `playwright`/`chromium` com `deteccao` e `instalacao` para 3 SO.
2. Ou chamar `legoloop video-render prevoo` como nó inicial.
3. Verificar: `legoloop video-animado prevoo` em máquina sem Python deve recusar.

### G08 • MÉDIO • Sem gate de formato 1080x1920 e sem teste do comando `cortes` na CLI

O gap encontrado: o DAG só verifica existência de arquivo. O código passa `--formato 9:16` (`cortes.go:262`), mas nada mede o MP4. Não há teste de `executarCortes`/`cmdVideoRenderCortes` em `internal/cli`.

Onde está: `pipeline.dag.json` (gates); `internal/cli/video_render_etapas.go:157-213`; `internal/cli/video_render_etapas_test.go`.

Evidência real: `grep -rln 'executarCortes\|cmdVideoRenderCortes' internal --include=*_test.go` devolve 0 arquivos. Existe `internal/video/motor/multiformato_marca_cortes_test.go` para o domínio.

Como interfere no resultado final: um short com formato errado (já ocorreu com o master, ver anticorpo do pai) passa pelo gate `file_exists`; regressões na CLI não são pegas.

Como eliminar, passo a passo:
1. Gate por `ffprobe` (script) que confira `1080x1920` e duração 15-59 s por arquivo do manifesto.
2. Teste de CLI com executor fake (`ExecutorComando` já é injetável em `executarCortes`) cobrindo exit codes 0/1/2.

### G09 • MÉDIO • SKILL manda rodar sem `--allow-scripts`; triagem e comandos inexistentes; `spec_ref` errado

O gap encontrado: a SKILL manda `legoloop exec legoloop-video-render-cortes` e o nó é `script`. A triagem tem `--etapa` e slashes que não existem. `comandos/` tem um arquivo com nome duplicado. A SKILL não tem `consumes/produces/artifact/gate`. O pai usa `spec_ref: AC-E02.1` (voz), e os ACs corretos são `AC-E05.4` e `AC-E05.5`.

Onde está: `skills/legoloop-video-render-cortes/SKILL.md`; `triagem.json`; `internal/orchestrix/backends.go:243-246`; pai `sub04_cortes`.

Evidência real: `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`; `docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md:342,347` (`AC-E05.4`, `AC-E05.5`). A SKILL do pai (seção 4) ainda diz que os cortes estão "adiados".

Como interfere no resultado final: comando oficial falha; triagem roteia para vazio; rastro de spec falso.

Como eliminar, passo a passo:
1. Corrigir a SKILL e o comando para `... exec legoloop-video-render-cortes --allow-scripts --workdir <projeto>`.
2. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.
3. `spec_ref: AC-E05.4,AC-E05.5` nos nós.
4. Reescrever a SKILL com entradas, saídas, regra "corte sem trecho válido" (`AC-E05.5`).

### G10 • BAIXO • Configuração

O gap encontrado: `routing: sonnet` em nós sem modelo; `anticorpos.json` e `memoria_execucao.json` vazios; o cartão final "Caso completo no canal" e a duração `3.2` s estão fixos no código (`cortes.go:73`, `video_render_etapas.go:190`).

Onde está: `pipeline.dag.json`, `cortes.go:69-75`.

Evidência real: `novoItemCorteSugerido` fixa `CartaoFinal` e `DuracaoCartao`; `runScript` não chama `o.routes`.

Como interfere no resultado final: todo short sai com o mesmo cartão, independente da marca, salvo se existir `cortes.json`.

Como eliminar, passo a passo:
1. Ler o texto do cartão de `marca.json` (campo a definir) com padrão atual.
2. `routing: {mode: manual, model: none}`.

### G11 • MÉDIO • O render dos shorts roda com `--sem-checagem`, pulando o CHECK OK que a SKILL do pai chama de obrigatório

O gap encontrado: `RenderizarCortes` chama `run_render.py ... --sem-checagem`. A SKILL do pai diz "PROIBIDO pular o CHECK OK do `check_timeline.py`". Os cortes não são checados pelo motor.

Onde está: `internal/video/motor/cortes.go:262`; `skills/legoloop-video-render/SKILL.md` (seção 3, guardrail 4).

Evidência real: `cortes.go:262`: `args := []string{renderPy, r.Pasta, "--formato", "9:16", "--legendas", "sim", "--sem-checagem", "--out", out}`.

Como interfere no resultado final: uma timeline de corte inválida (shot sem fundo, camada ausente) vira um MP4 com defeito, sem o aviso do `check_timeline.py`.

Como eliminar, passo a passo:
1. Antes do render, chamar `motor.ChecadorPython.Checar(r.Pasta)` (já usado em `rodarMotor`) para cada `cortes/<id>/` e só então renderizar, sem `--sem-checagem`.
2. Se a flag precisar ficar (desempenho), registrar a exceção na SKILL e no anticorpo.
3. Teste: corte inválido reprova antes do render.

## 3. Melhorias e sugestões

### M01 • Manifesto de shorts com hash e metadados
Qual é a melhoria: `renders/shorts/manifesto.json` com `id`, `arquivo`, `duracao_s`, `formato`, `sha256`, janela de origem.
Onde deve ser implementada: `internal/video/motor/cortes.go` (`RenderizarCortes`).
Como vai interferir: resolve G02, dá entrada confiável à distribuição e à revisão.
Plano: 1) Definir struct. 2) Gravar ao fim de `RenderizarCortes`. 3) Teste com executor fake. 4) Schema `manifesto-shorts.v1.json`.

### M02 • Seleção de cortes por ritmo de fala
Qual é a melhoria: escolher janelas pelos limites de frase (`data/timings.json`) em vez de só somar durações de shots.
Onde deve ser implementada: `SugerirCortes` (`cortes.go:44`).
Como vai interferir: evita cortar no meio de uma frase.
Plano: 1) Receber `Timings`. 2) Fechar janela na próxima fronteira de linha. 3) Teste com timings sintéticos.

### M03 • Teste de contrato DAG ↔ CLI ↔ motor
Qual é a melhoria: teste que garante subcomando, artefato e nomes de saída do filho.
Onde deve ser implementada: `internal/cli/video_render_etapas_test.go`.
Como vai interferir: pega G01, G02, G03.
Plano: 1) Ler o DAG. 2) Comparar com lista central. 3) `go test ./internal/cli`.

## 4. Hipóteses a verificar

H1 • `PrepararCortes` falha com "lista de cortes vazia" quando `timeline.json` é de batidas. Provar: teste em `internal/video/motor` com `render.Timeline` serializada.
H2 • Os shorts reais saem em `short-01.mp4`. Provar: `legoloop video-render cortes --projeto <demo>` em cópia descartável.
H3 • O sub-loop do pai não copia entradas. Provar: `studiodoc.DerivePorts` do filho em teste.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `executar` (16:9) em vez de `cortes` (9:16) | `pipeline.dag.json` n01 |
| G02 | CRÍTICO | `corte_01.mp4` e `manifesto.json` nunca são gerados | `pipeline.dag.json`, `cortes.go:71,261` |
| G03 | CRÍTICO | `cortes` exige timeline do motor; DAG não tem `motor` | `cortes.go:83`, `schemas.go:224` |
| G04 | ALTO | Entradas incompletas; shorts apagados | `subloop.go:26,243`, `cortes.go:88-198` |
| G05 | ALTO | `stop_gate` sem aprovação humana | `pipeline.dag.json` n02 |
| G06 | MÉDIO | `--min` e `--max` são flags mortas | `video_render_etapas.go:162-193` |
| G07 | MÉDIO | Requisitos incompletos (Python/motor) e `ffmpeg` opcional | `pipeline.dag.json` |
| G08 | MÉDIO | Sem gate de formato; sem teste da CLI de cortes | `pipeline.dag.json`, `video_render_etapas_test.go` |
| G09 | MÉDIO | SKILL sem `--allow-scripts`; triagem; `spec_ref` | `SKILL.md`, `triagem.json` |
| G10 | BAIXO | Configuração e cartão fixo | `pipeline.dag.json`, `cortes.go:69` |
| G11 | MÉDIO | Render dos shorts com `--sem-checagem` | `cortes.go:262` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 5 • BAIXO 1 • Melhorias 3.
