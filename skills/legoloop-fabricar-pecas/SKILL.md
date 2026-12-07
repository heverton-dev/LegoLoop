---
name: legoloop-fabricar-pecas
description: Processo composto de fabricação de peças únicas: fabrica a peça atômica, canoniza e executa auditoria atômica.
commands:
  - "/legoloop-fabricar-pecas"
consumes: Artifact:Plan
produces: Artifact:Verdict
artifact: out/05_veredito.md
gate: file_exists('out/05_veredito.md')
suggested_model: sonnet
---

# legoloop-fabricar-pecas — Processo Composto de Fabricação de Peças

> **Versão:** 1.0.0
> **Subprocessos:** `legoloop-fabricar-peca-unica` -> `legoloop-canonizar` -> `legoloop-auditoria-atomica`.

## 1. Contexto e Contratos de I/O

**Quando usar:** quando precisar fabricar, canonizar e auditar uma peça única (skill, script, hook, MCP ou gate) do zero até o veredito binário.
**Quando NÃO usar:** quando precisar compor um Processo completo com múltiplos nós (use `legoloop-fabricar-processos`) ou fabricar aplicativos (use `legoloop-fabricar-apps`).

- **Consumes:** plano aprovado em `docs/plans/${DATA}_PLAN_${TEMA}.md` ou especificação da peça única.
- **Produces:** veredito binário final em `out/05_veredito.md` com peça canonizada.

## 2. Procedimento Determinístico

1. **Fabricar peça (`n01_fabricar_peca`):** executa `legoloop-fabricar-peca-unica` e grava `out/01_processo.md`.
2. **Canonizar (`n02_canonizar`):** eleva a peça com `legoloop-piece-upgrader` e fecha com `legoloop-fechar`, gravando `out/fechamento_result.json`.
3. **Auditar (`n03_auditoria_atomica`):** executa `legoloop-auditoria-atomica` e emite o veredito em `out/05_veredito.md`.

## 3. Regras Invioláveis

1. Não pule `n02_canonizar` nem `n03_auditoria_atomica`.
2. Não grave artefatos sem data quando referenciar `docs/plans/${DATA}_PLAN_${TEMA}.md`.
3. Execute `legoloop validate` após qualquer ajuste no grafo do Processo.
