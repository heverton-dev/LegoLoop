# Análise • processo `legoloop-dissecar`
Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-dissecar/` (`pipeline.dag.json` v2.2.0 com 6 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json` nem `README.md`.
- `skills/legoloop-dissecar/SKILL.md` e `comandos/legoloop-legoloop-dissecar.md`.
- Depências do DAG: `docs/routes/2026-11-10_ROUTE_DISSECAR.json` e `docs/specs/2026-11-10_SPEC_DISSECAR.md` (existem).
- Código: `internal/orchestrix/unit_run.go`, `unit.go` (`buildUnitPrompt`, `allowedWrites`, `checkBoundary`, `appendContext`), `prompt.go` (`resolveInput`), `internal/runner/runner.go`, `isolated.go`, `token_budget.go`, `internal/dag/types.go`, `internal/cli/cli.go`, `dissecar.go`, `internal/dissecar/dissecar.go`, `extrator.go`.

Comandos executados (só leitura):
- `legoloop validate processos/legoloop-dissecar/pipeline.dag.json` → `✓ legoloop-dissecar v2.2.0 — 6 nós válidos, sem ciclos` (6 camadas, uma por nó).
- `legoloop dissecar internal/triagem` → `parametro --target e obrigatorio`.
- `legoloop dissecar --target internal/triagem` → `Nos AST: 119` e `Syscalls: 19`.
- `sha256sum docs/routes/2026-11-10_ROUTE_DISSECAR.json` → `4100d4d6d433e4a2d3ce...`.
- `legoloop triagem --json legoloop-dissecar` → roteia (deterministica); este processo não sofre a colisão de triagem.

Limite: não executei o DAG (6 chamadas de LLM em worktree git). Efeitos de execução estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Seis nós `unit_no` em fila (`n01_resolver_alvo` → `n02_extrair_ast_metricas` → `n03_auditar_governanca` → `n04_sintetizar_dag_reverso` → `n05_sintetizar_triade_motion` → `n06_compilar_relatorio_final`). Todos têm `execution.mode: isolated`, `timeout_sec` de 30 a 45, gate `file_exists(...)`, `context_in: []` e `inputs` do tipo `var.alvo` ou `file('x.json')`. Nenhum tem `command`, `prompt` nem `ref`. O nome do nó repete o id e o `spec_ref` também.

Existe uma ferramenta real, `legoloop dissecar --target <dir>` (`internal/cli/dissecar.go`), que o DAG não usa.

```mermaid
flowchart LR
  A[n01 alvo] --> B[n02 AST] --> C[n03 governança] --> D[n04 DAG reverso] --> E[n05 motion] --> F[n06 relatório]
```

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O LLM recebe um ticket genérico, sem a tarefa e sem o alvo
O gap encontrado: nos nós `unit_no`, o prompt vem de `buildUnitPrompt`. Ele usa `spec_ref`, `test_seam`, `command`, `gate` e `context_in`. O DAG não tem nenhum desses com conteúdo (exceto o `gate`). O campo `inputs` não entra nesse prompt.
Onde está: `pipeline.dag.json:11-43` (n01) e os outros 5 nós; `internal/orchestrix/unit.go:77-105,124-147`; `internal/orchestrix/prompt.go:36,143-150`.
Evidência real:
- `unit.go:82-84`: só imprime `Critério de aceitação: <spec_ref>`; aqui `spec_ref` = `n01_resolver_alvo`, um rotulo igual ao id.
- `unit.go:94-98` injeta "Higiene de Código (lauren-unslop-ship)" e "gofmt", texto de edição de código Go, sem relação com dissecção.
- `grep -rn '\.Inputs' internal --include=*.go` (sem testes) acha `mcp_client.go:289`, `prompt.go:36` (nó `skill`) e `subloop.go:141`. O caminho de `unit_no` não lê `inputs`. Logo `var.alvo` e `file('target_resolved.json')` nunca chegam ao modelo.
Como interfere no resultado final: o modelo não sabe qual alvo dissecar, nem o que é "resolver alvo". Ele inventa os 6 arquivos só para passar o gate `file_exists`. A dissecção é fictícia.
Como eliminar, passo a passo:
1. Dar a cada nó um `command` determinístico (G04) ou, se continuar `unit_no`, um campo de instrução. Se não existir campo de instrução em `dag.Node`, trocar o tipo para `skill` com `prompt` (nó `skill` lê `inputs`).
2. Se `unit_no` ficar, fazer `buildUnitPrompt` chamar `appendInputs` (`prompt.go`) para `n.Inputs`.
3. Teste em `internal/orchestrix/unit_test.go`: o prompt de um nó com `inputs.alvo: var.alvo` contém o valor. `go test ./internal/orchestrix -run Unit`.
4. Verificação: `legoloop validate` e leitura do prompt gerado em modo dry-run.

### G02 • CRÍTICO • Os arquivos do nó anterior não entram no ambiente do nó seguinte
O gap encontrado: o nó isolado só enxerga `HEAD` do git mais o que o `context_in` injeta. O `context_in` de todos os nós é `[]`.
Onde está: `pipeline.dag.json` (campo `context_in` dos 6 nós); `internal/runner/isolated.go:21-31,73-81,229-246`.
Evidência real: `prepareIsolation` cria `git worktree add --detach <tmp> HEAD` e chama `injectContextIn(workdir, isoDir, n.ContextIn)`. Com a lista vazia nada é copiado. `target_resolved.json` (n01) é promovido ao workspace principal, mas o n02 abre um worktree novo de `HEAD`, sem esse arquivo. O mesmo vale para `ast_metrics.json`, `governance_audit.json`, `dag.json` e `motion_graph.json`.
Como interfere no resultado final: cada nó trabalha sem o resultado do anterior. A cadeia n01→n06 não transporta dados.
Como eliminar, passo a passo:
1. Preencher `context_in` de cada nó com os arquivos que ele lê (ex.: n02 `["target_resolved.json"]`, n03 `["ast_metrics.json"]`, n04 `["ast_metrics.json","governance_audit.json"]`, n05 `["dag.json","governance_audit.json"]`, n06 `["motion_graph.json","governance_audit.json"]`).
2. Rodar `legoloop validate`, que verifica proveniência (`provenance.go:75`).
3. Teste: executor fake confere que o arquivo do nó anterior existe no `workdir` do nó seguinte.

### G03 • CRÍTICO • O n05 e o n06 exigem arquivos que o limite de escrita proíbe e que o motor não promove
O gap encontrado: o gate do n05 exige `anatomia.html` e `anatomia.svg`. O do n06 exige `ANATOMIA.md`. Esses arquivos não estão em `context_out`, que é a lista de escrita permitida do `unit_no`.
Onde está: `pipeline.dag.json:170-178` (n05) e `208-216` (n06); `internal/orchestrix/unit.go:15-22,42-64`; `internal/runner/runner.go` (`postExecAndPromote`).
Evidência real:
- `allowedWrites` devolve `ContextOut` (+ `test_seam.file`). N05 lista só `motion_graph.json`; n06 só `ficha_anatomica.json`.
- `checkBoundary` (`unit.go:60-62`) devolve `write_boundary: %q fora das saídas permitidas` para qualquer outro arquivo alterado, sob `write_boundary: strict`.
- `promoteArtifact` copia só `output.artifact` (um arquivo) para o workspace principal. Por isso `anatomia.html`, `anatomia.svg` e `ANATOMIA.md` não chegam ao repositório mesmo se forem criados.
- A SKILL declara `artifact: ANATOMIA.md` no cabeçalho, mas o DAG promove `ficha_anatomica.json`.
Como interfere no resultado final: os nós 5 e 6 falham no limite de escrita ou no gate; a tríade de motion e o relatório principal (o que o usuário quer ler) não são entregues.
Como eliminar, passo a passo:
1. Acrescentar `anatomia.html`, `anatomia.svg` ao `context_out` do n05 e `ANATOMIA.md` ao `context_out` do n06.
2. Fazer o runner promover todos os arquivos de `context_out` (ver `analise_legoloop-planejamento.md` G02) ou criar um nó final `publicar` que declare cada um.
3. Alinhar `artifact:` da SKILL com o DAG.
4. Teste: DAG de 1 nó `unit_no` com 3 saídas; esperar os 3 no principal.

### G04 • ALTO • A ferramenta determinística de dissecção existe e o DAG usa LLM no lugar
O gap encontrado: `legoloop dissecar --target <dir>` extrai AST, imports e DAG reverso por código. Os nós n02, n03 e n04 pedem o mesmo a um modelo.
Onde está: `internal/cli/dissecar.go:36-71`; `internal/dissecar/extrator.go:12-70,92`; `pipeline.dag.json` nós n02 a n04.
Evidência real: `legoloop dissecar --target internal/triagem` → `Nos AST: 119`, `Syscalls: 19`. A SKILL, seção 4: "Evidências Reais: todas as métricas de AST e auditoria devem ser extraídas por análise real de arquivos". O gate dos nós é só `file_exists('ast_metrics.json')`.
Como interfere no resultado final: números de AST e complexidade podem ser alucinação de modelo e ainda passar o gate. Isso viola a regra do próprio SKILL.
Como eliminar, passo a passo:
1. n02 vira `script`: `legoloop dissecar --target ${ALVO} --json` com artefato `ast_metrics.json` e gate `schema_valid('schemas/ast_metrics.v1.json','ast_metrics.json')`.
2. n04 vira `script` sobre `ReverseDAG` do mesmo resultado.
3. Deixar o LLM só onde há julgamento (n03 governança, n06 texto) e fazer o gate conferir citações reais (`cites_exist`).
4. Verificação: `legoloop validate` e teste com alvo `internal/triagem` esperando `119` nós.

### G05 • ALTO • A ferramenta `dissecar` é menor do que a SKILL promete e a ajuda diverge do uso
O gap encontrado: a SKILL promete complexidade ciclomática, contagem de linhas e dependências. A ferramenta só lista nomes de `func` e `type` e imports de arquivos Go. A ajuda mostra `dissecar <alvo>` e o comando exige `--target`.
Onde está: `skills/legoloop-dissecar/SKILL.md` passo 2; `internal/dissecar/extrator.go:12-70`; `internal/cli/cli.go:105,257-263`; `internal/cli/dissecar.go:36-45`.
Evidência real: `legoloop dissecar internal/triagem` → `parametro --target e obrigatorio`. A linha 105 da ajuda diz `dissecar   <alvo> [opções]`. `ExtractAST` varre só `.go` (`filepath.Ext(path) == ".go"`). O comentário de `ExtractSyscalls` diz "simula extração de chamadas de sistema ou imports". Existe `splitPositional` (`cli.go:272`) que não é usado aqui.
Como interfere no resultado final: o alvo não-Go (TypeScript, Python, Peça com SKILL) não é dissecado; as métricas prometidas não existem; quem segue a ajuda recebe erro.
Como eliminar, passo a passo:
1. `cmdDissecar` usar `splitPositional` e aceitar `dissecar <alvo>`.
2. Implementar linhas e complexidade ciclomática em `internal/dissecar` (`go/ast` já em uso) e dependências entre pacotes.
3. Registrar o limite de linguagens no SKILL, ou adicionar extratores por extensão.
4. Teste: `dissecar internal/triagem` devolve exit 0. `go test ./internal/cli ./internal/dissecar`.

### G06 • ALTO • Timeouts de 30 a 45 s e `limits` que o motor não lê
O gap encontrado: cada nó `unit_no` com LLM tem `timeout_sec` de 30 ou 45. O bloco `limits` (`max_duration_sec: 180`, `max_completion_tokens: 600`) não muda isso.
Onde está: `pipeline.dag.json:14,51,88,125,163,201` (timeouts) e `:30-34` (limits); `internal/dag/types.go:164,170`; `internal/runner/token_budget.go:111-133`.
Evidência real: `Limits` é `map[string]any` (`types.go:170`). O orçamento real é `TokenBudget` (`token_budget`, `types.go:164`) e `enforceTokenBudget` só lê `parseMaxPromptTokens(n.TokenBudget)`. Nenhum nó define `token_budget`, então o teto de 600 tokens não existe. `nodeContext` aplica `timeout_sec`; 30 s inclui criar `git worktree` do repositório inteiro (`isolated.go:73-81`) e outro `RunInWorktree` (`unit_run.go:97`) antes da chamada ao modelo.
Como interfere no resultado final: o nó pode estourar o prazo antes de o modelo responder. Quando não estoura, não há limite real de saída.
Como eliminar, passo a passo:
1. Ajustar `timeout_sec` para 300 nos nós com LLM e 60 nos `script`.
2. Trocar `limits.max_*` por `token_budget: {max_prompt_tokens, max_completion_tokens}`.
3. Teste de contrato: todo nó `unit_no` tem `timeout_sec >= 120`.
4. Verificação: medir uma execução com `time`.

### G07 • MÉDIO • Gates só verificam existência de arquivo
O gap encontrado: nenhum gate confere conteúdo.
Onde está: `pipeline.dag.json:22,59,96,134,172,210`.
Evidência real: todos usam `file_exists(...)` (`&&` em n05 e n06). `verification.exit_code: 0` não é lido pelo runner. Não há `output.schema` nem `schema_valid`, `has_pattern` ou `cites_exist`, builtins que existem em `internal/gate/builtins.go:37-48`.
Como interfere no resultado final: um arquivo vazio ou `{}` passa em todos os nós.
Como eliminar, passo a passo: 1. Escrever schemas para os 6 JSON. 2. `output.schema` e `schema_valid` em cada nó. 3. `has_pattern('ANATOMIA.md','^# ')` no n06. 4. Teste com `{}`.

### G08 • MÉDIO • `upstream_signatures` com hash zero; campos de rollback sem efeito
O gap encontrado: a ROUTE referenciada tem `sha256` composto de zeros. `rollback_strategy: stash_changes` e `rollback_on_failure: abort_processo` são textos copiados do gerador.
Onde está: `pipeline.dag.json:241-246` e `235-240`.
Evidência real: `sha256sum docs/routes/2026-11-10_ROUTE_DISSECAR.json` → `4100d4d6...`, e não `0000...0000`. `grep -rn 'stash_changes\|abort_processo' internal --include=*.go` (sem testes) acha só o gerador `plangen/route.go:19,276` e `plan_md.go:51`. Os outros DAGs usam `abort_and_pause`.
Como interfere no resultado final: a trava de assinatura do upstream não detecta mudança na ROUTE; a política de rollback declarada não ocorre.
Como eliminar, passo a passo: 1. Gravar o hash real da ROUTE. 2. Usar `rollback_on_failure: abort_and_pause`. 3. Teste que recalcula o hash. `sha256sum docs/routes/2026-11-10_ROUTE_DISSECAR.json`.

### G09 • MÉDIO • Anticorpos de outro domínio; SKILL cita arquivo que não existe; comandos inexistentes
O gap encontrado: os 3 anticorpos tratam do gerador de diagramas; a SKILL aponta `processo.dag.json`; a triagem lista 6 slash commands sem arquivo.
Onde está: `processos/legoloop-dissecar/anticorpos.json`; `skills/legoloop-dissecar/SKILL.md` (linha "Referência"); `triagem.json`.
Evidência real: `pacote: legoloop-diagram-design/node-specific-description`, `.../io-clean-names-no-ellipsis`, `.../ban-meta-generator-sections`. `ls processos/legoloop-dissecar` → `pipeline.dag.json` (não `processo.dag.json`). `ls skills/legoloop-dissecar/comandos` → só `legoloop-legoloop-dissecar.md`. `memoria_execucao.json` não tem `schema_version` nem `sessoes`.
Como interfere no resultado final: os anticorpos injetados não ajudam a dissecção; quem segue a referência da SKILL não acha o arquivo.
Como eliminar, passo a passo: 1. Mover os 3 anticorpos para `legoloop-diagram-design`. 2. Registrar anticorpos de G01-G03. 3. Corrigir a referência da SKILL. 4. Migrar a memória para `memoria_execucao.v1`.

### G10 • MÉDIO • Nenhum teste executa este DAG
O gap encontrado: há teste do handler do Studio e do pacote `internal/dissecar`, mas nenhum roda o DAG.
Onde está: `internal/studio/dissecar_handler_test.go`, `internal/cli/dissecar_test.go`, `internal/dissecar/dissecar_test.go`.
Evidência real: `grep -rln dissecar internal cmd --include=*_test.go` lista esses arquivos; nenhum lê `processos/legoloop-dissecar/pipeline.dag.json`.
Como interfere no resultado final: G01-G03 passam no CI.
Como eliminar, passo a passo: 1. Teste com executor fake que roda os 6 nós e confere arquivos e `write_boundary`. 2. `go test ./internal/orchestrix ./internal/cli`.

### G11 • BAIXO • DAG sem `id`; nomes de nó e `spec_ref` iguais ao id
O gap encontrado: cabeçalho sem `id` e `name` de nó igual ao id.
Onde está: `pipeline.dag.json:2-5` e cada nó.
Evidência real: `"name": "n01_resolver_alvo"` repete o id. A SKILL repete o id como nome na tabela. `spec_ref` aponta o próprio id e não um AC real da SPEC `2026-11-10_SPEC_DISSECAR.md`.
Como interfere no resultado final: rastreio fraco entre nó e critério de aceitação.
Como eliminar, passo a passo: 1. `id` no DAG. 2. `name` descritivo. 3. `spec_ref` com o AC da SPEC.

## 3. Melhorias e sugestões

### M01 • Pipeline híbrido: ferramenta primeiro, modelo depois
Qual é a melhoria/sugestão: n01, n02 e n04 como `script` do `legoloop dissecar --json`; modelo só para governança e texto.
Onde deve ser implementada: `pipeline.dag.json` e `internal/dissecar`.
Como vai interferir no resultado final: números reais, custo menor e execução em segundos.
Plano passo a passo: 1. Estender o `Result` com linhas, complexidade e dependências. 2. Nós `script`. 3. Schemas.

### M02 • `anatomia.svg` e `anatomia.html` gerados por código
Qual é a melhoria/sugestão: gerar a tríade de motion por template a partir de `dag.json`.
Onde deve ser implementada: `internal/dissecar` (novo `motion.go`).
Como vai interferir no resultado final: saída determinística e testável.
Plano passo a passo: 1. Template. 2. Função `RenderMotion`. 3. Teste de golden file.

### M03 • Suporte a outras linguagens
Qual é a melhoria/sugestão: extratores para TypeScript e Python, por extensão.
Onde deve ser implementada: `internal/dissecar/extrator.go`.
Como vai interferir no resultado final: o processo dissecaria Peças e apps que não são Go.
Plano passo a passo: 1. Interface `Extrator`. 2. Um por linguagem. 3. Teste com fixtures.

## 4. Hipóteses a verificar

H1 • O n01 estoura os 30 s por causa do `git worktree add` do repositório inteiro. Provar: executar o n01 com executor fake e medir o tempo do `prepareIsolation`.
H2 • `unit_no` num alvo fora do repositório (`var.alvo` absoluto) é recusado pelo path jail (`ValidatePath`). Provar: `legoloop dissecar --target C:\\outro\\dir`.
H3 • Sem `command`, o `unit_no` pode falhar por não editar nada (`Não encerre sem editar`). Provar: executar um nó com harness fake.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | LLM sem tarefa e sem alvo | `unit.go:77`, `pipeline.dag.json:11` |
| G02 | CRÍTICO | Saída do nó anterior não entra no seguinte | `isolated.go:21`, `context_in: []` |
| G03 | CRÍTICO | n05/n06 exigem arquivos fora do limite de escrita | `unit.go:15`, `pipeline.dag.json:172,210` |
| G04 | ALTO | Ferramenta determinística ignorada | `internal/cli/dissecar.go` |
| G05 | ALTO | Ferramenta menor que a SKILL; `--target` obrigatório | `extrator.go`, `cli.go:105` |
| G06 | ALTO | Timeouts de 30-45 s; `limits` morto | `pipeline.dag.json:14` |
| G07 | MÉDIO | Gates só de existência | `pipeline.dag.json:22` |
| G08 | MÉDIO | Hash zero; rollback sem efeito | `pipeline.dag.json:241` |
| G09 | MÉDIO | Anticorpos de outro domínio; referências quebradas | `anticorpos.json`, `SKILL.md` |
| G10 | MÉDIO | Nenhum teste executa o DAG | `internal/studio/dissecar_handler_test.go` |
| G11 | BAIXO | DAG sem `id`; `spec_ref` vazio de sentido | `pipeline.dag.json:2` |

Contagem: CRÍTICO 3 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3 (M01-M03).
