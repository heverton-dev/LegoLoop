---
name: legoloop-motion-audit
description: Use quando precisar auditar uma a uma as Peças de motion graphics em docs/motion-style/library/, pesquisar referências abertas na Web e GitHub (Remotion, Framer Motion, GSAP), evoluir cada Peça para v2 mantendo retrocompatibilidade e emitir relatório comparativo de notas Antes vs Depois. NÃO use para renderizar vídeos finais sem auditoria.
compatibility: Windows/Linux, PowerShell 5.1+, Go 1.22+, Node.js, Remotion
allowed-tools: read_file write_file edit_file run_command search_web
consumes: Artifact:MotionLibraryCatalog
produces: Artifact:MotionAuditReport
artifact: docs/reports/${DATA}_REPORT_MOTION_AUDIT.md
gate: file_exists('docs/reports/${DATA}_REPORT_MOTION_AUDIT.md')
suggested_model: sonnet
metadata:
  version: "1.0.0"
  tier: "ouro"
  category: "midia"
---

# 🧩 legoloop-motion-audit — Auditoria Profunda e Evolução (v1 → v2) da Biblioteca de Motion Graphics

## 1. Propósito & Protocolo (1 Peça por Vez)

Este Processo audita as Peças em `docs/motion-style/library/` **devagar, uma de cada vez**, aplicando 6 critérios objetivos de nota (`0–10`):

1. **Física e Coreografia:** staging, antecipação, `spring()` com massa/damping calibrados, stagger palavra por palavra e saída suave (sem linearidade seca).
2. **Hierarquia Visual e Tipografia:** masked reveal editorial (`overflow: hidden`), contraste, alinhamento e ritmo de leitura.
3. **Profundidade e Iluminação:** sombras dinâmicas, brilho reativo, parallax e textura sutil sem poluição.
4. **Micro-detalhes e Dinamicidade:** linhas desenhadas (`strokeDashoffset`), barras vivas e movimento contínuo no hold.
5. **Fidelidade `palco_marca` × `identidade_nativa`:** o `BrandTheme` controla apenas o palco (fundo, moldura, CTA, tipografia); logos de ferramentas citadas e telas reais de aplicações preservam 100% suas cores e ícones nativos.
6. **Compatibilidade Técnica:** 100% retrocompatível com as props públicas existentes e build limpo em Remotion (`exit 0`).

## 2. Etapas do Processo

1. `n01_inventariar_biblioteca` — lista as Peças alvo em `docs/motion-style/library/`.
2. `n02_diagnosticar_v1` — lê o código v1, captura stills de prova em `docs/motion-style/scratch/` e atribui a **nota Antes (`0–10`)**.
3. `n03_pesquisar_referencias_web` — varre Web e GitHub (`remocn`, `remotionui`, `remotion-templates`, Framer Motion, GSAP) em busca de padrões superiores para o arquétipo.
4. `n04_implementar_v2` — aplica a evolução v2 na Peça preservando o contrato de props.
5. `n05_avaliar_v2` — valida compilação Remotion, compara stills v1 vs v2 e atribui a **nota Depois (`0–10`)**.
6. `n06_relatorio_auditoria` — grava `docs/reports/${DATA}_REPORT_MOTION_AUDIT.md` com nome do alvo, nota Antes/Depois, diagnóstico do problema, referências usadas, mudanças implementadas e justificativa final.

## 3. Invariantes & Regras Negativas

1. **NUNCA** audite em lote superficial; trate uma Peça por vez com pesquisa real na Web.
2. **NUNCA** tinja logos de terceiros ou interfaces reais de aplicações com a cor do `BrandTheme`.
3. **NUNCA** quebre props obrigatórias existentes ao evoluir uma Peça para v2.
4. **NUNCA** grave stills ou vídeos de auditoria fora de `docs/motion-style/scratch/`.

## 4. Validação

```bash
legoloop validate processos/legoloop-motion-audit
```
