# Análise • processo `legoloop-studio-creator`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-creator/` (`pipeline.dag.json` 2 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-studio-creator/SKILL.md` e `comandos/legoloop-legoloop-studio-creator.md`.
- Código: `internal/cli/gemini_creator.go`, `internal/geminicreator/runner.go`, `types.go`, `internal/cli/jaula.go`, `onda.go`, `internal/runner/retry.go`, `isolated.go`, `internal/orchestrix/backends.go`.
- Referências: `ls docs/references/ref-legoloop-studio-apps` (`prompts_afunilamento.json`, `REFERENCIAS.json`, `spec_suite_studio_apps.md`, `spec_suite_studio_apps_v8.md`).

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-studio-creator/pipeline.dag.json` → `✓ legoloop-studio-creator v1.0.0 — 2 nós válidos, sem ciclos`.
- `bin/legoloop.exe studio-creator --conta x --spec a --mestre b` → `flag provided but not defined: -conta`, `exit=2` (falha no parser, antes de qualquer ação).
- `grep -rn 'legoloop-studio-creator' processos/*/pipeline.dag.json` fora da própria pasta → zero linhas.
- `grep -rl legoloop-studio-creator --include=*_test.go internal` → zero arquivos.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

O `run` do DAG do creator não foi disparado: ele abriria o Chrome 9222. A rodada de `run` que fiz em outros DAGs regravou `.gemini/flight_record.json` (ver `analise_legoloop-studio-apps.md`, seção 0).

Não verificado por execução: o envio real ao Gemini (exige Chrome 9222 logado e gasta cota). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós `script`, isolados (`execution.mode: isolated`):
- `n01_prevoo_bastao` (60 s): `legoloop studio-creator --alvo $ALVO --bastao $BASTAO --spec $SPEC --mestre $MESTRE --saida $SAIDA --dry-run --json`. Artefato `prevoo.json` (stdout).
- `n02_executar_gemini` (900 s): o mesmo comando sem `--dry-run`. Artefato `CREATOR_RECEIPT.json`.

O CLI (`internal/cli/gemini_creator.go:48`) chama `geminicreator.Executar`, grava `CREATOR_RECEIPT.json` em `--saida` e, com `--json`, imprime o recibo no stdout. Erro de item devolve exit 1 (`cmdGeminiCreator`, `runner.go:84-91`).

Quem chama: `legoloop exec legoloop-studio-creator` ou o slash command. O macroprocesso `legoloop-studio-apps` NÃO chama este processo: o `n03` dele roda o CLI direto, com outras flags.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • ALTO • Processo órfão e duplicado: o macroprocesso reimplementa o nó com flags diferentes (e inválidas)

O gap encontrado: nenhum DAG chama `legoloop-studio-creator`. O `n03_studio_creator` do `legoloop-studio-apps` monta o comando por conta própria e inclui `--conta $CONTA`, flag que o CLI não define. O DAG do creator, por sua vez, não passa `--perfil`, `--onda` nem `--prompts-afunilamento`, que o macroprocesso passa.

Onde está: `processos/legoloop-studio-apps/pipeline.dag.json` nó `n03`; `processos/legoloop-studio-creator/pipeline.dag.json`; `internal/cli/gemini_creator.go:98-119` (flags).

Evidência real: `grep -rn 'legoloop-studio-creator' processos/*/pipeline.dag.json` → só a pasta do próprio processo; `bin/legoloop.exe studio-creator --conta x ...` → `flag provided but not defined: -conta`.

Como interfere no resultado final: dois contratos para a mesma etapa, sem teste de equivalência. Quem corrige um não corrige o outro. A falha do `--conta` só apareceria em produção (relatório irmão: `analise_legoloop-studio-apps.md` G12).

Como eliminar, passo a passo:
1. Fazer o `n03` do `studio-apps` virar `subprocesso` com `ref: legoloop-studio-creator` (com `inputs` e `sub_artifact`), ou apagar este DAG e manter só o CLI.
2. Se mantiver os dois, acrescentar ao DAG do creator `--perfil $PERFIL`, `--onda $ONDA` e `--prompts-afunilamento`.
3. Teste em `internal/cli`: o comando de cada nó `script` do DAG passa pelo parser de flags do subcomando sem erro. `timeout 120s go test ./internal/cli -run DAG < /dev/null`.

### G02 • ALTO • Isolamento perde as saídas do Gemini (resposta, artefatos coletados, recibo real)

O gap encontrado: os dois nós usam `execution.mode: isolated`. O motor cria um worktree git temporário, roda o comando e só promove `output.artifact`. `--saida $SAIDA` aceita, pela jaula, ou um caminho dentro de `projetos/studio-apps` (relativo ao worktree: perdido no `cleanup`) ou um caminho absoluto dentro da pasta temporária (fora do repositório).

Onde está: `internal/runner/isolated.go:46,81,298`; `internal/cli/jaula.go:15-33`; `internal/cli/gemini_creator.go:124-134` (`pastasDoCreator`); `pipeline.dag.json` nós `n01`, `n02`.

Evidência real: `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/` (o worktree nasce sem a pasta); `CREATOR_RECEIPT.json` e `<slug>-resposta.md` são gravados em `--saida` (`SKILL.md`, "Saídas e Gates"). Relação: `analise_legoloop-studio-apps.md` G02.

Como interfere no resultado final: o artefato `CREATOR_RECEIPT.json` que sobra é o stdout do comando (`--json`), não o arquivo que o CLI gravou. O pacote `.zip` e as respostas do Gemini somem com o worktree ou ficam em pasta temporária sem dono. O nó seguinte (auditorias) não as encontra.

Como eliminar, passo a passo:
1. Trocar os dois nós para `execution.mode: inline` (o `n07b` do `studio-apps` já faz isso).
2. Fixar `--saida` em `projetos/studio-apps/<onda>/n03_studio_creator` e passar `--onda`.
3. Teste: nó do creator com executor falso confirma que `CREATOR_RECEIPT.json` existe em `projetos/...` após o nó.

### G03 • ALTO • `limits.max_attempts: 1` é ignorado; o `n02` fala duas vezes com o Gemini

O gap encontrado: o `n02` declara `max_attempts: 1`. O motor repete o nó em qualquer falha não permanente, até `MaxNodeRetries = 2`. Cada tentativa abre uma conversa nova no Gemini, envia 3 arquivos e roda as rodadas de melhoria.

Onde está: `internal/runner/retry.go:11,27`; `grep` de `max_attempts` zerado (seção 0); anticorpo 2 ("duas aplicações criadas na mesma conversa").

Evidência real: o `grep` e o laço `for attempt := 1; attempt <= MaxNodeRetries`.

Como interfere no resultado final: um timeout no meio da conversa (900 s) gera uma segunda conversa e um segundo app, consumindo cota. O anticorpo 2 cobre só o reuso da aba, não a repetição pelo motor.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts` (padrão 2).
2. Teste: executor falso com `max_attempts: 1` → uma chamada. `timeout 60s go test ./internal/runner -run Andon < /dev/null`.
3. Marcar o `n02` como falha permanente quando o recibo tiver `status: erro` (já existe `IsPermanent`).

### G04 • MÉDIO • Gate `exit_code == 0` não confere o conteúdo do recibo

O gap encontrado: o `n02` aprova com exit 0. O recibo tem `itens[].status` (`concluido`, `erro`, `dry-run`) e `dry_run`. O gate não lê nenhum deles. O `n01` (pré-voo) grava `status: dry-run`, correto, mas nada impede que o `n02` receba `--dry-run` por engano.

Onde está: `pipeline.dag.json` (`output.gate` dos dois nós); `internal/geminicreator/types.go:97-117` (campos do recibo).

Evidência real: `grep -n '"gate"' pipeline.dag.json` → `exit_code == 0` em `output` e em `verification` dos dois nós. O CLI já devolve exit 1 quando o item falha (`runner.go:84-91`), então o risco é o recibo vazio ou em `dry-run`.

Como interfere no resultado final: um recibo sem itens ou em `dry-run` passa como "criado".

Como eliminar, passo a passo:
1. Gate do `n02`: `exit_code == 0 && has_pattern('CREATOR_RECEIPT.json','"dry_run":\s*false') && !has_pattern('CREATOR_RECEIPT.json','"status":\s*"erro"')`.
2. Teste com recibo `dry-run` esperando reprovação.

### G05 • MÉDIO • SKILL aponta a spec mestre antiga e traz caminhos absolutos de um usuário

O gap encontrado: o exemplo da SKILL usa `--mestre "C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps\spec_suite_studio_apps.md"`. O macroprocesso e o anticorpo do `studio-apps` usam `spec_suite_studio_apps_v8.md` (a antiga trazia `#A3E635` fixo). A SKILL também fixa `C:\Users\trcnologia\Desktop\APPS\Apps Analistas` e `--rodadas 2`.

Onde está: `skills/legoloop-studio-creator/SKILL.md`, bloco "Execução unitária no Chrome 9222"; `ls docs/references/ref-legoloop-studio-apps` (existem os dois arquivos).

Evidência real: leitura da SKILL; o anticorpo `Removido #A3E635 fixo da Spec V8` em `processos/legoloop-studio-apps/ANTICORPOS.md`.

Como interfere no resultado final: quem copiar o exemplo envia ao Gemini a spec antiga e gera apps todos da mesma cor (o defeito que a V8 corrigiu).

Como eliminar, passo a passo:
1. Trocar o exemplo para `spec_suite_studio_apps_v8.md` e usar caminhos relativos ou variáveis.
2. Teste que varre `skills/*/SKILL.md` atrás de `C:\Users\` (caminho absoluto de usuário) e falha.

### G06 • MÉDIO • Número de rodadas depende do diretório atual

O gap encontrado: sem `--rodadas`, `--correcoes` nem `--prompts-afunilamento`, o CLI usa 2 rodadas só se `ResolverCaminhoPromptsPadrao(".")` não achar o arquivo. Ou seja, o comportamento muda conforme o cwd. O DAG não passa nenhum dos três.

Onde está: `internal/cli/gemini_creator.go:86`; `pipeline.dag.json` (comandos dos dois nós).

Evidência real: trecho de `parseFlagsGeminiCreator`: `if cfg.RodadasAprimoramento < 0 && ... && geminicreator.ResolverCaminhoPromptsPadrao(".") == "" { cfg.RodadasAprimoramento = 2 }`. O `n03` do `studio-apps` já passa o caminho explícito justamente por isso (SKILL do `studio-apps`).

Como interfere no resultado final: o mesmo DAG gera apps com perfis de melhoria diferentes conforme a pasta onde roda (worktree, pasta estéril, raiz).

Como eliminar, passo a passo:
1. Acrescentar `--prompts-afunilamento docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json` aos dois comandos.
2. Teste de contrato: o comando do nó contém a flag (padrão de `TestN03PassaOCaminhoExplicito...` em `internal/cli/studio_audit_dag_test.go:105`).

### G07 • MÉDIO • Variáveis não declaradas; sem teste do DAG; triagem aponta comando inexistente

O gap encontrado:
- `$ALVO`, `$BASTAO`, `$SPEC`, `$MESTRE`, `$SAIDA` não são declaradas. Variável ausente vira vazia (`internal/orchestrix/backends.go:290`). O `n01` (dry-run) é o único escudo e funciona como pré-voo: `--alvo ""` é recusado por `ValidarAlvo`.
- Nenhum teste carrega este DAG (`grep -rl legoloop-studio-creator --include=*_test.go` → zero).
- `triagem.json` aponta `/legoloop-studio-creator-prevoo`; em `comandos/` só existe `legoloop-legoloop-studio-creator.md` (nome com prefixo duplicado).

Onde está: `pipeline.dag.json`; `triagem.json` (etapa `n01_prevoo_bastao`); `skills/legoloop-studio-creator/comandos/`.

Evidência real: leitura dos três; `ls skills/legoloop-studio-creator/comandos`.

Como interfere no resultado final: o roteamento da triagem para o pré-voo cai no vazio; erros de contrato do DAG não são pegos antes da execução.

Como eliminar, passo a passo:
1. Declarar as variáveis obrigatórias (bloco `requisitos`) e tornar variável vazia um erro em `backends.go:290`.
2. Criar `comandos/legoloop-studio-creator-prevoo.md` ou remover o slash da triagem.
3. Criar teste de DAG com `ValidateProvenance` e flags do parser.

### G08 • BAIXO • Anticorpos aplicados só no código; memória vazia; sem `memoria`

O gap encontrado: os dois anticorpos (`preencherIdentidade`, nova conversa limpa) têm efeito no código Go (`internal/geminicreator/parser.go:156`), não em nó do DAG. `memoria_execucao.json` tem `sessoes: {}` desde 2026-11-30.

Onde está: `anticorpos.json`, `memoria_execucao.json`.

Evidência real: `grep -n 'func preencherIdentidade' internal/geminicreator/parser.go` → linha 156; `cat memoria_execucao.json`.

Como interfere no resultado final: baixo; os anticorpos têm teste no pacote (`ls internal/geminicreator | grep -c _test` → 11). A memória não acumula o que já foi criado.

Como eliminar, passo a passo:
1. Alimentar `memoria_execucao.json` ao fim do `n02` com slug e SHA do bastão.
2. Registrar anticorpo para G03 (`legoloop anticorpos registrar`).

## 3. Melhorias e sugestões

### M01 • Idempotência por slug
Qual é a melhoria: antes de abrir conversa, conferir se o recibo do slug já existe e está `concluido`.
Onde: `internal/geminicreator/runner.go` (`executarItem`).
Como vai interferir: repetição do motor não duplica app.
Plano: 1. Ler `CREATOR_RECEIPT.json` do `--saida`. 2. Pular o item concluído. 3. Teste com driver falso.

### M02 • Teste de DAG para todo `processos/*`
Qual é a melhoria: teste que roda `ValidateProvenance` e o parser de flags em cada DAG.
Onde: `internal/cli/studio_audit_dag_test.go`.
Como vai interferir: pega G01 e G07 de uma vez.
Plano: 1. Listar `processos/*/pipeline.dag.json`. 2. Para cada `script` `legoloop`, chamar o subcomando com `--help`.

### M03 • Pré-voo de sessão Google
Qual é a melhoria: o `n01` chamar `browser-automation verificar` antes do dry-run.
Onde: novo nó `n00` no DAG.
Como vai interferir: a falha de login aparece antes de gastar o bastão.
Plano: 1. Acrescentar nó script. 2. Gate no `BROWSER_SESSION.json`.

## 4. Hipóteses a verificar

- H1: o motor repete o `n02` após timeout e abre segunda conversa. Provar: driver falso que falha uma vez, contando conversas abertas (teste em `internal/orchestrix`).
- H2: `--saida` absoluta em `%TEMP%` passa na jaula, mas o arquivo some quando o usuário limpa a pasta temporária. Provar: executar o `n01` real (dry-run) com `--saida` em `%TEMP%` e listar.
- H3: `bin/legoloop.exe` (07/12 17:01) pode ser anterior ao código; recompilar e repetir o comando de `--conta`.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | ALTO | Processo órfão; macro reimplementa com flag inválida | studio-apps n03, gemini_creator.go:98 |
| G02 | ALTO | Isolamento perde as saídas | isolated.go:46,81,298 |
| G03 | ALTO | `max_attempts` ignorado; segunda conversa | retry.go:11 |
| G04 | MÉDIO | Gate não lê o recibo | pipeline.dag.json |
| G05 | MÉDIO | SKILL com spec antiga e caminho absoluto | SKILL.md |
| G06 | MÉDIO | Rodadas dependem do cwd | gemini_creator.go:86 |
| G07 | MÉDIO | Variáveis, teste e triagem | pipeline.dag.json, triagem.json |
| G08 | BAIXO | Anticorpos só em código; memória vazia | anticorpos.json |

Contagem: CRÍTICO 0 • ALTO 3 • MÉDIO 4 • BAIXO 1 • Melhorias 3.
