---
name: legoloop-showcase-landing
author: LegoLoop
description: Transforma um aplicativo ou Processo canonizado LegoLoop em landing page editorial desvinculada via library de templates (orca-app-v1 e addy-process-v1), design system proprietario ou fallback spec_suite_studio_apps_v8, midia real Playwright, barra GitHub/executaveis/CLI, servidor MCP nativo e deploy em subdominio Docker Swarm.
consumes: Artifact:AppOrProcessSource, N00TutoriaisIR@1.0.0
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
> **Versão:** 2.0.0
> **Motor oficial:** composição guiada por `library/` + Design System proprietário ou `spec_suite_studio_apps_v8.md` + captura Playwright + empacotamento Go Swarm.

---

## 1. Contexto e contratos de I/O

**Quando usar:** logo após a criação completa de um aplicativo (`legoloop-cadeia-fabricacao`, `legoloop-fabricar-apps` ou `legoloop-studio-apps`) ou para apresentar um Processo canonizado em uma landing page desvinculada com subdomínio próprio (referências: `orca.dev` e `skills.addy.ie`).
**Quando NÃO usar:** para rodar apenas o deploy da aplicação principal ou para criar landing page de vendas a partir de camadas PSD (use `legoloop-artes-landing`).

* **Entradas (Consumes):** `Artifact:AppOrProcessSource`, `N00TutoriaisIR@1.0.0` (`catalogo.json` / `tutorials.json` gerado por `legoloop-video-tutorial` para Apps ou `legoloop-video-explicativo` para Processos), repositório/diretório do alvo e subdomínio.
* **Saídas (Produces):** `Artifact:DeployedShowcaseLanding`, entrega dual em `projetos/showcases/<slug>/tecnica` e `projetos/showcases/<slug>/comercial`, publicada em repositório GitHub isolado e no ar em Docker Swarm (`out/05_deploy_landing.json`).

## 2. Library de Templates e Modelagem

* O catálogo oficial vive em `processos/legoloop-showcase-landing/library/catalogo.json`.
* **Seleção automática:** `orca-app-v1` para Aplicações (`orca.dev`) e `addy-process-v1` para Processos (`skills.addy.ie`).
* **Modelagem de novo template:** quando o usuário solicitar um novo modelo, gere `ficha_tecnica.md` (tipo, dobras dinâmicas, grid responsivo, tokens, motion e regras negativas) e `ancora_visual.png` (wireframe `1280px` e `390px`) antes de construir a página.

## 3. Mapa de etapas e gates

* `n00_consultar_library`: lê `library/catalogo.json`, recomenda o template adequado (`orca-app-v1` ou `addy-process-v1`) ou executa a modelagem de novo template, gravando `out/00_library.json`.
* `n01_impeccable_design`: herda o design system proprietário do alvo (`tokens/tokens.css`, `DESIGN.md`, `--kf-app-brand`, logo, tipografia) ou aplica obrigatoriamente o fallback de `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md` Seção 7.2 (`#F8F9FA`, `--kf-*`, cabeçalho `56px` sem badge, rodapé MIT, zero emojis), gravando `DESIGN.md`.
* `n02_design_ui`: planeja as dobras dinâmicas mobile-first orientadas aos diferenciais reais do alvo seguindo `ficha_tecnica.md`, `ancora_visual.png`, aba `Tutoriais` (`N00TutoriaisIR@1.0.0`) e barra universal (**GitHub** + **Download `.exe`/`.msi`/`.AppImage`/`.dmg`/`.zip`** quando aplicável + **CLI copiável**), gravando `out/01_planejar.md`.
* `n03_captura_playwright`: para alvos App, sobe a aplicação localmente e captura prints reais em `1280px`, `768px` e `390px` além de vídeo `.webm` da aplicação em ação, gravando `out/02_midia_real.json`.
* `n04_build_showcase_go`: gera binário único Go stdlib em `projetos/showcases/<slug>/` com 3 rotas (`/` comercial pura com botões em 1 linha e 3 dobras incluindo mockups com vídeo em repetição contínua, `/tutoriais` estilo plataforma de cursos com player 1080p e SVGs `CC`/`1x-2x`/`Normal`/`Esticado`/`PiP`/`Tela Cheia`, e `/implantacao` técnica com arquitetura, snippets reais e FAQ), layout mobile-first (`320px`–`1280px`), servidor MCP nativo (`POST /mcp`) e `docker-stack.yml` Swarm, gravando `out/03_gauntlet_showcase.json`.
* `n05_gate_visual_preview`: executa auditoria Playwright em `320px`, `360px`, `390px`, `768px` e `1280px` + `studio-audit uiux` (zero erros de console, zero imagens quebradas, zero overflow horizontal, zero links 404) e exige aprovação humana no preview local (`out/04_preview_aprovado.json`).
* `n06_github_publisher`: audita em sala limpa sem vazamento de segredos e publica o repositório isolado da landing page no GitHub, gravando `out/06_publicacao.json`.
* `n07_studio_deploy`: executa o deploy containerizado no Docker Swarm + Traefik (`--modo swarm`) apontando para o subdomínio dedicado, gravando `out/05_deploy_landing.json`.

## 4. Regras negativas

- PROIBIDO reutilizar template fixo de PSD, combos ou funil obrigatório de WhatsApp (`AC-SHOWCASE-DYN-001`).
- PROIBIDO ignorar o fallback da `spec_suite_studio_apps_v8.md` quando o alvo não possuir design system próprio (`AC-SHOWCASE-DS-001`).
- PROIBIDO publicar no GitHub ou VPS sem aprovação do preview local e do gate Playwright (`AC-SHOWCASE-GATE-001`).
- PROIBIDO acoplar a landing page no mesmo container ou domínio da aplicação principal.
- PROIBIDO expor segredos, tokens ou chaves no chat ou no repositório público.
