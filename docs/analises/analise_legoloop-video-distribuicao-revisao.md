# Análise • processo `legoloop-video-distribuicao-revisao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-distribuicao-revisao/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-distribuicao-revisao/SKILL.md` e `comandos/legoloop-legoloop-video-distribuicao-revisao.md`.
- O pai `legoloop-video-distribuicao` (DAG, SKILL, anticorpos) e os irmãos `-vitrine`, `-agenda`, `-aprendizado`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go` e `retry.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_distribuicao.go` (`distRevisao`, `revisaoFolhas`, `revisaoParecer`, `distPublicar`), `internal/video/distribuicao/revisao.go` (`Parecer`, `GravarParecer`, `Liberado`, `Liberar`, `GerarFolhas`, `GravarPacote`, `ExigirLiberada`), `acervo.go` (`gravarAtomico`), `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-distribuicao-revisao/pipeline.dag.json` → `✓ legoloop-video-distribuicao-revisao v1.0.0 — 2 nós válidos, sem ciclos`.
- Em pasta vazia (scratchpad), sem rede: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório`, `exit=2`.
- `grep` por `v1_aprovado`, `revisao\.json` em `internal/video/distribuicao` e no CLI (sem testes): 0 linhas.
- `bin/legoloop.exe exec --help`: sem `--etapa`.

Limites: não executei o processo (precisa de `ffmpeg`, `ffprobe` e um `renders/vN.mp4` real). Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_analise_qualidade` (`type: script`, `legoloop video-distribuicao publicar --projeto .`, artefato `review/v1_parecer.json`) e `n02_stop_gate_revisao` (`stop_gate`, artefato `review/v1_aprovado.json`, gate `file_exists`).

Descrição: "inspeciona artefatos e gera parecer humano de publicação". Entrada declarada: `script.json`. Requisito: `legoloop` no PATH.

Quem chama: o pai (`sub01_revisao`, artefato `revisao.json`), o pré-voo agregado (`internal/prevoo/agregador.go:77`) e o operador.

O que o CLI faz de verdade (3 passos): `revisao folhas --video renders/vN.mp4 --versao N` (folhas de contato com ffmpeg e `review/vN_pacote.json`); `revisao parecer --arquivo ARQ` (grava `review/vN_parecer.json` a partir de um JSON que o revisor escreve; não sobrescreve); `revisao liberar --versao N` (exit 0 só se o parecer for ENVIAR; grava `review/vN_liberada.json`). A vitrine só aceita vídeo cuja versão tem esse registro (`ExigirLiberada`, `revisao.go:253`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-distribuicao publicar --projeto .`, que termina com exit 2; os comandos corretos são `revisao folhas`, `revisao parecer` e `revisao liberar`

O gap encontrado: `publicar` exige o verbo `canais` ou `enviar` e lê `--projeto` como verbo. O nó de "análise de qualidade" não executa nenhuma etapa de revisão.

Onde está: `pipeline.dag.json`, nó `n01_analise_qualidade` (`command`, `ref`); `internal/cli/video_distribuicao.go` (`distPublicar`, `subDist`).

Evidência real:
- `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- `distPublicar` passa `args[0]` (`--projeto`) como verbo; `lerOpcoesDist` recebe `["."]` e não acha `--projeto`.
- `usoVideoDistribuicao`: `revisao folhas --video REL --versao N`, `revisao parecer --arquivo ARQ`, `revisao liberar --versao N`.

Como interfere no resultado final: o nó falha (exit 2, duas tentativas inúteis, `retry.go:11`). `runScript` (`backends.go:243`) grava stdout vazio como `review/v1_parecer.json` se ele não existir. Esse arquivo vazio, num diretório real, faria `GravarParecer` recusar o parecer verdadeiro depois (`ja tem parecer`, `revisao.go:100-102`).

Como eliminar, passo a passo:
1. Substituir o n01 por três nós `script`: `revisao folhas --projeto ${PROJETO} --video renders/v${VERSAO}.mp4 --versao ${VERSAO}`, depois (após o revisor) `revisao parecer --arquivo review/parecer_entrada.json`, depois `revisao liberar --versao ${VERSAO}`.
2. Não permitir que o fallback do `runScript` grave stdout vazio em artefato JSON de estado (ver G07).
3. `legoloop validate processos/legoloop-video-distribuicao-revisao/pipeline.dag.json`.
4. Teste em `internal/cli/video_distribuicao_test.go`: os `command` do DAG têm exit ≠ 2 com entradas válidas.

### G02 • CRÍTICO • Artefatos e versão fixos e errados: `v1_parecer.json` e `v1_aprovado.json`; o código grava `vN_parecer.json` e `vN_liberada.json`

O gap encontrado: o DAG fixa a versão 1 (`review/v1_*.json`). O CLI usa a versão do render (`ProximaVersao`, `renders/vN.mp4`). O registro de liberação real é `review/v%d_liberada.json`, e o DAG testa `review/v1_aprovado.json`. O pai espera `revisao.json`.

Onde está: `pipeline.dag.json` (n01 e n02, `output.artifact`); pai `sub01_revisao` (`output.artifact: revisao.json`); `internal/video/distribuicao/revisao.go:90` (`CaminhoParecer`), `:132` (`ProximaVersao`), `:235-237` (`CaminhoLiberacao`).

Evidência real:
- `revisao.go:236`: `filepath.Join(projDir, "review", fmt.Sprintf("v%d_liberada.json", versao))`; `revisao.go:90`: `"v%d_parecer.json"`.
- `grep -rn 'v1_aprovado\|revisao\.json' internal/video/distribuicao internal/cli/video_distribuicao.go` (sem testes): 0 linhas.
- Sem `output.sub_artifact`, o pai procura `revisao.json` na pasta do filho (`subloop.go:225,243`), que só teria `review/v1_parecer.json`.

Como interfere no resultado final: o segundo vídeo do projeto (v2, v3) continuaria revisando a v1. O gate final aprova por um arquivo que nenhum comando cria. O pai reprova por contrato.

Como eliminar, passo a passo:
1. Parametrizar a versão: `${VERSAO}` vindo de `ProximaVersao` ou do `--var` do `exec`.
2. Artefatos: `review/v${VERSAO}_pacote.json` (folhas), `review/v${VERSAO}_parecer.json`, `review/v${VERSAO}_liberada.json` (final).
3. Pai `sub01`: `sub_artifact` = `review/v${VERSAO}_liberada.json`; remover `revisao.json`.
4. Teste: com `renders/v2.mp4` presente, o DAG usa `v2`.

### G03 • CRÍTICO • O vídeo e o roteiro não entram no sub-loop; pareceres imutáveis e folhas são apagados

O gap encontrado: o pai declara `context_in: [render.mp4]` e nenhum `inputs`. O sub-loop roda em pasta estéril. `revisao folhas` lê `renders/vN.mp4`; o pacote cita `script.json`. Os arquivos de revisão ficam na pasta temporária e são apagados.

Onde está: pai `sub01_revisao`; `internal/orchestrix/subloop.go:22,26,127,243`; `internal/studiodoc/ports.go:86`; `internal/video/distribuicao/revisao.go:93-108` (`GravarParecer`, "nenhuma versão revisada é apagada"); `SKILL.md` do pai, seção 3 ("PROIBIDO apagar versão de render ou parecer; cada versão fica").

Evidência real:
- `collectSubloopInputs` copia só `n.Inputs`; sem eles usa `Consumes` do catálogo. `grep -n 'video-distribuicao' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- `render.mp4` (motor, raiz) não é `renders/vN.mp4`; `revisaoFolhas` recebe `--video` relativo ao projeto e `ExigirLiberada` exige `^renders/v(\d+)\.mp4$` (`revisao.go:251`).
- `finalizeSubloop` promove um único arquivo; `review/sheet_NN.jpg`, `review/vN_pacote.json` e `review/vN_liberada.json` somem.

Como interfere no resultado final: `folhas` falha por vídeo ausente. Se rodasse, nenhum registro de revisão sobraria. A vitrine (próximo filho) recusaria o vídeo por "sem registro de liberação" (`revisao.go:260-262`).

Como eliminar, passo a passo:
1. No pai, `sub01` com `inputs: ["renders/v${VERSAO}.mp4", "script.json", "renders/legenda.srt"]` e retenção de `review/*` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` G04) ou execução no diretório do projeto (M01).
2. Padronizar o vídeo do render em `renders/vN.mp4` (o `video-render marca` já grava assim).
3. Teste com executor fake: depois de `sub01`, `review/v1_liberada.json` existe no pai.

### G04 • ALTO • Não existe nó de análise nem de revisor sem contexto; o parecer é auto-declarado

O gap encontrado: o nó se chama "Inspeção de integridade de vídeo e metadados" e o pai "análise de qualidade e conformidade". O código só gera folhas de contato e pacote. O parecer é um JSON escrito por quem opera, com o campo `revisor` em texto livre. A SKILL diz "revisor sem contexto (agente isolado)", sem nó `skill` no DAG.

Onde está: `pipeline.dag.json` (n01); `internal/video/distribuicao/revisao.go:61-92` (`Parecer`, `Validar`); `SKILL.md` do pai (n03_parecer).

Evidência real: `Parecer.Validar` (`revisao.go:70-73`) exige `versao >= 1` e `revisor` não vazio, sem verificar quem escreveu. Nenhum nó do DAG é do tipo `skill`. `GerarFolhas` roda ffprobe/ffmpeg (`revisao.go:155,183`) e não mede conformidade (formato, duração, loudness).

Como interfere no resultado final: o parecer ENVIAR pode ser escrito pelo mesmo agente que gerou o vídeo, sem contexto isolado. O "checklist sem cara de IA" depende só de boa vontade. A liberação para a vitrine não prova revisão independente.

Como eliminar, passo a passo:
1. Acrescentar nó `n02_revisor` (`type: skill`, harness isolado, `context_in` só `review/v${VERSAO}_pacote.json` e as folhas) que grava `review/parecer_entrada.json`.
2. Registrar no parecer o identificador da execução do revisor (`revisor`) e o hash do pacote lido.
3. Acrescentar medições automáticas (formato 1080x1920, duração, LUFS) em `review/vN_medidas.json` por script.
4. Teste: parecer sem `revisor_execucao_id` é recusado.

### G05 • ALTO • O `stop_gate` não pede aprovação e não usa a trava real (`revisao liberar`)

O gap encontrado: o gate testa `review/v1_aprovado.json`, arquivo que nada grava. A trava que de fato só aceita ENVIAR é `revisao liberar`, que nenhum nó chama.

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_revisao`; `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577` (`evalGate`), `:598` (`prompter`); `internal/video/distribuicao/revisao.go:239-249` (`Liberar`).

Evidência real: o `Prompter` só é consultado por gates com pergunta; com `file_exists`, `exec --yes` e `--non-interactive` não mudam o resultado. `Liberar` confere ENVIAR e grava `v%d_liberada.json`.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente; com o arquivo criado à mão, "aprova" sem decisão humana. A proteção real só aparece depois, na vitrine (`ExigirLiberada`), tarde demais para o processo informar o operador.

Como eliminar, passo a passo:
1. Gate de pergunta ao operador sobre o parecer ENVIAR/NÃO ENVIAR (mostra problemas e minutagens).
2. Nó `script` seguinte com `revisao liberar --versao ${VERSAO}` e artefato `review/v${VERSAO}_liberada.json`.
3. Em NAO ENVIAR, encerrar o processo com falha clara (`ErrRevisaoReprovada`).
4. Teste do runner com `Prompter` fake: negar → `gate_failed`.

### G06 • MÉDIO • Requisitos incompletos: faltam `ffmpeg` e `ffprobe`

O gap encontrado: o único requisito é `legoloop` (circular). `GerarFolhas` exige `ffmpeg` e `ffprobe`.

Onde está: `pipeline.dag.json` (`requisitos`); `internal/video/distribuicao/revisao.go:155,183`; `internal/cli/video_distribuicao.go` (`distPrevoo` checa ffmpeg, ffprobe, Pillow).

Evidência real: `exec.CommandContext(ctx, "ffprobe", ...)` (`revisao.go:155`) e `ex.Executar(ctx, "ffmpeg", args...)` (`revisao.go:183`). O DAG não os cita e não chama `prevoo`.

Como interfere no resultado final: o pré-voo agregado passa sem as ferramentas; a falha aparece na geração das folhas.

Como eliminar, passo a passo:
1. Declarar `ffmpeg` e `ffprobe` com `obrigatorio: true`, `deteccao` e `instalacao` para 3 SO.
2. Ou nó inicial `video-distribuicao prevoo --projeto ${PROJETO}`.
3. Verificar: `legoloop video-animado prevoo` sem ffmpeg deve recusar.

### G07 • MÉDIO • `runScript` grava o stdout vazio como artefato de estado, mesmo com exit diferente de zero, e quebra a imutabilidade do parecer

O gap encontrado: quando o comando falha e não grava o artefato, o motor cria o artefato com o stdout (vazio). Num diretório real, `review/v1_parecer.json` vazio já existe e `GravarParecer` recusa (`v1 ja tem parecer`). Um parecer vazio também não passa em `Liberado` (`ErrParecerInvalido`), mas bloqueia o parecer válido.

Onde está: `internal/orchestrix/backends.go:243-265` (`runScript`: `if !artifactExists(...) { err = writeArtifact(...) }` após `spawnEnvCaptured`, sem checar `code`); `internal/video/distribuicao/revisao.go:99-102`.

Evidência real: leitura de `runScript`: a gravação do stdout acontece independentemente do `code`. `GravarParecer`: `if _, err := os.Stat(caminho); err == nil { return ... "ja tem parecer" }`.

Como interfere no resultado final: em execução direta no projeto (M01 ou depois da correção do G03), uma falha do n01 deixa um arquivo que trava a revisão seguinte, sem aviso claro.

Como eliminar, passo a passo:
1. Em `runScript`, só gravar o stdout como artefato se `code == 0` (arquivo `internal/orchestrix/backends.go`).
2. Remover o artefato parcial quando `code != 0`.
3. Teste: script que sai com 2 e escreve em stdout não deixa o artefato.

### G08 • MÉDIO • `spec_ref` errado, retry ignorando `max_attempts`, SKILL sem `--allow-scripts`, triagem inexistente

O gap encontrado:
- O pai usa `spec_ref: AC-E02.1` (agenda) para esta etapa; os ACs corretos são `AC-E03.1` a `AC-E03.5`.
- `limits.max_attempts: 3` do pai não é lido; o retry é fixo em 2.
- A SKILL manda `legoloop exec legoloop-video-distribuicao-revisao` sem `--allow-scripts`; o nó é `script`.
- A triagem tem `--etapa` e slashes inexistentes; `comandos/` tem arquivo com nome duplicado; a SKILL (12 linhas) não tem `consumes/produces/artifact/gate`.

Onde está: pai `pipeline.dag.json`; `SKILL.md` do filho; `triagem.json`; `internal/orchestrix/backends.go:243-246`; `internal/runner/retry.go:11`.

Evidência real: `SPEC_VIDEO_DISTRIBUICAO.md:20-24` (`AC-E03.1..E03.5`); `grep -rn 'max_attempts\|MaxAttempts' internal --include=*.go` (sem testes): 0 linhas; `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`.

Como interfere no resultado final: rastro de spec falso; comando oficial falha na primeira chamada; triagem roteia para vazio.

Como eliminar, passo a passo:
1. `spec_ref: AC-E03.1..E03.5` no pai e no filho.
2. `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (ver `analise_legoloop-video-distribuicao.md` G09).
3. Corrigir SKILL e comando: `... exec legoloop-video-distribuicao-revisao --allow-scripts --workdir <projeto>`.
4. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.

### G09 • BAIXO • Imutabilidade do parecer depende de checagem não atômica; configuração

O gap encontrado: `GravarParecer` confere com `os.Stat` e depois grava com `gravarAtomico`, que usa arquivo temporário de nome fixo (`caminho + ".tmp"`) e `os.Rename`, que substitui o destino. Dois gravadores simultâneos podem sobrescrever o parecer. Além disso: `routing: sonnet` em nós sem modelo; `anticorpos.json` e `memoria_execucao.json` vazios.

Onde está: `internal/video/distribuicao/revisao.go:99-107`; `internal/video/distribuicao/acervo.go:100-109`; `pipeline.dag.json`.

Evidência real: `acervo.go:104-108`: `tmp := caminho + ".tmp"`, `os.WriteFile(tmp, ...)`, `os.Rename(tmp, caminho)`. `revisao.go:100`: `os.Stat` antes da gravação. O DAG roda 1 worker (`max_parallel_workers: 1` no pai), por isso o risco é baixo hoje.

Como interfere no resultado final: o parecer "nunca sobrescrito" (`AC-E03.2`) vale só em execução serial.

Como eliminar, passo a passo:
1. Em `GravarParecer`, criar o arquivo com `os.OpenFile(..., O_CREATE|O_EXCL)` ou `os.Link` do temporário.
2. Usar nome temporário único (`os.CreateTemp`).
3. Teste concorrente: dois `GravarParecer` simultâneos → um sucesso e um `ErrParecerInvalido`.
4. Limpar `routing`; registrar o primeiro anticorpo real (G01) em `anticorpos.json`.

## 3. Melhorias e sugestões

### M01 • Executar no diretório real do projeto
Qual é a melhoria: modo de nó que usa o diretório do pai com `write_boundary: strict`.
Onde deve ser implementada: `internal/orchestrix/subloop.go`.
Como vai interferir: pareceres e liberações persistem, como a SPEC exige (ver `analise_legoloop-video-distribuicao.md` M01).
Plano: 1) `execution.workspace: project`. 2) Usar `workdir` do pai. 3) Teste com executor fake.

### M02 • Relatório de medições automáticas antes do parecer
Qual é a melhoria: `review/vN_medidas.json` com formato, duração, fps, LUFS e legenda queimada, calculado por ffprobe/ffmpeg e anexado ao pacote do revisor.
Onde deve ser implementada: `internal/video/distribuicao/revisao.go` (`GravarPacote`).
Como vai interferir: o revisor decide com números; reduz parecer subjetivo.
Plano: 1) Medir com `ffprobe`. 2) Incluir no pacote. 3) Teste com executor fake.

### M03 • Teste de contrato pai ↔ filho ↔ CLI
Qual é a melhoria: afirmar verbo, artefatos e `spec_ref` por nó.
Onde deve ser implementada: `internal/cli/video_distribuicao_test.go`.
Como vai interferir: pega G01, G02 antes da execução.
Plano: 1) Ler os DAGs. 2) Lista central de artefatos por verbo. 3) `go test ./internal/cli`.

## 4. Hipóteses a verificar

H1 • `revisao folhas` gera folhas e pacote a partir de um `renders/v1.mp4` real. Provar: rodar em cópia descartável de projeto com ffmpeg instalado.
H2 • Um artefato vazio criado pelo fallback do `runScript` bloqueia o parecer válido. Provar: teste com executor fake que falha com exit 2 e depois `GravarParecer`.
H3 • O sub-loop do pai não copia entradas. Provar: `studiodoc.DerivePorts` do filho em teste.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `publicar --projeto .` (exit 2) | `pipeline.dag.json`, `video_distribuicao.go` |
| G02 | CRÍTICO | Versão e artefatos fixos e errados (`v1_aprovado.json`) | `pipeline.dag.json`, `revisao.go:90,236` |
| G03 | CRÍTICO | Vídeo não entra; pareceres e folhas são apagados | `subloop.go:26,127`, `revisao.go:93` |
| G04 | ALTO | Sem nó de análise nem revisor sem contexto; parecer auto-declarado | `pipeline.dag.json`, `revisao.go:70` |
| G05 | ALTO | `stop_gate` sem aprovação e sem `revisao liberar` | `pipeline.dag.json` n02 |
| G06 | MÉDIO | Faltam requisitos `ffmpeg` e `ffprobe` | `pipeline.dag.json` |
| G07 | MÉDIO | `runScript` grava stdout vazio como artefato; bloqueia parecer | `backends.go:243` |
| G08 | MÉDIO | `spec_ref`, retry, `--allow-scripts`, triagem | `pipeline.dag.json`, `SKILL.md`, `triagem.json` |
| G09 | BAIXO | Imutabilidade não atômica; configuração | `revisao.go:99`, `acervo.go:100` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
