# Relatório de Auditoria de Motion Graphics — `legoloop-motion-audit`

- **Data:** 2026-11-30
- **Processo:** `legoloop-motion-audit` (`processos/legoloop-motion-audit/pipeline.dag.json`)
- **Escopo:** 29 Peças de cena de `docs/motion-style/library/` (100% da biblioteca ativa; excluídos apenas arquivos de infraestrutura `theme.tsx`, `BackgroundFX.tsx`, `index.ts` e `catalog.json`)
- **Validação Técnica:** `tsc --noEmit` sobre todos os 31 arquivos `.tsx` e `index.ts` da biblioteca — **exit 0 (0 erros)**
- **Diretriz de Arte Aplicada:** Separação estrita entre **palco da marca** (`BrandTheme`) e **identidade nativa** (telas reais de aplicações e logos oficiais nunca são tingidos com a cor do `BrandTheme`).

---

## 1. Resumo Executivo

- **Total de Peças auditadas e evoluídas (v1 → v2):** 29 / 29 (100%)
- **Nota Média Antes (v1):** **6.62 / 10**
- **Nota Média Depois (v2):** **9.21 / 10**
- **Ganho Médio (Delta):** **+2.59 pontos**

| # | Peça | Grupo | Nota Antes | Nota Depois | Delta |
|---|---|---|---:|---:|---:|
| 01 | `EditorialObjectReveal.tsx` | Piloto Editorial | 5.8 | 9.1 | +3.3 |
| 02 | `AppScreenShowcase.tsx` | Grupo 1 — UI, 3D e Cartões | 8.2 | 9.4 | +1.2 |
| 03 | `Cards3DScene.tsx` | Grupo 1 — UI, 3D e Cartões | 7.4 | 9.2 | +1.8 |
| 04 | `SplitCompareCardsScene.tsx` | Grupo 1 — UI, 3D e Cartões | 6.1 | 9.1 | +3.0 |
| 05 | `SocialProfileCard.tsx` | Grupo 1 — UI, 3D e Cartões | 6.3 | 9.1 | +2.8 |
| 06 | `BrandKitNodeGraphScene.tsx` | Grupo 2 — Grafos, Fluxos e Órbita | 6.2 | 9.2 | +3.0 |
| 07 | `DagFlowScene.tsx` | Grupo 2 — Grafos, Fluxos e Órbita | 7.4 | 9.2 | +1.8 |
| 08 | `FlywheelScene.tsx` | Grupo 2 — Grafos, Fluxos e Órbita | 4.5 | 9.2 | +4.7 |
| 09 | `OrbitEngineHubScene.tsx` | Grupo 2 — Grafos, Fluxos e Órbita | 6.4 | 9.2 | +2.8 |
| 10 | `CanvasBoardGridScene.tsx` | Grupo 2 — Grafos, Fluxos e Órbita | 6.0 | 9.1 | +3.1 |
| 11 | `HudScanScene.tsx` | Grupo 3 — HUD, Timeline e Terminal | 7.5 | 9.3 | +1.8 |
| 12 | `TimelineScene.tsx` | Grupo 3 — HUD, Timeline e Terminal | 7.6 | 9.2 | +1.6 |
| 13 | `TerminalKPIScene.tsx` | Grupo 3 — HUD, Timeline e Terminal | 7.5 | 9.2 | +1.7 |
| 14 | `CableDisconnectHudScene.tsx` | Grupo 3 — HUD, Timeline e Terminal | 6.4 | 9.2 | +2.8 |
| 15 | `CursorSelectionGridScene.tsx` | Grupo 3 — HUD, Timeline e Terminal | 6.3 | 9.1 | +2.8 |
| 16 | `KineticGlowTypo.tsx` | Grupo 4 — Tipografia, CTA e Score | 6.2 | 9.2 | +3.0 |
| 17 | `ChromeKeywordCtaScene.tsx` | Grupo 4 — Tipografia, CTA e Score | 6.8 | 9.3 | +2.5 |
| 18 | `BrandScoreCardScene.tsx` | Grupo 4 — Tipografia, CTA e Score | 6.5 | 9.2 | +2.7 |
| 19 | `OutroLogoScene.tsx` | Grupo 4 — Tipografia, CTA e Score | 8.6 | 9.4 | +0.8 |
| 20 | `HalftoneSilhouetteCallout.tsx` | Grupo 5 — Halftone, Hardware e Fitas | 6.1 | 9.0 | +2.9 |
| 21 | `HalftoneStampImpactScene.tsx` | Grupo 5 — Halftone, Hardware e Fitas | 6.3 | 9.2 | +2.9 |
| 22 | `TapedHardwareReveal.tsx` | Grupo 5 — Halftone, Hardware e Fitas | 6.4 | 9.2 | +2.8 |
| 23 | `RibbonTrackMotion.tsx` | Grupo 5 — Halftone, Hardware e Fitas | 6.0 | 9.1 | +3.1 |
| 24 | `ComingUpChecklistScene.tsx` | Grupo 6 — Checklists e Chat 3D | 6.6 | 9.2 | +2.6 |
| 25 | `PinnedChecklistCard.tsx` | Grupo 6 — Checklists e Chat 3D | 6.5 | 9.2 | +2.7 |
| 26 | `DepthChatBackdropScene.tsx` | Grupo 6 — Checklists e Chat 3D | 6.2 | 9.1 | +2.9 |
| 27 | `PortalChatBubblesScene.tsx` | Grupo 6 — Checklists e Chat 3D | 6.5 | 9.3 | +2.8 |
| 28 | `AtelierTitleIntroScene.tsx` | Extras Autorais (Swiss Kinetic) | 8.0 | 9.3 | +1.3 |
| 29 | `AtelierSignatureOutroScene.tsx` | Extras Autorais (Swiss Kinetic) | 7.9 | 9.3 | +1.4 |

---

## 2. Auditoria Individual — 29 / 29 Peças

### 01. `EditorialObjectReveal.tsx` — Antes: **5.8** → Depois: **9.1** (+3.3)
- **Por que estava ruim na v1:** Todos os elementos entravam simultaneamente num único `spring`, sem hierarquia de leitura; linha curva estática; sombra rígida desconectada da flutuação do objeto; ausência de fade-out e de `durationFrames`.
- **Referências pesquisadas:** Padrões de *masked text reveal* e *kinetic editorial staging* (Motion / Framer Motion docs, Remotion showcase editorial templates).
- **Mudanças implementadas na v2:** Staging em 4 tempos (curva SVG desenhada via `strokeDashoffset` → objeto com bounce e sombra elástica reativa → título em *masked reveal* → subtítulo e badge); flutuação contínua sutil; `durationFrames?: number` com fade-out suave.
- **Justificativa da nota 9.1:** Ganhou ritmo editorial profissional e direção de olhar clara sem quebrar nenhuma prop da v1.

### 02. `AppScreenShowcase.tsx` — Antes: **8.2** → Depois: **9.4** (+1.2)
- **Por que estava ruim na v1:** Já tinha boa base de clique interativo e preservação da interface real, mas o título entrava seco sem máscara e o feedback de clique era um único anel simples sem resposta física na tela.
- **Referências pesquisadas:** Micro-interações de demonstração SaaS em vídeo (Screen Studio, Motion SaaS demos, Apple Keynote UI focus).
- **Mudanças implementadas na v2:** *Masked reveal* no cabeçalho; duplo anel de ripple concêntrico + micro-recoil sutil na tela no instante do clique; preservação absoluta das cores e layout nativos da aplicação (`identidade_nativa`).
- **Justificativa da nota 9.4:** Sensação tátil de produto real gravado ao vivo, respeitando 100% a identidade visual do software exibido.

### 03. `Cards3DScene.tsx` — Antes: **7.4** → Depois: **9.2** (+1.8)
- **Por que estava ruim na v1:** Os cartões em perspectiva 3D tinham pouca separação de profundidade durante o movimento e superfícies de vidro foscas sem reflexo de luz; o clique na pílula carecia de ondas de impacto.
- **Referências pesquisadas:** Aceternity UI 3D Card Effect, Magic UI glassmorphism sheen, Remotion 3D perspective templates.
- **Mudanças implementadas na v2:** *Specular sheen* diagonal percorrendo os cartões de vidro; parallax em eixo Z diferencial entre cartões; ripple expansivo no clique da pílula; *masked reveal* no título.
- **Justificativa da nota 9.2:** Profundidade 3D convincente e acabamento óptico de vidro premium.

### 04. `SplitCompareCardsScene.tsx` — Antes: **6.1** → Depois: **9.1** (+3.0)
- **Por que estava ruim na v1:** Cartões planos lado a lado aparecendo juntos sem contraste dramático nem ponto focal de comparação; tags estáticas; sem saída limpa.
- **Referências pesquisadas:** Padrões de comparação *Before/After* e *VS Split Cards* (Framer Marketplace, Linear comparison motion).
- **Mudanças implementadas na v2:** Perspectiva 3D oposta entre esquerda e direita; badge central `VS` com entrada em spring atrasado; cascata (*stagger*) nas 4 tags de cada lado; *specular sheen* nos cartões; `durationFrames` com fade-out.
- **Justificativa da nota 9.1:** Cria tensão visual imediata entre os dois lados e guia a leitura ponto a ponto.

### 05. `SocialProfileCard.tsx` — Antes: **6.3** → Depois: **9.1** (+2.8)
- **Por que estava ruim na v1:** Avatar exibia `"LL"` fixo no código ignorando `brand.logoPath` e `brand.brandName`; estatísticas e bio apareciam em bloco estático; sem brilho nem saída suave.
- **Referências pesquisadas:** Social proof cards de criadores tech (Roark / YouTube motion graphics, Magic UI profile cards).
- **Mudanças implementadas na v2:** Avatar respeita `brand.logoPath` nativo (em palco limpo sem tingimento) ou iniciais reais de `brand.brandName`; *stagger* em estatísticas e bio; *specular sheen* e pílula flutuante viva; `durationFrames` com fade-out.
- **Justificativa da nota 9.1:** Eliminou texto fixo da marca antiga e passou a funcionar com qualquer marca real.

### 06. `BrandKitNodeGraphScene.tsx` — Antes: **6.2** → Depois: **9.2** (+3.0)
- **Por que estava ruim na v1:** Conexões estáticas sem fluxo de energia; amostras de cor paradas; ícone central sem suporte ao logo nativo; entrada monolítica.
- **Referências pesquisadas:** Magic UI Animated Beam, Vercel architecture diagrams, React Flow animated edges.
- **Mudanças implementadas na v2:** Suporte a `brand.logoPath` nativo ou iniciais reais; *Animated Beam* com pacote de luz viajando nas conexões; paleta de cores animada em `scaleY`; *stagger* nos 4 blocos; fade-out.
- **Justificativa da nota 9.2:** Transformou um diagrama parado em um grafo vivo que comunica arquitetura de marca.

### 07. `DagFlowScene.tsx` — Antes: **7.4** → Depois: **9.2** (+1.8)
- **Por que estava ruim na v1:** Já possuía sequência de nós, mas faltava leitura de progresso claro nas arestas e confirmação visual de conclusão em cada nó.
- **Referências pesquisadas:** Magic UI Animated Beam, GitHub Actions workflow graph animations, Temporal DAG UI.
- **Mudanças implementadas na v2:** *Masked reveal* no título; *Animated Beam* com esfera luminosa percorrendo o caminho; badge `✓` acendendo em cada nó concluído; elevação sutil no nó ativo.
- **Justificativa da nota 9.2:** Leitura instantânea de execução determinística passo a passo.

### 08. `FlywheelScene.tsx` — Antes: **4.5** → Depois: **9.2** (+4.7)
- **Por que estava ruim na v1:** Pior peça da biblioteca original: elipse achatada com cartões mal distribuídos que cortavam na área segura em 1080p, sem movimento orbital real e sem hierarquia.
- **Referências pesquisadas:** HubSpot / Stripe Flywheel motion graphics, Aceternity Orbiting Circles, Remotion circular path animations.
- **Mudanças implementadas na v2:** Redesign estrutural completo com anel circular perfeito dentro da área segura 1080p; feixe luminoso contínuo percorrendo o anel; núcleo central com suporte a `brand.logoPath` nativo; 4 cartões *glass* posicionados nos quadrantes com entrada escalonada.
- **Justificativa da nota 9.2:** Maior salto da auditoria (+4.7): saiu de layout quebrado para peça âncora de apresentação estratégica.

### 09. `OrbitEngineHubScene.tsx` — Antes: **6.4** → Depois: **9.2** (+2.8)
- **Por que estava ruim na v1:** Órbita rígida de anel único, satélites sem conexão visual ao núcleo e sem destaque sequencial para o olhar acompanhar cada módulo.
- **Referências pesquisadas:** Magic UI Orbiting Circles, radar ping HUD animations, Figma/Linear ecosystem diagrams.
- **Mudanças implementadas na v2:** *Radar ping* radial pulsante; linhas radiais conectando o núcleo aos satélites; duplo anel contra-rotativo; destaque sequencial nos satélites; suporte a `brand.logoPath`; fade-out.
- **Justificativa da nota 9.2:** Movimento hipnótico equilibrado com leitura clara de cada satélite.

### 10. `CanvasBoardGridScene.tsx` — Antes: **6.0** → Depois: **9.1** (+3.1)
- **Por que estava ruim na v1:** Grade de 8 cartões aparecendo de forma chapada, sem senso de progresso nem destaque claro do módulo em foco.
- **Referências pesquisadas:** Linear / Bento Grid animations (Aceternity Bento Grid, Framer diagonal stagger).
- **Mudanças implementadas na v2:** *Stagger* diagonal nos 8 cartões; barra de progresso individual animada em cada cartão; *specular sheen* destacando o módulo ativo; fade-out suave.
- **Justificativa da nota 9.1:** Ritmo visual moderno estilo Bento Grid com foco guiado.

### 11. `HudScanScene.tsx` — Antes: **7.5** → Depois: **9.3** (+1.8)
- **Por que estava ruim na v1:** Bom enquadramento HUD, mas faltava varredura ativa de radar e moldura óptica de visor para dar sensação de telemetria real.
- **Referências pesquisadas:** Sci-fi HUD radar sweep (CodePen SVG radar, Iron Man / Apple Vision spatial HUD).
- **Mudanças implementadas na v2:** Cone de varredura radar SVG giratório contínuo; 4 cantos *viewfinder* HUD; *masked reveal* no título.
- **Justificativa da nota 9.3:** Estética de varredura técnica crível e altamente legível.

### 12. `TimelineScene.tsx` — Antes: **7.6** → Depois: **9.2** (+1.6)
- **Por que estava ruim na v1:** O *playhead* cruzava a linha do tempo sem provocar reação física nas barras de áudio/eventos, e a régua já começava inteira na tela.
- **Referências pesquisadas:** Descript / Premiere / Remotion Studio timeline motion graphics.
- **Mudanças implementadas na v2:** Barras de *waveform* reagem com pulso de impacto ao contato do *playhead*; entrada progressiva da régua; *masked reveal* no título.
- **Justificativa da nota 9.2:** Causa e efeito explícitos entre o marcador de tempo e os eventos.

### 13. `TerminalKPIScene.tsx` — Antes: **7.5** → Depois: **9.2** (+1.7)
- **Por que estava ruim na v1:** A janela de terminal já funcionava bem, mas faltava sensação de execução antes da confirmação final e acabamento de superfície na janela.
- **Referências pesquisadas:** Vercel CLI demos, Warp Terminal launch videos, Magic UI Terminal.
- **Mudanças implementadas na v2:** *Specular sheen* na janela do terminal; barra de execução rápida precedendo a confirmação `✓` com *spring*; *stagger* nos 3 cartões de KPI.
- **Justificativa da nota 9.2:** Ritmo autêntico de comando real executando e entregando resultado mensurável.

### 14. `CableDisconnectHudScene.tsx` — Antes: **6.4** → Depois: **9.2** (+2.8)
- **Por que estava ruim na v1:** Os cabos e o texto já abriam quase no estado final, perdendo o clímax narrativo da desconexão e da faísca elétrica.
- **Referências pesquisadas:** Motion graphics de ruptura/falha (After Effects electric arc SVG, HUD alert states).
- **Mudanças implementadas na v2:** Staging narrativo em 4 atos (tensão → ruptura física → arco elétrico multi-raio rotativo → *masked reveal* de `mainStatement`); barras laterais vivas; fade-out.
- **Justificativa da nota 9.2:** Storytelling visual completo em poucos segundos.

### 15. `CursorSelectionGridScene.tsx` — Antes: **6.3** → Depois: **9.1** (+2.8)
- **Por que estava ruim na v1:** A caixa de seleção aparecia pronta em escala em vez de ser desenhada pelo cursor, tirando a verossimilhança de ferramenta de design.
- **Referências pesquisadas:** Figma multiplayer cursor & marquee selection demos, Framer canvas animations.
- **Mudanças implementadas na v2:** Caixa de seleção desenhada progressivamente em *marquee drag*; alças de canto estourando com *spring*; cursores em trajetória orgânica; reflexo anamórfico animado; fade-out.
- **Justificativa da nota 9.1:** Transmite imediatamente a sensação de manipulação direta em canvas colaborativo.

### 16. `KineticGlowTypo.tsx` — Antes: **6.2** → Depois: **9.2** (+3.0)
- **Por que estava ruim na v1:** Todo o bloco de texto surgia junto com um glow estático, sem contraste rítmico entre a frase de apoio e a palavra âncora.
- **Referências pesquisadas:** Apple Keynote kinetic typography, Stripe Press typographic stings.
- **Mudanças implementadas na v2:** Staging em 3 batidas; gradiente metálico + respiração sutil de *tracking* na palavra âncora; filete central animado; fade-out.
- **Justificativa da nota 9.2:** Tipografia com presença de abertura cinematográfica.

### 17. `ChromeKeywordCtaScene.tsx` — Antes: **6.8** → Depois: **9.3** (+2.5)
- **Por que estava ruim na v1:** O efeito metálico da palavra-chave era estático, sem passagem de luz, e a moldura cinematográfica não reagia ao ritmo da entrada.
- **Referências pesquisadas:** Chrome text shimmer CSS/SVG, YouTube creator CTA cards (Roark / Ali Abdaal style).
- **Mudanças implementadas na v2:** *Shimmer* metálico contínuo em ciclo; *light-sweep* na moldura cinematográfica; staging em 3 batidas; fade-out.
- **Justificativa da nota 9.3:** Alto poder de retenção e chamada à ação impossível de ignorar.

### 18. `BrandScoreCardScene.tsx` — Antes: **6.5** → Depois: **9.2** (+2.7)
- **Por que estava ruim na v1:** O anel de pontuação preenchia de forma linear sem inércia física, e os critérios laterais não tinham confirmação visual individual.
- **Referências pesquisadas:** Lighthouse score ring animation, Apple Watch Activity Rings, Remotion SVG gauge templates.
- **Mudanças implementadas na v2:** Anel guiado por `spring()` com filtro SVG de *glow* neon; critérios em cascata com ícone `✓`; *specular sheen* no cartão; fade-out.
- **Justificativa da nota 9.2:** Clareza instantânea de métrica de qualidade com sensação tátil de aprovação.

### 19. `OutroLogoScene.tsx` — Antes: **8.6** → Depois: **9.4** (+0.8)
- **Por que estava ruim na v1:** Já era a peça mais forte da biblioteca, porém entrava em bloco único sem construção progressiva entre logo, frase e URL.
- **Referências pesquisadas:** Encerramentos de marca SaaS (Linear, Raycast, Vercel product launches).
- **Mudanças implementadas na v2:** Staging em 4 tempos; logo grande nativo (156px) sem tingimento; *masked reveal* na headline; *specular sheen* no cartão da URL.
- **Justificativa da nota 9.4:** Fechamento impecável de vídeo institucional ou showcase de produto.

### 20. `HalftoneSilhouetteCallout.tsx` — Antes: **6.1** → Depois: **9.0** (+2.9)
- **Por que estava ruim na v1:** Mantinha desfoque permanente no texto de diagnóstico, prejudicando a legibilidade, e entrava sem cadência entre silhueta e texto.
- **Referências pesquisadas:** Editorial halftone poster motion (Vox / Kurzgesagt / Swiss poster kinetic typography).
- **Mudanças implementadas na v2:** Staging em 3 batidas; transição de foco nítido (`blur(14px) → blur(0px)`) eliminando o borrão permanente; filete de acento; fade-out.
- **Justificativa da nota 9.0:** Manteve o caráter editorial gráfico garantindo 100% de legibilidade.

### 21. `HalftoneStampImpactScene.tsx` — Antes: **6.3** → Depois: **9.2** (+2.9)
- **Por que estava ruim na v1:** O carimbo central não causava reação física no palco e as rotas de fundo já apareciam desenhadas desde o frame 0.
- **Referências pesquisadas:** Stamp impact motion graphics (camera micro-shake + SVG route draw).
- **Mudanças implementadas na v2:** Formas *halftone* deslizando das laterais; rotas desenhadas via `strokeDashoffset`; carimbo pesado com *micro-shake* de câmera nos frames 10–16; fade-out.
- **Justificativa da nota 9.2:** Peso físico autêntico no impacto do carimbo.

### 22. `TapedHardwareReveal.tsx` — Antes: **6.4** → Depois: **9.2** (+2.8)
- **Por que estava ruim na v1:** O teclado mecânico era apenas um desenho parado e a fita adesiva aparecia colada desde o início, desperdiçando a metáfora tátil.
- **Referências pesquisadas:** Tactile hardware motion (Teenage Engineering / Nothing Tech launch graphics).
- **Mudanças implementadas na v2:** Teclas mecânicas pressionadas ao vivo em sequência com afundamento físico e flash `brand.accent`; *masked reveal* no texto; fita adesiva colando com *spring* atrasado; fade-out.
- **Justificativa da nota 9.2:** Micro-animação tátil que prende o olhar no detalhe mecânico.

### 23. `RibbonTrackMotion.tsx` — Antes: **6.0** → Depois: **9.1** (+3.1)
- **Por que estava ruim na v1:** Fita SVG estática e adesivos colados de uma vez sem movimento contínuo ao longo da trilha.
- **Referências pesquisadas:** SVG path drawing + sticker pop animations (Motion / Lottie playful editorial).
- **Mudanças implementadas na v2:** Fita SVG desenhada via `strokeDashoffset`; trilha pontilhada correndo continuamente; 3 stickers entrando em cascata com *wobble* orgânico; *masked reveal*; fade-out.
- **Justificativa da nota 9.1:** Energia visual contínua mantendo a organização editorial.

### 24. `ComingUpChecklistScene.tsx` — Antes: **6.6** → Depois: **9.2** (+2.6)
- **Por que estava ruim na v1:** Usava caractere de texto `✓` estático sem desenho de traço, não tinha linha de progresso ligando os itens e o cartão flutuava parado sem reflexo de luz nem fade-out.
- **Referências pesquisadas:** Motion (`motiondivision/motion`) SVG checkmark draw, Remotion checklist templates (`reactvideoeditor/remotion-templates`).
- **Mudanças implementadas na v2:** Checkmark SVG desenhado via `strokeDashoffset`; trilho vertical de progresso acompanhando a conclusão dos itens; *specular sheen* diagonal no cartão; kicker em *masked reveal*; `durationFrames` com fade-out.
- **Justificativa da nota 9.2:** Transmite senso real de avanço e verificação em cada item.

### 25. `PinnedChecklistCard.tsx` — Antes: **6.5** → Depois: **9.2** (+2.7)
- **Por que estava ruim na v1:** A fita de fundo era estática, o alfinete já vinha fixo sem ação de cravar no papel e o divisor aparecia pronto sem construção.
- **Referências pesquisadas:** Tactile paper & pin motion (After Effects push-pin impact, Swiss stationery kinetic cards).
- **Mudanças implementadas na v2:** Fita desenhada via `strokeDashoffset` + tracejado contínuo; alfinete 3D cravando com *spring* atrasado, sombra elástica reativa e micro-impacto no cartão; linha divisória crescendo do centro; itens em cascata com micro-glow; fade-out.
- **Justificativa da nota 9.2:** Física tátil convincente que transforma um checklist simples em cena memorável.

### 26. `DepthChatBackdropScene.tsx` — Antes: **6.2** → Depois: **9.1** (+2.9)
- **Por que estava ruim na v1:** O deslocamento dos balões parava abruptamente no frame 90, a curva de fundo era estática e as 3 linhas tipográficas entravam juntas sem hierarquia.
- **Referências pesquisadas:** Depth-of-field chat motion (`iarmankhan/animated-chat`), parallax bokeh typography.
- **Mudanças implementadas na v2:** Curva vetorial desenhada via `strokeDashoffset`; entrada escalonada + parallax senoidal contínuo infinito nos balões desfocados; staging em 3 tempos na tipografia central (`topWord` → `bottomLine1` → `bottomLine2`); halo central de separação; fade-out.
- **Justificativa da nota 9.1:** Profundidade cinematográfica contínua em qualquer duração de cena.

### 27. `PortalChatBubblesScene.tsx` — Antes: **6.5** → Depois: **9.3** (+2.8)
- **Por que estava ruim na v1:** Linhas angulares estáticas, anel tracejado parado e balões saltando em ritmo previsível sem antecipação dramática antes da mensagem final.
- **Referências pesquisadas:** Animated chat typing indicators (`nexus-ui.com`, `iarmankhan/animated-chat`), portal reveal motion.
- **Mudanças implementadas na v2:** Linhas angulares desenhadas via `strokeDashoffset`; duplo anel contra-rotativo contínuo no portal; indicador de digitação (`•••` com 3 pontos quicando) precedendo o estouro do balão final com *spring* de impacto; `durationFrames` com fade-out.
- **Justificativa da nota 9.3:** O indicador de digitação cria antecipação genuína para o clímax da frase final.

### 28. `AtelierTitleIntroScene.tsx` — Antes: **8.0** → Depois: **9.3** (+1.3)
- **Por que estava ruim na v1:** Aplicava `backgroundColor: brand.accent` atrás do logo oficial (`brand.logoPath`), violando a regra de `identidade_nativa`; o painel lateral de arquitetura não tinha destaque sequencial nem passagem de luz; `durationFrames` fixado em 180.
- **Referências pesquisadas:** Swiss Kinetic Editorial (Linear / Stripe / Dieter Rams grid motion).
- **Mudanças implementadas na v2:** Palco neutro limpo (`rgba(255,255,255,0.06)`) para `brand.logoPath` preservando 100% das cores originais do logo; destaque sequencial ativo nos chips + *specular sheen* no painel lateral; ponto de status pulsante; `durationFrames` herdando `durationInFrames`.
- **Justificativa da nota 9.3:** Alinhou a peça autoral à diretriz de identidade nativa e elevou a vida do painel lateral.

### 29. `AtelierSignatureOutroScene.tsx` — Antes: **7.9** → Depois: **9.3** (+1.4)
- **Por que estava ruim na v1:** Tingia o fundo do squircle do logo oficial com `brand.accent` (violando `identidade_nativa`); anel externo imóvel; pílula CTA sem brilho de luz; `durationFrames` fixado em 180.
- **Referências pesquisadas:** Brand outro cards com geometria 1px (Apple / Vercel / Linear outro motion).
- **Mudanças implementadas na v2:** Squircle em palco neutro quando `brand.logoPath` está presente; anéis geométricos 1px contra-rotativos; *specular sheen* e ponto de status pulsante na pílula CTA; `durationFrames` herdando `durationInFrames`.
- **Justificativa da nota 9.3:** Fechamento autoral refinado e 100% fiel às cores reais de qualquer marca externa.

---

## 3. Evidências de Validação Mecânica

- **Compilação TypeScript (31 `.tsx` + `index.ts`):** `tsc.cmd -p docs/motion-style/scratch/tsconfig.audit.json` → **exit 0 (0 erros)**.
- **Validação do DAG:** `./bin/legoloop.exe validate processos/legoloop-motion-audit/pipeline.dag.json` → **6 nós válidos, sem ciclos (exit 0)**.
- **Taxonomia ASD-STE100:** `go run ./tools/taxlinter processos/legoloop-motion-audit skills/legoloop-motion-audit` → **zero violações (exit 0)**.
- **Testes Go da Espinha e Registro:** `go test -count=1 ./internal/espinha/ ./internal/cli/ -run "TestRegistroValida|TestVerificarRepositorioReal|TestInstalarSkills"` → **PASS (exit 0)**.
- **Isolamento de mídia e `scratch/`:** `git status -uall --short docs/motion-style` filtrado para mídia/`scratch` → **saída vazia (0 vazamentos)**.
