---
id: INTERVIEW-STUDIO-DISCOVERY
status: COMPLETED
date: 2026-12-01
schema_version: 2
---

# Entrevista de Concepção — `legoloop-studio-discovery`

- **Data:** 2026-12-01
- **Processo alvo:** `legoloop-studio-discovery`
- **Documento de origem:** `C:\Users\trcnologia\Desktop\APPS\10 APPS Analistas\especifica_o_t_cnica_de_processo_pipeline_universal.md` (`PROC-STUDIO-DISCOVERY-TO-SPEC-V1`)
- **Confiança da Entrevista:** 96%

## Decisões Alinhadas com o Usuário
1. **Nome canônico:** `legoloop-studio-discovery` (subcomando CLI `legoloop studio-discovery`).
2. **Papel no Macro Processo `legoloop-studio-apps`:** primeira etapa produtiva (`legoloop-browser-automation` → `legoloop-studio-discovery` → `legoloop-studio-creator` → `legoloop-studio-deploy`), entregando `N` especificações individuais (`spec_01_...` até `spec_N_...`) + 1 bastão de handoff prontos para o `legoloop-studio-creator`.
3. **Sessão Chrome 9222 como padrão opcional:** reutiliza `legoloop-browser-automation` (`internal/browser`, porta 9222 e conta ativa) como modo padrão para pesquisa/geração web, mas permite modo local/offline (`--alvo local`) para validação, cálculo de ranking, geração de `wave_manifest.json` e auditoria determinística sem depender do navegador.
4. **Correção das 3 lacunas registradas no documento original:**
   - **Manifesto de onda (`wave_manifest.json`) + sub-lotes (`AC-BATCH-001`):** fecha metadados dos N apps antes de gerar Markdown e divide a síntese em sub-lotes de até 5 arquivos + handoff isolado.
   - **Motor determinístico em Go:** calcula pontuação ponderada `30/30/20/20` (`Score = 0.30*D + 0.30*P + 0.20*R + 0.20*V`), normaliza taxonomia (`AC-TAXONOMY-001`), valida contraste sRGB WCAG AAA (`>= 7:1` contra `#111827`, `#18181B`, `#FFFFFF` e `#F8F9FA`) sem colisão contra paleta global (`AC-PALETTE-LOCK-001`) e executa auditoria binária (`0`/`1`) dos `N+1` arquivos e das 12 chaves exatas de `AC-MANIFEST-001`.
   - **Canonização 5 de 5:** DAG, Triagem, Anticorpos, Memória, Skill, manual didático em linguagem simples e portões da Lei 8 verdes.
