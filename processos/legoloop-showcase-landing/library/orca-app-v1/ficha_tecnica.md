# Ficha Técnica — Template `orca-app-v1` (Aplicações)

- **ID:** `orca-app-v1`
- **Tipo de Alvo:** Aplicação (`app`)
- **Referência Editorial:** `https://orca.dev/`
- **Âncora Visual:** `ancora_visual.png` (Desktop `1280px` e Mobile `390px`)
- **Protocolo Base:** `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`

## 1. Regras de Design System
1. **Prioridade Proprietária (`AC-SHOWCASE-DS-001`):** Se a aplicação alvo possuir `tokens/tokens.css`, `DESIGN.md`, `--kf-app-brand`, logo SVG e tipografia próprios, herdar 100% desses elementos.
2. **Fallback Oficial:** Se a aplicação não definir design system próprio, aplicar obrigatoriamente a Seção 7.2 da `spec_suite_studio_apps_v8.md`:
   - Tema claro padrão `:root` (`#F8F9FA` canvas, `#FFFFFF` cards, `#111827` texto, neutralidade 85/15) + suporte `[data-theme="dark"]` (`#09090b`).
   - Tokens `--kf-*`, zero emojis (apenas SVG inline `0.75px-1.6px`), cabeçalho `56px` sem badges/chips/pills (Lei 10), rodapé com licença à esquerda e desenvolvedor à direita (Lei 11) e scrollbar `<= 3px` com 70% de transparência no desktop / oculta no mobile (Lei 13).
   - Blocos de comando CLI usam `white-space: pre-wrap; word-break: break-word;` (zero barra de rolagem horizontal).

## 2. Estrutura Dinâmica de Dobras (`100dvh` por dobra)
1. **Header Enxuto (56px):** Logo na cor foco (`--kf-app-brand`), nome do App, âncoras de navegação (com link `Tutoriais` apontando para a rota dedicada `/tutoriais`) com feedback visual claro em `:hover` e `.is-active`, menu drawer responsivo em `<768px` e alternador de tema (zero badges e proibido exibir botão/link `Studio Admin`).
2. **Hero de Produto + Barra Universal:** Proposta de valor real do App, barra rápida obrigatória (**GitHub** e **Releases** do aplicativo validados sem 404 + **Download direto `.exe` / `.msi` / `.AppImage` / `.dmg` / `.zip`** embarcado quando aplicável + **Comando CLI copiável**) e palco com vídeo `.webm` real capturado via Playwright.
3. **Vitrine Multi-Dispositivo Real:** Mockups reais de **Desktop (`1280px`)**, **Tablet (`768px`)** e **Mobile (`390px`)** com screenshots reais da aplicação rodando localmente, provando operação agnóstica a SO.
4. **Dor vs Solução:** Comparativo objetivo do problema que a aplicação resolve.
5. **Arquitetura e Fluxo em Camadas:** Explicação visual dinâmica dos módulos reais extraídos do repositório (paginação máxima de **7 registros por página** quando em lista/tabela).
6. **Diferenciais Técnicos & Prova Multi-SO:** Capacidades reais, suporte Windows/Linux/macOS/PWA/Swarm e métricas verificadas.
7. **Rota Dedicada `/tutoriais` (`N00TutoriaisIR@1.0.0`):** Página própria no mesmo binário Go (fora das dobras da landing principal) com grade estilo streaming, player 16:9 fluido, legendas `.vtt`/`.srt` alternáveis (`CC` sem queimar no vídeo), velocidade `1x–2x`, capítulos clicáveis e gravações com highlight/zoom em `--kf-app-brand`.
8. **Distribuição & CLI:** Links diretos para releases no GitHub, instaladores por plataforma e comando CLI.
9. **FAQ Técnico + Rodapé (`AC-FOOTER-001`):** Perguntas reais do App e rodapé com licença do app à esquerda e créditos de quem desenvolveu à direita.

## 3. Posicionamento, Efeitos e Motion
- Layout **mobile-first** pensado para uso na palma da mão: alvos de toque `>= 44px`, tipografia fluida `clamp()`, menu drawer em `<768px`, grid fluido `minmax(0, 1fr)` sem overflow horizontal em `320px`, `360px`, `390px`, `768px` e `1280px`.
- Auditoria obrigatória via Playwright multi-viewport (`320/360/390/768/1280px`) e `studio-audit uiux`.
- `min-height` estável nas trocas de viewport dos mockups para zero layout shift.
- Revelação suave por `IntersectionObserver` com respeito total a `prefers-reduced-motion`.

## 4. Regras Negativas
- PROIBIDO usar funil fixo de PSD/combos ou modal obrigatório de WhatsApp (`AC-SHOWCASE-DYN-001`).
- PROIBIDO usar travessão (`—` / `–`); usar sempre `•` (`AC-SEP-001`).
- PROIBIDO usar prints fictícios ou placeholders quando a aplicação roda localmente.
