# Análise • processo `legoloop-video-roteiro-entrevista`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido: `processos/legoloop-video-roteiro-entrevista/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`), `skills/legoloop-video-roteiro-entrevista/SKILL.md` e `comandos/legoloop-legoloop-video-roteiro-entrevista.md`.
Não existe `processos/legoloop-video-roteiro-entrevista.processo.json` (`ls` → "No such file").
Lido também: o pai `legoloop-video-roteiro`, `internal/orchestrix/orchestrix.go` (`Execute`, `runSkill`, `buildSkillResult`, `routes`), `prompt.go`, `subloop.go`, `internal/runner/retry.go`, `internal/dag/parse.go`, `internal/video/roteiro/schemas.go`, `dna_marca.go`, `internal/cli/diorama_roteiro.go`.
Comandos de leitura executados: `bin/legoloop.exe validate processos/legoloop-video-roteiro-entrevista/pipeline.dag.json` → `✓ legoloop-video-roteiro-entrevista v1.0.0 — 2 nós válidos, sem ciclos`; `wc -c` e `cmp` entre `~/.aidd/canonical/skills/legoloop-video-roteiro-entrevista/SKILL.md` e `skills/legoloop-video-roteiro-entrevista/SKILL.md` (453 bytes, IGUAL); `bin/legoloop.exe exec --help`; `grep`, `ls`, `git status --short` (vazio).
Não verificado por execução: a chamada real ao modelo (exige 9Router/chave e inventário com o modelo `sonnet`).

## 1. Como o processo funciona hoje (resumo)

Dois nós sequenciais (`pipeline.dag.json:12-52`).
`n01_entrevista` (`skill`, `ref: skills/legoloop-video-roteiro-entrevista`) deve gerar `projeto.json`.
`n02_stop_gate_config` (`stop_gate`) espera `marca.json`.
`entradas` é vazio: o processo é a Etapa 0 do vídeo animado.
Quem chama: o nó `sub01_entrevista` do pai e o operador via `legoloop exec legoloop-video-roteiro-entrevista`.

## 2. Gaps, erros, bugs e defeitos

### G01 • CRÍTICO • Nenhum nó produz `marca.json`, que o gate final exige
O gap encontrado: o nó `n01_entrevista` só declara o artefato `projeto.json`; o `stop_gate` exige `marca.json`.
Onde está: `pipeline.dag.json:21-27` (n01) e `:35-51` (n02).
Evidência real: `buildSkillResult` grava um único arquivo, `n.Output.Artifact` (`orchestrix.go:104-111`); o `Execute` do `stop_gate` não faz nada (`orchestrix.go:116-118`). `GravarBrandSwapDNA`, que grava `marca.json` de forma atômica, não tem chamador fora de testes: `grep -rn 'GravarBrandSwapDNA' internal cmd --include=*.go` acha só a definição em `dna_marca.go:121`. O `context_out` do pai também não lista `marca.json` (`legoloop-video-roteiro/pipeline.dag.json:36-38`).
Como interfere no resultado final: o filho nunca conclui; o gate de "aprovação" depende de um arquivo que ninguém cria. O Ciclo 2 precisa de `marca.json` (`CarregarContratosEntrada` em `internal/video/ativos/prevoo.go:88`).
Como eliminar, passo a passo:
1. Acrescentar o nó `n01b_gravar_marca` (`script`) que grava `marca.json` a partir do `projeto.json` (novo subcomando `legoloop video-roteiro gravar-marca --projeto . --json`, usando `GravarBrandSwapDNA`).
2. Criar o comando `video-roteiro aprovar --gate etapa0_config` para o stop-gate (arquivo `config_aprovada.json` com `aprovado_por`, data ISO e hash).
3. Trocar o gate do `n02` para `file_exists('config_aprovada.json') && file_exists('marca.json')`.
4. Verificar: `legoloop validate` e teste de CLI.

### G02 • CRÍTICO • A "entrevista" é uma chamada única de modelo com SKILL vazia
O gap encontrado: o nó `skill` monta o prompt "executor de tarefa única, sem histórico" com a SKILL do filho, que só manda rodar `legoloop exec legoloop-video-roteiro-entrevista`. Não há pergunta ao usuário, schema nem regra.
Onde está: `pipeline.dag.json:13-34`; `skills/legoloop-video-roteiro-entrevista/SKILL.md:1-15`; `internal/orchestrix/prompt.go:24-40`.
Evidência real: `buildPrompt` escreve "Você é um executor de tarefa única, sem histórico. Responda SOMENTE com o conteúdo final do artefato `projeto.json`" (`prompt.go:31`). O cofre de skills do `exec` é `~/.aidd/canonical` e a SKILL de lá tem 453 bytes, igual à do repositório (`cmp` → IGUAL). O nó não tem `context_in` nem `inputs`.
Como interfere no resultado final: o modelo inventa `projeto.json` (nicho, perfis, duração, `politica_gates`) sem perguntar a ninguém. Um erro de campo só aparece no Ciclo 2.
Como eliminar, passo a passo:
1. Reescrever a SKILL com o schema de `projeto.json` e `marca.json` (campos de `internal/video/roteiro/schemas.go:18-40`) e as perguntas obrigatórias.
2. Trocar o nó por etapa interativa (A2UI: `sessao_criar` → `sessao_publicar` → `sessao_aguardar`) ou por nó `script` que lê respostas de um arquivo.
3. Verificar: `legoloop validate`; teste que monta o prompt e confere o schema nele.

### G03 • ALTO • O texto do modelo vai direto para `projeto.json` sem validação
O gap encontrado: o gate é `file_exists('projeto.json')`. O comando `validar-config` (bloqueia schema inválido, perfil desconhecido e divergência entre `projeto.json` e `marca.json`) não está no DAG.
Onde está: `pipeline.dag.json:24-27`; `internal/cli/diorama_roteiro.go:50-62`.
Evidência real: `grep -rn 'validar-config' processos/*/pipeline.dag.json` devolve zero linhas. `buildSkillResult` grava o texto bruto (`orchestrix.go:110`). `ValidarConfiguracao` existe e exige `formatos` e `duracao_alvo_s` (`schemas.go:176`).
Como interfere no resultado final: cerca Markdown, comentários ou campos ausentes passam; o Ciclo 2 aborta com `ErrPreVooBloqueado`.
Como eliminar, passo a passo:
1. Acrescentar o nó `n01c_validar_config` (`script`: `legoloop video-roteiro validar-config --projeto . --json`) antes do stop-gate.
2. Usar `output.schema` em `projeto.json` (`runner.go:608-628`).
3. Verificar: teste com `projeto.json` inválido devolve falha.

### G04 • ALTO • Retry repete chamada paga ao modelo e `max_attempts` não existe
O gap encontrado: o motor repete um nó com falha até 2 vezes; o DAG nem declara limite.
Onde está: `internal/runner/retry.go:11,19`; `pipeline.dag.json` (sem `limits`).
Evidência real: `MaxNodeRetries = 2` (`retry.go:11`); `grep -rn 'MaxAttempts\|max_attempts' internal --include=*.go` (sem testes) devolve zero linhas.
Como interfere no resultado final: custo de tokens dobrado em falha; sem controle por nó.
Como eliminar, passo a passo:
1. Ler `limits.max_attempts` em `retry.go` e declarar o valor no nó.
2. Verificar: teste com executor fake que falha e conta chamadas.

### G05 • MÉDIO • Roteamento `manual/sonnet` sem `harness` nem `via`
O gap encontrado: o nó declara `routing: {mode: manual, model: sonnet}`. `routes` exige que `sonnet` esteja no inventário.
Onde está: `pipeline.dag.json:29-32`; `internal/orchestrix/orchestrix.go:346-376`.
Evidência real: `routes` devolve `nenhum modelo de [sonnet] está no inventário` quando `Inventory.Source("sonnet")` falha (`orchestrix.go:369-375`). O pai declara `harness: claude`, `via: 9router`; o filho não.
Como interfere no resultado final: o nó pode falhar antes de chamar o modelo, conforme o inventário do host.
Como eliminar, passo a passo:
1. Declarar `harness`/`via`/`fallback` como no pai, ou usar `combo` do inventário.
2. Verificar: `legoloop exec` com inventário real e leitura do `Report` (harness, via, modelo).

### G06 • MÉDIO • Extração de marca citada na descrição não está ligada
O gap encontrado: o nó se chama "Entrevista estruturada e extração de marca", mas a extração (`AplicarChannelDNA`) não é chamada por nenhum nó nem subcomando.
Onde está: `pipeline.dag.json:22`; `internal/video/roteiro/dna_marca.go:121`.
Evidência real: `grep -rn 'GravarBrandSwapDNA\|AplicarChannelDNA' internal cmd --include=*.go` (sem testes) acha só definições e a chamada interna de `GravarBrandSwapDNA` a `AplicarChannelDNA`.
Como interfere no resultado final: a identidade de marca vem do texto livre do modelo, não do DNA de canal.
Como eliminar, passo a passo:
1. Expor `video-roteiro gravar-marca --dna <arquivo>` (G01 passo 1).
2. Verificar: teste que grava `marca.json` e `perfil_estilo.json`.

### G07 • MÉDIO • SKILL vazia, anticorpos vazios, triagem e comandos desalinhados
O gap encontrado: SKILL de 15 linhas; `anticorpos.json` com `"dominio":[]`; triagem usa `/legoloop-video-roteiro-entrevista-n01_entrevista` e `-n02_stop_gate_config`; `comandos/` só tem `legoloop-legoloop-video-roteiro-entrevista.md` (prefixo duplicado).
Onde está: `skills/legoloop-video-roteiro-entrevista/SKILL.md`; `anticorpos.json:1`; `triagem.json:18, 27`.
Evidência real: `ls` dos comandos mostra 1 arquivo; `ANTICORPOS.md:4-6` mostra `total_anticorpos: 0`; `memoria_execucao.json` tem `sessoes: {}`.
Como interfere no resultado final: o roteamento por slash leva a comando inexistente; nada do que o pai aprendeu sobre A2UI chega a este nó (o nó `skill` recebe anticorpos pelo `ref`, `orchestrix.go:254-259`, e aqui não há nenhum).
Como eliminar, passo a passo:
1. Renomear o comando e criar os de etapa (ou limpar a triagem).
2. Copiar para cá os anticorpos de A2UI que importam à entrevista (`processos/legoloop-video-roteiro/anticorpos.json:6-23`).
3. Verificar: cada `slash_command` tem arquivo; `grep -c assinatura anticorpos.json`.

### G08 • BAIXO • Rastreabilidade e graduação ausentes
O gap encontrado: o DAG não traz `spec_ref`, `upstream_signatures`, `execution_strategy` nem `schema_version`; não há `graduacao.json`.
Onde está: `pipeline.dag.json:1-72`.
Evidência real: leitura do arquivo; o pai usa `AC-E02.1` (`legoloop-video-roteiro/pipeline.dag.json:70`), que existe em `docs/specs/2026-11-24_SPEC_CRIAR_O_PROCESSO_CANONIZADO_LE.md` (`grep -c` = 2). `ls` do processo lista 5 arquivos, nenhum `graduacao.json`.
Como interfere no resultado final: rodado isolado, não liga a critério de aceitação.
Como eliminar, passo a passo:
1. Acrescentar `spec_ref` e `upstream_signatures`.
2. Rodar a graduação.
3. Verificar: `legoloop validate`.

### G09 • BAIXO • Roteamento no `stop_gate`
O gap encontrado: o `stop_gate` declara `routing: manual/sonnet`.
Onde está: `pipeline.dag.json:46-49`.
Evidência real: `Execute` não roteia modelo para `stop_gate` (`orchestrix.go:116-118`).
Como interfere no resultado final: ruído.
Como eliminar, passo a passo:
1. Remover `routing` do nó.
2. Verificar: `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Entrevista interativa A2UI com `projeto.json` e `marca.json` como saídas
Qual é a melhoria/sugestão: nó interativo que pergunta nicho, perfis, formato, duração e política de gates, e grava os 2 arquivos.
Onde deve ser implementada: nova SKILL + painel `Video Roteiro` do Studio.
Como vai interferir no resultado final: configuração real, não inventada.
Plano passo a passo: 1. Definir perguntas e schema. 2. Publicar pela A2UI. 3. Gravar com `video-roteiro gravar-marca`. 4. Validar com `validar-config`.

### M02 • Teste do filho com modelo falso
Qual é a melhoria/sugestão: executar o filho com `executeSkillRoutes` falso e conferir os 2 arquivos finais.
Onde deve ser implementada: `internal/artefato/video_roteiro_entrevista_test.go`.
Como vai interferir no resultado final: prova G01 e G03 sem custo.
Plano passo a passo: 1. Fixture. 2. Executor fake. 3. Afirmar `marca.json` e `projeto.json` válidos.

### M03 • Pré-visualização da marca no Stop-Gate
Qual é a melhoria/sugestão: mostrar paleta, voz e formatos na sessão A2UI.
Onde deve ser implementada: `sessao_publicar`.
Como vai interferir no resultado final: aprovação informada.
Plano passo a passo: 1. Gerar resumo. 2. Publicar. 3. Gravar `aprovado_por`.

## 4. Hipóteses a verificar

H1 • O inventário local pode não ter o modelo `sonnet` (G05). Provar: `legoloop exec legoloop-video-roteiro-entrevista` e ler o erro de rota.
H2 • O modelo pode devolver JSON em cerca Markdown. Provar: execução real e `jq . projeto.json`.
H3 • Num projeto novo o `exec` roda o filho direto sem `context_in` (G01 do pai não se aplica). Provar: `legoloop exec` numa pasta vazia.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| --- | --- | --- | --- |
| G01 | CRÍTICO | Nenhum nó produz `marca.json` | pipeline.dag.json:21,35 |
| G02 | CRÍTICO | Entrevista é chamada única com SKILL vazia | prompt.go:31; SKILL.md:1-15 |
| G03 | ALTO | Texto do modelo sem validação | pipeline.dag.json:24 |
| G04 | ALTO | Retry repete chamada paga | retry.go:11 |
| G05 | MÉDIO | Roteamento sem harness/via | orchestrix.go:369 |
| G06 | MÉDIO | Extração de marca não ligada | dna_marca.go:121 |
| G07 | MÉDIO | SKILL, anticorpos e comandos vazios | anticorpos.json:1 |
| G08 | BAIXO | Sem rastreio e graduação | pipeline.dag.json:1-72 |
| G09 | BAIXO | Roteamento no stop_gate | pipeline.dag.json:46 |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 3 • BAIXO 2 • Melhorias 3.
