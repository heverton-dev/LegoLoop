# Análise • processo `legoloop-studio-discovery`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-discovery/` (`pipeline.dag.json` 4 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-studio-discovery/SKILL.md` e `comandos/legoloop-legoloop-studio-discovery.md`.
- Código: `internal/cli/studio_discovery.go`, `internal/studiodiscovery/` (`runner.go`, `manifesto.go`, `auditor.go`), `internal/studioapps/preparar_onda.go`, `internal/cli/jaula.go`, `onda.go`, `internal/runner/retry.go`, `isolated.go`, `internal/brain/antibodies.go`.

Comandos executados (leitura, nenhum grava arquivo; todos falham no parser):
- `bin/legoloop.exe validate processos/legoloop-studio-discovery/pipeline.dag.json` → `✓ ... nós válidos, sem ciclos` (camadas 1 a 4).
- `bin/legoloop.exe studio-discovery manifesto --entrada x.json --saida y --json` → `studio-discovery manifesto: informe --entrada ARQ e --categoria CAT`, `exit=2`.
- `bin/legoloop.exe studio-discovery ranquear --entrada candidatos.json --existentes catalogo.json --limite 10 --json` → `flag provided but not defined: -existentes`, `exit=2`.
- `bin/legoloop.exe studio-discovery executar --dir x --alvo local --json` → `studio-discovery executar: informe --categoria CAT`, `exit=2`.
- `grep -rl legoloop-studio-discovery --include=*_test.go internal` → zero arquivos.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Não executei o DAG nem a descoberta no Chrome (exige 9222 e pesquisa). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Quatro nós `script`, `isolated`, em cadeia:
- `n01_planejar_onda`: `studio-discovery planejar --vertical $VERTICAL --categoria $CATEGORIA --ancora $ANCORA --json` → `plano_descoberta.json`.
- `n02_ranquear_candidatos`: `ranquear --entrada $CANDIDATOS --limite 10 --json` → `ranking_top10.json`.
- `n03_gerar_manifesto_onda`: `manifesto --entrada ranking_top10.json --saida $SAIDA --json` → `wave_manifest.json`.
- `n04_auditar_lote`: `auditar --dir $SAIDA --manifesto wave_manifest.json --json` → `DISCOVERY_RECEIPT.json`.

O macroprocesso `legoloop-studio-apps` NÃO chama este DAG: o `n02` dele roda `studio-apps preparar-onda`, que despacha para o código Go (`internal/studioapps/preparar_onda.go:36-96`). O DAG vale para uso direto (`legoloop exec legoloop-studio-discovery`) ou pelo slash command.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O `n03` não passa `--categoria`; o comando sai com 2 e o processo para

O gap encontrado: `manifesto` exige `--entrada` e `--categoria`. O comando do `n03` só passa `--entrada`, `--saida` e `--json`.

Onde está: `processos/legoloop-studio-discovery/pipeline.dag.json` nó `n03_gerar_manifesto_onda` (campo `command`); `internal/cli/studio_discovery.go` (função `parseFlagsDiscoveryManifesto`, teste `strings.TrimSpace(opts.Categoria) == ""`).

Evidência real: `bin/legoloop.exe studio-discovery manifesto --entrada x.json --saida y --json` → `informe --entrada ARQ e --categoria CAT`, `exit=2`.

Como interfere no resultado final: a cadeia pára no `n03` (e o motor repete o nó uma vez, G05). O `wave_manifest.json` e o `DISCOVERY_RECEIPT.json` nunca são gerados pelo DAG. O `legoloop-studio-apps` só funciona nesta etapa porque contorna o DAG pelo código Go.

Como eliminar, passo a passo:
1. No `command` do `n03`, acrescentar `"--categoria", "$CATEGORIA"` (e `--vertical $VERTICAL --ancora $ANCORA`, que o `manifesto` aceita).
2. Teste em `internal/cli`: para cada nó `script` com `legoloop` no DAG, o parser de flags do subcomando aceita o `command` (padrão de `studio_audit_dag_test.go`).
3. Verificar: `bin/legoloop.exe studio-discovery manifesto --entrada ARQ --categoria CAT --saida DIR --json` não pode devolver exit 2.

### G02 • ALTO • Nenhum nó produz o universo de candidatos nem os N+1 arquivos que o `n04` audita

O gap encontrado: o `n02` lê `$CANDIDATOS` (50 candidatos) de um arquivo que nenhum nó gera. O `n04` confere `N` specs e `1` bastão em `$SAIDA`; o `manifesto` só grava `wave_manifest.json`. A descrição do DAG cita "descoberta de mercado" e "verificação opcional de sessão Chrome 9222 via legoloop-browser-automation"; nenhum nó faz pesquisa, gera specs ou verifica sessão.

Onde está: `pipeline.dag.json` nós `n01`, `n02`, `n04` (campo `name` do `n01`); `internal/studiodiscovery/manifesto.go:37` (só grava o JSON); `internal/studiodiscovery/auditor.go:106,119-123` (violações "spec ausente" e "handoff ausente").

Evidência real: `grep -n 'gravarJSONAtomico' manifesto.go` → uma gravação (o manifesto); `auditor.go` acrescenta `AC-BATCH-001: spec ausente ...` quando o arquivo não existe.

Como interfere no resultado final: mesmo com G01 corrigido, o `n04` reprova (exit 1, `ErrAuditoriaReprovada`) a menos que o operador ponha os N+1 arquivos em `$SAIDA` antes. O processo é, na prática, o "pós-processamento" de uma pesquisa feita fora dele, sem dizer isso.

Como eliminar, passo a passo:
1. Decidir o escopo: (a) declarar no DAG e na SKILL que `$CANDIDATOS` e os N+1 `.md` são entradas externas e exigi-los num pré-voo (`n00`), ou (b) acrescentar nós que os produzem (por exemplo `studio-discovery executar --alvo chrome`).
2. Se (a), mudar o `name` do `n01` e a `description` para o que o DAG faz e criar o `n00_prevoo` que confere os arquivos.
3. Teste: DAG sem os arquivos falha no `n00` com mensagem clara, e não no `n04`.

### G03 • ALTO • Contratos mortos: `plano_descoberta.json` não é lido e o anticorpo AC-DIFF-SPEC-001 não é aplicado

O gap encontrado:
- O `n02` declara `context_in: ["plano_descoberta.json"]`, mas o comando `ranquear` não lê esse arquivo (só `--entrada $CANDIDATOS`). O `n01` não alimenta nenhum nó.
- A SKILL e o anticorpo AC-DIFF-SPEC-001 mandam filtrar candidatos contra o catálogo existente com `--existentes catalogo.json`. O CLI não define essa flag. O catalógo só entra se vier dentro do JSON de `--entrada` (`dados.Existentes`, `studio_discovery.go:105`: `studiodiscovery.Ranquear(dados.Candidatos, dados.Existentes, *limite)`), e o DAG não garante isso.

Onde está: `pipeline.dag.json` nós `n01`, `n02`; `internal/cli/studio_discovery.go` (`cmdStudioDiscoveryRanquear`); `ANTICORPOS.md` (AC-DIFF-SPEC-001).

Evidência real: `bin/legoloop.exe studio-discovery ranquear ... --existentes catalogo.json` → `flag provided but not defined: -existentes`, `exit=2`.

Como interfere no resultado final: o Top 10 pode repetir apps que já existem na suíte; o `n01` só gasta tempo.

Como eliminar, passo a passo:
1. Definir `--existentes ARQ` em `cmdStudioDiscoveryRanquear` ou documentar que o catálogo vai no JSON de entrada.
2. Fazer o `n02` ler o plano (por exemplo `--plano plano_descoberta.json`) ou remover o `n01` e o `context_in` morto.
3. Corrigir a SKILL (seção "Ranquear candidatos").
4. Teste: ranquear com catálogo contendo um candidato deve excluí-lo do Top N.

### G04 • ALTO • Nós `isolated` e `$SAIDA`: manifesto e recibo reais ficam fora do alcance do motor

O gap encontrado: `n03` e `n04` gravam em `$SAIDA`, que a jaula só aceita dentro de `projetos/studio-apps` (relativo ao worktree temporário, ignorado pelo git e descartado) ou em caminho absoluto dentro da pasta temporária. O nó seguinte do macroprocesso procura os arquivos na pasta da onda real.

Onde está: `internal/runner/isolated.go:46,81,298`; `internal/cli/jaula.go:15-33`; `internal/cli/onda.go:14,33`; `pipeline.dag.json` nós `n03`, `n04` (`--saida $SAIDA`, `--dir $SAIDA`).

Evidência real: `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/`. Relação: `analise_legoloop-studio-apps.md` G02.

Como interfere no resultado final: o artefato que o motor promove é o stdout (`--json`); o `wave_manifest.json` e os `.md` auditados ficam em pasta descartável. Quem lê `projetos/studio-apps/<onda>/n01_studio_discovery` não acha nada.

Como eliminar, passo a passo:
1. Trocar `execution.mode` dos quatro nós para `inline`.
2. Passar `--onda $ONDA` em vez de `--saida $SAIDA` (o CLI já resolve `n01_studio_discovery`: `onda.go:81-90`, `dirDoDiscovery`).
3. Teste: o nó `n03` com executor falso deixa `wave_manifest.json` em `projetos/...` na raiz.

### G05 • ALTO • `limits.max_attempts: 1` é ignorado; nós determinísticos repetem sem ganho

O gap encontrado: os quatro nós declaram `max_attempts: 1`. O motor repete até duas vezes.

Onde está: `internal/runner/retry.go:11,19,27`.

Evidência real: `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Como interfere no resultado final: uma auditoria reprovada (exit 1, resultado determinístico) roda duas vezes e o relatório mostra duas tentativas. Em nós com Chrome (`executar --alvo chrome`) seria pior.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Tratar exit 1 com recibo `reprovado` como falha permanente (`IsPermanent`).
3. Teste: executor falso com `max_attempts: 1` → uma chamada.

### G06 • MÉDIO • Variáveis não declaradas; `--limite 10` fixo

O gap encontrado: `$VERTICAL`, `$CATEGORIA`, `$ANCORA`, `$CANDIDATOS`, `$SAIDA` não são declaradas; variável ausente vira vazia (`internal/orchestrix/backends.go:290`). `--categoria ""` é recusada pelo CLI (exit 2), mas `--saida ""` não: `DirSaida` vazio faz `manifesto` não gravar (`manifesto.go:36`, `if dir := strings.TrimSpace(opts.DirSaida); dir != ""`).

Onde está: `pipeline.dag.json`; `backends.go:290`; `internal/studiodiscovery/manifesto.go:36-37`.

Evidência real: leitura dos três pontos acima.

Como interfere no resultado final: com `$SAIDA` vazia o nó `n03` pode passar sem gravar o manifesto em disco; o nó `n04` falha depois, longe da causa.

Como eliminar, passo a passo:
1. Em `backends.go:290`, variável ausente ou vazia = erro.
2. Em `parseFlagsDiscoveryManifesto`, exigir `--saida`/`--dir`/`--onda` (já há `dirDoDiscovery`, mas ele devolve falso só se nenhum foi dado e a flag vier ausente; conferir com teste).
3. Teste de recusa antes do `n01`.

### G07 • MÉDIO • Gates só `exit_code == 0`; recibo não é conferido por conteúdo

O gap encontrado: os quatro gates são `exit_code == 0`. O `auditar` já sai com 1 quando reprova (`reportarAuditoriaDiscovery`), então o risco é menor. Mas nenhum gate confere que o `DISCOVERY_RECEIPT.json` tem `codigo_saida: 0` ou `Encontrados == Esperados`, nem que `wave_manifest.json` tem a versão `wave_manifest.v1`.

Onde está: `pipeline.dag.json` (8 ocorrências de `exit_code == 0`, 2 por nó).

Evidência real: leitura do DAG e de `reportarAuditoriaDiscovery` (`studio_discovery.go`).

Como interfere no resultado final: se um futuro ajuste mudar o código de saída, o gate não pega.

Como eliminar, passo a passo:
1. Gate do `n04`: `exit_code == 0 && has_pattern('DISCOVERY_RECEIPT.json','"codigo_saida":\s*0')`.
2. Gate do `n03`: `has_pattern('wave_manifest.json','wave_manifest.v1')`.

### G08 • MÉDIO • SKILL traz comandos inválidos e caminho absoluto de usuário

O gap encontrado:
- `ranquear ... --existentes catalogo.json`: flag inexistente (G03).
- `executar --dir "<dir_onda>" --alvo local --json`: o CLI exige `--categoria` e sai com 2.
- A SKILL fixa `C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps`.
- `triagem.json` aponta 3 slash commands específicos (`-planejar`, `-ranquear`, `-manifesto`); `comandos/` só tem `legoloop-legoloop-studio-discovery.md`.

Onde está: `skills/legoloop-studio-discovery/SKILL.md` ("Comandos oficiais"); `processos/legoloop-studio-discovery/triagem.json:21,32,43`.

Evidência real: os dois comandos executados na seção 0.

Como interfere no resultado final: o agente copia o exemplo e recebe exit 2; a triagem aponta para vazio.

Como eliminar, passo a passo:
1. Corrigir os dois exemplos (`--categoria`, sem `--existentes`).
2. Trocar o caminho absoluto por `docs/references/ref-legoloop-studio-apps`.
3. Criar os slash commands ou reduzir a triagem. Teste: cada `slash_command` tem arquivo.

### G09 • BAIXO • Assinaturas dos anticorpos não parecem SHA-256 reais; memória vazia

O gap encontrado: `assinaturaErro` calcula `sha256(lower(trim(erro)))` (`internal/brain/antibodies.go:229-232`). As assinaturas do banco têm padrão não aleatório: terminam em `...2c1d01`, `...3d2e02`, `...4e3f03` e repetem a sequência `9d8e7f6a5b4c3d2e1f0a9b8c7d6e5f4a3b2c1d` com deslocamentos (`anticorpos.json:5,14,23`). `memoria_execucao.json` tem `sessoes: {}` desde 2026-12-01.

Onde está: `processos/legoloop-studio-discovery/anticorpos.json`, `ANTICORPOS.md`.

Evidência real: as três linhas de `assinatura` citadas e o código de `assinaturaErro`. Não consegui reproduzir o hash com o texto visível do erro (`printf ... | sha256sum` não bate), o que é compatível com valor inventado, mas o texto-fonte do `ErrorSignature` não está no arquivo; trate como forte indício, não como prova.

Como interfere no resultado final: a detecção de reincidência (`mesmaAssinatura`) não casa com o erro real, então um erro repetido vira anticorpo novo em vez de incrementar `recorrencias`.

Como eliminar, passo a passo:
1. Recriar os anticorpos com `legoloop anticorpos registrar legoloop-studio-discovery --pacote ... --erro ... --causa ... --antidoto ...` (o motor calcula a assinatura).
2. Conferir: `legoloop validate` e teste que recalcula a assinatura de cada anticorpo.
3. Alimentar `memoria_execucao.json` ao fim do `n04`.

## 3. Melhorias e sugestões

### M01 • Nó `n00_prevoo` de entradas e sessão
Qual é a melhoria: conferir `$CANDIDATOS`, a pasta `$SAIDA` e (se `--alvo chrome`) `BROWSER_SESSION.json`.
Onde: `pipeline.dag.json`; reusar `browser-automation verificar`.
Como vai interferir: falha na partida, não no `n04`.
Plano: 1. Nó script. 2. Gate no recibo da sessão. 3. Teste.

### M02 • Subprocesso reutilizável pelo `studio-apps`
Qual é a melhoria: o `n02` do `studio-apps` chamar este DAG como subprocesso em vez de duplicar a lógica no código Go.
Onde: `processos/legoloop-studio-apps/pipeline.dag.json`, `internal/studioapps/preparar_onda.go`.
Como vai interferir: um só contrato para descoberta.
Plano: 1. Corrigir G01 a G04. 2. Declarar `inputs` e `sub_artifact: DISCOVERY_RECEIPT.json`. 3. Teste de contrato.

### M03 • Relatório do Top 10 em Markdown
Qual é a melhoria: gerar `ranking_top10.md` com pontuação por critério (30/30/20/20).
Onde: `internal/studiodiscovery/ranking.go` e novo nó `script`.
Como vai interferir: o operador aprova a onda com evidência.
Plano: 1. Função de render. 2. Gate `file_exists`. 3. Teste.

## 4. Hipóteses a verificar

- H1: `plano_descoberta.json` não é usado por nenhum comando. Provar: `grep -rn plano_descoberta internal --include=*.go` fora de testes.
- H2: o `n04` reprova por falta dos N+1 `.md`. Provar: rodar `studio-discovery auditar --dir <pasta vazia em %TEMP%> --manifesto <manifesto de teste>`.
- H3: o texto-fonte dos anticorpos reproduz as assinaturas. Provar: recalcular com `assinaturaErro` para cada `ErrorSignature` original.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `n03` sem `--categoria` (exit 2) | pipeline.dag.json n03 |
| G02 | ALTO | Nada produz candidatos nem N+1 `.md` | pipeline.dag.json, auditor.go:106 |
| G03 | ALTO | Contratos mortos; AC-DIFF-SPEC-001 não aplicado | pipeline.dag.json n02 |
| G04 | ALTO | Isolamento + `$SAIDA` | isolated.go:46,81,298 |
| G05 | ALTO | `max_attempts` ignorado | retry.go:11 |
| G06 | MÉDIO | Variáveis não declaradas; `--saida` vazio | backends.go:290, manifesto.go:36 |
| G07 | MÉDIO | Gates só exit code | pipeline.dag.json |
| G08 | MÉDIO | SKILL com comandos inválidos | SKILL.md, triagem.json |
| G09 | BAIXO | Assinaturas suspeitas; memória vazia | anticorpos.json |

Contagem: CRÍTICO 1 • ALTO 4 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
