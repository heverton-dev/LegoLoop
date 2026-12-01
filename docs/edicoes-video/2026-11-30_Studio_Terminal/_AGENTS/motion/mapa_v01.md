# Motion Mapa v01 — Studio Terminal (`legoloop-light`)

Perfil: `legoloop-light` (Light Minimalista • `#F8F9FA` • WCAG AAA • zero emojis)
Marca: `studio-terminal-light` (`docs/motion-style/brands/studio-terminal-light.json`)
FPS: `30` · Duração total estimada: `84,5s` (1,8s vinheta + 82,7s narração Thalita)

## Mapa de Cenas (`mo00` a `mo05`)

| ID | Tempo | Frames (30fps) | Cena Remotion | Formato | Conceito & Câmera |
|---|---|---|---|---|---|
| `mo00` | `00:00.00–00:01.80` | `0–54` | `StudioAppsBlockIntro` (nova na library) | Tela cheia | Fundo `#F8F9FA`. Squircle `#09090B` entra limpo; 4 bloquinhos (`#96A0F8`, `#5EEAD4`, `#FCD34D`, `#FDA4AF` a 45°) encaixam em sequência e travam no último; símbolo desliza revelando **Studio** (`900`) **Apps** (`300`). SFX: 4 cliques leves + trava seca. |
| `mo01` | `00:01.80–00:18.00` | `54–540` | `FeatureHookIntro` (Light) | Tela cheia | Gancho (`seg01–02`): tipografia `Inter` `#09090B` sobre `#F8F9FA` + grade `#E4E4E7`, contraste "dezenas de abas" → cartão limpo **Studio Terminal** com badge `STUDIO APPS • FINANÇAS`. |
| `mo02` | `00:18.00–00:38.05` | `540–1142` | `AppScreenShowcase` + `TerminalKPIScene` (Light) | Tela cheia + captura real | Dados Macro BCB SGS (`seg03–05`): tela real clara do Studio Terminal em janela `#FFFFFF` + cartões de Selic, CDI, IPCA, IGP-M, PTAX e Euro. Câmera: zoom suave `1.25x` nos indicadores macro. |
| `mo03` | `00:38.05–00:54.60` | `1142–1638` | `AppScreenShowcase` + sobreposição limpa | Captura real + overlay | Watchlists, Múltiplos e Pesquisa (`seg06–07`): tela real de watchlists e notas de pesquisa do app; rótulos minimalistas em `Noto Sans Mono` `#312E81` destacando ticker e notas. Câmera: zoom `1.30x` na tabela e volta a `1.0x`. |
| `mo04` | `00:54.60–01:13.70` | `1638–2211` | `DagFlowScene` (Light) | Tela cheia | Arquitetura Go + API REST + MCP (`seg08–10`): diagrama modular ligando **Go Binary** → **API /v1** → **MCP `studioTerminal`** → **Agentes IA** + selo **Deploy 1 clique no Studio Launcher**. |
| `mo05` | `01:13.70–01:24.50` | `2211–2535` | `OutroLogoScene` (Light) | Tela cheia | Fechamento CTA (`seg11–12`): fundo `#F8F9FA`, logo horizontal oficial `Studio Apps` + título **Studio Terminal** + URL `terminal.vpsconexao.org` • `hevertonperes.org` (Licença MIT). |

## Ativos necessários para a etapa `assets`
1. Logos oficiais Studio Apps (já extraídos em `edicoes-video/_ferramentas/perfis/legoloop-light/marca/`).
2. Capturas reais da interface clara do **Studio Terminal** (subindo o app local em `localhost:8080` a partir do `studio-terminal.zip` ou capturando telas reais de Macro BCB + Watchlists).
