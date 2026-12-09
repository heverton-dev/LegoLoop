# Análise • processo `legoloop-web-qa`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-web-qa/`: `pipeline.dag.json` (12 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`.
- `skills/legoloop-web-qa/SKILL.md` e `comandos/legoloop-legoloop-web-qa.md`.
- `tools/webqa/webqa.mjs` (1024 linhas: ferramentas, preflight, `executeRun`, `writeConsolidatedReport`, `runToolCommandAsync`) e a listagem de `tools/webqa/`.
- `docs/specs/2026-11-15_SPEC_WEB_QA.md` (ACs), `docs/routes/2026-11-15_ROUTE_WEB_QA.json`, `docs/dags/2026-11-15_DAG_WEB_QA.json`.
- Motor: `internal/orchestrix/backends.go` (`runScript`, `expandArgs`, `resolveExecutable`), `prompt.go` (`resolveInput`), `internal/runner/runner.go` (`evalGate`), `retry.go`, `internal/dag/provenance.go`, `internal/plangen/route.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-web-qa/pipeline.dag.json` → `✓ legoloop-web-qa v1.1.0 — 12 nós válidos, sem ciclos` (camada 3 com 5 nós paralelos: n03..n07).
- `node tools/webqa/webqa.mjs preflight --json` → `"ok": true`, as 8 ferramentas `present`, `missing: []` (verificação passou).
- `which axe`, `which unlighthouse-ci`, `which lost-pixel` → não encontrados no PATH; `which node`, `which lychee`, `which obscura` → encontrados.
- `ls tools/webqa/node_modules/.bin` → contém `axe`, `lost-pixel`, `unlighthouse-ci`, `renderlint`, `playwright`.
- `sha256sum docs/routes/2026-11-15_ROUTE_WEB_QA.json` → `67bbac8d…b1b`.
- `cmp` Cofre × repositório da SKILL → IGUAL; `ls ~/.aidd/canonical/skills/{aidd-grill,aidd-linter-design,legoloop-fabricar}/SKILL.md` → existem.
- `ls .lostpixel lostpixel.config.*` na raiz → ausentes.

Limite honesto: não rodei o processo nem o `webqa run` (abre Chromium e servidor e gasta tokens). O que depende de execução está na seção 4.

## 1. Como o processo funciona hoje (resumo)

Doze nós, DAG v2.

- n01 `script` `node tools/webqa/webqa.mjs preflight --json`.
- n02 `script` `webqa.mjs discover --url var.target_url` → `scratch/webqa/routes_manifest.json`.
- Camada paralela (todos dependem do n02): n03 `lychee`, n04 `obscura fetch`, n05 `skill aidd-linter-design`, n06 `axe`, n07 `unlighthouse-ci`.
- n08 `lost-pixel` (depende do n04) → n09 `stop_gate` de baseline visual.
- n10 `script` `webqa.mjs run --url var.target_url --alvo var.alvo` → `docs/qa-web/RELATORIO_QA_WEB.{md,json}`.
- n11 `skill aidd-grill` (entrevista) → n12 `skill legoloop-fabricar` (`PACOTE_BUILD_SWARM.json`).

Por código, nó `script` roda SEM shell, com ambiente estéril, só com `--allow-scripts` (`backends.go:243-262`). Se o comando não gravar o artefato, o stdout vira o artefato (`backends.go:261-262`). Nó `skill` roda o modelo sem ferramentas (`backends.go:178-184`).

Quem chama: `legoloop exec legoloop-web-qa`. Há uma segunda porta, `legoloop web-qa preflight|run|corrigir` (`internal/cli/webqa.go`), que chama `webqa.mjs` direto, sem o DAG. Os relatórios existentes em `docs/qa-web/` vêm dessa porta.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • `var.target_url` e `var.alvo` vão literais para as ferramentas

O gap encontrado: 6 nós `script` passam `var.target_url` (ou `var.alvo`) no `command`. A resolução do prefixo `var.` só existe para `inputs` de nó `skill`. Nos argumentos de `script`, o motor só expande `$NOME` e `${NOME}`.

Onde está: `pipeline.dag.json` nós n02 (`--url var.target_url`), n03 (`lychee ... var.target_url`), n04 (`obscura ... fetch var.target_url`), n06 (`axe var.target_url --exit`), n07 (`unlighthouse-ci --site var.target_url`), n10 (`--url var.target_url --alvo var.alvo`); motor: `internal/orchestrix/backends.go:284-300` (`expandArgs`), `prompt.go:145` (`resolveInput`).

Evidência real:
- `grep -rn '"var\."' internal --include=*.go` (sem testes) → só `prompt.go:145` e `studio/compose.go:271` (ambos para `inputs`).
- `backends.go:287-296`: `os.Expand(a, func(k) ...)` troca apenas `$k`; a string `var.target_url` não tem `$` e sai intacta.

Como interfere no resultado final: `webqa.mjs discover --url var.target_url` tenta abrir a URL literal `var.target_url`; `lychee`, `axe`, `unlighthouse-ci` recebem o mesmo texto como alvo. Todas falham (ou auditam o host errado). O processo nunca passa do n02 com um alvo real.

Como eliminar, passo a passo:
1. Em todos os nós: trocar `var.target_url` por `${target_url}` e `var.alvo` por `${alvo}` (o motor usa `o.Vars` do `--var`).
2. Em `expandArgs`, tratar variável ausente ou vazia como erro (hoje cai em `os.Getenv` e vira `""`).
3. Teste Go: nó `script` com `${x}` e `--var x=...` chama o executável com o valor; sem a variável, recusa.
4. Verificar: `legoloop exec legoloop-web-qa --allow-scripts --var target_url=http://127.0.0.1:3000 --var alvo=teste` e conferir `scratch/webqa/routes_manifest.json` com a URL certa.

### G02 • CRÍTICO • `axe`, `unlighthouse-ci` e `lost-pixel` não estão no PATH; o preflight não revela isso

O gap encontrado: o DAG chama as três ferramentas por nome simples. O motor resolve com `exec.LookPath` no PATH do processo. As três existem só em `tools/webqa/node_modules/.bin`. O `webqa.mjs` sabe achar esse caminho; o motor Go não.

Onde está: `pipeline.dag.json` nós n06 (`axe`), n07 (`unlighthouse-ci`), n08 (`lost-pixel`); `backends.go:275-282` (`resolveExecutable`); `tools/webqa/webqa.mjs:76-86` (fallback para `node_modules/.bin`).

Evidência real:
- `which axe`, `which unlighthouse-ci`, `which lost-pixel` → `no ... in (PATH)`.
- `ls tools/webqa/node_modules/.bin` → `axe`, `lost-pixel`, `unlighthouse-ci` presentes.
- `node tools/webqa/webqa.mjs preflight --json` → `ok: true`, porque o preflight usa o fallback local.
- `backends.go:275-282`: só `exec.LookPath(name)` (exceto o caso `legoloop`).
- `ls lostpixel.config.* .lostpixel` na raiz → ausentes; o `lost-pixel` do n08, sem config, não tem o que rodar (o `webqa.mjs` cria uma pasta isolada com a config, `executeRun`).

Como interfere no resultado final: o n01 diz "tudo pronto", e os n6/n7/n8 falham com `executable file not found`. A cadeia pára no meio da camada paralela, depois de gastar o n03/n04.

Como eliminar, passo a passo:
1. Trocar os 3 nós por `node tools/webqa/webqa.mjs tool <nome> ...` (subcomando novo que usa o resolvedor do `.mjs`), ou chamar o `.cmd` por caminho relativo (`tools/webqa/node_modules/.bin/axe.cmd`).
2. Alternativa: acrescentar `tools/webqa/node_modules/.bin` ao PATH do `script` via `Orchestrix.ExtraEnv` (`spawnEnvCaptured` já aceita `extra`).
3. Fazer o preflight do n01 usar o mesmo mecanismo que o DAG usa.
4. Verificar: `legoloop exec ... --allow-scripts` até o n06 e conferir `scratch/webqa/axe.json`.

### G03 • CRÍTICO • O relatório do n10 vai para uma pasta diferente da que o gate confere

O gap encontrado: o DAG espera `docs/qa-web/RELATORIO_QA_WEB.md` e `.json`. O `webqa.mjs run` grava em `docs/qa-web/<data>_<alvo>/RELATORIO_QA_WEB.{json,md}`.

Onde está: `pipeline.dag.json` n10 (`output.artifact`, `context_out`, `gate`) e n11/n12 (`context_in`); `tools/webqa/webqa.mjs:287-298` (`writeConsolidatedReport`); `backends.go:261-262`.

Evidência real:
- `webqa.mjs:290`: `outDir = path.resolve(qaRoot, `${dateIso}_${safeAlvo}`)`.
- `docs/qa-web/` real: `2026-11-15_legoloop-studio`, `…-v2`… (pastas datadas); nenhum `docs/qa-web/RELATORIO_QA_WEB.md` solto na raiz.
- Gate do n10: `file_exists('docs/qa-web/RELATORIO_QA_WEB.md') && file_exists('docs/qa-web/RELATORIO_QA_WEB.json')`.
- Como o `.md` não existe, o motor grava o stdout do script no caminho do artefato (`backends.go:261-262`). O stdout é um JSON `{status, reportDir, jsonPath, mdPath}`, então o `.md` vira JSON. O `.json` continua inexistente.

Como interfere no resultado final: o gate do n10 falha (falta o `.json`) ou, se alguém criar o arquivo à mão, o n11 e o n12 leem um relatório que não é o desta execução.

Como eliminar, passo a passo:
1. Escolher um contrato: ou o DAG usa a pasta datada (`docs/qa-web/${DATA}_${alvo}/RELATORIO_QA_WEB.md`), ou o `webqa.mjs` ganha `--saida`.
2. Atualizar `artifact`, `context_out`, gate e os `context_in` de n11/n12 para o mesmo caminho (usa `${DATA}` e `${alvo}`).
3. Fazer o gate conferir o conteúdo (`has_pattern(...,'"status"')` no `.json`).
4. Verificar: rodar o n10 e `ls docs/qa-web/<data>_<alvo>/`.

### G04 • ALTO • O n10 refaz todas as auditorias que os n03..n08 já fizeram

O gap encontrado: `webqa.mjs run` executa o preflight, a descoberta e todas as auditorias (`runAllAudits`) e só então grava o relatório. Os nós n03..n08 geram arquivos em `scratch/webqa/` que o n10 não lê.

Onde está: `pipeline.dag.json` n10 (`command` e `context_in`); `tools/webqa/webqa.mjs:906-975` (`executeRun`).

Evidência real: `executeRun` chama `discoverAllRoutes` e `runAllAudits(targetUrl, routes, opts, {workDir, repoRoot})` (`webqa.mjs:950`) e usa o resultado dele, não `scratch/webqa/*.json`. O comando do n10 não recebe nenhum caminho dos arquivos de `context_in`.

Como interfere no resultado final: o custo dobra (Chromium, Lighthouse, lychee duas vezes). Pior: o relatório pode divergir dos nós anteriores (sites mudam entre as duas leituras), e `evaluation.exitCode` não zero faz o nó falhar e repetir (`retry.go:11`, 2 tentativas) — mais duas varreduras completas.

Como eliminar, passo a passo:
1. Criar `webqa.mjs consolidar --entrada scratch/webqa --saida docs/qa-web/...` que só lê os JSON dos nós e aplica `evaluateThresholds`.
2. Trocar o n10 por esse subcomando (código já existe em `buildReportMarkdown` e `evaluateThresholds`).
3. Ou, ao contrário, apagar n03..n08 e deixar o `run` como único nó (e documentar).
4. Verificar: o tempo de execução cai e o relatório cita os `scratch/webqa/*.json`.

### G05 • ALTO • n05 (renderlint) é um nó `skill`: não executa a ferramenta

O gap encontrado: o n05 é `type: skill` com `ref: skills/aidd-linter-design`, artefato `.json` e gate `exit_code == 0 && file_exists(...)`. Nó `skill` só gera texto; não roda `renderlint` nem lê a página.

Onde está: `pipeline.dag.json` n05; `backends.go:178-184` (`--tools ""`); `orchestrix.go` `buildSkillResult`.

Evidência real: o n05 tem `context_in: [routes_manifest.json]` (só a lista de rotas). O modelo não recebe o HTML nem o resultado do `renderlint`. `exit_code` de nó `skill` é 0 sempre que o texto é gravado.

Como interfere no resultado final: `renderlint_design.json` é um JSON inventado pelo modelo ("0 botões mortos") e o relatório afirma que o design foi auditado.

Como eliminar, passo a passo:
1. Trocar o n05 por `script`: `node tools/webqa/webqa.mjs renderlint --url ${target_url}` (o `.mjs` já sabe chamar `renderlint`).
2. Gate: `exit_code == 0 && has_pattern('scratch/webqa/renderlint_design.json','"tool"')`.
3. Se quiser julgamento do `aidd-linter-design`, acrescentar um nó `skill` DEPOIS, com o JSON real em `context_in`.
4. Verificar: o JSON do n05 tem os achados do `renderlint` e não texto livre.

### G06 • ALTO • Stop-Gate n09 não produz `baseline_aprovada.json`; n04 não usa o Playwright

O gap encontrado: dois contratos que o DAG declara e ninguém cumpre.
- n09 `stop_gate` declara `output.artifact: scratch/webqa/baseline_aprovada.json`. O nó `stop_gate` não grava nada: só o prompt do gate decide. O arquivo nunca existe.
- n04 se chama "obscura e playwright", mas o `command` só chama `obscura --allow-private-network fetch`; Playwright não aparece.

Onde está: `pipeline.dag.json` n09 e n04; `internal/orchestrix/orchestrix.go` (`Execute`, caso `TypeStopGate`: `return runner.Result{Model: "stop_gate/human"}`).

Evidência real: `orchestrix.go`: `case dag.TypeStopGate: // Barreira humana: o Execute não faz nada`. O `provenance.go` aceita o `context_in` do n10 porque o n09 o declara em `context_out`, sem conferir se foi criado.

Como interfere no resultado final: a aprovação humana da baseline fica sem registro (quem, quando). O n10 declara depender de um arquivo inexistente. O n04 audita só o `fetch` HTTP do Obscura, sem console nem navegação.

Como eliminar, passo a passo:
1. Após o `prompt(...)`, gravar `baseline_aprovada.json` com operador e horário (ação no runner para `stop_gate` com `output.artifact`).
2. Para o n04, trocar o `command` por `node tools/webqa/webqa.mjs playwright-obscura --url ${target_url}` (o `.mjs` tem `runPlaywrightAndAxeAudit`, `webqa.mjs:623`).
3. Verificar: `ls scratch/webqa/baseline_aprovada.json` após o gate.

### G07 • ALTO • n11 e n12 simulam entrevista e cadeia de governança com modelo sem ferramenta

O gap encontrado: n11 (`aidd-grill`, "entrevista socrática") e n12 (`legoloop-fabricar`, gera INTERVIEW→INTENT→SPEC→PLAN→ROUTE→DAG→SWARM) são nós `skill`. Entrevista exige resposta humana. A cadeia exige gravar 7 artefatos.

Onde está: `pipeline.dag.json` n11 (gate `word_count >= 50`) e n12 (gate `file_exists('docs/qa-web/PACOTE_BUILD_SWARM.json')`); `skills/legoloop-web-qa/SKILL.md:35, 92`.

Evidência real: `backends.go:178-184` (modelo sem ferramenta, sem humano). O n12 recebe 2 arquivos e devolve UM texto que o motor grava em `PACOTE_BUILD_SWARM.json`; o gate não valida que o texto é JSON.

Como interfere no resultado final: a "entrevista" é um monólogo de 50 palavras. O "pacote BUILD" pode ser texto qualquer e não cria INTENT, SPEC, PLAN, ROUTE nem DAG reais, que a SKILL diz serem obrigatórios.

Como eliminar, passo a passo:
1. n11: usar `stop_gate`/entrevista interativa real (`legoloop fabricar` já tem `fabricar_entrevista.go`) ou deixar o nó fora do DAG e acionar por `legoloop web-qa corrigir`.
2. n12: `script` `legoloop fabricar ... --json` que grava os artefatos datados; gate com schema JSON (`output.schema`) do pacote.
3. Verificar: `ls docs/*/` com os 7 artefatos e `legoloop validate` do DAG gerado.

### G08 • MÉDIO • `sha256` da ROUTE não confere e nada o verifica

O gap encontrado: `upstream_signatures.route.sha256` não é o hash do arquivo atual, e o motor não confere hash algum.

Onde está: `pipeline.dag.json:9-14`; `docs/routes/2026-11-15_ROUTE_WEB_QA.json`.

Evidência real: DAG: `f9b99436…010c46`. `sha256sum` do arquivo: `67bbac8d…b1b`. `grep -rn "sha256\|Sha256" internal/dag internal/runner internal/cli/exec.go` (sem testes) → 0 linhas.

Como interfere no resultado final: a assinatura upstream é decorativa; a ROUTE pode mudar sem que o DAG perceba.

Como eliminar, passo a passo:
1. Implementar a conferência no `legoloop validate` (`internal/dag`): recalcular o hash do `path` e comparar.
2. Atualizar o hash do DAG (ou regenerar o DAG a partir da ROUTE).
3. Verificar: `legoloop validate` deve falhar com hash trocado.

### G09 • MÉDIO • Campos de execução declarados e não honrados

O gap encontrado: `limits.max_output_tokens: 1200`, `rollback_strategy: stash_changes`, `execution_strategy.rollback_on_failure: abort_processo` e `max_parallel_workers: 4` não são lidos pelo runner.

Onde está: `pipeline.dag.json:15-20` e em todos os nós (`limits`, `rollback_strategy`).

Evidência real: `grep -rn "stash_changes\|abort_processo" internal --include=*.go` (sem testes) → só `internal/plangen/route.go:19,276` e `plan_md.go:51` (gerador do DAG, não o runner). A repetição é fixa em 2 (`retry.go:11`).

Como interfere no resultado final: o operador acredita em rollback por `stash` e limite de 1200 tokens; nenhum existe. Um nó `script` com falha não desfaz nada.

Como eliminar, passo a passo:
1. Ou implementar a leitura no runner, ou remover os campos do gerador `plangen` para não prometer o que não há.
2. Documentar o que o runner honra.
3. Verificar: teste do runner com `max_attempts`/rollback declarados.

### G10 • MÉDIO • Triagem e comandos divergem do que existe

O gap encontrado: `triagem.json` lista 12 slash commands e 12 flags `--etapa`; a pasta `comandos/` tem 1 arquivo (`legoloop-legoloop-web-qa.md`, prefixo duplicado). O comando real da CLI é `legoloop web-qa`, não `legoloop legoloop-web-qa`.

Onde está: `triagem.json:7-8` e `:32-130`; `skills/legoloop-web-qa/comandos/`.

Evidência real: `legoloop web-qa --help` → `Uso: legoloop web-qa <preflight|run|corrigir>`; `legoloop exec --help` → sem `--etapa`; `ls comandos` → 1 arquivo.

Como interfere no resultado final: a triagem encaminha o pedido a comandos inexistentes. As duas portas (CLI e DAG) divergem em contrato (G03, G04).

Como eliminar, passo a passo:
1. Ajustar `comandos_cli` da triagem para `legoloop web-qa` e `legoloop exec legoloop-web-qa`.
2. Remover os `slash_command`/`flag_cli` sem arquivo ou criar os arquivos.
3. Teste: cada slash command da triagem tem arquivo em `comandos/`.

### G11 • MÉDIO • Anticorpos vazios; memória nunca atualizada; DAG duplicado em `docs/dags`

O gap encontrado: `ANTICORPOS.md` e `anticorpos.json` com zero regras; `memoria_execucao.json` sem sessão; a SKILL manda validar `docs/dags/2026-11-15_DAG_WEB_QA.json`, uma cópia do DAG real.

Onde está: `processos/legoloop-web-qa/ANTICORPOS.md:4`, `memoria_execucao.json:1-5`; `SKILL.md:14, 43, 71`.

Evidência real: `total_anticorpos: 0`; `atualizado_em: 2026-11-15T16:12:46Z`; diff normalizado entre os dois DAGs → 4 linhas (duas fontes de verdade).

Como interfere no resultado final: os erros desta análise (G01..G07) não têm barreira preventiva e não há retomada.

Como eliminar, passo a passo:
1. Registrar anticorpos: "nunca usar `var.` em `command`", "nunca chamar ferramenta fora do PATH", "nunca declarar artefato que o nó não grava".
2. Apontar a SKILL para `processos/legoloop-web-qa/pipeline.dag.json`.
3. Verificar: `grep -c pacote ANTICORPOS.md` > 0.

### G12 • BAIXO • `webqa.mjs` mudou depois do DAG; versão do processo não acompanha

O gap encontrado: o DAG tem `date: 2026-11-15` e `version 1.1.0`; `webqa.mjs` e `webqa.test.mjs` foram alterados em 2026-12-03.

Onde está: `pipeline.dag.json:6-7`; `tools/webqa/webqa.mjs` (mtime 2026-12-03 10:32).

Evidência real: `ls -la tools/webqa` → `webqa.mjs dez 3 10:32`; `git log -2 -- tools/webqa/webqa.mjs` → `70a83f9 chore: sincronizar 39 arquivos`.

Como interfere no resultado final: o DAG pode descrever um contrato do `.mjs` que já mudou.

Como eliminar, passo a passo:
1. Teste de contrato que roda `webqa.mjs <subcomando> --help` e compara com o `command` de cada nó.
2. Subir a versão do processo a cada mudança do `.mjs`.

### G13 • CRÍTICO • Os nós rodam em worktree do `HEAD` sem `node_modules`; o `webqa.mjs` não acha Playwright nem as ferramentas

O gap encontrado: os 12 nós têm `execution.mode: isolated`. O runner cria uma worktree git do `HEAD` para cada nó e injeta só os arquivos de `context_in`. `tools/webqa/node_modules` está no `.gitignore`, então não existe nessa worktree.

Onde está: `pipeline.dag.json` (`"execution": {"mode": "isolated"}` em todos os nós); `internal/runner/runner.go:340-345`; `internal/runner/isolated.go:81` (`git worktree add --detach ... HEAD`), `:229-246` (`injectContextIn`); `tools/webqa/webqa.mjs:76-86, 617` (`resolveExecutable` e `importLocalPackage` buscam `tools/webqa/node_modules` a partir do `cwd`).

Evidência real:
- `git check-ignore -v tools/webqa/node_modules` → `.gitignore:19:node_modules/`.
- `git ls-files tools/webqa` → só 4 arquivos: `package-lock.json`, `package.json`, `webqa.mjs`, `webqa.test.mjs`.
- `isolated.go:81`: `exec.CommandContext(cmdCtx, "git", "-C", workdir, "worktree", "add", "--detach", tmpDir, "HEAD")`. Se o `git worktree add` falhar, o runner cai em `createTempCopy` (`isolated.go:50`), que copia o workspace.
- `webqa.mjs:84`: `localBin = path.join(process.cwd(), 'tools', 'webqa', 'node_modules', '.bin', ...)`.

Como interfere no resultado final: dentro da worktree, `node tools/webqa/webqa.mjs preflight --json` (n01) não acha `playwright`, `renderlint`, `axe`, `unlighthouse-ci` nem `lost-pixel` e sai com exit 1. O processo para no primeiro nó, por código (confirmar em H5). Fora do DAG (`legoloop web-qa preflight`), o mesmo preflight passa, porque roda na raiz.

Como eliminar, passo a passo:
1. Marcar os nós `script` do web-qa como `execution.mode: inline` (rodam no workdir real, com `node_modules`).
2. Ou fazer o isolamento injetar `tools/webqa/node_modules` como dependência declarada (`isolation.mounts`) — hoje o motor não suporta.
3. Teste Go: nó isolado cujo `command` depende de pasta ignorada deve falhar na validação (`legoloop validate` cruzando `.gitignore`).
4. Verificar: `legoloop exec legoloop-web-qa --allow-scripts ...` passa do n01.

### G14 • ALTO • Só o `output.artifact` volta da worktree; o n10 perde o relatório e não inicia por causa do `baseline_aprovada.json`

O gap encontrado: depois do gate, o runner promove ao diretório principal apenas o arquivo de `output.artifact`. Todo o resto que o nó gravou na worktree some quando ela é removida. Além disso, `injectContextIn` exige que cada `context_in` exista no diretório principal antes de o nó começar.

Onde está: `internal/runner/runner.go:450-457`; `internal/runner/isolated.go:229-246, 298-316`; `pipeline.dag.json` n10 (`context_in` com `scratch/webqa/baseline_aprovada.json`; `context_out` com dois arquivos em `docs/qa-web/`).

Evidência real:
- `runner.go:450-457`: `promoteArtifact(workdir, r.opts.Workdir, n.Output.Artifact)` — um único arquivo.
- `isolated.go:241`: `copyPath(filepath.Join(srcWorkdir, clean), ...)`; `copyPath` começa com `os.Lstat(src)` (`isolated.go:248-251`) e devolve erro se o arquivo não existe; o chamador devolve `falha ao injetar context_in`.
- `scratch/webqa/baseline_aprovada.json` nunca é criado (G06: `stop_gate` não grava nada).

Como interfere no resultado final: o n10 não inicia (`falha ao injetar context_in`). Se iniciasse, o `RELATORIO_QA_WEB.json` e a pasta `docs/qa-web/<data>_<alvo>/` ficariam só na worktree e seriam descartados. O relatório, que é a razão do processo, não chega ao usuário.

Como eliminar, passo a passo:
1. Fazer o runner promover também todos os `context_out` do nó (e não só o artefato), com a mesma checagem de link (`checkNoLinksRoot`).
2. Corrigir o n09 para gravar `baseline_aprovada.json` (G06) ou retirar o arquivo do `context_in` do n10.
3. Teste do runner: nó isolado com dois `context_out`; ambos aparecem no workdir principal.
4. Verificar: `go test ./internal/runner -run Isolated` e uma execução real até o n10.

## 3. Melhorias e sugestões

### M01 • Teste de contrato DAG × `webqa.mjs`

Qual é a melhoria/sugestão: um teste que carrega o DAG e confere, para cada nó `script`, que o executável resolve no ambiente estéril, que não há `var.` em `command` e que o artefato declarado é o que o comando grava.

Onde deve ser implementada: `internal/artefato/webqa_contrato_test.go`.

Como vai interferir no resultado final: G01, G02, G03 viram falha de CI.

Plano passo a passo:
1. Carregar o DAG com `dag.Parse`.
2. Para cada `script`: `exec.LookPath` com o PATH estéril.
3. Falhar se `command` contém `var.`.

### M02 • Consolidar a porta CLI e a porta DAG

Qual é a melhoria/sugestão: `legoloop web-qa run` passa a chamar `legoloop exec legoloop-web-qa` com as variáveis, para existir um só caminho.

Onde deve ser implementada: `internal/cli/webqa.go`.

Como vai interferir no resultado final: um único contrato de artefatos e uma só fonte de relatórios.

Plano passo a passo:
1. Corrigir G01..G04.
2. Reescrever `runWebQA` para delegar ao runner.
3. Manter `corrigir` como atalho do n11.

### M03 • Pré-voo declarado no DAG

Qual é a melhoria/sugestão: bloco `requisitos` (node, lychee, obscura, Chromium do Playwright) com `deteccao` por plataforma, antes do n01.

Onde deve ser implementada: `pipeline.dag.json` + `internal/prevoo`.

Como vai interferir no resultado final: falha na partida, com a dica de instalação.

Plano passo a passo:
1. Declarar os requisitos.
2. Ligar ao `exec`.
3. Teste com ferramenta ausente.

### M04 • Limite de paralelismo da camada 3

Qual é a melhoria/sugestão: a camada com n03..n07 abre até 4 navegadores ao mesmo tempo; limitar por memória.

Onde deve ser implementada: `execution_strategy.max_parallel_workers` honrado em `runner` (`Workers`/`PesoMB`).

Como vai interferir no resultado final: evita falta de memória e falhas intermitentes.

Plano passo a passo:
1. Declarar `peso_mb` por nó.
2. Ligar `opts.Workers`.
3. Medir.

## 4. Hipóteses a verificar

- H1 • `axe`/`unlighthouse-ci`/`lost-pixel` falham com `executable file not found` no motor. Prova: `legoloop exec legoloop-web-qa --allow-scripts --var ...` em alvo local e ler o erro do n06.
- H2 • O `.md` do n10 vira JSON do stdout. Prova: rodar só o n10 e `head docs/qa-web/RELATORIO_QA_WEB.md`.
- H3 • `lychee` retorna exit != 0 com link quebrado e derruba o nó (por design); confirmar que a falha de auditoria deve mesmo parar o processo. Prova: alvo com link quebrado.
- H4 • O Playwright não está no n04. Prova: `grep -n playwright pipeline.dag.json` só na `description`/`name`.
- H5 • O n01 falha dentro da worktree isolada por falta de `node_modules` (G13). Prova: criar `git worktree add --detach <tmp> HEAD` fora do repositório, rodar `node tools/webqa/webqa.mjs preflight --json` ali com `timeout 60s` e ler `missing`; depois `git worktree remove --force <tmp>`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `var.` literal nos argumentos dos scripts | `pipeline.dag.json`, `backends.go` |
| G02 | CRÍTICO | `axe`, `unlighthouse-ci`, `lost-pixel` fora do PATH | `pipeline.dag.json`, `backends.go` |
| G03 | CRÍTICO | Relatório gravado fora do caminho do gate | `pipeline.dag.json`, `webqa.mjs` |
| G04 | ALTO | n10 refaz todas as auditorias | `pipeline.dag.json`, `webqa.mjs` |
| G05 | ALTO | n05 renderlint é `skill` sem ferramenta | `pipeline.dag.json` |
| G06 | ALTO | n09 não grava a aprovação; n04 sem Playwright | `pipeline.dag.json`, `orchestrix.go` |
| G07 | ALTO | n11/n12 simulam entrevista e cadeia | `pipeline.dag.json` |
| G08 | MÉDIO | `sha256` da ROUTE não confere nem é verificado | `pipeline.dag.json` |
| G09 | MÉDIO | Campos de execução não honrados | `pipeline.dag.json` |
| G10 | MÉDIO | Triagem e comandos divergentes | `triagem.json` |
| G11 | MÉDIO | Anticorpos vazios, memória parada, DAG duplicado | `ANTICORPOS.md`, `SKILL.md` |
| G12 | BAIXO | `webqa.mjs` mudou depois do DAG | `webqa.mjs` |
| G13 | CRÍTICO | Worktree isolada sem `node_modules`; ferramentas não resolvem | `pipeline.dag.json`, `isolated.go` |
| G14 | ALTO | Só o artefato volta da worktree; n10 não inicia | `runner.go`, `isolated.go` |

Contagem: CRÍTICO 4 • ALTO 5 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
