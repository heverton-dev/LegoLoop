# Análise • processo `legoloop-video-rea-transcrever`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-rea-transcrever.processo.json`.
- `processos/legoloop-video-rea-transcrever/`: `pipeline.dag.json`, `legoloop-video-rea-transcrever.studio.json`, `triagem.json`, `swarm.plan.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`.
- `skills/legoloop-video-rea-transcrever/SKILL.md` e `comandos/legoloop-legoloop-video-rea-transcrever.md`.
- Cópia do DAG em `docs/dags/2026-11-15_DAG_VIDEO_REA_TRANSCREVER.json`.
- Código: `internal/videorea/crawler_download.go` (`TranscribeAudioWithRunner`), `internal/orchestrix/backends.go` (`callClaude`), `prompt.go`, `orchestrix.go`, `internal/fabricar/peca_unica.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-rea-transcrever/pipeline.dag.json` e a cópia em `docs/dags/` → `✓ ... 1 nós válidos, sem ciclos`.
- `bin/legoloop.exe validate processos/legoloop-video-rea-transcrever.processo.json` → `erro: dag: json inválido: json: unknown field "nome"`.
- `ls /c/Users/trcnologia/tools/whisper-cpp/Release/whisper-cli.exe` → existe. `ls /c/Users/trcnologia/.cache/whisper-models/ggml-small.bin` → `No such file or directory`.
- `grep -rn 'swarm.plan' --include=*.go internal`; `grep -n '"--tools"' internal/orchestrix/backends.go`.

Limite honesto: o processo NÃO foi executado (exige LLM e áudio real). Veja a seção 4.

## 1. Como o processo funciona hoje (resumo)

É uma "peça única" gerada por `legoloop fabricar`: 1 nó `skill` (`e01`, nome "Script", ref `skills/legoloop-video-rea-transcrever`), `routing.mode: suggested` (`sonnet`, fallback `code-fast`), sem `context_in`, sem `inputs`.

O objetivo (texto livre) pede: converter áudio AAC em WAV 16 kHz mono com `ffmpeg`, transcrever com `C:\Users\trcnologia\tools\whisper-cpp\Release\whisper-cli.exe` e o modelo `ggml-small.bin`, verificar que os dois caminhos existem, usar `read_file` multimodal como plano B e gravar `transcricao.txt`.

O nó grava `out/01_script.md`. O gate exige `file_exists` + `word_count >= 30` + ausência de `{{`.

O único vínculo vem de `processos/legoloop-video-rea/pipeline.dag.json:103` (nó `n02_forensics_dissection`, campo `"peca": "legoloop-video-rea-transcrever"`). Esse campo é só vínculo (`internal/dag/types.go:174`: "só vínculo, o nó mantém o próprio comando"): o n02 roda `legoloop video-rea forensics`, e esta peça nunca é executada pelo macroprocesso.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Um nó `skill` sem ferramentas não transcreve nada; o gate aprova texto inventado

O gap encontrado: o objetivo exige executar `ffmpeg` e `whisper-cli.exe`. O motor roda nós `skill` com `claude -p --tools ""` e instrui "Responda SOMENTE com o conteúdo final do artefato". O modelo não tem como rodar comando nem abrir áudio. O gate só conta 30 palavras e procúr `{{`.

Onde está: `pipeline.dag.json` nó `e01` (`type: skill`, `output.gate`); `internal/orchestrix/backends.go:183-184`; `internal/orchestrix/prompt.go:31`.

Evidência real:
- `backends.go:184`: `"--strict-mcp-config", "--safe-mode", "--setting-sources", "user", "--tools", "", "--disable-slash-commands"`.
- `prompt.go:31`: `Você é um executor de tarefa única, sem histórico. Responda SOMENTE com o conteúdo final do artefato ...`.
- Gate do nó: `file_exists('out/01_script.md') && word_count('out/01_script.md') >= 30 && !has_pattern('out/01_script.md', '\{\{')`.

Como interfere no resultado final: o processo "passa" com qualquer texto de 30 palavras, inclusive uma transcrição inventada. Em engenharia reversa de vídeo isso contamina o dossiê inteiro.

Como eliminar, passo a passo:
1. Trocar o nó por `type: script`, com `command` real: `ffmpeg -y -i <aac> -ar 16000 -ac 1 <wav>` e `whisper-cli.exe -m <modelo> -f <wav> -otxt` (dois nós) ou por um subcomando Go que reutilize `videorea.TranscribeAudioWithRunner` (`crawler_download.go:112`).
2. Gate com `exit_code == 0 && file_exists('transcricao.txt') && word_count('transcricao.txt') >= 30`.
3. Verificação: `bin/legoloop.exe validate` e uma execução com áudio curto de teste.

---

### G02 • CRÍTICO • O modelo `ggml-small.bin` não existe, o áudio de entrada não é declarado e o artefato não é `transcricao.txt`

O gap encontrado: os três pontos que o objetivo exige não fecham:
- o modelo `C:\Users\trcnologia\.cache\whisper-models\ggml-small.bin` não existe neste host;
- o nó não tem `context_in` nem `inputs` para o áudio AAC;
- o `output.artifact` é `out/01_script.md`, não `transcricao.txt`.

Onde está: `pipeline.dag.json` nó `e01`; `.processo.json` campo `objetivo`; `SKILL.md` seção 1.

Evidência real: `ls /c/Users/trcnologia/.cache/whisper-models/ggml-small.bin` → `No such file or directory`; `ls .../whisper-cli.exe` → existe; `jq '.nodes[0] | {ci:.context_in, in:.inputs, art:.output.artifact}'` → `null`, `null`, `out/01_script.md`.

Como interfere no resultado final: o "Plano A" (whisper local) não roda; o processo cai no plano B ("read_file multimodal"), que não existe no executor sem ferramentas (G01).

Como eliminar, passo a passo: 1. Baixar o modelo ou apontar o caminho real (por variável `${WHISPER_MODELO}`). 2. Declarar o áudio por `context_in` ou `--var AUDIO=...`. 3. Alinhar o artefato ao nome prometido. 4. Pré-voo: `ls` do binário e do modelo antes do nó.

---

### G03 • ALTO • Caminhos absolutos do usuário gravados no contrato

O gap encontrado: o `objetivo`, a descrição do DAG e a SKILL carregam `C:\Users\trcnologia\...`. O processo só funciona nesta máquina e expõe o nome de usuário em três arquivos.

Onde está: `pipeline.dag.json` campo `description`; `.processo.json`; `legoloop-video-rea-transcrever.studio.json`; `SKILL.md`.

Evidência real: `grep -n 'C:\\\\Users' processos/legoloop-video-rea-transcrever/pipeline.dag.json` encontra a linha `description` (e as cópias).

Como interfere no resultado final: não portabilidade (Windows de outro usuário, Linux, CI) e risco de vazar o caminho em relatórios.

Como eliminar, passo a passo: 1. Usar variáveis `${WHISPER_CLI}` e `${WHISPER_MODELO}` com padrão do ambiente (`LOCALAPPDATA`/`USERPROFILE`). 2. Documentar. 3. `grep -rn 'C:\\\\Users' processos/ skills/`.

---

### G04 • ALTO • Duplica a transcrição que o `video-rea` já tem em código

O gap encontrado: `TranscribeAudioWithRunner` e `scripts/whisper_palavras.py` (com teste `scripts/test_whisper_palavras.py`) já transcrevem. O processo cria um caminho paralelo, por LLM, sem teste; o `legoloop-video-rea` o referencia só por `peca` (vínculo sem execução, `pipeline.dag.json:103`) e usa o código Go no n02.

Onde está: `internal/videorea/crawler_download.go:112`; `scripts/whisper_palavras.py`; `pipeline.dag.json` nó `e01`.

Evidência real: `ls scripts` lista `whisper_palavras.py` e `test_whisper_palavras.py`; `grep -n 'func TranscribeAudioWithRunner' internal/videorea/crawler_download.go` → linha 112.

Como interfere no resultado final: duas implementações divergentes; a boa não é usada aqui.

Como eliminar, passo a passo: 1. Expor a transcrição existente como subcomando (`video-rea transcrever --audio <arq> --out <arq>`). 2. Trocar o nó por esse comando. 3. Teste de golden. 4. `go test ./internal/videorea`.

---

### G05 • MÉDIO • `swarm.plan.json` descreve `script` com Bash, mas o nó é `skill` e o runner não lê o plano

O gap encontrado: `swarm.plan.json` diz `tipo: script`, `ferramentas: [Read, Write, Edit, Bash]`. O DAG tem `type: skill`. O runner não lê o arquivo.

Onde está: `swarm.plan.json`; `pipeline.dag.json`; `internal/fabricar/peca_unica.go:58-68`.

Evidência real: `grep -rn 'swarm.plan' --include=*.go internal | grep -v _test` → só `fabricar/materialize.go` e `peca_unica.go` (gravam), nenhum leitor. `jq '.nodes[].type'` → `skill`.

Como interfere no resultado final: a promessa de ferramenta `Bash` não é cumprida.

Como eliminar, passo a passo: 1. Converter o nó em `script` (G01). 2. Ou implementar a leitura do plano no runner. 3. Remover o arquivo se não for usado.

---

### G06 • BAIXO • Quatro cópias do contrato, nomes genéricos e SKILL com Stop-Gate inexistente

O gap encontrado: `.processo.json` (recusado por `validate`), `pipeline.dag.json`, `.studio.json` e `docs/dags/...` repetem o mesmo contrato. O nó se chama "Script" e o artefato `01_script.md`. A SKILL manda parar num Stop-Gate humano que o DAG não tem. `consumes: Artifact:Idea`/`produces: Artifact:Spec` não descrevem a transcrição. `triagem.json` aponta `legoloop legoloop-video-rea-transcrever` (verbo inexistente).

Onde está: arquivos acima.

Evidência real: `legoloop validate processos/legoloop-video-rea-transcrever.processo.json` → `json: unknown field "nome"`; `jq '.nodes[].type'` → só `skill`.

Como interfere no resultado final: ruído e risco de cópias divergentes.

Como eliminar, passo a passo: 1. Escolher uma fonte de verdade. 2. Nomear nó e artefato pelo que fazem. 3. Acrescentar ou remover o Stop-Gate. 4. Corrigir `consumes`/`produces` e a triagem. 5. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Subcomando `video-rea transcrever`

Qual é a melhoria: comando Go que converte, transcreve e grava `transcricao.txt`, reutilizando `TranscribeAudioWithRunner` e o pré-voo de binário e modelo.
Onde deve ser implementada: `internal/cli/video_rea.go`, `internal/videorea`.
Como vai interferir no resultado final: transcrição determinística e testável, usada pelo `video-rea` e pelo `video-edition`.
Plano passo a passo: 1. Extrair a lógica. 2. Registrar o subcomando. 3. Teste com `Runner` falso. 4. Trocar o nó.

### M02 • Pré-voo de modelo

Qual é a melhoria: conferir `whisper-cli.exe` e o modelo antes do nó, com mensagem de como instalar.
Onde deve ser implementada: `internal/prevoo`.
Como vai interferir no resultado final: falha rápida e clara.
Plano passo a passo: 1. Acrescentar requisito. 2. `legoloop video-animado prevoo` como modelo. 3. Teste.

## 4. Hipóteses a verificar

- H1: o `claude -p` sem ferramentas inventa a transcrição. Prova: executar o nó com áudio ausente e conferir se o gate passa (com `timeout`).
- H2: `ref: skills/legoloop-video-rea-transcrever` resolve no cofre. Prova: a mesma execução.
- H3: `whisper-cli.exe` roda neste host. Prova: `whisper-cli.exe --help` com `timeout 10s`.

Verificado e sem gap: `legoloop validate` aprova o DAG e a cópia; `whisper-cli.exe` existe; `memoria_execucao.json` e `anticorpos.json` vazios, coerentes com um processo nunca executado.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó `skill` sem ferramentas; gate aprova texto inventado | `pipeline.dag.json` e01; `backends.go:184` |
| G02 | CRÍTICO | Modelo ausente; áudio não declarado; artefato ≠ `transcricao.txt` | `pipeline.dag.json` e01 |
| G03 | ALTO | Caminhos absolutos do usuário no contrato | `pipeline.dag.json`; `.processo.json` |
| G04 | ALTO | Duplica a transcrição em código do `video-rea` | `crawler_download.go:112` |
| G05 | MÉDIO | `swarm.plan.json` sem leitor e com `tipo` divergente | `swarm.plan.json` |
| G06 | BAIXO | Cópias do contrato, nomes genéricos, Stop-Gate ausente | `.processo.json`; `SKILL.md` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 1 • BAIXO 1 • Melhorias 2.
