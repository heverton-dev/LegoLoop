# Análise completa • processo `legoloop-fabricar-apps`

Data: 2026-12-08 • Modo: somente leitura (nada foi implementado ou alterado, exceto este relatório).

## 0. Escopo, método e limites

Alvo: `processos/legoloop-fabricar-apps/` (`pipeline.dag.json`, `triagem.json`, `ANTICORPOS.md`) e tudo o que ele toca.

Lido, linha a linha:
- Os 3 arquivos do processo.
- `skills/legoloop-fabricar-apps/SKILL.md` e `comandos/legoloop-legoloop-fabricar-apps.md`.
- Os 3 subprocessos: `legoloop-studio-apps` (12 nós), `legoloop-canonizar` (2 nós), `legoloop-auditoria-atomica` (5 nós).
- O pai `legoloop-cadeia-fabricacao` e as irmãs `fabricar-pecas` e `fabricar-processos`.
- O motor: `internal/orchestrix/subloop.go`, `backends.go` (runScript, sterileEnv), `internal/runner/runner.go`, `retry.go`, `artefatos_vars.go`, `internal/dag/provenance.go`, `internal/gate/gate.go`, `internal/studiodoc/ports.go`, `internal/cli/exec.go`, `studio_catalogo.go`.
- O teste `internal/artefato/cadeia_fabricacao_test.go`.

Comandos reais executados (leitura): `legoloop validate` nos 5 DAGs (todos devolveram `✓ ... nós válidos, sem ciclos`), `ls`, `grep`, `git status`.

Limite honesto: o processo NÃO foi executado de ponta a ponta (exigiria Chrome 9222, conta Google, VPS e deploy real). Onde a evidência vem de leitura do código do motor, o relatório diz "por código". Onde falta prova, está em "Hipóteses a verificar" (seção 4).

## 1. Como o processo funciona hoje (resumo)

`fabricar-apps` tem 3 nós, todos `type: subprocesso`, sequenciais: n01 `legoloop-studio-apps` → n02 `legoloop-canonizar` → n03 `legoloop-auditoria-atomica`.

Cada nó roda `runSubloop`: cria uma pasta temporária estéril, copia só as entradas em `inputs` do nó, roda o sub-DAG ali, lê UM artefato final, grava no pai e apaga a pasta (`subloop.go`: `os.MkdirTemp`, `defer os.RemoveAll`, `finalizeSubloop`).

Todos os problemas críticos abaixo nascem desse desenho: o pai declara contratos (`context_in`, `context_out`, `gate`) que o motor não usa para mover dados entre pai e filho.

## 2. Gaps, erros, bugs e defeitos

Severidade: CRÍTICO = o processo não entrega ou entrega falso; ALTO = entrega com risco real; MÉDIO = degrada rastreio e manutenção; BAIXO = ruído.

---

### G01 • CRÍTICO • Artefato final da cadeia não bate com o que o app entrega

Onde: `processos/legoloop-cadeia-fabricacao/pipeline.dag.json`, nó `n04_fabricar_apps` (`output.artifact = out/03_apps_veredito.md`). O filho `fabricar-apps/pipeline.dag.json` entrega `out/05_veredito.md` (n03).

Evidência real:
- `grep -c sub_artifact` nos 4 DAGs (cadeia, apps, peças, processos) devolve 0 em todos.
- Por código, `subloop.go` `finalizeSubloop` lê `subArtifact(n)`, que é `output.sub_artifact` ou, se vazio, o próprio `output.artifact`. Ou seja, procura `out/03_apps_veredito.md` dentro do sub-loop, onde ele nunca existe.
- Resultado esperado: erro `artefato final "out/03_apps_veredito.md" não produzido pelo sub-loop`.
- O mesmo defeito existe nas irmãs: peças entrega `out/05_veredito.md` mas a cadeia espera `out/01_pecas_veredito.md`; processos entrega `out/04_auditoria_processo_veredito.json` mas a cadeia espera `out/02_processos_veredito.md` (outra extensão).

Como interfere: a cadeia completa nunca passa do n02 (peças). Mesmo que o app seja fabricado com sucesso, a entrega é marcada como falha e a homologação (n05) é ignorada.

Como eliminar:
1. Em `cadeia-fabricacao/pipeline.dag.json`, nó `n04_fabricar_apps`, acrescentar `"output": { "artifact": "out/03_apps_veredito.md", "sub_artifact": "out/05_veredito.md", "gate": ... }`.
2. Repetir em `n02_fabricar_pecas` (`sub_artifact: out/05_veredito.md`) e `n03_fabricar_processos` (`sub_artifact: out/04_auditoria_processo_veredito.json`; alinhar a extensão do `artifact` do pai para `.json` e o `context_in` do n04).
3. Criar teste em `internal/artefato/cadeia_fabricacao_test.go`: para cada nó `subprocesso`, o `subArtifact` do pai tem de ser igual ao `output.artifact` do último nó do filho (usar `studiodoc.DerivePorts(...).Artifact`).
4. Rodar `go test ./internal/artefato -run CadeiaFabricacao` e `legoloop validate` nos 4 DAGs.

---

### G02 • CRÍTICO • As entradas do pai não chegam aos subprocessos

Onde: `fabricar-apps/pipeline.dag.json`, nós n01, n02, n03 (têm `context_in`, mas NENHUM tem `inputs`).

Evidência real:
- `subloop.go` `collectSubloopInputs` copia para a pasta estéril só `n.Inputs` e, se vazio, os `Consumes` derivados do filho via `DerivePorts`. `context_in` não é lido ali (o `grep ContextIn` no motor só acha `provenance.go`, `schema_v2.go` e o isolamento do nó).
- `ports.go` `deriveConsumes` devolve o `Consumes` do catálogo por `ref` do nó raiz do filho (ou `AnyArtifact`); `collectSubloopInputs` descarta `AnyArtifact` e qualquer valor com `:` (tipo `Artifact:Spec`). Busquei `piece-upgrader`, `studio-apps`, `fechar` e `auditoria-atomica` em `internal/graph` e não achei entrada; por código o resultado prático é `AnyArtifact`, ou seja, nada é copiado (confirmar na H4).
- `legoloop-canonizar` n01 lê `docs/templates/TEMPLATE_PIECE_UNIT.json`. O arquivo existe no repositório (`EXISTE`), mas não é copiado para a pasta estéril.
- `legoloop-auditoria-atomica` e01 não declara nenhum `context_in`: não tem como saber o que auditar.

Como interfere: n02 "canoniza" um app sem receber o app. n03 "audita" sem receber `fechamento_result.json` nem o catálogo. O veredito (texto de LLM, nó `skill`) é produzido sem alvo, ou seja, pode sair aprovado por inércia.

Como eliminar:
1. Em n02 acrescentar `"inputs": { "catalogo": "CATALOGO_SUITE.json" }` e em n03 `"inputs": { "fechamento": "out/fechamento_result.json", "catalogo": "CATALOGO_SUITE.json" }` (o motor copia cada valor como caminho relativo).
2. No filho `legoloop-canonizar`, trocar a dependência do template por um `inputs` que o pai copie (`docs/templates/TEMPLATE_PIECE_UNIT.json`) ou embutir o template no sub-DAG.
3. No filho `legoloop-auditoria-atomica`, declarar `context_in` no e01 (`out/fechamento_result.json`, `CATALOGO_SUITE.json`) para o prompt receber o alvo.
4. Teste: dry-run com executor fake (helper já existe em `internal/orchestrix/subloop_artefato_test.go`) afirmando que cada arquivo de `context_in` do pai existe na pasta estéril do filho.

---

### G03 • CRÍTICO • Toda a evidência intermediária é destruída ao fim de cada subprocesso

Onde: `internal/orchestrix/subloop.go` + desenho do pai (n01 sem `sub_artifact` e sem retenção).

Evidência real: `defer os.RemoveAll(subWorkdir)` e `finalizeSubloop` grava só 1 arquivo no pai. Os recibos do studio-apps (`BROWSER_SESSION`, `DISCOVERY_RECEIPT`, `CREATOR_RECEIPT`, `gate.json`, `AUDITORIA_UIUX/CIBER/ESTRESSE`, `CADERNO_RECEIPT`, `DEPLOY_RECEIPT`, `SMOKE_RECEIPT`) ficam na pasta temporária e somem. A própria política do DAG diz `preserve_artifacts: true`, mas o subloop ignora isso. O relatório do runner (`rep.Nodes`) mostra só 3 nós do pai; os 12 internos viram `Notes`.

Como interfere: depois da execução não existe prova do que foi auditado, publicado e testado. O n03 final ("auditoria atômica") não pode conferir recibos que já não existem. Não dá para retomar nem investigar uma falha no n09 sem rodar de novo (e refazer deploy).

Como eliminar:
1. Acrescentar no motor uma opção de nó `retain_artifacts` (lista de caminhos ou `all`) que copia, antes do `RemoveAll`, esses arquivos para `out/<run_id>/<nó>/` no pai.
2. No `fabricar-apps`, n01 usa `retain_artifacts: ["*.json", "docs/caderno-auditoria.html"]`.
3. Fazer n03 receber essa pasta como `inputs` (liga com G02).
4. Teste: após execução fake, `out/<run_id>/n01_studio_apps/DEPLOY_RECEIPT.json` existe.

---

### G04 • CRÍTICO • Pré-condição fantasma: `MODO.json`; o `n00_confirmar_modo` citado na SKILL não existe

Onde: `studio-apps/pipeline.dag.json` n00 (`context_in: ["MODO.json"]`) e `skills/legoloop-fabricar-apps/SKILL.md` (regra inviolável 1 e seção 1 citam `n00_confirmar_modo`). O DAG do `fabricar-apps` tem 3 nós; não há n00.

Evidência real:
- `ls MODO.json` na raiz do repositório: AUSENTE. Nenhum nó ancestral o produz.
- `runner.Run` chama `d.ValidateProvenance(opts.Workdir)` antes de executar (`runner.go`). O sub-loop usa a pasta estéril como `Workdir` (`subRunnerOptions`), então `MODO.json` falha com a mensagem "arquivo fantasma" (`provenance.go`).
- A regra "Não avance para construção sem confirmar a origem em n00_confirmar_modo" não é imposta por nenhum nó do `fabricar-apps`.

Como interfere: o n01 aborta antes de rodar qualquer passo (por código), e a regra de segurança da SKILL é letra morta.

Como eliminar:
1. Criar o nó `n00_confirmar_origem` no `fabricar-apps` (tipo `stop_gate` ou `script legoloop studio-apps confirmar --modo $MODO`), que PRODUZ `MODO.json` em `out/`.
2. Passar `MODO.json` a n01 via `inputs` (G02).
3. Atualizar `triagem.json` (nova etapa) e o teste de contrato (3 nós viram 4).
4. Ajustar a SKILL para refletir o DAG real.

---

### G05 • ALTO • Variáveis: erro rígido num lado, string vazia silenciosa no outro; nenhuma variável é declarada

Onde: `fabricar-apps` n01 `context_in` (`${DATA}`, `${TEMA}`); `studio-apps` nós script (`$ONDA`, `$CATEGORIA`, `$VERTICAL`, `$ANCORA`, `$PERFIL`, `$CONTA`, `$SPEC_APP`, `$SPEC_MESTRE`, `$BASTAO`, `$SLUG`, `$URL_PUBLICA`).

Evidência real:
- `runner/artefatos_vars.go` `expandirTexto` devolve erro para `${VAR}` sem valor (comportamento bom).
- `orchestrix/backends.go` `expandArgs` usa `os.Expand` com `o.Vars` e, se não achar, `os.Getenv(k)`: variável ausente vira `""` sem erro.
- O `fabricar-apps` não tem nenhum bloco que declare quais variáveis exige.

Como interfere: `legoloop studio-creator --perfil "" --conta "" --slug ...` roda com argumentos vazios; o `n08` pode tentar deploy com `--slug ""` e falhar tarde (ou pior, aplicar em alvo errado). O erro aparece no meio, não na partida.

Como eliminar:
1. Em `expandArgs`, tratar variável vazia ou ausente como erro (`a variável $X não tem valor`), igual a `expandirTexto`.
2. Declarar no DAG (bloco de entradas/requisitos) todas as variáveis do `fabricar-apps`, com o `legoloop exec` recusando a partida se faltar alguma.
3. Teste: rodar com `--var` incompleto e esperar recusa antes do primeiro nó.

---

### G06 • ALTO • "Canonizar" é um processo de PEÇA, aplicado a um APP

Onde: `fabricar-apps` n02 → `legoloop-canonizar` (n01 `legoloop-piece-upgrader` + n02 `legoloop-fechar`).

Evidência real:
- `canonizar/pipeline.dag.json`: descrição "industrialização de peças"; n01 lê `TEMPLATE_PIECE_UNIT.json`.
- `out/upgrade_result.json` (real, 2026-11-20): `"target": "skills/legoloop-matriz/SKILL.md"`, `"peca": "legoloop-matriz"`, `"dimensions": rigor/contracts/provenance/history`.
- `out/fechamento_result.json` (real): `"slug": "matriz"`, `"etapas_concluidas": 9`.

Como interfere: um app (zip, `studio-app.json`, manual, deploy na VPS) não é uma skill com SKILL.md. As 4 dimensões e o fechamento de 9 etapas medem outra coisa. O "fechamento canônico" do app seria um resultado formal sem relação com o app (e G07 faz isso passar).

Como eliminar:
1. Definir o contrato de canonização de app (o que é "canônico" para um app: recibos presentes, contratos V8, manual, catálogo, favicon, etc.; ver `studio-apps/ANTICORPOS.md`).
2. Criar `legoloop-canonizar-app` (ou parametrizar `legoloop-canonizar` com `--alvo app`), com `fechamento_result.json` contendo `slug` do app.
3. Trocar `ref` do n02 e registrar na triagem, SKILL e teste de contrato.

---

### G07 • ALTO • Gates só verificam existência de arquivo (veredito reprovado também passa)

Onde: `fabricar-apps` n01/n02/n03 (`file_exists(...)`); `auditoria-atomica` e01..e05 (`file_exists && word_count >= 30 && !has_pattern('{{')`).

Evidência real:
- Gate do n03: `file_exists('out/05_veredito.md')`. Nenhum teste de conteúdo.
- `auditoria-atomica` e05 só exige 30 palavras: um "REPROVADO" tem o mesmo status `passed` que um "APROVADO".
- `canonizar` tem o gate melhor (`has_pattern ... '^\s*[\{\[]'`), mas o pai o rebaixa para `file_exists`.
- Por código, no `runScript` do n10 (`studio-catalogo registrar`): se o artefato `CATALOGO_SUITE.json` não existe na raiz da pasta de trabalho, o motor grava o STDOUT do comando nele (`backends.go`: `if !artifactExists ... writeArtifact(root, artifact, out)`). O catálogo real do CLI fica em `projetos/studio-apps/CATALOGO_SUITE.json` (padrão da flag `--catalogo`, `onda.go`: `raizArtefatos`). Logo o artefato do n01 provavelmente é o JSON de saída `{atualizado, catalogo, item}`, não o catálogo.

Como interfere: a cadeia prossegue (para homologação) mesmo com auditoria reprovada ou com artefato vazio de significado. É o oposto do propósito do anticorpo ("não publicar sem auditoria").

Como eliminar:
1. Veredito estruturado: o e05 passa a gravar `out/05_veredito.md` com linha `VEREDITO: APROVADO|REPROVADO` e o gate do n03 vira `file_exists(...) && has_pattern('out/05_veredito.md','VEREDITO: APROVADO')`.
2. Gates JSON com schema: o runner já suporta `output.schema` (`evalSchema`); criar `schemas/fechamento-app.v1.json` e `catalogo-item.v1.json`.
3. n01: gate também `has_pattern('CATALOGO_SUITE.json','"slug": "'+$SLUG)` e `"status": "em-producao"`.
4. Teste que injeta veredito REPROVADO e espera o pai falhar.

---

### G08 • ALTO • Timeouts incoerentes: o filho precisa de 4890 s e o pai dá 1800 s

Onde: `fabricar-apps` n01 (`timeout_sec 1800`); `studio-apps` soma dos nós.

Evidência real: soma dos `timeout_sec` do studio-apps = 30+180+300+900+600+300+600+300+900+600+120+60 = 4890 s. `runner.go` `nodeContext` aplica `context.WithTimeout` por nó e o sub-runner herda o `ctx` do pai (`runSubloop → runner.Run(ctx, ...)`). A cadeia dá 3600 s ao `fabricar-apps` inteiro, que ainda precisa de 900 s (n02) e 900 s (n03).

Como interfere: no pior caso o cancelamento acontece no meio de deploy/smoke, deixando a VPS com o app no ar sem catálogo e sem recibo (e G03 apaga o rastro).

Como eliminar:
1. n01 `timeout_sec`/`timeout_seconds` ≥ 4890 + 20% (≈ 5900).
2. `fabricar-apps` n04 da cadeia ≥ 5900 + 900 + 900 + folga (≈ 8000).
3. Teste: para todo nó `subprocesso`, `timeout_pai ≥ soma(timeout_filho)`.

---

### G09 • ALTO • `limits.max_attempts` e `timeout_seconds` não são lidos pelo motor; todo nó repete 1 vez

Onde: todos os DAGs (`limits.max_attempts: 3` no `fabricar-apps`, `1` no `studio-apps`).

Evidência real: `grep -rn "max_attempts|timeout_seconds" internal/*.go` (sem testes) devolve zero linhas. `runner/retry.go`: `MaxNodeRetries = 2` fixo; `ExecuteWithAndon` repete qualquer nó com falha não "permanente".

Como interfere: os nós de efeito colateral do `studio-apps` (conversa no Google/Chrome, deploy, registro de catálogo) declaram `max_attempts: 1`, mas executam 2 vezes. Um deploy parcial pode ser repetido às cegas. O `3` do `fabricar-apps` também é falso (real = 2).

Como eliminar:
1. `ExecuteWithAndon` ler `n.Limits.MaxAttempts` (default 2) no lugar da constante.
2. Marcar `n03_studio_creator`, `n08_studio_deploy`, `n10_catalogo` como `permanent` na primeira falha (já existe `IsPermanent`).
3. Teste: nó com `max_attempts: 1` e executor fake que falha chama `Execute` 1 vez.

---

### G10 • ALTO • Aprovação humana do caderno não está modelada como etapa

Onde: `studio-apps` n07b → n08 (o nome do n08 exige "caderno de auditoria aprovado pelo operador (`studio-caderno aprovar`)"). Não existe nó `stop_gate` entre os dois.

Evidência real: `n08.depends_on` lista n07b e o nó roda como `subprocesso`/automático. O tipo `stop_gate` existe no runner (`Execute`: "Barreira humana"). Em `exec` não interativo, a aprovação não pode ocorrer; e `studio-caderno aprovar` rodado num terminal, fora do DAG, escreve na pasta que o subloop apaga (G03).

Como interfere: ou o deploy bloqueia sempre, ou alguém aprova fora do fluxo e o processo não prova quem aprovou nem quando.

Como eliminar:
1. Inserir `n07c_aprovar_caderno` (`type: stop_gate`, prompt com link do `docs/caderno-auditoria.html`).
2. Gravar `CADERNO_APROVADO.json` (quem, quando) e usá-lo como `context_in` do n08.
3. No `fabricar-apps`, propagar o stop-gate para o terminal do operador (sem rodar em modo `--non-interactive`).

---

### G11 • MÉDIO • Nomes de artefato colidem entre processos e há artefato obsoleto no `out/`

Onde: `out/` compartilhado.

Evidência real: `out/fechamento_result.json` existe desde 2026-11-20 e descreve `matriz`. Os três macroprocessos (`fabricar-pecas`, `fabricar-processos`, `fabricar-apps`) gravam o mesmo `out/fechamento_result.json`; peças e apps gravam o mesmo `out/05_veredito.md`. Hoje `out/05_veredito.md` não existe (`ls` confirma).

Como interfere: na cadeia, apps sobrescreve o resultado de peças; um gate `file_exists` pode passar com arquivo antigo de outro alvo. Nenhum gate confere `slug`.

Como eliminar:
1. Namespace por execução: `out/${RUN_ID}/${slug}/...` (variável injetada pelo runner).
2. Gate com `has_pattern('...','"slug": "'+$SLUG+'"')`.
3. Limpar `out/` no início de cada processo ou usar carimbo de tempo no gate.

---

### G12 • MÉDIO • Granularidade indefinida: "onda" (vários apps) versus `$SLUG` (um app)

Onde: `studio-apps` n02 ("nova onda studio, descoberta top 10" na triagem) versus n04..n10 (`--slug $SLUG`).

Evidência real: a triagem do `studio-apps` cita "descoberta top 10"; o `fabricar-apps` produz um único `CATALOGO_SUITE.json`, um único `out/05_veredito.md` e uma única variável `$SLUG`.

Como interfere: quando a onda traz mais de um app, o fluxo cobre um só ou exige rodar o processo N vezes sem laço, sem veredito consolidado.

Como eliminar:
1. Decidir o contrato: 1 execução = 1 app (e a onda vira loop externo) ou 1 execução = 1 onda (com `foreach` sobre `wave_manifest.json`).
2. Documentar na SKILL e refletir no DAG e no veredito (tabela por app).

---

### G13 • MÉDIO • Documentação, triagem e comandos não batem com o DAG

Onde: `SKILL.md`, `triagem.json`, `skills/legoloop-fabricar-apps/comandos/`.

Evidência real:
- SKILL promete "3 portas (CLI, agente, A2UI)", origem `descoberta|processo|reversa` e `n00_confirmar_modo`. O DAG não tem n00; `studio-apps` n00 fixa `--modo automacao` e a descrição diz "só o modo automação segue neste Processo".
- `legoloop-reversa-app` existe como processo separado e nenhum nó do `fabricar-apps` o chama; `origem=reversa` não é alcançável.
- `triagem.json` aponta `/legoloop-fabricar-apps-construir`, `-canonizar`, `-auditar`; a pasta `comandos/` tem só `legoloop-legoloop-fabricar-apps.md` (nome com prefixo duplicado).
- `git status`: `skills/legoloop-fabricar-apps/SKILL.md` está modificado e não commitado.
- O processo não aparece em `docs/PROCESSOS_CANONIZADOS.md` nem no `README.md` (grep sem resultado), embora esteja em `espinha/registro.json`.

Como interfere: o operador usa comandos que não existem; a triagem roteia para vazio; a SKILL descreve capacidades que o fluxo não tem.

Como eliminar:
1. Gerar os 3 comandos faltantes ou remover os slash commands da triagem.
2. Reescrever a SKILL a partir do DAG real (depois de G04/G06/G12).
3. Commitar SKILL e registrar o processo em `PROCESSOS_CANONIZADOS.md`/README.
4. Teste: cada `slash_command` da triagem tem arquivo em `comandos/`.

---

### G14 • MÉDIO • Critérios de aceitação e spec inexistentes

Onde: `spec_ref` AC-FA-01/02/03 (apps) e AC-CF-01..05 (cadeia); `upstream_signatures.spec`.

Evidência real: `grep -rn "AC-FA-0\|AC-CF-0"` em `docs`, `skills`, `processos`, `internal` (excluindo os próprios DAGs) devolve zero. Em `docs/specs/` não existe spec de fabricar-apps. `upstream_signatures.spec` é um padrão com `${DATA}_SPEC_${TEMA}` sem arquivo real. `tdd_enforced: true` sem nenhum teste do processo.

Como interfere: `internal/artefato/trace.go` só exige `spec_ref` preenchido; o rastro existe no papel e aponta para nada. Sem spec, ninguém define "fabricado" nem "auditado".

Como eliminar:
1. Escrever `docs/specs/2026-12-08_SPEC_FABRICAR_APPS.md` com AC-FA-01..N (cada AC com gate verificável).
2. Fazer `trace.go` falhar se um `spec_ref` não existir em nenhuma spec.
3. Criar o teste TDD do processo (ver M02).

---

### G15 • MÉDIO • Banco de anticorpos genérico, copiado e sem versão estruturada

Onde: `fabricar-apps/ANTICORPOS.md`.

Evidência real: 1 anticorpo, pacote `internal/dag` (pacote Go, que o processo não altera), texto igual ao de `fabricar-pecas`/`fabricar-processos` com palavras trocadas. Faltam `anticorpos.json` e `memoria_execucao.json` (o `studio-apps` tem `anticorpos.json` com 10 regras reais, como contraste AAA, `flex-shrink`, paleta única, ícones; o teste de contrato só confere `ANTICORPOS.md`).

Como interfere: o motor injeta anticorpos no prompt dos nós `skill` (`orchestrix.go` `prepareSkillPrompt` → `InjectPreventiveContext`), mas aqui o único texto disponível é genérico e de outro domínio; os erros reais do `studio-apps` (que o app herda) não são reaproveitados.

Como eliminar:
1. Criar `anticorpos.json` e herdar as regras do `studio-apps`.
2. Reescrever os antídotos com os erros reais de G01..G11 (ex.: "nunca depender de `context_in` para dados entre pai e filho").
3. Ajustar o teste para exigir `anticorpos.json`.

---

### G16 • BAIXO • Roteamento declarado em nós que não usam modelo

Onde: n01..n03 (`routing: sonnet/opus, via 9router`).

Evidência real: `runSubloop` não chama `o.routes(...)`; o roteamento só vale para nós `skill`. O `studio-apps` usa `manual/oficial/model none`.

Como interfere: ruído e falsa expectativa de custo/modelo; `via 9router` sugere dependência de chave que o nó não usa.

Como eliminar: trocar por `routing: {mode: manual, model: none}` nos 3 nós e mover a escolha de modelo para os nós `skill` do filho.

---

## 3. Melhorias (não são defeito, aumentam a qualidade)

### M01 • Verificador de contratos pai→filho no `legoloop validate`
Onde: `internal/dag` (novo `contratos.go`) + `internal/cli/validate`.
Impacto: pega G01, G02, G08 e G05 antes da execução. Hoje `legoloop validate` devolve ✓ nos 5 DAGs (saída real acima), apesar dos defeitos.
Plano:
1. Para cada nó `subprocesso`, carregar o filho (`studiodoc.Store.Get`).
2. Conferir: `subArtifact` pai = artefato final do filho; `context_in` do pai ⊆ `inputs` do nó; `timeout` pai ≥ soma filho; variáveis do filho ⊆ variáveis declaradas do pai.
3. Falhar com mensagem por nó; ligar ao `go test` do `cadeia_fabricacao_test.go`.

### M02 • Teste de ponta a ponta com executor fake
Onde: `internal/artefato` (novo `fabricar_apps_e2e_test.go`), reaproveitando o helper de `internal/orchestrix/subloop_artefato_test.go`.
Impacto: prova o encadeamento n01→n02→n03 sem Chrome/VPS e cumpre o `tdd_enforced: true` que o DAG já declara.
Plano: executor fake grava artefatos esperados; afirmar (a) entradas copiadas, (b) artefato final promovido, (c) veredito REPROVADO derruba o pai, (d) `out/<run_id>` com recibos.

### M03 • Esquemas JSON para os 3 artefatos do pai
Onde: `schemas/` + `output.schema` nos nós.
Impacto: elimina gates "só existe"; `evalSchema` já existe no runner.
Plano: `catalogo-item.v1.json`, `fechamento-app.v1.json`, `veredito.v1.json` (campos `slug`, `veredito`, `evidencias[]`); apontar nos 3 nós.

### M04 • Pré-voo declarado (`requisitos`)
Onde: `fabricar-apps/pipeline.dag.json` (bloco `requisitos`, tipo `dag.Requisito`) + `internal/prevoo`.
Impacto: falha na partida, não no n03 (Chrome 9222, conta Google, acesso SSH à VPS, Traefik, `legoloop.exe` na versão certa).
Plano: declarar cada requisito com `deteccao` e `instalacao` para Windows/Linux/macOS; `legoloop exec` roda o pré-voo antes do n01.

### M05 • Relatório consolidado do app fabricado
Onde: novo artefato `out/<run_id>/RELATORIO_APP.md` gerado após o n03.
Impacto: uma página com slug, URL, hash do deploy, notas das 3 auditorias, link do caderno, veredito e custo (tokens/tempo dos 14 nós). Hoje só o pai (3 nós) aparece no `Report`.
Plano: depende de G03 (retenção); gerar por `script`, sem LLM.

### M06 • Ramo `reversa` explícito
Onde: `fabricar-apps` (novo n00 + nó condicional) e `legoloop-reversa-app`.
Impacto: torna real o que a SKILL promete (`origem=reversa`) e liga o gate de paridade do REA ao pipeline.
Plano: n00 decide a origem; se `reversa`, executa `legoloop-reversa-app` e entrega `PARITY_MATRIX.json` ao n01; senão segue.

### M07 • Auditoria atômica orientada ao app
Onde: `legoloop-auditoria-atomica` (ou nova variante).
Impacto: critérios binários concretos (contraste AAA 7:1, `100dvh` sem rolagem de página, zero `alert/confirm/prompt`, rolagem ≤ 3 px, favicon/manifest, rodapé fixo, 1280 px e 390 px) com evidência por critério, em vez de prosa livre de 30 palavras.
Plano: lista de critérios em JSON, cada um com comando verificável; o veredito agrega.

### M08 • Retomada por checkpoint
Onde: `execution_strategy.rollback_policy` (hoje `abort_and_pause`, `git_strategy: none`, `commit_on_node_pass: false`).
Impacto: falha no n09 não obriga refazer discovery, geração no chat e deploy.
Plano: gravar `CHECKPOINT.json` por nó concluído e fazer `exec --retomar <run_id>` pular nós com recibo válido.

## 4. Hipóteses a verificar (sem prova ainda)

H1 • Credenciais no filho: `sterileEnv` repassa só PATH/HOME/APPDATA/TEMP/LEGOLOOP_ROOT e afins; as pastas copiadas excluem `.env*` (`isSensitiveSubloopRel`). Se o `studio-deploy` espera tokens de Cloudflare/SSH da `.env` da raiz, o n08 falha na pasta estéril. Verificar: ler `internal/studiodeploy` e rodar o n08 em dry-run.
H2 • O gate `file_exists('CATALOGO_SUITE.json')` pode ser satisfeito por stdout (G07). Verificar: executar `legoloop studio-catalogo registrar` em pasta vazia com `--json` e ver o que o motor grava.
H4 • Entradas copiadas: confirmar em dry-run com executor fake que a pasta estéril do n02 chega vazia (G02). Verificar: teste M02.
H3 • Isolamento `execution.mode: isolated` nos nós do pai cria worktree git/cópia temporária do repositório inteiro (`isolated.go`, `createIsolationEnv`). Se o repositório for grande, isto custa tempo extra por nó. Verificar: medir.

## 5. Ordem recomendada de correção

1. G01 + G02 + G03 + G04 (sem isso o processo não funciona de ponta a ponta).
2. G05, G07, G09 (confiança no resultado).
3. G06, G10, G08 (semântica do app e segurança do deploy).
4. G11..G16 e M01..M08 (rastreio, qualidade e retomada).
5. Antes de qualquer implementação: M01 e M02 (testes que falham hoje e viram a prova da correção).
