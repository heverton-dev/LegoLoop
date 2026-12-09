# Análise • processo `legoloop-design-ui`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-design-ui/`: `pipeline.dag.json` (1 nó), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `.processo.json`.
- `skills/legoloop-design-ui/SKILL.md` e `comandos/legoloop-legoloop-design-ui.md`.
- Código: `internal/orchestrix/prompt.go` (`readSkill`), `orchestrix.go` (`runSkill`, `buildSkillResult`), `internal/runner/retry.go`, `token_budget.go`, `internal/canon/linker.go` (`DefaultVault`).

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-design-ui/pipeline.dag.json` → `✓ legoloop-design-ui v1.0.0 — 1 nós válidos, sem ciclos`.
- `ls ~/.aidd/canonical/skills/frontend-design-direction/SKILL.md` → `No such file or directory`.
- `ls ~/.aidd/canonical/skills | grep -i -E 'frontend|direction'` → `aidd-frontend-forms`, `frontend-design`.
- `ls processos/legoloop-design-ui/processo.dag.json` → `No such file`.
- `ls out/01_planejar.md` → `No such file` (nunca executado neste checkout).

Não rodei o DAG (chamaria modelo pelo 9router). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Um único nó `e01` (`skill`, `ref: skills/frontend-design-direction`, sonnet, fallback `t-chat-128k`, 600 s). Gate: `file_exists('out/01_planejar.md') && word_count(...) >= 30 && !has_pattern(..., '\{\{')`. Não há `depends_on`, `context_in`, `execution_strategy`, `spec_ref` nem `upstream_signatures`. A descrição promete integrar `aidd-uiux`, `impeccable`, `emilkowalski-skills`, `aidd-dataviz`, `aidd-linter-design`, `web-perf` e gates responsivos.

O motor resolve `ref` em `<cofre>/<ref>/SKILL.md`, onde o cofre padrão é `~/.aidd/canonical` (`internal/canon/linker.go:36-42`, `internal/orchestrix/prompt.go:126-139`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • A única skill do nó não existe no cofre: o processo não executa

O gap encontrado: `e01.ref` é `skills/frontend-design-direction`. Esse diretório não existe em `~/.aidd/canonical/skills/`. O cofre tem `frontend-design`.

Onde está: `processos/legoloop-design-ui/pipeline.dag.json` nó `e01` (`ref`); `internal/orchestrix/prompt.go:126-139` (`readSkill` abre `<cofre>/<ref>/SKILL.md`).

Evidência real: `ls ~/.aidd/canonical/skills/frontend-design-direction/SKILL.md` → `No such file or directory`; `ls ... | grep -i -E 'frontend|direction'` → `aidd-frontend-forms`, `frontend-design`.

Como interfere no resultado final: `legoloop exec legoloop-design-ui` falha em `skill "skills/frontend-design-direction": ...` e repete (G05). O artefato `out/01_planejar.md` nunca nasce.

Como eliminar, passo a passo:
1. Decidir a skill correta (`frontend-design` ou `impeccable`) e corrigir `ref` no `pipeline.dag.json`.
2. Teste de contrato: para todo nó `skill` de `processos/*/pipeline.dag.json`, `<cofre>/<ref>/SKILL.md` existe (com cofre de teste).
3. Verificar: `ls ~/.aidd/canonical/<ref>/SKILL.md`.

### G02 • ALTO • O processo promete 7 integrações e gates responsivos, mas tem 1 nó de planejamento

O gap encontrado: `description` cita `aidd-uiux`, `impeccable`, `emilkowalski-skills`, `aidd-dataviz`, `aidd-linter-design`, `web-perf` e "gates responsivos". O DAG só tem `e01 Planejar`. Nenhum nó constrói, audita ou verifica responsividade. A SKILL diz "o processo possui a etapa fundamental de planejamento" e manda o agente "solicitar validação antes de prosseguir", mas não há `stop_gate`.

Onde está: `pipeline.dag.json` (`description`, `nodes`); `skills/legoloop-design-ui/SKILL.md` (seções 2 e 3).

Evidência real: `grep -c '"id"' pipeline.dag.json` conta 2 (`id` do processo e do nó); `ls ~/.aidd/canonical/skills` mostra `aidd-uiux` e `impeccable`, então as skills existem e não são usadas.

Como interfere no resultado final: quem aciona "design de UI/UX, motion e 3D" recebe só um planejamento em Markdown de 30 palavras ou mais. Overlap evidente com `legoloop-impeccable-design`.

Como eliminar, passo a passo:
1. Escolher o papel: (a) renomear para `legoloop-design-ui-planejar` e ajustar a descrição, ou (b) acrescentar nós `e02..e06` (tokens, motion, dataviz, linter, responsivo) com `depends_on`.
2. Incluir `stop_gate` após o planejamento.
3. Teste: número de nós do DAG cobre cada item da `description` (lista explícita).

### G03 • ALTO • Gate frouxo: 30 palavras bastam; nada confere as leis de design do projeto

O gap encontrado: o gate aceita qualquer texto com 30 palavras sem `{{`. Os guias globais (AC-UI-001/002/003) exigem contraste AAA calculado, `100dvh`, rolagem fina, zero `alert/confirm/prompt`, validação a 1280 px e 390 px. O artefato não precisa mencioná-los.

Onde está: `pipeline.dag.json` nó `e01` (`output.gate`); `SKILL.md` (frontmatter `gate`, seção 4 "Invariantes").

Evidência real: leitura do gate.

Como interfere no resultado final: um planejamento genérico aprova; a SKILL pede "Design System First" e WCAG, mas o motor não verifica.

Como eliminar, passo a passo:
1. Exigir seções obrigatórias: `has_pattern('out/01_planejar.md','## Tokens')`, `'## Paleta AAA'`, `'## Responsivo 1280/390'`, `'## Motion'`.
2. Calcular contraste num nó `script` (7:1) e gravar `contraste.json`; gate lê.
3. Teste: texto genérico de 40 palavras reprova.

### G04 • MÉDIO • Contrato incompleto: sem entrada, sem estratégia de execução, sem rastro de spec

O gap encontrado: `e01` não declara `context_in` nem `inputs`, então o modelo não recebe requisitos de interface (o SKILL diz `Consumes: Requisitos de interface`). O arquivo não tem `execution_strategy`, `upstream_signatures`, `spec_ref`, `limits`, `verification`, `depends_on`; `$schema` aponta para `dag.v1.json` e não há `schema_version`. A maioria dos DAGs do repositório usa a v2.

Onde está: `pipeline.dag.json` (todo o arquivo); `internal/artefato/trace.go:118` (o nó entra na cadeia de rastreio com `SpecRef` vazio).

Evidência real: leitura do arquivo; `grep -rln 'dag.v1.json' processos/*/pipeline.dag.json` lista 9 processos na v1 (design-ui entre eles).

Como interfere no resultado final: o modelo planeja sem saber o produto, e a rastreabilidade (`spec_ref`, `AC-*`) não existe.

Como eliminar, passo a passo:
1. Acrescentar `inputs: {"requisitos": "file('docs/specs/<spec>.md')"}` e `context_in` correspondentes.
2. Migrar para `dag.v2.json` com `execution_strategy`, `spec_ref` e `limits`.
3. Verificar: `bin/legoloop.exe validate processos/legoloop-design-ui/pipeline.dag.json`.

### G05 • MÉDIO • `limits.max_attempts` e `timeout` por nó não declarados; o motor repete 2 vezes

O gap encontrado: o nó não declara `limits`. O motor usa `MaxNodeRetries = 2` fixo e não lê `max_attempts` (`grep -rn "MaxAttempts|max_attempts" internal --include=*.go` sem testes → zero linhas). Cada falha de modelo gasta até 2 chamadas.

Onde está: `internal/runner/retry.go:11,27`; `pipeline.dag.json` nó `e01`.

Evidência real: o `grep` acima.

Como interfere no resultado final: custo dobrado quando o nó falha por conteúdo (o gate reprova e o motor não repete só aquele caso; repete erros de execução).

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Declarar `limits.max_attempts: 2` neste nó.
3. Teste do motor.

### G06 • BAIXO • Referências e nomes quebrados; memória obsoleta; anticorpos vazios

O gap encontrado:
- A SKILL aponta `processos/legoloop-design-ui/processo.dag.json`; o arquivo real é `pipeline.dag.json`.
- `triagem.json` usa `/legoloop-legoloop-design-ui` e `/legoloop-design-ui-e01`; `comandos/` só tem `legoloop-legoloop-design-ui.md`; `palavras_chave` da etapa é `["e01"]` (inútil para roteamento).
- `memoria_execucao.json` não segue `memoria_execucao.v1` (sem `schema_version` nem `sessoes`) e é de 2026-11-14.
- `anticorpos.json` e `ANTICORPOS.md` estão vazios (0 regras).

Onde está: `skills/legoloop-design-ui/SKILL.md:15`; `processos/legoloop-design-ui/triagem.json`; `memoria_execucao.json`; `anticorpos.json`.

Evidência real: `ls ... processo.dag.json` → não existe; `cat` dos arquivos.

Como interfere no resultado final: roteamento por palavra-chave não acha o processo; ruído de manutenção.

Como eliminar, passo a passo:
1. Corrigir a referência na SKILL e renomear o arquivo de `comandos/`.
2. Palavras-chave reais ("ui", "ux", "motion", "scroll", "3d", "design system").
3. Regenerar `memoria_execucao.json` no formato v1.

## 3. Melhorias e sugestões

### M01 • Unificar com `impeccable-design`
Qual é a melhoria: decidir um único processo de design; o outro vira subprocesso.
Onde: `processos/legoloop-design-ui`, `processos/legoloop-impeccable-design`.
Como vai interferir: acaba a duplicidade de escopo.
Plano: 1. Comparar as duas descrições. 2. Eleger o mestre. 3. Chamar o outro como `subprocesso` (com `inputs`/`sub_artifact`).

### M02 • Gate de contraste AAA e das regras AC-UI
Qual é a melhoria: nó `script` que calcula contraste e procura `alert(` nos arquivos gerados.
Onde: novo nó `e02_gates`.
Como vai interferir: planejamento vira verificável.
Plano: 1. Script em Go (`legoloop ui-gate`). 2. Saída JSON. 3. Gate.

## 4. Hipóteses a verificar

- H1: o cofre usado em produção é `~/.aidd/canonical`. Provar: `legoloop exec legoloop-design-ui --skills <dir>` com o diretório real e conferir `readSkill`.
- H2: o cofre do operador pode ter a skill em outra pasta. Provar: `skill_search frontend-design-direction`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Skill do nó não existe no cofre | pipeline.dag.json e01 |
| G02 | ALTO | Promete 7 integrações, tem 1 nó | pipeline.dag.json |
| G03 | ALTO | Gate frouxo (30 palavras) | pipeline.dag.json e01 |
| G04 | MÉDIO | Contrato incompleto (v1, sem entrada) | pipeline.dag.json |
| G05 | MÉDIO | Retry fixo; limits ausentes | retry.go:11 |
| G06 | BAIXO | Referências e memória quebradas | SKILL.md:15, triagem.json |

Contagem: CRÍTICO 1 • ALTO 2 • MÉDIO 2 • BAIXO 1 • Melhorias 2.
