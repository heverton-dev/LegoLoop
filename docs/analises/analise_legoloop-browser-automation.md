# Análise • processo `legoloop-browser-automation`

Data: 2026-12-08 • Modo: somente leitura.

## 0. Escopo, método e limites

Lido, linha a linha:
- `processos/legoloop-browser-automation/`: `pipeline.dag.json` (219 linhas, 3 nós), `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`. Não há `*.studio.json`.
- `skills/legoloop-browser-automation/SKILL.md` e `comandos/legoloop-legoloop-browser-automation.md`.
- `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md` (ACs e matriz Q1..Q4); existem também INTENT, PLAN, ROUTE e o manual `docs/manuals/2026-12-01_MANUAL_BROWSER_AUTOMATION.md`.
- Código chamado: `internal/cli/browser_automation.go` (303 linhas), `internal/browser/browser.go`, `sessao.go`, `perfis.go`.
- Motor: `internal/orchestrix/backends.go` (`runScript`, `expandArgs`), `internal/runner/runner.go` e `isolated.go` (isolamento, `promoteArtifact`), `retry.go`, `internal/artefato/trace.go`.

Comandos reais executados (leitura):
- `./bin/legoloop.exe validate processos/legoloop-browser-automation/pipeline.dag.json` → `✓ legoloop-browser-automation v1.0.0 — 3 nós válidos, sem ciclos` (camadas n01 → n02 → n03).
- `./bin/legoloop.exe browser-automation` (sem argumentos) → lista os 5 subcomandos `listar selecionar atual abrir verificar`.
- `./bin/legoloop.exe browser-automation abrir --perfil "" --porta "" --json` → `invalid value "" for flag -porta: parse error` + `Usage of browser-automation abrir:` (falha no parse, antes de abrir qualquer janela).
- `go test -count=1 ./internal/browser/` → `ok  …/internal/browser 0.810s` (verificação passou).
- `ls docs/intents docs/plans docs/routes docs/specs` para os 4 caminhos de `upstream_signatures` → os 4 existem.
- `git check-ignore -v contas.json abertura.json BROWSER_SESSION.json` → `NAO-IGNORADO` nos três.
- `cmp` Cofre × repositório da SKILL → IGUAL (verificação passou).

Limite honesto: não executei `listar`, `abrir` (abriria o Chrome) nem `verificar` (conecta ao navegador logado no Google). O que só a execução prova está na seção 4.

O processo é o mais sólido deste lote: tem Spec com ACs, `spec_ref` real, testes Go, `$VAR` no formato certo, manual e SKILL coerente. Os gaps abaixo são reais, mas menores.

## 1. Como o processo funciona hoje (resumo)

Três nós `script`, DAG v2, todos `execution.mode: isolated`, `routing: manual/none`.

- n01 `legoloop browser-automation listar --json` → `contas.json` (stdout vira o artefato).
- n02 `legoloop browser-automation abrir --perfil $PERFIL --porta $PORTA --json` → `abertura.json`.
- n03 `legoloop browser-automation verificar --url $URL --saida $SAIDA --json` → `BROWSER_SESSION.json`.

Por código (`runner.go:340-345`, `isolated.go:25-104`), cada nó isolado roda numa worktree git (`git worktree add --detach HEAD`) ou cópia temporária; após o gate, só o `output.artifact` volta ao diretório principal (`runner.go:450-457`, `promoteArtifact`).

Quem chama: `legoloop exec legoloop-browser-automation`; a peça também é reusada por `studio-creator` (SKILL, "Saídas e Gates").

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Sem `--var PORTA`, o n02 falha no parse da flag e o processo para

O gap encontrado: o n02 passa `--porta $PORTA`. O motor troca `$PORTA` pelo valor de `--var` ou, na falta, pela variável de ambiente (que não existe) e entrega string vazia. A CLI declara `--porta` como inteiro.

Onde está: `pipeline.dag.json:91-93` (n02); `internal/orchestrix/backends.go:284-298` (`expandArgs`); `internal/cli/browser_automation.go:147-155` (`fs.Int("porta", 0, ...)`).

Evidência real:
- `backends.go:287-296`: `os.Expand(a, ...)` devolve `o.Vars[k]` ou `os.Getenv(k)`; variável ausente vira `""` sem erro.
- Comando real: `legoloop browser-automation abrir --perfil "" --porta "" --json` → `invalid value "" for flag -porta: parse error` (saída copiada acima).
- Nenhum documento (SKILL, DAG, manual) cita `--var PORTA=9222` como obrigatório.

Como interfere no resultado final: quem roda `legoloop exec legoloop-browser-automation` sem declarar `PORTA` vê o n01 passar e o n02 falhar duas vezes (2 tentativas), com mensagem de flag em vez de "falta variável PORTA". O recibo `BROWSER_SESSION.json` nunca nasce.

Como eliminar, passo a passo:
1. Em `expandArgs` (`backends.go:284`), tratar variável ausente ou vazia como erro: `a variável $PORTA não tem valor` (comportamento que `runner/artefatos_vars.go` `expandirTexto` já tem).
2. Declarar no DAG um bloco de entradas (`PERFIL`, `PORTA` padrão 9222, `URL`, `SAIDA`) e deixar `exec` aplicar os padrões antes de rodar.
3. Alternativa mínima: remover `--porta $PORTA` e `--perfil $PERFIL` do `command` e usar o estado salvo (`resolverAlvoBrowser` já lê `~/.legoloop/browser_state.json`).
4. Verificar: `legoloop exec legoloop-browser-automation --allow-scripts` sem `--var` deve parar com mensagem clara; com `--var PORTA=9222` o n02 passa.

### G02 • ALTO • `contas.json` (com e-mails das contas Google) é gravado na raiz do repositório e não é ignorado pelo git

O gap encontrado: o n01 grava a lista de contas no artefato `contas.json`, na raiz do projeto. Cada item tem o campo `email`. O `.gitignore` não cobre esse arquivo nem `abertura.json` e `BROWSER_SESSION.json`.

Onde está: `pipeline.dag.json:40-42, 60-63` (artefato na raiz); `internal/browser/perfis.go:21-24` (`Email string \`json:"email"\``); `.gitignore`.

Evidência real:
- `git check-ignore -v contas.json abertura.json BROWSER_SESSION.json` → `NAO-IGNORADO` nos três.
- O histórico do repositório tem commits `chore: sincronizar N arquivos do repositório` (por exemplo `9decf76` com 312 arquivos), que podem incluir arquivos novos da raiz.

Como interfere no resultado final: os e-mails das contas ficam em arquivo rastreável. Um commit automático de sincronização os leva ao repositório (dado pessoal). É risco de vazamento, não falha funcional.

Como eliminar, passo a passo:
1. Mudar os artefatos para uma pasta ignorada: `out/browser-automation/contas.json`, `.../abertura.json`, `.../BROWSER_SESSION.json` (atualizar `output.artifact`, `context_out`, `context_in` e os consumidores que leem `BROWSER_SESSION.json`).
2. Acrescentar a pasta ao `.gitignore`.
3. Mascarar o e-mail na saída de `listar` quando não for pedido (`a***@dominio`), mantendo o valor completo só em memória.
4. Verificar: `git check-ignore -v out/browser-automation/contas.json` mostra a regra.

### G03 • ALTO • O login humano não tem etapa no DAG; o n03 falha com exit 1 e repete sem dar tempo ao humano

O gap encontrado: a SKILL diz que o primeiro login de cada conta é humano e que, se a página pedir login, o processo interrompe com `login_necessario` (exit 1). O DAG não tem `stop_gate` entre o n02 e o n03.

Onde está: `SKILL.md:14, 46`; `pipeline.dag.json:146-206` (n03); `internal/cli/browser_automation.go:233-243` (`reportarVerificacaoBrowser`).

Evidência real: `browser_automation.go:234-241`: `ErrSessaoBloqueada` → mensagem "login humano necessário…" e `return 1`. `grep -c stop_gate pipeline.dag.json` → 0. O runner repete o nó que sai com código diferente de zero (`runner/retry.go:19-30`, 2 tentativas, sem pausa).

Como interfere no resultado final: na primeira execução de cada conta o processo falha por desenho, depois de abrir a janela. O humano não recebe o prompt dentro do fluxo; precisa rodar `verificar` à mão depois.

Como eliminar, passo a passo:
1. Inserir `n02b_login_humano` (`type: stop_gate`, gate `prompt('Conclua o login na janela do Chrome e confirme')`) entre n02 e n03; `spec_ref` AC-E02.2.
2. Gravar `out/browser-automation/LOGIN_CONFIRMADO.json` (quem e quando) como `context_in` do n03.
3. Em `exec --non-interactive`, o nó recusa com mensagem clara (`nonIntPrompter`, `runner.go`).
4. Verificar: primeira execução com conta sem login pausa e retoma sem repetir o n02.

### G04 • ALTO • O Chrome sobe com `--remote-allow-origins=*`

O gap encontrado: a lista de argumentos do navegador inclui `--remote-allow-origins=*` junto com a porta de depuração. Isso libera conexões WebSocket CDP de qualquer origem (página web) ao navegador, que tem contas Google logadas.

Onde está: `internal/browser/browser.go:93-103` (`ConstruirArgs`).

Evidência real: `browser.go:100`: `"--remote-allow-origins=*"`.

Como interfere no resultado final: uma página qualquer aberta na mesma máquina pode tentar conectar a `ws://127.0.0.1:9222/...` e controlar a sessão autenticada. O risco é local, mas o alvo é sensível (Google, Gemini).

Como eliminar, passo a passo:
1. Trocar `*` pela origem exata que o cliente usa (`http://127.0.0.1:<porta>`), se o cliente CDP do `internal/browser` precisar de origem.
2. Fixar também `--remote-debugging-address=127.0.0.1`.
3. Teste Go em `browser_test.go`: `ConstruirArgs` não pode conter `allow-origins=*`.
4. Verificar: `go test ./internal/browser` e abrir o navegador, confirmando que `verificar` ainda conecta.

### G05 • MÉDIO • `max_attempts: 1` é ignorado: n02 e n03 rodam 2 vezes quando falham

O gap encontrado: os três nós declaram `limits.max_attempts: 1`; o motor repete 2 vezes qualquer nó com falha não permanente.

Onde está: `pipeline.dag.json:54-57, 115-118, 176-179`; `internal/runner/retry.go:11,19`.

Evidência real: `retry.go:11`: `const MaxNodeRetries = 2`. `grep -rn "max_attempts\|MaxAttempts" internal --include=*.go` (sem testes) → 0 linhas.

Como interfere no resultado final: o n02 (abrir janela) pode abrir o navegador duas vezes (G06). A promessa de uma tentativa não vale.

Como eliminar, passo a passo:
1. `retry.go`: ler `n.Limits.MaxAttempts` (padrão 2).
2. Teste: executor fake que falha com `max_attempts: 1` → `Execute` chamado 1 vez.
3. Verificar: `go test ./internal/runner -run Andon`.

### G06 • MÉDIO • `abrir` não checa se a porta já está aberta e o n03 já sabe abrir o navegador

O gap encontrado: `AbrirPersistente` só chama `Start()` e retorna; não usa `PortaAberta` nem espera o CDP responder. O `VerificarSessao` (n03) já abre o navegador se a porta estiver fechada, com `EsperaAbertura`. O n02 é redundante e pode duplicar janela.

Onde está: `internal/browser/browser.go:145-172` (`AbrirPersistente`), `:53-56` (`PortaAberta`); `internal/browser/sessao.go:50-53, 100-138` (`OpcoesVerificacao.AbrirNavegador`, `EsperaAbertura`).

Evidência real: `browser.go:167-169`: `iniciar = func(...) error { return exec.Command(bin, a...).Start() }`; nenhuma chamada a `PortaAberta` dentro de `AbrirPersistente`. `emitirSaidaAbrirBrowser` imprime `"status": "aberto"` assim que o processo inicia.

Como interfere no resultado final: o gate do n02 (`exit_code == 0`) passa mesmo se o Chrome fechar um segundo depois. Em reexecução, abre outra janela do mesmo perfil.

Como eliminar, passo a passo:
1. Em `AbrirPersistente`, sondar `PortaAberta(opts.Porta)` antes; se aberta, devolver sem iniciar outro processo e marcar `"status":"ja_aberto"`.
2. Depois do `Start()`, esperar a porta (até `EsperaAbertura`) e falhar com erro claro se não subir.
3. Decidir se o n02 sai do DAG (o n03 abre o navegador) ou se o n03 só verifica.
4. Verificar: teste com `IniciarProcesso` falso e `go test ./internal/browser`.

### G07 • MÉDIO • Gates só de código de saída: lista vazia de contas passa; ACs sem nó

O gap encontrado: os 3 gates são `exit_code == 0`. Um `listar` com zero contas devolve exit 0 e o n02 segue. Os ACs `AC-E01.2`, `AC-E03.1`, `AC-E04.1` e `AC-E05.1` da Spec não têm nó com `spec_ref`; `selecionar` e `atual` não têm nó.

Onde está: `pipeline.dag.json:62, 123, 184` (gates) e `:74, 135, 196` (`spec_ref`); `docs/specs/2026-12-01_SPEC_BROWSER_AUTOMATION.md:117, 133, 139, 145`; `internal/artefato/trace.go:45-49`.

Evidência real: `trace.go:45`: `for _, ac := range c.ACs { if !refs[ac] { out = append(out, ac) } }` marca como órfão todo AC sem nó. A Spec define 7 ACs; o DAG cobre `AC-E01.1`, `AC-E02.1`, `AC-E02.2`.

Como interfere no resultado final: o rastro Spec→DAG mostra 4 ACs órfãos; o processo pode "passar" sem nenhuma conta disponível.

Como eliminar, passo a passo:
1. n01: gate `exit_code == 0 && has_pattern('<artefato>','"email"')`.
2. Acrescentar nó `selecionar` (AC-E01.2) antes do n02, gravando `perfil_ativo.json`; `abrir` passa a ler dele (resolve o G01 sem `$PERFIL`).
3. Mapear AC-E03.1, E04.1 e E05.1 para nós ou para teste (ver M01).
4. Verificar: `go test ./internal/artefato` com a Spec e o DAG.

### G08 • MÉDIO • Variáveis não declaradas e artefatos soltos na raiz

O gap encontrado: `PERFIL`, `PORTA`, `URL`, `SAIDA` não aparecem em nenhuma seção de entradas. Os artefatos `contas.json`, `abertura.json` e `BROWSER_SESSION.json` ficam na raiz do projeto, fora de `out/`, e o `--saida $SAIDA` grava outro `BROWSER_SESSION.json` em outro lugar (o gate confere o da raiz).

Onde está: `pipeline.dag.json:91-93, 152-154, 161-162, 183`.

Evidência real: `browser_automation.go:213-230`: `--saida` grava em `opts.DirSaida`; o artefato do DAG é `BROWSER_SESSION.json` relativo ao diretório do nó e vem do stdout (`runScript` grava stdout se o arquivo não existe: `backends.go:261-262`). Os dois arquivos podem diferir.

Como interfere no resultado final: o consumidor `studio-creator` pode ler um recibo em um lugar e o gate conferir outro.

Como eliminar, passo a passo:
1. Fixar `SAIDA` igual à pasta do artefato e remover a variável, ou ler o artefato de `$SAIDA/BROWSER_SESSION.json` com `output.artifact` igual.
2. Declarar as variáveis na SKILL e no DAG (ver G01).
3. Verificar: `diff` do recibo da raiz com o de `--saida` após uma execução real.

### G09 • BAIXO • Triagem e comandos: slash commands sem arquivo; `flag_cli` fora do padrão

O gap encontrado: a triagem lista `/legoloop-browser-automation-listar`, `-abrir` e `/legoloop-browser-automation` (para `verificar`). `comandos/` tem 1 arquivo (`legoloop-legoloop-browser-automation.md`, prefixo duplicado). `flag_cli` usa `listar|abrir|verificar`, enquanto os demais processos usam `--etapa <id>`.

Onde está: `triagem.json:12-45`; `skills/legoloop-browser-automation/comandos/`.

Evidência real: `ls skills/legoloop-browser-automation/comandos` → 1 arquivo.

Como interfere no resultado final: o roteador sugere comandos sem arquivo.

Como eliminar, passo a passo:
1. Criar os 5 comandos (um por subcomando) ou remover os `slash_command` sem arquivo.
2. Corrigir `legoloop-legoloop-` no nome.
3. Teste: cada `slash_command` tem arquivo em `comandos/`.

### G10 • BAIXO • Anticorpos vazios

O gap encontrado: `anticorpos.json` com listas vazias; `ANTICORPOS.md` `total_anticorpos: 0`.

Onde está: `processos/legoloop-browser-automation/ANTICORPOS.md:4`, `anticorpos.json:1-6`.

Evidência real: leitura integral dos dois arquivos.

Como interfere no resultado final: G01..G04 não têm barreira preventiva.

Como eliminar, passo a passo:
1. Registrar: "nunca gravar e-mail de conta em arquivo rastreado", "nunca subir o CDP com `allow-origins=*`", "nunca deixar variável de `command` vazia".
2. Espelhar em `ANTICORPOS.md`.
3. Verificar: `grep -c pacote ANTICORPOS.md` > 0.

## 3. Melhorias e sugestões

### M01 • Teste de contrato DAG × Spec × CLI

Qual é a melhoria/sugestão: um teste que confere (a) cada `command` do DAG faz parse sem erro nas flags da CLI com valores de exemplo, (b) todo AC da Spec tem nó ou teste.

Onde deve ser implementada: `internal/artefato/browser_automation_test.go`.

Como vai interferir no resultado final: G01 e G07 viram falha de CI.

Plano passo a passo:
1. Extrair o parse de flags de `cmdBrowserAbrir`/`cmdBrowserVerificar` para função testável.
2. Rodar com os argumentos expandidos do DAG.
3. Cruzar ACs da Spec com `spec_ref` e `go test`.

### M02 • Recibo com carimbo e validade

Qual é a melhoria/sugestão: `BROWSER_SESSION.json` com `validade_ate` (ex.: 15 minutos) e os consumidores recusando recibo vencido.

Onde deve ser implementada: `internal/browser/sessao.go` (`ReciboSessao`) e `studio-creator`.

Como vai interferir no resultado final: o recibo antigo não autoriza uma nova automação.

Plano passo a passo:
1. Acrescentar o campo e preenchê-lo em `VerificarSessao`.
2. Validar no consumidor.
3. Teste com relógio injetado (`Agora`, já existe).

### M03 • Modo "só verificar" para não abrir janela

Qual é a melhoria/sugestão: flag `--sem-abrir` em `verificar`, falhando se a porta estiver fechada.

Onde deve ser implementada: `internal/cli/browser_automation.go` e `OpcoesVerificacao`.

Como vai interferir no resultado final: uso em CI e em nós de verificação sem efeito colateral.

Plano passo a passo:
1. Acrescentar a flag.
2. Passar `AbrirNavegador: nil` quando ativa.
3. Teste com porta fechada.

## 4. Hipóteses a verificar

- H1 • A worktree isolada não enxerga `~/.legoloop/browser_state.json` diferente do principal (usa `HOME`, que passa pelo `sterileEnv`). Prova: nó isolado com `atual --json` (somente leitura).
- H2 • `verificar` com porta fechada abre o Chrome e espera até `EsperaAbertura`. Prova: rodar `verificar` em máquina de teste com `timeout 60s`.
- H3 • Duas execuções seguidas do n02 abrem duas janelas. Prova: contar processos `chrome` com a porta 9222 antes e depois.
- H4 • (resolvida) `git log --all --oneline -- contas.json abertura.json BROWSER_SESSION.json` não devolveu nenhum commit: os três arquivos nunca foram commitados. O risco de G02 é de futuro, não de histórico.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
| :--- | :--- | :--- | :--- |
| G01 | CRÍTICO | Sem `--var PORTA`, n02 falha no parse da flag | `pipeline.dag.json`, `backends.go` |
| G02 | ALTO | `contas.json` com e-mails na raiz, não ignorado | `pipeline.dag.json`, `.gitignore` |
| G03 | ALTO | Login humano sem etapa; n03 repete sem pausa | `pipeline.dag.json`, `browser_automation.go` |
| G04 | ALTO | `--remote-allow-origins=*` no Chrome | `internal/browser/browser.go` |
| G05 | MÉDIO | `max_attempts: 1` ignorado | `pipeline.dag.json`, `retry.go` |
| G06 | MÉDIO | `abrir` não checa porta; n02 redundante | `browser.go`, `sessao.go` |
| G07 | MÉDIO | Gates fracos; ACs e subcomandos sem nó | `pipeline.dag.json`, `trace.go` |
| G08 | MÉDIO | Variáveis não declaradas; recibo em dois lugares | `pipeline.dag.json` |
| G09 | BAIXO | Triagem e comandos divergentes | `triagem.json` |
| G10 | BAIXO | Anticorpos vazios | `ANTICORPOS.md` |

Contagem: CRÍTICO 1 • ALTO 3 • MÉDIO 4 • BAIXO 2 • Melhorias 3.
