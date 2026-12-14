---
schema: anticorpos.v1
processo: legoloop-showcase-landing
total_anticorpos: 11
globais: 0
dominio: 11
regras_inviolaveis:
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-DS-001: Herdar design system proprietario do alvo quando existir; na ausencia, aplicar fallback obrigatorio spec_suite_studio_apps_v8.md Secao 7.2 (tema claro 85/15 #F8F9FA, --kf-*, etching vetorial, header 56px sem badge nem link Studio Admin e com feedback hover/ativo nos links, rodape licenca esquerda / desenvolvedor direita, scrollbar <= 3px 70% transparencia, zero emojis, zero travessao em textos ou abas <title> usando sempre •)"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-DYN-001: Proibido reutilizar molde de PSD/combos/WhatsApp de legoloop-layers-to-landing; consultar library/ e gerar dobras dinamicas orientadas aos diferenciais do App (orca-app-v1) ou Processo (addy-process-v1)"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-MEDIA-001: Em alvos App, capturar prints reais via Playwright em 1280px, 768px e 390px e video .webm em execucao real para provar operacao agnostica a SO"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-DIST-001: Processos nativos LegoLoop apontam GitHub/Releases para heverton-dev/LegoLoop e servem Dossie PDF oficial somente se existir em docs/books/<slug>/ (proibido PDF sintetico); apps/skills independentes usam URLs reais sem 404; comando CLI usa pre-wrap sem scrollbar"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-100DVH-001: Cada dobra cabe em 100dvh sem espacos vazios artificiais entre secoes; exploradores paginados (max 7 registros) mantem min-height fixa para nao pular na ultima pagina"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-GATE-001: Executar auditoria visual Playwright (0 console errors, 0 imagens quebradas, 0 overflow, 0 links 404, 0 scrollbar horizontal em CLI) e stop-gate de preview local aprovado antes de GitHub Publisher e Studio Deploy"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-FAVICON-001: Harmonizar o simbolo e a cor foco do favicon.svg com o logotipo .brand-squircle exibido no cabecalho da landing page"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-DUAL-001: Todo showcase nasce em duas variantes obrigatorias em projetos/showcases/<slug>/tecnica e projetos/showcases/<slug>/comercial; a variante comercial usa copy de valor, ROI, casos de uso e CTA sem jargao de codigo na dobra principal"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-TUTORIAL-001: Consumir N00TutoriaisIR@1.0.0 e servir a aba Tutoriais em rota dedicada /tutoriais do proprio binario Go (sem dobra na landing nem vitrine externa), com player 16:9, legendas .vtt/.srt alternaveis via CC (sem queimar no video), controle de velocidade e capitulos clicaveis"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-HIGHLIGHT-001: Tutoriais gravados em Playwright injetam cursor vetorial, spotlight e ripple na cor --kf-app-brand do alvo com zoom suave focado no boundingBox do elemento interagido e retorno a tela cheia"
  - pacote: "processos/legoloop-showcase-landing"
    antidoto: "AC-SHOWCASE-MOBILE-001: Construir layout mobile-first para uso na palma da mao (menu drawer <768px, alvos >=44px, player 16:9 fluido, zero overflow) e auditar 320px, 360px, 390px, 768px e 1280px via Playwright + studio-audit uiux"
---

# Banco de Anticorpos — legoloop-showcase-landing

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (11)

### `AC-SHOWCASE-DS-001` — Prioridade de Design System e Fallback V8
- **Antídoto:** Herdar design system proprietário do alvo (`tokens/tokens.css`, `DESIGN.md`, `--kf-app-brand`, logo, tipografia); se não existir, aplicar `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md` Seção 7.2 (`#F8F9FA`, `--kf-*`, cabeçalho `56px` sem badges, rodapé licença esquerda / desenvolvedor direita, scrollbar `<= 3px` com 70% transparência, zero emojis).
- **Erro Evitado:** Geração arbitrária de tema escuro, scrollbar grossa ou cópia de paleta fixa sem vínculo com a Spec V8.

### `AC-SHOWCASE-DYN-001` — Estrutura Dinâmica via Library (Zero Molde PSD)
- **Antídoto:** Consultar `library/catalogo.json` (`orca-app-v1`, `addy-process-v1` ou modelagem guiada com `ficha_tecnica.md` + `ancora_visual.png`) e proibir seções fixas de combos PSD ou funil obrigatório de WhatsApp.
- **Erro Evitado:** Landing page de App ou Processo engessada no template de vendas de PSD.

### `AC-SHOWCASE-MEDIA-001` — Mídia Real Multi-SO via Playwright
- **Antídoto:** Subir a aplicação localmente e capturar screenshots reais em `1280px`, `768px` e `390px` além de vídeo `.webm` do fluxo em ação.
- **Erro Evitado:** Mockups vazios ou imagens ilustrativas sem prova real multi-dispositivo.

### `AC-SHOWCASE-DIST-001` — Barra Universal, Dossiê Oficial e Links Reais
- **Antídoto:** Processos nativos LegoLoop apontam GitHub/Releases para `https://github.com/heverton-dev/LegoLoop` e servem o PDF oficial apenas quando existir em `docs/books/<slug>/` (proibido fabricar PDF sintético); apps/skills independentes usam URLs validadas sem 404; comando CLI usa `pre-wrap` sem barra horizontal.
- **Erro Evitado:** Links 404 no GitHub, dossiê PDF não oficial ou scrollbar horizontal no bloco CLI.

### `AC-SHOWCASE-100DVH-001` — Enquadramento `100dvh`, Zero Buracos e Altura Fixa Paginada
- **Antídoto:** Manter cada dobra dentro de `100dvh` sem esticar seções curtas (zero espaços vazios entre dobras) e fixar `min-height` nos containers paginados (máx. 7 registros por página) para não pular na última página.
- **Erro Evitado:** Buracos brancos entre dobras ou deslocamento vertical do paginador quando a última página tem menos itens.

### `AC-SHOWCASE-GATE-001` — Gate Playwright & Preview Local Obrigatório
- **Antídoto:** Validar `1280px` e `390px` via Playwright (zero overflow, zero console errors, zero links 404, zero scrollbar em CLI) e exigir aprovação humana no preview local antes de acionar `legoloop-github-publisher` e `legoloop-studio-deploy`.
- **Erro Evitado:** Publicação no GitHub ou VPS com defeito de layout, link quebrado ou desvio de design system.

### `AC-SHOWCASE-FAVICON-001` — Harmonização entre Favicon e Logotipo do Cabeçalho
- **Antídoto:** O arquivo `web/favicon.svg` deve reproduzir exatamente o mesmo símbolo vetorial e a mesma cor foco do logotipo `.brand-squircle` exibido no cabeçalho da landing page.
- **Erro Evitado:** Aba do navegador exibindo ícone divergente da identidade visual da página.

### `AC-SHOWCASE-DUAL-001` — Arquitetura Unificada Multi-Rota (`/`, `/tutoriais`, `/implantacao`)
- **Antídoto:** Entregar sempre binário único Go em `projetos/showcases/<slug>/` servindo 3 rotas canônicas: `/` (comercial pura com botões do Hero em linha única, 3 dobras após Hero e vídeos em loop nos mockups), `/tutoriais` (layout estilo plataforma de cursos com sidebar esquerda + player Full HD 1080p + botões SVG `CC`, `1x–2x`, `Normal`, `Esticado`, `PiP`, `Tela Cheia`) e `/implantacao` (rota técnica completa com arquitetura, snippets reais de código, CLI e FAQ).
- **Erro Evitado:** Duplicação de binários separados (`tecnica/` e `comercial/`) ou mistura de jargão técnico na dobra comercial.

### `AC-SHOWCASE-TUTORIAL-001` — Rota `/tutoriais` Estilo Curso, Vídeo 1080p e Controles SVG
- **Antídoto:** Consumir `N00TutoriaisIR@1.0.0` (`tutorials.json`) na rota `/tutoriais` com menu lateral esquerdo de aulas/capítulos (cards com altura fixa uniforme e paginação fixa por página), player Full HD `1920x1080` (`device_scale_factor=2`, `-crf 17`) sem queimar legenda no vídeo, e controles SVG proprietários compactos (`CC`, `1x–2x`, `Normal`, `Esticado`, `PiP`, `Tela Cheia`).
- **Erro Evitado:** Vídeo borrado em tela cheia, legenda fixa queimada ou excesso de texto nos controles do player.

### `AC-SHOWCASE-HIGHLIGHT-001` — Tutorial Highlight, Cursor e Zoom na Cor da Marca
- **Antídoto:** Durante a captura Playwright, injetar cursor vetorial, spotlight e ripple de clique usando `--kf-app-brand` do alvo e aplicar zoom suave no `boundingBox` dos inputs/botões interagidos com retorno à tela cheia.
- **Erro Evitado:** Vídeo sem indicação visual de onde o ponteiro clicou ou qual campo está sendo preenchido.

### `AC-SHOWCASE-MOBILE-001` — Responsividade Mobile-First (`320px`–`1280px`) & `studio-audit uiux`
- **Antídoto:** Projetar todas as variantes e tutoriais em mobile-first real (menu drawer em `<768px`, alvos de toque `>= 44px`, player fluido 16:9, zero overflow) e validar em `320px`, `360px`, `390px`, `768px` e `1280px` via Playwright + `studio-audit uiux`.
- **Erro Evitado:** Quebra de layout, menu cortado ou vídeo estourando a tela em celulares compactos.

### `AC-SHOWCASE-TABBTN-001` — Estilização Obrigatória de Botões `.tab-btn` e `code` Inline
- **Antídoto:** Todo botão `.tab-btn` da vitrine multi-dispositivo deve possuir regras explícitas no `styles.css` (borda, padding, `border-radius: 8px`, `:hover` e `.is-active` na cor `--kf-app-brand`) e tags `<code>` inline devem receber estilo discreto compatível com o tema.
- **Erro Evitado:** Botões `Desktop`, `Tablet` e `Celular` renderizados com aparência cinza nativa do navegador.

### `AC-SHOWCASE-HTMLCODE-001` — Zero Crases Markdown Literais em HTML
- **Antídoto:** Converter toda marcação de código inline em arquivos `.html` para `<code>...</code>` e auditar via Playwright que `document.body.innerText` não contém o caractere crase literal.
- **Erro Evitado:** Crases literais (`` `--extract` ``, `` `/api/v1` ``) vazando como texto cru na interface.

### `AC-SHOWCASE-VIDEOSTEP-001` — Transição Única de Log e Enquadramento na Captura de Vídeo
- **Antídoto:** Em animações de terminal/DAG capturadas frame a frame, anexar novas linhas somente na mudança de etapa (`step != prev_step`) e fixar `height` + `overflow: hidden` no terminal para preservar os nós inferiores visíveis no viewport `1280x720`.
- **Erro Evitado:** Repetição contínua da mesma linha de log a cada frame e corte dos cards inferiores no vídeo final.

### `AC-SHOWCASE-HEROSPACE-001` — Espaçamento Vertical do Hero e Estilo de `.trust-pills`
- **Antídoto:** Definir `.hero-copy` como coluna flex com `gap: 14px` entre eyebrow, título, lead, `.cli-box`, `.cta-row` e `.trust-pills`, e estilizar `.trust-pills span` como pílulas com borda e espaçamento.
- **Erro Evitado:** Bloco CLI colado aos botões de ação ou tags de confiança renderizadas como texto plano sem espaçamento.
