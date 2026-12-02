# Manual Didático: legoloop-studio-architect

- **Data:** 2026-12-02
- **Versão:** 1.0.0
- **Processo:** `legoloop-studio-architect`
- **Natureza:** híbrida: 3 nós determinísticos (n01, n03, n05) e 2 nós com LLM (n02, n04)
- **Motor:** `internal/studioarchitect` (Go nativo) e a CLI `legoloop studio-architect`
- **Origem:** skill externa `studio-apps-go-architect` v8.0

## Sumário

1. **Macro — Fundação:** por que transformar a skill em Processo e qual a fronteira entre o que o LLM faz e o que o motor prova.
2. **Meso — Arquitetura:** os 5 nós, os artefatos de cada nó e os contratos de dados.
3. **Micro — Passo a passo:** cada subcomando, seus gates e os 13 checks do Quality Gate.
