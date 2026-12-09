# Análise • processo `legoloop-studio-deploy`

Data: 2026-12-08 • Modo: somente leitura (única escrita: este relatório).

## 0. Escopo, método e limites

Lido integralmente:
- `processos/legoloop-studio-deploy/` (`pipeline.dag.json` 2 nós, `triagem.json`, `ANTICORPOS.md`, `anticorpos.json`, `memoria_execucao.json`). Não há `.processo.json`.
- `skills/legoloop-studio-deploy/SKILL.md` e `comandos/legoloop-legoloop-studio-deploy.md`.
- Quem o chama: nó `n08_studio_deploy` dos DAGs `legoloop-studio-apps` e `legoloop-studio-apps-harness` (subprocesso).
- Código: `internal/cli/studio_deploy.go`, `internal/studiodeploy/runner.go`, `auditoria.go`, `env_guia.go`, `internal/orchestrix/subloop.go`, `backends.go`, `internal/runner/retry.go`, `isolated.go`.

Comandos executados (leitura):
- `bin/legoloop.exe validate processos/legoloop-studio-deploy/pipeline.dag.json` → `✓ legoloop-studio-deploy v1.0.0 — 2 nós válidos, sem ciclos`.
- `grep -rn vpsconexao internal/studiodeploy/*.go internal/cli/studio_deploy*.go` → `env_guia.go:88`.
- `grep -rl legoloop-studio-deploy --include=*_test.go internal` → zero arquivos (há testes do CLI: `internal/cli/studio_deploy_caderno_test.go`, `studio_deploy_smoke_test.go`).
- `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.
- Os docs de `upstream_signatures` (intent, spec, plan, route de 2026-12-01) existem (`ls` sem erro).

Não executei o deploy (exige VPS, Cloudflare, GitHub; efeito colateral real). Não abri o `.env`. Ver seção 4.

## 1. Como o processo funciona hoje (resumo)

Dois nós `script`, `isolated`, sequenciais:
- `n01_conferir_env` (30 s): `legoloop studio-deploy --conferir --env $ENV_PATH --perfil $PERFIL --nicho $NICHO --json`. Artefato `env_resumo.json` (stdout, sem segredos por desenho).
- `n02_publicar_e_mover` (300 s): `legoloop studio-deploy --env ... --zip $ZIP --em-producao $EM_PRODUCAO --repo-satelite $REPO_SATELITE --saida $SAIDA --auditoria $SAIDA --json`. Artefato `DEPLOY_RECEIPT.json`.

O CLI (`runner.go:52 Executar`) lê o `.env`, inspeciona o zip, confere os três recibos e o caderno aprovado (`exigirAuditorias`, `auditoria.go:17`), publica (Launcher por cookie ou Swarm por SSH), sincroniza o repositório satélite, testa HTTP e move o zip para `em-producao`.

Quem chama: `legoloop exec legoloop-studio-deploy` e, como subprocesso, o `n08` dos dois macroprocessos.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

### G01 • CRÍTICO • Como subprocesso (`n08` dos macroprocessos), o deploy roda sem entradas, sem variáveis e sem `.env`

O gap encontrado: os dois `n08` não declaram `inputs` nem `sub_artifact`; o motor só copia `n.Inputs` para a pasta estéril e recusa `.env*` como entrada. As variáveis `$ENV_PATH`, `$PERFIL`, `$NICHO`, `$ZIP`, `$EM_PRODUCAO`, `$REPO_SATELITE`, `$SAIDA` do filho não são definidas pelo pai.

Onde está: `processos/legoloop-studio-apps/pipeline.dag.json` e `processos/legoloop-studio-apps-harness/pipeline.dag.json` nó `n08_studio_deploy`; `internal/orchestrix/subloop.go:127-160,181`; `internal/orchestrix/backends.go:290`; `processos/legoloop-studio-deploy/pipeline.dag.json` (comandos).

Evidência real: `grep -c '"inputs"'` → 0 nos dois DAGs pai (nos relatórios irmãos); leitura de `collectSubloopInputs`. `CarregarPerfilEnv("", ...)` faz `os.ReadFile("")` e devolve `ErrConfigIncompleta` (`env_guia.go:11-13`), então o `n01` do filho falha com `--env ""`.

Como interfere no resultado final: o deploy dentro do macroprocesso não parte, ou, se partir, a trava "sem recibo não publica" (`exigirAuditorias`) não enxerga os recibos. O processo que publica em produção fica inutilizável como etapa do macroprocesso. Relatório irmão: `analise_legoloop-studio-apps.md` G04.

Como eliminar, passo a passo:
1. No pai, declarar `inputs` com recibos e caderno (`recibos/<slug>/*.json`) e as variáveis do deploy.
2. Passar o `.env` por caminho absoluto em `$ENV_PATH` (o CLI o lê direto), sem copiá-lo.
3. Substituir o subprocesso por um nó `script` que chama `legoloop studio-deploy --onda $ONDA --zip ...` (o CLI já resolve `recibos/<slug>` com `--onda`: `internal/cli/studio_deploy.go:166-181`).
4. Teste com executor falso: cada `inputs` existe na pasta estéril.

### G02 • ALTO • Falha após a publicação não deixa recibo; o motor repete o deploy

O gap encontrado: em `Executar`, se `verificarSaudeHTTP` ou `moverParaEmProducao` falham, a função devolve `rec, err` sem gravar `DEPLOY_RECEIPT.json` (`runner.go:103-110`). O serviço já está no ar. O CLI sai com 1. O motor repete o nó (até 2 vezes), pois `limits.max_attempts: 1` é ignorado.

Onde está: `internal/studiodeploy/runner.go:90-113`; `internal/runner/retry.go:11,27`; `pipeline.dag.json` nó `n02` (`limits.max_attempts: 1`).

Evidência real: leitura de `concluirExecucaoReal` (`gravarReciboSeguro` só na linha 112, depois de `rec.Status = "sucesso"`); `grep -rn "MaxAttempts|max_attempts" internal --include=*.go` (sem testes) → zero linhas.

Como interfere no resultado final: serviço publicado sem recibo, e uma segunda publicação (Swarm update, push no GitHub, DNS) sem controle. Não há `reverter` no DAG (existe `studio-deploy reverter`, `reverter.go`).

Como eliminar, passo a passo:
1. Em `concluirExecucaoReal`, gravar o recibo com `Status: "falha"` e a etapa que falhou antes de devolver o erro (`defer`).
2. Em `retry.go`, ler `n.Limits.MaxAttempts`. Teste: nó com `max_attempts: 1` roda uma vez.
3. Tornar `Executar` idempotente: se o recibo do slug já diz `sucesso` para o mesmo SHA do zip, sair com 0.
4. Verificar: `timeout 120s go test ./internal/studiodeploy < /dev/null`.

### G03 • ALTO • Nós `isolated` perdem a movimentação para `em-producao` e os recibos relativos

O gap encontrado: `n02` roda em worktree temporário. `--zip`, `--em-producao` e `--saida` relativos apontam para dentro do worktree. A pasta `projetos/` está no `.gitignore` (linha 68) e não entra no worktree. O zip movido e o recibo real ficam lá; só `DEPLOY_RECEIPT.json` (o stdout, quando o arquivo não está na raiz do nó) volta.

Onde está: `internal/runner/isolated.go:46,81,298`; `internal/orchestrix/backends.go:261`; `internal/studiodeploy/runner.go:108` (`moverParaEmProducao`), `:225-242` (`gravarReciboSeguro`).

Evidência real: `git check-ignore -v projetos/studio-apps/x/MODO.json` → `.gitignore:68:projetos/`; leitura do código. Relação: `analise_legoloop-studio-apps.md` G02.

Como interfere no resultado final: o app vai ao ar, mas o zip continua em `para-deploy` e o recibo no lugar errado. A próxima execução publica de novo.

Como eliminar, passo a passo:
1. Trocar `execution.mode` para `inline` nos dois nós, ou exigir caminhos absolutos para `$ZIP`, `$EM_PRODUCAO`, `$SAIDA` (a jaula aceita absoluto só na pasta temporária; ajustar `internal/cli/jaula.go` para a raiz real de `projetos/`).
2. Teste: nó de deploy com `--dry-run` em temporário confirma onde o recibo cai.

### G04 • ALTO • Variáveis não declaradas; `--criar-dns` liga por padrão

O gap encontrado: o DAG usa 7 variáveis sem declará-las. Variável ausente vira string vazia (`backends.go:290`). Além disso, o `n02` não passa `--modo`, `--launcher`, `--subdominio` nem `--criar-dns`; o CLI assume `--modo launcher` e `--criar-dns=true`, então cada deploy cria um CNAME na Cloudflare.

Onde está: `pipeline.dag.json` nós `n01`, `n02`; `internal/cli/studio_deploy.go:70-86` (padrões das flags).

Evidência real: `fs.BoolVar(&cfg.CriarDNS, "criar-dns", true, ...)` (`studio_deploy.go`, bloco de flags); o comando do `n02` não contém `criar-dns`.

Como interfere no resultado final: o DNS é alterado sem escolha explícita no DAG; `--repo-satelite ""` e `--saida ""` vazios não são recusados (`gravarReciboSeguro` retorna nil sem gravar quando `dirSaida` é vazio, `runner.go:226`), logo o deploy termina sem recibo.

Como eliminar, passo a passo:
1. Declarar `$SAIDA` e `$ZIP` como obrigatórias; variável vazia = erro (`backends.go:290`).
2. Passar `--modo`, `--criar-dns` e `--subdominio` de forma explícita no `n02`.
3. Em `studio_deploy.go`, recusar execução real sem `--saida` (exit 2).

### G05 • MÉDIO • Sincronização do repositório satélite é ignorada em silêncio sem token

O gap encontrado: `if cfg.RepoSatelite != "" && perfil.GitHubToken != ""`: sem token, o código pula a sincronização e segue para "sucesso", sem aviso nem campo no recibo.

Onde está: `internal/studiodeploy/runner.go:95-102`.

Evidência real: leitura das linhas 95-102 (não há `else`, aviso, nem `rec.Avisos`).

Como interfere no resultado final: o operador pede o satélite, o recibo diz `sucesso` e `RepoSatelite` fica vazio. O descritivo do processo ("sincronização do repositório satelite") promete mais do que entrega.

Como eliminar, passo a passo:
1. Se `RepoSatelite != ""` e não há token, devolver erro `ErrConfigIncompleta` antes de publicar (pré-voo no `n01` também).
2. Teste em `internal/studiodeploy`: perfil sem token + `RepoSatelite` preenchido deve falhar.

### G06 • MÉDIO • Anticorpo AC-SD-003 violado no código; `anticorpos.json` vazio contra `ANTICORPOS.md` com 3 regras

O gap encontrado:
- AC-SD-003 diz "nunca fixar `.vpsconexao.org` em código". `internal/studiodeploy/env_guia.go:88` usa `"server.vpsconexao.org"` como padrão do registro mestre do perfil EMPRESARIAL.
- `env_guia.go:89` usa o padrão `"laucher."+dom` (grafia "laucher"; pode ser erro de digitação ou nome real do DNS, confirmar).
- `ANTICORPOS.md` lista AC-SD-001, 002 e 003; `anticorpos.json` tem `globais: []` e `dominio: []`.

Onde está: `internal/studiodeploy/env_guia.go:88-89`; `processos/legoloop-studio-deploy/ANTICORPOS.md`, `anticorpos.json`.

Evidência real: `grep -rn vpsconexao ...` e `cat anticorpos.json` (arrays vazios).

Como interfere no resultado final: perfil EMPRESARIAL sem `CLOUDFLARE_EMPRESARIAL_MASTER_RECORD` no `.env` publica sob o domínio fixo, e o anticorpo não tem enforço. O banco estruturado vazio não alimenta o motor de anticorpos.

Como eliminar, passo a passo:
1. Trocar o padrão por erro `ErrConfigIncompleta` quando a variável faltar.
2. Confirmar a grafia `laucher` no DNS real; se for erro, corrigir e criar teste.
3. Migrar os 3 AC-SD para `anticorpos.json` com `legoloop anticorpos registrar`.
4. Teste: perfil EMPRESARIAL sem a variável devolve erro.

### G07 • MÉDIO • Gates só `exit_code == 0`; triagem e comandos divergem

O gap encontrado:
- Os dois nós aprovam por exit 0. O recibo tem `Status` e `HTTPCode`, mas o gate não os lê.
- `triagem.json` aponta `/legoloop-studio-deploy-conferir`; `comandos/` só tem `legoloop-legoloop-studio-deploy.md`. `artefatos_ativos` está vazio.
- A SKILL descreve só o CLI; não menciona os nós `n01`/`n02`, as travas `--sem-auditoria`/`--sem-caderno` nem o uso como subprocesso.

Onde está: `pipeline.dag.json` (4 `exit_code == 0`); `triagem.json`; `SKILL.md`.

Evidência real: leitura dos três arquivos; `ls skills/legoloop-studio-deploy/comandos`.

Como interfere no resultado final: um recibo em `dry-run` ou sem HTTP 200 passa como deploy concluído; o agente não sabe das travas.

Como eliminar, passo a passo:
1. Gate do `n02`: `exit_code == 0 && has_pattern('DEPLOY_RECEIPT.json','"status":\s*"sucesso"')`.
2. Completar `artefatos_ativos` (`env_resumo.json`, `DEPLOY_RECEIPT.json`) e criar/remover o slash command.
3. Acrescentar à SKILL a seção "Travas de auditoria e caderno".

### G08 • BAIXO • Sem teste do DAG; memória vazia

O gap encontrado: nenhum teste carrega `pipeline.dag.json` deste processo; `memoria_execucao.json` tem `sessoes: {}` desde 2026-12-01.

Onde está: `internal/cli/*_test.go`; `memoria_execucao.json`.

Evidência real: `grep -rl legoloop-studio-deploy --include=*_test.go internal` → zero.

Como interfere no resultado final: mudança no DAG não é pega pela suíte; a memória não registra deploys.

Como eliminar, passo a passo:
1. Teste com `dag.Parse` + `ValidateProvenance` + parser das flags do `command` dos dois nós.
2. Gravar a sessão em `memoria_execucao.json` ao fim do `n02`.

## 3. Melhorias e sugestões

### M01 • Rollback automático em falha pós-publicação
Qual é a melhoria: chamar `studio-deploy reverter` quando `verificarSaudeHTTP` falhar.
Onde: `internal/studiodeploy/runner.go` (`concluirExecucaoReal`).
Como vai interferir: o app quebrado não fica no ar (G02).
Plano: 1. Capturar o erro. 2. Chamar `reverter`. 3. Gravar recibo `revertido`.

### M02 • Pré-voo no `n01` dos pré-requisitos do `n02`
Qual é a melhoria: `--conferir` também validar `--zip`, recibos, caderno aprovado, SSH e token do GitHub.
Onde: `executarConferenciaEnv` (`studio_deploy.go`).
Como vai interferir: a falha ocorre antes de publicar.
Plano: 1. Reusar `exigirAuditorias`. 2. Reusar `InspecionarEValidarZip`. 3. Teste.

### M03 • Recibo com SHA-256 do zip e dos recibos de auditoria
Qual é a melhoria: gravar os hashes no `DEPLOY_RECEIPT.json`.
Onde: `ReciboDeploy` em `types.go`.
Como vai interferir: prova de que o zip auditado é o zip publicado.
Plano: 1. Campo `zip_sha256`. 2. Preencher em `Executar`. 3. Teste.

## 4. Hipóteses a verificar

- H1: `studio-deploy --conferir --json` não imprime nenhum valor de segredo. Provar: rodar com um `.env` de teste sem dados reais e procurar os valores no stdout.
- H2: a grafia `laucher` é o DNS real. Provar: conferir com o operador/Cloudflare, sem usar credenciais.
- H3: o motor repete o `n02` após falha de HTTP. Provar: teste com executor falso (G02).

## 5. Quadro-resumo

| ID | Severidade | Título | Arquivo |
|---|---|---|---|
| G01 | CRÍTICO | Subprocesso sem entradas, variáveis e `.env` | subloop.go:127, studio-apps n08 |
| G02 | ALTO | Falha pós-publicação sem recibo; motor repete | runner.go:103-112, retry.go:11 |
| G03 | ALTO | Isolamento perde movimentação e recibo | isolated.go:46,81,298 |
| G04 | ALTO | Variáveis não declaradas; DNS por padrão | pipeline.dag.json, studio_deploy.go |
| G05 | MÉDIO | Satélite ignorado sem token | runner.go:95-102 |
| G06 | MÉDIO | AC-SD-003 violado; `anticorpos.json` vazio | env_guia.go:88-89 |
| G07 | MÉDIO | Gates só exit code; triagem/SKILL | pipeline.dag.json |
| G08 | BAIXO | Sem teste do DAG; memória vazia | memoria_execucao.json |

Contagem: CRÍTICO 1 • ALTO 3 • MÉDIO 3 • BAIXO 1 • Melhorias 3.
