# Análise • processo `legoloop-video-render-mix`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-render-mix/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-render-mix/SKILL.md` e `comandos/legoloop-legoloop-video-render-mix.md`.
- O pai `legoloop-video-render` (DAG, SKILL, `anticorpos.json`) e os irmãos `-voz`, `-timeline`, `-cortes`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go` (`evalGate`, `prompter`), `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_alias.go`, `internal/cli/video_render_etapas.go` (`rodarMix`), `internal/video/render/mix.go`, `mix_exec.go` (`ExecutarMix`, `gravarSaidasMix`), `render_exec.go` (`ExecutarRender`).

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-render-mix/pipeline.dag.json` → `✓ legoloop-video-render-mix v1.0.0 — 2 nós válidos, sem ciclos`.
- `bin/legoloop.exe exec --help`: sem `--etapa`.
- `grep` por `mix.mp3`, `legenda.srt`, `renders/v1.mp4`, `soundtrack.wav` em `internal/` e `cmd/`.

Limites: não executei o processo (precisa de `ffmpeg` e de um projeto com `data/timings.json`, `timeline.json`, ativos sonoros). Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_render_video_mix` (`type: script`, `legoloop video-render executar --projeto .`, artefato `renders/v1.mp4`) e `n02_stop_gate_mix` (`stop_gate`, artefato `legenda.srt`, gate `file_exists`).

A descrição diz "renderiza o video final mp4 e legendas srt" e o nó se chama "Renderizacao e mixagem audiovisual via ffmpeg". Entrada declarada: `timeline.json`. Requisito: `ffmpeg` (`obrigatorio: false`).

Quem chama: o pai (`sub03_mix`, artefato `mix.mp3`), o pré-voo agregado e o operador.

O subcomando que mixa é `legoloop video-render mix` (`video_render_etapas.go:69`, `rodarMix`): mixa voz, SFX e trilha em `audio/soundtrack.wav`, mede loudness e grava `data/mix.json` e `timeline.json` (`mix_exec.go:199-205`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-render executar`, que CONSOME o `soundtrack.wav` que o mix deveria produzir (dependência invertida)

O gap encontrado: `executar` renderiza o master 16:9 e exige `audio/soundtrack.wav` já pronto. Esse arquivo é a saída do `video-render mix`, que este processo nunca chama.

Onde está: `pipeline.dag.json`, nó `n01_render_video_mix` (`command`, `ref`); `internal/video/render/render_exec.go:31`; `internal/video/render/mix_exec.go:199-205`; `internal/cli/video_alias.go:48`.

Evidência real:
- `render_exec.go:31`: `p.soundtrack, err = existeArquivo(projDir, "audio/soundtrack.wav")`; falta o arquivo → erro `bloqueio`.
- `mix_exec.go:203`: `{"audio/soundtrack.wav", soundtrack}` é gravado por `gravarSaidasMix`, chamado por `ExecutarMix`.
- `usoVideoRender` (`video_alias.go:14-25`): `mix --projeto DIR  mixa voz, SFX e trilha em audio/soundtrack.wav`.

Como interfere no resultado final: o nó falha na primeira execução (sem `soundtrack.wav`). Se o arquivo existir de outra execução, o nó renderiza com o áudio velho, sem rodar o mix nem o gate de loudness (`-14 ± 0,5 LUFS`, pico ≤ `-1,5 dBTP`, `mix.go:18-19` e `mix_exec.go:208-210`).

Como eliminar, passo a passo:
1. No n01: `command` = `["legoloop","video-render","mix","--projeto","${PROJETO}"]`; `ref` = `legoloop video-render mix`; artefato `audio/soundtrack.wav`.
2. Se a intenção é também renderizar, criar um segundo nó (`motor`, ver `analise_legoloop-video-render.md` G06) depois do mix.
3. `legoloop validate processos/legoloop-video-render-mix/pipeline.dag.json`.
4. Teste em `internal/cli/video_render_etapas_test.go`: o subcomando do n01 é `mix`.

### G02 • CRÍTICO • O pai espera `mix.mp3`; o CLI grava `audio/soundtrack.wav`; nenhuma entrada entra no sub-loop

O gap encontrado: `sub03_mix` do pai declara `output.artifact: mix.mp3` e `context_in: [timeline.json]`, sem `inputs` nem `sub_artifact`. O filho declara `renders/v1.mp4`. O CLI grava `audio/soundtrack.wav`. Três nomes diferentes para a mesma saída.

Onde está: `processos/legoloop-video-render/pipeline.dag.json` nó `sub03_mix`; `internal/orchestrix/subloop.go:127`, `:225`, `:243`, `:26`.

Evidência real:
- `grep -rn 'mix\.mp3' internal cmd --include=*.go` (sem testes): 0 linhas.
- Sem `sub_artifact`, `subArtifact` devolve `mix.mp3`; `finalizeSubloop` lê esse caminho na pasta do filho, que só teria `renders/v1.mp4` ou `audio/soundtrack.wav`. Erro esperado: `artefato final "mix.mp3" não produzido pelo sub-loop`.
- O `ExecutarMix` lê `timeline.json` (`mix_exec.go:22`) e `CarregarContratos` (projeto, marca, script, cenas, sprites). O pai só declara `timeline.json`; `matchConsumes` (`internal/studiodoc/ports.go:86`) não acha o `ref` (`grep -n 'video-render' internal/graph/*.go`: 0 linhas), então por código nada é copiado.

Como interfere no resultado final: pelo pai, o mix nunca roda com dados e o nó reprova por contrato.

Como eliminar, passo a passo:
1. Pai `sub03`: `output.artifact`/`sub_artifact` = `audio/soundtrack.wav`; `inputs` = `projeto.json`, `marca.json`, `script.json`, `cenas.json`, `elenco.json`, `timeline.json`, `data/timings.json`, `audio/voice.wav` e os ativos sonoros (`internal/video/render/ativos_sonoros.go`).
2. Reter `data/mix.json` e o `timeline.json` reescrito (G03).
3. Teste com executor fake em `internal/orchestrix/subloop_artefato_test.go`.

### G03 • ALTO • O mix reescreve `timeline.json`, mas o pai não promove essa versão; cortes usam a timeline sem SFX

O gap encontrado: `ExecutarMix` grava `timeline.json` atualizado (com os eventos de SFX) junto com `soundtrack.wav` e `data/mix.json`. O filho só devolve um artefato ao pai. O `timeline.json` e o `data/mix.json` do filho são apagados.

Onde está: `internal/video/render/mix_exec.go:201-205`; `internal/orchestrix/subloop.go:26`, `:243`; pai `sub04_cortes` (`context_in: [timeline.json]`).

Evidência real: `mix_exec.go:196-205` grava os três arquivos em lote. `finalizeSubloop` grava só `n.Output.Artifact` no pai. O pai passa o `timeline.json` original (do `sub02`) ao `sub04`.

Como interfere no resultado final: os cortes (P3 etapa 8b) e o motor leem uma timeline sem os eventos de SFX e sem o ajuste do mix. O relatório `data/mix.json` (LUFS, pico) some: não há prova do gate de loudness.

Como eliminar, passo a passo:
1. Reter `data/mix.json` e `timeline.json` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` M01/G04).
2. Declarar `timeline.json` e `data/mix.json` como saídas do nó no pai e como entradas do `sub04`.
3. Gate: `has_pattern('data/mix.json','"lufs"')` ou `output.schema` com faixa `-14.5..-13.5`.
4. Teste: depois do mix fake, o pai tem os 3 arquivos.

### G04 • ALTO • O `stop_gate` não pede aprovação e testa `legenda.srt` na raiz, onde ninguém o grava

O gap encontrado: o gate é `file_exists('legenda.srt')`. A legenda real fica em `renders/legenda.srt` e é gravada por `video-render timeline`. O comando `executar` grava `renders/legenda.ass`. O gate não consulta o operador.

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_mix`; `internal/video/render/timeline.go:264` (`renders/legenda.srt`); `internal/video/render/render_exec.go:107,180` (`legenda.ass`); `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`); `internal/runner/runner.go:577`, `:598`.

Evidência real: `grep -rn 'legenda\.srt' internal cmd --include=*.go` (sem testes) acha só `timeline.go:264` e `:355`. Nenhum nó deste processo grava esse arquivo. O gate `file_exists` não chama o `Prompter`.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente. Se alguém copiar a legenda para a raiz, passa sem ninguém ouvir o áudio mixado.

Como eliminar, passo a passo:
1. Trocar o gate por pergunta ao operador (ouvir `audio/soundtrack.wav`) e gravar `data/mix_APROVADO.json` (quem, quando, hash, LUFS).
2. Corrigir o artefato para `renders/legenda.srt` e declará-lo como entrada vinda do `-timeline`.
3. Teste do runner com `Prompter` fake.
4. `exec --non-interactive` deve bloquear (`nonIntPrompter`, `runner.go:594`).

### G05 • ALTO • Três produtores de `timeline.json` (timeline, mix, motor) e nenhum anticorpo no filho

O gap encontrado: `video-render timeline` (`timeline.go:265`), `video-render mix` (`mix_exec.go:203`) e `video-render motor` (`motor/ponte.go:166`, `Gerar`) gravam `timeline.json` com formatos que podem diferir. O pai registra `anticorpos.json` regra 2 ("timeline.json sobrescrita por dois produtores"), mas este filho tem `dominio: []`.

Onde está: `internal/video/render/timeline.go:259-266`, `mix_exec.go:196-205`, `internal/video/motor/ponte.go:156-166`; `processos/legoloop-video-render/anticorpos.json`; `processos/legoloop-video-render-mix/anticorpos.json`.

Evidência real: leitura dos três pontos; `grep -rn '"timeline.json"' internal/video --include=*.go` (sem testes) lista os três gravadores: `timeline.go:265`, `mix_exec.go:203`, `motor/ponte.go:166` (mais o leitor `cortes.go:84` e a cópia por corte em `cortes.go:208`).

Como interfere no resultado final: a ordem de execução decide qual `timeline.json` fica no disco. Rodar o mix de novo depois do motor reescreve a timeline do motor.

Como eliminar, passo a passo:
1. Copiar a regra de ordem para o `anticorpos.json` deste filho (assinatura, causa raiz, antídoto).
2. Adicionar gate que confira o formato do `timeline.json` após o mix (`has_pattern` no campo esperado).
3. Longo prazo: nomes distintos por produtor (ver `analise_legoloop-video-render-timeline.md`, G04).

### G06 • MÉDIO • Gates e rastreio não refletem os ACs de mix; `spec_ref` errado

O gap encontrado: o pai usa `spec_ref: AC-E02.1` (síntese de voz) para o mix. Os ACs de mix são `AC-E04.1` (ducking), `AC-E04.2` (SFX), `AC-E04.3` (loudness EBU R128), `AC-E04.4`, `AC-E04.5` (margem de pico). O DAG não verifica nenhum deles.

Onde está: `processos/legoloop-video-render/pipeline.dag.json` nó `sub03_mix`; filho sem `spec_ref`; `docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md:300-320`.

Evidência real: `grep -n 'AC-E04' docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md` mostra `AC-E04.1..5` nas linhas 300-320. As constantes do código (`mix.go:18-19`: `AlvoLUFS = -14.0`, `ToleranciaLUFS = 0.5`) não aparecem no DAG.

Como interfere no resultado final: o rastro AC→nó fica falso; a verificação de loudness depende só do Go e some se o nó chamar outro comando (G01).

Como eliminar, passo a passo:
1. `spec_ref: AC-E04.1,AC-E04.2,AC-E04.3,AC-E04.5` no pai e no filho.
2. Gate do nó lê `data/mix.json` (G03).
3. Teste: cada `spec_ref` existe na spec.

### G07 • MÉDIO • `ffmpeg` opcional, SKILL sem `--allow-scripts`, triagem e comandos inexistentes

O gap encontrado: o requisito `ffmpeg` tem `obrigatorio: false`, mas o mix mede loudness com ffmpeg (`mix.go:40`, `:96` `ebur128`). A SKILL manda `legoloop exec legoloop-video-render-mix` sem `--allow-scripts`; o nó é `script`. A triagem tem `--etapa` e slashes inexistentes. `comandos/` tem um arquivo com nome duplicado (`legoloop-legoloop-...`). A SKILL não tem `consumes/produces/artifact/gate`.

Onde está: `pipeline.dag.json` (`requisitos`); `skills/legoloop-video-render-mix/SKILL.md`; `triagem.json`; `internal/orchestrix/backends.go:243-246`.

Evidência real: `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`; `mix.go:96`: erro `nao encontrado na saida do ebur128`.

Como interfere no resultado final: o pré-voo passa sem ffmpeg e o mix falha tarde; o comando oficial falha na primeira chamada; a triagem roteia para vazio.

Como eliminar, passo a passo:
1. `ffmpeg` com `obrigatorio: true`.
2. Corrigir SKILL e comando para `legoloop exec legoloop-video-render-mix --allow-scripts --workdir <projeto>`.
3. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.
4. Documentar na SKILL entradas, saídas e gate de loudness.

### G08 • BAIXO • Rastreio e configuração

O gap encontrado: `routing: sonnet` em nós sem modelo; `anticorpos.json` e `memoria_execucao.json` vazios; nome do nó e descrição prometem "video final mp4" para uma etapa que (corrigida) gera áudio.

Onde está: `pipeline.dag.json`, `memoria_execucao.json`.

Evidência real: `runScript` (`backends.go:243`) e o `case dag.TypeStopGate` não chamam `o.routes`; `description` do DAG: "renderiza o video final mp4 e legendas srt".

Como interfere no resultado final: confusão entre as etapas mix e render; falsa expectativa de custo.

Como eliminar, passo a passo:
1. Reescrever `name` e `description` ("mixagem de voz, SFX e trilha com loudness medido").
2. `routing: {mode: manual, model: none}`.

## 3. Melhorias e sugestões

### M01 • Gate numérico de loudness no DAG
Qual é a melhoria: gate lê `data/mix.json` (`lufs`, `true_peak_dbtp`) e exige `-14 ± 0,5` e `≤ -1,5`.
Onde deve ser implementada: `output.schema` do nó e `schemas/mix.v1.json`.
Como vai interferir: defesa em profundidade; arquivo antigo ou editado reprova.
Plano: 1) Extrair campos de `RelatorioMix` (`mix.go:83-84`). 2) Escrever o schema com `minimum`/`maximum`. 3) Teste com `lufs: -9`.

### M02 • Prévia de áudio para o Stop-Gate
Qual é a melhoria: gerar um trecho `.wav` de 15 s com a voz sobre a trilha para o operador ouvir.
Onde deve ser implementada: nó `script` antes do `stop_gate`.
Como vai interferir: aprovação humana com evidência.
Plano: 1) Recortar com ffmpeg do `soundtrack.wav`. 2) Gravar `renders/previa_mix.wav`. 3) Citar o caminho no prompt do gate.

### M03 • Teste de contrato DAG ↔ CLI
Qual é a melhoria: afirmar que n01 chama `mix` e grava os três arquivos declarados.
Onde deve ser implementada: `internal/cli/video_render_etapas_test.go`.
Como vai interferir: pega G01, G02, G04.
Plano: 1) Ler o DAG. 2) Lista central de saídas por subcomando. 3) `go test ./internal/cli`.

## 4. Hipóteses a verificar

H1 • `executar` falha sem `audio/soundtrack.wav`. Provar: rodar `legoloop video-render executar --projeto <pasta vazia>` e ler o erro (`bloqueio`).
H2 • O pai passa ao `sub04` a timeline original. Provar: teste com executor fake que compara o `timeline.json` visto pelo `sub04` com o gravado pelo mix.
H3 • O gate de loudness reprova trilha com BGM alta. Provar: `legoloop video-render mix` com BGM sintética em projeto de teste.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `executar`, que consome o `soundtrack.wav` do mix | `pipeline.dag.json` n01, `render_exec.go:31` |
| G02 | CRÍTICO | Pai espera `mix.mp3`; CLI grava `soundtrack.wav`; sem entradas | `legoloop-video-render/pipeline.dag.json`, `subloop.go` |
| G03 | ALTO | `timeline.json` e `mix.json` do mix não chegam ao pai | `mix_exec.go:201`, `subloop.go:243` |
| G04 | ALTO | `stop_gate` sem aprovação; `legenda.srt` fantasma | `pipeline.dag.json` n02 |
| G05 | ALTO | Três produtores de `timeline.json`; sem anticorpo no filho | `timeline.go:265`, `mix_exec.go:203`, `ponte.go:166` |
| G06 | MÉDIO | `spec_ref` errado; ACs de mix sem gate | `legoloop-video-render/pipeline.dag.json` |
| G07 | MÉDIO | `ffmpeg` opcional; SKILL sem `--allow-scripts`; triagem inexistente | `pipeline.dag.json`, `SKILL.md`, `triagem.json` |
| G08 | BAIXO | Rastreio e configuração | `pipeline.dag.json` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
