# Análise • processo `legoloop-video-ativos-cenarios`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-ativos-cenarios/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-ativos-cenarios/SKILL.md` e `comandos/legoloop-legoloop-video-ativos-cenarios.md`.
Não existe `processos/legoloop-video-ativos-cenarios.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-ativos`, o irmão `legoloop-video-ativos-elenco`, `internal/orchestrix/orchestrix.go`, `backends.go` (`runScript`), `subloop.go`, `internal/runner/retry.go`, `internal/cli/diorama_ativos.go`, `diorama_roteiro.go` (`responderDiorama`), `internal/video/ativos/processo.go`, `cenarios.go`, `prevoo.go`, `internal/video/roteiro/schemas.go` (`ExigeAprovacaoHumana`).
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-ativos-cenarios/pipeline.dag.json` → `✓ legoloop-video-ativos-cenarios v1.0.0 — 2 nós válidos, sem ciclos`; `bin/legoloop.exe video-ativos executar --projeto <pasta vazia>` (prova do formato `map[...]`); `grep`, `ls`, `git status --short` (vazio).
Não verificado por execução: geração real de cenários nos modos `codigo`, `flow` e `hibrido` (exige Chrome 9222 e créditos do Flow).

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_gerar_cenarios` (`script`) roda `legoloop video-ativos executar --projeto .` e espera `cenarios/cenarios.json`.
`n02_stop_gate_cenarios` (`stop_gate`) espera `cenarios/cenarios_aprovados.json`.
Entrada declarada: `sprites/elenco.json`, produzido por `legoloop-video-ativos-elenco` (`pipeline.dag.json:3-9`).
Quem chama: o nó `sub02_cenarios` do pai e o operador via `legoloop exec legoloop-video-ativos-cenarios`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • O artefato declarado nunca é produzido pelo comando
O gap encontrado: o nó espera `cenarios/cenarios.json`; o motor grava `flow/cenarios.json`.
Onde está: `pipeline.dag.json:24-27`; `internal/video/ativos/cenarios.go:64` e `:209`; `internal/cli/diorama_ativos.go:98`.
Evidência real: `cenarios.go:64` grava `filepath.Join("flow", "cenarios.json")` e `validar-storyboard` lê o mesmo caminho (`diorama_ativos.go:98`). `grep -rn 'cenarios/cenarios' --include=*.go .` devolve zero linhas.
Como interfere no resultado final: o contrato entre este filho e o storyboard aponta para um arquivo que só existe porque o motor grava o stdout da CLI nele (G02).
Como eliminar, passo a passo:
1. Trocar `output.artifact` e `gate` do `n01` para `flow/cenarios.json`.
2. Trocar o `artifact` do `n02` para `flow/cenarios_aprovados.json` e ajustar o pai (`sub_artifact`).
3. Trocar `entradas[0].artefato` do storyboard para o mesmo caminho.
4. Verificar: `legoloop validate` e `grep -rn 'flow/cenarios' processos/`.

### G02 • CRÍTICO • O gate passa com texto que não é JSON (stdout gravado como artefato)
O gap encontrado: o nó chama `executar` sem `--json`; a CLI imprime `%v` de um mapa Go e o motor grava isso em `cenarios/cenarios.json`.
Onde está: `pipeline.dag.json:14-20`; `internal/cli/diorama_roteiro.go` (`responderDiorama`); `internal/orchestrix/backends.go:261-263`.
Evidência real: `bin/legoloop.exe video-ativos executar --projeto <vazia>` imprimiu `map[erro:diorama-ativos: pre-voo bloqueado: projeto.json: ... ok:false]`. `runScript` grava stdout quando o artefato falta (`backends.go:261`).
Como interfere no resultado final: o gate `file_exists('cenarios/cenarios.json')` aprova um arquivo inválido. Quem ler esse arquivo com `json.Unmarshal` falha.
Como eliminar, passo a passo:
1. Acrescentar `--json` ao `command` (`pipeline.dag.json:14-20`).
2. Gravar stdout como artefato só quando o nó declarar isso.
3. Verificar: `legoloop video-ativos executar --projeto <fixture> --json | jq .ok`.

### G03 • CRÍTICO • Com `politica_gates: humano` este nó nunca chega à Etapa 4
O gap encontrado: `executar` roda a Etapa 3 primeiro e para nela quando a política é `humano` e `--aprovar etapa3_elenco` não foi passado. O nó de cenários não passa `--aprovar`.
Onde está: `pipeline.dag.json:14-20`; `internal/video/ativos/processo.go:65-75`; `internal/video/roteiro/schemas.go:218-226`.
Evidência real: `exigeParadaGate` (`processo.go:103-108`) devolve verdadeiro com `Modo == "humano"`; `Executar` retorna `AguardandoGate = etapa3_elenco` antes de `executarEtapas4E5` (`processo.go:70-74`); a CLI devolve `ok: true` e código 0 (`diorama_ativos.go:84`).
Como interfere no resultado final: o nó "gerar cenários" repete a Etapa 3 e termina sem gerar cenário nenhum; o gate passa com o texto `map[ok:true ...]` (G02).
Como eliminar, passo a passo:
1. Criar `video-ativos etapa4` que exige `elenco_aprovado.json` e gera só cenários (`internal/cli/diorama_ativos.go`).
2. Trocar o `command` do nó para o subcomando.
3. Verificar: teste de CLI com projeto `humano` que confirma `flow/cenarios.json` criado.

### G04 • CRÍTICO • O Stop-Gate de aprovação não tem quem escreva a aprovação
O gap encontrado: `n02_stop_gate_cenarios` só testa `file_exists('cenarios/cenarios_aprovados.json')`.
Onde está: `pipeline.dag.json:35-51`; `orchestrix.go:116-118`; `internal/dag/parse.go:200`.
Evidência real: `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `grep -rn 'cenarios_aprovados' --include=*.go --include=*.json --include=*.md .` fora dos DAGs devolve zero linhas.
Como interfere no resultado final: o processo nunca conclui; no pai, a pasta temporária impede até a criação manual (`subloop.go:22-26`).
Como eliminar, passo a passo:
1. Criar `legoloop video-ativos aprovar --gate etapa4_quadros_teste` que grava `aprovado_por`, data ISO e hash de `flow/cenarios.json`.
2. Trocar o gate para `file_exists(...) && has_pattern(..., "aprovado_por")`.
3. Verificar: teste de CLI.

### G05 • ALTO • Entrada declarada não chega e o produtor dela não a cria

O gap encontrado: `entradas` exige `sprites/elenco.json` (produzido por `-elenco`, que não o cria; ver a análise irmã `analise_legoloop-video-ativos-elenco.md`, G01). O comando lê `projeto.json`, `marca.json`, `script.json` e `plano.md`, não listados.
Onde está: `pipeline.dag.json:3-9`; `prevoo.go:83-96`; `subloop.go:70-83, 127-159`.
Evidência real: `parseSubDAG` descarta `entradas` e `requisitos` (`subloop.go:70-83`). `copySubloopInput` ignora arquivo ausente (`subloop.go:188-190`). `DerivePorts` devolve `Artifact:Any` para este `ref` (catálogo sem entrada: `grep -n 'video-ativos' internal/graph/*.go` = zero linhas).
Como interfere no resultado final: dentro do pai o nó roda em pasta vazia e o pré-voo bloqueia.
Como eliminar, passo a passo:
1. Listar as 4 entradas reais em `entradas` e em `inputs` do nó `sub02_cenarios` do pai.
2. Fazer `copySubloopInput` falhar quando falta uma entrada declarada.
3. Verificar: teste com executor fake.

### G06 • ALTO • Requisitos não declaram o Flow, que os modos `flow` e `hibrido` exigem
O gap encontrado: `requisitos` só tem o binário `legoloop`. Os modos `flow` e `hibrido` usam `NovoClienteFlowCDP`.
Onde está: `pipeline.dag.json:53-67`; `internal/cli/diorama_ativos.go:66-71`.
Evidência real: o CLI cria `ativos.NovoClienteFlowCDP(os.Getenv("LEGOLOOP_FLOW_CDP_URL"), projDir)` quando `EstiloVisual` é `flow` ou `hibrido`; a SKILL do pai exige trava `flow_projeto` válida (`skills/legoloop-video-ativos/SKILL.md:43`).
Como interfere no resultado final: o pré-voo do processo não avisa que falta o Chrome; o nó falha depois de iniciar.
Como eliminar, passo a passo:
1. Declarar o requisito `chrome_cdp_9222` com `deteccao` de porta e `instalacao` por sistema.
2. Verificar: `legoloop exec legoloop-video-ativos-cenarios` numa pasta de teste sem Chrome; o pré-voo deve apontar a falta (`legoloop exec --help` não tem `--dry-run`).

### G07 • ALTO • O retry repete geração paga de cenários
O gap encontrado: `MaxNodeRetries = 2` fixo; `limits.max_attempts` não é lido.
Onde está: `internal/runner/retry.go:11,19`.
Evidência real: `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) devolve zero linhas.
Como interfere no resultado final: falha tardia refaz a fila do Flow e gasta crédito duas vezes (a idempotência por hash não se aplica na pasta estéril do pai).
Como eliminar, passo a passo:
1. Ler `limits.max_attempts` em `retry.go` e declarar `1` no nó.
2. Verificar: teste com executor fake que falha.

### G08 • MÉDIO • SKILL é esqueleto, sem contratos nem invariantes
O gap encontrado: a SKILL tem 15 linhas e só manda rodar `legoloop exec`. Os modos `codigo`, `flow`, `hibrido`, a regra "SVG 100% autoral" e a trava `flow_projeto` só aparecem na SKILL do pai.
Onde está: `skills/legoloop-video-ativos-cenarios/SKILL.md:1-15`.
Evidência real: `cat -n` do arquivo; compare `skills/legoloop-video-ativos/SKILL.md:42-46`.
Como interfere no resultado final: um agente que lê só esta SKILL não conhece as regras negativas.
Como eliminar, passo a passo:
1. Reescrever a SKILL com consumes/produces reais, as invariantes de cenário e o checklist.
2. Verificar: `grep -c 'NUNCA'` ≥ 1.

### G09 • MÉDIO • Banco de anticorpos vazio
O gap encontrado: `anticorpos.json` tem `"dominio":[]`; `ANTICORPOS.md` diz `total_anticorpos: 0`.
Onde está: `anticorpos.json:1`; `ANTICORPOS.md:4-6`.
Evidência real: leitura dos 2 arquivos (consistentes entre si). `memoria_execucao.json` tem `sessoes: {}` e `atualizado_em: 2026-11-28`.
Como interfere no resultado final: nenhum aprendizado de cenário (fila do Flow com backoff, trava `flow_projeto`) é reaproveitado; e como o nó é `script`, nenhum anticorpo seria injetado (`orchestrix.go:156`).
Como eliminar, passo a passo:
1. Registrar os erros reais de `cenarios.go` (por exemplo, `grep -n 'ErrFlow' internal/video/ativos/cenarios.go`) como anticorpos.
2. Verificar: `grep -c assinatura anticorpos.json`.

### G10 • MÉDIO • Rastreabilidade ausente (sem `spec_ref`, sem `upstream_signatures`)
O gap encontrado: o DAG do filho não tem `spec_ref`, `upstream_signatures`, `execution_strategy` nem `schema_version`.
Onde está: `pipeline.dag.json:1-72`.
Evidência real: leitura do arquivo; o pai usa `AC-E02.1` (`legoloop-video-ativos/pipeline.dag.json:120`), e a SPEC tem `AC-E02.1` e `AC-E02.2` em `docs/specs/2026-11-24_SPEC_LEGOLOOP_DIORAMA_ATIVOS.md:201,206`.
Como interfere no resultado final: rodado isolado, o processo não liga a nenhum critério de aceitação.
Como eliminar, passo a passo:
1. Acrescentar `spec_ref` por nó e `upstream_signatures`.
2. Verificar: `legoloop validate` e `grep spec_ref`.

### G11 • BAIXO • Comandos, triagem, graduação
O gap encontrado: a triagem usa `/legoloop-video-ativos-cenarios-n01_gerar_cenarios` e `-n02_stop_gate_cenarios`; `comandos/` só tem `legoloop-legoloop-video-ativos-cenarios.md` (prefixo duplicado). Não há `graduacao.json`.
Onde está: `triagem.json:18, 27`; `skills/legoloop-video-ativos-cenarios/comandos/`.
Evidência real: `ls` mostra 1 arquivo de comando e 5 arquivos no processo, nenhum `graduacao.json`.
Como interfere no resultado final: slash de etapa leva a comando inexistente.
Como eliminar, passo a passo:
1. Renomear o comando e criar os de etapa (ou remover da triagem).
2. Rodar a graduação.
3. Verificar: cada `slash_command` tem arquivo.

### G12 • BAIXO • Roteamento `sonnet` em nó `script` e `stop_gate`
O gap encontrado: os dois nós declaram `routing: manual/sonnet`.
Onde está: `pipeline.dag.json:29-32, 46-49`.
Evidência real: `Execute` não roteia modelo para `script` nem `stop_gate` (`orchestrix.go:104-118`).
Como interfere no resultado final: ruído; sugere custo inexistente.
Como eliminar, passo a passo:
1. Trocar por `model: none`.
2. Verificar: `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Subcomando `video-ativos etapa4` com saída JSON e códigos por estado
Qual é a melhoria/sugestão: um comando só de cenários, com `--json` e códigos 0, 3 (aguarda aprovação) e 1.
Onde deve ser implementada: `internal/cli/diorama_ativos.go`, `internal/video/ativos/processo.go`.
Como vai interferir no resultado final: elimina G02 e G03.
Plano passo a passo: 1. Extrair `Etapa4` de `executarEtapas4E5`. 2. Exigir `elenco_aprovado`. 3. Teste de CLI. 4. Atualizar o nó.

### M02 • Validação determinística dos quadros-teste
Qual é a melhoria/sugestão: nó `script` que confere cada cenário (arquivo existe, dimensão, sem texto cortado) antes do stop-gate.
Onde deve ser implementada: novo `video-ativos validar-cenarios` + DAG.
Como vai interferir no resultado final: o humano só vê cenários válidos.
Plano passo a passo: 1. Extrair checagens de `cenarios.go`. 2. Criar o comando. 3. Inserir o nó.

### M03 • Folha de contato dos cenários no Stop-Gate
Qual é a melhoria/sugestão: mostrar todos os quadros-teste numa grade na sessão A2UI.
Onde deve ser implementada: `sessao_publicar` do painel Studio.
Como vai interferir no resultado final: aprovação por imagem.
Plano passo a passo: 1. Gerar `cenarios_preview.png`. 2. Publicar. 3. Gravar `aprovado_por`.

## 4. Hipóteses a verificar

H1 • Em `politica_gates: mecanico` este nó pode gerar cenário e storyboard juntos (G03 não ocorre, mas há custo extra). Provar: rodar `executar` em projeto `mecanico` com Flow falso.
H2 • O Flow pode demorar mais que o tempo do pai (600 s em `legoloop-video-ativos/pipeline.dag.json:122`). Provar: medir uma geração real.
H3 • A trava `flow_projeto` pode não existir no projeto novo. Provar: `video-ativos criar-projeto-flow --projeto <DIR> --json`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Artefato declarado nunca é produzido | pipeline.dag.json:24 |
| G02 | CRÍTICO | Gate passa com `map[...]` não JSON | backends.go:261 |
| G03 | CRÍTICO | `humano` nunca chega à Etapa 4 | processo.go:70 |
| G04 | CRÍTICO | Stop-Gate sem escritor da aprovação | orchestrix.go:116 |
| G05 | ALTO | Entradas não chegam | subloop.go:70,188 |
| G06 | ALTO | Requisito do Flow ausente | pipeline.dag.json:53 |
| G07 | ALTO | Retry repete geração paga | retry.go:11 |
| G08 | MÉDIO | SKILL é esqueleto | SKILL.md:1-15 |
| G09 | MÉDIO | Anticorpos vazios | anticorpos.json:1 |
| G10 | MÉDIO | Sem spec_ref/upstream | pipeline.dag.json:1-72 |
| G11 | BAIXO | Comandos, triagem, graduação | triagem.json:18 |
| G12 | BAIXO | Roteamento sem modelo | pipeline.dag.json:29 |

Contagem: CRÍTICO 4 • ALTO 3 • MÉDIO 3 • BAIXO 2 • Melhorias 3.
