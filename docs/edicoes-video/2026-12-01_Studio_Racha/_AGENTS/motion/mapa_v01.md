# Motion Mapa v01 — Studio Racha (`legoloop-light`)

Perfil: `legoloop-light` (Light Minimalista • `#F8F9FA` • WCAG AAA >= 7:1 • zero emojis)
Marca: `studio-racha-light` (`docs/motion-style/brands/studio-racha-light.json`, a validar na etapa `assets` com `auditar_wcag.py`)
FPS: `30` · Duração total estimada: `81,34s` (`2440` frames: `1,80s` vinheta + `79,54s` narração Thalita)

## Mapa de Cenas (`mo00` a `mo05`)

| ID | Tempo | Frames (30fps) | Cena Remotion | Formato | Conceito & Câmera |
|---|---|---|---|---|---|
| `mo00` | `00:00.00–00:01.80` | `0–54` | `StudioAppsBlockIntro` (library) | Tela cheia | Fundo `#F8F9FA`. Squircle `#09090B` entra limpo; 4 bloquinhos (`#96A0F8`, `#5EEAD4`, `#FCD34D`, `#FDA4AF` a 45°) encaixam em sequência; símbolo desliza revelando **Studio** (`900`) **Apps** (`300`). |
| `mo01` | `00:01.80–00:17.97` | `54–539` | `ChaosCardsHook` (library) | Tela cheia | Gancho (`seg01–02`): cartões com dores ("Comprovantes perdidos", "Planilha quebrada", "Cobrança constrangedora") em borda uniforme `1px` sobre `#F8F9FA`, convergindo para cartão **Studio Racha** (`Studio` `900` + `Racha` `300`, logo oficial borda `1px`). Câmera: `1.00x → 1.05x` contínuo. |
| `mo02` | `00:17.97–00:36.22` | `539–1087` | `AppScreenShowcase` + `DagFlowScene` (library) | Captura real + overlay | Algoritmo de Transferências Mínimas (`seg03–05`): captura real do **Studio Racha** lançando despesas e reduzindo 10 transferências cruzadas ao mínimo de Pix exatos. Câmera: zoom `1.28x` no painel de acertos e retorno a `1.0x`. |
| `mo03` | `00:36.22–00:56.03` | `1087–1681` | `AppScreenShowcase` + sobreposição limpa | Captura real + overlay | Pix Real EMVCo, WhatsApp e Link Público (`seg06–08`): captura real do QR Code Pix (CRC16-CCITT), botão de cobrança no WhatsApp e abertura de `/r/{token}` sem login. Câmera: zoom `1.35x` no QR Code e foco no botão WhatsApp. |
| `mo04` | `00:56.03–01:10.54` | `1681–2116` | `Cards3DScene` + `DagFlowScene` (library) | Captura real + diagrama | PWA Multiplataforma e Binário Único Go (`seg09–10`): trio de dispositivos reais (Desktop, Tablet, Celular PWA) + fluxo **Go Binary (`//go:embed web`)** → **PWA** → **Servidor Leve**. Câmera: movimento `1.00x → 1.06x` entre dispositivos e diagrama. |
| `mo05` | `01:10.54–01:21.34` | `2116–2440` | `OutroLogoScene` (library) | Tela cheia | Fechamento CTA (`seg11–12`): fundo `#F8F9FA`, logo oficial **Studio Racha** (borda `1px`) + **Studio Apps** + URL `studio-racha.hevertonperes.org` • `hevertonperes.org` (Licença MIT). |

## Ativos necessários para a etapa `assets`
1. Brand Light `studio-racha-light.json` validado em WCAG AAA (>= 7:1) via `auditar_wcag.py` (Light e Dark).
2. Logos oficiais **Studio Apps** (`edicoes-video/_ferramentas/perfis/legoloop-light/marca/`) e logo oficial **Studio Racha** (`logos/studio-racha.png`) com borda `1px`.
3. Capturas reais da interface do **Studio Racha** (Desktop, Tablet, Celular PWA, tela de despesas/transferências mínimas, QR Code Pix EMVCo e link `/r/{token}` a partir de `C:\Users\trcnologia\Desktop\APPS\Apps Analistas\pacotes\em-producao\studio-racha.zip`).
