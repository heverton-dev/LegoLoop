---
name: legoloop-artes-no-ar
author: LegoLoop
description: Use quando precisar levar uma campanha de artes até a landing page publicada, em um só processo composto. Encadeia legoloop-artes-landing e legoloop-studio-deploy. O usuário invoca o processo e ele conduz a criação da landing e o deploy.
consumes: Artifact:CampanhaDeArtes
produces: Artifact:LandingNoAr
artifact: DEPLOY_RECEIPT.json
gate: file_exists('DEPLOY_RECEIPT.json')
suggested_model: sonnet
---

# legoloop-artes-no-ar — Megaprocesso de campanha de artes até a landing no ar

> **Autor:** LegoLoop
> **Versão:** 1.0.0
> **Nível:** MEGA. O filho `legoloop-artes-landing` é HIPER, e a regra de composição soma 1 ao maior nível filho.
> **Motor oficial:** composição de dois processos canônicos, com uma parada humana entre eles. Cada etapa delega ao processo filho e confere o gate do filho.

---

## 1. Contexto e contratos de I/O

**Quando usar:** para transformar uma campanha de artes em landing page publicada. O processo gera as artes, extrai as camadas, monta a landing e faz o deploy.
**Quando NAO usar:** para rodar só uma parte. Use direto `legoloop-artes-landing` (sem deploy) ou `legoloop-studio-deploy` (só deploy).

* **Entradas (Consumes):** `Artifact:CampanhaDeArtes`, a conversa de alinhamento da primeira etapa, e o `.env` do deploy em `${ENV_PATH}`.
* **Saídas (Produces):** `Artifact:LandingNoAr`, que fecha em `DEPLOY_RECEIPT.json`.

## 2. Mapa de artefatos entre as etapas

* Etapa 1 para etapas 2 e 3: o `<app>-vps.zip` da landing, com `docker-stack.yml`, entra como `${ZIP}` do `legoloop-studio-deploy`. O recibo `out/06_gauntlet.json` prova que a landing passou no gauntlet.
* O zip não é artefato declarado do DAG do `legoloop-layers-to-landing`: ele nasce na etapa de empacotamento descrita na SKILL desse processo. A pessoa informa o caminho do zip.
* O `.env` do deploy nunca passa pelo chat. Use `legoloop studio-deploy --conferir` para validar.

## 3. Nós do processo

- n01_artes_landing (P1: Subprocesso legoloop-artes-landing (campanha de artes até a landing)), subprocesso. Gate: `file_exists('out/06_gauntlet.json')`.
- n02_aprovar_pacote (P2: Aprovação humana do pacote zip e do .env), stop_gate. Gate: `prompt('Aprova o deploy do zip informado em ${ZIP}, com o .env conferido por studio-deploy --conferir?')`.
- n03_studio_deploy (P3: Subprocesso legoloop-studio-deploy (landing no ar)), subprocesso. Gate: `file_exists('DEPLOY_RECEIPT.json')`.

## 4. Regras negativas

- PROIBIDO recriar a lógica dos filhos aqui. Delegue sempre ao processo filho.
- PROIBIDO seguir para o deploy sem o gate da etapa 1 aprovado.
- PROIBIDO pedir ou colar token, senha ou chave SSH no chat. Siga a regra de credenciais do `legoloop-studio-deploy`.
- PROIBIDO inventar o `${ZIP}`. A pessoa informa o zip gerado pela landing.
