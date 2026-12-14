# Ficha Técnica — Template `addy-process-v1` (Processos Canonizados)

- **ID:** `addy-process-v1`
- **Tipo de Alvo:** Processo Canonizado (`processo`)
- **Referência Editorial:** `https://skills.addy.ie/`
- **Âncora Visual:** `ancora_visual.png` (Desktop `1280px` e Mobile `390px`)
- **Protocolo Base:** `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`

## 1. Regras de Design System
1. **Prioridade Proprietária (`AC-SHOWCASE-DS-001`):** Se o Processo definir identidade/paleta/logo próprios, aplicá-los integralmente.
2. **Fallback Oficial:** Na ausência de design system próprio, aplicar obrigatoriamente a Seção 7.2 da `spec_suite_studio_apps_v8.md`:
   - `:root` claro padrão (`#F8F9FA` canvas, `#FFFFFF` cards, `#111827` texto) + `[data-theme="dark"]` (`#09090b`).
   - Tokens `--kf-*`, etching vetorial `0.75px-1.6px` (zero emojis), cabeçalho `56px` sem badges (Lei 10), rodapé fixo com licença à esquerda e desenvolvedor à direita (Lei 11) e scrollbar `<= 3px` com 70% de transparência (Lei 13).
   - Blocos de comando CLI usam `white-space: pre-wrap; word-break: break-word;` (zero barra de rolagem horizontal/vertical).

## 2. Estrutura Dinâmica de Dobras (`100dvh` por dobra)
1. **Header Enxuto (56px):** Logo SVG, nome do Processo, âncoras de seção (com link `Tutoriais` apontando para `/tutoriais`) com feedback visual claro em `:hover` e `.is-active`, menu drawer responsivo em `<768px` e alternador de tema (zero badges e proibido exibir botão/link `Studio Admin`).
2. **Hero Orientada a Execução + Barra Universal:** Título claro do problema resolvido, comando CLI copiável sem barra de rolagem, painel de status/versão DAG e barra universal validada sem 404:
   - **Processo nativo LegoLoop:** GitHub e Releases apontam para `https://github.com/heverton-dev/LegoLoop`; exibir botão **Baixar Dossiê (PDF)** somente quando existir o PDF oficial em `docs/books/<slug>/` (proibido gerar PDF sintético).
   - **Skill/Processo independente:** GitHub e Releases apontam para o repositório próprio validado (ou pacote local embarcado para download se não publicado).
3. **Manifesto e Filosofia:** Por que o Processo existe, suas garantias determinísticas e neutralidade de harness.
4. **Catálogo / Explorador Interativo de Etapas & Skills:** Navegação dinâmica pelos nós reais do `pipeline.dag.json` com **paginação máxima de 7 registros por página** e **`min-height` fixa** (sem pular ao trocar para página menor).
5. **Contratos, Gates e Anticorpos:** Lista dinâmica dos anticorpos reais (`ANTICORPOS.md`) com **paginação máxima de 7 registros por página** e **`min-height` fixa**.
6. **Rota Dedicada `/tutoriais` (`N00TutoriaisIR@1.0.0`):** Página própria no mesmo binário Go com vídeo explicativo guiado (gerado por `legoloop-video-explicativo`), highlight/zoom em `--kf-app-brand`, legendas `.vtt`/`.srt` alternáveis (`CC`), velocidade `1x–2x` e capítulos clicáveis.
7. **Guia Rápido de Uso & FAQ:** Passo a passo CLI em ambiente real e respostas diretas.
8. **Rodapé (`AC-FOOTER-001`):** `Licença MIT` à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita, sem botões.

## 3. Posicionamento, Efeitos e Motion
- Layout **mobile-first** pensado para uso na palma da mão (`320px`, `360px`, `390px`, `768px`, `1280px`), alvos de toque `>= 44px`, menu drawer em `<768px`, auditoria Playwright + `studio-audit uiux`.
- Layout editorial compacto sem buracos vazios entre dobras (proibido forçar `min-height: 100dvh` em dobras curtas; garantir que nenhuma dobra ultrapasse `100dvh`).
- Filtro/seleção de etapas sem deslocamento vertical (`min-height` estável) e borda uniforme `1px`.
- Respeito a `prefers-reduced-motion` e zero overflow horizontal.

## 4. Regras Negativas
- PROIBIDO usar funil de vendas PSD/combos ou captação forçada de WhatsApp (`AC-SHOWCASE-DYN-001`).
- PROIBIDO inventar nós, comandos ou anticorpos ausentes no repositório do Processo.
- PROIBIDO usar travessão (`—` / `–`); usar sempre `•` (`AC-SEP-001`).
