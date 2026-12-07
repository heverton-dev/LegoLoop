---
name: legoloop-fabricar-apps
description: Processo composto de fabricação de aplicativos: constrói ou adapta Processo no estúdio, canoniza e executa auditoria atômica.
commands:
  - "/legoloop-fabricar-apps"
consumes: Artifact:Spec
produces: Artifact:Verdict
artifact: out/05_veredito.md
gate: file_exists('out/05_veredito.md')
suggested_model: sonnet
---

# legoloop-fabricar-apps — Processo Composto de Fabricação de Aplicativos

> **Versão:** 1.0.0
> **Subprocessos:** `legoloop-studio-apps` -> `legoloop-canonizar` -> `legoloop-auditoria-atomica`.

## 1. Contexto e Contratos de I/O

**Quando usar:** quando precisar fabricar um aplicativo do zero ou transformar um Processo canonizado em aplicativo, com canonização e auditoria atômica ao final.
**Quando NÃO usar:** para fabricar peças isoladas (use `legoloop-fabricar-pecas`) ou novos Processos (use `legoloop-fabricar-processos`).

- **Consumes:** especificação em `docs/specs/${DATA}_SPEC_${TEMA}.md` ou slug de Processo canonizado escolhido em `n00_confirmar_modo`.
- **Produces:** aplicativo catalogado em `CATALOGO_SUITE.json`, canonizado e auditado em `out/05_veredito.md`.

## 2. Procedimento Determinístico

1. **Estúdio de aplicativos (`n01_studio_apps`):** executa `legoloop-studio-apps` (incluindo escolha de origem `zero` ou `processo`, adaptação de especificação, construção, auditorias, deploy e catálogo).
2. **Canonizar (`n02_canonizar`):** eleva e fecha o artefato final, gravando `out/fechamento_result.json`.
3. **Auditar (`n03_auditoria_atomica`):** executa `legoloop-auditoria-atomica` e grava `out/05_veredito.md`.

## 3. Regras Invioláveis

1. Não avance para construção sem confirmar a origem (`zero` ou `processo`) em `n00_confirmar_modo`.
2. Não entregue aplicativo sem passar por `n02_canonizar` e `n03_auditoria_atomica`.
3. Mantenha nomes datados em todos os artefatos de `docs/`.
