---
name: legoloop-cadeia-fabricacao
description: Hiperprocesso completo da cadeia de fabricação: ciclo inicial, peças, Processos, aplicativos e homologação final.
commands:
  - "/legoloop-cadeia-fabricacao"
consumes: Artifact:Home
produces: Artifact:HomologationReport
artifact: docs/reports/${DATA}_REPORT_HOMOLOGACAO_${TEMA}.md
gate: file_exists('docs/reports/${DATA}_REPORT_HOMOLOGACAO_${TEMA}.md')
suggested_model: sonnet
---

# legoloop-cadeia-fabricacao — Hiperprocesso da Cadeia de Fabricação

> **Versão:** 1.0.0
> **Subprocessos:** `legoloop-ciclo` -> `legoloop-fabricar-pecas` -> `legoloop-fabricar-processos` -> `legoloop-fabricar-apps` -> `legoloop-homologacao`.

## 1. Contexto e Contratos de I/O

**Quando usar:** quando precisar conduzir uma iniciativa completa desde a concepção até peças, Processos, aplicativo publicado e homologação do ecossistema.
**Quando NÃO usar:** quando precisar executar apenas uma linha isolada (use `legoloop-fabricar-pecas`, `legoloop-fabricar-processos` ou `legoloop-fabricar-apps`).

- **Consumes:** ideia inicial do usuário em linguagem natural.
- **Produces:** relatório final de homologação em `docs/reports/${DATA}_REPORT_HOMOLOGACAO_${TEMA}.md`.

## 2. Procedimento Determinístico

1. **Ciclo inicial (`n01_ciclo`):** executa `legoloop-ciclo` para aprovar intenção, especificação e plano datados.
2. **Peças (`n02_fabricar_pecas`):** fabrica, canoniza e audita as peças atômicas planejadas.
3. **Processos (`n03_fabricar_processos`):** fabrica, canoniza e audita os Processos compostos.
4. **Aplicativos (`n04_fabricar_apps`):** constrói ou adapta o Processo em aplicativo, canoniza e audita.
5. **Homologação (`n05_homologacao`):** executa `legoloop-homologacao` e emite o relatório final.

## 3. Regras Invioláveis

1. Não inicie fabricação sem concluir `n01_ciclo` com artefatos datados aprovados.
2. Respeite o limite de profundidade de subprocessos (`MaxSubprocessoDepth = 8`) e zero ciclos transitivos.
3. Informe `--var DATA=AAAA-MM-DD --var TEMA=<TEMA>` ao acionar o executor.
