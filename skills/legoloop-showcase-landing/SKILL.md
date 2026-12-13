---
name: legoloop-showcase-landing
author: LegoLoop
description: Transforma um aplicativo ou Processo canonizado LegoLoop em uma landing page editorial desvinculada com design system, logo, tipografia, servidor MCP nativo, repositorio GitHub isolado e deploy em subdominio proprio no Docker Swarm. Encadeia legoloop-impeccable-design, legoloop-design-ui, legoloop-layers-to-landing, legoloop-github-publisher e legoloop-studio-deploy.
consumes: Artifact:AppOrProcessSource
produces: Artifact:DeployedShowcaseLanding
artifact: out/05_deploy_landing.json
gate: file_exists('out/05_deploy_landing.json')
suggested_model: sonnet
load: lazy
execution_modes: [cli, agente, estudio]
os_support: [windows, linux, macos]
harness_support: [any]
---

# legoloop-showcase-landing — Landing Page Editorial de Aplicativo ou Processo

> **Autor:** LegoLoop
> **Versão:** 1.0.0
> **Motor oficial:** composição de cinco processos canônicos. Cada etapa delega ao processo filho e confere o gate do filho.

---

## 1. Contexto e contratos de I/O

**Quando usar:** logo após a criação completa de um aplicativo (`legoloop-cadeia-fabricacao` ou `legoloop-fabricar-apps`) ou para apresentar um Processo canonizado em uma landing page desvinculada com subdomínio próprio (referências: `orca.dev` e `skills.addy.ie`).
**Quando NÃO usar:** para rodar apenas o deploy da aplicação principal ou para criar landing page a partir de camadas PSD (use `legoloop-artes-landing`).

* **Entradas (Consumes):** `Artifact:AppOrProcessSource`, diretório do aplicativo ou manifesto/documentação do Processo canonizado, além do subdomínio alvo da landing page.
* **Saídas (Produces):** `Artifact:DeployedShowcaseLanding`, landing page publicada em repositório GitHub próprio e no ar em Docker Swarm (`out/05_deploy_landing.json`).

## 2. Mapa de artefatos entre as etapas

* Etapa 1 (`legoloop-impeccable-design`): extrai logo, tipografia, paleta e tokens visuais do aplicativo ou Processo, gravando `DESIGN.md`.
* Etapa 2 (`legoloop-design-ui`): define a direção editorial, seções de explicação técnica e motion scroll a partir de `DESIGN.md`, gravando `out/01_planejar.md`.
* Etapa 3 (`legoloop-layers-to-landing`): gera a landing page em binário único Go com `/studio-admin`, servidor MCP nativo (`POST /mcp`), LGPD, leads e `docker-stack.yml` configurado para o subdomínio isolado, gravando `out/06_gauntlet.json`.
* Etapa 4 (`legoloop-github-publisher`): audita em sala limpa sem vazamento de segredos e publica o repositório isolado da landing page no GitHub, gravando `out/06_publicacao.json`.
* Etapa 5 (`legoloop-studio-deploy`): executa o deploy containerizado no Docker Swarm + Traefik (`--modo swarm`) apontando para o subdomínio dedicado da landing page, gravando `out/05_deploy_landing.json`.

## 3. Nós do processo

- n01_impeccable_design (P1: Subprocesso legoloop-impeccable-design (identidade, logo e tipografia)), subprocesso. Gate: `file_exists('DESIGN.md')`.
- n02_design_ui (P2: Subprocesso legoloop-design-ui (direcao editorial e motion)), subprocesso. Gate: `file_exists('out/01_planejar.md')`.
- n03_layers_to_landing (P3: Subprocesso legoloop-layers-to-landing (binario Go, MCP e stack Swarm)), subprocesso. Gate: `file_exists('out/06_gauntlet.json')`.
- n04_github_publisher (P4: Subprocesso legoloop-github-publisher (repositorio isolado)), subprocesso. Gate: `file_exists('out/06_publicacao.json')`.
- n05_studio_deploy (P5: Subprocesso legoloop-studio-deploy (deploy em subdominio Swarm)), subprocesso. Gate: `file_exists('out/05_deploy_landing.json')`.

## 4. Regras negativas

- PROIBIDO recriar a lógica dos processos filhos aqui. Delegue sempre ao processo filho.
- PROIBIDO acoplar a landing page no mesmo container ou domínio da aplicação principal.
- PROIBIDO expor segredos, tokens ou chaves no chat ou no repositório público da landing page.
- PROIBIDO avançar para publicação ou deploy sem aprovação do gate da etapa anterior.
