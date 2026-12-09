# Análise • processo `legoloop-addy-osmani`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-addy-osmani/`: `pipeline.dag.json` (450 linhas, 7 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-addy-osmani/SKILL.md`, `comandos/legoloop-legoloop-addy-osmani.md`.
- A skill referenciada pelos nós: `~/.aidd/canonical/skills/aidd-osmani/SKILL.md` (19.807 bytes; seções 0 a 7, playbooks A a L).
- Motor: `internal/orchestrix/prompt.go` (`buildPrompt`, `appendContextIn`), `orchestrix.go` (`runSkill`), `backends.go` (`callClaude`), `internal/dag/provenance.go`, `internal/runner/artefatos_vars.go`, `retry.go`, `token_budget.go`, `internal/artefato/trace.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-addy-osmani/pipeline.dag.json` → `✓ Processo de Web Performance & Engenharia Addy Osmani (8 Sub-Processos) v1.0.0 — 7 nós válidos, sem ciclos`.
- `ls ~/.aidd/canonical/skills/aidd-osmani/SKILL.md` → existe; `cmp` Cofre × repositório da `legoloop-addy-osmani` → IGUAL (verificações passaram).
- `printf 'a' | sha256sum`, `printf '' | sha256sum`, `printf '3' | sha256sum` → `ca978112ca1bbdca…`, `e3b0c44298fc1c14…`, `4e07408562bedb8b…` (os três hashes do DAG).
- `ls docs/routes | grep -i osmani`, `ls docs/specs | grep -i osmani` → vazio.
- `ls processos/legoloop-addy-osmani/processo.dag.json` → não existe.
- `grep -rn "commit_on_node_pass\|checkpoint_commit" internal --include=*.go` (sem testes) → 0 linhas.

Limite honesto: não executei o processo (7 chamadas de modelo). G01 vem de leitura do código ("por código") e está na H1.

## 1. Como o processo funciona hoje (resumo)

Sete nós `type: skill`, todos com `ref: skills/aidd-osmani`, em cadeia linear.

- 1 alinhar → `docs/intents/${DATA}_INTENT_${TEMA}.md` (lê `docs/specs/`).
- 2 especificar → `docs/specs/${DATA}_SPEC_${TEMA}.md`.
- 3 planejar → `docs/plans/${DATA}_PLAN_${TEMA}.md`.
- 4 construir TDD → `docs/reports/TDD_REPORT.md`.
- 5 runtime/Web Vitals → `docs/reports/PERF_REPORT.md`.
- 6 review/hardening → `docs/reports/CODE_REVIEW.md`.
- 7 observabilidade/ship → `docs/reports/SHIP_REPORT.md`.

Por código (`prompt.go:30-39`), cada nó envia ao modelo o `SKILL.md` inteiro de `aidd-osmani` mais o `context_in` e os `inputs`; o modelo roda sem ferramentas (`backends.go:178-184`) e o motor grava o texto no artefato.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `context_in: ["docs/specs/"]` é uma pasta; a provência a trata como "arquivo fantasma" e o runner recusa a partida

O gap encontrado: o nó 1 declara como entrada a pasta `docs/specs/`. A validação de provência só aceita arquivo.

Onde está: `pipeline.dag.json:33-35`; `internal/dag/provenance.go:21-28, 36-39`; `internal/runner/runner.go:129`.

Evidência real:
- `provenance.go:38-39`: `return err == nil && !st.IsDir()` (diretório não conta como existente).
- `provenance.go:23-26`: sem arquivo e sem nó ancestral que produza o caminho, devolve `dag: nó %q exige %q em context_in, mas o arquivo não é gerado por nenhum nó ancestral nem existe no repositório (arquivo fantasma)`. O nó 1 não tem ancestral.
- `runner.go:129`: `d.ValidateProvenance(opts.Workdir)` roda antes de executar qualquer nó. O `legoloop validate` não chama essa checagem (a saída acima deu ✓).

Como interfere no resultado final: `legoloop exec legoloop-addy-osmani` falha na partida, antes do nó 1. O `validate` verde dá falsa segurança.

Como eliminar, passo a passo:
1. Trocar `docs/specs/` por um arquivo (por exemplo `docs/specs/${DATA}_SPEC_${TEMA}.md`) ou por `inputs: {"requisitos": "var.requisitos"}` com o texto do pedido.
2. Fazer `legoloop validate` chamar `ValidateProvenance` (método já existe) para pegar o erro cedo.
3. Teste Go: DAG com `context_in` de diretório deve falhar no `validate`.
4. Verificar: `legoloop validate processos/legoloop-addy-osmani/pipeline.dag.json` passa a falhar enquanto o defeito existir, e passa depois da correção.

### G02 • CRÍTICO • Os nós 4 a 7 fingem executar TDD, medição de Web Vitals, hardening e ship com um modelo sem ferramentas e sem o código-alvo

O gap encontrado: "Construção TDD", "Runtime Real & Web Vitals", "Auditoria OWASP" e "Observabilidade & Ship" são nós `skill`. O modelo não escreve código, não roda teste, não abre navegador e não recebe código nenhum como entrada. O `verification.command: go test -count=1 ./...` não é executado.

Onde está: `pipeline.dag.json:213-260` (nó 4), `:272-319` (nó 5), `:331-378` (nó 6), `:390-437` (nó 7); `:80-82, 139-141, 198-200, 257-259, 316-318, 375-377, 434-436` (`verification.command`); `internal/orchestrix/backends.go:178-184`.

Evidência real:
- `backends.go:184`: `"--tools", ""`; `cwd` em `MkdirTemp` (`:178`).
- `grep -n "Verification" internal/orchestrix/*.go` (sem testes) → só `unit_retention.go:32-62` (campos `diagnostic*`); `verification.command` nunca é lido.
- `context_in` do nó 4 é o PLAN (`:204-206`); do nó 5 é `TDD_REPORT.md`; do nó 6 é `PERF_REPORT.md`. Nenhum nó lê fonte, URL ou métrica real.

Como interfere no resultado final: `TDD_REPORT.md` pode afirmar "Red-Green-Refactor concluído", `PERF_REPORT.md` pode trazer LCP e CLS inventados e `CODE_REVIEW.md` pode declarar "OWASP ok". O `SHIP_REPORT.md` final libera algo sem evidência. É o pior tipo de aprovação: bem escrita e falsa.

Como eliminar, passo a passo:
1. nó 4: trocar por `unit_no` (ferramentas de arquivo em worktree) com `command: ["go","test","-count=1","./..."]`, `test_seam` e `isolation.write_boundary: strict` (exige `--allow-unit-no`).
2. nó 5: `script` que roda `legoloop web-qa run --url ${URL}` ou Lighthouse e grava as métricas em JSON; o modelo só resume depois.
3. nó 6: `script` com `gosec`/`go vet`/`govulncheck` (ou os equivalentes do alvo) antes do julgamento do modelo; passar o resultado como `context_in`.
4. nó 7: gate exige `has_pattern(SHIP_REPORT.md,'APROVADO')` e a evidência dos nós 4 a 6.
5. Verificar: `legoloop exec ... --allow-scripts --allow-unit-no` e conferir que cada relatório cita saída de comando real.

### G03 • ALTO • Todos os nós recebem a mesma skill de 19,8 KB, sem dizer qual playbook aplicar, e nenhum nó recebe o pedido real

O gap encontrado: `aidd-osmani` traz 12 playbooks (A a L). O prompt de cada nó inclui tudo, mais o ID e o nome do artefato. O nome do nó não entra no prompt. O "tema" só existe como pedaço de nome de arquivo.

Onde está: `pipeline.dag.json:56, 115, 174, 233, 292, 351, 410` (`ref` igual); `prompt.go:30-39`; `~/.aidd/canonical/skills/aidd-osmani/SKILL.md:123-191`.

Evidência real: `grep -n '"ref"' pipeline.dag.json` → 7 linhas iguais. `prompt.go:30-32` só usa `n.ID`, `n.Output.Artifact`, `n.Output.Gate` e o texto da skill. Nenhum `inputs` do nó 1 descreve o escopo do trabalho; o `context_in` dele é a pasta de G01.

Como interfere no resultado final: o modelo precisa adivinhar playbook, escopo e tema pelo nome do arquivo. Duas execuções com o mesmo `TEMA` podem seguir playbooks diferentes.

Como eliminar, passo a passo:
1. Acrescentar `inputs: {"pedido": "var.pedido", "playbook": "CICLO COMPLETO, passo N"}` em cada nó.
2. Criar `skills/legoloop-addy-osmani/modelos/<nó>.md` com o formato de cada artefato e passar por `inputs: file(...)` (a pasta `modelos/` não entra sozinha: `prompt.go:127-137` só lê `SKILL.md`).
3. Declarar `pedido`, `DATA`, `TEMA` como variáveis obrigatórias.
4. Verificar: teste que monta o prompt de cada nó e confere que os 7 diferem e citam o pedido.

### G04 • ALTO • Gates só de existência; quatro relatórios com nome fixo sobrescrevem a execução anterior

O gap encontrado: os 7 gates são `file_exists('<artefato>')`. Os relatórios dos nós 4 a 7 se chamam `TDD_REPORT.md`, `PERF_REPORT.md`, `CODE_REVIEW.md`, `SHIP_REPORT.md`, sem data nem tema.

Onde está: `pipeline.dag.json:54, 113, 172, 231, 290, 349, 408` (gates); `:208, 230, 267, 289, 326, 348, 385, 407` (nomes fixos).

Evidência real: `pipeline.dag.json:230`: `"artifact": "docs/reports/TDD_REPORT.md"`. Os três primeiros usam `${DATA}_..._${TEMA}`, os quatro últimos não. A lei de datagem ISO do `AGENTS.md` para artefatos do ciclo vale para INTENT/SPEC/PLAN; os relatórios fixos escapam dela e se misturam entre temas.

Como interfere no resultado final: uma segunda execução com outro `TEMA` aprova o gate com o `TDD_REPORT.md` antigo ou o sobrescreve. O gate `file_exists` não diferencia.

Como eliminar, passo a passo:
1. Renomear para `docs/reports/${DATA}_TDD_REPORT_${TEMA}.md` (e os outros três).
2. Gates com conteúdo: `has_pattern(...,'^VEREDITO: (APROVADO|REPROVADO)')` e contagem mínima de seções.
3. Atualizar `context_in`/`context_out` e a SKILL.
4. Verificar: duas execuções com `TEMA` diferente deixam 2 conjuntos de arquivos.

### G05 • MÉDIO • `upstream_signatures` com hashes de "vazio", "a" e "3"; Spec e ROUTE inexistentes; `spec_ref` fora do formato

O gap encontrado: `intent` é o SHA-256 da string vazia, `spec` é o de `"a"`, `plan` é o de `"3"`. A ROUTE citada (`docs/routes/2026-11-07_ROUTE_OSMANI_PERF.json`) não existe e não há Spec deste processo. Os `spec_ref` são `AC-subprocesso-N-...`.

Onde está: `pipeline.dag.json:443-448`, `:66, 125, 184, 243, 302, 361, 420` (`spec_ref`); `internal/artefato/trace.go:25`.

Evidência real: `printf '' | sha256sum` → `e3b0c44298fc1c14…` (= `intent`); `printf 'a' | sha256sum` → `ca978112ca1bbdca…` (= `spec`); `printf '3' | sha256sum` → `4e07408562bedb8b…` (= `plan`). `ls docs/routes | grep -i osmani` e `ls docs/specs | grep -i osmani` → vazio. O regex de AC (`trace.go:25`) pede `AC-XX-N.N`.

Como interfere no resultado final: a assinatura de upstream é decoração e nada a verifica; o rastro Spec→DAG não existe.

Como eliminar, passo a passo:
1. Escrever `docs/specs/2026-12-08_SPEC_ADDY_OSMANI.md` com ACs `AC-AO-01.1`...
2. Gerar a ROUTE (`legoloop rota`) e gravar hashes reais, ou remover o bloco.
3. Ajustar os `spec_ref`.
4. Verificar: `go test ./internal/artefato`.

### G06 • MÉDIO • Promessas do DAG e da SKILL que o motor não cumpre: Stop-Gate humano, commit por nó, rollback, 3 tentativas

O gap encontrado: a SKILL exige "aprovação formal humana" antes de liberar; o DAG não tem `stop_gate`. O DAG declara `commit_on_node_pass: true`, `git_strategy: checkpoint_commit`, `rollback_strategy: git_reset` e `max_attempts: 3`.

Onde está: `SKILL.md:` seção 4 ("Stop-Gate Humano"); `pipeline.dag.json:19-24, 46-49, 57`.

Evidência real: `grep -c stop_gate pipeline.dag.json` → 0. `grep -rn "commit_on_node_pass\|checkpoint_commit\|git_reset" internal --include=*.go` (sem testes) → só geradores (`plangen`), nenhum uso no runner. A repetição é fixa em 2 (`retry.go:11`).

Como interfere no resultado final: o nó 7 "libera" sem aprovação humana. Se o commit automático fosse implementado como está declarado, violaria a regra do projeto (commit só por pedido do usuário).

Como eliminar, passo a passo:
1. Inserir `subprocesso-6b-aprovacao` (`stop_gate`) antes do nó 7.
2. Remover `commit_on_node_pass: true`/`checkpoint_commit` do DAG (a regra proibe commit sem pedido).
3. Remover ou implementar `max_attempts`/`rollback_strategy`.
4. Verificar: `grep -c stop_gate pipeline.dag.json` → 1.

### G07 • MÉDIO • Nomes e formatos inconsistentes

O gap encontrado: o nome do processo diz "8 Sub-Processos" e há 7 nós. O `id` é `addy-osmani`, a pasta é `legoloop-addy-osmani`, o `ANTICORPOS.md` cita `processo: addy-osmani`. `$schema` aponta para `dag.v1` e `schema_version` é 2. O nó 4 tem `nature: "skill"` (os outros usam `micro`). A SKILL cita `processos/legoloop-addy-osmani/processo.dag.json`, que não existe. Os nós se chamam `subprocesso-N-...` e são `type: skill`, não `subprocesso`.

Onde está: `pipeline.dag.json:2, 28-29, 228, 439`; `ANTICORPOS.md:3`; `SKILL.md:` linha "Referência".

Evidência real: saída do `validate` ("8 Sub-Processos ... 7 nós"); `ls processos/legoloop-addy-osmani/processo.dag.json` → `No such file`.

Como interfere no resultado final: ferramentas que cruzam por `id` (rastro, catálogo) ou por nome não fecham; o operador copia da SKILL um caminho inexistente.

Como eliminar, passo a passo:
1. Padronizar `id`/`name` para `legoloop-addy-osmani` e "7 subprocessos".
2. Corrigir a referência da SKILL para `pipeline.dag.json`.
3. `nature: micro` no nó 4; `$schema` v2.
4. Verificar: `legoloop validate` e `grep -rn processo.dag.json skills/legoloop-addy-osmani`.

### G08 • MÉDIO • Roteamento misto e dependente de combos do 9Router

O gap encontrado: os nós 2, 3, 5 e 7 usam `mode: auto` com combo `t-codigo-128k` (o nó 3 declara `combo: t-chat-128k` e `model: t-codigo-128k`); os nós 1, 4 e 6 usam `suggested`/`sonnet`. No modo `auto`, `routes` exige que o combo exista no inventário do 9Router; sem o 9Router, o nó falha.

Onde está: `pipeline.dag.json:117-122, 176-181, 294-299, 412-417`; `internal/orchestrix/orchestrix.go` (`routes`, ramo `ModeAuto`).

Evidência real: `orchestrix.go`: `if !ok || src != provider.SourceRouter { return nil, fmt.Errorf("combo %q não está no inventário (9Router offline?)", r.Combo) }`.

Como interfere no resultado final: o processo roda só com o 9Router no ar, sem aviso na partida; o nó 3 mistura dois combos.

Como eliminar, passo a passo:
1. Padronizar a rota por classe cognitiva (nano/micro/macro) e remover o combo duplo do nó 3.
2. Declarar o 9Router como requisito de pré-voo (`legoloop doctor`).
3. Verificar: `legoloop doctor --json` lista os combos usados.

### G09 • BAIXO • Triagem aponta comandos inexistentes; anticorpos vazios; memória sem uso

O gap encontrado: a triagem tem 7 `slash_command` (`/addy-osmani-subprocesso-N-...`); `comandos/` tem 1 arquivo (prefixo duplicado); `exec` não aceita `--etapa`. `anticorpos.json` tem listas vazias, `ANTICORPOS.md` `total_anticorpos: 0` e `memoria_execucao.json` sem sessão (`atualizado_em: 2026-11-14`).

Onde está: `triagem.json:22-80`; `ANTICORPOS.md:4`; `anticorpos.json:1-5`.

Evidência real: `grep -c slash_command triagem.json` → 7; `ls skills/legoloop-addy-osmani/comandos` → 1 arquivo.

Como interfere no resultado final: ruído; G01 a G04 sem barreira preventiva.

Como eliminar, passo a passo:
1. Registrar anticorpos de G01, G02 e G04.
2. Criar ou remover os slash commands.
3. Verificar: `grep -c pacote ANTICORPOS.md` > 0.

## 3. Melhorias e sugestões

### M01 • Validação de provência no `legoloop validate`

Qual é a melhoria/sugestão: o `validate` chama `ValidateProvenance` com a raiz do projeto.

Onde deve ser implementada: `internal/cli` (comando `validate`) e `internal/dag/provenance.go`.

Como vai interferir no resultado final: G01 e erros iguais em outros DAGs aparecem antes da execução.

Plano passo a passo:
1. Chamar a checagem após `dag.Parse`.
2. Rodar `validate` em todos os `processos/*/pipeline.dag.json` e listar os que quebram.
3. Corrigir os DAGs listados.

### M02 • Dividir a skill `aidd-osmani` por nó

Qual é a melhoria/sugestão: um recorte por playbook em `skills/legoloop-addy-osmani/modelos/` e injetar só o trecho do nó.

Onde deve ser implementada: `skills/legoloop-addy-osmani/` e `inputs` de cada nó.

Como vai interferir no resultado final: prompts menores (cada nó usa ~1/10 dos 19,8 KB), menos custo e saída previsível.

Plano passo a passo:
1. Extrair os playbooks C, E, F, G, K, L.
2. Referenciar por `inputs: file(...)`.
3. Teste dos 7 prompts (G03).

### M03 • Entrada única `pedido.md` com escopo, URL e repositório-alvo

Qual é a melhoria/sugestão: um arquivo de entrada (escopo, URL, caminho do código) que alimenta os nós 1, 4, 5 e 6.

Onde deve ser implementada: `pipeline.dag.json` (`context_in` do nó 1) e a SKILL.

Como vai interferir no resultado final: os relatórios passam a falar de um alvo real.

Plano passo a passo:
1. Definir o formato do `pedido.md`.
2. Declarar como entrada obrigatória.
3. Gate no nó 1: o INTENT cita o alvo do pedido.

## 4. Hipóteses a verificar

- H1 • `legoloop exec legoloop-addy-osmani` falha com `arquivo fantasma` para `docs/specs/`. Prova: `timeout 60s legoloop exec legoloop-addy-osmani --var DATA=2026-12-08 --var TEMA=t` numa cópia temporária do repositório e ler o erro.
- H2 • O prompt de 19,8 KB + contexto passa dos `token_budget.input_tokens` (4000 a 8000) declarados. Prova: medir `len(prompt)/4` com `buildPrompt` em teste e comparar; `runner/token_budget.go` estima só `inputs` e `context_in`, não a skill.
- H3 • O combo `t-codigo-128k` está no inventário local. Prova: `legoloop doctor --json`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `context_in` é pasta: arquivo fantasma na partida | `pipeline.dag.json`, `provenance.go` |
| G02 | CRÍTICO | Nós 4 a 7 fingem TDD, Web Vitals, hardening e ship | `pipeline.dag.json`, `backends.go` |
| G03 | ALTO | Mesma skill de 19,8 KB em todos; sem pedido real | `pipeline.dag.json`, `prompt.go` |
| G04 | ALTO | Gates de existência; relatórios com nome fixo | `pipeline.dag.json` |
| G05 | MÉDIO | Hashes de "", "a", "3"; Spec e ROUTE inexistentes | `pipeline.dag.json`, `trace.go` |
| G06 | MÉDIO | Stop-Gate, commit por nó, rollback e retry não cumpridos | `SKILL.md`, `pipeline.dag.json` |
| G07 | MÉDIO | Nomes e formatos inconsistentes | `pipeline.dag.json`, `SKILL.md` |
| G08 | MÉDIO | Roteamento misto dependente do 9Router | `pipeline.dag.json`, `orchestrix.go` |
| G09 | BAIXO | Triagem, anticorpos e memória | `triagem.json`, `ANTICORPOS.md` |

Contagem: CRÍTICO 2 • ALTO 2 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
