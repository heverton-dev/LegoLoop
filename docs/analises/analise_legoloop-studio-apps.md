# Análise • processo `legoloop-studio-apps`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório; ver efeito colateral declarado em 0).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-apps/` (`pipeline.dag.json` 12 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não existe `processos/legoloop-studio-apps.processo.json`.
- `skills/legoloop-studio-apps/SKILL.md` e `comandos/legoloop-legoloop-studio-apps.md` (nome com prefixo duplicado).
- Dependências do DAG: `processos/legoloop-browser-automation/pipeline.dag.json` (n01) e `processos/legoloop-studio-deploy/pipeline.dag.json` (n08).
- Motor: `internal/orchestrix/subloop.go`, `backends.go`, `internal/runner/runner.go`, `retry.go`, `isolated.go`, `internal/dag/provenance.go`, `internal/gate/gate.go`, `internal/cli/onda.go`, `jaula.go`, `studio_apps.go`, `internal/studioapps/confirmar.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-studio-apps/pipeline.dag.json` → `✓ ... nós válidos, sem ciclos` (12 camadas). O `validate` não acusa nenhum dos defeitos abaixo.
- `bin/legoloop.exe run processos/legoloop-studio-apps/pipeline.dag.json --non-interactive` (sem `--allow-scripts`) → `erro: dag: nó "n00_confirmar_modo" exige "MODO.json" em context_in, mas o arquivo não é gerado por nenhum nó ancestral nem existe no repositório (arquivo fantasma)`. O motor recusou antes de executar qualquer nó.
- `ls MODO.json` → ausente na raiz. `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/`.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Efeito colateral declarado: eu rodei `legoloop run` também nos DAGs de outros processos para testar a proveniência. O do `legoloop-studio-architect` executou nós (sem modelo) e reescreveu `.gemini/flight_record.json` (telemetria rastreada pelo git; `git status` mostra ` M .gemini/flight_record.json`). Não reverti (git proibido). Nenhum outro arquivo novo apareceu em `git status`.

Não verificado por execução: o fluxo de ponta a ponta (exige Chrome 9222, conta Google, VPS, Traefik). Onde a evidência vem do código do motor, o texto diz "por código". Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Macroprocesso sequencial de 12 nós, modo automação (`n00` fixa `--modo automacao`):
- `n00_confirmar_modo` (script): `legoloop studio-apps confirmar`. Gate `exit_code == 0`.
- `n01_browser_automation` (subprocesso `legoloop-browser-automation`, 3 nós: listar, abrir, verificar). Entrega `BROWSER_SESSION.json`.
- `n02_studio_discovery` (script `studio-apps preparar-onda`): entrega `DISCOVERY_RECEIPT.json` e `wave_manifest.json`.
- `n03_studio_creator` (script, 900 s): fabrica o zip no chat Gemini. Entrega `CREATOR_RECEIPT.json`.
- `n04_gate_architect`, `n05` uiux, `n06` ciber, `n07` estresse (scripts): `gate.json` e três `AUDITORIA_*.json`.
- `n07b_caderno_auditoria` (script, `execution.mode: inline`): `CADERNO_RECEIPT.json`.
- `n08_studio_deploy` (subprocesso `legoloop-studio-deploy`, 2 nós): `DEPLOY_RECEIPT.json`.
- `n09_smoke_producao` e `n10_catalogo` (scripts): `SMOKE_RECEIPT.json` e `CATALOGO_SUITE.json`.

Todo nó script, exceto `n07b`, usa `execution.mode: isolated`. O motor cria um worktree git temporário (`runner/isolated.go:46,81`), injeta só os `context_in`, roda o comando e promove apenas o arquivo de `output.artifact` (`isolated.go:298`). Os dois subprocessos rodam em pasta estéril (`orchestrix/subloop.go:26`). Quem chama: `legoloop run/exec`, a sessão A2UI do Studio (`internal/studio/a2ui_studioapps.go:38`) e a cadeia `legoloop-fabricar-apps`. Nenhum código Go dispara este DAG com as variáveis prontas (o harness faz isso só para o `architect`, `internal/cli/studio_apps_harness.go:120`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O processo não parte: `MODO.json` é "arquivo fantasma"

O gap encontrado: o `n00` declara `context_in: ["MODO.json"]`. Nada o produz antes do `n00` e ele não existe na raiz. O motor valida a proveniência antes do primeiro nó e aborta.

Onde está: `processos/legoloop-studio-apps/pipeline.dag.json` nós `n00_confirmar_modo` (e `n01`, `n02`, que também leem `MODO.json`); `internal/runner/runner.go:129` chama `ValidateProvenance`; `internal/dag/provenance.go` (`checkNodeInputs`).

Evidência real: saída do comando `bin/legoloop.exe run processos/legoloop-studio-apps/pipeline.dag.json --non-interactive` na seção 0 ("arquivo fantasma"). O `studio-apps harness` (processo irmão) falha com a mesma mensagem.

Como interfere no resultado final: o processo nunca roda pelo caminho `run`/`exec`. A SKILL diz que o `n00` "reprova se MODO.json indicar o outro modo", mas essa proteção nunca chega a executar. A regra inviolável de não pular o `MODO.json` fica só no texto.

Como eliminar, passo a passo:
1. Decidir onde `MODO.json` vive. O CLI grava em `projetos/studio-apps/<onda>/n00_confirmar_modo/MODO.json` (`internal/cli/onda.go:33`), não na raiz.
2. Em `pipeline.dag.json`, tirar `MODO.json` do `context_in` do `n00`. Criar um nó `n00a_iniciar` (script `legoloop studio-apps iniciar --json --onda $ONDA`) que produz `MODO.json`, ou fazer o `n00` ler direto de `--onda` e declarar `context_in: []`.
3. Fazer `n01` e `n02` receberem a cópia do arquivo por `context_in` ancestral (o `n00a`).
4. Verificar: `bin/legoloop.exe run processos/legoloop-studio-apps/pipeline.dag.json --non-interactive` deve passar da proveniência (e falhar só por falta de `--allow-scripts`, que é o esperado). Acrescentar teste em `internal/studioapps` que carrega o DAG e chama `ValidateProvenance` sobre a raiz do repositório.

### G02 • CRÍTICO • Nós `isolated` gravam em um worktree descartado; só o JSON do artefato sobrevive (por código)

O gap encontrado: onze nós usam `execution.mode: isolated` (nove scripts e os dois subprocessos; `grep -c isolated` → 12 linhas, uma delas é `subagent_cli_isolated`). O CLI grava os dados reais (zip, recibos, `MODO.json`, `wave_manifest.json`) em `projetos/studio-apps/<onda>/...`, relativo ao diretório atual. O diretório atual do nó é um worktree git temporário, criado com `git worktree add --detach <tmp> HEAD`. A pasta `projetos/` é ignorada pelo git, então o worktree nasce sem ela e o CLI cria uma pasta nova lá dentro. No fim, o `cleanup` remove o worktree e só `output.artifact` é copiado para a raiz.

Onde está: `internal/runner/isolated.go:46,81` (worktree), `:298` (`promoteArtifact` copia um arquivo só), `internal/cli/onda.go:14,33` (caminho relativo `projetos/studio-apps`), `internal/cli/jaula.go:27,48` (o CLI aceita o cwd do worktree como raiz), `.gitignore:68`. O único nó sem esse risco é o `n07b` (`mode: inline`, roda na raiz real).

Evidência real: `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/`. `jaula.go` tem o comentário "o nó de Processo roda num worktree temporário", ou seja, o CLI sabe do problema e só relaxa a jaula; não resolve onde os dados ficam.

Como interfere no resultado final:
- `n00` não enxerga o `MODO.json` que o `iniciar` gravou na raiz e sai com exit 1 (`ErrModoAusente`).
- `n02` não enxerga `MODO.json`, `n04` não acha o zip de `n03`, `n05..n07` não acham o pacote, `n08` não acha recibos nem zip.
- Se por acaso um nó passar, o zip e os recibos vão embora no `cleanup`. A pasta `projetos/studio-apps/<onda>/` da raiz fica sem os frutos do processo. Também quebra a regra "pasta única de artefatos" da SKILL.

Como eliminar, passo a passo:
1. Escolher uma só estratégia. Recomendada: passar `--dest` absoluto para a raiz real em todos os comandos (variável `$RAIZ_ARTEFATOS`), já que a jaula aceita caminho absoluto só dentro da pasta temporária. Alternativa mais limpa: `execution.mode: inline` nos nós que gravam em `projetos/` (como o `n07b`).
2. Em `pipeline.dag.json`, trocar `execution.mode` e `isolation` dos nós `n00..n06`, `n09`, `n10` conforme a estratégia.
3. Em `internal/runner`, aceitar `output.artifacts` (lista) ou `retain` para promover pastas inteiras (zip, recibos).
4. Teste: criar `internal/runner` teste com DAG de 1 nó isolado que grava `projetos/x/y` e afirmar que o arquivo existe na raiz após o nó. Verificar: `timeout 120s go test ./internal/runner -run Isolated < /dev/null`.

### G03 • ALTO • `n00` pode gravar o texto do stdout dentro de `MODO.json`

O gap encontrado: `n00` declara `output.artifact: MODO.json`, mas `studio-apps confirmar` só imprime uma linha (`MODO.json confere: modo=...`). Se o arquivo não existir no workdir do nó, o motor grava o stdout nele.

Onde está: `internal/orchestrix/backends.go:261` (`if !artifactExists(...) writeArtifact(root, n.Output.Artifact, out)`); `internal/cli/studio_apps.go:205-231` (stdout de uma linha); `pipeline.dag.json` n00.

Evidência real: por código, o worktree do `n00` não tem `MODO.json` (G02), então o artefato vira texto simples `MODO.json confere: modo=automacao via=...`. `promoteArtifact` o copia para a raiz do repositório, onde `n01` e `n02` o recebem por `context_in`.

Como interfere no resultado final: aparece um `MODO.json` falso e não-JSON na raiz do repositório. O gate `exit_code == 0` passa e esconde o erro de proveniência. Qualquer leitor que confie no arquivo da raiz quebra ao decodificar, ou pior, interpreta lixo.

Como eliminar, passo a passo:
1. Remover `MODO.json` de `output.artifact` e `context_out` do `n00`. Usar um artefato próprio: `MODO_CONFIRMADO.json`, produzido por `confirmar --json` (hoje não existe essa flag).
2. Em `internal/cli/studio_apps.go`, adicionar `--json` ao `studioAppsConfirmar` com a `Escolha` validada.
3. Em `backends.go:261`, falhar (em vez de gravar stdout) quando `output.artifact` não é JSON válido e o nome termina em `.json`.
4. Verificar: `timeout 60s go test ./internal/orchestrix ./internal/cli -run Confirmar < /dev/null`.

### G04 • ALTO • Os dois subprocessos não recebem entradas nem variáveis

O gap encontrado: `n01` (`legoloop-browser-automation`) e `n08` (`legoloop-studio-deploy`) são `subprocesso`, mas não declaram `inputs`. O motor só copia `n.Inputs` (ou os `Consumes` do catálogo) para a pasta estéril; `context_in` não é lido ali. Os filhos usam variáveis que o pai nunca define: `$PERFIL`, `$PORTA`, `$URL`, `$SAIDA` (browser) e `$ENV_PATH`, `$PERFIL`, `$NICHO`, `$ZIP`, `$EM_PRODUCAO`, `$REPO_SATELITE`, `$SAIDA` (deploy).

Onde está: `pipeline.dag.json` nós `n01_browser_automation` e `n08_studio_deploy` (`grep -c '"inputs"'` → 0); `internal/orchestrix/subloop.go:127-160` (`collectSubloopInputs`); `processos/legoloop-browser-automation/pipeline.dag.json` (comandos com `$PERFIL`, `$PORTA`, `$URL`, `$SAIDA`); `processos/legoloop-studio-deploy/pipeline.dag.json` n01 e n02.

Evidência real: o trecho dos comandos acima (lido) e o `grep -c` zero. Por código, `backends.go:290` expande variável ausente para string vazia (`os.Expand` + `os.Getenv`), sem erro.

Como interfere no resultado final:
- `n08` roda `legoloop studio-deploy --env "" --zip "" --em-producao ""`. O `.env` com os segredos nem pode chegar à pasta estéril (`isSensitiveSubloopRel`, `subloop.go:181`). O deploy falha, ou usa um padrão que o operador não escolheu.
- Os recibos de auditoria e o caderno aprovado (que o `n08` exige por `context_in`) não são copiados para a pasta estéril, então a trava "sem recibo, sem deploy" não enxerga nada. O `DEPLOY_RECEIPT.json` do filho pode ser só o stdout do comando (por `backends.go:261`).

Como eliminar, passo a passo:
1. No `pipeline.dag.json`, acrescentar `"inputs"` ao `n08` com os recibos e o caderno aprovado (`AUDITORIA_UIUX.json`, `AUDITORIA_CIBER.json`, `AUDITORIA_ESTRESSE.json`, `CADERNO_RECEIPT.json`, `CADERNO_APROVACAO.json`).
2. Em `internal/orchestrix/backends.go:290`, tornar variável vazia um erro explícito (igual a `runner/artefatos_vars.go`).
3. Declarar as variáveis do processo (ver G05) e repassá-las ao sub-loop (`subRunnerOptions` já passa `Vars`).
4. Verificar: teste com executor falso em `internal/orchestrix/subloop_artefato_test.go` afirmando que cada `inputs` existe na pasta estéril. `timeout 120s go test ./internal/orchestrix -run Subloop < /dev/null`.

### G05 • ALTO • Variáveis nunca declaradas; `$SLUG` e `$URL_PUBLICA` não são produzidas por nenhum nó

O gap encontrado: o DAG usa `$ONDA`, `$CATEGORIA`, `$VERTICAL`, `$ANCORA`, `$PERFIL`, `$CONTA`, `$SPEC_APP`, `$SPEC_MESTRE`, `$BASTAO`, `$SLUG`, `$URL_PUBLICA`. Não há bloco que as declare. `$SLUG` e `$URL_PUBLICA` nascem do trabalho do `n03` e do `n08`, mas nada as propaga como variável.

Onde está: `pipeline.dag.json` nós `n02..n10`; `internal/orchestrix/backends.go:290`; `internal/cli/commands.go:216,285` (`--var chave=valor` manual).

Evidência real: `grep -n '\$SLUG' pipeline.dag.json` (nós n04..n10); `grep -rn 'Vars:' internal/cli` só mostra o harness (`studio_apps_harness.go:120`) passando `SLUG=`; nada faz o mesmo para a automação.

Como interfere no resultado final: o operador precisa saber o `slug` antes de o app existir. Se esquecer um `--var`, `n04..n10` rodam com `--slug ""` e falham tarde (depois de gastar o chat do Gemini no `n03`).

Como eliminar, passo a passo:
1. Fazer o `n03` gravar `slug` e `zip` em `CREATOR_RECEIPT.json` e o `n08` gravar `url_publica` em `DEPLOY_RECEIPT.json`. Os comandos seguintes leem desses recibos (`--slug-de CREATOR_RECEIPT.json`), sem `$SLUG`.
2. Em `backends.go:290`, variável sem valor = erro. Declarar variáveis exigidas num bloco `requisitos` no DAG e recusar a partida se faltar uma.
3. Verificar: `legoloop run ... --var ONDA=x` sem as demais deve recusar antes do `n00`. Teste em `internal/cli`.

### G06 • ALTO • Todos os gates são `exit_code == 0`; o anticorpo do `DISCOVERY_RECEIPT` não é aplicado

O gap encontrado: os 12 nós têm `output.gate: exit_code == 0` e `verification.gate` igual. O anticorpo diz "exigir DISCOVERY_RECEIPT.json aprovado como pré-condição antes de studio-creator" e "validar BROWSER_SESSION.json antes do discovery", mas nenhum gate lê esses arquivos. O `internal/geminicreator` nem referencia `DISCOVERY_RECEIPT`.

Onde está: `pipeline.dag.json` (todos os nós); `ANTICORPOS.md` regras 1 e 2; `grep -rln DISCOVERY_RECEIPT internal --include=*.go` → só `studioapps/estado.go` e `studiodiscovery/types.go`.

Evidência real: `grep -c 'exit_code == 0' pipeline.dag.json` (24 ocorrências, 2 por nó, mais nenhuma outra forma de gate). O gate de `internal/gate/gate.go` suporta `file_exists`, `has_pattern` e comparações, mas nenhuma é usada.

Como interfere no resultado final: um nó pode sair com 0 e gravar um recibo com `status: reprovado` ou vazio. O processo segue e publica. As três auditorias não têm gate que reprove por conteúdo.

Como eliminar, passo a passo:
1. Em cada nó, trocar o gate por `exit_code == 0 && has_pattern('<recibo>','"status": "aprovado"')` (ajustar ao campo real de cada recibo; conferir em `internal/studioaudit`).
2. Para `n03`, exigir `has_pattern('DISCOVERY_RECEIPT.json', ...)` no gate do `n02` e conferir o recibo dentro de `studio-creator` (o CLI deve sair com 1 sem recibo).
3. Criar `schemas/` para os recibos e usar `output.schema` (`runner.go: evalSchema`).
4. Verificar: `legoloop validate` e teste que injeta recibo reprovado esperando falha do pai.

### G07 • ALTO • `limits.max_attempts: 1` é ignorado; nós com efeito colateral rodam duas vezes

O gap encontrado: todos os nós declaram `limits.max_attempts: 1`. O motor tem `MaxNodeRetries = 2` fixo e não lê o campo.

Onde está: `internal/runner/retry.go:11,27`; `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` sem testes → zero linhas.

Evidência real: o `grep` acima e o laço `for attempt := 1; attempt <= MaxNodeRetries` em `retry.go`.

Como interfere no resultado final: `n03` (conversa no Gemini), `n08` (deploy na VPS) e `n10` (catálogo) podem repetir. Um deploy parcial é repetido às cegas e o chat do Gemini recebe os prompts duas vezes.

Como eliminar, passo a passo:
1. Em `retry.go`, ler `n.Limits.MaxAttempts` (padrão 2).
2. Teste em `internal/runner`: executor falso que falha com `max_attempts: 1` deve ser chamado uma vez. `timeout 60s go test ./internal/runner -run Andon < /dev/null`.
3. Nenhuma mudança no DAG é necessária depois disso.

### G08 • ALTO • A aprovação do operador para o caderno não é um nó; o `n08` não exige `CADERNO_APROVACAO.json`

O gap encontrado: a SKILL exige que o operador aprove o caderno (`studio-caderno aprovar`) antes do deploy. O DAG não tem `stop_gate`; o `n08` depende de `n07b` e lista `CADERNO_RECEIPT.json` (gerado antes da aprovação), não `CADERNO_APROVACAO.json`.

Onde está: `pipeline.dag.json` nós `n07b` e `n08`; `SKILL.md` seção do `n07b`; tipo `stop_gate` existe em `internal/runner/runner.go` (`unsupportedNode`).

Evidência real: `grep -n 'stop_gate\|APROVACAO' processos/legoloop-studio-apps/pipeline.dag.json` → nenhuma linha. A trava existe só dentro do CLI do deploy (`--sem-caderno`, `internal/cli/studio_deploy.go:93`).

Como interfere no resultado final: se o `n08` rodar em um worktree ou pasta estéril (G02, G04), o CLI não encontra a aprovação e para; se o operador usar `--sem-caderno`, o motivo vai só ao stderr. Não há prova no DAG de quem aprovou.

Como eliminar, passo a passo:
1. Inserir `n07c_aprovar_caderno` (`type: stop_gate`) entre `n07b` e `n08`, com `depends_on: ["n07b_caderno_auditoria"]`.
2. O nó chama `studio-caderno aprovar` pelo operador e produz `CADERNO_APROVACAO.json`; incluir esse arquivo no `context_in` do `n08`.
3. Atualizar `triagem.json` (`etapas`) e o teste de contrato.
4. Verificar: `bin/legoloop.exe validate processos/legoloop-studio-apps/pipeline.dag.json`.

### G09 • MÉDIO • SKILL, triagem e comandos divergem do DAG

O gap encontrado:
- A SKILL diz `studio-audit <tipo> --dest DIR --slug SLUG --zip ZIP`; o DAG usa `--onda $ONDA --slug $SLUG` (`studio_audit.go:80,81`).
- A SKILL diz que `preparar-onda` é o `n01`; no DAG é o `n02`.
- A SKILL diz que o catálogo é `pacotes/CATALOGO_SUITE.json`; o DAG e o resto da SKILL dizem `projetos/studio-apps/CATALOGO_SUITE.json`.
- A SKILL declara `gate: file_exists('DEPLOY_RECEIPT.json')`, mas o último nó do DAG entrega `CATALOGO_SUITE.json`.
- `triagem.json` aponta `pontos_entrada: cli:legoloop run processos/legoloop-studio-apps/dag.json`; esse arquivo não existe (`ls` → "No such file"); o certo é `pipeline.dag.json`.
- Sete etapas da triagem usam o slash `/legoloop-studio-apps`; só existe o arquivo `comandos/legoloop-legoloop-studio-apps.md`.

Onde está: `skills/legoloop-studio-apps/SKILL.md` (frontmatter e seção "Os 12 nós"), `processos/legoloop-studio-apps/triagem.json`.

Evidência real: as comparações acima; o `ls` de `dag.json`.

Como interfere no resultado final: o agente segue a SKILL, monta comando errado e o CLI recusa; o roteamento da triagem aponta para um arquivo que não existe.

Como eliminar, passo a passo:
1. Reescrever a seção "Os 12 nós" a partir do DAG (`n00..n10`, flags reais).
2. Corrigir `pontos_entrada` em `triagem.json` para `pipeline.dag.json`.
3. Corrigir o `gate` do frontmatter para `file_exists('CATALOGO_SUITE.json')` (ou mover o artefato final para o recibo de deploy).
4. Renomear o comando para `comandos/legoloop-studio-apps.md` e conferir com um teste que cada `slash_command` da triagem tem arquivo.

### G10 • MÉDIO • Os testes do DAG só conferem a forma; nenhum cobre proveniência, flags ou variáveis

O gap encontrado: existe teste do DAG em `internal/cli/studio_audit_dag_test.go` (`TestDAGAutomacaoTemDozeNosNaOrdem`, `TestComandosDosNosChamamOsVerbosNovos`, `TestN03PassaOCaminhoExplicitoDosPromptsDeAfunilamento`, `TestNosDeterministicosSaoScriptSemModelo`). Eles conferem ids, ordem, tipo, `routing.model` e o verbo do comando. Nenhum chama `ValidateProvenance`, nenhum passa as flags do `command` pelo parser do CLI, nenhum confere variáveis, `inputs` dos subprocessos ou o conteúdo dos gates. Por isso G01 e G12 passam com a suíte verde. Os critérios `AC-E02.8` e `AC-E06.13` seguem com `[ ]` na SPEC.

Onde está: `internal/cli/studio_audit_dag_test.go:39-120`; `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md:395,566`; `internal/artefato/cadeia_fabricacao_test.go:21`.

Evidência real: `grep -n 'func Test' internal/cli/studio_audit_dag_test.go` → 6 testes; `grep -n 'ValidateProvenance' internal/cli/studio_audit_dag_test.go` → zero (leitura do arquivo inteiro); `bin/legoloop.exe studio-creator --conta ...` falha (G12) apesar de `TestN03...` verde.

Como interfere no resultado final: o DAG declara `tdd_enforced: true`, mas a cobertura passa mesmo com o processo incapaz de partir. Dá falsa confiança.

Como eliminar, passo a passo:
1. Em `internal/cli/studio_audit_dag_test.go`, acrescentar `d.ValidateProvenance(raiz)` para os 11 DAGs de `processos/` que usam `legoloop` (M02 do relatório do harness).
2. Acrescentar teste que, para cada nó `script` com `command[0] == "legoloop"`, roda o parser de flags do subcomando e recusa flag desconhecida (pegaria `--conta`).
3. Marcar os AC na SPEC só depois do teste verde: `timeout 180s go test ./internal/cli -run DAG < /dev/null`.

### G11 • BAIXO • Anticorpos majoritariamente de domínio de app, sem nó que os aplique; memória vazia

O gap encontrado: 7 dos 10 anticorpos tratam de `web`, `cmd/server`, `internal/lancador`, `internal/ingestao` (regras do app fabricado, não do processo). Nenhum nó os injeta. `memoria_execucao.json` tem `sessoes: {}` desde 2026-12-01.

Onde está: `processos/legoloop-studio-apps/anticorpos.json` e `ANTICORPOS.md`; `memoria_execucao.json`.

Evidência real: `grep -c antidoto anticorpos.json` → 10; nós do DAG são todos `script`/`subprocesso`, sem nó `skill` que receba contexto preventivo.

Como interfere no resultado final: as regras só valem se o prompt do `studio-creator` (`prompts_afunilamento.json`) já as contiver. Sem prova disso, são letra morta.

Como eliminar, passo a passo:
1. Conferir se cada antídoto aparece em `docs/references/ref-legoloop-studio-apps/` (`grep -n 'flex-shrink' ...`). Se faltar, acrescentar ao prompt mestre.
2. Marcar em `anticorpos.json` o nó que aplica cada regra (`aplicado_em`).
3. Alimentar `memoria_execucao.json` ao fim do `n10`.

### G12 • CRÍTICO • O `n03` passa `--conta`, flag que `studio-creator` não define

O gap encontrado: o comando do `n03_studio_creator` inclui `--conta $CONTA`. O `studio-creator` não registra essa flag (só `--perfil`). O parser recusa o comando.

Onde está: `processos/legoloop-studio-apps/pipeline.dag.json` nó `n03_studio_creator` (campo `command`); `internal/cli/gemini_creator.go:98-119` (flags definidas, sem `conta`); `grep -n conta internal/cli/gemini_creator.go` → zero linhas. A SKILL do `studio-apps` e `skills/legoloop-studio-creator/SKILL.md` não citam `--conta` para o creator.

Evidência real: `bin/legoloop.exe studio-creator --conta x --spec a --mestre b` → `flag provided but not defined: -conta`, seguido do uso, `exit=2`.

Como interfere no resultado final: mesmo que G01 a G05 fossem corrigidos, o `n03` sai com 2 e repete (G07), e o processo para antes de fabricar o primeiro app. O processo nunca chega às auditorias nem ao deploy.

Como eliminar, passo a passo:
1. Decidir se a conta vira flag do creator ou se o perfil já a carrega (`--perfil` aceita "nome, email ou diretório" em `studio_apps_cardapio.go:65`). Recomendado: remover `--conta $CONTA` do `n03` e passar só `--perfil $PERFIL`.
2. Em `pipeline.dag.json`, editar o `command` do `n03` e retirar `$CONTA` da lista de variáveis.
3. Teste em `internal/studioapps`: para cada nó `script` do DAG que chama `legoloop`, executar o parser de flags do comando com `--help`/validação em seco e recusar flag desconhecida.
4. Verificar: `bin/legoloop.exe studio-creator --perfil x --spec a --mestre b --prompts-afunilamento c --onda o --bastao d --json` não pode devolver `flag provided but not defined`.

## 3. Melhorias e sugestões

### M01 • Verificador de contratos no `legoloop validate`
Qual é a melhoria: o `validate` hoje devolve ✓ mesmo com G01, G04 e G05. Passar a rodar `ValidateProvenance`, conferir `inputs` dos subprocessos e variáveis não declaradas.
Onde: `internal/dag` (novo `contratos.go`) e o comando `validate`.
Como vai interferir: pega os defeitos antes da execução.
Plano: 1. Chamar `d.ValidateProvenance(raiz)` no `validate`. 2. Para cada `subprocesso`, carregar o filho e comparar `$VAR` e `context_in`. 3. Teste em `internal/dag`.

### M02 • Recibo único `RECIBO_ONDA.json`
Qual é a melhoria: um arquivo por onda com todos os recibos, hashes e a ordem dos nós.
Onde: novo comando `studio-apps recibo` chamado após o `n10`.
Como vai interferir: dá prova auditável e base para retomada por checkpoint.
Plano: 1. Ler `projetos/studio-apps/<onda>/recibos/`. 2. Gravar JSON com SHA-256. 3. Gate no `n10`.

### M03 • Rollback automático do deploy
Qual é a melhoria: ligar `studio-deploy reverter` (já existe) ao `n09`.
Onde: novo nó `n09b_reverter` condicional ao smoke reprovado.
Como vai interferir: o app quebrado não fica em produção.
Plano: 1. Declarar nó com `run_if` (se suportado) ou stop_gate. 2. Gate com `status: revertido`.

### M04 • Pré-voo declarado
Qual é a melhoria: bloco `requisitos` (Chrome 9222, conta Google, SSH, Traefik).
Onde: `pipeline.dag.json` e `internal/prevoo`.
Como vai interferir: a falha ocorre na partida, não no `n03`.
Plano: 1. Listar requisitos com detecção. 2. Rodar antes do `n00`.

### M05 • Retomada por onda
Qual é a melhoria: usar `studio-apps estado --onda` (já existe) como ponto de retomada do `exec`.
Onde: `internal/cli/exec.go`.
Como vai interferir: não gasta token de novo.
Plano: 1. Ler `MEMORIA.json`. 2. Pular nós com recibo de SHA conferido.

## 4. Hipóteses a verificar

- H1: com a correção de G01, o `n00` ainda falha por G02 (worktree sem `projetos/`). Provar: executar só o `n00` com `--allow-scripts` numa onda de teste e listar `projetos/studio-apps/<onda>` na raiz depois.
- H2: `git worktree add` pode falhar no Windows com caminho longo e cair em `createTempCopy`, que copia o repositório inteiro (`isolated.go:46,95`). Medir o tempo por nó.
- H3: credenciais do deploy (`.env`) não chegam à pasta estéril do `n08`. Provar com `legoloop studio-deploy --conferir` dentro de `legoloop-subloop-*`.
- H4: o binário `bin/legoloop.exe` (07/12 17:01) pode ser mais antigo que o código (`git status` mostra `internal/studioapps/confirmar.go` modificado). Recompilar e repetir a seção 0.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `MODO.json` arquivo fantasma | pipeline.dag.json n00 / runner.go:129 |
| G02 | CRÍTICO | Nós isolados perdem tudo (worktree + `projetos/` ignorado) | isolated.go:46,81,298 |
| G03 | ALTO | `MODO.json` vira stdout | backends.go:261 |
| G04 | ALTO | Subprocessos sem entradas e variáveis | pipeline.dag.json n01, n08 |
| G05 | ALTO | Variáveis não declaradas; `$SLUG` sem origem | backends.go:290 |
| G06 | ALTO | Gates só `exit_code == 0` | pipeline.dag.json |
| G07 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G08 | ALTO | Aprovação do caderno sem nó | pipeline.dag.json n07b/n08 |
| G09 | MÉDIO | SKILL/triagem divergem | SKILL.md, triagem.json |
| G10 | MÉDIO | Sem teste do DAG | internal/studioapps |
| G11 | BAIXO | Anticorpos sem aplicação; memória vazia | anticorpos.json |
| G12 | CRÍTICO | `n03` usa `--conta`, flag inexistente no creator | pipeline.dag.json n03 / gemini_creator.go:98 |

Contagem: CRÍTICO 3 • ALTO 5 • MÉDIO 2 • BAIXO 1 • Melhorias 5.
