# Análise • processo `legoloop-video-animado`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; um DAG de experimento ficou só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-animado/` inteiro: `pipeline.dag.json` (5 nós), `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`. Não existe `legoloop-video-animado.processo.json` nem `*.studio.json`.
- `skills/legoloop-video-animado/SKILL.md` e `comandos/legoloop-legoloop-video-animado.md`.
- Os 4 subprocessos do DAG (`legoloop-video-roteiro`, `-ativos`, `-render`, `-distribuicao`) e os 10 sub-subprocessos que eles chamam (`*-entrevista`, `*-descoberta`, `*-redacao`, `*-elenco`, `*-cenarios`, `*-storyboard`, `render-voz`, `render-timeline`, `render-mix`, `render-cortes`, `distribuicao-*`).
- Motor: `internal/orchestrix/subloop.go`, `orchestrix.go`, `backends.go`; `internal/runner/runner.go`, `retry.go`, `isolated.go`; `internal/dag/provenance.go`, `types.go`; `internal/studiodoc/ports.go`; `internal/gate/gate.go`; `internal/cli/video_alias.go`; `internal/video/render/render_exec.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-animado/pipeline.dag.json` → `✓ ... sem ciclos`, camadas 1 a 5.
- `ls`/`jq`/`grep` nos arquivos citados; `ls` dos caminhos do `context_in`.
- Experimento controlado FORA do repositório (scratchpad `exp1/pipeline.dag.json`, 2 nós: `ffmpeg -flag_inexistente_xyz` com gate `file_exists`, e um `stop_gate` com gate `file_exists`). Ele prova o comportamento do motor para scripts que falham e para Stop-Gates (G03 e G05). O processo `video-animado` em si NÃO foi executado.

Limite honesto: a produção real de vídeo (voz neural, Whisper, ffmpeg, Postiz, Flow) não foi exercitada. O que depende disso está na seção 4.

## 1. Como o processo funciona hoje (resumo)

Macroprocesso de 5 nós, sequencial, sem nenhum nó `skill`:
- `n01_video_roteiro` (subprocesso, ref `legoloop-video-roteiro`) → `script.json`.
- `n02_video_ativos` (subprocesso) → `cenas.json`.
- `n03_video_render` (subprocesso) → `render.mp4`.
- `n04_video_distribuicao` (subprocesso) → `acervo/aprendizado.md`.
- `n05_prova_reproducao` (script: `legoloop video-render executar --projeto .`) → `renders/cena1.mp4`, gate `exit_code == 0`.

Todos os nós têm `execution.mode: isolated`, `context_in`/`context_out` e gate `file_exists(...)`. Nenhum nó declara `inputs`.

Cada nó subprocesso roda `runSubloop` (`subloop.go:17`): pasta temporária estéril, copia só `n.Inputs` ou o `Consumes` derivado, roda o sub-DAG, lê UM artefato (`subArtifact`, `subloop.go:225`) e grava no pai. Cada subprocesso, por sua vez, é feito de subprocessos e, na folha, de pares `script` + `stop_gate` (ex.: `render-voz`: `n01_sintetizar_voz` + `n02_stop_gate_voz`).

Quem chama: `legoloop exec legoloop-video-animado` (skill) ou o Studio. O CLI `legoloop video-animado` só implementa `prevoo` (`internal/cli/video_alias.go`, `cmdVideoAnimado`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Todo Stop-Gate das folhas exige um arquivo que nenhum nó cria, e não pede aprovação humana

O gap encontrado: os 10 sub-subprocessos terminam em um nó `stop_gate` cujo `output.gate` é `file_exists('<arquivo>')`. O motor não executa nada num `stop_gate` e o gate não contém `prompt(...)`. O arquivo nunca aparece, então o gate reprova. Se o arquivo existisse por acaso, o gate aprovaria sem nenhum humano.

Onde está: `processos/legoloop-video-render-voz/pipeline.dag.json` nó `n02_stop_gate_voz` (gate `file_exists('timings.json')`); idem `n02_stop_gate_cortes` (`renders/shorts/manifesto.json`), `n02_stop_gate_timeline` (`timeline_aprovada.json`), `n02_stop_gate_mix` (`legenda.srt`); `legoloop-video-roteiro-*` (`marca.json`, `pauta.json`, `plano.md`); `legoloop-video-ativos-*` (`sprites/elenco_aprovado.json` etc.); `legoloop-video-distribuicao-*` (`review/v1_aprovado.json` etc.). Motor: `internal/orchestrix/orchestrix.go:116-118`.

Evidência real:
- `jq` nos 10 DAGs: último nó de cada um é `type: stop_gate`, `output.gate = file_exists(...)`, sem `prompt(`.
- Código: `orchestrix.go:116-118`: `case dag.TypeStopGate: // Barreira humana: o Execute não faz nada. O runner avalia o prompt do gate depois.` O gate só tem `file_exists`, não há prompt.
- Experimento (scratchpad `exp1`): nó `n02` `stop_gate` com gate `file_exists('aprovado.json')` → saída real: `"status": "gate_failed", "error": "gate não satisfeito: file_exists('aprovado.json')"`.

Como interfere no resultado final: cada sub-loop falha no seu último nó. `runSubloop` devolve erro (`subloop.go:36-38`, `buildFailedResult`). Logo `n01_video_roteiro` falha e o macroprocesso para na primeira camada. Nenhum vídeo é produzido.

Como eliminar, passo a passo:
1. Em cada um dos 10 DAGs de folha, trocar o gate do `stop_gate` por `file_exists('<entrada que o humano revisa>') && prompt('Aprovar <etapa>?')` (mesmo padrão de `legoloop-video-edition` nó `n04_sg_revisao_corte`).
2. Decidir o artefato de saída do `stop_gate`: o motor não o grava. Ou o nó anterior grava `*_aprovado.json`, ou o runner passa a gravar um carimbo de aprovação (`internal/runner/runner.go`, `postExecAndPromote`).
3. Verificação: `bin/legoloop.exe validate processos/<folha>/pipeline.dag.json` e `bin/legoloop.exe run <folha> --yes --allow-scripts` num projeto descartável.
4. Teste de regressão em `internal/dag`: todo nó `stop_gate` precisa de `prompt(` no gate.

---

### G02 • CRÍTICO • O processo aborta antes do primeiro nó: `context_in` sem origem ("arquivo fantasma")

O gap encontrado: `runner.Run` valida a proveniência de todos os `context_in` antes de executar (`runner.go:129`). Três nós declaram entradas que não existem e nenhum ancestral produz.

Onde está: `n01_video_roteiro.context_in = ["projeto.json"]`; `n02_video_ativos.context_in` contém o glob literal `inventario/video/estilos/*/estilo.json`; `n05_prova_reproducao.context_in` contém `renders/cena1.mp4`, que é a própria saída do nó (`context_out`).

Evidência real:
- `ls projeto.json 'inventario/video/estilos/*/estilo.json' timeline.json renders/cena1.mp4` na raiz do repositório → `No such file or directory` nos quatro.
- `internal/dag/provenance.go:26-30`: se o arquivo não existe e `isProducedByAncestors` é falso, devolve `"... arquivo fantasma"`. `fileExists` usa `os.Stat` do caminho literal, então o glob nunca casa (`provenance.go:36-40`). `searchAncestors` só olha ancestrais, nunca o próprio nó.
- `legoloop validate` aprova o DAG (`✓ ... sem ciclos`): a checagem de proveniência só roda na execução (`runner.go:129`).

Como interfere no resultado final: `legoloop exec legoloop-video-animado` na raiz do repositório termina em erro de configuração antes de gastar um token. Se o usuário criar um projeto com `projeto.json`, o glob e o `renders/cena1.mp4` continuam bloqueando.

Como eliminar, passo a passo:
1. `n01`: criar `projeto.json` como saída de um nó anterior (a entrevista) ou remover o `context_in` (a entrevista é quem cria `projeto.json`; o contexto de entrada é vazio).
2. `n02`: trocar o glob por um caminho real (`inventario/video/estilos/<estilo>/estilo.json`) ou por um diretório e declarar `inputs`; o motor não expande glob.
3. `n05`: remover `renders/cena1.mp4` do `context_in` (é saída) e deixar `timeline.json`.
4. Acrescentar a `internal/cli` (`validate`) a chamada de `ValidateProvenance` para o `validate` acusar o problema. Verificar com `bin/legoloop.exe validate`.

---

### G03 • CRÍTICO • Os subprocessos não recebem entradas e devolvem só um arquivo; o contrato de artefatos entre pai e filhos não fecha

O gap encontrado: nenhum nó `subprocesso` declara `inputs`. O motor só copia para a pasta estéril `n.Inputs` ou o `Consumes` derivado (`subloop.go:127-156`). Para estes filhos o `Consumes` derivado é `Artifact:Any`, que é descartado. Resultado: o filho começa vazio. Além disso o motor lê apenas o artefato `output.artifact` (ou `sub_artifact`) e ignora `context_out`.

Onde está: os 4 nós subprocesso do pai; e a cascata de sub-subprocessos (`legoloop-video-render` nós `sub01_voz`..`sub04_cortes`).

Evidência real:
- `jq` em `pipeline.dag.json`: `inputs: null` nos 4 nós; `context_in` presente (`projeto.json`, `script.json`, `cenas.json`, `render.mp4`).
- `subloop.go:127-156` (`collectSubloopInputs`) usa só `n.Inputs`/`Consumes`; `internal/studiodoc/ports.go:84-95` devolve `AnyArtifact` quando `matchConsumes` não acha o `ref` no catálogo; `grep -n 'video-render\|legoloop-video' internal/graph/*.go` não encontra nada.
- `n03_video_render`: pai espera `render.mp4` e `timeline.json`; o filho `legoloop-video-render` termina em `sub04_cortes`, com artefato `renders/shorts/corte_01.mp4`. Sem `sub_artifact`, `finalizeSubloop` (`subloop.go:243`) procura `render.mp4` dentro do filho e falha com `artefato final "render.mp4" não produzido pelo sub-loop`. Os outros três pares fecham no nome (`script.json`, `cenas.json`, `acervo/aprendizado.md`).
- Todas as folhas de render rodam o MESMO comando `legoloop video-render executar --projeto .` (`render-voz` `n01_sintetizar_voz`, `render-timeline` `n01_compor_timeline`, `render-mix` `n01_render_video_mix`, `render-cortes` `n01_cortes_verticais`). Esse comando carrega `projeto.json`, `audio/*`, etc. (`render_exec.go:51 CarregarContratos`) e grava `renders/v1.mp4` (`render.go:393 nomeDaSaida`); nenhuma folha recebe esses arquivos e nenhuma delas gera `voz.mp3`, `timeline.json` ou `mix.mp3`.

Como interfere no resultado final: mesmo que o G01 e o G02 sumam, o filho roda em pasta vazia. O `video-render executar` falha por falta de contratos, ou grava `renders/v1.mp4` em vez do artefato declarado. O pai nunca recebe `render.mp4`.

Como eliminar, passo a passo:
1. Em cada nó subprocesso do pai, declarar `inputs` explícitos (`projeto.json`, `script.json`, `cenas.json`, `render.mp4`, conforme o nó).
2. Em `n03_video_render`, acrescentar `"sub_artifact": "renders/v1.mp4"` (ou alinhar o `output.artifact` do pai ao último nó real do filho).
3. Separar as 4 etapas de render em subcomandos distintos (`video-render voz|timeline|mix|cortes` já existem em `internal/cli/video_alias.go`) e usar cada um na folha correspondente, em vez de 4 vezes `executar`.
4. Teste em `internal/artefato`: para cada `subprocesso`, o `subArtifact` do pai tem de ser igual ao artefato final do filho (`studiodoc.DerivePorts`). Verificar com `go test ./internal/artefato`.

---

### G04 • ALTO • O nó `n05_prova_reproducao` não prova nada: grava a mensagem do comando como se fosse `renders/cena1.mp4`

O gap encontrado: o nó roda `video-render executar`, que grava `renders/v1.mp4`, mas o artefato declarado é `renders/cena1.mp4`. Como `cena1.mp4` não existe, o `runScript` grava o stdout do comando (texto) nesse caminho (`backends.go:261`). O gate `exit_code == 0` aprova.

Onde está: `n05_prova_reproducao` (`output.artifact = renders/cena1.mp4`, gate `exit_code == 0`); `internal/orchestrix/backends.go:261-263`; `internal/cli/video_alias.go` (`cmdVideoRenderExecutar` imprime `render concluído: encoder %s, %.1f LUFS, %d saídas`).

Evidência real:
- `backends.go:261`: `if !artifactExists(root, n.Output.Artifact) { err = writeArtifact(root, n.Output.Artifact, out) }`.
- `render.go:393-398`: nome da saída é `v<N>.mp4`, nunca `cena1.mp4`.
- A SKILL descreve o nó como "Gate final de prova ... validação da cena renderizada com ritmo de 12 a 21 cortes por minuto e aprovação humana". O nó não mede ritmo e não tem `stop_gate`.

Como interfere no resultado final: o selo de "prova em vídeo real com ritmo no alvo" é falso. Um arquivo de texto com extensão `.mp4` passa pelo gate.

Como eliminar, passo a passo:
1. Trocar o comando por um verificador que meça o ritmo (`scripts/verificar_video.py` existe no repositório) e grave um relatório JSON.
2. Mudar o `output.artifact` para o relatório real, ou renomear o MP4 produzido para `renders/cena1.mp4` antes do gate.
3. Gate novo: `file_exists('renders/v1.mp4') && exit_code == 0 && prompt('Aprovar a cena renderizada (12 a 21 cortes/min)?')`.
4. Verificar com `legoloop validate` e `ffprobe` no arquivo gerado.

---

### G05 • ALTO • Script que falha (exit ≠ 0) é aprovado quando o gate é `file_exists`

O gap encontrado: `runScript` grava o stdout como artefato mesmo quando o comando falha. Depois de 2 tentativas, o runner avalia o gate com o exit code real, mas os gates de todos os nós script deste processo (nas folhas) são `file_exists`, que ignora o exit code.

Onde está: `internal/orchestrix/backends.go:243-266` (`runScript`), `internal/runner/runner.go:387-410` e `506-520` (`handleAndonResult`, `finalStatus`). Afeta as folhas `n01_*` de render, ativos e distribuição.

Evidência real: experimento no scratchpad (`exp1`): `ffmpeg -flag_inexistente_xyz` com gate `file_exists('saida.txt')`. Saída real do `legoloop run ... --allow-scripts --json`: `"id": "n01", "status": "passed", "exit_code": 2880417800`, nota `andon_cord: limite de 2 tentativas esgotado para nó "n01": %!w(<nil>)`, e `saida.txt` criado com 0 byte.

Como interfere no resultado final: uma falha de render ou de publicação vira "passou" com artefato vazio. Soma-se ao G03: o artefato de texto/vazio segue adiante.

Como eliminar, passo a passo:
1. No motor (`runner.go`, `execNode`): se `res.ExitCode != 0` e não houve erro de execução, marcar `StatusError` antes de avaliar o gate. Teste em `internal/runner`.
2. Em `backends.go:261`, só gravar stdout como artefato quando `code == 0`.
3. Corrigir a mensagem `%!w(<nil>)` em `retry.go:34` (`%w` com erro nulo).
4. Enquanto isso, nos DAGs, usar gate `file_exists(...) && exit_code == 0`. Verificar repetindo o experimento.

---

### G06 • MÉDIO • Anticorpos copiados de outro domínio e que o motor nunca aplicaria

O gap encontrado: `anticorpos.json` registra A21 (`fieldsComAspas` em `plangen`), A18 (`semWorkerEncerrado` em `swarm`) e `palette-overflow-set-office` (calendário do set office). Nenhum tem relação com vídeo animado. Além disso o motor só injeta anticorpos em nós `skill` (`orchestrix.go:156`), e este processo não tem nós `skill`.

Onde está: `processos/legoloop-video-animado/anticorpos.json` e `ANTICORPOS.md`; `internal/orchestrix/orchestrix.go:154-158`.

Evidência real: `cat anticorpos.json` (3 entradas, `recorrencias: 1`); `grep -n InjectPreventiveContext internal/orchestrix/*.go` só encontra `orchestrix.go:29` e `:156` (`prepareSkillPrompt`).

Como interfere no resultado final: o banco dá falsa sensação de proteção. Os erros reais deste processo (G01 a G05) não estão registrados e nada os previne.

Como eliminar, passo a passo:
1. Remover as 3 entradas alheias de `anticorpos.json` e `ANTICORPOS.md`.
2. Registrar os anticorpos reais: Stop-Gate sem prompt, `sub_artifact` ausente, script com exit ≠ 0 aprovado.
3. Verificar com `legoloop anticorpos` (comando existe em `cli.go:168`).

---

### G07 • MÉDIO • `limits.max_attempts: 3` não é honrado

O gap encontrado: todos os nós declaram `limits.max_attempts: 3`; o motor usa a constante 2.

Onde está: `pipeline.dag.json` (todos os nós, `limits.max_attempts`); `internal/runner/retry.go:11` (`const MaxNodeRetries = 2`).

Evidência real: `grep -rn 'MaxAttempts\|max_attempts' --include=*.go internal` (sem `_test`) não encontra nenhum uso; o experimento mostrou `limite de 2 tentativas esgotado`.

Como interfere no resultado final: o contrato do DAG diz 3, o comportamento é 2. Em nós que custam render ou chamada paga, a diferença muda custo e resiliência.

Como eliminar, passo a passo:
1. Ler `n.Limits.MaxAttempts` em `ExecuteWithAndon` (`retry.go:15`), com padrão 2.
2. Teste em `internal/runner/retry_test.go` com `max_attempts: 3`.
3. Ou remover o campo dos DAGs. Verificar com `go test ./internal/runner`.

---

### G08 • BAIXO • Texto sem acentos e divergência de nomes entre DAG, SKILL e triagem

O gap encontrado: SKILL e DAG estão em PT-BR sem acentos ("Macroprocesso Composto de Producao de Video", "Configuracao, Pautas e Roteiro"). O comando da skill se chama `legoloop-legoloop-video-animado` enquanto a triagem usa `/legoloop-video-animado`.

Onde está: `skills/legoloop-video-animado/SKILL.md:15-45`; `pipeline.dag.json` campos `name`/`description`; `triagem.json` `pontos_entrada`; `comandos/legoloop-legoloop-video-animado.md`.

Evidência real: `cat` dos três arquivos (trechos acima). A SKILL também descreve o `n05` como "Stop-Gate ... aprovação humana", mas o DAG tem `type: script`.

Como interfere no resultado final: texto inconsistente e descoberta de comando por nome divergente.

Como eliminar, passo a passo:
1. Acentuar `SKILL.md` e os `name` dos nós do DAG.
2. Alinhar o nome do comando (`comandos/`) com o `/legoloop-video-animado` da triagem.
3. Corrigir a descrição do `n05` (G04). Verificar com `legoloop validate` e `legoloop skills-custo`.

---

### G09 • CRÍTICO • Os 4 subprocessos não são encontrados: o acervo de sub-loops é o cofre `~/.aidd/canonical/processos`, não a pasta `processos/` do repositório

O gap encontrado: `runSubloop` busca o `ref` no `LoopStore`. Em `newOrchestrix` o `LoopStore` é aberto no primeiro acervo do cofre (`caminhos.DirsLeitura(<cofre>)[0]`). O cofre padrão é `~/.aidd/canonical` (`canon.DefaultVault`). Nele só existem 2 processos (`legoloop-canonizar`, `legoloop-diagram-design`). Os processos `legoloop-video-*` estão só no repositório.

Onde está: `internal/cli/commands.go:343-360` (`newOrchestrix`, `resolveVault`), `internal/canon/linker.go:36-42` (`DefaultVault`), `internal/caminhos/nomes.go:71-80` (`DirsLeitura`), `internal/orchestrix/subloop.go:45-54` (`loadSubProcess`); nós n01 a n04 do `pipeline.dag.json`; `comandos/legoloop-legoloop-video-animado.md` (comando sem `--skills`).

Evidência real:
- `ls ~/.aidd/canonical/processos` → `legoloop-canonizar`, `legoloop-diagram-design` (com `.processo.json`). Nenhum `legoloop-video-*`.
- Experimento (scratchpad `exp3`): DAG de 1 nó `type: subprocesso`, `ref: legoloop-video-roteiro`, rodado com `legoloop run pipeline.dag.json --allow-scripts --workdir . --non-interactive --json`. Saída real: `"status":"error","error":"andon_cord: limite de 2 tentativas esgotado ... sub-loop \"legoloop-video-roteiro\" não encontrado: Processo não encontrado"`.
- `processos/legoloop-video-roteiro/pipeline.dag.json` existe no repositório (`ls`).

Como interfere no resultado final: com o comando documentado (`legoloop exec legoloop-video-animado`), o `n01` falha no primeiro acesso ao `LoopStore`, antes de qualquer outro defeito. O `legoloop validate` não acusa, porque não resolve `ref` de subprocesso.

Como eliminar, passo a passo:
1. Fazer o `LoopStore` procurar também na pasta `processos/` do repositório de trabalho (ou do `--processos-dir`), antes do cofre. Arquivo: `internal/cli/commands.go` (`newOrchestrix`).
2. Ou documentar e exigir `--skills <raiz do repositório>` em todo `comandos/*.md` (menos robusto).
3. Acrescentar ao `legoloop validate` a resolução de todo `ref` de `subprocesso` e de `skill` (`internal/cli`, `internal/dag`).
4. Teste: DAG com `subprocesso` cujo `ref` está só em `processos/` deve resolver. Verificar repetindo o experimento `exp3`.

## 3. Melhorias e sugestões

### M01 • Teste de contrato pai e filho para todo macroprocesso composto

Qual é a melhoria: um teste Go que percorre todo DAG com nós `subprocesso` e confere: (a) `sub_artifact` igual ao artefato final do filho, (b) `inputs` cobrem o `context_in`, (c) todo `stop_gate` tem `prompt(`.
Onde deve ser implementada: `internal/artefato/` (junto de `cadeia_fabricacao_test.go`) e `internal/dag`.
Como vai interferir no resultado final: G01 e G03 deixam de reaparecer em qualquer processo composto.
Plano passo a passo: 1. Carregar `processos/*/pipeline.dag.json` com `dag.Parse`. 2. Para cada subprocesso, usar `studiodoc.DerivePorts` no filho. 3. Falhar com a lista de nós divergentes. 4. Rodar `go test ./internal/artefato`.

### M02 • Preflight único antes de gastar tokens

Qual é a melhoria: chamar `ValidateProvenance` e a checagem de binários/arquivos no `legoloop validate` e no `prevoo`.
Onde deve ser implementada: `internal/cli/validate.go` e `internal/prevoo`.
Como vai interferir no resultado final: o G02 aparece no `validate`, não na execução.
Plano passo a passo: 1. Expor `d.ValidateProvenance(root)` no `validate`. 2. Incluir `video-animado prevoo` no `exec` do processo. 3. Teste com um DAG fantasma.

### M03 • Gate de ritmo real

Qual é a melhoria: usar `scripts/verificar_video.py` (existe e tem teste `test_verificar_video.py`) para medir cortes por minuto (12 a 21) e gravar `ritmo.json`.
Onde deve ser implementada: nó `n05_prova_reproducao`.
Como vai interferir no resultado final: o selo de ritmo passa a ser medido, não declarado.
Plano passo a passo: 1. Ler `scripts/verificar_video.py`. 2. Expor como comando do `legoloop`. 3. Trocar o nó e o gate. 4. `python -I scripts/test_verificar_video.py`.

### M04 • Evidência por execução

Qual é a melhoria: gravar `memoria_execucao.json` com a etapa atual (hoje `sessoes: {}` desde 2026-11-26).
Onde deve ser implementada: runner (`registrarEtapaMemoria`, `runner.go`).
Como vai interferir no resultado final: retomada após falha sem repetir etapas caras.
Plano passo a passo: 1. Confirmar quem escreve o arquivo. 2. Escrever `etapa_atual` por nó. 3. Teste de retomada.

## 4. Hipóteses a verificar

- H1: o diretório de trabalho do `exec` define se `projeto.json` existe. Prova: criar projeto descartável e rodar `legoloop exec legoloop-video-animado --workdir <proj>`; ver se o erro de proveniência persiste para o glob e `renders/cena1.mp4`.
- H2: em modo `isolated` com repositório git, `git worktree add --detach` copia todo o repositório por nó. Prova: medir o tempo de um nó subprocesso em `runner/isolated.go:21`.
- H3: o `video-render executar` falha sem `projeto.json`. Prova: rodar o comando num diretório vazio (não suba servidor; use `timeout`).
- H4: a ferramenta externa de TTS e Whisper está instalada. Prova: `legoloop video-animado prevoo`.

Verificado e sem gap: as 4 assinaturas `upstream_signatures` existem (`ls` das 4 rotas: EXISTE); `legoloop validate` aprova; `memoria_execucao.json` está vazio e coerente (`sessoes: {}`).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Stop-Gates das folhas sem prompt e sem arquivo | `processos/legoloop-video-render-*/pipeline.dag.json`, `orchestrix.go:116` |
| G02 | CRÍTICO | `context_in` fantasma aborta a execução | `pipeline.dag.json` n01, n02, n05; `provenance.go:30` |
| G03 | CRÍTICO | Subprocessos sem `inputs` e `sub_artifact` ausente | `pipeline.dag.json` n01 a n04; `subloop.go:127,243` |
| G04 | ALTO | `n05` não prova o vídeo | `pipeline.dag.json` n05; `backends.go:261` |
| G05 | ALTO | Script com exit ≠ 0 passa em `file_exists` | `backends.go:243`; `runner.go:387,506` |
| G06 | MÉDIO | Anticorpos de outro domínio, nunca aplicados | `anticorpos.json`; `orchestrix.go:156` |
| G07 | MÉDIO | `max_attempts: 3` ignorado | `retry.go:11` |
| G08 | BAIXO | Sem acentos e nomes divergentes | `SKILL.md`; `triagem.json` |
| G09 | CRÍTICO | Sub-loops buscados no cofre, não em `processos/` | `commands.go:343`; `subloop.go:45` |

Contagem: CRÍTICO 4 • ALTO 2 • MÉDIO 2 • BAIXO 1 • Melhorias 4.
