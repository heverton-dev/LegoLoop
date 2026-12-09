# Análise • processo `legoloop-studio-architect`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-architect/` (`pipeline.dag.json` 5 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-studio-architect/SKILL.md`, `comandos/legoloop-legoloop-studio-architect.md`, a lista de `references/` (5 arquivos) e `templates/` (7 arquivos). O arquivo `references/platform-sso-deploy.md` não foi aberto: o anticorpo 5 diz que contém valor de segredo.
- Código: `internal/studioarchitect/` (`especificacao.go`, `gate.go`, `empacotar.go`, lista de arquivos), `internal/cli/studio_architect.go`, `internal/orchestrix/unit_run.go`, `worktree.go`, `subloop.go`, `backends.go`, `internal/runner/runner.go`, `retry.go`, `artefatos_vars.go`, `internal/cli/jaula.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-studio-architect/pipeline.dag.json` → `✓ ... 5 nós válidos, sem ciclos`.
- `bin/legoloop.exe run processos/legoloop-studio-architect/pipeline.dag.json --non-interactive` (sem variáveis e sem `--allow-scripts`) → o motor passou da proveniência, executou nós e puxou o Andon Cord (`[R] RECOMMENDATION: Puxar Andon Cord ...`, `Total de tokens: 0 in / 0 out`). Esse comando reescreveu `.gemini/flight_record.json` (efeito colateral declarado; `git status` mostra ` M .gemini/flight_record.json`). Mostra também que, ao contrário dos DAGs do `studio-apps`, este DAG não tem "arquivo fantasma".
- `ls skills/legoloop-studio-architect/comandos` → só `legoloop-legoloop-studio-architect.md`.
- `git check-ignore -v skills/legoloop-studio-architect/references/platform-sso-deploy.md` → sem saída (não ignorado); `git log --oneline -2 -- <arquivo>` → dois commits `chore: sincronizar ...` (rastreado).
- `grep -rn platform-sso-deploy internal --include=*.go` → zero linhas.

Não verificado por execução: a fabricação real de um app (usa modelo, `govulncheck`, Chrome headless). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Cinco nós sequenciais, todos `execution.mode: inline` (rodam na pasta de trabalho, sem worktree do runner):
- `n01_classificar` (script): `studio-architect classificar` grava `porte.json`.
- `n02_especificar` (`unit_no`, modelo, 900 s): escreve `especificacao.md`. Gate `file_exists('especificacao.md') && exit_code == 0`.
- `n03_fundacao` (script): `studio-architect fundacao --aprovado-por ${APROVADO_POR}` grava os 5 modelos, `fundacao.json` e o aprovo.
- `n04_fatias` (`unit_no`, modelo, 1800 s): implementa as fatias; o comando do nó é `studio-architect gate ... --com-visual`. Gate longo sobre `fatias.json`.
- `n05_gate_e_pacote` (script): `studio-architect gate ... --empacotar --json` grava `gate.json` e `studio-<slug>.zip`.

Quem chama: o comando `legoloop studio-apps harness` (`internal/cli/studio_apps_harness.go:117`, via `legoloop exec ... --workdir <app>`) e o subprocesso `n02` do `legoloop-studio-apps-harness`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • ALTO • Como subprocesso do harness, o architect não roda (pasta estéril fora da jaula e sem git)

O gap encontrado: o `legoloop-studio-apps-harness` chama este processo por `type: subprocesso`. O motor executa o filho em `os.MkdirTemp("", "legoloop-subloop-*")`. Os comandos do architect usam `--dest .`, validado por `destinoSeguro`. A jaula só aceita cwd em `projetos/studio-apps` ou numa pasta `legoloop-wt-*`; e os nós `unit_no` exigem repositório git (`RunInWorktree`). O próprio projeto contorna isso chamando `legoloop exec ... --workdir <app>` pelo código Go.

Onde está: `internal/orchestrix/subloop.go:21-26`; `internal/cli/studio_architect.go:276`; `internal/cli/jaula.go:27-33,51-55`; `internal/orchestrix/unit_run.go:97`, `worktree.go:57`.

Evidência real: leitura do código; `raizDoWorktree` só reconhece o prefixo `legoloop-wt-` (`jaula.go:51-55`). O anticorpo 3 do `legoloop-studio-apps-harness` registra o erro "workdir nao e repositorio git no n02_studio_architect".

Como interfere no resultado final: o `n02` do DAG do harness falha no `n01_classificar` ("--dest fora da raiz de artefatos"). Fabricar app por esse caminho nunca conclui. Relatório irmão: `analise_legoloop-studio-apps-harness.md` G03.

Como eliminar, passo a passo:
1. No `harness`, trocar o subprocesso por script que chama `legoloop studio-apps harness` (já funciona), ou
2. no motor, dar ao sub-loop um prefixo aceito pela jaula e rodar `git init` no sub-diretório quando houver `unit_no`.
3. Teste em `internal/orchestrix`: sub-loop com nó `studio-architect classificar --dest .` deve passar. `timeout 120s go test ./internal/orchestrix -run Subloop < /dev/null`.

### G02 • ALTO • Variáveis não declaradas; variável ausente vira string vazia

O gap encontrado: o DAG usa `${SLUG}`, `${PORTE}`, `${LEGADO}`, `${SPEC_APP}`, `${BASTAO}`, `${SPEC_MESTRE}`, `${DOMINIO_BASE}`, `${APROVADO_POR}`, `${SEM_VULN}`, `${SEM_VISUAL}` só dentro de `command`. O runner só expande de forma estrita campos de artefato (`artefatos_vars.go:60-90`). Em `command`, `os.Expand` troca variável ausente por vazio.

Onde está: `pipeline.dag.json` nós `n01`, `n03`, `n04`, `n05`; `internal/orchestrix/backends.go:290`.

Evidência real: `internal/runner/artefatos_vars.go:60-90` só trata `Output.Artifact`, `SubArtifact`, `ContextIn`, `ContextOut`. O `run` sem variáveis executou nós e só parou no Andon (seção 0): não recusou na partida.

Como interfere no resultado final: `--slug ""` ou `--porte ""` são rejeitados só dentro do CLI (`ErrSlugInvalido`, `ErrPorteInvalido`), depois de gastar o nó do modelo. `${SEM_VULN}` e `${SEM_VISUAL}` vazios dizem "não dispense", o que é a intenção, mas o motor não distingue esquecimento de escolha.

Como eliminar, passo a passo:
1. Em `backends.go:290`, tratar variável ausente como erro e variável vazia só quando declarada como opcional.
2. Declarar no DAG um bloco `requisitos`/`variaveis` com `obrigatoria` e `padrao`.
3. Teste em `internal/cli`: `legoloop exec legoloop-studio-architect` sem `--var SLUG=...` recusa antes do `n01`.

### G03 • ALTO • Timeout do pai (harness `n02`, 1800 s) menor que a soma dos nós do architect (3390 s)

O gap encontrado: soma dos `timeout_sec` do architect = 30 + 900 + 60 + 1800 + 600 = 3390 s. O nó `n02_studio_architect` do harness dá 1800 s. O sub-runner herda o `ctx` do pai.

Onde está: `processos/legoloop-studio-architect/pipeline.dag.json` (`timeout_sec` dos 5 nós); `processos/legoloop-studio-apps-harness/pipeline.dag.json` nó `n02` (`timeout_sec: 1800`); `internal/runner/runner.go` (`nodeContext`).

Evidência real: `grep -n timeout_sec pipeline.dag.json` nos dois arquivos; aritmética acima.

Como interfere no resultado final: o cancelamento chega no meio do `n04` (implementação por fatias) ou do `n05` (gate), deixando o app pela metade.

Como eliminar, passo a passo:
1. Subir o timeout do `n02` do harness para pelo menos 4100 s (soma + 20%).
2. Teste de contrato: para todo `subprocesso`, `timeout_pai >= soma(timeout_filho)`.

### G04 • ALTO • `limits.max_attempts` é ignorado; nós com modelo rodam duas vezes

O gap encontrado: `n01`, `n03`, `n05` declaram `max_attempts: 1`; `n02` e `n04` (`unit_no`) nem declaram. O motor repete qualquer nó que falhe, até `MaxNodeRetries = 2`.

Onde está: `internal/runner/retry.go:11,27`; `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Evidência real: o `grep` acima; o laço `for attempt := 1; attempt <= MaxNodeRetries`.

Como interfere no resultado final: uma falha do `n04` (1800 s, 12000 tokens de saída) é repetida às cegas, dobrando custo e tempo. O pai (3390 s) estoura (G03).

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts` (padrão 2).
2. Declarar `limits.max_attempts` nos dois `unit_no`.
3. Teste: executor falso com `max_attempts: 1` chamado uma vez.

### G05 • MÉDIO • Artefato declarado do `n02` não é o arquivo que o gate confere

O gap encontrado: `n02` declara `output.artifact: especificacao.json` e `context_out: ["especificacao.md"]`, mas o gate confere `especificacao.md`. Quem grava `especificacao.json` no `n02` é o motor: `writeReportIfMissing` cria um relatório do nó com esse nome. O `n03` depois grava `especificacao.json` "por cima" (SKILL.md, passo 3).

Onde está: `pipeline.dag.json` nó `n02_especificar`; `internal/orchestrix/unit_run.go:107,253-273`.

Evidência real: leitura de `writeReportIfMissing` (grava `unitReport` em JSON quando o arquivo não existe).

Como interfere no resultado final: entre `n02` e `n03` existe um `especificacao.json` que não é o aprovo (`{"aprovado": true, ...}`). `legoloop studio-architect especificacao --harness` e o gate de aprovo leem esse nome; se o `n03` falhar, o relatório fica no lugar do aprovo.

Como eliminar, passo a passo:
1. Declarar `output.artifact: especificacao.md` no `n02` e deixar `especificacao.json` só no `n03`.
2. Conferir em `internal/studioarchitect/especificacao.go` que `aprovado` exige o campo `aprovado: true` e a data.
3. Teste: DAG carregado e `n02.Output.Artifact == "especificacao.md"`.

### G06 • MÉDIO • Gate do `n04` não confere o pacote final; o zip não é artefato declarado

O gap encontrado: o entregável é `studio-<slug>.zip`, mas o `n05` declara `gate.json` e nenhum nó declara o zip. O gate do `n05` é `exit_code == 0`. O `n04` tem gate rico (`fatias.json` aprovado), porém o `n04` roda `gate` (o mesmo comando do `n05`, sem `--empacotar`) como `command` do `unit_no`.

Onde está: `pipeline.dag.json` nós `n04_fatias`, `n05_gate_e_pacote`; `skills/legoloop-studio-architect/SKILL.md` (frontmatter `artifact: studio-<palavra>.zip`, `gate: file_exists('gate.json')`).

Evidência real: `grep -n 'zip' processos/legoloop-studio-architect/pipeline.dag.json` só acha o texto do nome e da descrição, nenhum `artifact`; `internal/studioarchitect/empacotar.go:24` lista os arquivos do pacote.

Como interfere no resultado final: se o `--empacotar` sair com 0 sem gravar o zip, o gate passa. O chamador (`studio_apps_harness.go:145`) assume `filepath.Join(app.Dir, "studio-"+app.Slug+".zip")` sem conferir que existe.

Como eliminar, passo a passo:
1. No `n05`, gate `exit_code == 0 && file_exists('studio-${SLUG}.zip') && has_pattern('gate.json','"status":\s*"aprovado"')`.
2. Em `rodarArchitect`, conferir `os.Stat` do zip antes de devolver o caminho.
3. Teste em `internal/cli/studio_apps_harness_test.go` com zip ausente.

### G07 • MÉDIO • SKILL, DAG e triagem divergem

O gap encontrado:
- A SKILL diz que o gate roda "23 checks"; o nome do `n05` no DAG diz "13 checks".
- A tabela da SKILL diz que o gate do `n04` é `legoloop studio-architect fatia` e o do `n02` é `studio-architect especificacao`; o DAG usa `gate ... --com-visual` como comando do `n04` e `especificacao --sem-aprovo` no `n02`.
- A tabela chama o `n02` de "LLM e Stop-Gate"; o DAG não tem `stop_gate` (a SKILL explica o aprovo via `APROVADO_POR` mais abaixo, mas a tabela contradiz).
- `triagem.json` aponta 5 slash commands (`/legoloop-studio-architect-classificar`, `-especificar`, `-fundacao`, `-fatia`, `-gate`); em `comandos/` só existe `legoloop-legoloop-studio-architect.md`.

Onde está: `skills/legoloop-studio-architect/SKILL.md` (tabela "Os 5 nós" e "Quality Gate do n05"); `processos/legoloop-studio-architect/pipeline.dag.json` nó `n05`; `triagem.json:35-83`.

Evidência real: leitura dos três arquivos; `ls comandos`.

Como interfere no resultado final: o agente segue a SKILL e roda `fatia` ou espera Stop-Gate que não existe; os slash commands da triagem apontam para vazio.

Como eliminar, passo a passo:
1. Contar os checks no código (`internal/studioarchitect/gate*.go`) e usar o número real nos dois textos.
2. Alinhar a tabela da SKILL ao DAG.
3. Gerar os 5 comandos ou reduzir a triagem ao único comando existente.
4. Teste: cada `slash_command` da triagem tem arquivo em `comandos/`.

### G08 • MÉDIO • Segredo reconhecido em arquivo rastreado pelo git (aceite de risco registrado)

O gap encontrado: `references/platform-sso-deploy.md` contém, segundo o anticorpo 5 e a SKILL, "a chave" cuja exposição o operador aceitou. O arquivo está versionado. A SKILL manda carregá-lo como `[CORE-OPS]` na leitura do `n02` (prompt de modelo).

Onde está: `skills/legoloop-studio-architect/references/platform-sso-deploy.md` (não li o conteúdo; não cito o valor); `SKILL.md` (linha de `[CORE-OPS]`); `ANTICORPOS.md` regras 4 e 5.

Evidência real: `git log --oneline -2 -- <arquivo>` → dois commits; `git check-ignore -v` → sem saída (não ignorado). Anticorpo 5: "o operador decidiu manter platform-sso-deploy.md sem alteracao e aceitou a exposicao da chave".

Como interfere no resultado final: se o prompt do `n02` incluir esse arquivo, a chave vai ao provedor do modelo e a qualquer cópia do repositório; sem rotação, o risco permanece.

Como eliminar, passo a passo:
1. Rotacionar a chave (o anticorpo 4 já manda avisar o operador).
2. Substituir o valor por `${...}` no arquivo e ler o segredo de variável de ambiente.
3. Verificar: `grep -c` de padrões de chave no arquivo deve dar 0; rodar o hook de vazamento do repositório.
4. Corrigir o histórico só com autorização do operador (reescrita de git é destrutiva).

### G09 • BAIXO • Anticorpos de referência sem nó que os aplique; memória vazia

O gap encontrado: 3 dos 5 anticorpos são regras de código do pacote `internal/studioarchitect` (vocabulário, matriz, embed) e já têm gate no código (`http-raiz`); os outros 2 são sobre o arquivo com segredo (G08). `memoria_execucao.json` tem `sessoes: {}` desde 2026-12-02.

Onde está: `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`.

Evidência real: `cat memoria_execucao.json`.

Como interfere no resultado final: o banco não cresce com as falhas reais da execução.

Como eliminar, passo a passo:
1. Registrar anticorpo para G01 e G05 com `legoloop anticorpos registrar`.
2. Alimentar `memoria_execucao.json` ao fim do `n05`.

## 3. Melhorias e sugestões

### M01 • Artefato `studio-<slug>.zip` declarado e hash no recibo
Qual é a melhoria: gravar `gate.json` com SHA-256 do zip e declarar o zip como artefato.
Onde: `internal/studioarchitect/empacotar.go`, `pipeline.dag.json` n05.
Como vai interferir: auditorias e deploy confirmam o mesmo pacote.
Plano: 1. Campo `zip_sha256` em `gate.json`. 2. Gate no `n05`. 3. Teste.

### M02 • Teste de contrato do DAG
Qual é a melhoria: um teste que carrega o DAG e confere artefatos, `context_in` e gates.
Onde: `internal/studioarchitect/dag_test.go`. Hoje nenhum teste carrega `processos/legoloop-studio-architect/pipeline.dag.json`: `grep -rl legoloop-studio-architect --include=*_test.go internal` → 6 arquivos, e os de `studioarchitect/` (`reconciliacao_test.go`, `templates_skill_test.go`) testam catálogo e templates; `ls internal/studioarchitect | grep dag` → vazio.
Como vai interferir: pega G05 e G06 antes da execução.
Plano: 1. `dag.Parse`. 2. `ValidateProvenance`. 3. Comparar `artifact` com o arquivo do gate.

### M03 • Dry-run com modelo falso
Qual é a melhoria: executar os 5 nós com `unit_no` falso.
Onde: `internal/orchestrix` (helper de testes).
Como vai interferir: prova o encadeamento sem gastar tokens.
Plano: 1. Executor falso grava `especificacao.md` e `fatias.json`. 2. Afirmar `gate.json` e zip.

### M04 • Pré-voo de ferramentas
Qual é a melhoria: conferir `go`, `govulncheck` e Chrome antes do `n01`.
Onde: bloco `requisitos` no DAG.
Como vai interferir: a falha ocorre na partida, não no `n05` (23 checks).
Plano: 1. Declarar requisitos. 2. Rodar antes do `n01`.

## 4. Hipóteses a verificar

- H1: a jaula recusa `--dest .` em `legoloop-subloop-*`. Provar: criar essa pasta em `%TEMP%` e rodar `legoloop studio-architect classificar --slug x --porte micro --dest .` dentro dela.
- H2: o prompt do `n02` não carrega `platform-sso-deploy.md`. Provar: ler `internal/orchestrix/unit_run.go` `prepareInitialPrompt`/`seedContext` e o texto do prompt gerado em modo `dry`.
- H3: o número real de checks do gate (13 ou 23). Provar: `legoloop studio-architect gate --help` ou contar `Check{...}` em `gate*.go`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | ALTO | Architect não roda como subprocesso (jaula/git) | subloop.go:21, jaula.go:27 |
| G02 | ALTO | Variáveis não declaradas | backends.go:290 |
| G03 | ALTO | Timeout do pai < soma dos nós | harness n02 / pipeline.dag.json |
| G04 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G05 | MÉDIO | Artefato do n02 diverge do gate | unit_run.go:107 |
| G06 | MÉDIO | Zip não declarado; gate do n05 só exit_code | pipeline.dag.json n05 |
| G07 | MÉDIO | SKILL/DAG/triagem divergem | SKILL.md, triagem.json |
| G08 | MÉDIO | Segredo em arquivo rastreado | references/platform-sso-deploy.md |
| G09 | BAIXO | Anticorpos sem aplicação; memória vazia | anticorpos.json |

Contagem: CRÍTICO 0 • ALTO 4 • MÉDIO 4 • BAIXO 1 • Melhorias 4.
