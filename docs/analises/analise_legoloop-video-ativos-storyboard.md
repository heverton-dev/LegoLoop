# Análise • processo `legoloop-video-ativos-storyboard`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-ativos-storyboard/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-ativos-storyboard/SKILL.md` e `comandos/legoloop-legoloop-video-ativos-storyboard.md`.
Não existe `processos/legoloop-video-ativos-storyboard.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-ativos`, os irmãos `-elenco` e `-cenarios`, `internal/orchestrix/orchestrix.go`, `backends.go`, `subloop.go`, `internal/runner/retry.go`, `internal/cli/diorama_ativos.go`, `diorama_roteiro.go`, `internal/video/ativos/processo.go`, `storyboard.go`, `autoria.go`, `prevoo.go`.
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-ativos-storyboard/pipeline.dag.json` → `✓ legoloop-video-ativos-storyboard v1.0.0 — 2 nós válidos, sem ciclos`; `bin/legoloop.exe video-ativos executar --projeto <pasta vazia>` (prova do formato `map[...]`); `grep`, `ls`, `git status --short` (vazio).
Não verificado por execução: compilação real de `cenas.json` com roteiro verdadeiro (exige as Etapas 3 e 4 concluídas).
Verificação que passou: o artefato `cenas.json` do nó `n01` bate com o caminho que o motor grava (`storyboard.go`, `gravarJSONSeguro(projDir, "cenas.json", sb)`). É o único filho de `ativos` com esse alinhamento.

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_montar_storyboard` (`script`) roda `legoloop video-ativos executar --projeto .` e espera `cenas.json`.
`n02_stop_gate_storyboard` (`stop_gate`) espera `storyboard_aprovado.json`.
Entrada declarada: `cenarios/cenarios.json`, produzido por `legoloop-video-ativos-cenarios` (`pipeline.dag.json:3-9`).
Quem chama: o nó `sub03_storyboard` do pai e o operador via `legoloop exec legoloop-video-ativos-storyboard`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Com política `humano` o comando não gera `cenas.json` e o gate passa mesmo assim
O gap encontrado: `executar` para na Etapa 3 (ou 4) quando falta `--aprovar`; `cenas.json` não é criado. O motor então grava o stdout da CLI (`map[ok:true resultado:0x...]`) como `cenas.json`, e o gate `file_exists` passa.
Onde está: `pipeline.dag.json:14-27`; `internal/video/ativos/processo.go:65-75, 87-98`; `internal/orchestrix/backends.go:261-263`; `internal/cli/diorama_ativos.go:77-84`.
Evidência real: `exigeParadaGate` verdadeiro para `Modo == "humano"` (`processo.go:103-108`; `internal/video/roteiro/schemas.go:218-226`). `Executar` retorna antes de `ExecutarEtapa5Storyboard` (`processo.go:70-74`). A CLI devolve exit 0. `runScript` grava stdout se o artefato falta (`backends.go:261`). Sem `--json`, `responderDiorama` imprime `%v`: `bin/legoloop.exe video-ativos executar --projeto <vazia>` imprimiu `map[erro:diorama-ativos: pre-voo bloqueado: projeto.json: ... ok:false]`.
Como interfere no resultado final: o Ciclo 3 (voz, timeline, render) recebe um `cenas.json` que não é JSON e falha tarde, longe da causa.
Como eliminar, passo a passo:
1. Criar `video-ativos etapa5` que exige `cenarios_aprovados.json` e só compila o storyboard (`internal/cli/diorama_ativos.go`).
2. Acrescentar `--json` ao `command` e parar de gravar stdout como artefato quando o nó já declara um artefato produzido pelo comando.
3. Fazer o nó falhar se `AguardandoGate != ""` (código 3).
4. Verificar: teste de CLI com projeto `humano` e outro `mecanico`.

### G02 • CRÍTICO • O Stop-Gate de aprovação não tem quem escreva a aprovação
O gap encontrado: `n02_stop_gate_storyboard` só testa `file_exists('storyboard_aprovado.json')`.
Onde está: `pipeline.dag.json:35-51`; `orchestrix.go:116-118`; `internal/dag/parse.go:200`.
Evidência real: `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `grep -rn 'storyboard_aprovado' --include=*.go --include=*.json --include=*.md .` fora dos DAGs devolve zero linhas.
Como interfere no resultado final: o filho nunca conclui. Dentro do pai a pasta é temporária e some (`subloop.go:22-26`).
Como eliminar, passo a passo:
1. Criar `legoloop video-ativos aprovar --gate etapa5_storyboard` que grava `aprovado_por`, data ISO e hash de `cenas.json`.
2. Trocar o gate para `file_exists(...) && has_pattern(..., "aprovado_por")`.
3. Verificar: teste de CLI.

### G03 • ALTO • O gate de qualidade do storyboard existe na CLI, mas nenhum nó o chama
O gap encontrado: `video-ativos validar-storyboard` (100% das linhas, cenário existente, metáfora, ≥ 4 elementos móveis) não está no DAG.
Onde está: `pipeline.dag.json:12-52`; `internal/cli/diorama_ativos.go:37, 88-107`.
Evidência real: `grep -rn 'validar-storyboard' processos/*/pipeline.dag.json` devolve zero linhas. O comando lê `flow/cenarios.json` (`diorama_ativos.go:98`) e `cenas.json`.
Como interfere no resultado final: o humano aprova um storyboard que ninguém validou por máquina; cobertura incompleta só aparece no render.
Como eliminar, passo a passo:
1. Inserir nó `n01b_validar_storyboard` (`script`: `legoloop video-ativos validar-storyboard --projeto . --json`) entre os nós `n01` e `n02`.
2. Fazer o stop-gate depender dele.
3. Verificar: `legoloop validate` e teste com `cenas.json` incompleto.

### G04 • ALTO • A entrada declarada é só uma e não chega ao filho
O gap encontrado: `entradas` lista `cenarios/cenarios.json`; o comando lê `projeto.json`, `marca.json`, `script.json`, `plano.md`, `flow/cenarios.json` e os sprites de `sprites/*.json`.
Onde está: `pipeline.dag.json:3-9`; `prevoo.go:83-96`; `subloop.go:70-83, 127-159, 188-190`.
Evidência real: `cenarios/cenarios.json` não é produzido pelo motor (ver `analise_legoloop-video-ativos-cenarios.md`, G01). `parseSubDAG` descarta `entradas` (`subloop.go:70-83`); `DerivePorts` devolve `Artifact:Any` (catálogo sem entrada: `grep -n 'video-ativos' internal/graph/*.go` = zero linhas); `copySubloopInput` ignora arquivo ausente.
Como interfere no resultado final: dentro do pai o nó roda em pasta vazia e o pré-voo bloqueia.
Como eliminar, passo a passo:
1. Listar as entradas reais em `entradas` e em `inputs` do nó `sub03_storyboard` do pai.
2. Fazer `copySubloopInput` falhar quando falta uma entrada declarada.
3. Verificar: teste com executor fake que confere os arquivos na pasta estéril.

### G05 • MÉDIO • O storyboard usa só o primeiro sprite do elenco
O gap encontrado: `ExecutarEtapa5Storyboard` passa `primeiroSpriteID(sprites)` e `elencoIDs = nil` a `CompilarCenasAutorais`.
Onde está: `internal/video/ativos/storyboard.go` (função `ExecutarEtapa5Storyboard`, `primeiroSpriteID` em `:178-183`); `internal/video/ativos/autoria.go:14, 28, 40-44`.
Evidência real: `escolherHeroiCena(idx, ids)` devolve `""` quando `len(ids) == 0` (`autoria.go:40-43`); `primeiroSpriteID` devolve `sprites[0].ID` (`storyboard.go:178-183`).
Como interfere no resultado final: um elenco com vários personagens aparece em todas as cenas só com o primeiro; a Etapa 3 é desperdiçada.
Como eliminar, passo a passo:
1. Passar os IDs de `res.Sprites` como `elencoIDs` (`storyboard.go`, chamada a `CompilarCenasAutorais`).
2. Acrescentar teste de `ExecutarEtapa5Storyboard` com 3 personagens que confira rodízio.
3. Verificar: `go test -count=1 ./internal/video/ativos -run Storyboard`.

### G06 • ALTO • O nó repete o pipeline inteiro e o retry repete custos
O gap encontrado: o nó roda `executar` completo (pré-voo, fichas, elenco, cenários, storyboard) e o motor repete falhas (`MaxNodeRetries = 2`); `limits.max_attempts` não é lido.
Onde está: `processo.go:48-100`; `internal/runner/retry.go:11,19`.
Evidência real: em `mecanico` nenhum gate para; `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) devolve zero linhas.
Como interfere no resultado final: o filho do storyboard pode regerar fichas e cenários no Flow só para montar um JSON local.
Como eliminar, passo a passo:
1. Usar o subcomando `etapa5` (G01).
2. Ler `limits.max_attempts` e declarar `1`.
3. Verificar: contagem de chamadas ao Flow em teste fake.

### G07 • MÉDIO • Constante `AlvoCorteS: 3.2` fixa no código
O gap encontrado: o alvo de corte do storyboard é `3.2` s, literal.
Onde está: `internal/video/ativos/storyboard.go` (struct `Storyboard{... AlvoCorteS: 3.2 ...}` em `ExecutarEtapa5Storyboard`).
Evidência real: leitura do código; `projeto.json` tem `duracao_alvo_s` (`internal/video/roteiro/schemas.go` / SKILL do roteiro `skills/legoloop-video-roteiro/SKILL.md:27`), mas o campo não entra no cálculo.
Como interfere no resultado final: formatos curtos (9:16) e longos (16:9) recebem o mesmo ritmo.
Como eliminar, passo a passo:
1. Derivar o alvo de `proj.DuracaoAlvoS / len(script.Lines)` com limites mínimo e máximo.
2. Teste com 2 durações.
3. Verificar: `go test ./internal/video/ativos -run Storyboard`.

### G08 • MÉDIO • SKILL é esqueleto, sem contratos nem invariantes
O gap encontrado: a SKILL tem 15 linhas e só manda rodar `legoloop exec`. Ela não cita cobertura de 100% das linhas nem ≥ 4 elementos móveis (que estão em `skills/legoloop-video-ativos/SKILL.md:36`).
Onde está: `skills/legoloop-video-ativos-storyboard/SKILL.md:1-15`.
Evidência real: `cat -n` do arquivo.
Como interfere no resultado final: um agente que lê só esta SKILL não conhece o gate da Etapa 5.
Como eliminar, passo a passo:
1. Reescrever com consumes/produces reais e o checklist da Etapa 5.
2. Verificar: `grep -c 'NUNCA'` ≥ 1.

### G09 • MÉDIO • Anticorpos vazios e rastreabilidade ausente
O gap encontrado: `anticorpos.json` tem `"dominio":[]`; o DAG não tem `spec_ref`, `upstream_signatures`, `execution_strategy` nem `schema_version`.
Onde está: `anticorpos.json:1`; `ANTICORPOS.md:4-6`; `pipeline.dag.json:1-72`.
Evidência real: leitura dos arquivos; o pai usa `AC-E02.1` e a SPEC tem os critérios da Etapa 5 em `docs/specs/2026-11-24_SPEC_LEGOLOOP_DIORAMA_ATIVOS.md` (`grep -n 'AC-E02' docs/specs/2026-11-24_SPEC_LEGOLOOP_DIORAMA_ATIVOS.md`). Nós `script` não recebem anticorpos (`orchestrix.go:156`).
Como interfere no resultado final: o processo não liga a critérios de aceitação nem acumula aprendizado.
Como eliminar, passo a passo:
1. Acrescentar `spec_ref` e `upstream_signatures`.
2. Registrar anticorpos reais do storyboard (cobertura, cenário inexistente).
3. Verificar: `legoloop validate`.

### G10 • BAIXO • Comandos, triagem, graduação e roteamento
O gap encontrado: a triagem usa `/legoloop-video-ativos-storyboard-n01_montar_storyboard` e `-n02_stop_gate_storyboard`; `comandos/` só tem `legoloop-legoloop-video-ativos-storyboard.md` (prefixo duplicado); não há `graduacao.json`; os 2 nós declaram `routing: manual/sonnet`, sem uso.
Onde está: `triagem.json:17, 26`; `pipeline.dag.json:29-32, 46-49`.
Evidência real: `ls` mostra 1 arquivo de comando; `Execute` não roteia modelo para `script`/`stop_gate` (`orchestrix.go:104-118`).
Como interfere no resultado final: slash de etapa leva a comando inexistente; ruído de custo.
Como eliminar, passo a passo:
1. Renomear o comando e criar os de etapa (ou remover da triagem).
2. Trocar `routing` por `model: none`.
3. Rodar a graduação.
4. Verificar: cada `slash_command` tem arquivo.

## 3. Melhorias e sugestões

### M01 • Subcomando `video-ativos etapa5` e `aprovar`
Qual é a melhoria/sugestão: um comando só de storyboard, com `--json` e códigos 0, 3 e 1, mais o comando de aprovação.
Onde deve ser implementada: `internal/cli/diorama_ativos.go`, `internal/video/ativos/processo.go`.
Como vai interferir no resultado final: elimina G01, G02 e G06.
Plano passo a passo: 1. Extrair a Etapa 5. 2. Criar o subcomando. 3. Teste de CLI. 4. Atualizar o nó.

### M02 • Quadro de contato do storyboard no Stop-Gate
Qual é a melhoria/sugestão: mostrar a linha do tempo de cenas (cenário, herói, câmera) na sessão A2UI.
Onde deve ser implementada: painel Studio (`sessao_publicar`).
Como vai interferir no resultado final: aprovação por imagem, não por JSON.
Plano passo a passo: 1. Renderizar miniaturas. 2. Publicar. 3. Gravar `aprovado_por`.

### M03 • Contrato pai→filho verificado no `legoloop validate`
Qual é a melhoria/sugestão: verificar `entradas` do filho contra `inputs` do pai e `sub_artifact`.
Onde deve ser implementada: `internal/dag` e `internal/cli` (validate).
Como vai interferir no resultado final: pega G04 antes da execução (hoje `validate` devolve ✓).
Plano passo a passo: 1. Carregar o filho. 2. Comparar. 3. Falhar por nó. 4. Cobrir com `go test`.

## 4. Hipóteses a verificar

H1 • `ValidarStoryboard` pode reprovar o storyboard autoral com roteiros curtos (menos cenários que linhas). Provar: `go test ./internal/video/ativos -run Storyboard` e um caso de 1 cenário.
H2 • `plano.md` pode não ter tabela de dispositivos (`ExtrairDispositivosPlanoMD`). Provar: rodar com `plano.md` sem tabela e olhar `Cenarios`.
H3 • O arquivo `cenas.json` antigo pode permanecer no projeto e enganar o gate. Provar: rodar duas vezes e comparar o carimbo do arquivo.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | `humano` não gera `cenas.json`, gate passa | processo.go:70; backends.go:261 |
| G02 | CRÍTICO | Stop-Gate sem escritor da aprovação | orchestrix.go:116 |
| G03 | ALTO | `validar-storyboard` não está no DAG | pipeline.dag.json:12-52 |
| G04 | ALTO | Entradas não chegam ao filho | subloop.go:70,188 |
| G05 | MÉDIO | Só o primeiro sprite é usado | autoria.go:40 |
| G06 | ALTO | Pipeline inteiro + retry | retry.go:11 |
| G07 | MÉDIO | `AlvoCorteS` fixo em 3.2 | storyboard.go |
| G08 | MÉDIO | SKILL é esqueleto | SKILL.md:1-15 |
| G09 | MÉDIO | Anticorpos vazios e sem rastreio | anticorpos.json:1 |
| G10 | BAIXO | Comandos, triagem, graduação, roteamento | triagem.json:17 |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
