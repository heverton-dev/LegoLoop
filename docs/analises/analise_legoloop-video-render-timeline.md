# Análise • processo `legoloop-video-render-timeline`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-render-timeline/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-render-timeline/SKILL.md` e `comandos/legoloop-legoloop-video-render-timeline.md`.
- O pai `legoloop-video-render` (DAG, SKILL, `anticorpos.json`) e os irmãos `-voz`, `-mix`, `-cortes`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go` (`evalGate`, `prompter`), `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_alias.go`, `internal/video/render/timeline.go` (`ExecutarTimeline`, `gravarSaidasTimeline`), `ritmo.go` (`ChecarRitmo`), `internal/video/motor/ponte.go` (`Timeline`, `Gerar`), `internal/video/motor/cortes.go`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-render-timeline/pipeline.dag.json` → `✓ legoloop-video-render-timeline v1.0.0 — 2 nós válidos, sem ciclos`.
- `bin/legoloop.exe exec --help`: sem `--etapa`.
- `ls cmd`: existe `cmd/legoloop` (o requisito de instalação `go install ./cmd/legoloop` é válido).
- `grep` por `timeline_aprovada`, `legenda.srt`, `timeline.json` em `internal/` e `cmd/`.

Limites: não executei o processo (precisa de projeto com `data/timings.json`, `cenas.json` e `elenco.json`). Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_compor_timeline` (`type: script`, `legoloop video-render executar --projeto .`, artefato `timeline.json`) e `n02_stop_gate_timeline` (`stop_gate`, artefato `timeline_aprovada.json`, gate `file_exists`).

Declara 2 entradas (`cenas.json` de `legoloop-video-ativos-storyboard`; `timings.json` de `legoloop-video-render-voz`, comando `legoloop video-render executar`) e 1 requisito (`legoloop` no PATH, obrigatório).

Quem chama: o pai (`sub02_timeline`), o pré-voo agregado e o operador.

O subcomando que compõe a timeline é `legoloop video-render timeline` (`internal/cli/video_alias.go`, `cmdVideoRenderTimeline`). Ele grava `timeline.json` e `renders/legenda.srt` em lote, e só se passar no gate de ritmo (`timeline.go:355-370`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó que compõe a timeline chama `video-render executar` (render ffmpeg), não `video-render timeline`

O gap encontrado: `n01_compor_timeline` roda o master 16:9 em ffmpeg. O subcomando `timeline` existe e não é chamado.

Onde está: `pipeline.dag.json`, nó `n01_compor_timeline` (`command`, `ref`); `internal/cli/video_alias.go:48`.

Evidência real:
- `command: ["legoloop","video-render","executar","--projeto","."]`.
- `usoVideoRender`: `timeline  --projeto DIR   compõe a timeline.json a partir dos contratos do projeto`; `executar ... renderiza o master 16:9 em ffmpeg`.
- `internal/video/render/render_exec.go:31` (`preparar`) lê `timeline.json` e `audio/soundtrack.wav` já prontos: `executar` consome a timeline, não a cria.

Como interfere no resultado final: o nó falha por falta de timeline (ou gera um vídeo no lugar errado). A etapa 7 (composição, batidas, gate de ritmo, legenda) não ocorre.

Como eliminar, passo a passo:
1. No n01: `command` = `["legoloop","video-render","timeline","--projeto","${PROJETO}"]`; `ref` = `legoloop video-render timeline`.
2. `legoloop validate processos/legoloop-video-render-timeline/pipeline.dag.json`.
3. Teste em `internal/cli/video_render_etapas_test.go`: o subcomando do n01 é `timeline`.

### G02 • CRÍTICO • O pai e o filho divergem; nenhum dado entra no sub-loop e a legenda se perde

O gap encontrado: o pai (`sub02_timeline`) declara `context_in: [voz.mp3, cenas.json]` e nenhum `inputs`. O sub-loop roda numa pasta estéril vazia. O filho precisa de `data/timings.json`, `cenas.json`, `elenco.json`, `projeto.json`, `marca.json`, `script.json`. O pai ainda cita `voz.mp3`, que nenhum código produz.

Onde está: `processos/legoloop-video-render/pipeline.dag.json` nó `sub02_timeline`; `internal/orchestrix/subloop.go:127` (`collectSubloopInputs`), `:225`, `:243`, `:26`.

Evidência real:
- `grep -rn 'voz\.mp3' internal cmd --include=*.go` (sem testes): 0 linhas.
- `collectSubloopInputs` copia só `n.Inputs`; sem eles, usa `Consumes` do filho via `matchConsumes` (`ports.go:86`); `grep -n 'video-render' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- `ExecutarTimeline` chama `CarregarContratos` (`timeline.go:361`), que exige os arquivos acima (`internal/video/render/prevoo.go:81-98`).
- `renders/legenda.srt` é gravado no filho (`timeline.go:264`) e apagado com a pasta estáril (`subloop.go:26`). Apenas `timeline.json` sobe ao pai.

Como interfere no resultado final: por pai, a composição roda sem entradas e falha. Mesmo corrigido, a legenda `.srt` não chega ao projeto.

Como eliminar, passo a passo:
1. No pai, `sub02`: `inputs` = `projeto.json`, `marca.json`, `script.json`, `cenas.json`, `elenco.json`, `data/timings.json` e pastas de sprites referenciadas.
2. Reter `renders/legenda.srt` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md`, G04/M01).
3. Trocar `context_in` do pai para os nomes reais.
4. Teste com executor fake (`internal/orchestrix/subloop_artefato_test.go`).

### G03 • ALTO • O `stop_gate` não pede aprovação e testa `timeline_aprovada.json`, que ninguém grava

O gap encontrado: o gate é `file_exists('timeline_aprovada.json')`. O arquivo não é produzido por nó nenhum, e o gate não consulta o operador (o nome promete "cena de 10 s").

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_timeline`; `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577` (`evalGate`) e `:598` (`prompter`).

Evidência real: `grep -rn 'timeline_aprovada' internal cmd`: 0 linhas. `grep -rnE 'cena_10|10 ?s\b|previa' internal/video --include=*.go` (sem testes) só acha prévias de imagens do canal (`internal/video/distribuicao/canal_imagens.go:61-89`); nenhum código gera uma prévia de 10 s da timeline.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente. Se alguém criar o arquivo vazio, passa sem ninguém ter visto a prévia.

Como eliminar, passo a passo:
1. Gerar uma prévia (render de 10 s da timeline) em nó `script` antes do gate.
2. Trocar o gate por pergunta ao operador e gravar `timeline_APROVADA.json` com hash de `timeline.json`.
3. Teste do runner com `Prompter` fake (negar → `gate_failed`).
4. `exec --non-interactive` deve bloquear (`nonIntPrompter`, `runner.go:594`).

### G04 • ALTO • Dois produtores de `timeline.json` com formatos diferentes; o anticorpo registrado no pai não chega a este filho

O gap encontrado: `video-render timeline` grava `timeline.json` no formato de batidas (`render.Timeline`). `video-render motor` grava `timeline.json` no formato do motor (`motor.Timeline`, com `shots`). Quem roda depois sobrescreve. O `anticorpos.json` do pai registra isso, mas este filho tem `anticorpos.json` vazio e o DAG não fixa a ordem nem separa os arquivos.

Onde está: `internal/video/render/timeline.go:258-266`; `internal/video/motor/ponte.go:156-166` (`Gerar`, `os.WriteFile(... "timeline.json" ...)`); `processos/legoloop-video-render/anticorpos.json` (regra 2); `processos/legoloop-video-render-timeline/anticorpos.json` (`dominio: []`).

Evidência real: leitura de `ponte.go:105-125` (tipo `Timeline` com `Shots []Corte`) e de `timeline.go:259-266` (`gravarSaidasTimeline`). Os dois escrevem `timeline.json` na raiz do projeto; `internal/video/render/mix_exec.go:203` grava `timeline.json` de novo ao fim do mix (terceiro produtor, ver `analise_legoloop-video-render-mix.md`).

Como interfere no resultado final: quem consome (`mix`, `cortes`) lê o formato que estiver no disco no momento. Uma segunda execução de `timeline` depois do motor destrói a timeline do motor e quebra os cortes.

Como eliminar, passo a passo:
1. Escolher nomes distintos (`timeline.json` para o motor; `data/timeline_batidas.json` para o Go), em `internal/video/render/timeline.go` e leitores.
2. Ou copiar o anticorpo de ordem para este filho e fazer o gate verificar o formato (`has_pattern('timeline.json','"batidas"')`).
3. Teste: rodar `timeline` após `motor` não muda `timeline.json` do motor.

### G05 • MÉDIO • Gate fraco: `file_exists('timeline.json')` não prova o gate de ritmo nem o formato

O gap encontrado: o código Go garante o ritmo e grava em lote (`gravarEmLote`), mas o gate do DAG só verifica existência. Um `timeline.json` de execução anterior, ou do motor, satisfaz o gate.

Onde está: `pipeline.dag.json` nó n01 (`output.gate`).

Evidência real: `timeline.go:355-356` ("so grava ... se ... passar no gate de ritmo") confirma que a garantia está no código, não no DAG. O DAG tem `file_exists` apenas.

Como interfere no resultado final: após a correção do G01 o risco cai; enquanto o nó chamar `executar`, qualquer arquivo antigo passa.

Como eliminar, passo a passo:
1. Gate composto: `file_exists('timeline.json') && has_pattern('timeline.json','"batidas"')`.
2. `output.schema` com campos `batidas`, `duracao_s`.
3. Teste com timeline do motor no disco esperando reprovação.

### G06 • MÉDIO • Proveniência declarada errada na entrada `timings.json`

O gap encontrado: a entrada `timings.json` diz `comando: legoloop video-render executar` e `produzido_por: legoloop-video-render-voz`. O comando que grava `data/timings.json` é `video-render voz`. O caminho também está sem `data/`.

Onde está: `pipeline.dag.json`, `entradas[1]`; `internal/cli/video_render_etapas.go:53`.

Evidência real: comentário de `rodarVoz` ("grava audio/ e data/timings.json"); `internal/video/motor/cortes.go:88` lê `data/timings.json`. `grep -rn 'Entradas:' internal cmd --include=*.go` (sem testes): nenhum chamador monta `prevoo.Config.Entradas` a partir do DAG, então o campo não é verificado por `exec`.

Como interfere no resultado final: a mensagem de erro de pré-voo, se um dia ativada, manda o operador rodar o comando errado.

Como eliminar, passo a passo:
1. Corrigir para `artefato: data/timings.json`, `comando: legoloop video-render voz`.
2. Declarar também `elenco.json`, `projeto.json`, `marca.json`, `script.json`.
3. Ligar `entradas` ao pré-voo do `exec`.

### G07 • MÉDIO • SKILL manda rodar sem `--allow-scripts`; triagem e comandos inexistentes

O gap encontrado: a SKILL manda `legoloop exec legoloop-video-render-timeline`, mas o nó é `script`. A triagem tem `--etapa` e slashes que não existem. A pasta `comandos/` tem 1 arquivo com nome duplicado (`legoloop-legoloop-...`). A SKILL não tem `consumes/produces/artifact/gate`.

Onde está: `skills/legoloop-video-render-timeline/SKILL.md`; `triagem.json`; `internal/orchestrix/backends.go:243-246`.

Evidência real: `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag. `bin/legoloop.exe exec --help` não tem `-etapa`.

Como interfere no resultado final: o comando oficial falha na primeira chamada; a triagem roteia para vazio.

Como eliminar, passo a passo:
1. Corrigir a SKILL e o comando para `... exec legoloop-video-render-timeline --allow-scripts --workdir <projeto>`.
2. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.
3. Descrever na SKILL entradas, saídas (`timeline.json`, `renders/legenda.srt`) e o gate de ritmo (`AC-E03.4`).

### G08 • BAIXO • Rastreio e configuração

O gap encontrado: o pai usa `spec_ref: AC-E02.1` (síntese de voz) para esta etapa; os ACs corretos são `AC-E03.1` a `AC-E03.5`. Os nós do filho não têm `spec_ref`. `routing: sonnet` em nós sem modelo. `anticorpos.json` e `memoria_execucao.json` vazios. O requisito `legoloop` no PATH é circular: o próprio `legoloop` já está rodando.

Onde está: `pipeline.dag.json` (pai e filho), `anticorpos.json`, `memoria_execucao.json`.

Evidência real: `docs/specs/2026-11-25_SPEC_LEGOLOOP_DIORAMA_RENDER.md:273-293` (`AC-E03.1..5`).

Como interfere no resultado final: auditoria de cobertura de spec fica falsa; ruído.

Como eliminar, passo a passo:
1. `spec_ref: AC-E03.1,AC-E03.4,AC-E03.5` nos nós.
2. `routing: {mode: manual, model: none}`.
3. Trocar o requisito `legoloop` por `ffmpeg` (necessário para a prévia de 10 s do G03).

## 3. Melhorias e sugestões

### M01 • Prévia de 10 s automática antes do Stop-Gate
Qual é a melhoria: nó `script` que renderiza 10 s da timeline para o operador aprovar.
Onde deve ser implementada: novo nó `n01b_previa` neste DAG e subcomando `video-render previa`.
Como vai interferir: o Stop-Gate passa a ter evidência visual real.
Plano: 1) Reaproveitar `render_exec.go` com `--ate 10`. 2) Gravar `renders/previa_10s.mp4`. 3) Apontar o gate para a pergunta ao operador.

### M02 • Schema `timeline.v1`
Qual é a melhoria: `output.schema` para `timeline.json` de batidas.
Onde deve ser implementada: `schemas/timeline.v1.json`, DAG deste filho.
Como vai interferir: distingue os dois formatos (G04) e bloqueia arquivo antigo.
Plano: 1) Extrair campos de `render.Timeline`. 2) Escrever o schema. 3) Teste com os dois formatos.

### M03 • Teste de contrato DAG ↔ CLI
Qual é a melhoria: afirmar que n01 chama `timeline` e que o artefato do DAG é gravado pelo CLI.
Onde deve ser implementada: `internal/cli/video_render_etapas_test.go`.
Como vai interferir: pega G01 e G06.
Plano: 1) Ler os DAGs. 2) Comparar subcomando e artefato com lista central. 3) Rodar `go test ./internal/cli`.

## 4. Hipóteses a verificar

H1 • `timeline` após `motor` sobrescreve o `timeline.json` do motor. Provar: teste que roda os dois em pasta temporária com executores fake e compara o campo `shots`.
H2 • Por código o sub-loop do pai não copia entradas. Provar: `DerivePorts` do filho em teste.
H3 • O gate de ritmo reprova um `diorama-demo` real com falas curtas. Provar: `legoloop video-render timeline --projeto <demo>`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `executar` em vez de `timeline` | `pipeline.dag.json` n01 |
| G02 | CRÍTICO | Pai diverge; nada entra no sub-loop; legenda perdida | `legoloop-video-render/pipeline.dag.json`, `subloop.go` |
| G03 | ALTO | `stop_gate` sem aprovação e com artefato fantasma | `pipeline.dag.json` n02 |
| G04 | ALTO | Dois produtores de `timeline.json`; anticorpo não chega | `timeline.go:258`, `ponte.go:156` |
| G05 | MÉDIO | Gate `file_exists` não prova ritmo nem formato | `pipeline.dag.json` n01 |
| G06 | MÉDIO | Proveniência errada da entrada `timings.json` | `pipeline.dag.json` entradas |
| G07 | MÉDIO | SKILL sem `--allow-scripts`; triagem inexistente | `SKILL.md`, `triagem.json` |
| G08 | BAIXO | Rastreio e configuração | `pipeline.dag.json` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
