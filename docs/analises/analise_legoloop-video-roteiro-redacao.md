# Análise • processo `legoloop-video-roteiro-redacao`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-roteiro-redacao/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-roteiro-redacao/SKILL.md` e `comandos/legoloop-legoloop-video-roteiro-redacao.md`.
Não existe `processos/legoloop-video-roteiro-redacao.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-roteiro` e seus irmãos, `internal/orchestrix/orchestrix.go` (`runSkill`, `buildSkillResult`, `routes`), `prompt.go`, `subloop.go`, `internal/runner/retry.go`, `internal/cli/diorama_roteiro.go`, `internal/video/roteiro/processo.go`, `schemas.go`, `acervo.go` (o corpo de `ValidarRoteiro` em `validador.go` não foi lido; só a chamada e o uso do resultado).
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-roteiro-redacao/pipeline.dag.json` → `✓ legoloop-video-roteiro-redacao v1.0.0 — 2 nós válidos, sem ciclos`; `wc -c` e `cmp` entre `~/.aidd/canonical/skills/legoloop-video-roteiro-redacao/SKILL.md` e `skills/legoloop-video-roteiro-redacao/SKILL.md` (399 bytes, IGUAL); `bin/legoloop.exe exec --help`; `grep`, `ls`, `git status --short` (vazio).
Não verificado por execução: a chamada real ao modelo e a validação epistêmica sobre um roteiro real (exige 9Router/chave e inventário com o modelo `sonnet`).

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_redacao_roteiro` (`skill`, `ref: skills/legoloop-video-roteiro-redacao`) deve gerar `script.json`.
`n02_stop_gate_roteiro` (`stop_gate`) espera `plano.md`.
Entrada declarada: `pauta.json`, produzido por `legoloop-video-roteiro-descoberta` (`pipeline.dag.json:3-9`).
Quem chama: o nó `sub03_redacao` do pai e o operador via `legoloop exec legoloop-video-roteiro-redacao`. O produto alimenta `legoloop-video-ativos-elenco` (`entradas` com `script.json`).

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Nenhum nó produz `plano.md`, que o gate final exige
O gap encontrado: `n01_redacao_roteiro` só declara o artefato `script.json`; o `stop_gate` exige `plano.md`. A descrição do processo diz "redige script.json e plano.md".
Onde está: `pipeline.dag.json:4, 21-27, 35-51`.
Evidência real: `buildSkillResult` grava um único arquivo, `n.Output.Artifact` (`internal/orchestrix/orchestrix.go:104-111`); `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `plano.md` só é gravado por `gravarSaidas` dentro de `persistirAprovado` (`internal/video/roteiro/processo.go:138, 171`), que depende de `GerarRoteiro` (G03). `legoloop-video-roteiro/pipeline.dag.json:136-138` não lista `plano.md` em `context_out`. O Ciclo 2 lê `plano.md` (`internal/video/ativos/prevoo.go:112-113`).
Como interfere no resultado final: o filho nunca conclui; mesmo que o humano crie o arquivo, não há prova de que ele descreve o roteiro aprovado.
Como eliminar, passo a passo:
1. Fazer o `n01` produzir `script.json` e `plano.md` (2 nós `skill` ou 1 nó que grave os dois).
2. Criar `video-roteiro aprovar --gate etapa2_roteiro` que grava `roteiro_aprovado.json` com `aprovado_por`, data ISO e hash de `script.json` e `plano.md`.
3. Trocar o gate do `n02` para `file_exists('roteiro_aprovado.json') && file_exists('plano.md')`.
4. Atualizar o pai (`sub_artifact`, `context_out`).
5. Verificar: `legoloop validate` e teste de CLI.

### G02 • CRÍTICO • A redação é uma chamada única de modelo sem pauta, sem schema e com SKILL vazia
O gap encontrado: o nó monta o prompt "executor de tarefa única, sem histórico" com a SKILL do filho, que só manda rodar `legoloop exec legoloop-video-roteiro-redacao`. O nó não tem `context_in` nem `inputs`.
Onde está: `pipeline.dag.json:13-34`; `skills/legoloop-video-roteiro-redacao/SKILL.md:1-15`; `internal/orchestrix/prompt.go:24-40, 58-74`.
Evidência real: `buildPrompt` escreve "Você é um executor de tarefa única, sem histórico. Responda SOMENTE com o conteúdo final do artefato `script.json`" (`prompt.go:31`). `appendContextIn` ignora em silêncio arquivo ilegível (`prompt.go:67-70`). O cofre de skills do `exec` é `~/.aidd/canonical`; a SKILL de lá tem 399 bytes, igual à do repositório (`cmp` → IGUAL). O schema que `ValidarRoteiro` espera (`lines[].text`, `natureza`, `sources[]`) só aparece em `skills/legoloop-video-roteiro/SKILL.md:30-34, 53`.
Como interfere no resultado final: o modelo escreve um "roteiro" sem a pauta aprovada, sem fontes e sem o formato certo. O lastro epistêmico (1 fonte A ou 2 fontes B) não tem como existir.
Como eliminar, passo a passo:
1. Reescrever a SKILL com o schema de `script.json`, as 4 naturezas epistêmicas e as regras de fonte (copiar de `skills/legoloop-video-roteiro/SKILL.md:30-34, 53, 64-72`).
2. Declarar `context_in` e `inputs` no nó: `pauta.json`, `projeto.json`, `marca.json`.
3. Verificar: `legoloop validate`; teste que monta o prompt e confere que a pauta aparece nele.

### G03 • CRÍTICO • O gate epistêmico e o laço de até 2 correções não rodam
O gap encontrado: o `script.json` passa por `file_exists`. `validar-roteiro` não está no DAG. O laço de correção (`gerarEValidar`) só existe no caminho `video-roteiro executar`, que não tem gerador.
Onde está: `pipeline.dag.json:24-27`; `internal/cli/diorama_roteiro.go:135-154, 167`; `internal/video/roteiro/processo.go:107-126`.
Evidência real: `grep -rn 'validar-roteiro' processos/*/pipeline.dag.json` devolve zero linhas. `cmdDioramaExecutar` cria `&roteiro.Processo{}` sem `GerarRoteiro` (`diorama_roteiro.go:167`) e `gerarEValidar` devolve `gerador de roteiro nao configurado` (`processo.go:108-110`); `grep -rn 'GerarRoteiro' internal cmd --include=*.go` (sem testes) não acha atribuição.
Como interfere no resultado final: um roteiro sem fonte, com nível C como prova ou sem `natureza` aprova no gate. Isso viola as invariáveis da SKILL do pai (`skills/legoloop-video-roteiro/SKILL.md:66-72`).
Como eliminar, passo a passo:
1. Acrescentar o nó `n01b_validar_roteiro` (`script`: `legoloop video-roteiro validar-roteiro --projeto . --json`) entre `n01` e o stop-gate; falha com código 1 quando `Aprovado` é falso (`diorama_roteiro.go:148-153`).
2. Fazer um laço no DAG ou no `n01` que reenvie as violações ao modelo, no máximo 2 vezes (`maxCorrecoesRoteiro`, `processo.go:15`).
3. Verificar: teste com `script.json` de nivel C devolve exit 1.

### G04 • ALTO • O tema aprovado nunca é registrado no acervo
O gap encontrado: a SKILL do pai manda gravar `acervo/temas.json` só após a aprovação final. Nenhum nó faz isso.
Onde está: `pipeline.dag.json:35-51`; `internal/video/roteiro/processo.go:147`; `skills/legoloop-video-roteiro/SKILL.md:33, 69`.
Evidência real: `grep -rn 'SalvarAcervoTemas' internal cmd --include=*.go` (sem testes) acha 1 chamada, `processo.go:147`, dentro de `persistirAprovado`, que só roda depois de `GerarRoteiro` (G03). Nenhum subcomando da CLI grava o acervo.
Como interfere no resultado final: o filtro antirrepetição da próxima rodada não conhece o tema produzido; o mesmo tema pode ser escolhido de novo.
Como eliminar, passo a passo:
1. Criar `legoloop video-roteiro registrar-tema --projeto . --slug <slug> --json`, que chama `SalvarAcervoTemas` e `baixarTemaDaFilaPerene`.
2. Acrescentar um nó `script` depois do stop-gate que só roda com `roteiro_aprovado.json` presente.
3. Verificar: teste de CLI que confere `acervo/temas.json` com o tema novo.

### G05 • ALTO • Entradas incompletas, nome divergente no pai e sem `inputs`
O gap encontrado: `entradas` lista só `pauta.json`. O comando de validação lê `projeto.json` (e o catálogo). O pai chama a pauta de `pautas.json` e não declara `inputs`.
Onde está: `pipeline.dag.json:3-9`; `legoloop-video-roteiro/pipeline.dag.json:132-135`; `internal/cli/diorama_roteiro.go:135-154, 225-232`; `subloop.go:70-83, 127-159, 188-190`.
Evidência real: `cmdDioramaValidarRoteiro` carrega `projeto.json` e `script.json` (`diorama_roteiro.go:135-147`); `collectSubloopInputs` copia só `inputs`/`Consumes` (`subloop.go:141-157`); o catálogo não tem este `ref` (`grep -n 'video-roteiro' internal/graph/*.go` = zero linhas); `copySubloopInput` ignora arquivo ausente (`subloop.go:188-190`); `parseSubDAG` descarta `entradas` (`subloop.go:70-83`).
Como interfere no resultado final: dentro do pai o nó roda em pasta vazia; a pauta aprovada não chega ao modelo.
Como eliminar, passo a passo:
1. Corrigir o nome para `pauta.json` no pai (ver `analise_legoloop-video-roteiro.md`, G02).
2. Declarar `inputs` (`pauta.json`, `projeto.json`, `marca.json`) no nó `sub03_redacao`.
3. Fazer `copySubloopInput` falhar para entrada declarada e ausente.
4. Verificar: teste com executor fake.

### G06 • MÉDIO • Retry repete chamada paga ao modelo e `max_attempts` não existe
O gap encontrado: o motor repete um nó com falha até 2 vezes; o DAG não declara limite nem prazo.
Onde está: `internal/runner/retry.go:11,19`; `pipeline.dag.json` (sem `limits`).
Evidência real: `MaxNodeRetries = 2` (`retry.go:11`); `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) = zero linhas. O pai declara `max_attempts: 3` (`legoloop-video-roteiro/pipeline.dag.json:51`), valor que o motor não lê.
Como interfere no resultado final: custo de tokens dobrado em falha; o número declarado engana.
Como eliminar, passo a passo:
1. Ler `limits.max_attempts` em `retry.go`.
2. Declarar o limite e o `timeout_sec` no nó `skill`.
3. Verificar: teste com executor fake que falha.

### G07 • MÉDIO • Roteamento `manual/sonnet` sem `harness` nem `via`
O gap encontrado: o nó declara `routing: {mode: manual, model: sonnet}`; `routes` exige `sonnet` no inventário.
Onde está: `pipeline.dag.json:29-32`; `internal/orchestrix/orchestrix.go:363-376`.
Evidência real: `routes` devolve `nenhum modelo de [sonnet] está no inventário` se `Inventory.Source("sonnet")` falha (`orchestrix.go:369-375`). O pai declara `harness: claude`, `via: 9router`; o filho não.
Como interfere no resultado final: o nó pode falhar antes de chamar o modelo, conforme o inventário do host.
Como eliminar, passo a passo:
1. Declarar `harness`/`via`/`fallback` como no pai, ou usar `combo` do inventário.
2. Verificar: `legoloop exec` com inventário real e leitura do `Report`.

### G08 • MÉDIO • Gates `file_exists` aprovam texto bruto do modelo
O gap encontrado: `script.json` é o texto do modelo gravado sem tratamento; o gate só testa a existência.
Onde está: `pipeline.dag.json:24-27`; `orchestrix.go:104-111`.
Evidência real: `buildSkillResult` faz `writeArtifact(root, n.Output.Artifact, []byte(text))` (`orchestrix.go:110`). Não há `output.schema` no DAG (`runner.go:608-628` suporta).
Como interfere no resultado final: cerca Markdown ou comentários passam; `script.json` inválido só é descoberto no Ciclo 2 (`lerJSONSeguro`, `prevoo.go:91`).
Como eliminar, passo a passo:
1. Criar `schemas/script.v1.json` e apontar `output.schema` no `n01`.
2. Verificar: teste com texto livre devolve `gate_failed`.

### G09 • MÉDIO • SKILL vazia, anticorpos vazios e sem rastreabilidade
O gap encontrado: SKILL de 15 linhas; `anticorpos.json` com `"dominio":[]`; o DAG não traz `spec_ref`, `upstream_signatures`, `execution_strategy` nem `schema_version`.
Onde está: `skills/legoloop-video-roteiro-redacao/SKILL.md`; `anticorpos.json:1`; `ANTICORPOS.md:4-6`; `pipeline.dag.json:1-72`.
Evidência real: leitura dos arquivos; `memoria_execucao.json` tem `sessoes: {}`. O pai usa `AC-E02.1` (`legoloop-video-roteiro/pipeline.dag.json:172`), que existe na SPEC (`grep -c` = 2). O nó `skill` recebe anticorpos pelo `ref` (`orchestrix.go:254-259`, `:156`) e aqui não há nenhum.
Como interfere no resultado final: o aprendizado do pai sobre A2UI (`processos/legoloop-video-roteiro/anticorpos.json:6-23`) não chega ao nó que escreve o roteiro.
Como eliminar, passo a passo:
1. Registrar G01, G03 e G04 como anticorpos deste processo.
2. Acrescentar `spec_ref` e `upstream_signatures`.
3. Verificar: `grep -c assinatura anticorpos.json`.

### G10 • BAIXO • Comandos, triagem, graduação e roteamento
O gap encontrado: a triagem usa `/legoloop-video-roteiro-redacao-n01_redacao_roteiro` e `-n02_stop_gate_roteiro`; `comandos/` só tem `legoloop-legoloop-video-roteiro-redacao.md` (prefixo duplicado); não há `graduacao.json`; o `stop_gate` declara `routing: manual/sonnet`.
Onde está: `triagem.json:18, 27`; `pipeline.dag.json:46-49`.
Evidência real: `ls` mostra 1 arquivo de comando e 5 arquivos no processo; `Execute` não roteia modelo para `stop_gate` (`orchestrix.go:116-118`).
Como interfere no resultado final: slash de etapa leva a comando inexistente; ruído de custo.
Como eliminar, passo a passo:
1. Renomear o comando e criar os de etapa (ou limpar a triagem).
2. Remover o `routing` do `stop_gate`.
3. Rodar a graduação.
4. Verificar: cada `slash_command` tem arquivo.

## 3. Melhorias e sugestões

### M01 • Laço de correção epistêmica no DAG
Qual é a melhoria/sugestão: o nó de redação recebe o relatório de violações e reescreve, até 2 vezes, como `gerarEValidar` já faz em Go.
Onde deve ser implementada: DAG do filho (nós `skill` + `script`) ou injetar `GerarRoteiro` real em `internal/cli/diorama_roteiro.go:167`.
Como vai interferir no resultado final: o roteiro só chega ao humano com lastro válido.
Plano passo a passo: 1. Gravar `out/violacoes.json` do `validar-roteiro`. 2. Passar o arquivo como `context_in` do nó de redação. 3. Limitar a 2 tentativas. 4. Teste com modelo falso.

### M02 • Comparativo roteiro × fontes no Stop-Gate
Qual é a melhoria/sugestão: o painel mostra cada linha, sua natureza e suas fontes com nível (A/B/C).
Onde deve ser implementada: painel `Video Roteiro` do Studio (`sessao_publicar`).
Como vai interferir no resultado final: o humano aprova com a evidência à vista.
Plano passo a passo: 1. Gerar `roteiro_revisao.json`. 2. Publicar. 3. Gravar `aprovado_por`.

### M03 • Teste do filho com modelo falso
Qual é a melhoria/sugestão: executar o filho com `executeSkillRoutes` falso e conferir `script.json`, `plano.md` e o acervo.
Onde deve ser implementada: `internal/artefato/video_roteiro_redacao_test.go`.
Como vai interferir no resultado final: prova G01, G03 e G04 sem custo.
Plano passo a passo: 1. Fixture com `pauta.json`. 2. Executor fake. 3. Afirmar os 3 artefatos.

## 4. Hipóteses a verificar

H1 • O inventário local pode não ter o modelo `sonnet` (G07). Provar: `legoloop exec legoloop-video-roteiro-redacao` e ler o erro de rota.
H2 • O modelo pode devolver JSON em cerca Markdown, o que reprova `ValidarRoteiro`. Provar: execução real e `jq . script.json`.
H3 • `ValidarRoteiro` pode exigir `natureza` por linha em todo roteiro legado. Provar: `go test -count=1 ./internal/video/roteiro/... -run Validar`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Nenhum nó produz `plano.md` | pipeline.dag.json:21,35 |
| G02 | CRÍTICO | Chamada única sem pauta, schema, SKILL vazia | prompt.go:31; SKILL.md:1-15 |
| G03 | CRÍTICO | Gate epistêmico e correções não rodam | diorama_roteiro.go:167; processo.go:108 |
| G04 | ALTO | Tema aprovado não entra no acervo | processo.go:147 |
| G05 | ALTO | Entradas incompletas, nome divergente | pipeline.dag.json:3; subloop.go:70 |
| G06 | MÉDIO | Retry repete chamada paga | retry.go:11 |
| G07 | MÉDIO | Roteamento sem harness/via | orchestrix.go:369 |
| G08 | MÉDIO | Gate aprova texto bruto | orchestrix.go:110 |
| G09 | MÉDIO | SKILL, anticorpos, rastreio vazios | anticorpos.json:1 |
| G10 | BAIXO | Comandos, triagem, graduação, roteamento | triagem.json:18 |

Contagem: CRÍTICO 3 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
