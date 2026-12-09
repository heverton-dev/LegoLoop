# Análise • processo `legoloop-impeccable-design`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-impeccable-design/`: `pipeline.dag.json` (6 nós), `triagem.json` (cabeçalho e `slash_command`), `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `.processo.json`.
- `skills/legoloop-impeccable-design/SKILL.md` (cabeçalho e contrato), `skills/impeccable-design/` (cópia divergente), `~/.aidd/canonical/skills/impeccable/SKILL.md` (só `ls`).
- Código: `internal/dag/provenance.go`, `internal/orchestrix/orchestrix.go` (`buildSkillResult`, `prepareSkillPrompt`), `internal/orchestrix/backends.go` (`callClaude`), `internal/runner/retry.go`, `token_budget.go`, `runner.go`, `internal/dag/types.go` (`TestSeam`).

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-impeccable-design/pipeline.dag.json` → `✓ Processo de Design Impeccable (6 Sub-Processos) v1.0.0 — 6 nós válidos, sem ciclos`.
- `ls ~/.aidd/canonical/skills/impeccable` → `SKILL.md` (a skill do cofre existe).
- `ls docs/routes/2026-11-07_ROUTE_IMPECCABLE_DESIGN.json` → `No such file`.
- `diff -q skills/impeccable-design/SKILL.md skills/legoloop-impeccable-design/SKILL.md` → `differ`.
- `grep -rn 'checkpoint_commit|GitStrategy|CommitOnNodePass' internal --include=*.go` (sem testes) → só `internal/plangen/route.go` (gerador de rota), nada no `runner`.
- `grep -rn 'Verification.Command|verification.command' internal --include=*.go` → zero.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Não rodei o DAG: chamaria modelos pelo 9router e gravaria `src/styles/theme.css` e `DESIGN.md` no repositório. Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Seis nós `skill` em cadeia, todos com `ref: skills/impeccable`: `subprocesso-avaliar` → `construir` → `melhorar` → `refinar` → `corrigir` → `iterar-documentar`. Artefatos: `docs/reports/AUDITORIA_DESIGN.md`, `docs/specs/DIRECAO_VISUAL.md`, `src/styles/theme.css`, `docs/reports/HARDENING_UI.md`, `docs/reports/RESPONSIVE_VERIFICATION.md`, `DESIGN.md`. Gate de todos: `file_exists('<artefato>')`. Nenhum nó define `execution.mode` (padrão: `inline`, roda na pasta de trabalho). O `id` do DAG é `impeccable-design` e o nome é "Processo de Design Impeccable (6 Sub-Processos)".

O executor de nó `skill` roda `claude -p ... --tools ""` (`backends.go:177-184`) ou o 9router, e grava a resposta inteira no artefato (`orchestrix.go`, `buildSkillResult`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O primeiro nó declara um diretório em `context_in`; a validação de proveniência o trata como arquivo fantasma

O gap encontrado: `subprocesso-avaliar.context_in` é `["docs/specs/"]`. A pasta existe, mas `ValidateProvenance` usa `fileExists`, que exige arquivo (`!st.IsDir()`). Nenhum nó ancestral produz `docs/specs/`.

Onde está: `pipeline.dag.json` nó `subprocesso-avaliar`; `internal/dag/provenance.go` (funções `checkNodeInputs` e `fileExists`: `return err == nil && !st.IsDir()`).

Evidência real: leitura de `provenance.go` (`fileExists`). Não rodei `run` neste DAG para não gastar tokens; nos DAGs irmãos a mesma regra produziu `erro: dag: ... (arquivo fantasma)`.

Como interfere no resultado final: o processo recusa partir (por código). Mesmo se partisse, o nó não tem `inputs`, então o modelo não recebe o conteúdo de nenhuma tela ou spec.

Como eliminar, passo a passo:
1. Trocar `docs/specs/` por arquivos concretos (`docs/specs/<spec>.md`) e declarar `inputs: {"spec": "file('docs/specs/<spec>.md')"}`.
2. Ou aceitar diretório em `fileExists` quando o `context_in` termina em `/` (regra documentada).
3. Verificar: `bin/legoloop.exe run processos/legoloop-impeccable-design/pipeline.dag.json --non-interactive` deve passar da proveniência; teste em `internal/dag`.

### G02 • CRÍTICO • O nó "Avaliar" não recebe nenhuma tela para avaliar; os 3 nós de arquivo recebem texto cru do modelo

O gap encontrado:
- `subprocesso-avaliar` não tem `inputs`; o prompt não inclui o UI alvo. A "auditoria" é uma resposta do modelo sem objeto de análise.
- `callClaude` roda sem ferramentas (`--tools ""`), então o modelo não lê `docs/specs/` nem o código.
- `buildSkillResult` grava `[]byte(text)` direto no artefato, sem remover cercas de código. `src/styles/theme.css` recebe o que o modelo escrever, inclusive "```css" e texto explicativo.

Onde está: `pipeline.dag.json` (nós `avaliar`, `melhorar`); `internal/orchestrix/orchestrix.go` (`buildSkillResult`); `internal/orchestrix/backends.go:177-184`.

Evidência real: leitura dos três pontos; `grep -c '"inputs"' pipeline.dag.json` → 5 (todos os nós, menos o primeiro).

Como interfere no resultado final: o diagnóstico de UI é inventado; o `theme.css` pode ser inválido e o gate `file_exists` aprova. A cadeia inteira (direção, tokens, hardening, responsividade, `DESIGN.md`) parte de uma auditoria sem base.

Como eliminar, passo a passo:
1. Dar ao `avaliar` um `inputs` com o conteúdo real (script `legoloop ui-inventario` que lista HTML/CSS e grava `INVENTARIO_UI.md`), em `context_in`.
2. Para o CSS, usar um nó `script` que extrai o bloco entre cercas e valida a sintaxe (`stylelint` ou parse simples).
3. Gate de `melhorar`: `has_pattern('src/styles/theme.css','--kf-') && !has_pattern('src/styles/theme.css','```')`.
4. Teste: resposta com cerca reprova o nó.

### G03 • ALTO • Gates `file_exists` sem conteúdo, e `verification.command` sem consumidor

O gap encontrado: os 6 gates são `file_exists`. Os 6 nós têm `verification.command: go test -count=1 ./...`, que nenhum código lê; para um processo de UI esse comando nem faria sentido (roda toda a suíte Go). `test_seam` aponta para o mesmo `file_exists` e só o `unit_no` usa `test_seam.file` (`internal/orchestrix/unit.go:19`).

Onde está: `pipeline.dag.json` (`output.gate`, `verification.command`, `test_seam` em todos os nós); `grep -rn 'Verification.Command|verification.command' internal` → zero.

Evidência real: o `grep` acima e a leitura dos nós.

Como interfere no resultado final: um arquivo vazio ou com uma linha aprova cada etapa. A SKILL promete acessibilidade e verificação responsiva; nada é medido (contraste, `100dvh`, 1280 e 390 px).

Como eliminar, passo a passo:
1. Gates com conteúdo mínimo: `word_count(...) >= N`, `has_pattern` das seções obrigatórias.
2. Nó `script` de verificação responsiva (`legoloop web-qa run`, 1280 e 390) antes de `corrigir`, com gate no JSON.
3. Remover `verification.command` morto ou implementar.

### G04 • ALTO • Campos de contrato mortos: git por nó, orçamento de tokens, `max_attempts`

O gap encontrado:
- `rollback_policy.git_strategy: checkpoint_commit` e `commit_on_node_pass: true` não são implementados no `runner` (`grep` só acha `plangen`). Nenhum commit por nó acontece; `rollback_on_failure: abort_processo` não é valor reconhecido (os outros DAGs usam `abort_and_pause`).
- `token_budget` usa `input_tokens` e `output_tokens`; o motor lê `max_prompt_tokens` e `max_completion_tokens` (`internal/runner/token_budget.go:45-49`). O orçamento não vale.
- `limits.max_attempts: 3` não é lido; o motor repete 2 vezes (`retry.go:11`).

Onde está: `pipeline.dag.json` (`execution_strategy.rollback_policy`, `token_budget`, `limits`); `internal/runner/token_budget.go:45-49,112`; `internal/runner/retry.go:11,27`.

Evidência real: `grep -n 'max_prompt_tokens' internal/runner/token_budget.go` (chave lida) contra as chaves do DAG (`input_tokens`/`output_tokens`); `grep -rn 'checkpoint_commit' internal --include=*.go`.

Como interfere no resultado final: o operador acredita em checkpoint por nó e em teto de tokens; nenhum dos dois existe. Falha no `n04` não permite voltar ao estado do `n03`.

Como eliminar, passo a passo:
1. Trocar as chaves por `max_prompt_tokens`/`max_completion_tokens` (como em `legoloop-design-ui`).
2. Implementar `commit_on_node_pass` no `runner` (commit só com autorização explícita do operador) ou remover do DAG.
3. `retry.go` ler `max_attempts`.
4. Teste: nó com prompt acima do teto é recusado.

### G05 • ALTO • Seis "sub-processos" são seis nós da mesma skill; nome, SKILL e skill duplicada divergem

O gap encontrado:
- A descrição fala em "6 sub-processos modulares", mas os nós são `type: skill` com o mesmo `ref: skills/impeccable`; não há `subprocesso` de verdade. Os IDs começam com `subprocesso-`.
- O `id` do DAG é `impeccable-design`; a pasta e a skill são `legoloop-impeccable-design`. Existem duas skills: `skills/impeccable-design/` e `skills/legoloop-impeccable-design/`, com `SKILL.md` diferentes (`diff -q` → `differ`).
- A SKILL aponta `processos/legoloop-impeccable-design/processo.dag.json`; o arquivo real é `pipeline.dag.json`.
- O mesmo escopo existe em `legoloop-design-ui` (ver `analise_legoloop-design-ui.md`).
- `upstream_signatures` mistura hashes soltos (`intent`, `plan`, `spec`) e um caminho (`route`) que não existe (`docs/routes/2026-11-07_ROUTE_IMPECCABLE_DESIGN.json` → `No such file`).

Onde está: `pipeline.dag.json` (`id`, `nodes[].ref`, `upstream_signatures`); `skills/*/SKILL.md`.

Evidência real: os `ls`/`diff` na seção 0.

Como interfere no resultado final: o agente não sabe qual skill ou qual DAG vale; a rastreabilidade (`upstream_signatures`) não leva a documento.

Como eliminar, passo a passo:
1. Eleger `skills/legoloop-impeccable-design` e apagar a duplicada (com autorização).
2. Alinhar o `id` ao nome da pasta.
3. Trocar os hashes por caminhos de documento com data (`docs/intents/AAAA-MM-DD_INTENT_...`), criar ou remover a rota.
4. Cada fase real vira nó de uma skill específica ou `subprocesso` com `inputs`.

### G06 • MÉDIO • Roteamento misto e combos 9router sem verificação

O gap encontrado: os nós 1 e 2 usam `mode: suggested`, `model: sonnet`, `fallback: haiku`; os nós 3 a 6 usam `mode: auto`, `model: t-codigo-128k`, `combo: t-chat-128k`, `via: 9router`. O modelo de código escreve o CSS e o texto, o de conversa é o combo. Nenhum teste confere que os combos existem no 9router.

Onde está: `pipeline.dag.json` (`routing` dos 6 nós).

Evidência real: leitura do campo `routing` dos nós `melhorar`, `refinar`, `corrigir`, `iterar-documentar`.

Como interfere no resultado final: nome de combo inválido só aparece em tempo de execução (HTTP 4xx), no meio da cadeia.

Como eliminar, passo a passo:
1. Pré-voo que lista os modelos do roteador (`o.Inventory.RouterURL`) e confere os nomes do DAG.
2. Teste de contrato: todo `routing.model`/`combo` existe no inventário de teste.

### G07 • BAIXO • Anticorpos vazios, memória obsoleta, triagem com 6 slashes sem arquivo

O gap encontrado: `anticorpos.json` tem `dominio: []` e `globais: []` e `processo: legoloop-impeccable-design`, mas `ANTICORPOS.md` diz `processo: impeccable-design`. `memoria_execucao.json` não segue `memoria_execucao.v1` (sem `schema_version`/`sessoes`; 2026-11-14). `triagem.json` aponta 6 `slash_command` (`/impeccable-design-subprocesso-*`); `comandos/` tem 1 arquivo.

Onde está: `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`, `triagem.json:21-66`.

Evidência real: `cat` dos arquivos; `grep -n slash_command triagem.json`.

Como interfere no resultado final: o roteamento da triagem aponta para comandos inexistentes; não há memória de aprendizado.

Como eliminar, passo a passo:
1. Alinhar o campo `processo` nos dois bancos.
2. Regenerar a memória no formato v1.
3. Criar os slashes ou reduzir a triagem.

## 3. Melhorias e sugestões

### M01 • Inventário determinístico da UI como primeira etapa
Qual é a melhoria: nó `script` que lista telas, CSS, tokens usados e `alert/confirm/prompt` (AC-UI-001), gerando `INVENTARIO_UI.md`.
Onde: novo nó `n00_inventario` e comando `legoloop ui-inventario`.
Como vai interferir: o `avaliar` passa a ter objeto real (G02).
Plano: 1. Varrer HTML/CSS. 2. Gravação em `docs/reports/`. 3. Gate `word_count`.

### M02 • Verificação visual real (1280 e 390 px)
Qual é a melhoria: usar `legoloop web-qa run` e anexar os prints ao `RESPONSIVE_VERIFICATION.md`.
Onde: `subprocesso-corrigir`.
Como vai interferir: acaba o relatório de responsividade sem medição (G03).
Plano: 1. Nó `script`. 2. Gate no JSON. 3. Anexar prints.

### M03 • Checkpoint por nó com `git stash`/commit autorizado
Qual é a melhoria: implementar `commit_on_node_pass` no runner, desligado por padrão.
Onde: `internal/runner/runner.go`.
Como vai interferir: permite voltar ao estado anterior (G04).
Plano: 1. Flag `--checkpoint`. 2. Commit só com opt-in. 3. Teste.

## 4. Hipóteses a verificar

- H1: `ValidateProvenance` recusa `docs/specs/`. Provar: teste em `internal/dag` com diretório em `context_in`.
- H2: o modelo devolve cercas de código no `theme.css`. Provar: nó `melhorar` com executor falso que devolve ```css ... ```.
- H3: os combos `t-codigo-128k` e `t-chat-128k` existem no 9router. Provar: listar modelos do roteador do inventário.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `context_in` de diretório = fantasma | provenance.go, pipeline.dag.json |
| G02 | CRÍTICO | Avaliar sem entrada; CSS cru do modelo | orchestrix.go, backends.go:177-184 |
| G03 | ALTO | Gates `file_exists`; `verification.command` morto | pipeline.dag.json |
| G04 | ALTO | Git por nó, orçamento e tentativas mortos | token_budget.go:45-49, retry.go:11 |
| G05 | ALTO | "Sub-processos" são nós; skill duplicada | pipeline.dag.json, skills/ |
| G06 | MÉDIO | Roteamento misto/combos | pipeline.dag.json |
| G07 | BAIXO | Anticorpos/memória/triagem | triagem.json |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 1 • BAIXO 1 • Melhorias 3.
