# Análise • processo `legoloop-video-distribuicao-vitrine`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-video-distribuicao-vitrine/` (`pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`). Não existe `.processo.json`.
- `skills/legoloop-video-distribuicao-vitrine/SKILL.md` e `comandos/legoloop-legoloop-video-distribuicao-vitrine.md`.
- O pai `legoloop-video-distribuicao` (DAG, SKILL, anticorpos) e os irmãos `-revisao`, `-agenda`, `-aprendizado`.
- Motor: `internal/orchestrix/orchestrix.go`, `backends.go:243` (`runScript`), `subloop.go`, `internal/runner/runner.go` e `retry.go`, `internal/studiodoc/ports.go`.
- Domínio: `internal/cli/video_distribuicao.go` (`distVitrine`, `distCapa`, `distPublicar`), `internal/video/distribuicao/vitrine.go` (`Vitrine`, `NotaTitulo`, `PontuarTitulos`, `Validar`, `validarArquivos`, `GravarPublicacao`), `capa.go` (`GerarCapa`), `revisao.go` (`ExigirLiberada`), `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md`.

Comandos reais (leitura, com `timeout` e `< /dev/null`):
- `bin/legoloop.exe validate processos/legoloop-video-distribuicao-vitrine/pipeline.dag.json` → `✓ legoloop-video-distribuicao-vitrine v1.0.0 — 2 nós válidos, sem ciclos`.
- Em pasta vazia (scratchpad), sem rede: `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório`, `exit=2`.
- `grep -n 'NotaTitulo\|PontuarTitulos'` em `internal/video/distribuicao` e no CLI (sem testes): `NotaTitulo` só é chamada por `PontuarTitulos` (`vitrine.go:106`), que só é chamada por `distVitrine` (`video_distribuicao.go:214`).
- `grep` por `copys\.json`, `copys_aprovadas`, `vitrine\.json` em `internal/video/distribuicao` e no CLI (sem testes): 0 linhas.
- `bin/legoloop.exe exec --help`: sem `--etapa`.

Limites: não executei o processo (precisa de Python com Pillow e de fundos de capa reais). Nunca li `.env*`. Pontos sem prova estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós: `n01_gerar_vitrine` (`type: script`, `legoloop video-distribuicao publicar --projeto .`, artefato `vitrine/copys.json`) e `n02_stop_gate_vitrine` (`stop_gate`, artefato `vitrine/copys_aprovadas.json`, gate `file_exists`).

Descrição: "elabora títulos de alto clique, descrições e capas". Entrada declarada: `review/v1_parecer.json`. Requisito: `legoloop` no PATH.

Quem chama: o pai (`sub02_vitrine`, artefato `vitrine.json`), o pré-voo agregado (`internal/prevoo/agregador.go:77`) e o operador.

O que o CLI faz de verdade, em três comandos: `vitrine pontuar --palavra P TÍTULO...` (nota cada título e imprime JSON); `capa --arquivo ARQ` (capa 1280x720 com fundo sem texto + texto por código, via Python/Pillow); `vitrine gravar --arquivo vitrine.json --titulo K` (valida o pacote e grava `publicacao.md`). O `vitrine.json` é ENTRADA de `gravar`, escrito por quem cria os títulos e capas. `GravarPublicacao` chama `ExigirLiberada` (`vitrine.go:~193`), que exige `review/vN_liberada.json` com parecer ENVIAR.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O nó chama `video-distribuicao publicar --projeto .`, que termina com exit 2; os comandos corretos são `vitrine pontuar`, `capa` e `vitrine gravar`

O gap encontrado: `publicar` exige o verbo `canais` ou `enviar` e lê `--projeto` como verbo. O nó de "geração de vitrine" não executa nenhuma etapa de vitrine.

Onde está: `pipeline.dag.json`, nó `n01_gerar_vitrine` (`command`, `ref`); `internal/cli/video_distribuicao.go` (`distPublicar`, `subDist`).

Evidência real:
- `bin/legoloop.exe video-distribuicao publicar --projeto .` → `video-distribuicao publicar --projeto: --projeto é obrigatório` e `exit=2`.
- `distPublicar` passa `args[0]` (`--projeto`) como verbo; `lerOpcoesDist` recebe `["."]` e não acha `--projeto`.
- `usoVideoDistribuicao`: `vitrine gravar --arquivo ARQ --titulo N`, `capa --arquivo ARQ`.

Como interfere no resultado final: o nó falha (exit 2, duas tentativas inúteis, `retry.go:11`) e `runScript` (`backends.go:243`) deixa `vitrine/copys.json` vazio como resíduo. Nenhuma capa, título ou `publicacao.md` é gerado.

Como eliminar, passo a passo:
1. Substituir o n01 por nós `script`: `capa --projeto ${PROJETO} --arquivo capas_pedido.json` (um por capa ou lista), depois `vitrine gravar --projeto ${PROJETO} --arquivo vitrine.json --titulo ${TITULO}`.
2. `legoloop validate processos/legoloop-video-distribuicao-vitrine/pipeline.dag.json`.
3. Teste em `internal/cli/video_distribuicao_test.go`: os `command` do DAG têm exit ≠ 2 com entradas válidas.

### G02 • CRÍTICO • Artefatos errados: `vitrine/copys.json` e `copys_aprovadas.json` não existem em código; o resultado real é `publicacao.md`; a dependência correta é `review/vN_liberada.json`

O gap encontrado: o filho declara `vitrine/copys.json` e `vitrine/copys_aprovadas.json`. O pai espera `vitrine.json`, que é a ENTRADA do `gravar`. O CLI grava `publicacao.md` (e as capas indicadas em `saida`). A entrada declarada (`review/v1_parecer.json`) não basta: `ExigirLiberada` exige `review/vN_liberada.json`.

Onde está: `pipeline.dag.json` (n01, n02, `entradas`); pai `sub02_vitrine` (`output.artifact: vitrine.json`); `internal/video/distribuicao/vitrine.go:~193-201` (`GravarPublicacao`), `revisao.go:253-263` (`ExigirLiberada`).

Evidência real:
- `grep -rn 'copys\.json\|copys_aprovadas\|vitrine\.json' internal/video/distribuicao internal/cli/video_distribuicao.go` (sem testes): 0 linhas.
- `vitrine.go:201`: `gravarAtomico(filepath.Join(projDir, "publicacao.md"), ...)`.
- `revisao.go:260-262`: `"%w: v%d sem registro de liberacao"` quando `review/vN_liberada.json` não existe.
- Sem `output.sub_artifact`, o pai procura `vitrine.json` na pasta do filho (`subloop.go:225,243`).

Como interfere no resultado final: o pai reprova por contrato. Com a entrada `v1_parecer.json` só, a vitrine é recusada por "sem registro de liberação". Se alguém criar `copys_aprovadas.json` à mão, o gate passa sem que exista vitrine.

Como eliminar, passo a passo:
1. Entrada: `review/v${VERSAO}_liberada.json`, `vitrine.json`, `renders/v${VERSAO}.mp4`, `renders/legenda.srt`, capas.
2. Saída do filho: `publicacao.md`; pai `sub02`: `output.artifact`/`sub_artifact` = `publicacao.md`.
3. Gate: `file_exists('publicacao.md') && has_pattern('publicacao.md','Rotulo de IA: sim')`.
4. Teste de contrato pai↔filho (M02).

### G03 • CRÍTICO • As entradas não chegam ao sub-loop; `publicacao.md` e as capas são apagados

O gap encontrado: o pai declara `context_in: [render.mp4]` e nenhum `inputs`. O sub-loop roda em pasta estéril. `Vitrine.Validar` confere no disco o vídeo, a legenda e as 3 capas por formato. Os resultados ficam na pasta temporária e são apagados.

Onde está: pai `sub02_vitrine`; `internal/orchestrix/subloop.go:22,26,127,243`; `internal/studiodoc/ports.go:86`; `internal/video/distribuicao/vitrine.go:134-160` (`validarArquivos`).

Evidência real:
- `collectSubloopInputs` copia só `n.Inputs`; sem eles usa `Consumes` do catálogo. `grep -n 'video-distribuicao' internal/graph/*.go`: 0 linhas → por código `AnyArtifact`, nada copiado.
- `validarArquivos`: `existe(projDir, c)` por capa e `existe(projDir, rel)` para `v.Video` e `v.SRT`; erro `arquivo %q ausente`.
- `finalizeSubloop` promove um único arquivo; `publicacao.md` e as capas geradas somem.

Como interfere no resultado final: `vitrine gravar` falha por arquivo ausente. Se rodasse, o pacote de publicação não chegaria ao projeto, e a agenda e o envio não o encontrariam.

Como eliminar, passo a passo:
1. No pai, `sub02` com `inputs: ["vitrine.json", "renders/v${VERSAO}.mp4", "renders/legenda.srt", "review/v${VERSAO}_liberada.json", "capas/…"]` e retenção de `publicacao.md` e `capas/*` (opção `retain_artifacts`, ver `analise_legoloop-video-render.md` G04) ou execução no diretório do projeto (M01).
2. Teste com executor fake: depois de `sub02`, `publicacao.md` existe no pai.

### G04 • ALTO • Ninguém cria o `vitrine.json` (5 títulos, 3 capas por formato, resumo, capítulos, fontes, tags); o nó se chama "gerar vitrine" mas só há validadores

O gap encontrado: o pacote da vitrine é criativo (títulos de alto clique, descrição com capítulos e fontes, fundos de capa). O CLI só pontua títulos, valida e grava. Nenhum nó `skill` redige o pacote e nenhum nó gera os fundos das capas.

Onde está: `pipeline.dag.json` (nó n01, `description`); `internal/video/distribuicao/vitrine.go:36-47` (`Vitrine`); `internal/cli/video_distribuicao.go` (`distVitrine`: só `pontuar` e `gravar`); `internal/video/distribuicao/capa.go:59` (`GerarCapa` exige `p.Fundo` pronto).

Evidência real: `Vitrine` tem 9 campos obrigatórios (`Validar`, `vitrine.go:113-134`). `GerarCapa` recebe `Fundo` e `Saida` e roda `python` com texto sobre o fundo; não cria o fundo. A SKILL do pai lista "fundos das capas" como entrada.

Como interfere no resultado final: o processo promete criar a vitrine e exige que o operador a monte inteira à mão antes. Nenhum contrato (schema) diz como.

Como eliminar, passo a passo:
1. Nó `skill` `n01_redigir_vitrine` (modelo, entradas: roteiro, parecer, regras de título) que grava `vitrine.json`, e depois `vitrine pontuar` para pontuar.
2. Declarar os fundos de capa como entrada obrigatória (`capas/fundos/*`), vindos do processo de ativos, sem abrir Flow neste processo.
3. Criar `schemas/vitrine.v1.json` com os campos de `Vitrine` e usar como gate de entrada.
4. Teste: `vitrine.json` sem `rotulo_ia` reprova antes do `gravar`.

### G05 • ALTO • O `stop_gate` não registra a escolha humana do título e das capas

O gap encontrado: o gate testa `vitrine/copys_aprovadas.json`, que nada grava. A decisão humana real é o índice `--titulo K` (0 a 4) e a escolha das capas. Nenhum nó pergunta ao operador.

Onde está: `pipeline.dag.json`, nó `n02_stop_gate_vitrine`; `internal/orchestrix/orchestrix.go` (`case dag.TypeStopGate`: `Execute` não faz nada); `internal/runner/runner.go:577`, `:598`; `internal/cli/video_distribuicao.go` (`distVitrine`, `--titulo`).

Evidência real: o `Prompter` só é consultado por gates com pergunta; `file_exists` não o usa; `exec --yes` não muda o resultado. `fmt.Sscan(o.titulo, &n)` lê o índice do título como flag.

Como interfere no resultado final: por código, o nó reprova por arquivo ausente; criado à mão, "aprova" sem escolha. O título publicado fica sem registro de quem escolheu.

Como eliminar, passo a passo:
1. Gate de pergunta listando os 5 títulos com nota e as capas; a resposta grava `vitrine/escolha.json` (índice, quem, quando).
2. `vitrine gravar --titulo ${INDICE}` lê o índice desse arquivo.
3. Teste do runner com `Prompter` fake: negar → `gate_failed`.

### G06 • MÉDIO • A nota dos títulos não é recalculada na gravação; a regra de título (`AC-E04.1`) não é imposta

O gap encontrado: `Vitrine.Validar` só confere a contagem de títulos e o limite de 100 caracteres. A nota (`Titulo.Nota`) e os motivos vêm do arquivo. `NotaTitulo` (60 caracteres, palavra principal, número, sem caixa alta) só roda em `vitrine pontuar`.

Onde está: `internal/video/distribuicao/vitrine.go:50` (`NotaTitulo`), `:113-134` (`Validar`), `:189-201` (`GravarPublicacao`); `docs/specs/2026-11-27_SPEC_VIDEO_DISTRIBUICAO.md:25` (`AC-E04.1`).

Evidência real: `grep -n 'NotaTitulo\|PontuarTitulos'` mostra `NotaTitulo` só em `vitrine.go:106` (dentro de `PontuarTitulos`) e `PontuarTitulos` só em `video_distribuicao.go:214`. `GravarPublicacao` escolhe `v.Titulos[escolhido]` sem checar a nota.

Como interfere no resultado final: um pacote com notas inventadas, ou o título de nota 0, vai para `publicacao.md` sem barreira. "5 títulos avaliados" (checklist da SKILL) não é verificável.

Como eliminar, passo a passo:
1. Em `Validar`, recalcular `NotaTitulo(t.Texto, palavra)` e recusar divergente (ou ignorar a nota do arquivo).
2. Em `GravarPublicacao`, exigir nota mínima configurável para o título escolhido.
3. Teste em `internal/video/distribuicao/vitrine_test.go`: nota declarada ≠ calculada → `ErrVitrineInvalida`.

### G07 • MÉDIO • Requisitos incompletos: faltam Python com Pillow (capas)

O gap encontrado: o único requisito é `legoloop` (circular). `GerarCapa` roda `python` com Pillow.

Onde está: `pipeline.dag.json` (`requisitos`); `internal/video/distribuicao/capa.go:72` (`ex.Executar(ctx, "python", ...)`); `internal/cli/video_distribuicao.go` (`distPrevoo`: `exec.Command("python", "-c", "import PIL")`).

Evidência real: leitura de `capa.go:72` e `distPrevoo`; o DAG não chama `prevoo`.

Como interfere no resultado final: o pré-voo agregado passa sem Python/Pillow; a falha aparece na geração da capa.

Como eliminar, passo a passo:
1. Declarar `python` e `pillow` com `deteccao` e `instalacao` (`pip install pillow`) para 3 SO, `obrigatorio: true`.
2. Ou nó inicial `video-distribuicao prevoo --projeto ${PROJETO}`.
3. Verificar: `legoloop video-animado prevoo` sem Pillow deve recusar.

### G08 • MÉDIO • `spec_ref` errado, retry ignorando `max_attempts`, SKILL sem `--allow-scripts`, triagem inexistente

O gap encontrado:
- O pai usa `spec_ref: AC-E02.1` (agenda) para a vitrine; os ACs corretos são `AC-E04.1` a `AC-E04.4`.
- `limits.max_attempts: 3` do pai não é lido; o retry é fixo em 2.
- A SKILL manda `legoloop exec legoloop-video-distribuicao-vitrine` sem `--allow-scripts`; o nó é `script`.
- A triagem tem `--etapa` e slashes inexistentes; `comandos/` tem arquivo com nome duplicado; a SKILL (12 linhas) não tem `consumes/produces/artifact/gate`.

Onde está: pai `pipeline.dag.json`; `SKILL.md` do filho; `triagem.json`; `internal/orchestrix/backends.go:243-246`; `internal/runner/retry.go:11`.

Evidência real: `SPEC_VIDEO_DISTRIBUICAO.md:25-28` (`AC-E04.1..E04.4`); `grep -rn 'max_attempts\|MaxAttempts' internal --include=*.go` (sem testes): 0 linhas; `runScript` devolve `"rode com --allow-scripts se confia neste processo"` sem a flag; `bin/legoloop.exe exec --help` não tem `-etapa`.

Como interfere no resultado final: rastro de spec falso; comando oficial falha; triagem roteia para vazio.

Como eliminar, passo a passo:
1. `spec_ref: AC-E04.1..E04.4` no pai e no filho.
2. `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (ver `analise_legoloop-video-distribuicao.md` G09).
3. Corrigir SKILL e comando: `... exec legoloop-video-distribuicao-vitrine --allow-scripts --workdir <projeto>`.
4. Remover `flag_cli`/`slash_command` falsos ou implementar `--etapa`.

### G09 • BAIXO • Configuração e avisos ignorados

O gap encontrado: `routing: sonnet` em nós sem modelo; `anticorpos.json` e `memoria_execucao.json` vazios (o anticorpo "vídeo enviado sem rótulo de IA" do pai é relevante aqui); o aviso de capa acima de 2 MB sai no JSON do `capa` e o DAG não o lê.

Onde está: `pipeline.dag.json`, `anticorpos.json`, `memoria_execucao.json`; `internal/video/distribuicao/capa.go:80-82`.

Evidência real: `capa.go:80-82`: `if info.Size() > LimiteCapaBytes { res.Aviso = "capa acima de 2 MB; ..." }`; `anticorpos.json`: `"dominio":[]`; `runScript` não chama `o.routes`.

Como interfere no resultado final: ruído; o aviso passa despercebido.

Como eliminar, passo a passo:
1. `routing: {mode: manual, model: none}`.
2. Copiar o anticorpo do rótulo de IA do pai para este filho.
3. Gate que falhe ou avise quando `aviso` não for vazio no JSON da capa.

## 3. Melhorias e sugestões

### M01 • Executar no diretório real do projeto
Qual é a melhoria: modo de nó que usa o diretório do pai com `write_boundary: strict`.
Onde deve ser implementada: `internal/orchestrix/subloop.go`.
Como vai interferir: `publicacao.md` e capas persistem para agenda e envio (ver `analise_legoloop-video-distribuicao.md` M01).
Plano: 1) `execution.workspace: project`. 2) Usar `workdir` do pai. 3) Teste com executor fake.

### M02 • Teste de contrato pai ↔ filho ↔ CLI
Qual é a melhoria: afirmar verbo, artefatos e `spec_ref` por nó.
Onde deve ser implementada: `internal/cli/video_distribuicao_test.go`.
Como vai interferir: pega G01, G02 antes da execução.
Plano: 1) Ler os DAGs. 2) Lista central de artefatos por verbo. 3) `go test ./internal/cli`.

### M03 • Prévia da vitrine em HTML para o Stop-Gate
Qual é a melhoria: `vitrine/previa.html` com títulos, notas, capas nos 3 formatos e descrição, para o operador escolher.
Onde deve ser implementada: novo nó `script` antes do gate e subcomando `vitrine previa`.
Como vai interferir: escolha informada, sem abrir arquivos um a um.
Plano: 1) Gerar o HTML a partir de `vitrine.json`. 2) Citar o caminho no prompt do gate. 3) Teste de snapshot.

## 4. Hipóteses a verificar

H1 • `vitrine gravar` com `renders/v1.mp4` não liberado falha com `v1 sem registro de liberacao`. Provar: teste em `vitrine_test.go` ou execução em cópia descartável de projeto.
H2 • O `capa` gera arquivo ≤ 2 MB para fundos típicos do Flow. Provar: `legoloop video-distribuicao capa --arquivo <pedido>` com fundo real.
H3 • O sub-loop do pai não copia entradas. Provar: `studiodoc.DerivePorts` do filho em teste.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Nó chama `publicar --projeto .` (exit 2) | `pipeline.dag.json`, `video_distribuicao.go` |
| G02 | CRÍTICO | Artefatos errados; real é `publicacao.md` e `vN_liberada.json` | `pipeline.dag.json`, `vitrine.go:201`, `revisao.go:253` |
| G03 | CRÍTICO | Entradas não chegam; `publicacao.md` e capas apagados | `subloop.go:26,127`, `vitrine.go:134` |
| G04 | ALTO | Ninguém cria `vitrine.json`; só há validadores | `pipeline.dag.json`, `vitrine.go:36` |
| G05 | ALTO | `stop_gate` não registra escolha humana | `pipeline.dag.json` n02 |
| G06 | MÉDIO | Nota dos títulos não é recalculada na gravação | `vitrine.go:50,113,189` |
| G07 | MÉDIO | Requisitos sem Python e Pillow | `pipeline.dag.json`, `capa.go:72` |
| G08 | MÉDIO | `spec_ref`, retry, `--allow-scripts`, triagem | `pipeline.dag.json`, `SKILL.md`, `triagem.json` |
| G09 | BAIXO | Configuração e avisos ignorados | `pipeline.dag.json`, `capa.go:80` |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
