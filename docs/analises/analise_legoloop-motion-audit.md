# Análise • processo `legoloop-motion-audit`

Data: 2026-12-08 • Modo: somente leitura (nenhum arquivo do repositório alterado, além deste relatório; DAGs de experimento ficaram no scratchpad).

## 0. Escopo, método e limites

Lido: `processos/legoloop-motion-audit/` (`pipeline.dag.json` 6 nós, `triagem.json`, `anticorpos.json` 2 itens, `ANTICORPOS.md`, `memoria_execucao.json`), `skills/legoloop-motion-audit/SKILL.md` e `comandos/`.
Motor: `internal/orchestrix/prompt.go` (`buildPrompt`, `readSkill`), `backends.go` (`callClaude`), `orchestrix.go` (`runSkill`), `internal/cli/commands.go` (`newOrchestrix`), `internal/runner/runner.go`, `isolated.go`.
Biblioteca alvo: `docs/motion-style/library/` (listada), `catalog.json`, e o relatório `docs/reports/2026-11-30_REPORT_MOTION_AUDIT.md`.

Comandos reais:
- `bin/legoloop.exe validate processos/legoloop-motion-audit/pipeline.dag.json` → `✓ ... sem ciclos`, 6 camadas.
- `bin/legoloop.exe validate processos/legoloop-motion-audit` (comando da SKILL) → `erro: read processos/legoloop-motion-audit: Incorrect function.`
- Experimento `exp4` (scratchpad): nó `skill` com `ref: legoloop-motion-audit` → `"status":"error" ... skill "legoloop-motion-audit": openat legoloop-motion-audit\SKILL.md: The system cannot find the path specified.`
- `test -f ~/.aidd/canonical/skills/legoloop-motion-audit/SKILL.md` → existe; `~/.aidd/canonical/legoloop-motion-audit/SKILL.md` → ausente.

Limite: não rodei o processo com LLM real.

## 1. Como o processo funciona hoje (resumo)

6 nós `skill`, sequenciais, `isolated`, todos com `ref: legoloop-motion-audit`, `routing` claude/9router sonnet (haiku fallback): n01 inventariar (`audit_queue_${DATA}.json`), n02 diagnosticar v1, n03 pesquisar referências web, n04 implementar v2 (`library/${TEMA}.tsx`), n05 avaliar v2, n06 relatório (`docs/reports/${DATA}_REPORT_MOTION_AUDIT.md`). Gates `file_exists`. Variáveis `${DATA}` e `${TEMA}` vêm de `--var`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • O `ref` dos 6 nós não resolve: falta o prefixo `skills/`

O gap encontrado: `readSkill` lê `<cofre>/<ref>/SKILL.md`. Os outros processos usam `skills/<nome>`. Aqui o `ref` é `legoloop-motion-audit`, que procura `~/.aidd/canonical/legoloop-motion-audit/SKILL.md` (inexistente). A skill está em `~/.aidd/canonical/skills/legoloop-motion-audit/`.
Onde está: `pipeline.dag.json` campo `ref` dos 6 nós; `internal/orchestrix/prompt.go:127-141`.
Evidência real: experimento `exp4`, saída acima (`openat legoloop-motion-audit\SKILL.md: The system cannot find the path specified`). `legoloop validate` aprova o DAG sem resolver o `ref`.
Como interfere: o n01 falha em todas as execuções; o processo não parte.
Como eliminar: 1. Trocar `ref` por `skills/legoloop-motion-audit` nos 6 nós. 2. Fazer o `validate` resolver todo `ref` de skill e subprocesso (`internal/cli`). 3. Repetir `exp4` e `legoloop validate`.

---

### G02 • CRÍTICO • O executor `skill` roda sem ferramentas, mas as etapas exigem web, stills e build Remotion

O gap encontrado: `callClaude` usa `--tools ""`. A SKILL (`allowed-tools: ... run_command search_web`) exige pesquisar Web e GitHub (n03), capturar stills (n02) e validar compilação Remotion (n05). O modelo só devolve texto, que o motor grava como artefato.
Onde está: `internal/orchestrix/backends.go:183-184`; `prompt.go:31` ("Responda SOMENTE com o conteúdo final do artefato"); `SKILL.md` front matter e seção 2; gates dos nós.
Evidência real: `backends.go:184`: `"--tools", "", "--disable-slash-commands"`; gate de n03: `file_exists('docs/motion-style/scratch/referencias_${TEMA}.json')`.
Como interfere: referências, notas Antes/Depois e "build limpo" são inventados, mas aprovados por `file_exists`. A regra "NUNCA audite sem pesquisa real" não é cumprida.
Como eliminar: 1. Usar `unit_no` (worker com ferramentas em worktree) para n02, n04 e n05, ou nós `script` (`npx remotion still`, `npx tsc --noEmit`). 2. Gates mecânicos: `exit_code == 0` do build e `has_pattern` de nota. 3. Pesquisa web por nó `mcp`/`script` registrado. 4. Execução de teste com peça pequena.

---

### G03 • ALTO • Os 6 nós recebem a mesma SKILL inteira e nenhuma instrução da etapa

O gap encontrado: `buildPrompt` injeta a skill completa, o gate, `context_in` e `inputs`; não injeta o nome nem a descrição do nó. O modelo não sabe se está no n01 ou no n06.
Onde está: `internal/orchestrix/prompt.go:24-40`; `pipeline.dag.json` (`ref` repetido).
Evidência real: `grep -n 'n.Name\|n.Description' internal/orchestrix/prompt.go` → nenhuma ocorrência; o prompt contém `# Orchestrix isolada — nó <id>` e o caminho do artefato (`prompt.go:30-31`).
Como interfere: saídas ambíguas (o formato de cada artefato não está definido em lugar nenhum), notas sem escala e relatórios sem a estrutura pedida.
Como eliminar: 1. Uma skill por etapa (`legoloop-motion-audit-diagnostico` etc.) ou `inputs` com instrução literal por nó. 2. Schema de saída por artefato (`output.schema`, validado em `runner.go` `evalSchema`). 3. Gates `has_pattern`/`word_count`. 4. Teste com fixture.

---

### G04 • ALTO • O n04 sobrescreve a peça da biblioteca com texto de LLM sem build nem checagem de props

O gap encontrado: `output.artifact = docs/motion-style/library/${TEMA}.tsx`. O texto devolvido substitui a peça v1. O gate é `file_exists`. Não há `tsc`, Remotion nem comparação de props.
Onde está: `pipeline.dag.json` nó `n04_implementar_v2`; `internal/runner/isolated.go:298-337` (promove o arquivo para a árvore principal).
Evidência real: `ls docs/motion-style/library` lista as peças (`.tsx`) usadas por `video-explicativo` e `video-feature`; `anticorpos.json` item `quebra-contrato-props-v2` proibe quebra de props.
Como interfere: uma v2 que não compila entra na biblioteca global e quebra renders de outros processos.
Como eliminar: 1. Gravar a v2 em `docs/motion-style/scratch/` e só promover após gate `exit_code == 0` de `tsc --noEmit` e de comparador de props. 2. `stop_gate` com `prompt` antes de substituir. 3. Teste de contrato de props. 4. `git diff --stat` na verificação.

---

### G05 • MÉDIO • Anticorpos não são verificados; `${DATA}`/`${TEMA}` e validação da SKILL mal documentados

O gap encontrado: os 2 anticorpos são texto no prompt (e só se o ref resolvesse); nenhum gate os testa. A SKILL manda `legoloop validate processos/legoloop-motion-audit` (pasta), que falha, e não explica `--var DATA=... --var TEMA=...`. Não há uma fila "uma peça por vez": `${TEMA}` fixa uma peça por execução e `audit_queue` lista todas.
Onde está: `anticorpos.json`; `SKILL.md` seções 1 e 4.
Evidência real: `validate processos/legoloop-motion-audit` → `Incorrect function.`; `artefatos_vars.go` recusa variável sem valor.
Como interfere: execução sem `--var` falha; a auditoria de várias peças exige rodar o processo várias vezes sem orquestração.
Como eliminar: 1. Documentar o comando completo. 2. Corrigir o comando de validação. 3. Gate de props (G04). 4. Considerar subprocesso por peça.

---

### G06 • BAIXO • Triagem sem comandos por etapa

O gap encontrado: `triagem.json` tem `etapas[]` só com `id` e `palavras_chave` (sem `slash_command` nem `flag_cli`) e `comandos_cli: ["/legoloop-motion-audit"]` sem comando CLI. `memoria_execucao.json` vazio.
Onde está: `triagem.json`.
Evidência real: `jq -c '.etapas'` → 6 itens com `id` e `palavras_chave` apenas.
Como interfere: não dá para retomar por etapa.
Como eliminar: 1. Acrescentar `slash_command` e `flag_cli`. 2. `legoloop validate`.

## 3. Melhorias e sugestões

### M01 • `validate` com resolução de refs

Qual é a melhoria: o `validate` abrir todo `ref` de skill (`<cofre>/<ref>/SKILL.md`) e de subprocesso.
Onde: `internal/cli` e `internal/dag`.
Como interfere: G01 aparece antes da execução.
Plano: 1. Resolver o cofre. 2. Verificar arquivos. 3. Listar faltas. 4. Teste.

### M02 • Gate de build e de props para peças `.tsx`

Qual é a melhoria: script que roda `tsc --noEmit` e compara props exportadas v1 e v2.
Onde: nó novo antes do n04 promover.
Como interfere: v2 só entra se compila e preserva contrato.
Plano: 1. Escrever o comparador. 2. Gate. 3. Teste com peça existente.

### M03 • Nota objetiva por critério

Qual é a melhoria: `output.schema` JSON com 6 critérios de 0 a 10 e campo de evidência (arquivo de still).
Onde: n02 e n05.
Como interfere: notas Antes/Depois comparáveis.
Plano: 1. Definir schema. 2. `output.schema` nos nós. 3. Gate de média.

## 4. Hipóteses a verificar

- H1: com o `ref` corrigido, o `claude -p` sem ferramentas gera `audit_queue` coerente. Prova: executar só o n01.
- H2: `docs/reports/2026-11-30_REPORT_MOTION_AUDIT.md` veio de execução manual, não deste DAG. Prova: `git log --follow` do arquivo.
- H3: stills de prova cabem em `docs/motion-style/scratch/` com `.gitignore`. Prova: `git check-ignore -v`.

Verificado e sem gap: `legoloop validate` aprova o DAG; as 4 `upstream_signatures` existem; `catalog.json` existe (`context_in` do n01 passa na proveniência); `status: pending` honesto; encadeamento de `context_in`/`context_out` entre nós fecha.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `ref` sem `skills/` não resolve | `pipeline.dag.json`; `prompt.go:127` |
| G02 | CRÍTICO | Skill sem ferramentas para web, stills e build | `backends.go:184`; `SKILL.md` |
| G03 | ALTO | 6 nós com a mesma SKILL e sem instrução da etapa | `prompt.go:24` |
| G04 | ALTO | n04 sobrescreve peça sem build nem props | `pipeline.dag.json` n04 |
| G05 | MÉDIO | Anticorpos sem gate; variáveis e validação mal documentadas | `anticorpos.json`; `SKILL.md` |
| G06 | BAIXO | Triagem sem comandos por etapa | `triagem.json` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 1 • BAIXO 1 • Melhorias 3.
