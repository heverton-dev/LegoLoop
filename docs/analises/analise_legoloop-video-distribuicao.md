# Análise • processo `legoloop-video-distribuicao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-distribuicao/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-distribuicao/SKILL.md` e `comandos/` (2 arquivos).
- Os 4 filhos: `-revisao`, `-vitrine`, `-agenda`, `-aprendizado` (DAG, triagem, anticorpos, memória, SKILL, comandos).
- Motor: `internal/orchestrix/orchestrix.go` (Execute, `writeArtifact`), `backends.go` (`runScript`, `sterileEnv`), `subloop.go`, `internal/runner/runner.go` e `retry.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_distribuicao.go` (496 linhas, inteiro) e em `internal/video/distribuicao/`: `revisao.go`, `vitrine.go`, `publicar.go`, `aprendizado.go`, `comentarios.go`.
- Spec: `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md` (tabela de ACs).

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate` nos 5 DAGs: todos `✓ ... nós válidos, sem ciclos` (pai: 4 nós `sub01_revisao`→`sub04_aprendizado`; filhos: 2 nós cada).
- Prova do defeito G02, rodada em pasta vazia (scratchpad), sem rede: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- `ls` dos 4 documentos de `upstream_signatures` (todos existem) e do manual `docs/manuals/2026-11-27_MANUAL_VIDEO_DISTRIBUICAO.md`.
- `grep` por `revisao.json`, `vitrine.json`, `agenda.json`, `copys.json`, `copys_aprovadas`, `agendamento`, `v1_aprovado` em `internal/video/distribuicao` e `internal/cli/video_distribuicao.go` (sem testes): 0 linhas cada.
- `bin/legoloop.exe exec --help`: sem `--etapa`.

Limites: não executei o processo e não chamei Postiz (sem `POSTIZ_API_KEY` no ambiente de análise; nunca li `.env*`). O domínio Go tem testes por AC (`AC-NF.1`, cobertura ≥ 95%), não reexecutados aqui. Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

O DAG tem 4 nós `type: subprocesso` em sequência: `sub01_revisao` → `sub02_vitrine` → `sub03_agenda` → `sub04_aprendizado`. Cada nó declara `context_in`, `context_out`, `output.artifact` e gate `file_exists(...)`: `revisao.json`, `vitrine.json`, `agenda.json`, `acervo/aprendizado.md`.

Cada filho tem 2 nós: um `script` que roda `legoloop video-distribuicao publicar --projeto .` e um `stop_gate` com gate `file_exists`.

A SKILL descreve OUTRO fluxo, com 9 nós: `n01_prevoo`, `n02_folhas_revisao`, `n03_parecer`, `n04_liberar`, `n05_vitrine`, `n06_agenda`, `n07_publicar`, `n08_comentarios`, `n09_aprendizado`, com saída `acervo/acervo.json`. Nenhum desses nós existe no DAG.

O CLI real (`internal/cli/video_distribuicao.go`, `usoVideoDistribuicao`) tem `prevoo`, `revisao folhas|parecer|liberar`, `vitrine pontuar|gravar`, `capa`, `acervo adicionar|listar|autorizar`, `agenda`, `publicar canais|enviar`, `comentarios`, `aprendizado`, `canal`. O domínio Go aplica as travas de segurança (visibilidade privada, rótulo de IA, chave oculta, originalidade).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Os 4 filhos chamam `video-distribuicao publicar --projeto .`, comando que termina com erro (exit 2) antes de fazer qualquer coisa

O gap encontrado: o nó 1 de `-revisao`, `-vitrine`, `-agenda` e `-aprendizado` tem o mesmo `command`. O verbo esperado em `publicar` é `canais` ou `enviar`. O argumento `--projeto` é lido como se fosse o verbo.

Onde está: `processos/legoloop-video-distribuicao-{revisao,vitrine,agenda,aprendizado}/pipeline.dag.json` (nós `n01_analise_qualidade`, `n01_gerar_vitrine`, `n01_agendar_postiz`, `n01_coletar_metricas`); `internal/cli/video_distribuicao.go` (`distPublicar`, `subDist`).

Evidência real:
- Comando executado em pasta vazia: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- Código: `distPublicar` chama `subDist("publicar", args, d)`, que devolve `args[0]` (`--projeto`) como verbo; `lerOpcoesDist` recebe só `["."]` e não acha `--projeto`.
- `ref: "legoloop video-distribuicao publicar"` nos 4 DAGs. A tela de uso do CLI (`usoVideoDistribuicao`) não tem `publicar` como comando de revisão, vitrine, agenda ou aprendizado: esses são `revisao`, `vitrine`, `agenda`, `aprendizado`.

Como interfere no resultado final: nenhum filho passa do nó 1. Em `runScript` (`backends.go:243`) o stdout vira o artefato se ele não existir, mesmo com exit diferente de zero, e deixa um arquivo vazio como resíduo. O runner reprova o nó pelo exit code (`retry.go:24`), então o processo falha, mas após 2 tentativas inúteis.

Como eliminar, passo a passo:
1. `-revisao` n01: `video-distribuicao revisao folhas --projeto ${PROJETO} --video renders/v${VERSAO}.mp4 --versao ${VERSAO}`; nó seguinte `revisao parecer` e `revisao liberar`.
2. `-vitrine` n01: `vitrine gravar --projeto ${PROJETO} --arquivo vitrine.json --titulo ${TITULO}`.
3. `-agenda` n01: `agenda --projeto ${PROJETO} --aplicar`.
4. `-aprendizado` n01: `aprendizado --projeto ${PROJETO} --metricas metricas.json`.
5. Teste em `internal/cli/video_distribuicao_test.go`: para cada filho, o `command` do n01 aponta para um verbo que existe e aceita `--projeto` (exit ≠ 2 com entradas válidas).
6. Verificar: `legoloop validate` nos 5 DAGs e `go test ./internal/cli -run VideoDistribuicao`.

### G02 • CRÍTICO • Nenhum artefato do pai (`revisao.json`, `vitrine.json`, `agenda.json`) é produzido por código algum; os nomes dos filhos também não são

O gap encontrado: o pai espera `revisao.json`, `vitrine.json`, `agenda.json`. Os filhos declaram `review/v1_parecer.json`, `vitrine/copys.json`, `agendamento.json`, `respostas.json`, `aprendizado.md`. O CLI grava `review/vN_pacote.json`, `review/vN_parecer.json`, `review/vN_liberada.json`, `publicacao.md`, `acervo/acervo.json`, `acervo/respostas.json`, `acervo/aprendizado.md`.

Onde está: `processos/legoloop-video-distribuicao/pipeline.dag.json` (4 nós, `output.artifact`); filhos (`output.artifact` e `stop_gate`); `internal/video/distribuicao/revisao.go:90,236`, `vitrine.go:201`, `comentarios.go:44`, `aprendizado.go:99`.

Evidência real:
- `grep -rn 'revisao\.json\|vitrine\.json\|agenda\.json\|copys\.json\|copys_aprovadas\|agendamento\|v1_aprovado' internal/video/distribuicao internal/cli/video_distribuicao.go` (sem testes): 0 linhas.
- `revisao.go:236`: o registro de liberação é `review/v%d_liberada.json`, não `v1_aprovado.json`.
- Sem `output.sub_artifact` no pai, `subArtifact` (`subloop.go:225`) devolve o `artifact` do pai e `finalizeSubloop` (`subloop.go:243`) procura `revisao.json` dentro da pasta do filho. Erro esperado: `artefato final "revisao.json" não produzido pelo sub-loop`.
- `sub04_aprendizado` espera `acervo/aprendizado.md` (certo); o filho espera `aprendizado.md` na raiz (errado) e `respostas.json` na raiz (real: `acervo/respostas.json`).

Como interfere no resultado final: o pai falha no `sub01` por contrato, mesmo que o filho funcionasse. Se alguém criar os arquivos à mão para os gates passarem, o processo aprova sem ter revisado, vitrinado ou agendado nada.

Como eliminar, passo a passo:
1. Adotar os nomes reais do CLI: `review/v${VERSAO}_liberada.json` (revisão), `publicacao.md` (vitrine), `acervo/acervo.json` (agenda), `acervo/aprendizado.md` (aprendizado).
2. No pai, definir `output.artifact` e `output.sub_artifact` com esses nomes; nos filhos, alinhar `output.artifact` e os `stop_gate`.
3. Teste: para cada nó `subprocesso`, `sub_artifact` do pai = artefato do último nó do filho (via `studiodoc.DerivePorts`).
4. Verificar: `legoloop validate` e `go test ./internal/...`.

### G03 • CRÍTICO • O sub-loop estéril apaga o acervo, os pareceres e a auditoria de envio

O gap encontrado: o motor roda cada filho numa pasta temporária e a apaga ao fim. O CLI de distribuição escreve estado permanente no diretório do projeto: `acervo/acervo.json`, `review/vN_parecer.json` (nunca sobrescrito), `review/vN_liberada.json`, `acervo/envios.json` (auditoria de envio real), `acervo/respostas.json`.

Onde está: `internal/orchestrix/subloop.go:22,26` (`os.MkdirTemp` e `defer os.RemoveAll`) e `:243-267`; `internal/video/distribuicao/revisao.go:236-248` (`Liberar`); `internal/cli/video_distribuicao.go` (`distEnvioGravar`: `a.Gravar` e `RegistrarEnvio`); `SKILL.md` seção 3 ("PROIBIDO apagar versão de render ou parecer; cada versão fica").

Evidência real: todos os comandos recebem `--projeto .`, que dentro do sub-loop é a pasta estéril. `finalizeSubloop` promove um único arquivo ao pai. Pareceres, liberações, itens do acervo e a linha de auditoria somem.

Como interfere no resultado final: o histórico que a SPEC exige (`AC-E03.2` parecer imutável, `AC-E05.5` auditoria de envio) não existe depois da execução. Um vídeo publicado de verdade não deixaria prova do que, quando e onde foi enviado. A regra de originalidade (`ErrTemaRepetido`, `AC-E01.2`) lê um acervo vazio a cada execução e deixa passar tema repetido.

Como eliminar, passo a passo:
1. Fazer os nós de distribuição rodarem no diretório real do projeto (modo `workspace: project`, ver M01) ou reter `review/`, `acervo/` e `publicacao.md` ao fim do filho (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` G04).
2. Declarar `inputs` do estado existente (`acervo/acervo.json`, `acervo/respostas.json`, `review/*`) para a regra de originalidade ver o histórico.
3. Teste com executor fake: depois do nó, `acervo/acervo.json` e `review/v1_liberada.json` existem no pai.

### G04 • CRÍTICO • As entradas não chegam ao sub-loop e `context_in: render.mp4` não bate com o que a revisão e a vitrine exigem

O gap encontrado: o pai declara `context_in: [render.mp4]` (`sub01`, `sub02`) e nenhum `inputs`. Os comandos reais exigem `renders/vN.mp4` (padrão `^renders/v(\d+)\.mp4$`), `script.json`, `renders/legenda.srt`, `vitrine.json`, `pedido_envio.json`, `metricas.json`, fundos das capas. O render P3 grava `render.mp4` na raiz (motor) e `renders/vN.mp4` (fallback e `marca`).

Onde está: pai `sub01_revisao`, `sub02_vitrine`, `sub03_agenda`, `sub04_aprendizado`; `internal/video/distribuicao/revisao.go:251-263` (`reVideoVersao`, `ExigirLiberada`); `internal/orchestrix/subloop.go:127` (`collectSubloopInputs`); `internal/studiodoc/ports.go:86` (`matchConsumes`).

Evidência real:
- `revisao.go:251`: `regexp.MustCompile("^renders/v(\d+)\.mp4$")`; `ExigirLiberada` recusa vídeo fora desse padrão (`ErrRevisaoReprovada`).
- `collectSubloopInputs` copia só `n.Inputs`; sem eles usa `Consumes` do filho via catálogo: `grep -n 'video-distribuicao' internal/graph/*.go` não achou o `ref` (por código `AnyArtifact`, nada copiado). Mesmo que copiasse, `render.mp4` não é `renders/vN.mp4`.
- A SKILL cita "`render.mp4` (ou `renders/vN.mp4`)" na seção 1, mas só o segundo funciona na vitrine.

Como interfere no resultado final: a revisão não acha o vídeo (pasta vazia). Se achasse `render.mp4`, a vitrine recusaria por nome fora do padrão.

Como eliminar, passo a passo:
1. Padronizar o vídeo de entrada como `renders/v${VERSAO}.mp4` no pai e no render (o P3 `marca` já grava `renders/vN.mp4`, `video_render_etapas.go:cmdVideoRenderMarca`).
2. Declarar `inputs` por nó (revisão: vídeo, `script.json`, `renders/legenda.srt`, `review/*`; vitrine: `review/v${VERSAO}_liberada.json`, `vitrine.json`, fundos das capas; agenda: `acervo/acervo.json`; aprendizado: `metricas.json`).
3. Teste com executor fake: cada `inputs` do pai existe na pasta do filho.

### G05 • ALTO • O processo não publica, não trata comentários e não faz o pré-voo: 5 dos 9 nós da SKILL não existem

O gap encontrado: a SKILL promete prevoo, parecer, liberar, publicar (`publicar enviar`), comentários e resultado final `acervo/acervo.json`. O DAG só tem 4 etapas, nenhuma chama `publicar enviar`, `comentarios`, `revisao liberar` ou `prevoo`.

Onde está: `SKILL.md` seção 2 e front-matter (`artifact: acervo/acervo.json`, `gate: exit_code == 0`); `pipeline.dag.json`.

Evidência real: `grep -c 'enviar\|comentarios\|liberar\|prevoo'` em cada `processos/legoloop-video-distribuicao-<filho>/pipeline.dag.json` dá 0 (revisao, vitrine, agenda) e 1 (aprendizado); o único acerto é a palavra "comentarios" na `description` do aprendizado, não em `command`. `grep -c n07_publicar processos/legoloop-video-distribuicao/pipeline.dag.json`: 0.

Como interfere no resultado final: o produto prometido (vídeo publicado com segurança) não sai por este processo. O `revisao liberar` (a trava que só aceita o veredito ENVIAR) nunca roda, e o gate `file_exists` não a substitui.

Como eliminar, passo a passo:
1. Reescrever os filhos com os nós reais (prevoo, folhas, parecer, liberar; pontuar, gravar, capa; adicionar, autorizar, agenda; enviar em dry-run; comentarios; aprendizado).
2. `publicar enviar` só em dry-run por padrão; `--executar` só num nó separado, depois de `stop_gate` humano (G07).
3. Alinhar front-matter da SKILL com o artefato final do DAG.
4. Teste de contrato SKILL ↔ DAG (M02).

### G06 • ALTO • Credenciais do Postiz não chegam ao sub-loop, e a solução típica (copiar `.env`) violaria o guardrail

O gap encontrado: `publicar` lê `POSTIZ_API_KEY` e `POSTIZ_URL` do ambiente ou de `.env*` em `--raiz`. O sub-loop usa ambiente estéril que não repassa essas variáveis e não copia `.env*`.

Onde está: `internal/orchestrix/backends.go` (`sterileEnv`, lista de chaves); `internal/video/distribuicao/publicar.go:26-45` (`SegredoDoAmbiente`); `internal/orchestrix/subloop.go` (`isSensitiveSubloopRel`); `internal/orchestrix/orchestrix.go:55` (`ExtraEnv`).

Evidência real:
- `sterileEnv` repassa `PATH, PATHEXT, SYSTEMROOT, SYSTEMDRIVE, WINDIR, COMSPEC, HOME, USERPROFILE, APPDATA, LOCALAPPDATA, TEMP, TMP, TMPDIR, LANG, CLAUDE_CONFIG_DIR, LEGOLOOP_ROOT`. Não inclui `POSTIZ_*`.
- `grep -rn 'ExtraEnv' internal --include=*.go` (sem testes): só o campo (`orchestrix.go:55`) e duas leituras (`backends.go:320`, `mcp_client.go:259`); nenhuma atribuição.
- `SegredoDoAmbiente`: sem variável, procura `.env*` em `raiz` (padrão `.`, a pasta estéril).
- A SKILL proíbe gravar a chave em artefato, log ou chat.

Como interfere no resultado final: quando o DAG for corrigido para chamar `publicar canais|enviar --executar`, o nó falha com erro tipado (sem chave). A única saída rápida seria copiar `.env` ou passar a chave em `command`, o que a política de segurança proíbe.

Como eliminar, passo a passo:
1. Criar `env_allow` por nó (lista de nomes, p.ex. `POSTIZ_API_KEY`, `POSTIZ_URL`) que o motor repassa de `os.Getenv` ao filho, sem gravar valor em log, relatório ou artefato (`internal/orchestrix/backends.go`).
2. Manter `isSensitiveSubloopRel` bloqueando `.env*`.
3. Teste: filho recebe a variável; o valor não aparece em `rep.Nodes[*].Notes` nem em arquivo.

### G07 • ALTO • Os `stop_gate` não pedem aprovação humana e testam artefatos que ninguém produz

O gap encontrado: a SKILL lista Stop-Gates humanos (parecer ENVIAR, vitrine, autorização no acervo, cada resposta). Os 4 `stop_gate` dos filhos têm gate `file_exists` de `review/v1_aprovado.json`, `vitrine/copys_aprovadas.json`, `agendamento_confirmado.json` e `aprendizado.md`.

Onde está: filhos n02; `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577` (`evalGate`) e `:598` (`prompter`).

Evidência real: o grep do G02 mostra que nenhum desses arquivos é gravado por código. O `Prompter` só é consultado por gates com pergunta; `exec --yes` não muda um gate `file_exists`. A trava real já existe em código: `acervo autorizar` (`Acervo.Autorizar`) e `revisao liberar` (`Liberar`), mas nenhum nó as chama.

Como interfere no resultado final: por código, os nós reprovam por arquivo ausente. Se alguém criar o arquivo, a etapa de "aprovação" passa sem decisão humana, justo antes de agendamento e publicação.

Como eliminar, passo a passo:
1. Trocar cada gate por pergunta ao operador (`Prompter`) e gravar `<etapa>_APROVADO.json` (quem, quando, hash).
2. Usar `revisao liberar` e `acervo autorizar` como nós de efeito, depois do gate humano.
3. Teste do runner com `Prompter` fake: negar → `gate_failed`.
4. `exec --non-interactive` deve bloquear (`nonIntPrompter`, `runner.go:594`).

### G08 • MÉDIO • As travas de segurança e os anticorpos existem só no Go; o DAG não as verifica e nenhum anticorpo é injetado

O gap encontrado: os 4 anticorpos do pai (privado por padrão, chave oculta, rótulo de IA, tema repetido) estão aplicados no código Go. O DAG não tem gate que confira `visibilidade`, `rotulo_ia` ou `autorizado`. Os 4 filhos têm `anticorpos.json` vazio. Não há nó `skill`, então nenhum anticorpo é injetado em prompt.

Onde está: `processos/legoloop-video-distribuicao/anticorpos.json`; filhos `anticorpos.json` (`dominio: []`); `internal/video/distribuicao/vitrine.go:125` (`ErrSemRotuloIA`), `publicar.go:204` (público exige `ConfirmoPublico`).

Evidência real: leitura dos arquivos; `agenda` declara "Agendamento seguro em modo rascunho privado" no nome do nó, mas o comando é `publicar` sem `enviar`.

Como interfere no resultado final: ao reescrever o DAG, qualquer comando mal montado (p.ex. `publicar enviar --executar --visibilidade public`) não será barrado pelo DAG. A segurança depende de o operador lembrar.

Como eliminar, passo a passo:
1. Gate dos nós de envio: `has_pattern('pedido_envio.json','"visibilidade": "private"')` e `has_pattern('pedido_envio.json','"rotulo_ia": true')`.
2. Copiar os 4 anticorpos para os filhos que os aplicam (agenda, vitrine).
3. Teste: pedido com `public` sem `confirmo_publico` reprova antes do nó de envio.

### G09 • MÉDIO • `limits.max_attempts: 3` e `timeout_seconds` não são lidos; o retry real é fixo e perigoso para nós de efeito

O gap encontrado: os 4 nós declaram `limits: {max_attempts: 3, timeout_seconds: 600}`. O motor ignora esse bloco e tenta cada nó no máximo 2 vezes.

Onde está: `pipeline.dag.json` do pai; `internal/runner/retry.go:10-19` (`MaxNodeRetries = 2`, `for attempt := 1; attempt <= MaxNodeRetries`).

Evidência real: `grep -rn 'max_attempts\|MaxAttempts' internal --include=*.go` (sem testes): 0 linhas; `retry.go:11`: `const MaxNodeRetries = 2`.

Como interfere no resultado final: o operador lê "3 tentativas" e o motor faz 2. Para nós com efeito externo (`publicar enviar --executar`, `comentarios`), uma segunda tentativa pode reenviar a postagem. Hoje isso não ocorre só porque o nó falha antes (G01).

Como eliminar, passo a passo:
1. `ExecuteWithAndon` ler `n.Limits.MaxAttempts`.
2. Nós de efeito (`enviar --executar`) com `max_attempts: 1` e idempotência pelo `acervo/envios.json`.
3. Teste: nó com `max_attempts: 1` e executor fake que falha chama `Execute` uma vez.

### G10 • MÉDIO • `spec_ref: AC-E02.1` em todos os nós; ACs de revisão, vitrine e aprendizado não têm nó

O gap encontrado: os 4 nós usam `AC-E02.1` ("quente fura a fila", agenda). Revisão é `AC-E03.*`, vitrine é `AC-E04.*`, publicar é `AC-E05.*`, comentários `AC-E06.1`, aprendizado `AC-E06.2`.

Onde está: `pipeline.dag.json` do pai (`spec_ref`); `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md:12-37`.

Evidência real: `grep -n 'AC-' docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md` mostra a tabela completa. Os filhos não têm `spec_ref`.

Como interfere no resultado final: o rastro AC→nó fica falso; a auditoria de cobertura não vê AC-E03, E04, E05, E06 cobertos.

Como eliminar, passo a passo:
1. `sub01` → `AC-E03.1..E03.5`; `sub02` → `AC-E04.1..E04.4`; `sub03` → `AC-E01.3,AC-E02.1..E02.5`; `sub04` → `AC-E06.2`.
2. Acrescentar `spec_ref` nos nós dos filhos.
3. Teste: cada `spec_ref` existe na spec de `upstream_signatures`.

### G11 • MÉDIO • SKILL, triagem e comandos não batem com o DAG nem com o CLI

O gap encontrado: a SKILL manda `legoloop exec legoloop-video-distribuicao` (nós `script` exigem `--allow-scripts`). A triagem tem `flag_cli: --etapa subNN_...` (flag inexistente) e slashes `/legoloop-video-distribuicao-subNN_...` sem arquivo em `comandos/`. `comandos/` tem dois arquivos idênticos, um com prefixo duplicado (`legoloop-legoloop-...`). `pontos_entrada` cita `cli:legoloop legoloop-video-distribuicao`, que não existe. A SKILL usa `n01..n09`, o DAG `sub01..sub04`.

Onde está: `SKILL.md`; `triagem.json`; `skills/legoloop-video-distribuicao/comandos/`; `internal/orchestrix/backends.go:243-246`.

Evidência real: `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`; `ls skills/legoloop-video-distribuicao/comandos` lista 2 arquivos.

Como interfere no resultado final: o comando oficial falha na primeira chamada; a triagem roteia para vazio.

Como eliminar, passo a passo:
1. Corrigir SKILL e comandos para `legoloop exec legoloop-video-distribuicao --allow-scripts --workdir <projeto>`.
2. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.
3. Reescrever a SKILL a partir do DAG real e apagar o arquivo de comando duplicado.
4. Teste: cada `slash_command` da triagem tem arquivo em `comandos/`.

### G12 • BAIXO • Ruído de configuração

O gap encontrado: `routing` (sonnet, 9router, fallback haiku) em nós sem modelo; `memoria_execucao.json` vazia (`sessoes: {}`); `nature: micro` em composto; `requisitos` sem Pillow, ffmpeg, ffprobe nos filhos (o pré-voo do CLI os checa, mas o DAG não chama `prevoo`).

Onde está: `pipeline.dag.json`; filhos (`requisitos` só `legoloop`); `internal/cli/video_distribuicao.go` (`distPrevoo`).

Evidência real: `runSubloop`/`runScript` não chamam `o.routes`; `distPrevoo` checa `ffmpeg`, `ffprobe`, `python -c "import PIL"`, `POSTIZ_API_KEY`, `POSTIZ_URL`.

Como interfere no resultado final: falsa expectativa de custo; falta de ferramenta aparece tarde.

Como eliminar, passo a passo:
1. `routing: {mode: manual, model: none}`.
2. Nó inicial `prevoo` (G05) e requisitos ffmpeg/ffprobe/Pillow nos filhos.
3. Gravar a primeira execução real em `memoria_execucao.json`.

## 3. Melhorias e sugestões

### M01 • Executar a distribuição no diretório real do projeto
Qual é a melhoria: modo de nó que usa o diretório do pai (com `write_boundary: strict`) em vez de cópia temporária.
Onde deve ser implementada: `internal/orchestrix/subloop.go` e DAGs de render e distribuição.
Como vai interferir: resolve G03/G04 e o problema paralelo do render (`analise_legoloop-video-render.md` M01).
Plano: 1) `execution.workspace: project`. 2) `runSubloop` usa `workdir` do pai e não apaga. 3) Teste com executor fake.

### M02 • Teste de contrato SKILL ↔ DAG ↔ CLI
Qual é a melhoria: teste que verifica verbos do CLI, artefatos gravados, nomes de nós e slashes.
Onde deve ser implementada: `internal/cli/video_distribuicao_test.go`.
Como vai interferir: pega G01, G02, G05, G11 antes de executar.
Plano: 1) Ler os 5 DAGs. 2) Para cada `command`, rodar com `--help` fake (exit ≠ 2). 3) Lista central de artefatos por verbo.

### M03 • Pacote de entrega `publicacao_pacote.json`
Qual é a melhoria: um arquivo final com vídeo, parecer, liberação, vitrine, item do acervo e envio (dry-run) para o operador conferir antes de `--executar`.
Onde deve ser implementada: nó final `script` do pai.
Como vai interferir: uma revisão humana única antes do envio real.
Plano: 1) Definir schema. 2) Montar a partir dos arquivos reais. 3) Gate `output.schema`.

### M04 • Idempotência do envio pelo `acervo/envios.json`
Qual é a melhoria: `publicar enviar --executar` recusa reenviar item com envio gravado para o mesmo canal.
Onde deve ser implementada: `internal/video/distribuicao/publicar.go` (`PublicarDoAcervo`).
Como vai interferir: segurança contra repetição por retry.
Plano: 1) Ler `RegistroEnvio`. 2) Erro tipado `ErrJaEnviado`. 3) Teste.

## 4. Hipóteses a verificar

H1 • O sub-loop do pai não copia entradas. Provar: `studiodoc.DerivePorts` dos 4 filhos em teste.
H2 • `publicar enviar --executar` não recebe credenciais no sub-loop. Provar: teste com executor fake que imprime `os.Getenv("POSTIZ_API_KEY")` (sem registrar valor) e confere vazio.
H3 • Os testes do domínio passam e cobrem ≥ 95%. Provar: `go test -count=1 -cover ./internal/video/distribuicao/...`.
H4 • Postiz real aceita `containsSyntheticMedia` e agendamento privado. Provar: dry-run não prova; exige conta de teste e autorização do usuário.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Filhos chamam `publicar --projeto .` (exit 2) | filhos `pipeline.dag.json`, `video_distribuicao.go` |
| G02 | CRÍTICO | Artefatos do pai/filhos não são produzidos por código | `pipeline.dag.json`, `revisao.go:236` |
| G03 | CRÍTICO | Sub-loop apaga acervo, pareceres e auditoria de envio | `subloop.go:26` |
| G04 | CRÍTICO | Entradas não chegam; `render.mp4` ≠ `renders/vN.mp4` | `pipeline.dag.json`, `revisao.go:251` |
| G05 | ALTO | 5 dos 9 nós da SKILL não existem (publicar, comentários, liberar) | `SKILL.md`, `pipeline.dag.json` |
| G06 | ALTO | Credenciais do Postiz não chegam ao sub-loop | `backends.go` (`sterileEnv`), `publicar.go:26` |
| G07 | ALTO | `stop_gate` sem aprovação humana e com artefato fantasma | filhos n02 |
| G08 | MÉDIO | Travas de segurança só no Go; anticorpos não injetados | `anticorpos.json`, DAGs |
| G09 | MÉDIO | `max_attempts`/`timeout_seconds` ignorados; retry fixo | `retry.go:11` |
| G10 | MÉDIO | `spec_ref` AC-E02.1 em todos os nós | `pipeline.dag.json` |
| G11 | MÉDIO | SKILL, triagem e comandos não batem | `SKILL.md`, `triagem.json` |
| G12 | BAIXO | Ruído de configuração e requisitos | `pipeline.dag.json` |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
