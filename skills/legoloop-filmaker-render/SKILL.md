---
name: legoloop-filmaker-render
description: "Compõe cortes, animações Remotion, câmera e mix de áudio via FFmpeg em MP4 final (16:9 de 3–10 min e cortes verticais 9:16 até 60s) para revisão no VLC. Use em /legoloop-filmaker-render após sfx."
---

# legoloop-filmaker-render

Etapa final do Caminho C (sem editor externo): reúne cortes aprovados, animações Remotion (tela cheia e sobreposições transparentes), câmera e mix final de áudio em um MP4 pronto para revisão no VLC e publicação, incluindo a derivação opcional de cortes verticais `9:16` (até 60s).

- **Lê:** todos os seções aprovados em `_AGENTS/projeto.json`, `_AGENTS/renders/motion/`, `_AGENTS/renders/camera/` e `_AGENTS/renders/audio/mix_vNN.wav`.
- **Escreve:** `Renders/<projeto>_rascunho_vNN.mp4` (revisão rápida), `Renders/<projeto>_final_vNN.mp4` (16:9 resolução cheia 720p/1080p), `Renders/<projeto>_final_vNN.srt`, `Renders/<projeto>_thumb_vNN.png`, `Renders/publicacao.md` (título, descrição, capítulos, tags e comentário fixado para YouTube/Instagram/LinkedIn, atualizando o índice `docs/edicoes-video/_ferramentas/series.md`) e `Renders/shorts/<projeto>_shortNN_9x16_vNN.mp4` (cortes 9:16 até 60s).
- **Próximo passo:** fechamento do vídeo e aplicação de aprendizados (`/legoloop-filmaker aprendizados`).

Se `sfx` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Rascunho rápido antes do final:** para revisar a montagem completa sem esperar minutos, renderizar primeiro em 720p preset rápido (`_rascunho_vNN.mp4`); só gerar o `_final_vNN.mp4` em 1080p após aprovação no VLC.
- **Agrupar ajustes:** como cada mudança gera um novo render, coletar todos os ajustes da assistência no VLC antes de renderizar `_v02`.
- **Qualidade de entrega e legenda `.srt`:** H.264 (`libx264`, `yuv420p`, `+faststart`), FPS real do projeto (30 ou 60 fps), áudio AAC 48 kHz 192–320 kbps com loudness final `-14 LUFS`. Nunca queimar legenda sobre o vídeo; exportar sempre o arquivo `.srt` sincronizado a partir do WhisperX (`gerar_srt.py`) para acessibilidade, precisão de termos técnicos e SEO.
- **Derivação 9:16 (até 60s):** em vídeos `explicativo` e `comparativo` curtos, gerar versão gêmea `9:16` integral (<= 60s, sem picotar); em `tutorial` ou vídeos >= 3 min, extrair de 2 a 4 cortes `9:16` (45–60s) em `Renders/shorts/`.
- **Thumbnail obrigatória no render:** gerar capa `1280x720` (YouTube) e/ou `1080x1920` (Shorts/Reels) via HTML/CSS Flexbox + Playwright (`gerar_thumbnail.py`) com alinhamento exato (eixos, badges, lockup logo + título e URL centralizada), respiro adequado, hierarquia visual e contraste WCAG AAA (`>= 7:1`) em `Renders/<projeto>_thumb_vNN.png`.
- **Captura da thumbnail preenche o mockup:** a captura dentro do monitor não pode deixar faixa branca. Recorte ao miolo do app na proporção 16:10 (`gerar_thumbnail.py --recorte x,y,largura,altura`, ex.: `400,0,1120,700` numa captura 1920x1080) e meça a cobertura: alvo >= 90% da altura e ~100% da largura da tela. Nunca use a captura inteira com bordas vazias. Rode o script com o Python do sistema (tem Playwright).
- **Publicação obrigatória (`Renders/publicacao.md` + `series.md`):** gerar `Renders/publicacao.md` próprio daquele vídeo (título SEO, descrição, capítulos pelos tempos do `motion-mapa`, comentário fixado e textos curtos para Instagram/LinkedIn) e registrar o episódio na série/playlist correspondente do aplicativo em `docs/edicoes-video/_ferramentas/series.md` (sem apagar vídeos anteriores).
- **Teste curto na primeira vez:** no primeiro vídeo, validar um trecho de 15s unindo vídeo + sobreposição alfa + áudio antes de renderizar o vídeo completo, registrando em `docs/edicoes-video/_ferramentas/validacao.md`.

## Scripts
| Script | O que faz | Armadilhas a evitar |
|---|---|---|
| `docs/edicoes-video/_ferramentas/scripts/render_final.py` | Executa o grafo FFmpeg final (vídeo + alfa Remotion + mix WAV) e opcionalmente recorta e reenquadra Shorts 9:16 | Nunca sobrescrever `_vNN`; verificar dessincronia A/V no final do vídeo; rodar render pesado em segundo plano |

## Passo a passo
1. Checar status (`ver.py <pasta> status`) e confirmar que não há alertas de desatualização entre cortes, motion, câmera e sfx.
2. Rodar `render_final.py --rascunho` para gerar `Renders/<projeto>_rascunho_v01.mp4` e pedir revisão no VLC (`C:\Program Files\VideoLAN\VLC\vlc.exe`).
3. Aplicar eventuais ajustes agrupados; com aprovação, rodar `render_final.py --final` para gerar o MP4 16:9 definitivo.
4. Perguntar se deseja gerar os cortes verticais `9:16` (até 60s) em `Renders/shorts/` a partir dos melhores trechos.
5. Marcar `render=concluido`, informar o total de aprendizados em `_AGENTS/aprendizados.md` e oferecer `/legoloop-filmaker aprendizados`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
