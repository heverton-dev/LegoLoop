---
name: legoloop-filmaker-motion-render
description: "Constrói e renderiza as animações em Remotion reutilizando docs/motion-style/library/, abre preview gratuito no Remotion Studio e entrega camadas renderizadas por trecho. Use em /legoloop-filmaker-motion-render."
---

# legoloop-filmaker-motion-render

Transforma cada item `moNN` do `motion-mapa` em composição Remotion real (reaproveitando e evoluindo os 34 Peças TSX de `docs/motion-style/library/`), permite revisão interativa gratuita no **Remotion Studio** e renderiza as camadas finais (tela cheia ou sobreposição transparente).

- **Lê:** seção `motions` e `cortes` em `_AGENTS/projeto.json`, `Assets/`, `docs/motion-style/library/`, `docs/motion-style/brands/<marca>.json`, perfil (`identidade.md`, `estilo-motion.md`).
- **Escreve:** composições em `_AGENTS/remotion/`, renders em `_AGENTS/renders/motion/moNN_vNN.mp4` (tela cheia) ou `.mov`/`.webm` com canal alfa (sobreposição), e atualiza status/versão em `_AGENTS/projeto.json`.
- **Próximo passo:** `/legoloop-filmaker-camera`.

Se `motion_mapa` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Reutilizar, fazer releitura ou criar novo:** consulte `docs/motion-style/library/catalog.json`; instancie Peças existentes com os tokens da marca, crie releituras quando precisar adaptar ou desenvolva Peças novas (suportando `mode: "light" | "dark"`). Toda Peça nova aprovada é salva em `docs/motion-style/library/` e catalogada em `catalog.json`.
- **Auditoria WCAG AAA obrigatória (`auditar_wcag.py`):** antes de entregar o render para revisão, execute `auditar_wcag.py` validando contraste >= 7:1 nos modos Light e Dark para todos os textos, badges e cartões (zero borda espessa unilateral).
- **Trabalhar por trecho em vídeos longos:** perguntar ao usuário qual trecho renderizar ("gancho", "até 03:00", "resto"); ler sempre os itens já aprovados para manter variedade visual.
- **Curvas e ritmo:** respeitar `estilo-motion.md` (`expo.out`, entradas 12–18 frames, saídas 8–12 frames, micro-movimento `BackgroundFX.tsx`), sempre na taxa de quadros real do vídeo (30 ou 60 fps).
- **Preview gratuito antes do render pesado:** abrir `npx remotion studio` para o usuário assistir à timeline no navegador (quadro a quadro, grátis para uso individual/até 3 pessoas) e aprovar o visual antes de renderizar todos os arquivos pesados.
- **Transparência real em sobreposições:** renderizar sobreposições com canal alfa (`--image-format=png --codec=prores --prores-profile=4444` ou WebM VP9 com alfa) e testar um clipe curto no primeiro vídeo para confirmar composição limpa no FFmpeg.
- **Alternativa secundária:** `hyperframes` (`C:\Users\trcnologia\.bun\bin\hyperframes.exe`) fica disponível apenas se o usuário pedir explicitamente uma cena HTML/GSAP avulsa.
- **Guardar na biblioteca ao fechar a etapa:** toda cena de motion criada para o vídeo vai para `docs/motion-style/library/` (arquivo `.tsx`, export em `index.ts` e entrada em `catalog.json` com `use_when`) antes de marcar `motion_render=concluido`. Cena que só reutiliza peça existente não precisa. Modelo: `StudioPontoScenes.tsx` (`configureSceneKit` para ativos, domínio e câmeras).

## Perfil
Leia `identidade.md` e `estilo-motion.md` em `docs/edicoes-video/_ferramentas/perfis/<perfil>/`.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/montar_remotion.py` | Gera props JSON a partir do `projeto.json` e da marca (`brands/*.json`) e dispara render em lote por trecho | Nunca sobrescrever `_v01`; validar FPS e resolução (16:9 ou 9:16); render longo em segundo plano |

## Passo a passo
1. Checar status (`ver.py <pasta> status`) e confirmar o trecho a produzir (ou vídeo inteiro).
2. Montar/atualizar as composições Remotion usando `docs/motion-style/library/` e os ativos de `Assets/`.
3. Abrir `npx remotion studio` (ou renderizar teste curto no primeiro vídeo) para o usuário revisar no navegador e apontar ajustes por ID (`"mo04 mais lento"`, `"mo02 fonte maior"`).
4. Aplicar ajustes, renderizar as camadas aprovadas em `_AGENTS/renders/motion/` (versão nova `_vNN`) e atualizar `_AGENTS/projeto.json`.
5. Anotar aprendizados gerais em `_AGENTS/aprendizados.md`. Quando todos os trechos estiverem aprovados, marcar `motion_render=concluido` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
