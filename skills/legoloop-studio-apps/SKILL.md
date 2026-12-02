---
name: legoloop-studio-apps
description: Macroprocesso composto da Suíte Studio que encadeia preparação da sessão Chrome 9222 (legoloop-browser-automation), descoberta e auditoria de especificações (legoloop-studio-discovery), fabricação automatizada (legoloop-studio-creator) e publicação em produção (legoloop-studio-deploy).
consumes: Artifact:Home
produces: Artifact:DeployReceipt
artifact: DEPLOY_RECEIPT.json
gate: file_exists('DEPLOY_RECEIPT.json')
---

# Skill `legoloop-studio-apps`

## Quando usar
Use esta Skill quando quiser executar o Processo composto completo de uma onda da Suíte Studio do início ao fim: escolher a conta do navegador, descobrir e auditar as especificações da onda, fabricar os pacotes `.zip` e publicar em produção.

## Cadeia oficial de subprocessos
1. `legoloop-browser-automation` (`BROWSER_SESSION.json`): lista/seleciona a conta Google e valida a sessão na porta 9222.
2. `legoloop-studio-discovery` (`wave_manifest.json` + `DISCOVERY_RECEIPT.json`): ranqueia Top 50 para Top 10, valida contraste AAA/paleta e audita as `N+1` entregas.
3. `legoloop-studio-creator` (`CREATOR_RECEIPT.json`): consome `--spec`, `--mestre`, `--bastao` e `--dir-specs` em modo `--lote`, salvando os pacotes em `pacotes/para-deploy/`.
4. `legoloop-studio-deploy` (`DEPLOY_RECEIPT.json`): publica cada pacote com `.env` seguro, Docker/Swarm e GitHub satélite, movendo para `pacotes/em-producao/`.

## Invariantes
- Pasta oficial de referências normativas: `C:\Users\trcnologia\Desktop\LegoLoop\docs\references\ref-legoloop-studio-apps` (`spec_suite_studio_apps.md`, `PROMPT_MESTRE_NOVO_APP.md`, `INCLUIR_TODO_PROMPT_NOVO.md`).
- Nunca pule a auditoria do `legoloop-studio-discovery` (`DISCOVERY_RECEIPT.json`) antes de fabricar pacotes.
- Nunca exponha senhas ou tokens do `.env` no chat; o acesso Google usa apenas cookies persistidos pelo `legoloop-browser-automation`.
