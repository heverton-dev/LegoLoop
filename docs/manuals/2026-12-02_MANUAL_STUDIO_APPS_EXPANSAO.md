# Manual Operacional • Expansão do `legoloop-studio-apps`

**Data:** 2026-12-02  
**Escopo:** modos automação e harness, chats por perfil, auditorias, deploy com smoke e rollback, catálogo local.  
**Base normativa:** `docs/specs/2026-12-02_SPEC_STUDIO_APPS_EXPANSAO.md` e a spec mestre v8 em `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`.

---

## 1. O que mudou, em linguagem simples
Antes, o Processo parava no deploy. Agora ele escolhe o modo, fabrica o app, audita três vezes, publica, confere em produção e registra no catálogo local. Cada passo grava um recibo com o SHA-256 do zip. Se o zip mudar, os recibos antigos deixam de valer.

## 2. Escolher o modo e o chat
```powershell
legoloop studio-apps iniciar --modo automacao --chat gemini --conta NOME
legoloop studio-apps iniciar --modo harness --mestre docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md
```
- `automacao`: o app nasce no chat do navegador (Chrome 9222).
- `harness`: o agente do harness usa o `legoloop-studio-architect`, sem navegador. Rode `legoloop studio-apps harness --bastao ARQ [--manifesto ARQ] [--specs DIR]`. O comando grava `HARNESS_RECEIPT.json`.
- Sem `--modo`, o comando pergunta. Com `--json`, a pergunta sai como superfície A2UI e o código de saída é 3.
- O nó `n00_confirmar_modo` (`studio-apps confirmar --modo MODO`) reprova se `MODO.json` indicar o outro modo.

## 3. Chats por perfil e cardápio de contas
```powershell
legoloop chat-perfil mapear --url URL --id ID --conta NOME
legoloop chat-perfil testar --id ID --conta NOME
legoloop chat-perfil listar
legoloop studio-apps cardapio registrar --conta NOME --chat ID --plano TEXTO
```
Só o `testar` confirma o login da conta no chat. Nenhum perfil guarda senha, cookie ou token.

## 4. Fabricar o app
```powershell
legoloop studio-creator --perfil ID --conta NOME --spec ARQ --mestre ARQ --bastao ARQ --prompts-afunilamento docs/references/ref-legoloop-studio-apps/prompts_afunilamento.json
legoloop studio-architect classificar --slug PALAVRA --porte 2 --spec-app ARQ --bastao ARQ --spec-mestre ARQ
legoloop studio-architect especificacao --slug PALAVRA --dest DIR --harness
legoloop studio-architect gate --slug PALAVRA --dest DIR
```
- Passe o caminho de `--prompts-afunilamento` por inteiro. O padrão só resolve a partir da raiz do repositório.
- `--harness` na `especificacao` exige `spec_app`, `bastao` e `spec_mestre` em `porte.json`, com SHA-256 que confere.

## 5. As três auditorias
```powershell
legoloop studio-audit uiux --dest DIR --slug PALAVRA --zip ZIP
legoloop studio-audit ciber --dest DIR --slug PALAVRA --zip ZIP [--sem-vuln MOTIVO]
legoloop studio-audit estresse --dest DIR --slug PALAVRA --zip ZIP [--tier N] [--sem-sqlite MOTIVO]
```
- Cada comando grava `AUDITORIA_UIUX.json`, `AUDITORIA_CIBER.json` ou `AUDITORIA_ESTRESSE.json` em `<dest>/auditoria` (ou em `--recibos`).
- Uma dispensa exige motivo. O motivo fica no recibo.
- Auditoria reprovada sai com 1, grava `CORRECOES_<slug>.md` e sugere `legoloop anticorpos registrar`.
- Para corrigir: `legoloop studio-creator --perfil ID --conta NOME --spec ARQ --mestre ARQ --correcoes CORRECOES_<slug>.md`. O arquivo entra como último anexo e a execução usa 0 rodadas, salvo `--rodadas` explícito.

## 6. Deploy, smoke test e rollback
```powershell
legoloop studio-deploy --env ARQ --zip ZIP --saida DIR [--auditoria DIR] [--sem-auditoria MOTIVO]
legoloop studio-deploy smoke --slug PALAVRA --url https://HOST/ --saida DIR [--servico SVC] [--dry-run]
legoloop studio-deploy reverter --slug PALAVRA --zip NOME.zip --em-producao DIR --para-deploy DIR --saida DIR [--dry-run]
```
- O deploy exige os três recibos aprovados e com o mesmo SHA-256 do zip. Sem eles, para antes de tocar a VPS.
- O smoke confere HTTPS 200 sem redirecionamento, certificado com 7 dias ou mais e a rota Traefik com `Host(...)` literal. Grava `SMOKE_RECEIPT.json`.
- Smoke reprovado: o comando sugere o `reverter`. O `reverter` roda `docker service rollback`, devolve o zip a `pacotes/para-deploy/` e grava `status: revertido`.
- Toda chamada `ssh` usa `BatchMode=yes`, `ConnectTimeout=8`, `ServerAliveInterval=5`, `ServerAliveCountMax=2` e tem prazo de execução.

## 7. Catálogo local
```powershell
legoloop studio-catalogo registrar --slug PALAVRA --dest DIR [--recibos DIR] [--catalogo pacotes/CATALOGO_SUITE.json] [--manual ARQ]
```
- Só registra com o smoke aprovado, o deploy concluído e as três auditorias válidas.
- O item traz slug, nome, categoria, versão, cor, subdomínio, SHA-256 do zip, caminhos do manual e do `COMO_INSTALAR.md`, e os 5 recibos.
- Rodar de novo com o mesmo slug atualiza o item. O catálogo de produção do Launcher não é tocado.

## 8. Conferir os Processos
```powershell
legoloop validate processos/legoloop-studio-apps/pipeline.dag.json
legoloop validate processos/legoloop-studio-apps-harness/pipeline.dag.json
```
O primeiro tem 12 nós (`n00` a `n10`, mais `n07b_caderno_auditoria`). O segundo segue a mesma ordem a partir de `n05`. Nos dois, o caderno fica entre a última auditoria e o deploy.

## 9. Códigos de saída
`0` ok, `1` reprovado ou falha, `2` uso incorreto, `3` pergunta pendente (só com `--json`).

## 10. Cada nó do Macroprocesso: recebe, processa, entrega

O DAG de automação tem 12 nós. O DAG harness usa n00, n01, n02 (architect no lugar de browser, discovery e creator) e depois n05 a n10, com o n07b entre n07 e n08. Cada nó só roda se o anterior saír com exit 0 (`abort_and_pause`).

| Nó | Recebe | Processa | Entrega |
|---|---|---|---|
| n00_confirmar_modo | `MODO.json` (escolha de modo, chat e conta, gravada por `studio-apps iniciar`) | `studio-apps confirmar --modo`: reprova se o modo gravado não for o do Processo; confere o SHA-256 da spec mestre v8 | `MODO.json` conferido (exit 0 ou 1) |
| n01_browser_automation | `MODO.json` | Abre o Chrome 9222 com a conta escolhida e confere a sessão Google (`legoloop-browser-automation`) | `BROWSER_SESSION.json` |
| n02_studio_discovery | `BROWSER_SESSION.json` | Ranqueia 50 ideias até as 10 melhores, escolhe cores com contraste AAA, fecha a onda e audita as N+1 entregas | `wave_manifest.json` e `DISCOVERY_RECEIPT.json` |
| n03_studio_creator | sessão, `wave_manifest.json`, spec do app, spec mestre, bastão e `prompts_afunilamento.json` (caminho explícito) | `studio-creator`: envia ao chat do perfil (ChatGPT, Gemini ou outro mapeado), roda as rodadas de melhoria e baixa o zip | zip em `pacotes/para-deploy/` e `CREATOR_RECEIPT.json` |
| n04_gate_architect | `CREATOR_RECEIPT.json` e o zip extraído | `studio-architect gate`: 23 checks (design, a11y, rotas, saúde, `go.mod`, tokens, modais próprios) | `gate.json` |
| n05_auditoria_uiux | `gate.json` | `studio-audit uiux`: visual 1280 e 390 px, contraste AAA, regras de design, a11y, sem rolagem, PDF em cinza | `AUDITORIA_UIUX.json` (SHA-256 do zip) |
| n06_auditoria_ciber | `AUDITORIA_UIUX.json` | `studio-audit ciber`: govulncheck, arquivos proibidos, segredos, cabeçalhos, CSRF, cookies, SBOM | `AUDITORIA_CIBER.json` e `SBOM.json` |
| n07_auditoria_estresse | `AUDITORIA_CIBER.json` | `studio-audit estresse`: sobe o app, rotas do manifesto, carga, 3 reinícios com dados intactos, backup e restauração | `AUDITORIA_ESTRESSE.json` |
| n07b_caderno_auditoria | os 3 recibos, o zip, a pasta do app, `gate.json` e os tokens `--kf-*` | `studio-caderno gerar`: sobe o app, descobre as rotas reais, tira os prints de 1280 e 390 px no Chrome headless, mede peso e contraste, calcula o SHA-256 do zip, monta o HTML e só o grava depois de validar o contrato (AC-REA-005 e AC-SEP-001) | `docs/caderno-auditoria.html` na pasta do app (fora do zip) e `CADERNO_RECEIPT.json` nos recibos |
| n08_studio_deploy | os 3 recibos, `CADERNO_RECEIPT.json` e `CADERNO_APROVACAO.json` | Trava: recibos e caderno aprovados pelo operador, todos com o mesmo SHA-256 do zip. Depois publica (Launcher ou Swarm via SSH), cria DNS e o repositório satélite, move o zip para `em-producao` | `DEPLOY_RECEIPT.json` |
| n09_smoke_producao | `DEPLOY_RECEIPT.json` e a URL pública | `studio-deploy smoke`: HTTPS 200 sem redirecionamento, certificado com 7 dias ou mais, rota Traefik com `Host(...)` literal | `SMOKE_RECEIPT.json` (aprovado, reprovado ou revertido) |
| n10_catalogo | `SMOKE_RECEIPT.json` aprovado e os outros 4 recibos | `studio-catalogo registrar`: junta nome, categoria, versão, cor, subdomínio, SHA-256, manual e `COMO_INSTALAR.md`; repetir o slug atualiza | `pacotes/CATALOGO_SUITE.json` |

### Desvios
- Auditoria reprovada: grava `CORRECOES_<slug>.md`, sai com 1 e sugere `anticorpos registrar`. O `studio-creator --correcoes` reenvia com 0 rodadas.
- Smoke reprovado: `studio-deploy reverter` faz `docker service rollback` e devolve o zip a `para-deploy`.
- Modo harness: n02 chama o `legoloop-studio-architect` (classificar, especificação, fundação, fatias, gate, empacotar) e entrega `HARNESS_RECEIPT.json`. O gate dele faz o papel do n04.

### O caderno de auditoria (n07b)
O caderno é uma auditoria de pré-produção. Roda depois das três auditorias e antes do deploy, porque descreve o pacote que vai para produção. Gerado depois do deploy, ele não serviria: o auditor não poderia pedir ajuste antes de o app ir ao ar.
- **Fora do zip:** o caderno fica em `docs/` da pasta do app, nunca dentro do `.zip`. Pôr o arquivo no zip mudaria o SHA-256 que as três auditorias leram.
- **Pacote auditado:** a capa mostra o nome do zip e o início do SHA-256. O recibo guarda o SHA-256 inteiro. Sem o zip, o caderno aponta isso como pendência técnica.
- **Checks dispensados:** o gate do architect aceita um check dispensado com motivo (por exemplo `govulncheck` sem acesso à base). O caderno conta esse check como aprovado, mostra o nome na capa e o recibo o lista em `checks_dispensados`.
- **Comando:** `legoloop studio-caderno gerar --onda NOME --slug SLUG`. Para conferir um caderno que já existe: `legoloop studio-caderno validar --onda NOME --slug SLUG`.
- **O que sai:** `docs/caderno-auditoria.html` (um HTML só, abre por `file://`) e `CADERNO_RECEIPT.json` com o SHA-256, a rodada, as folhas, os prints e as pendências.
- **Rodada:** a primeira é `r1`. Cada nova geração sobe uma (`r2`, `r3`, ...), e o armazenamento local do navegador guarda as decisões do auditor com a rodada na chave. `--rodada rN` força a rodada.
- **Evidência real:** os prints vêm do Chrome ou do Edge da máquina (`CHROME_PATH` aponta outro), com perfil descartável e sem a porta 9222. Peso, contraste, `studio-gate` e `go test` vêm de medição ou de `gate.json`. O que não tem prova aparece como pendência.
- **Rotas:** a raiz, cada página `.html` de `web/` e cada rota de hash (`#/rota` ou `data-route`). Rota que só existe por clique, sem URL, não entra.
- **Limite da captura:** o print mostra o que um visitante sem sessão vê. Tela atrás de login aparece como o app a entrega a quem não entrou.
- **Aprovação do operador:** depois de gerar, o agente mostra o caderno ao operador e pergunta no chat. Só com o sim dele roda `legoloop studio-caderno aprovar --onda NOME --slug SLUG --por OPERADOR`. O comando grava `CADERNO_APROVACAO.json` com a rodada, o SHA-256 do zip e o nome de quem aprovou. Caderno com pendência técnica, de outro zip ou sem recibo não se aprova. O agente nunca aprova por ele.
- **Trava do deploy:** `studio-deploy` confere, antes de tocar a VPS, os três recibos e o caderno. O caderno precisa existir, certificar o zip atual e ter a aprovação da mesma rodada. Caderno gerado de novo (`r2`) invalida a aprovação de `r1`. `--sem-caderno MOTIVO` dispensa a trava, e o motivo vai ao stderr. Com `--onda`, o deploy lê recibos e caderno de `recibos/<slug>`, a pasta onde `studio-audit` e `studio-caderno` gravam. No Processo `legoloop-studio-deploy`, `SAIDA` é essa pasta.
- **Estado da onda:** `studio-apps estado` aponta o caderno, depois a aprovação e só então o deploy.
- **Prompt:** sem pendência técnica e sem anotação, a área do prompt mostra "Nenhuma iteração a ser feita • Aplicação 100% funcional e aprovada no Studio Gate." e `Copiar Prompt` fica desabilitado.
- **Saídas:** `0` caderno gravado ou aprovado, `1` falha (app não sobe, nenhum print, contrato violado, caderno que não se aprova), `2` uso incorreto (inclui `aprovar` sem `--por`).

## 11. Pasta única de artefatos

Tudo que o macroprocesso gera fica em `projetos/studio-apps/<onda>/`, com uma subpasta por nó do DAG. A pasta `projetos/` é ignorada pelo git, e nada é gravado na raiz do repositório.

```
projetos/studio-apps/
  CATALOGO_SUITE.json                 catálogo local (todas as ondas)
  <onda>/
    n00_confirmar_modo/MODO.json
    n01_browser_automation/BROWSER_SESSION.json
    n01_studio_discovery/             wave_manifest.json, DISCOVERY_RECEIPT.json, specs, bastão
    n02_studio_architect/studio-<slug>/   projeto de cada app (harness) e HARNESS_RECEIPT.json
    n03_studio_creator/               zips e CREATOR_RECEIPT.json (modo automação)
    n08_studio_deploy/em-producao/    zips publicados
    recibos/<slug>/                   AUDITORIA_*.json, DEPLOY_RECEIPT.json, SMOKE_RECEIPT.json, CORRECOES_<slug>.md
    _scripts_do_agente/               scripts e anotações soltas
```

Como usar: passe `--onda NOME` em cada comando (`studio-apps`, `studio-discovery`, `studio-creator`, `studio-architect --slug`, `studio-audit`, `studio-deploy`, `studio-catalogo`, `browser-automation verificar`). O comando monta a subpasta do nó sozinho. Os DAGs já passam `--onda $ONDA`.

Guarda: `--dest`, `--dir`, `--saida`, `--recibos`, `--catalogo`, `--em-producao` e `--para-deploy` só valem dentro de `projetos/studio-apps` (ou da pasta temporária, com caminho absoluto). `.`, `..` e qualquer outra pasta saem com exit 2. Sem `--onda` e sem pasta, o comando recusa em vez de gravar na raiz.

Esta regra substitui `pacotes/para-deploy`, `pacotes/em-producao` e `pacotes/CATALOGO_SUITE.json` citados na SPEC.

## 12. Memória da onda e retomada

Cada onda (projeto) tem uma memória volátil em `projetos/studio-apps/<onda>/MEMORIA.json`. O primeiro comando com `--onda` cria o arquivo. A partir daí, todo comando do macroprocesso (`studio-apps`, `studio-discovery`, `studio-creator`, `studio-architect`, `studio-audit`, `studio-deploy`, `studio-catalogo`, `browser-automation`) registra o passo: `iniciado`, depois `concluido` ou `falhou` (com o código de saída e o número de tentativas). Pergunta pendente (exit 3) fica como `iniciado`, aguardando o operador.

Por que uma memória por onda: vários agentes podem rodar o mesmo Processo ao mesmo tempo, cada um no seu projeto, sem se misturar. No mesmo projeto, a gravação usa trava de arquivo e não perde passos.

```powershell
legoloop studio-apps estado --onda onda-despesas          # onde parou e o próximo comando
legoloop studio-apps estado --onda onda-despesas --json
legoloop studio-apps harness --onda onda-despesas --bastao ARQ            # retoma
legoloop studio-apps harness --onda onda-despesas --bastao ARQ --refazer  # recomeça tudo
legoloop studio-apps encerrar --onda onda-despesas --confirmar            # só quando o operador disser "encerramos"
```

- `estado` só lê. Ele cruza a memória com os artefatos em disco (modo, descoberta, fabricação e, por app, as três auditorias, o deploy, o smoke e o catálogo) e imprime `Próximo:`.
- O harness reaproveita o app aprovado cujo zip continua com o mesmo SHA-256 (`retomado: true` no `HARNESS_RECEIPT.json`). Zip ausente ou alterado refaz o app. Assim a retomada não gasta modelo à toa.
- `encerrar` apaga só `MEMORIA.json`. Os artefatos da onda ficam. Sem `--confirmar`, o comando recusa com exit 2.

## 13. Aprovação das especificações no harness

O architect não tem Stop-Gate. O n02 usa modelo e escreve `especificacao.md`; nenhum humano responde dentro dele. O aprovo do operador entra no n03: o harness passa `--var APROVADO_POR=operador` e o `studio-architect fundacao --aprovado-por` grava `especificacao.json` com `aprovado: true`, a data e o operador. O n03 grava por cima do que o modelo escreveu, então o modelo nunca aprova por conta própria. Sem a variável, o n03 recusa.

- No terminal: `legoloop studio-apps harness --onda NOME --bastao ARQ` pergunta uma vez "Aprovar as especificações de todos os apps da onda de uma vez? [S/n]". S aprova o lote e o harness segue sozinho. `n` cancela sem fabricar nada. O Git Bash entrega o teclado como pipe, e o harness aceita isso.
- Pelo agente (sem teclado): o comando sai com 3 e imprime o comando exato. O agente pergunta ao operador no chat e, com o sim dele, roda de novo com `--aprovar-specs`. Se o operador preferir, cola o comando no terminal. O agente nunca aprova por ele.
- Se o agente rodar `legoloop exec` na mão com um Stop-Gate qualquer, o prompt imprime "Agente sem teclado" com a mesma orientação (`--yes` depois do sim no chat). Entrada fechada sem resposta nunca aprova.
- A retomada continua igual: app aprovado com o zip intacto não volta ao architect.
