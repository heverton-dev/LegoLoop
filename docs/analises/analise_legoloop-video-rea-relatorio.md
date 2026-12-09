# Análise • processo `legoloop-video-rea-relatorio`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório).

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-video-rea-relatorio.processo.json`.
- `processos/legoloop-video-rea-relatorio/`: `pipeline.dag.json`, `legoloop-video-rea-relatorio.studio.json`, `triagem.json`, `swarm.plan.json`, `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`.
- `skills/legoloop-video-rea-relatorio/SKILL.md` e `comandos/legoloop-legoloop-video-rea-relatorio.md`.
- Cópia do DAG em `docs/dags/2026-11-15_DAG_VIDEO_REA_RELATORIO.json`.
- Motor: `internal/orchestrix/orchestrix.go` (`runSkill`, `buildSkillResult`), `prompt.go` (`buildPrompt`), `backends.go` (`callClaude`), `internal/runner/runner.go`, `internal/fabricar/peca_unica.go`, `materialize.go`, `internal/gate/gate.go`.

Comandos reais executados (somente leitura):
- `bin/legoloop.exe validate processos/legoloop-video-rea-relatorio/pipeline.dag.json` e `docs/dags/2026-11-15_DAG_VIDEO_REA_RELATORIO.json` → `✓ ... 1 nós válidos, sem ciclos`.
- `bin/legoloop.exe validate processos/legoloop-video-rea-relatorio.processo.json` → `erro: dag: json inválido: json: unknown field "nome"`.
- `grep -rn 'swarm.plan' --include=*.go internal` e `grep -n '"--tools"' internal/orchestrix/backends.go`.
- `ls docs/reports` (existem relatórios de outros temas).

Limite honesto: o processo NÃO foi executado (exige chamada de LLM). O que só a execução prova está na seção 4.

## 1. Como o processo funciona hoje (resumo)

É uma "peça única" gerada por `legoloop fabricar`: 1 nó `skill` (`e01`, ref `skills/legoloop-video-rea-relatorio`), `routing.mode: suggested` (modelo `sonnet`, fallback `code-fast`), isolamento `orchestrix_hermetic`, sem `context_in`, sem `inputs`.

O nó grava `out/01_skill.md`; o gate exige `file_exists` + `word_count >= 30` + ausência de `{{`.

O objetivo declarado é gravar `docs/reports/AAAA-MM-DD_REPORT_<slug>.md` com frontmatter YAML e as três classes DEVE, PODE e NÃO PODE, cada item com o porquê e o como.

O único vínculo vem de `processos/legoloop-video-rea/pipeline.dag.json:173` (nó `n03_matrix_curation`, campo `"peca": "legoloop-video-rea-relatorio"`). Esse campo é só vínculo (`internal/dag/types.go:174`: "só vínculo, o nó mantém o próprio comando"): o n03 roda `legoloop video-rea curate`, e esta peça nunca é executada pelo macroprocesso.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • O artefato exigido pelo objetivo não é o artefato gerado, e o gate aprova qualquer texto com 30 palavras

O gap encontrado: o objetivo pede um relatório em `docs/reports/AAAA-MM-DD_REPORT_<slug>.md`. O nó grava `out/01_skill.md`. O gate não confere frontmatter YAML, as três classes nem o "porquê e como" de cada item.

Onde está: `pipeline.dag.json` nó `e01` (`output.artifact`, `output.gate`); `legoloop-video-rea-relatorio.processo.json` (campo `objetivo`); `internal/orchestrix/orchestrix.go:158-166` (`buildSkillResult` grava o texto em `n.Output.Artifact`).

Evidência real:
- Gate: `file_exists('out/01_skill.md') && word_count('out/01_skill.md') >= 30 && !has_pattern('out/01_skill.md', '\{\{')` (`pipeline.dag.json`, nó `e01`).
- `ls docs/reports` → relatórios `2026-11-04_REPORT_*.md` de outros temas; nenhum `REPORT_<slug>` deste processo.
- O motor já oferece `has_pattern(arquivo, regex)` (`internal/gate`), então dá para exigir `DEVE`, `PODE`, `NÃO PODE` e o frontmatter.

Como interfere no resultado final: qualquer texto de 30 palavras sem `{{` passa. O relatório real não chega a `docs/reports/`, e o "aprovado" não diz nada sobre a qualidade.

Como eliminar, passo a passo:
1. Declarar `output.artifact` como `docs/reports/${DATA}_REPORT_${SLUG}.md` (o runner expande `${NOME}`, `artefatos_vars.go:51`).
2. Gate: `file_exists(...) && has_pattern(..., '^---') && has_pattern(..., 'DEVE') && has_pattern(..., 'PODE') && has_pattern(..., 'NÃO PODE') && word_count(...) >= 150`.
3. Verificação: `bin/legoloop.exe validate processos/legoloop-video-rea-relatorio/pipeline.dag.json`.

---

### G02 • ALTO • O nó não recebe nenhuma entrada; o relatório é escrito sem dossiê

O gap encontrado: `e01` não tem `context_in` nem `inputs`. A skill não sabe de qual vídeo ou curadoria deve falar. O front matter da SKILL diz `consumes: Artifact:Idea`.

Onde está: `pipeline.dag.json` nó `e01`; `SKILL.md` (front matter e seção 1); `internal/orchestrix/prompt.go:24-40` (`buildPrompt` só injeta `context_in` e `inputs`).

Evidência real: `jq '.nodes[0] | {ci:.context_in, in:.inputs}'` → `null` e `null`. A própria SKILL (regra 1) diz "NUNCA invente conteúdo: use só o que as fontes entregaram"; sem fontes, o modelo só pode inventar.

Como interfere no resultado final: relatório genérico ou fictício, com cara de válido.

Como eliminar, passo a passo: 1. Declarar `context_in` com `docs/videorea/${SLUG}/scratch/curation.json` (e o dossiê). 2. Tornar o nó depender do `legoloop-video-rea` (ou receber o caminho por `--var`). 3. Verificar com `legoloop validate` e `legoloop run --var SLUG=...` num projeto descartável.

---

### G03 • MÉDIO • Duplica o que o `legoloop-video-rea` já entrega

O gap encontrado: a classificação DEVE, PODE e NÃO PODE já é produzida por `legoloop video-rea curate` no campo `findings` do `curation.json`, com gate `has_pattern(..., 'findings')`. Este processo "inventa" o mesmo por LLM, e o `legoloop-video-rea` só o referencia por `peca` (vínculo sem execução, `pipeline.dag.json:173`). A peça existe mas nenhum fluxo a roda.

Onde está: `processos/legoloop-video-rea/pipeline.dag.json` nó `n03_matrix_curation`; `skills/legoloop-video-rea/SKILL.md` (Etapa 2); `internal/videorea/curator.go`, `curator_classify.go`.

Evidência real: `SKILL.md` do `legoloop-video-rea` (Etapa 2): "Classificação de todos os achados em `findings`: DEVE, PODE ou NÃO PODE". `ls internal/videorea` lista `curator.go` e `curator_classify.go`.

Como interfere no resultado final: duas fontes de verdade; o relatório pode divergir da curadoria real.

Como eliminar, passo a passo: 1. Gerar o relatório de forma determinística a partir de `curation.json` (comando Go novo, por exemplo `video-rea relatorio`). 2. Manter o LLM só para o texto do porquê e como, com `context_in` real. 3. Teste de golden com um `curation.json` de exemplo.

---

### G04 • MÉDIO • O nó `skill` roda sem ferramentas e não grava onde o objetivo manda; `swarm.plan.json` não é lido

O gap encontrado: o executor da skill chama `claude -p` com `--tools ""` e prompt "Responda SOMENTE com o conteúdo final do artefato". O worker não escreve em `docs/reports/`. O `swarm.plan.json` declara `ferramentas: [Read, Write, Edit]`, mas só o `fabricar` escreve esse arquivo; o runner não o lê.

Onde está: `internal/orchestrix/backends.go:183-184`; `internal/orchestrix/prompt.go:31`; `processos/legoloop-video-rea-relatorio/swarm.plan.json`; `internal/fabricar/peca_unica.go:58-68`.

Evidência real: `backends.go:184`: `"--strict-mcp-config", "--safe-mode", "--setting-sources", "user", "--tools", "", "--disable-slash-commands"`. `grep -rn 'swarm.plan' --include=*.go internal | grep -v _test` → só `internal/fabricar/materialize.go:47,103` e `peca_unica.go:58,68` (gravam), nenhum leitor.

Como interfere no resultado final: o contrato de ferramentas (Read/Write/Edit) é só decoração; a gravação em `docs/reports/` só ocorre por acaso ou pelo artefato do nó.

Como eliminar, passo a passo: 1. Ou usar `output.artifact` com o caminho final (G01), ou ler o `swarm.plan.json` no runner (`internal/runner/swarm.go`). 2. Remover o arquivo se não for usado. 3. Verificar com `grep -rn 'swarm.plan'`.

---

### G05 • BAIXO • Texto genérico, três cópias do contrato e Stop-Gate que não existe

O gap encontrado:
- O nó se chama `Skill` e o artefato `out/01_skill.md` (nomes de modelo genérico do `fabricar`).
- A SKILL manda "Pare no Stop-Gate humano antes de qualquer gravação", mas o DAG não tem `stop_gate`.
- O mesmo contrato existe em 4 lugares: `.processo.json`, `pipeline.dag.json`, `.studio.json` e `docs/dags/2026-11-15_DAG_VIDEO_REA_RELATORIO.json`; o `.processo.json` é recusado por `validate`.
- A descrição da SKILL traz `.. NAO use` (ponto duplo). `triagem.json` usa `palavras_chave: ["e01"]` e `comandos_cli: legoloop legoloop-video-rea-relatorio` (verbo que não existe).
- `consumes: Artifact:Idea` e `produces: Artifact:Spec` não descrevem o processo.

Onde está: `pipeline.dag.json`; `SKILL.md` (seção 1, passo 3); `triagem.json`; `.processo.json`.

Evidência real: `legoloop validate processos/legoloop-video-rea-relatorio.processo.json` → `json: unknown field "nome"`; `jq '.nodes[].type'` em `pipeline.dag.json` → só `skill`.

Como interfere no resultado final: ruído, risco de divergência entre as cópias, aprovação humana prometida e ausente.

Como eliminar, passo a passo: 1. Acrescentar `stop_gate` com `prompt(...)` antes da gravação ou remover o passo da SKILL. 2. Nomear o nó e o artefato pelo que fazem. 3. Escolher uma fonte de verdade e gerar as outras. 4. Corrigir `consumes`/`produces` e a triagem. 5. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • Gerar o relatório em Go a partir de `curation.json`

Qual é a melhoria: `legoloop video-rea relatorio --curadoria <arq> --out docs/reports/<data>_REPORT_<slug>.md`, determinístico, com frontmatter e três classes.
Onde deve ser implementada: `internal/cli/video_rea.go` e `internal/videorea`.
Como vai interferir no resultado final: resultado reproduzível e testável; sem LLM para o esqueleto.
Plano passo a passo: 1. Ler `CurationReport` (`internal/videorea/types.go`). 2. Renderizar Markdown. 3. Teste de golden. 4. Trocar o nó por `script`.

### M02 • Gate semantico de estrutura

Qual é a melhoria: `has_pattern` para frontmatter, as três classes e `porquê`/`como`.
Onde deve ser implementada: `output.gate` do nó.
Como vai interferir no resultado final: texto vazio de conteúdo não passa.
Plano passo a passo: 1. Escrever o gate. 2. `legoloop validate`. 3. Teste com artefato inválido.

## 4. Hipóteses a verificar

- H1: o modelo `sonnet` produz a estrutura correta sem entrada. Prova: `legoloop run legoloop-video-rea-relatorio` com `timeout` e conferir o gate (ver o que sai em `out/01_skill.md`).
- H2: o motor resolve `ref: skills/legoloop-video-rea-relatorio` no cofre. Prova: a mesma execução.
- H3: existem rotas ou chamadores externos (Studio) deste processo. Prova: `grep -rn` no `internal/studio`.

Verificado e sem gap: `legoloop validate` aprova o DAG e a cópia em `docs/dags/`; `limits`/`token_budget` consistentes com o nó (`max_prompt_tokens: 10000`); `memoria_execucao.json` e `anticorpos.json` vazios, coerentes com um processo nunca executado.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Artefato real ≠ declarado; gate aprova qualquer texto | `pipeline.dag.json` e01 |
| G02 | ALTO | Nó sem entradas | `pipeline.dag.json` e01; `prompt.go:24` |
| G03 | MÉDIO | Duplica a curadoria do `video-rea` | `curator_classify.go`; `legoloop-video-rea` n03 |
| G04 | MÉDIO | Skill sem ferramentas; `swarm.plan.json` sem leitor | `backends.go:184`; `peca_unica.go:58` |
| G05 | BAIXO | Nomes genéricos, 4 cópias, Stop-Gate ausente | `.processo.json`; `SKILL.md` |

Contagem: CRÍTICO 1 • ALTO 1 • MÉDIO 2 • BAIXO 1 • Melhorias 2.
