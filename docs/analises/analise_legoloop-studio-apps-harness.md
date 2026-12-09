# Análise • processo `legoloop-studio-apps-harness`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-apps-harness/` (`pipeline.dag.json` 10 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-studio-apps-harness/SKILL.md` e `comandos/legoloop-legoloop-studio-apps-harness.md`.
- Dependências: `processos/legoloop-studio-architect/pipeline.dag.json` (n02), `processos/legoloop-studio-deploy/pipeline.dag.json` (n08).
- Código: `internal/studioapps/harness.go`, `harness_dag_test.go`, `internal/cli/studio_apps_harness.go`, `internal/cli/studio_architect.go`, `internal/cli/jaula.go`, `internal/orchestrix/subloop.go`, `unit_run.go`, `worktree.go`, `backends.go`, `internal/runner/runner.go`, `isolated.go`, `retry.go`, `internal/dag/provenance.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-studio-apps-harness/pipeline.dag.json` → `✓ ... nós válidos, sem ciclos` (10 camadas).
- `bin/legoloop.exe run processos/legoloop-studio-apps-harness/pipeline.dag.json --non-interactive` (sem `--allow-scripts`) → `erro: dag: nó "n00_confirmar_modo" exige "MODO.json" em context_in, mas o arquivo não é gerado por nenhum nó ancestral nem existe no repositório (arquivo fantasma)`.
- `grep -n 'studio-audit|studioaudit|caderno|deploy|catalogo' internal/studioapps/harness.go internal/cli/studio_apps_harness.go` → zero linhas.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Efeito colateral declarado: a rodada de `run` que fiz em outros processos regravou `.gemini/flight_record.json` (telemetria rastreada). Detalhe no relatório `analise_legoloop-studio-apps.md`, seção 0.

Não verificado por execução: a fabricação real com o architect (usa modelo e custa tokens). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

O DAG tem 10 nós: `n00` confirmar modo (script), `n01` discovery local (`studio-apps preparar-onda --alvo local`), `n02` architect (subprocesso, 1800 s), `n05..n07` três auditorias, `n07b` caderno (`inline`), `n08` deploy (subprocesso), `n09` smoke, `n10` catálogo. Todos, menos `n07b`, usam `execution.mode: isolated`.

Na prática existem dois caminhos paralelos:
- Caminho A (o que roda): o comando Go `legoloop studio-apps harness` (`internal/cli/studio_apps_harness.go`, `internal/studioapps/harness.go:78 ExecutarOnda`). Ele lê `wave_manifest.json`, prepara a pasta de cada app, roda `legoloop exec legoloop-studio-architect --workdir <app>` (`studio_apps_harness.go:117-125`) e grava `HARNESS_RECEIPT.json`. Termina ali.
- Caminho B (este DAG): `legoloop exec legoloop-studio-apps-harness`, descrito pela SKILL e pelo arquivo de `comandos/`.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O DAG não parte: `MODO.json` é "arquivo fantasma"

O gap encontrado: o `n00` declara `context_in: ["MODO.json"]`; nenhum ancestral o produz e ele não existe na raiz. O motor valida a proveniência antes de rodar qualquer nó.

Onde está: `processos/legoloop-studio-apps-harness/pipeline.dag.json` nó `n00_confirmar_modo` (e `n01`); `internal/runner/runner.go:129`; `internal/dag/provenance.go` (`checkNodeInputs`).

Evidência real: saída do `bin/legoloop.exe run ... --non-interactive` acima ("arquivo fantasma"). O teste existente `harness_dag_test.go` não chama `ValidateProvenance`, por isso passa.

Como interfere no resultado final: o Caminho B nunca roda. O que funciona hoje é só o Caminho A, que ignora o DAG e as 7 etapas finais.

Como eliminar, passo a passo:
1. Decidir a fonte de `MODO.json`: o CLI grava em `projetos/studio-apps/<onda>/n00_confirmar_modo/` (`internal/cli/onda.go:33`).
2. No `pipeline.dag.json`, tirar `MODO.json` do `context_in` do `n00` e inserir um nó `n00a_iniciar` que o produza (ou fazer o `n00` ler direto de `--onda`).
3. Teste em `internal/studioapps/harness_dag_test.go`: `d.ValidateProvenance(raiz)` deve devolver nil.
4. Verificar: `bin/legoloop.exe run processos/legoloop-studio-apps-harness/pipeline.dag.json --non-interactive` deve passar da proveniência.

### G02 • CRÍTICO • O comando `studio-apps harness` não executa as etapas `n05..n10`

O gap encontrado: o código do harness termina em `HARNESS_RECEIPT.json`. Auditorias, caderno, deploy, smoke e catálogo não são chamados. A SKILL do `legoloop-studio-apps` afirma que "o harness segue a mesma ordem a partir de n05".

Onde está: `internal/studioapps/harness.go` (283 linhas, `ExecutarOnda` em `:78`), `internal/cli/studio_apps_harness.go`; `skills/legoloop-studio-apps/SKILL.md` (título "Os 12 nós da automação").

Evidência real: `grep -n 'studio-audit|studioaudit|caderno|deploy|catalogo' internal/studioapps/harness.go internal/cli/studio_apps_harness.go` → zero linhas.

Como interfere no resultado final: um app fabricado pelo harness fica sem as três auditorias, sem caderno aprovado, sem deploy e sem catálogo. Se o operador acha que "o harness faz tudo", pode publicar sem auditoria por outro meio.

Como eliminar, passo a passo:
1. Escolher o dono do fluxo: o DAG (Caminho B) ou o Go (Caminho A). Recomendado: o DAG manda e `studio-apps harness` só faz o `n02`.
2. Depois do `n02`, o comando Go chama `legoloop exec` com os nós `n05..n10` por app (como já faz com o architect), ou o DAG passa a iterar sobre `wave_manifest.json`.
3. Atualizar `SKILL.md` do `studio-apps` e `triagem.json`.
4. Teste em `internal/studioapps/harness_test.go`: harness com executor falso afirma que `studio-audit uiux` foi chamado para cada app.

### G03 • CRÍTICO • O `n02` (subprocesso architect) não consegue rodar dentro da pasta estéril (por código)

O gap encontrado: o motor roda o subprocesso em `os.MkdirTemp("", "legoloop-subloop-*")`, que não é repositório git e não fica dentro de `projetos/studio-apps`. O architect precisa dos dois: o `n02_especificar`/`n04_fatias` são `unit_no` que criam worktree (`RunInWorktree`, `orchestrix/worktree.go:57`), e os comandos usam `--dest .`, validado pela jaula do CLI.

Onde está: `internal/orchestrix/subloop.go:21-26`; `internal/cli/studio_architect.go:276` (`destinoSeguro`); `internal/cli/jaula.go:27-33` (a jaula só aceita cwd em `projetos/studio-apps` ou em `legoloop-wt-*` na pasta temporária; `legoloop-subloop-*` não está na lista); anticorpo 3 do próprio processo ("workdir nao e repositorio git no n02_studio_architect").

Evidência real: leitura do código acima. `raizDoWorktree` testa `strings.HasPrefix(filepath.Base(p), "legoloop-wt-")`; o prefixo de `runSubloop` é `legoloop-subloop-`. É por isso que o Caminho A existe: o harness chama `legoloop exec legoloop-studio-architect --workdir <pasta do app>` em vez de usar o subprocesso.

Como interfere no resultado final: o `n02` do DAG falha no `n01_classificar` do architect com "--dest fora da raiz de artefatos". Mesmo que passasse, o motor leria `HARNESS_RECEIPT.json` (artefato do `n02`) dentro do sub-loop, onde o architect nunca o produz (ele termina em `gate.json`); `grep -c sub_artifact pipeline.dag.json` → 0.

Como eliminar, passo a passo:
1. Trocar o `n02` por um nó `script` que chama `legoloop studio-apps harness --onda $ONDA --bastao $BASTAO --aprovar-specs`, o caminho que já funciona.
2. Se mantiver o subprocesso, acrescentar `sub_artifact: "gate.json"` e `inputs` (spec do app, bastão, spec mestre) e criar o git dentro do sub-loop.
3. Teste: executor falso confirmando que o arquivo final existe. `timeout 120s go test ./internal/orchestrix -run Subloop < /dev/null`.

### G04 • ALTO • Isolamento perde os dados de `projetos/` (worktree sem pasta ignorada pelo git)

O gap encontrado: nós `isolated` rodam em `git worktree add --detach <tmp> HEAD`. `projetos/` está no `.gitignore` (linha 68), então o worktree não a contém. O CLI grava em `projetos/studio-apps/<onda>/...` relativo ao cwd; ao fim, só `output.artifact` volta.

Onde está: `internal/runner/isolated.go:46,81,298`; `internal/cli/onda.go:14,33`; todos os nós `isolated` do DAG (`n00`, `n01`, `n05`, `n06`, `n07`, `n09`, `n10`).

Evidência real: `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/`. Leitura de `promoteArtifact` (um arquivo só).

Como interfere no resultado final: auditorias não acham o zip do app; o zip, os recibos e o `wave_manifest.json` ficam em pasta apagada. O único nó que roda na raiz real é o `n07b` (`inline`), então o ciclo é inconsistente. Relatório irmão: `analise_legoloop-studio-apps.md` G02.

Como eliminar, passo a passo:
1. Próximo passo comum aos dois DAGs: trocar `execution.mode` dos nós que gravam em `projetos/` para `inline`.
2. Ou passar `--dest` absoluto para a raiz real, via variável `$RAIZ`.
3. Teste em `internal/runner`: nó isolado que grava `projetos/x/y` deve deixar o arquivo na raiz.

### G05 • ALTO • O `n00` pode gravar texto de stdout dentro do `MODO.json`

O gap encontrado: `output.artifact: MODO.json`, mas o comando só imprime `MODO.json confere: modo=harness via=...`. Se o arquivo não existe no workdir do nó, o motor grava o stdout nele e o promove.

Onde está: `internal/orchestrix/backends.go:261`; `internal/cli/studio_apps.go:205-231`.

Evidência real: leitura do código; o worktree isolado não tem `MODO.json` (G04), logo o texto vira o artefato. Relação: `analise_legoloop-studio-apps.md` G03.

Como interfere no resultado final: aparece `MODO.json` não-JSON na raiz; gate `exit_code == 0` passa.

Como eliminar, passo a passo:
1. Dar ao `n00` um artefato próprio (`MODO_CONFIRMADO.json`) e adicionar `--json` em `studioAppsConfirmar`.
2. Em `backends.go:261`, recusar artefato `.json` cujo conteúdo não é JSON.
3. Verificar: `timeout 60s go test ./internal/orchestrix -run Script < /dev/null`.

### G06 • ALTO • Variáveis não declaradas e vazias passam em silêncio

O gap encontrado: o DAG usa `$ONDA`, `$CATEGORIA`, `$VERTICAL`, `$ANCORA`, `$SLUG`, `$URL_PUBLICA`, e o subprocesso architect espera `SLUG`, `PORTE`, `LEGADO`, `SPEC_APP`, `BASTAO`, `SPEC_MESTRE`, `DOMINIO_BASE`, `SEM_VULN`, `SEM_VISUAL`, `APROVADO_POR`. Não há declaração. Variável ausente vira string vazia.

Onde está: `pipeline.dag.json`; `internal/orchestrix/backends.go:290` (`os.Expand` + `os.Getenv`); `internal/cli/studio_apps_harness.go:120-123` (só o harness em Go as define para o architect).

Evidência real: `grep -c SLUG pipeline.dag.json`; leitura de `expandArgs`.

Como interfere no resultado final: `--slug ""` chega às auditorias e ao deploy; a falha vem tarde. `$SLUG` de um app por vez não combina com onda de vários apps (ver G08).

Como eliminar, passo a passo:
1. Em `backends.go:290`, variável vazia ou ausente = erro.
2. Bloco `requisitos` com as variáveis obrigatórias; `legoloop exec` recusa a partida se faltar.
3. Teste em `internal/cli`: partida sem `--var ONDA=...` recusa antes do `n00`.

### G07 • ALTO • Subprocesso `n08` (deploy) sem entradas; recibos e `.env` não chegam

O gap encontrado: o `n08` não tem `inputs`; o motor não lê `context_in` para copiar arquivos ao sub-loop. O filho (`legoloop-studio-deploy`) usa `$ENV_PATH`, `$PERFIL`, `$NICHO`, `$ZIP`, `$EM_PRODUCAO`, `$REPO_SATELITE`, `$SAIDA`, que o pai não define. O `.env` é recusado como entrada sensível.

Onde está: `pipeline.dag.json` nó `n08_studio_deploy` (`grep -c '"inputs"'` → 0); `internal/orchestrix/subloop.go:127,181`; `processos/legoloop-studio-deploy/pipeline.dag.json` (comandos).

Evidência real: leitura dos dois arquivos; `grep -c` zero.

Como interfere no resultado final: o deploy roda sem recibos nem caderno aprovado ou falha. A trava "sem recibo não publica" não enxerga os arquivos. Relatório irmão: `analise_legoloop-studio-apps.md` G04.

Como eliminar, passo a passo:
1. Acrescentar `inputs` ao `n08` (3 recibos, `CADERNO_RECEIPT.json`, `CADERNO_APROVACAO.json`, o zip).
2. Declarar as variáveis do deploy no pai.
3. Teste com executor falso afirmando que cada `inputs` existe na pasta estéril.

### G08 • ALTO • "Um app por vez" no nó `n02`, mas uma só variável `$SLUG` para toda a onda

O gap encontrado: o nome do `n02` diz "cada app da onda, um app por vez". O DAG tem um nó e um `$SLUG`. As auditorias, o deploy e o catálogo cobrem um app. O laço por app vive só no código Go (`harness.go:119 percorrerOnda`).

Onde está: `pipeline.dag.json` nós `n02`, `n05..n10`; `internal/studioapps/harness.go:119`.

Evidência real: `grep -c SLUG pipeline.dag.json` (6 linhas: `n05`, `n06`, `n07`, `n07b`, `n09`, `n10`) e `percorrerOnda`.

Como interfere no resultado final: numa onda de vários apps, o DAG só audita e publica um.

Como eliminar, passo a passo:
1. Definir o contrato: 1 execução = 1 app (a onda vira laço externo em Go) ou criar `foreach` sobre `wave_manifest.json`.
2. Documentar na SKILL e no DAG.
3. Teste com onda de 2 apps.

### G09 • ALTO • `limits.max_attempts: 1` é ignorado

O gap encontrado: todos os nós declaram `max_attempts: 1`; o motor usa `MaxNodeRetries = 2` fixo.

Onde está: `internal/runner/retry.go:11,27`; `grep -rn "MaxAttempts|max_attempts"` (sem testes) → zero.

Evidência real: o `grep` acima.

Como interfere no resultado final: `n08` (deploy) e `n10` (catálogo) podem rodar duas vezes; o `n02` com modelo gasta tokens duas vezes.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Teste: executor falso com `max_attempts: 1` → uma chamada. `timeout 60s go test ./internal/runner -run Andon < /dev/null`.

### G10 • ALTO • Gates só `exit_code == 0`; aprovação do caderno sem nó

O gap encontrado: todos os gates são `exit_code == 0`. O `n07b` gera o caderno, mas não há nó `stop_gate` que registre a aprovação; o `n08` lista `CADERNO_RECEIPT.json` e não `CADERNO_APROVACAO.json`.

Onde está: `pipeline.dag.json` nós `n05..n10`; `internal/cli/studio_deploy.go:93` (`--sem-caderno`).

Evidência real: `grep -c 'stop_gate\|APROVACAO' pipeline.dag.json` → 0.

Como interfere no resultado final: auditoria reprovada que sai com 0 passa; ninguém prova quem aprovou o caderno.

Como eliminar, passo a passo:
1. Gates com `has_pattern('<recibo>', '"status": "aprovado"')` (campo real em `internal/studioaudit`).
2. Nó `n07c_aprovar_caderno` (`stop_gate`) e `CADERNO_APROVACAO.json` no `context_in` do `n08`.
3. `legoloop validate` e teste de recibo reprovado.

### G11 • MÉDIO • Testes só conferem a forma; SKILL e comando divergem

O gap encontrado:
- `harness_dag_test.go:44` confere `n00`, `n01`, `n02`; `internal/cli/studio_audit_dag_test.go:120` confere que `n05` depende do architect e `n10` do smoke, e `:68`/`:85` conferem tipo e verbo dos scripts. Nenhum teste chama `ValidateProvenance`, valida as flags do `command` nem as variáveis; por isso G01 passa com a suíte verde.
- A SKILL e `comandos/legoloop-legoloop-studio-apps-harness.md` mandam `legoloop exec legoloop-studio-apps-harness`; a SKILL do `studio-apps` proíbe rodar `legoloop exec legoloop-studio-architect` na mão e manda usar `studio-apps harness`. O comando de `comandos/` leva ao Caminho B, que não parte (G01).
- `triagem.json` aponta `/legoloop-studio-discovery` e `/legoloop-studio-architect` para etapas do harness; o `pontos_entrada` usa `legoloop validate processos/legoloop-studio-apps-harness` (só valida, não executa).
- Nome do arquivo de comando com prefixo duplicado (`legoloop-legoloop-...`).

Onde está: `internal/studioapps/harness_dag_test.go:44,71,92`; `skills/legoloop-studio-apps-harness/SKILL.md`; `processos/legoloop-studio-apps-harness/triagem.json`.

Evidência real: `grep -n 'func Test' internal/studioapps/harness_dag_test.go` → 3 testes; `grep -n 'func Test' internal/cli/studio_audit_dag_test.go` → 6 testes (leitura do arquivo inteiro: nenhum usa `ValidateProvenance`); conteúdo da SKILL lido.

Como interfere no resultado final: o agente segue o comando da SKILL e cai no erro de G01; o teste verde dá falsa confiança.

Como eliminar, passo a passo:
1. Reescrever a SKILL a partir do que roda: `legoloop studio-apps harness --onda NOME --bastao ARQ`, com as regras de exit 3.
2. Estender o teste: proveniência, `depends_on`, variáveis, flags do CLI para `n05..n10`.
3. Renomear o arquivo de `comandos/`.

### G12 • BAIXO • Anticorpos curtos; memória vazia

O gap encontrado: 3 anticorpos; o nº 3 (`garantirRepoGit`) está aplicado em código (`internal/studioapps/harness.go:184,219`); os nº 1 e 2 só valem se o DAG rodar (G01). `memoria_execucao.json` tem `sessoes: {}` desde 2026-12-02. Não há anticorpo para G03 (jaula + pasta estéril).

Onde está: `anticorpos.json`, `ANTICORPOS.md`, `memoria_execucao.json`.

Evidência real: `cat memoria_execucao.json`; `grep -n garantirRepoGit internal/studioapps/harness.go`.

Como interfere no resultado final: o erro de G03 pode voltar sem aviso.

Como eliminar, passo a passo:
1. Registrar anticorpo "subprocesso do architect só roda em pasta git dentro da jaula" com `legoloop anticorpos registrar`.
2. Alimentar `memoria_execucao.json` ao fim do `n10`.

## 3. Melhorias e sugestões

### M01 • Um só dono do fluxo
Qual é a melhoria: escolher entre DAG e comando Go e apagar a duplicidade (Caminhos A e B).
Onde: `internal/studioapps/harness.go`, `pipeline.dag.json`, SKILL.
Como vai interferir: acaba a divergência entre o que a SKILL promete e o que roda.
Plano: 1. Decidir. 2. Mover as etapas `n05..n10` para o dono escolhido. 3. Teste de ponta a ponta com executor falso.

### M02 • Teste de proveniência para todo DAG de `processos/`
Qual é a melhoria: um teste que percorre `processos/*/pipeline.dag.json` e chama `ValidateProvenance`.
Onde: `internal/dag` ou `internal/artefato`.
Como vai interferir: pega G01 em todos os processos de uma vez.
Plano: 1. Listar pastas. 2. `dag.Parse` + `ValidateProvenance(raiz)`. 3. Falhar com o nome do processo.

### M03 • Recibo único da onda
Qual é a melhoria: `HARNESS_RECEIPT.json` incluir hash e status das auditorias, deploy e catálogo por app.
Onde: `internal/studioapps/harness.go`.
Como vai interferir: uma fonte única de verdade para retomada.
Plano: 1. Estender `ReciboHarness`. 2. Gravar após cada etapa. 3. Retomar pelo SHA do zip (já existe).

### M04 • `--dry-run` do harness
Qual é a melhoria: listar os comandos que rodariam por app, sem executar.
Onde: `internal/cli/studio_apps_harness.go`.
Como vai interferir: o operador vê o custo antes de aprovar as especificações.
Plano: 1. Flag. 2. Imprimir `argsDoArchitect` por app. 3. Teste.

## 4. Hipóteses a verificar

- H1: o `n02` do DAG falha na jaula. Provar: rodar `legoloop studio-architect classificar --dest .` dentro de uma pasta `legoloop-subloop-x` na pasta temporária (comando de leitura/escrita local, sem rede).
- H2: o harness com onda de 2 apps ignora as etapas finais. Provar: teste com executor falso (M02 de `harness_test.go`).
- H3: `bin/legoloop.exe` (07/12 17:01) pode ser anterior ao código. Recompilar e repetir o `run`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `MODO.json` arquivo fantasma | pipeline.dag.json n00 / runner.go:129 |
| G02 | CRÍTICO | Harness em Go não executa n05..n10 | harness.go:78 |
| G03 | CRÍTICO | Subprocesso architect não roda na pasta estéril | subloop.go:21, jaula.go:27 |
| G04 | ALTO | Isolamento perde dados de `projetos/` | isolated.go:46,81,298 |
| G05 | ALTO | `MODO.json` vira stdout | backends.go:261 |
| G06 | ALTO | Variáveis não declaradas | backends.go:290 |
| G07 | ALTO | `n08` sem entradas | pipeline.dag.json n08 |
| G08 | ALTO | Um app por vez vs um `$SLUG` | harness.go:119 |
| G09 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G10 | ALTO | Gates frouxos; aprovação sem nó | pipeline.dag.json |
| G11 | MÉDIO | Testes só de forma; SKILL diverge | harness_dag_test.go:44, studio_audit_dag_test.go:120 |
| G12 | BAIXO | Anticorpos curtos; memória vazia | anticorpos.json |

Contagem: CRÍTICO 3 • ALTO 6 • MÉDIO 1 • BAIXO 1 • Melhorias 4.
