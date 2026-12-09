# Análise • processo `legoloop-video-rea`

Data: 2026-12-08 • Modo: somente leitura (único arquivo escrito: este relatório; DAGs de experimento ficaram só no scratchpad da sessão).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-rea/`: `pipeline.dag.json` (6 nós), `triagem.json`, `anticorpos.json` (3 itens), `ANTICORPOS.md`, `memoria_execucao.json`. Não existe `.processo.json` nem `.studio.json`.
- `skills/legoloop-video-rea/SKILL.md` (7 etapas, 5 Stop-Gates) e `comandos/legoloop-legoloop-video-rea.md`.
- Código: `internal/cli/video_rea.go` (ingest, forensics, curate, gate, govern, book, `resolveRepoRoot`), `internal/videorea/crawler_download.go`, `gate.go`, `bundle_factory.go`.
- Motor: `internal/orchestrix/backends.go`, `internal/runner/runner.go`, `isolated.go`, `retry.go`, `artefatos_vars.go`; `internal/dag/provenance.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-rea/pipeline.dag.json` → `✓ ... sem ciclos`, 6 camadas.
- `timeout 170s go test -count=1 ./internal/videorea ./internal/videomotion ./internal/videofeature` → `ok` nos três (videorea 11,8 s).
- `ls docs/specs/2026-11-07_SPEC_LEGOLOOP_VIDEO_REA.md` e `docs/routes/2026-11-07_ROUTE_LEGOLOOP_VIDEO_REA.json` → existem. `git ls-files docs/videorea`, `git check-ignore -v docs/videorea/x/scratch/raw.json` → `.gitignore:27`.
- Experimentos fora do repositório (scratchpad `exp1`, `exp2`). O processo NÃO foi executado (exige yt-dlp, rede, modelo e Whisper).

Limite honesto: ingest real, transcrição e forense com LLM não foram exercitados. As 3 assinaturas hash de `upstream_signatures` não foram conferidas.

## 1. Como o processo funciona hoje (resumo)

6 nós `script`, cadeia linear, usando `legoloop video-rea <sub>` (o código existe e tem testes):
- n01 `ingest --url ${VIDEO_URL} --out docs/videorea/${SLUG}/scratch/raw.json`.
- n02 `forensics --input raw.json --out dossier.json` (gate com `has_pattern(..., 'repositories')`).
- n03 `curate --dossier dossier.json --out curation.json` (gate `has_pattern(..., 'findings')`).
- n04 `gate --report curation.json --approve --out curation_approved.json` (`inline`).
- n05 `govern --approval curation_approved.json --bundle docs/videorea --out governance_manifest.json`.
- n06 `book --bundle docs/videorea --out livro_manifest.json`.

n01, n02, n03, n05 e n06 são `isolated`. Variáveis `${VIDEO_URL}` e `${SLUG}` vêm de `--var`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • O "Stop-Gate humano" n4 é um script que se auto-aprova com `--approve`

O gap encontrado: o nó `n04_stopgate_approval` não é `stop_gate`; é `script` que roda `legoloop video-rea gate --approve`. A flag marca `Approved = true` e o gate de curadoria passa. Nenhum humano decide. A SKILL diz o contrário ("NUNCA avançar de Etapa sem aprovação explícita no Stop-Gate humano").

Onde está: `pipeline.dag.json` nó `n04_stopgate_approval` (`command` com `--approve`; gate `file_exists(...curation_approved.json)`); `internal/cli/video_rea.go:219-244` (`runGate`); `internal/videorea/gate.go:17-28`; `SKILL.md` seção 2 (regra 2) e seção 3 (STOP-GATE 01).

Evidência real:
- `video_rea.go:233-235`: `if *approve { report.Approved = true }`.
- `jq` no nó: `"type":"script"`, `command: [... gate, --report, ..., --approve, --out, ...]`, `execution.mode: inline`.
- `EvaluateCurationGate(&report, report.Approved)` (`gate.go:17`) lê o valor que a própria flag acabou de gravar.

Como interfere no resultado final: o processo materializa governança, DAG e livro a partir de uma curadoria que ninguém viu. Viola a regra "fato consumado" da SKILL e a Lei de Stop-Gates humanos.

Como eliminar, passo a passo:
1. Trocar o n04 por `type: stop_gate` com gate `file_exists('...curation.json') && prompt('Aprovar a curadoria (DEVE/PODE/NÃO PODE)?')`.
2. Fazer o n05 aceitar o relatório aprovado: o runner grava o carimbo de aprovação do `stop_gate` (hoje não grava, ver `analise_legoloop-video-animado.md` G01), ou o n05 chama `gate` sem `--approve` depois do prompt.
3. Remover `--approve` de qualquer DAG.
4. Verificação: `bin/legoloop.exe run legoloop-video-rea --non-interactive` deve bloquear no n04; `grep -rn -- '--approve' processos/*/pipeline.dag.json`.

---

### G02 • ALTO • O áudio baixado fica no worktree do n01 e some; n02 transcreve nada e segue com a descrição

O gap encontrado: `ingest` baixa o áudio para a pasta do `--out` (`docs/videorea/${SLUG}/scratch/audio.aac`) e grava `audio_path` RELATIVO no `raw.json`. O n01 é `isolated`; só `raw.json` é promovido. No n02 (outro worktree) o `context_in` traz só `raw.json`, então `audio.aac` não existe.

Onde está: `internal/videorea/crawler_download.go:65-70,78-87`; `internal/cli/video_rea.go:86-121` (dest = pasta do `--out`) e `:158-165` (transcrição com erro ignorado); `internal/runner/isolated.go:21-35,298-337`.

Evidência real:
- `crawler_download.go:78-87`: `findDownloadedAudio` devolve `filepath.Join(destDir, name)` (caminho relativo ao diretório de trabalho).
- `video_rea.go:158-165`: `if text == "" && vInput.AudioPath != "" ... { if tr, err := videorea.TranscribeAudioWithRunner(...); err == nil && tr != "" { text = tr } }`. O erro é descartado.
- `video_rea.go:166-168`: sem texto e sem descrição, cai em `fallbackVideoDesc`.
- n02 `context_in = [raw.json]` (só). `injectContextIn` (`isolated.go:229`) copia apenas o que está na lista.

Como interfere no resultado final: o dossiê ("transcrição Whisper, conceitos, repositórios") sai de título e descrição, não do áudio, sem aviso. O gate `has_pattern(... 'repositories')` passa porque o campo existe mesmo vazio ou inventado. A SKILL promete forense completa.

Como eliminar, passo a passo:
1. Acrescentar `docs/videorea/${SLUG}/scratch/audio.aac` (ou a pasta) a `context_out` do n01 e `context_in` do n02, e promover a pasta (hoje só `output.artifact` é promovido: `runner.go:432-470`), ou rodar n01 e n02 em `inline`.
2. No `executeForensics`, reprovar quando houver `AudioPath` e a transcrição falhar (não ignorar o erro).
3. Teste em `internal/cli` com `d.VideoRunner` falso e `AudioPath` inexistente.
4. Verificação: `go test ./internal/cli ./internal/videorea`.

---

### G03 • ALTO • O n05 grava a governança e as projeções no worktree isolado; só o manifesto sobrevive

O gap encontrado: `govern` chama `MaterializeAndProjectWithBrain(ctx, &report, "docs/videorea", root, b)`. `root` é o diretório atual (`resolveRepoRoot("")` → `os.Getwd()`), que no nó isolado é o worktree. O bundle (`INTENT`, `SPEC`, `PLAN`, `ROUTE`, livro, skill) e a projeção em `processos/<slug>` e `skills/<slug>` ficam lá e são apagados. O pai recebe só `governance_manifest.json`. O mesmo vale para o n06 (`book`).

Onde está: `pipeline.dag.json` nós n05 e n06 (`execution.mode: isolated`); `internal/cli/video_rea.go:247-281,529-538`; `internal/videorea/bundle_factory.go:30-50`.

Evidência real: `video_rea.go:529-538`: `resolveRepoRoot` devolve `os.Getwd()`. `bundle_factory.go:44-47`: `projectCanonical(bundle, repoRoot)` escreve sob `repoRoot`. `isolated.go:70-95`: o worktree é removido ao fim do nó.

Como interfere no resultado final: o Processo, a skill e o livro "fabricados" não chegam ao repositório; fica um manifesto que aponta para arquivos inexistentes.

Como eliminar, passo a passo: 1. Rodar n05 e n06 `inline` ou promover o bundle inteiro (`context_out` e cópia). 2. Passar `--repo` com a raiz real. 3. Teste de integração que confere os arquivos no pai após o n05. 4. Verificar com `ls processos/<slug>` após uma execução de teste.

---

### G04 • ALTO • O DAG não cobre o que a SKILL promete (7 etapas, 5 Stop-Gates, DAG, fixture, skill, fechamento)

O gap encontrado: a SKILL declara `artifact: processos/<slug>/processo.dag.json`, Stop-Gates SG-INTENT, SG-SPEC, SG-ROUTE e SG-DAG-FIXTURE, entrevista socrática, fixture de 3 s, instalação de skills e `legoloop fechar`. O DAG tem 6 nós, termina em `livro_manifest.json` e só tem uma barreira (auto-aprovada).

Onde está: `skills/legoloop-video-rea/SKILL.md` (front matter e seções 1 a 4); `pipeline.dag.json`.

Evidência real: `jq '.nodes[].id'` → `n01_crawler_ingest` a `n06_legopress_book`; a tabela da SKILL (seção 4) lista os mesmos 6 nós, mas o texto das seções 1 e 3 promete 7 etapas. `ls processos | grep -i 'processo.dag'` → nenhum arquivo `processo.dag.json` (o nome real é `pipeline.dag.json`).

Como interfere no resultado final: quem lê a SKILL espera intent, spec, route e fixture aprovados por humano. O processo não os entrega ou entrega sem aprovação.

Como eliminar, passo a passo: 1. Escolher o alvo: ou reduzir a SKILL ao que o DAG faz, ou acrescentar os nós e Stop-Gates (com `prompt(...)`). 2. Corrigir `artifact` e `gate` do front matter. 3. Teste que compara etapas da SKILL e nós do DAG. 4. `legoloop validate`.

---

### G05 • ALTO • Script com exit ≠ 0 é aprovado quando o gate é só `file_exists`

O gap encontrado: n01, n04, n05 e n06 usam gate `file_exists`. O motor grava o stdout como artefato mesmo com exit ≠ 0 e aprova. n02 e n03 têm a proteção parcial de `has_pattern`.

Onde está: `internal/orchestrix/backends.go:243-266`; `internal/runner/runner.go:387-410,506-520`; `retry.go:34`.

Evidência real: `exp1` (scratchpad): `ffmpeg -flag_inexistente_xyz` → `"status": "passed", "exit_code": 2880417800`, `saida.txt` com 0 byte, nota `andon_cord: ... %!w(<nil>)`.

Como interfere no resultado final: uma falha de `yt-dlp` (SSL, vídeo privado) produz `raw.json` vazio e o erro aparece só no n02.

Como eliminar, passo a passo: 1. `execNode` reprova exit ≠ 0 sem erro de execução. 2. `runScript` não grava stdout se `code != 0`. 3. Gate `file_exists(...) && exit_code == 0`. 4. Repetir `exp1`.

---

### G06 • MÉDIO • `--bundle docs/videorea` sem slug e `${SLUG}` solto: o slug do bundle vem da curadoria

O gap encontrado: n05 e n06 recebem `--bundle docs/videorea` (pasta-base). `NewTargetBundle(baseDir, report.SuggestedName)` define o slug pelo `SuggestedName` do relatório, não por `${SLUG}`. Os artefatos `docs/videorea/${SLUG}/scratch/*.json` podem não coincidir com a pasta do bundle.

Onde está: `pipeline.dag.json` nós n05 e n06; `internal/videorea/bundle_factory.go:34`; `video_rea.go:194-217` (`--name` opcional em `curate`).

Evidência real: `bundle_factory.go:34`: `NewTargetBundle(baseDir, report.SuggestedName)`. O n03 não passa `--name ${SLUG}`.

Como interfere no resultado final: o bundle pode nascer em `docs/videorea/<slug-sugerido>` enquanto o resto do processo lê `${SLUG}`; o n06 não acha o bundle ou compila outro.

Como eliminar, passo a passo: 1. Passar `--name ${SLUG}` no n03. 2. Passar `--bundle docs/videorea/${SLUG}` se o comando aceitar. 3. Teste de coerência de slug. 4. `go test ./internal/videorea`.

---

### G07 • MÉDIO • `COMPLETED` sem execução, memória vazia e anticorpos fora do DAG

O gap encontrado: os 6 nós estão `COMPLETED`. `memoria_execucao.json` tem `etapa_atual: ""` (2026-11-14). Os 3 anticorpos (`video-rea run pulava ingest`, `PDF stub`, `V2 ignorava matriz`) descrevem o comando `run`, que o DAG não usa; o DAG usa as etapas isoladas. Não há nó `skill`, então o motor não injeta anticorpos (`orchestrix.go:156`).

Onde está: `pipeline.dag.json`; `memoria_execucao.json`; `anticorpos.json`; `ANTICORPOS.md` (o antidoto da regra 3 está truncado em `-...` no front matter).

Evidência real: `jq` → 6 vezes `COMPLETED`; `cat anticorpos.json`; o `ANTICORPOS.md` mostra `"...custo somado real, dag_dynamic+triagem e -..."`.

Como interfere no resultado final: estado de progresso enganoso; lições aprendidas não chegam ao DAG de etapas.

Como eliminar, passo a passo: 1. Voltar a `PENDING`. 2. Regenerar `ANTICORPOS.md` sem truncar. 3. Registrar os erros G01, G02, G03 e G05. 4. `legoloop anticorpos` e `legoloop progresso`.

---

### G08 • BAIXO • Triagem e nomes

O gap encontrado: `triagem.json` tem `comandos_cli: ["legoloop legoloop-video-rea", "/legoloop-legoloop-video-rea"]`, `artefatos_ativos: null` e `pontos_entrada: ["cli","chat","studio"]`. A SKILL fala em `/legoloop-video-rea` e `legoloop exec` não menciona `--var VIDEO_URL`/`SLUG`.

Onde está: `triagem.json`; `SKILL.md`; `comandos/legoloop-legoloop-video-rea.md`.

Evidência real: `jq` em `triagem.json`; o comando de `comandos/` é `legoloop exec legoloop-video-rea` sem variáveis, e o runner recusa variável sem valor (`artefatos_vars.go`).

Como interfere no resultado final: `legoloop exec legoloop-video-rea` puro falha por falta de `--var`.

Como eliminar, passo a passo: 1. Documentar `--var VIDEO_URL=... --var SLUG=...` em SKILL e `comandos/`. 2. Corrigir a triagem. 3. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Usar `video-rea run --stop-gate` como motor único

Qual é a melhoria: o `run` já encadeia as etapas num só processo e suporta `--stop-gate`. O DAG pode chamar `run` e manter 1 nó, ou o `run` pode chamar o gate interativo.
Onde deve ser implementada: `internal/cli/video_rea.go` (`runProcessoCompleto`) e DAG.
Como vai interferir no resultado final: sem perda de arquivos entre worktrees.
Plano passo a passo: 1. Ler `runProcessoCompleto`. 2. Trocar os 6 nós por `run` + `stop_gate`. 3. Teste de golden.

### M02 • Passar `AudioPath` absoluto e validar a transcrição

Qual é a melhoria: gravar `audio_path` absoluto (ou relativo à raiz) no `raw.json` e falhar quando a transcrição não ocorrer.
Onde deve ser implementada: `internal/videorea/crawler_download.go`, `internal/cli/video_rea.go`.
Como vai interferir no resultado final: o dossiê passa a refletir o vídeo real.
Plano passo a passo: 1. Normalizar o caminho. 2. Propagar o erro. 3. Teste.

### M03 • Teste de contrato SKILL ↔ DAG

Qual é a melhoria: comparar etapas, artefatos e Stop-Gates da SKILL com o DAG.
Onde deve ser implementada: `internal/skills` ou `internal/artefato`.
Como vai interferir no resultado final: G04 deixa de reaparecer.
Plano passo a passo: 1. Ler o front matter. 2. Comparar com o DAG. 3. Falhar na divergência.

## 4. Hipóteses a verificar

- H1: `video-rea ingest` baixa áudio de um vídeo público no Windows. Prova: `legoloop video-rea ingest --url <URL curta> --out <tmp>/raw.json` com `timeout 120s`.
- H2: `MaterializeAndProjectWithBrain` grava em `processos/<slug>` do worktree. Prova: ler `projectCanonical` e rodar o n05 num projeto descartável.
- H3: `docs/videorea/**/scratch/` ignorado (`.gitignore:27`) afeta a cópia do worktree. Prova: `git worktree add --detach` de teste e `ls`.
- H4: o provedor de LLM do `forensics` está configurado (`legoloop doctor`).

Verificado e sem gap: `legoloop validate` aprova; `go test` dos pacotes `videorea`, `videomotion`, `videofeature` passa; os flags do DAG (`--url`, `--input`, `--dossier`, `--report`, `--approval`, `--bundle`, `--out`) existem em `video_rea.go`; spec e rota do processo existem; os 3 anticorpos descrevem funções reais (`ingestVideo`, `bundle_pdf.go`, `assets_collect.go`, `vault_match.go`, `dag_dynamic.go`).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | "Stop-Gate" n04 se auto-aprova com `--approve` | `pipeline.dag.json` n04; `video_rea.go:233` |
| G02 | ALTO | Áudio perdido entre worktrees; transcrição ignorada | `crawler_download.go:78`; `video_rea.go:158` |
| G03 | ALTO | Governança e projeções do n05/n06 somem com o worktree | `video_rea.go:529`; `bundle_factory.go:44` |
| G04 | ALTO | DAG não cobre as 7 etapas e 5 Stop-Gates da SKILL | `SKILL.md`; `pipeline.dag.json` |
| G05 | ALTO | Script com exit ≠ 0 aprovado | `backends.go:261`; `runner.go:387,506` |
| G06 | MÉDIO | Slug do bundle ≠ `${SLUG}` | `bundle_factory.go:34`; n03, n05, n06 |
| G07 | MÉDIO | `COMPLETED` sem execução; anticorpos fora do DAG | `pipeline.dag.json`; `anticorpos.json` |
| G08 | BAIXO | Triagem e variáveis não documentadas | `triagem.json`; `SKILL.md` |

Contagem: CRÍTICO 1 • ALTO 4 • MÉDIO 2 • BAIXO 1 • Melhorias 3.
