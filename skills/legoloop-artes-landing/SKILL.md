---
name: legoloop-artes-landing
author: LegoLoop
description: Use quando precisar levar uma campanha de artes até a landing page, em um só processo composto. Encadeia legoloop-conexao-artes, legoloop-layers-extract e legoloop-layers-to-landing. O usuário invoca o processo e ele conduz as três etapas.
consumes: Artifact:CampanhaDeArtes
produces: Artifact:LandingDaCampanha
artifact: out/06_gauntlet.json
gate: exit_code == 0
suggested_model: sonnet
---

# legoloop-artes-landing — Macroprocesso de campanha de artes até a landing page

> **Autor:** LegoLoop
> **Versão:** 1.0.0
> **Motor oficial:** composição de três processos canônicos. Cada etapa delega ao processo filho e confere o gate do filho.

---

## 1. Contexto e contratos de I/O

**Quando usar:** para transformar uma campanha de artes em landing page. O processo produz o PSD da campanha, extrai as camadas em PNG e monta a landing a partir do manifesto das camadas.
**Quando NÃO usar:** para rodar só uma das três etapas. Use direto `legoloop-conexao-artes`, `legoloop-layers-extract` ou `legoloop-layers-to-landing`.

* **Entradas (Consumes):** `Artifact:CampanhaDeArtes`, a conversa de alinhamento da primeira etapa.
* **Saídas (Produces):** `Artifact:LandingDaCampanha`, que fecha em `out/06_gauntlet.json`.

## 2. Mapa de artefatos entre as etapas

* Etapa 1 para etapa 2: o arquivo `.psd` da peça, gerado em `03-producao`, entra como `${PSD_INPUT}` do `legoloop-layers-extract`. A pessoa escolhe qual `.psd` entra.
* Etapa 2 para etapa 3: o `manifest.json` gravado em `${OUT_DIR}` pelo `legoloop-layers-extract` entra como `manifest.json` do `legoloop-layers-to-landing`.
* Este processo não inclui `legoloop-studio-deploy`: os DAGs não têm artefato em comum com a landing.

## 3. Nós do processo

- n01_conexao_artes (P1: Subprocesso legoloop-conexao-artes (campanha de artes)), subprocesso. Gate: `file_exists('04-entrega/${DATA}_manifesto-entrega.json')`.
- n02_layers_extract (P2: Subprocesso legoloop-layers-extract (camadas do PSD)), subprocesso. Gate: `file_exists('out/03_validacao.json')`.
- n03_layers_to_landing (P3: Subprocesso legoloop-layers-to-landing (landing page das camadas)), subprocesso. Gate: `file_exists('out/06_gauntlet.json')`.

## 4. Regras negativas

- PROIBIDO recriar a lógica dos filhos aqui. Delegue sempre ao processo filho.
- PROIBIDO seguir para a etapa 2 sem o gate da etapa 1 aprovado.
- PROIBIDO inventar o `${PSD_INPUT}`. A pessoa escolhe o arquivo `.psd` gerado pela etapa 1.
