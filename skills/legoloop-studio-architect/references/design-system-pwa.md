# Design System 85/15, Layout 100dvh, Edge PWA e Acessibilidade

Modulo `[CORE-UI]` da Especificacao Mestre Studio Apps v8.0 Gold Master.

---

## 1. Leis Inviolaveis do Design System

| Lei | Nome | Regra Obrigatoria |
| :--- | :--- | :--- |
| **Lei 1** | Determinismo de Tokens | Toda cor, borda ou metrica vem de `--kf-*` (`tokens/tokens.css`). Proibido hex literal em componentes. |
| **Lei 2** | Etching Vetorial | Zero emojis na interface. Apenas SVG inline de traco fino (`0.75px` a `1.6px`, `fill="none"`, `stroke-linecap="round"`). |
| **Lei 3** | Neutralidade 85/15 | 85% neutros (claro padrao; escuro `#09090b`). Cor viva apenas em `--kf-app-brand` e semaforo (`ok/warn/crit`). |
| **Lei 4** | Bloqueio de Segredos | Zero chaves, senhas, `.env` reais, `.pem`, `.key` ou `*_data.json` em `.zip` ou Git. |
| **Lei 5** | Qualidade Binaria | Validacao retorna `0` (aprovado) ou `1` (bloqueado). |
| **Lei 6** | Repouso Acromatico | Em cards de catalogo, squircle e card ficam acromaticos (`currentColor`) e acendem na cor do app apenas em `:hover` (`0.18s ease`, borda `0.9px`). |
| **Lei 7** | Modais Proprietarios (`AC-MODAL-001`) | Proibido `alert()`, `confirm()`, `prompt()`. Todo dialogo usa modal proprio (`role="dialog"`, foco preso, `Esc` e overlay fecham, scrollbar invisivel, `<select>` contido). |
| **Lei 8** | Paginacao por Viewport | Listas calculam capacidade por `dvh` e recalculam no `resize`. Scrollbar `<= 3px` no app; invisivel em modais; zero rolagem horizontal em logs. |
| **Lei 9** | Zero Borda Lateral Espessa (`AC-SLOP-001`) | Proibida `border-left` / `border-inline-start` colorida `>= 2px`. Use 4 bordas simetricas de `0.8px`. Excecao unica: borda estrutural `0.8px` da gaveta direita. |

---

## 2. Contraste WCAG AAA e Cor Unica do App

- Cada app tem uma cor exclusiva `--kf-app-brand` (consultar e marcar em `PALETA_CORES_SUITE.md` antes de escolher).
- **Squircle (`34x34px`, `border-radius:8px`) e icones PWA:** fundo `--kf-app-brand`, icone vetorial unico (`viewBox="0 0 24 24"`, `stroke-width: 1.4-1.6`), contraste `>= 7:1`.
- **Botao primario (`.btn-primary`):** repouso acromatico (`background:var(--kf-border-strong); color:var(--kf-surface-card)`). No `:hover`: `background:var(--kf-app-brand); border-color:var(--kf-app-brand); color:var(--kf-brand-ink)`.
- **Marcas escuras:** Nunca fixe `color:#111827` no hover de `.btn-primary`. Calcule `--kf-brand-ink` (por luminosidade real) e `--kf-app-brand-text` (tint clareado no modo escuro ate `>= 7:1` contra `#18181b`).
- **Paleta livre de referencia (contraste AAA contra `#111827`):** `#CBD5E1` (Slate), `#6EE7B7` (Emerald), `#F0ABFC` (Orchid), `#93C5FD` (Periwinkle), `#A7F3D0` (Sage), `#67E8F9` (Aqua), `#7DD3FC` (Sky), `#D8B4FE` (Lavender), `#F9A8D4` (Rose), `#FED7AA` (Apricot), `#FCD34D` (Amber), `#FDE047` (Sand), `#FDE68A` (Sun). Sempre validar contra `PALETA_CORES_SUITE.md`.

---

## 3. Layout `100dvh`, Cabecalho, Widget e Gaveta (`AC-UI-001..003`)

- **Densidade desktop-first:** botoes `28-32px`, fonte base `12-13px`, mobile via `@media` (alvos de toque `>= 40px`, inputs `16px`, `safe-area-inset-bottom`).
- **Tela travada em `100dvh`:** `body{display:flex;flex-direction:column;min-height:100dvh}`. A pagina nunca rola; conteudo longo rola em painel interno com barra `<= 3px`. Rodape MIT sempre ancorado na base.
- **Cabecalho (`56px`, `flex-nowrap`):**
  - Esquerda: squircle `34x34px` + nome `Studio` (peso `900`) + `<Palavra>` (peso `300`).
  - Centro (`>= 768px`): abas com `height:56px` e indicador inferior `2px solid var(--kf-app-brand)`. Abaixo de `768px`, barra inferior fixa com `safe-area-inset-bottom`.
  - Direita: acoes rapidas + 3 `.icon-btn` quadrados (`36x36` desktop, `40x40` mobile, `border:0.8px solid var(--kf-border-subtle)`): **Tema** (sol/lua), **Roteador 3x3 (`data-kf-launcher`)** e **Menu** (gaveta).
- **`widget.js`:** Incluir `<script src="https://laucher.vpsconexao.org/widget.js" data-app="<slug>"></script>` antes de `</body>`. O widget ancora-se em `[data-kf-launcher]` (sem botao flutuante duplicado).
- **Gaveta direita (`440px`):** Abas **Manual**, **Configuracoes / API**, **Conta & Backup** (exportar/importar `.json`, Sair) e **Admin** (somente superadmin).
- **Componentes obrigatorios:**
  - `<title>` usa exclusivamente o separador `•` (ex.: `Studio Rota • Finanças`).
  - Todo input `type="password"` possui botao de olho interno.
  - Cards paginados tem altura fixa (`192/152/128px`) e capacidade fixa (`colunas x linhas`).
  - Categorias (`AC-CAT-001`): estritamente uma unica palavra (multiplas categorias empilhadas verticalmente).
  - Telefone BR (`AC-PHONE-001`): mascara `(00) 00000-0000`, sanitizar nao-digitos, nunca duplicar o nono digito ao gerar `https://wa.me/55...`.
  - Validar visualmente em `1280px` e `390px`.

---

## 4. Dois Modos Oficiais de Frontend (`AC-FE-001`)

| Modo | Quando Usar | Estrutura e Build |
| :--- | :--- | :--- |
| **Modo A: Edge PWA Zero-Build** | Micro Apps e Apps Medios | HTML/CSS/ES Modules puros em `web/`, embutidos diretamente com `//go:embed web`. Sem Node no build. |
| **Modo B: SPA Compilada** | Macro Apps e refatoracoes React/TanStack/Vue | Codigo em `frontend/` compilado no estagio Node do `Dockerfile` multi-stage e copiado para `web/dist/` antes do `go build`. Mantem 100% dos tokens `--kf-*`, `widget.js` e binario unico sem loop 301. |

---

## 5. Edge Client Computing, Offline-First, Print e Acessibilidade

### 5.1 Resiliencia de Hardware e Midia (`AC-EDGE-001`)
- Processamento pesado (audio, video, PDF, OCR, graficos) roda no cliente via WASM, WebCodecs, Web Speech, AudioContext e Canvas/WebGPU.
- **Feature Detection + Fallback Manual:** Toda API de hardware (`BarcodeDetector`, `speechSynthesis`, `mediaDevices`, `WebGPU`) testa disponibilidade em runtime e oferece entrada manual limpa em navegadores sem suporte.
- **Higiene de Midia:** Redimensionar e comprimir imagens para WebP no cliente (largura max `1600px`, qualidade `0.78`) antes de gravar no IndexedDB ou enviar ao backend.
- **Guarda de Cota:** Consultar `navigator.storage.estimate()` antes de salvar anexos offline e avisar via toast antes de esgotar o armazenamento.

### 5.2 Offline-First no PWA (`AC-OFFLINE-001`) `[EDGE-OFFLINE]`
- Versionar cache em `sw.js` (`AC-CACHE-001`) para nunca servir versao antiga apos update.
- Mutacoes offline sao enfileiradas em **IndexedDB** com `idempotencyKey` (UUIDv7 gerado no cliente) e status `pending`, exibindo badge discreto no cabecalho.
- Na reconexao (`window.addEventListener('online', ...)` ou acao manual), drenar sequencialmente na ordem cronologica; conflitos `409` abrem modal proprio de resolucao sem descartar dados.

### 5.3 Contrato `@media print` (`AC-PRINT-001`)
- Forcar tokens de tema claro com alto contraste na impressao.
- Ocultar cabecalho, gaveta, toasts, barras de navegacao e botoes interativos.
- Aplicar `break-inside: avoid` em cards e linhas de tabela.
- Rodape de PDF/impressao em linha unica: licenca MIT a esquerda e `Pagina X de Y` a direita; logo white-label no topo direito com proporcao nativa.

### 5.4 Acessibilidade Operacional & Localizacao (`AC-A11Y-001`)
- Navegacao integral por teclado (`Tab`, `Esc`, setas em abas/listas) com `:focus-visible` usando `--kf-app-brand`.
- `aria-live="polite"` em toasts e barras de progresso assincronas.
- Respeitar `@media (prefers-reduced-motion: reduce)`.
- Formatar moedas e datas no cliente com `Intl.NumberFormat` / `Intl.DateTimeFormat`, preservando `int64` centavos e UTC RFC 3339 no protocolo JSON.
