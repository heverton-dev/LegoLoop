# Análise • processo `legoloop-kraften-deploy`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-kraften-deploy/` (`pipeline.dag.json` 5 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-kraften-deploy/SKILL.md` e `comandos/legoloop-legoloop-kraften-deploy.md`.
- Código: `internal/cli/kraften_etapas.go`, `kraften_coleta.go`, `kraften_deploy.go` (flags), `internal/kraften/receipt.go`, `gates.go`, `schemas.go`, `internal/runner/isolated.go`, `retry.go`, `internal/orchestrix/backends.go`.

Comandos executados (leitura; ambos falham antes de qualquer rede, em pasta temporária vazia que removi depois):
- `bin/legoloop.exe validate processos/legoloop-kraften-deploy/pipeline.dag.json` → `✓ ... nós válidos, sem ciclos` (camadas 1 a 5).
- `legoloop.exe kraften-deploy sync --app a --subdominio b --alvo c.invalid --launcher http://127.0.0.1:1 --user u --pass p --cloudflare http://127.0.0.1:1 --zone z --token t --dest . < /dev/null` → `aviso: o comando kraften-deploy está depreciado; use studio-deploy` e `--dominio-base: sync: EOF`, `exit=1`.
- `legoloop.exe kraften-deploy gates --health http://127.0.0.1:1/h --host-novo n.invalid --host-antigo o.invalid --cloudflare http://127.0.0.1:1 --zone z --token t --dest . < /dev/null` → `--rede: gates: EOF`, `exit=1`.
- `grep -rn 'dominio-base|"--rede"|"--servico"' processos/legoloop-kraften-deploy/pipeline.dag.json` → zero linhas.
- `grep -rl legoloop-kraften-deploy --include=*_test.go internal` → zero; existem testes de `internal/kraften` e `internal/cli/kraften_etapas_test.go`.
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Não executei o deploy (exige Launcher, Cloudflare e VPS reais). Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Cinco nós `script`, `isolated`, zero LLM:
- `n01_preflight_zip`: `kraften-deploy preflight --zip $ZIP --dest .` → `preflight.json`.
- `n02_sync_metadata`: `sync` (CNAME Cloudflare + metadados do Launcher) → `sync.json`.
- `n03_deploy_stream`: `deploy` envia o zip e acompanha o `deploy-job` → `deploy.json` (300 s).
- `n04_verify_gates`: `gates` mede CF_OLD, CF_NEW, TLS, HTTP e rede → `gates.json`.
- `n05_receipt`: `receipt` consolida `deploy.json` e `gates.json` → `DEPLOY_RECEIPT.json`.

Os subcomandos gravam os arquivos direto em `--dest .` (`gravarEtapaKraften`, `kraften_etapas.go:201-207`). A SKILL declara o processo DEPRECIADO desde 2026-12-02 em favor de `legoloop-studio-deploy`; o CLI imprime o mesmo aviso. Nenhum outro DAG o chama (`grep -rn kraften processos/*/pipeline.dag.json -l` → só o próprio).

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • O `n05` não encontra `deploy.json`: o recibo nunca é emitido

O gap encontrado: `receipt` lê `deploy.json` e `gates.json` do `--dest` (`montarReceipt`). O `n05` roda `isolated`, num worktree novo, e o motor injeta só o `context_in` (`gates.json`). `deploy.json` não está em `context_in` do `n05` e não está no `HEAD` do git.

Onde está: `processos/legoloop-kraften-deploy/pipeline.dag.json` nó `n05_receipt` (`context_in: ["gates.json"]`); `internal/cli/kraften_etapas.go:173-190` (`montarReceipt`) e `:193-199` (`lerJSONEtapa`); `internal/runner/isolated.go:229-247` (`injectContextIn`).

Evidência real: leitura do código: `lerJSONEtapa(dest, "deploy.json", &deploy)` devolve erro se o arquivo não existe, e `etapaReceiptKraften` sai com 1. A SKILL diz que o recibo "consolida `deploy.json` + `gates.json`".

Como interfere no resultado final: o processo falha no último nó, depois de publicar o app. O serviço está no ar e o recibo não existe. O motor repete o `n05` (G05) e falha de novo.

Como eliminar, passo a passo:
1. No `pipeline.dag.json`, `n05_receipt`: `"context_in": ["deploy.json", "gates.json"]` e `depends_on` incluir `n03_deploy_stream` (hoje depende só do `n04`).
2. Opcional: acrescentar `preflight.json` e `sync.json` ao recibo (a SKILL promete prova completa).
3. Teste em `internal/cli/kraften_etapas_test.go`: executar `receipt` com a pasta só com `gates.json` deve falhar; com `deploy.json` e `gates.json` deve passar.
4. Teste de DAG: para cada nó `script`, os arquivos lidos pelo subcomando estão no `context_in`.

### G02 • ALTO • O DAG não passa parâmetros obrigatórios (`--dominio-base`, `--rede`, `--servico`); sem teclado, o nó sai com 1

O gap encontrado: `exigidosDeEtapa("sync")` exige `--dominio-base`; `exigidosDeEtapa("gates")` exige `--rede` e `--servico`. O DAG não os inclui. O CLI pergunta ao usuário por stdin (`completarKraften`); dentro de um nó `script` não há stdin e a leitura devolve EOF.

Onde está: `pipeline.dag.json` nós `n02_sync_metadata` e `n04_verify_gates` (campo `command`); `internal/cli/kraften_coleta.go:49-65` (obrigatórios), `:16-24,27-44` (pergunta por stdin).

Evidência real: `legoloop.exe kraften-deploy sync ... < /dev/null` → `--dominio-base: sync: EOF`, `exit=1`; `... gates ... < /dev/null` → `--rede: gates: EOF`, `exit=1` (seção 0).

Como interfere no resultado final: o DAG falha no `n02` (antes do deploy), e mesmo se o `n02` passasse por outro meio, falharia no `n04` depois de o serviço já estar publicado. O anticorpo 4 ("BaseDomain/rede/servico parametrizados") não foi levado ao DAG.

Como eliminar, passo a passo:
1. Acrescentar `"--dominio-base", "$DOMINIO_BASE"` ao `n02`, e `"--rede", "$REDE", "--servico", "$SERVICO"` ao `n04`.
2. Pré-voo no `n01` que confere todas as variáveis do DAG (bloco `requisitos`) antes de qualquer efeito.
3. Teste de contrato: para cada nó `script`, todos os parâmetros de `exigidosDeEtapa(<sub>)` aparecem no `command`.
4. Verificar: `legoloop.exe kraften-deploy sync ... --dominio-base X ... < /dev/null` não pode devolver `EOF`.

### G03 • ALTO • Segredos passam como argumentos de linha de comando (`--pass`, `--token`, `--user`)

O gap encontrado: o `command` de `n02`, `n03` e `n04` inclui `"--user", "$USER"`, `"--pass", "$PASS"`, `"--token", "$TOKEN"`. O motor expande `$NOME` com `os.Expand` e, se a variável não está em `--var`, usa `os.Getenv` do processo pai. Os valores vão para a linha de comando do filho.

Onde está: `pipeline.dag.json` nós `n02`, `n03`, `n04`; `internal/orchestrix/backends.go:290-296`; `internal/cli/kraften_deploy.go:49-53` (flags `--user`, `--pass`, `--token`).

Evidência real: leitura dos três trechos. A flag `--var` (`internal/cli/commands.go:216`) também expõe o valor na linha de comando do `legoloop exec`.

Como interfere no resultado final: senha do Launcher e token da Cloudflare ficam visíveis a outros processos do mesmo usuário (lista de processos, WMI no Windows) durante a execução. `$USER` e `$PASS` são nomes genéricos e colidem com variáveis de ambiente existentes, sem aviso. Não li valores; só o risco de exposição.

Como eliminar, passo a passo:
1. Em `kraften_deploy.go`, ler `--user-env`, `--pass-env`, `--token-env` (nome da variável de ambiente) ou um arquivo `.env`, em vez do valor direto.
2. No DAG, passar o nome (`"--pass-env", "KRAFTEN_LAUNCHER_PASS"`) e acrescentar essas variáveis a `sterileEnv` por lista explícita no nó.
3. Prefixar as variáveis (`KRAFTEN_*`) para não colidir.
4. Teste: o `command` do DAG não contém `--pass`/`--token` com valor.

### G04 • ALTO • Isolamento perde `preflight.json`, `sync.json` e a extração do zip; variáveis vazias passam

O gap encontrado: cada nó roda num worktree novo. Os arquivos só voltam por `output.artifact` (um JSON por nó). A extração feita por `preflight` em `--dest .` fica no worktree descartado. Variável ausente vira string vazia (`backends.go:290`).

Onde está: `internal/runner/isolated.go:46,81,298`; `pipeline.dag.json` (todos os nós); `internal/orchestrix/backends.go:290`.

Evidência real: leitura do código. `$ZIP` precisa ser caminho absoluto para o `n03` achar o zip no worktree.

Como interfere no resultado final: se `$ZIP` for relativo, `n03` não encontra o pacote. `$APP` vazio é recusado pelo `completarKraften` só por prompt (G02), não por validador de DAG.

Como eliminar, passo a passo:
1. Declarar as variáveis obrigatórias do DAG e fazer o motor recusar variável vazia (`backends.go:290`).
2. Exigir `$ZIP` absoluto (`filepath.IsAbs`) no `preflight`.
3. Teste em `internal/orchestrix`: comando com `$X` sem valor falha antes de executar.

### G05 • ALTO • `limits.max_attempts: 1` é ignorado; `n03` (deploy) repete a publicação

O gap encontrado: os cinco nós declaram `max_attempts: 1`; o motor repete até duas vezes. O `n03` envia o zip e acompanha o `deploy-job`; se falhar por timeout, o motor envia de novo.

Onde está: `internal/runner/retry.go:11,19,27`; `pipeline.dag.json` nó `n03` (`timeout_sec: 300`).

Evidência real: `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Como interfere no resultado final: dois envios do mesmo pacote ao Launcher (`update-zip` ou `install-zip`) e dois acompanhamentos do job; o CNAME é idempotente (`EnsureCNAME`), o envio não.

Como eliminar, passo a passo:
1. `retry.go` ler `n.Limits.MaxAttempts`.
2. Teste: executor falso com `max_attempts: 1` → uma chamada.
3. Gravar `deploy.json` com `status: failed` antes de sair com 1, para o próximo passo diagnosticar.

### G06 • MÉDIO • Processo depreciado, mas ainda ativo e sem marca no DAG nem na triagem

O gap encontrado: a SKILL traz o aviso `DEPRECIADO (2026-12-02)` e o CLI imprime o aviso. O `pipeline.dag.json` (`description`), a `triagem.json` e o `ANTICORPOS.md` não mencionam a depreciação. A triagem ainda roteia 5 slash commands para ele. O sucessor `legoloop-studio-deploy` exige recibos de auditoria e caderno aprovado; este processo não exige nenhum.

Onde está: `processos/legoloop-kraften-deploy/pipeline.dag.json:6` (`description`); `triagem.json` (5 `slash_command`); `skills/legoloop-kraften-deploy/SKILL.md` (cabeçalho).

Evidência real: `grep -rn 'DEPRECIADO\|depreciado' processos/legoloop-kraften-deploy/` → zero linhas; o aviso aparece na saída do CLI (seção 0).

Como interfere no resultado final: a triagem e o chat podem escolher este processo em vez do sucessor; um deploy pode ir ao ar sem as travas de auditoria do `studio-deploy`.

Como eliminar, passo a passo:
1. Marcar o DAG (`description: "DEPRECIADO ..."`) e remover os 5 slash commands da triagem (ou mapeá-los ao sucessor).
2. Decidir a data de remoção e registrá-la em `docs/PROCESSOS_CANONIZADOS.md`.
3. Teste: a triagem não roteia nenhum comando para um processo depreciado.

### G07 • MÉDIO • Nome de artefato `DEPLOY_RECEIPT.json` com esquemas diferentes entre os dois processos de deploy

O gap encontrado: `kraften-deploy` grava `DEPLOY_RECEIPT.json` com `app_id`, `status`, `timestamp`, `cf_status`, `http_code` (`internal/kraften/schemas.go:25-31`). O `studio-deploy` grava o mesmo nome com outro esquema (`AppSlug`, `Modo`, `Perfil`, `URLPublica`, ...; `internal/studiodeploy/runner.go:72-79`). Nenhum esquema declara `schema_version`.

Onde está: `internal/kraften/schemas.go:25`; `internal/studiodeploy/runner.go:72`.

Evidência real: as duas estruturas lidas.

Como interfere no resultado final: quem lê `DEPLOY_RECEIPT.json` (por exemplo o `n09` do `studio-apps` e o catálogo) não sabe qual esquema recebeu.

Como eliminar, passo a passo:
1. Acrescentar `schema_version` aos dois recibos (`kraften.deploy_receipt.v1`, `studiodeploy.deploy_receipt.v1`).
2. Validar o esquema na leitura (`output.schema` do runner já existe).
3. Teste: ler recibo do outro processo deve falhar com mensagem clara.

### G08 • MÉDIO • Gates só `exit_code == 0`; gravação não atômica; triagem e comandos divergem

O gap encontrado:
- Os 10 gates (2 por nó) são `exit_code == 0`. O `gates` já sai com 1 se `VerifyGates` reprova (`gates.go:36-59`), mas o gate do DAG não confere `gates.json` (`cf_old == 0`, `http_code == 200`).
- `gravarEtapaKraften` e `GravarReceipt` usam `os.WriteFile` direto, sem arquivo temporário e `rename` (o `studio-deploy` usa `.tmp` e `rename`, `runner.go:236-241`). Queda no meio deixa JSON truncado.
- `triagem.json` aponta 5 slash commands; em `comandos/` só existe `legoloop-legoloop-kraften-deploy.md`. `artefatos_ativos` está vazio.

Onde está: `pipeline.dag.json`; `internal/cli/kraften_etapas.go:201-207`; `internal/kraften/receipt.go:19`; `triagem.json`.

Evidência real: leitura dos três arquivos; `ls skills/legoloop-kraften-deploy/comandos`.

Como interfere no resultado final: pouco risco imediato (o CLI reprova bem), mas o gate do DAG não é independente do CLI.

Como eliminar, passo a passo:
1. Gate do `n04`: `exit_code == 0 && has_pattern('gates.json','"http_code":\s*200')`.
2. Trocar `os.WriteFile` por gravação atômica (helper único).
3. Criar ou remover os slash commands e preencher `artefatos_ativos`.

### G09 • BAIXO • Sem teste do DAG; anticorpos e memória

O gap encontrado: há testes por pacote (`internal/kraften/*_test.go`, `internal/cli/kraften_etapas_test.go`), mas nenhum carrega `pipeline.dag.json`; por isso G01 e G02 passam. `memoria_execucao.json` tem `sessoes: {}` desde 2026-11-26. Os 4 anticorpos tratam de nomenclatura e de uma regra de código (`ehEtapaKraften`), não de falhas do fluxo.

Onde está: `internal/kraften/`, `internal/cli/`, `memoria_execucao.json`, `anticorpos.json`.

Evidência real: `grep -rl legoloop-kraften-deploy --include=*_test.go internal` → zero.

Como interfere no resultado final: mudanças no DAG não são validadas.

Como eliminar, passo a passo:
1. Criar teste de DAG: `dag.Parse`, `ValidateProvenance`, parâmetros de `exigidosDeEtapa` presentes no `command`, `context_in` cobre os arquivos lidos.
2. Registrar anticorpos para G01 e G02 com `legoloop anticorpos registrar`.

## 3. Melhorias e sugestões

### M01 • Aposentar o processo após migração
Qual é a melhoria: migrar o que o `kraften-deploy` faz de único (gates CF_OLD/CF_NEW/TLS/REDE) para o `studio-deploy` e remover este processo.
Onde: `internal/studiodeploy` (novo gate) e `processos/legoloop-kraften-deploy`.
Como vai interferir: uma só trilha de deploy, com travas de auditoria.
Plano: 1. Comparar os gates dos dois. 2. Portar os que faltam. 3. Remover o DAG e o alias do CLI.

### M02 • Segredos por arquivo `.env` com permissão restrita
Qual é a melhoria: `--env` igual ao do `studio-deploy`.
Onde: `internal/cli/kraften_deploy.go`.
Como vai interferir: elimina G03.
Plano: 1. Reusar `CarregarPerfilEnv`. 2. Remover `--pass`/`--token`. 3. Teste.

### M03 • Recibo com SHA-256 do zip
Qual é a melhoria: gravar o hash do pacote e os 5 gates no `DEPLOY_RECEIPT.json`.
Onde: `internal/kraften/schemas.go`, `receipt.go`.
Como vai interferir: prova auditável do que foi publicado.
Plano: 1. Campo `zip_sha256` e `gates`. 2. Preencher em `montarReceipt`. 3. Teste de round-trip.

## 4. Hipóteses a verificar

- H1: o `n05` falha por falta de `deploy.json` no worktree. Provar: teste com a pasta só com `gates.json` (G01) ou execução do `receipt` numa pasta temporária vazia com um `gates.json` de exemplo.
- H2: `$USER` colide com variável de ambiente real no Git Bash. Provar: `echo $USER` no shell do operador e conferir com `Vars` do motor.
- H3: `bin/legoloop.exe` (07/12 17:01) pode ser anterior ao código; recompilar e repetir os dois comandos da seção 0.

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | `n05` sem `deploy.json` no `context_in` | pipeline.dag.json n05, kraften_etapas.go:173 |
| G02 | ALTO | Parâmetros obrigatórios ausentes no DAG | kraften_coleta.go:49-65 |
| G03 | ALTO | Segredos em argv | pipeline.dag.json n02-n04, backends.go:290 |
| G04 | ALTO | Isolamento e variáveis vazias | isolated.go:46,81,298 |
| G05 | ALTO | `max_attempts` ignorado; reenvio do zip | retry.go:11 |
| G06 | MÉDIO | Depreciado, sem marca no DAG/triagem | pipeline.dag.json:6, triagem.json |
| G07 | MÉDIO | Dois esquemas para `DEPLOY_RECEIPT.json` | schemas.go:25, runner.go:72 |
| G08 | MÉDIO | Gates fracos; gravação não atômica; triagem | kraften_etapas.go:201-207, receipt.go:19 |
| G09 | BAIXO | Sem teste do DAG; anticorpos/memória | memoria_execucao.json |

Contagem: CRÍTICO 1 • ALTO 4 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
