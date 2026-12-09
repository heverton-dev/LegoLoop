# Análise • processo `legoloop-agent-desktop`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-agent-desktop/`: `pipeline.dag.json` (301 linhas, 6 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-agent-desktop/SKILL.md` e `comandos/legoloop-legoloop-agent-desktop.md`.
- Motor do nó `unit_no`: `internal/orchestrix/unit.go` (`buildUnitPrompt`, `allowedWrites`), `unit_run.go` (`runUnitTask`, `unitCommand`, `requireRepoRoot`), `unit_claude.go` (`unitTools`), `internal/brain/antibodies.go` (`InjectPreventiveContext`, `dominioFiltrado`).
- `internal/dag/parse.go` (`validateUnitPolicy`).

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-agent-desktop/pipeline.dag.json` → `✓ legoloop-agent-desktop v2.2.0 — 6 nós válidos, sem ciclos` (cadeia linear n01→n06).
- `which agent-desktop` → `/c/Users/trcnologia/AppData/Roaming/npm/agent-desktop` (instalado).
- `agent-desktop status` → JSON com `"ok":true`, `"platform":"windows"`, `accessibility: granted`, `version 1.3.1`; aviso "runs through the Node launcher because npm did not run the install script" (+125 ms por chamada).
- `./bin/legoloop.exe agent-desktop` → `comando desconhecido "agent-desktop"` (não há subcomando Go).
- `grep -rln "agent-desktop" internal tools docs/manuals` → nenhum arquivo; `ls docs/specs docs/manuals | grep -i agent.desktop` → nenhum.
- `git check-ignore -v status_adaptador.json arvore_acessibilidade.json relatorio_desktop.json` → `NAO-IGNORADO` nos três.
- `cmp` Cofre × repositório da SKILL → IGUAL (verificação passou).

Limite honesto: não executei o processo nem comandos que agem na área de trabalho (`click`, `type`, `press`). Só rodei `status` e `--version`, que são de leitura. Provas que dependem de execução estão na seção 4.

## 1. Como o processo funciona hoje (resumo)

Seis nós `unit_no` em cadeia linear, DAG v2, `routing` Claude (haiku/sonnet), `isolation.write_boundary: strict`.

- n01 diagnóstico → `status_adaptador.json` (entrada `var.sistema`).
- n02 superfícies → `janelas_ativas.json` (entradas `var.aplicacao` e o arquivo do n01).
- n03 foco → `foco_confirmado.json`.
- n04 árvore → `arvore_acessibilidade.json`.
- n05 execução → `resultado_acao.json` (entradas `arvore` e `var.comando`).
- n06 verificação → `relatorio_desktop.json`.

Todos têm gate `file_exists('<artefato>')`, nenhum tem `command`, `spec_ref` ou `test_seam`.

A SKILL descreve a ferramenta `agent-desktop` (`status`, `list-apps`, `list-windows`, `launch`, `focus-window`, `snapshot`, `click`, `type`, `press`, `wait`, `close-app`) e o ciclo "snapshot → ação → snapshot/wait".

Por código, `unit_no` roda o modelo numa worktree com 5 ferramentas de arquivo, sem shell (`unit_claude.go:13-15`), e copia os arquivos alterados para o repositório (`unit_run.go:79-104`).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Nenhum nó consegue chamar o `agent-desktop`: nó `unit_no` não tem shell e o DAG não tem `command`

O gap encontrado: o processo existe para operar a área de trabalho pela ferramenta `agent-desktop`. Os 6 nós são `unit_no`, cujo modelo só recebe `Read`, `Edit`, `Write`, `Glob`, `Grep`. Nenhum nó declara `command`.

Onde está: `pipeline.dag.json:30, 71, 118, 164, 210, 257` (`type: unit_no`) e todos os nós (sem `command`); `internal/orchestrix/unit_claude.go:13-15` (`unitTools`); `internal/orchestrix/unit_run.go:275-278` (`unitCommand`).

Evidência real:
- `unit_claude.go:13-15`: `// ... Não contém Bash` e `var unitTools = []string{"Read", "Edit", "Write", "Glob", "Grep"}`.
- `unit_run.go:275-278`: `// Sem command o código de saída é 0.` → `if len(n.Command) == 0 { return nil, 0, nil }`.
- `./bin/legoloop.exe agent-desktop` → `comando desconhecido` (não há ponte Go).

Como interfere no resultado final: o modelo recebe a ordem "escreva `status_adaptador.json`" e não tem como rodar `agent-desktop status`. Ele inventa o JSON. O gate `file_exists` passa. O mesmo vale para a lista de janelas, o foco, a árvore de acessibilidade e o resultado do clique: tudo texto fabricado. O processo afirma ter automatizado uma aplicação sem tocar nela.

Como eliminar, passo a passo:
1. Trocar cada nó por `type: script` com `command` real: n01 `agent-desktop status`, n02 `agent-desktop list-windows`, n03 `agent-desktop focus-window --app ${APLICACAO}`, n04 `agent-desktop snapshot --app ${APLICACAO} -i --compact`, n05 `agent-desktop ${ACAO}` (G03), n06 `agent-desktop snapshot ...`.
2. Para o `script`, o stdout vira o artefato (`backends.go:261-262`); a ferramenta já imprime JSON (`{"ok":true,"command":"status",...}`).
3. Gate de cada nó: `exit_code == 0 && has_pattern('<artefato>','"ok":true')`.
4. Verificar: `legoloop exec legoloop-agent-desktop --allow-scripts --var ...` e conferir que `status_adaptador.json` tem `"platform":"windows"` real.

### G02 • CRÍTICO • `inputs` com `var.*` são ignorados pelo `unit_no`: o modelo nunca recebe o comando do usuário

O gap encontrado: cada nó declara `inputs` (`var.sistema`, `var.aplicacao`, `var.comando` e arquivos). O prompt do `unit_no` não lê `inputs`.

Onde está: `pipeline.dag.json:57-59` (n01), `:103-106` (n02), `:150-152`, `:196-198`, `:242-245` (n05: `"acao": "var.comando"`), `:289-291`; `internal/orchestrix/unit.go:77-105` (`buildUnitPrompt`).

Evidência real: `grep -n "Inputs" internal/orchestrix/unit*.go` (sem testes) → 0 linhas. `buildUnitPrompt` só usa `n.ID`, `n.SpecRef`, `n.TestSeam`, `n.Output.Gate`, `n.Command`, `allowedWrites(n)` e `appendContext` (que lê só `n.ContextIn`). A resolução `var.X` existe apenas para nós `skill` (`prompt.go:145`).

Como interfere no resultado final: o n05 ("execução semântica") não sabe que ação executar nem em qual aplicação. Não existe entrada para o operador dizer "clique em Salvar". O processo não serve para uma tarefa real.

Como eliminar, passo a passo:
1. Ao trocar os nós por `script` (G01), usar `${APLICACAO}`, `${ACAO}` no `command` (o motor expande `${VAR}`; `backends.go:284-298`).
2. Fazer `expandArgs` recusar variável vazia (hoje vira `""`).
3. Declarar `SISTEMA`, `APLICACAO`, `ACAO` como entradas do DAG e da SKILL.
4. Verificar: `legoloop exec` sem `--var ACAO` falha na partida.

### G03 • ALTO • Ação real na área de trabalho (n05) sem confirmação humana e sem modo de simulação

O gap encontrado: o n05 é a etapa que clica, digita e pressiona teclas em aplicações reais. O DAG segue em cadeia automática do n04 ao n05, sem `stop_gate`, sem `--dry-run` e sem lista de ações permitidas.

Onde está: `pipeline.dag.json:207-253` (n05, `depends_on: n04`); `SKILL.md:12-19` (regras operacionais; nenhuma exige aprovação).

Evidência real: `grep -c stop_gate pipeline.dag.json` → 0. A SKILL tem 6 regras e nenhuma pede confirmação antes de `click`/`type`/`press`; a regra 6 só trata de não expor dados.

Como interfere no resultado final: uma ação errada (enviar mensagem, apagar item, confirmar pagamento) ocorre sem revisão. A própria árvore capturada no n04 pode trazer dados pessoais (G04).

Como eliminar, passo a passo:
1. Inserir `n04b_aprovar_acao` (`type: stop_gate`) com `prompt('Executar: ${ACAO} em ${APLICACAO}?')` antes do n05.
2. Registrar `out/APROVACAO_ACAO.json` (quem e quando).
3. Acrescentar lista de ações permitidas por processo (`click`, `type`, `press` com referência da árvore do n04) e recusar qualquer outra.
4. Verificar: `exec --non-interactive` recusa no gate.

### G04 • ALTO • Árvore de acessibilidade (dados da tela do usuário) gravada na raiz do repositório e não ignorada pelo git

O gap encontrado: os artefatos `arvore_acessibilidade.json`, `janelas_ativas.json`, `resultado_acao.json` e `relatorio_desktop.json` ficam na raiz do projeto. A árvore de acessibilidade traz títulos de janelas, nomes e valores de campos da aplicação.

Onde está: `pipeline.dag.json:54-56, 100-102, 147-149, 193-195, 239-241, 286-288`; `.gitignore`; `unit_run.go:79-104` (`w.Apply` copia os arquivos para o repositório).

Evidência real: `git check-ignore -v status_adaptador.json arvore_acessibilidade.json relatorio_desktop.json` → `NAO-IGNORADO` nos três. A SKILL, regra 6: "Nunca exponha dados confidenciais ou conteúdos pessoais presentes em telas inspecionadas."

Como interfere no resultado final: dados da tela do operador ficam em arquivo rastreável, num repositório que recebe commits automáticos de sincronização (`9decf76 chore: sincronizar 312 arquivos`). A regra 6 não é aplicada por nenhum mecanismo.

Como eliminar, passo a passo:
1. Mover todos os artefatos para `out/agent-desktop/` e acrescentar a pasta ao `.gitignore`.
2. Mascarar valores de campos de texto no snapshot (`snapshot ... --redact` se a ferramenta tiver; senão filtrar no nó com um passo `script`).
3. Acrescentar o anticorpo "nunca gravar árvore de acessibilidade em pasta rastreada".
4. Verificar: `git check-ignore -v out/agent-desktop/arvore_acessibilidade.json`.

### G05 • ALTO • Gates só conferem existência; o diagnóstico não verifica a permissão

O gap encontrado: os 6 gates são `file_exists`. O n01 grava `status_adaptador.json` sem conferir que a ferramenta reporta `accessibility: granted`. Qualquer conteúdo passa, inclusive vazio ou fabricado (G01).

Onde está: `pipeline.dag.json:62, 109, 155, 201, 248, 294` (gates) e `:64-66, 111-113` (`verification`).

Evidência real: `agent-desktop status` devolve `data.permissions.accessibility.state` (hoje `"granted"`); nenhum gate lê esse campo.

Como interfere no resultado final: se a permissão do Windows for revogada, o n01 ainda passa e os nós seguintes produzem lixo sem aviso.

Como eliminar, passo a passo:
1. Gate do n01: `has_pattern('status_adaptador.json','"accessibility":\\{"state":"granted"')`.
2. Gates dos nós 2-6: `has_pattern` com `"ok":true` e, no n04, a presença de `@` + id de referência.
3. Verificar: simular `state: denied` e ver o n01 reprovar.

### G06 • MÉDIO • O DAG não implementa o ciclo da SKILL (snapshot → ação → confirmação, `STALE_REF`, `launch`, `wait`, `close-app`)

O gap encontrado: a SKILL define 3 passos, trata `STALE_REF` com novo `snapshot`, e cita `launch`, `wait` e `close-app`. O DAG tem uma ação por execução e nenhum nó de `launch`, de espera ou de recuperação de referência expirada.

Onde está: `SKILL.md:14-18, 25-36`; `pipeline.dag.json` (nós n01..n06).

Evidência real: nomes dos nós: diagnóstico, superfícies, foco, árvore, execução, verificação. Não há `launch`/`close-app`/`wait` em nenhum nó.

Como interfere no resultado final: tarefas com mais de um clique exigem várias execuções do processo inteiro; a referência expirada (`STALE_REF`) derruba a execução inteira.

Como eliminar, passo a passo:
1. Acrescentar nó `launch` condicional e nó `wait` após a ação.
2. Modelar o ciclo como sub-processo repetível (`for` com lista de ações) com `snapshot` entre cada ação.
3. Tratar `STALE_REF` com um passo `snapshot` e uma segunda tentativa.
4. Verificar: teste com árvore alterada entre ações.

### G07 • MÉDIO • Sem Spec, sem `spec_ref`, sem manual, sem teste e sem ponte Go

O gap encontrado: `tdd_enforced: true` e nenhum nó tem `spec_ref`; não existe Spec nem manual do processo; nenhum código do repositório cita `agent-desktop`.

Onde está: `pipeline.dag.json:19` (`tdd_enforced`); nós sem `spec_ref`; `docs/specs/`, `docs/manuals/`.

Evidência real: `grep -rln "agent-desktop" internal tools docs/manuals` → vazio; `ls docs/specs docs/manuals | grep -i agent.desktop` → vazio; `internal/artefato/trace.go:39-41` trata nó sem `spec_ref` como órfão.

Como interfere no resultado final: o rastro Spec→DAG→teste não existe; não há definição do que é "automação concluída".

Como eliminar, passo a passo:
1. Escrever `docs/specs/2026-12-08_SPEC_AGENT_DESKTOP.md` com ACs no formato `AC-AD-01.1`.
2. Preencher `spec_ref` nos 6 nós.
3. Criar teste de contrato do DAG (M01).
4. Verificar: `go test ./internal/artefato`.

### G08 • MÉDIO • Anticorpos registrados com `antidoto_aplicado: true`, mas nunca injetados no prompt do `unit_no`

O gap encontrado: `anticorpos.json` tem 2 regras com `antidoto_aplicado: true`. O `unit_no` não chama o banco de anticorpos, e o filtro do banco casa pelo nome exato do pacote, que aqui é `legoloop-agent-desktop/accessibility-tree`; o escopo que o motor usa é `n.Ref` ou `n.ID`.

Onde está: `processos/legoloop-agent-desktop/anticorpos.json:5-26`; `internal/brain/antibodies.go` (`dominioFiltrado`: `ab.Package == pkg`); `internal/orchestrix/orchestrix.go` (`antibodyScope` devolve `n.Ref` ou `n.ID`).

Evidência real: `grep -n "Antibodies\|InjectPreventive" internal/orchestrix/unit*.go` (sem testes) → 0 linhas. As "assinaturas" `sha256:d1a2b3c4d5e6f7a8...` e `sha256:d2b3c4d5e6f7a8...` seguem padrão sequencial (parecem hashes preenchidos à mão).

Como interfere no resultado final: o antidoto "sempre use aspas simples nas referências no PowerShell" nunca chega ao modelo; o campo `antidoto_aplicado` afirma uma coisa que não acontece.

Como eliminar, passo a passo:
1. Ao migrar para `script` (G01), o anticorpo de aspas vira um teste: o `command` do n05 passa a referência como argumento único (sem shell, o `@` não é interpretado).
2. Calcular assinaturas reais (`sha256` do `erro`+`causa_raiz`) com a mesma função do banco.
3. Ajustar `pacote` para o escopo que o motor usa (ID do nó ou `ref`).
4. Verificar: teste que chama `InjectPreventiveContext(<escopo do nó>)` e vê o texto.

### G09 • BAIXO • Triagem e comandos divergentes; campos mortos

O gap encontrado: a triagem lista 6 `slash_command` e 6 `--etapa`; `comandos/` tem 1 arquivo (prefixo duplicado); `exec` não aceita `--etapa`. `limits.max_*`, `rollback_strategy: stash_changes` e `max_duration_sec` não são lidos pelo runner. `memoria_execucao.json` tem `sessoes: {}`.

Onde está: `triagem.json:34-84`; `pipeline.dag.json:47-52, 96`; `memoria_execucao.json:1-5`.

Evidência real: `ls skills/legoloop-agent-desktop/comandos` → 1 arquivo; `legoloop exec --help` sem `--etapa`; `grep -rn "max_duration_sec\|stash_changes" internal --include=*.go` (sem testes) → só `internal/plangen` e `internal/routedag/node.go:100` (geradores, não o runner).

Como interfere no resultado final: ruído e falsa expectativa de limite/rollback.

Como eliminar, passo a passo:
1. Remover os campos mortos ou implementar a leitura no runner.
2. Criar ou remover os slash commands; corrigir `legoloop-legoloop-`.
3. Teste: cada `slash_command` tem arquivo.

## 3. Melhorias e sugestões

### M01 • Teste de contrato com `agent-desktop` simulado

Qual é a melhoria/sugestão: um teste que substitui o executável `agent-desktop` por um programa de teste que devolve JSON fixo e roda os 6 nós `script` com `--allow-scripts`.

Onde deve ser implementada: `internal/artefato/agent_desktop_test.go`.

Como vai interferir no resultado final: prova o encadeamento sem mexer na área de trabalho real e cumpre `tdd_enforced`.

Plano passo a passo:
1. Criar o executável de teste (helper em Go) no `PATH` do teste.
2. Rodar o DAG.
3. Conferir cada artefato e o gate.

### M02 • Política de ações e lista de aplicações permitidas

Qual é a melhoria/sugestão: arquivo `politica.json` com as aplicações e ações permitidas; o nó de execução recusa o resto.

Onde deve ser implementada: `processos/legoloop-agent-desktop/politica.json` + nó `script` de validação.

Como vai interferir no resultado final: reduz o risco de ações destrutivas.

Plano passo a passo:
1. Definir o esquema.
2. Nó de validação antes do n05.
3. Teste com ação fora da lista.

### M03 • Subcomando Go `legoloop agent-desktop` como ponte

Qual é a melhoria/sugestão: encapsular a chamada ao binário npm (resolver caminho, evitar o launcher Node lento, validar versão).

Onde deve ser implementada: `internal/cli/agent_desktop.go`.

Como vai interferir no resultado final: contrato estável entre o DAG e a ferramenta externa.

Plano passo a passo:
1. Resolver o binário com `exec.LookPath`.
2. Checar `--version` mínima.
3. Repassar subcomandos e códigos de saída.

## 4. Hipóteses a verificar

- H1 • O modelo do `unit_no` escreve um JSON plausível sem rodar a ferramenta. Prova: executor fake com prompt capturado e `legoloop exec ... --allow-unit-no` com ação inofensiva (`status`).
- H2 • O launcher Node (+125 ms) pode estourar `limits.max_duration_sec` em nós curtos. Prova: medir `time agent-desktop status`.
- H3 • `requireRepoRoot` impede rodar o processo fora da raiz do git. Prova: `legoloop exec ... --workdir <subpasta>` e ler o erro `não é a raiz do repositório git` (`unit_run.go:424-434`).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | `unit_no` sem shell e sem `command`: não chama `agent-desktop` | `pipeline.dag.json`, `unit_claude.go` |
| G02 | CRÍTICO | `inputs` com `var.*` ignorados pelo `unit_no` | `pipeline.dag.json`, `unit.go` |
| G03 | ALTO | Ação real sem confirmação humana | `pipeline.dag.json` |
| G04 | ALTO | Árvore de acessibilidade na raiz, não ignorada | `pipeline.dag.json`, `.gitignore` |
| G05 | ALTO | Gates só de existência; permissão não verificada | `pipeline.dag.json` |
| G06 | MÉDIO | Ciclo da SKILL não implementado | `SKILL.md`, `pipeline.dag.json` |
| G07 | MÉDIO | Sem Spec, `spec_ref`, manual, teste e ponte Go | `pipeline.dag.json` |
| G08 | MÉDIO | Anticorpos nunca injetados; assinaturas fictícias | `anticorpos.json`, `antibodies.go` |
| G09 | BAIXO | Triagem divergente; campos mortos | `triagem.json`, `pipeline.dag.json` |

Contagem: CRÍTICO 2 • ALTO 3 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
