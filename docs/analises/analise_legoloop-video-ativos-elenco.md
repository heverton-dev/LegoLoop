# Análise • processo `legoloop-video-ativos-elenco`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-ativos-elenco/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-ativos-elenco/SKILL.md` e `comandos/legoloop-legoloop-video-ativos-elenco.md`.
Não existe `processos/legoloop-video-ativos-elenco.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-ativos`, `internal/orchestrix/orchestrix.go` (`Execute`, `writeArtifact`), `backends.go` (`runScript`), `subloop.go`, `internal/runner/retry.go`, `internal/cli/diorama_ativos.go`, `internal/cli/diorama_roteiro.go` (`responderDiorama`), `internal/video/ativos/processo.go`, `elenco.go`, `prevoo.go`, `internal/dag/types.go`, `parse.go`.
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-ativos-elenco/pipeline.dag.json` → `✓ legoloop-video-ativos-elenco v1.0.0 — 2 nós válidos, sem ciclos`; `bin/legoloop.exe video-ativos executar --projeto <pasta vazia>` (falha esperada, prova do formato de saída); `grep`, `ls`, `git status --short` (vazio para este processo).
Não verificado por execução: geração real de fichas no Flow e recorte com `rembg` (exige Chrome 9222, conta Google e créditos).

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_gerar_elenco` (`script`) roda `legoloop video-ativos executar --projeto .` e espera `sprites/elenco.json`.
`n02_stop_gate_elenco` (`stop_gate`) espera `sprites/elenco_aprovado.json`.
Entrada declarada: `script.json`, produzido por `legoloop-video-roteiro-redacao` (`pipeline.dag.json:3-9`).
Quem chama: o nó `sub01_elenco` do pai `legoloop-video-ativos` e o operador via `legoloop exec legoloop-video-ativos-elenco`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O artefato declarado nunca é produzido pelo comando
O gap encontrado: o nó espera `sprites/elenco.json`; o motor grava `flow/elenco.json` (e `sprites/*.json` por personagem).
Onde está: `pipeline.dag.json:24-27`; `internal/video/ativos/elenco.go:216`.
Evidência real: `grep -rn 'sprites/elenco' --include=*.go --include=*.json --include=*.md .` fora de `docs/analises` devolve zero linhas. `elenco.go:194-216` grava `flow/elenco.json`. O caminho vetorial grava `elenco.json` na raiz (`elenco.go:68`).
Como interfere no resultado final: o gate nunca testa o arquivo real. Como o artefato não existe, `runScript` grava o stdout da CLI nele (`backends.go:261-263`).
Como eliminar, passo a passo:
1. Trocar `output.artifact` e `gate` do `n01` para `flow/elenco.json` (`pipeline.dag.json:24-27`).
2. Trocar o `artifact` do `n02` para `flow/elenco_aprovado.json` e atualizar o pai (`sub_artifact`).
3. Verificar: `legoloop validate` e `grep -rn 'flow/elenco' processos/`.

### G02 • CRÍTICO • O gate passa com texto que não é JSON (stdout gravado como artefato)
O gap encontrado: o nó chama `executar` sem `--json`; a CLI imprime `%v` de um mapa Go e o motor grava isso como `sprites/elenco.json`.
Onde está: `pipeline.dag.json:14-20`; `internal/cli/diorama_roteiro.go` (`responderDiorama`); `internal/orchestrix/backends.go:261-263`.
Evidência real: `bin/legoloop.exe video-ativos executar --projeto <vazia>` imprimiu `map[erro:diorama-ativos: pre-voo bloqueado: projeto.json: open ...\projeto.json: The system cannot find the file specified. ok:false]`. Em caso de sucesso o texto é `map[ok:true resultado:0xc...]`, pois `resultado` é ponteiro (`diorama_ativos.go:84`). `runScript` só grava stdout quando o artefato falta (`backends.go:261`).
Como interfere no resultado final: o filho aprova com um "JSON" inválido; qualquer leitor posterior (`json.Unmarshal`) falha.
Como eliminar, passo a passo:
1. Acrescentar `--json` ao `command` do nó (`pipeline.dag.json:14-20`).
2. Fazer `runScript` só gravar stdout quando o nó declara `output.from_stdout: true`.
3. Verificar: `legoloop video-ativos executar --projeto <fixture> --json | jq .ok`.

### G03 • CRÍTICO • O Stop-Gate de aprovação não tem quem escreva a aprovação
O gap encontrado: `n02_stop_gate_elenco` só testa `file_exists('sprites/elenco_aprovado.json')`.
Onde está: `pipeline.dag.json:35-51`; `orchestrix.go:116-118`; `internal/dag/parse.go:200`.
Evidência real: o `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `grep -rn 'elenco_aprovado' --include=*.go --include=*.json --include=*.md .` fora dos DAGs devolve zero linhas. O processo não grava o arquivo, e dentro do pai a pasta é temporária (`subloop.go:22-26`).
Como interfere no resultado final: o processo nunca conclui; ou, se o humano criar o arquivo à mão, não há prova de quem aprovou nem de qual versão do elenco.
Como eliminar, passo a passo:
1. Criar `legoloop video-ativos aprovar --gate etapa3_elenco --projeto .` que grava o arquivo com `aprovado_por`, `data` e hash de `flow/elenco.json` (`internal/cli/diorama_ativos.go`).
2. Trocar o gate do nó para `file_exists(...) && has_pattern(..., "aprovado_por")`.
3. Verificar: teste de CLI que aprova e depois roda `validate`/gate.

### G04 • ALTO • Com `politica_gates: humano` o comando para na Etapa 3 e sai com código 0
O gap encontrado: `executar` para em `AguardandoGate` e devolve `ok: true`.
Onde está: `processo.go:70-73`; `diorama_ativos.go:77-84`.
Evidência real: `exigeParadaGate` é verdadeiro quando `Modo == "humano"` e `--aprovar` não traz `etapa3_elenco` (`processo.go:103-108`, `schemas.go:218-226`). O DAG nunca passa `--aprovar` (`pipeline.dag.json:14-20`).
Como interfere no resultado final: não há como distinguir "elenco pronto" de "elenco aguardando aprovação".
Como eliminar, passo a passo:
1. Devolver código 3 quando `AguardandoGate != ""` (`diorama_ativos.go:77`).
2. Tratar 3 como pausa no nó.
3. Verificar: teste com projeto `humano`.

### G05 • ALTO • O nó roda o pipeline inteiro (Etapas 3, 4 e 5), não só o elenco
O gap encontrado: o comando `executar` faz fichas, elenco, cenários e storyboard.
Onde está: `processo.go:48-100`.
Evidência real: em `politica_gates: mecanico` nenhum gate para (`schemas.go:218-226`), então `executarEtapas4E5` roda dentro do filho `elenco` (`processo.go:74`).
Como interfere no resultado final: crédito do Flow é gasto em etapas que pertencem a outro filho; o nome "elenco" mente sobre o que roda.
Como eliminar, passo a passo:
1. Criar o subcomando `video-ativos etapa3` e usá-lo neste nó.
2. Verificar: contar chamadas ao Flow em teste fake.

### G06 • ALTO • Entradas incompletas e `requisitos` incoerentes
O gap encontrado: `entradas` lista só `script.json`, mas o comando lê 4 arquivos. O requisito `rembg` está `obrigatorio: false`, e o Chrome do Flow não está declarado.
Onde está: `pipeline.dag.json:3-9, 53-67`; `internal/video/ativos/prevoo.go:83-96`; `diorama_ativos.go:66-71`.
Evidência real: `CarregarContratosEntrada` lê `projeto.json`, `marca.json`, `script.json`, `plano.md`. Em estilo `flow` ou `hibrido`, o CLI usa `NovoRecortadorRembgDespill()` e `NovoClienteFlowCDP(...)`. `parseSubDAG` descarta `entradas` e `requisitos` dentro do pai (`subloop.go:70-83`).
Como interfere no resultado final: o pré-voo de `legoloop exec` não avisa da falta de `projeto.json`, `marca.json` e `plano.md`, nem de `rembg` e Chrome, e o erro surge no meio.
Como eliminar, passo a passo:
1. Acrescentar as 3 entradas em `entradas` (produzidas por `legoloop-video-roteiro-entrevista`/`-redacao`).
2. Declarar o Chrome 9222 como requisito `obrigatorio` quando `estilo_visual` for `flow`.
3. Marcar `rembg` como obrigatório nos estilos `flow`/`hibrido`.
4. Verificar: `legoloop exec legoloop-video-ativos-elenco` numa pasta de teste sem `projeto.json`; o pré-voo deve apontar a falta antes do nó (`legoloop exec --help` não tem `--dry-run`).

### G07 • ALTO • O nó `script` repete a geração em caso de falha
O gap encontrado: o motor repete qualquer nó com falha; não há limite por nó neste DAG.
Onde está: `internal/runner/retry.go:11,19`; `pipeline.dag.json` (sem `limits`).
Evidência real: `MaxNodeRetries = 2` (`retry.go:11`); `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) devolve zero linhas, então nem `limits.max_attempts` seria lido.
Como interfere no resultado final: uma falha tardia (por exemplo no recorte) repete a geração de fichas e gasta crédito de novo.
Como eliminar, passo a passo:
1. Ler `limits.max_attempts` em `retry.go` e declarar `1` neste nó.
2. Verificar: teste com executor fake que falha e conta chamadas.

### G08 • MÉDIO • SKILL é um esqueleto e aponta para um comando que não separa a etapa
O gap encontrado: a SKILL só repete a descrição e manda rodar `legoloop exec legoloop-video-ativos-elenco`. Não há contratos de I/O, guardrails nem checklist (a SKILL do pai tem).
Onde está: `skills/legoloop-video-ativos-elenco/SKILL.md:1-15`.
Evidência real: o arquivo tem 15 linhas; não cita `flow/elenco.json`, `alfa_valido`, `despill_verde` nem o limite de `64px` (que está em `skills/legoloop-video-ativos/SKILL.md:45`).
Como interfere no resultado final: um agente que lê só esta SKILL não conhece as invariantes de sprite; a Etapa 3 vira caixa-preta.
Como eliminar, passo a passo:
1. Reescrever a SKILL com consumes/produces reais, as 5 invariantes de sprite e o checklist.
2. Verificar: `grep -c 'NUNCA' skills/legoloop-video-ativos-elenco/SKILL.md` ≥ 1.

### G09 • MÉDIO • Anticorpo do domínio está no pai, não aqui
O gap encontrado: o anticorpo `resolverEntradaSprite` (sprite_despill falhava buscando `poses_6x`) pertence a este domínio, mas está só em `processos/legoloop-video-ativos/anticorpos.json:33-40`. Aqui o banco está vazio.
Onde está: `anticorpos.json:1`; `ANTICORPOS.md:4-6` (`total_anticorpos: 0`).
Evidência real: `cat anticorpos.json` → `"dominio":[]`. O nó é `script`, e anticorpos só são injetados em nós `skill` (`orchestrix.go:156`).
Como interfere no resultado final: o aprendizado sobre o recorte de sprite não aparece onde o recorte é executado.
Como eliminar, passo a passo:
1. Copiar o anticorpo do sprite para `anticorpos.json` e `ANTICORPOS.md` deste processo.
2. Garantir teste em `internal/video/ativos` para `resolverEntradaSprite`.
3. Verificar: `grep -c assinatura processos/legoloop-video-ativos-elenco/anticorpos.json` = 1.

### G10 • MÉDIO • Rastreabilidade ausente (sem `spec_ref`, sem `upstream_signatures`)
O gap encontrado: o DAG do filho não traz `spec_ref` nos nós nem `upstream_signatures`, `execution_strategy` e `schema_version`. O pai traz tudo isso.
Onde está: `pipeline.dag.json:1-72`.
Evidência real: leitura do arquivo: não há as chaves; o pai usa `AC-E02.1` (`legoloop-video-ativos/pipeline.dag.json:69`) e a SPEC existe em `docs/specs/2026-11-24_SPEC_LEGOLOOP_DIORAMA_ATIVOS.md:201`.
Como interfere no resultado final: a etapa não liga a nenhum critério de aceitação quando rodada isolada.
Como eliminar, passo a passo:
1. Acrescentar `spec_ref: AC-E02.1` (geração) e `AC-E02.2` (gate) nos nós.
2. Acrescentar `upstream_signatures` apontando para a SPEC/INTENT/PLAN/ROUTE de 2026-11-24.
3. Verificar: `legoloop validate` e `grep spec_ref`.

### G11 • BAIXO • Comandos, triagem e dados vazios
O gap encontrado: a triagem usa `/legoloop-video-ativos-elenco-n01_gerar_elenco` e `-n02_stop_gate_elenco`; a pasta `comandos/` só tem `legoloop-legoloop-video-ativos-elenco.md` (prefixo duplicado). `memoria_execucao.json` tem `sessoes: {}`.
Onde está: `triagem.json:18, 27`; `skills/legoloop-video-ativos-elenco/comandos/`.
Evidência real: `ls` da pasta de comandos mostra 1 arquivo; não há `graduacao.json` (`ls processos/legoloop-video-ativos-elenco/` lista 5 arquivos, nenhum é `graduacao.json`).
Como interfere no resultado final: slash de etapa leva a comando inexistente; o processo não tem registro de graduação.
Como eliminar, passo a passo:
1. Renomear o comando para `legoloop-video-ativos-elenco.md` e criar os 2 comandos de etapa (ou remover da triagem).
2. Rodar a graduação do processo.
3. Verificar: cada `slash_command` tem arquivo.

### G12 • BAIXO • Roteamento `sonnet` em nó `script` e `stop_gate`
O gap encontrado: os dois nós declaram `routing: manual/sonnet`.
Onde está: `pipeline.dag.json:29-32, 46-49`.
Evidência real: `Execute` não chama `o.routes` para `script` nem `stop_gate` (`orchestrix.go:104-118`; `runScript` em `backends.go:243-265`).
Como interfere no resultado final: ruído; sugere custo de modelo que não existe.
Como eliminar, passo a passo:
1. Trocar por `model: none` ou remover.
2. Verificar: `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Subcomando `video-ativos etapa3` com saída JSON e código de saída por estado
Qual é a melhoria/sugestão: um comando só para o elenco, com `--json` e códigos 0 (pronto), 3 (aguarda aprovação), 1 (erro).
Onde deve ser implementada: `internal/cli/diorama_ativos.go` e `internal/video/ativos/processo.go`.
Como vai interferir no resultado final: elimina G02, G04 e G05.
Plano passo a passo: 1. Extrair `Etapa3` de `Executar`. 2. Criar o subcomando. 3. Teste de CLI para os 3 códigos. 4. Atualizar o nó.

### M02 • Gate com validação real do elenco
Qual é a melhoria/sugestão: o gate chama `ValidarElenco` (schema, `alfa_valido`, `despill_verde`, ≥ 64 px, sem sobreposição).
Onde deve ser implementada: novo subcomando `video-ativos validar-elenco` + nó `script` no DAG.
Como vai interferir no resultado final: o stop-gate só recebe elenco válido.
Plano passo a passo: 1. Expor a validação de `elenco.go`. 2. Criar o comando. 3. Inserir o nó antes do stop-gate.

### M03 • Pré-visualização do elenco no Stop-Gate
Qual é a melhoria/sugestão: o stop-gate mostra uma folha de contato com todos os sprites.
Onde deve ser implementada: painel A2UI do `sessao_publicar`.
Como vai interferir no resultado final: o humano decide com imagem, não com nome de arquivo.
Plano passo a passo: 1. Gerar `elenco_preview.png`. 2. Publicar na sessão A2UI. 3. Gravar a decisão em `*_aprovado.json`.

## 4. Hipóteses a verificar

H1 • O `legoloop exec legoloop-video-ativos-elenco` direto, com pasta de projeto real, pode gravar `sprites/elenco.json` com o texto `map[...]`. Provar: rodar com `--allow-scripts` num projeto de teste e abrir o arquivo.
H2 • O motor pode herdar `DefaultTimeout` do `exec` (nós do filho não têm `timeout_sec`). Provar: ler `internal/cli/exec.go` e rodar com um valor baixo.
H3 • O `rembg` pode estar ausente neste host. Provar: `rembg --help` (não executado por ser dependência opcional).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Artefato declarado nunca é produzido | pipeline.dag.json:24 |
| G02 | CRÍTICO | Gate passa com `map[...]` não JSON | backends.go:261 |
| G03 | CRÍTICO | Stop-Gate sem escritor da aprovação | orchestrix.go:116 |
| G04 | ALTO | Pausa humana sai com código 0 | diorama_ativos.go:77 |
| G05 | ALTO | Nó roda Etapas 3, 4 e 5 | processo.go:48 |
| G06 | ALTO | Entradas e requisitos incoerentes | pipeline.dag.json:3,53 |
| G07 | ALTO | Retry repete geração paga | retry.go:11 |
| G08 | MÉDIO | SKILL é esqueleto | SKILL.md:1-15 |
| G09 | MÉDIO | Anticorpo do sprite só no pai | anticorpos.json:1 |
| G10 | MÉDIO | Sem spec_ref/upstream | pipeline.dag.json:1-72 |
| G11 | BAIXO | Comandos, triagem e dados vazios | triagem.json:18 |
| G12 | BAIXO | Roteamento sem modelo | pipeline.dag.json:29 |

Contagem: CRÍTICO 3 • ALTO 4 • MÉDIO 3 • BAIXO 2 • Melhorias 3.
