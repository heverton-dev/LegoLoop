---
name: legoloop-fabricar-processos
description: Processo composto de fabricação de Processos: compõe grafo e matriz, canoniza e executa auditoria assistida de Processos.
commands:
  - "/legoloop-fabricar-processos"
consumes: Artifact:Intent
produces: Artifact:ProcessAuditVerdict
artifact: out/04_auditoria_processo_veredito.json
gate: file_exists('out/04_auditoria_processo_veredito.json')
suggested_model: sonnet
---

# legoloop-fabricar-processos — Processo Composto de Fabricação de Processos

> **Versão:** 1.0.0
> **Subprocessos:** `legoloop-fabricar` -> `legoloop-canonizar` -> `legoloop-auditoria-processos`.

## 1. Contexto e Contratos de I/O

**Quando usar:** quando precisar fabricar um novo Processo composto, registrá-lo no cofre, canonizá-lo e homologá-lo com auditoria assistida.
**Quando NÃO usar:** para fabricar apenas uma peça única (use `legoloop-fabricar-pecas`) ou aplicativos (use `legoloop-fabricar-apps`).

- **Consumes:** intenção aprovada em `docs/intents/${DATA}_INTENT_${TEMA}.md`.
- **Produces:** veredito estruturado da auditoria em `out/04_auditoria_processo_veredito.json`.

## 2. Procedimento Determinístico

1. **Fabricar Processo (`n01_fabricar`):** executa `legoloop-fabricar` e projeta o grafo validado no cofre.
2. **Canonizar (`n02_canonizar`):** executa `legoloop-piece-upgrader` e `legoloop-fechar`, gravando `out/fechamento_result.json`.
3. **Auditar Processo (`n03_auditoria_processos`):** executa a auditoria nó a nó, aplica correções em lote e valida com `legoloop espinha verificar`.

## 3. Regras Invioláveis

1. Não declare Processo pronto sem `triagem.json`, `ANTICORPOS.md` e registro em `espinha/registro.json`.
2. Não pule a validação mecânica da espinha nem o linter taxonômico.
3. Mantenha nomes datados em todos os artefatos de `docs/`.
