---
name: legoloop-video-explicativo
description: Use quando precisar produzir um vídeo explicativo ou apresentação de aplicação com roteiro, narração neural PT-BR, sincronia áudio-first em frames, motion graphics da biblioteca global (legoloop-motion-style) com o branding da aplicação e mixagem final com ducking em FFmpeg. NÃO use para edição manual de timeline ou análise de canais.
compatibility: Windows/Linux, PowerShell 5.1+, Go 1.22+, Node.js, FFmpeg, Edge-TTS
allowed-tools: read_file write_file edit_file run_command
consumes: Artifact:BrandJSON
produces: Artifact:ExplainerVideoMP4
artifact: docs/video-explicativo/${TEMA}/scratch/out/showcase-${TEMA}.mp4
gate: file_exists('docs/video-explicativo/${TEMA}/scratch/out/showcase-${TEMA}.mp4')
suggested_model: sonnet
metadata:
  version: "1.0.0"
  tier: "ouro"
  category: "midia"
---

# 🧩 legoloop-video-explicativo — Macroprocesso Composto Áudio-First de Vídeos Explicativos

## 1. Contexto & Composição de Subprocessos

Este macroprocesso encadeia 6 Processos canônicos existentes sem modificar nenhum deles:

1. `legoloop-video-roteiro` — redige a copy explicativa fatiada em cenas alinhadas a `docs/motion-style/library/catalog.json`.
2. `legoloop-video-render-voz` — gera a narração neural PT-BR em WAV 48 kHz cena a cena aplicando `docs/motion-style/pronuncia_ptbr.json` somente no `texto_voz` (preservando a grafia original na tela).
3. `legoloop-video-render-cortes` — mede a duração exata de cada trecho falado via `ffprobe`.
4. `legoloop-video-render-timeline` — emite `timeline_sincronizada.json` com `start_frame` e `duration_frames` a 30 fps.
5. `legoloop-motion-style` — renderiza o vídeo em Remotion (`--crf=14`) usando `docs/motion-style/library/` e o perfil de marca `docs/motion-style/brands/<app>.json`.
6. `legoloop-video-render-mix` — sintetiza música de fundo e SFX nos frames exatos dos cortes e executa o mux final com ducking suave em FFmpeg (`-c:v copy`).

## 2. Captura Universal de Telas Reais (`AppScreenShowcase`)

Para animar a interface real da aplicação em 3D (com zoom, cursor, clique e callout) via `docs/motion-style/library/AppScreenShowcase.tsx`, siga rigorosamente esta cascata de 4 caminhos sem armazenar senhas:

1. **Caminho 1 — Pasta de capturas prontas (`screens/*.png`):** usa diretamente as capturas 1920x1080 fornecidas pelo operador.
2. **Caminho 2 — Pacote `.zip` ou código local da aplicação:** extrai em diretório temporário isolado, sobe a interface localmente (ou abre o PWA/HTML estático), captura telas reais em 1920x1080 (incluindo estados pós-clique `afterClickImagePath` para demonstrar interatividade real), e extrai o logo oficial e os tokens CSS automaticamente.
3. **Caminho 3 — Sessão autenticada do Chrome (porta 9222):** fotografa as abas já logadas pelo operador no navegador sem coletar credenciais.
4. **Caminho 4 — Rota pública ou modo demo online:** captura links públicos (ex.: `/s/{token}`) via Chromium Headless.
- **Stop-Gate obrigatório:** se a aplicação exigir login e nenhum dos 4 caminhos estiver disponível, pare e solicite as capturas ao operador; nunca invente telas falsas.

## 3. Invariantes & Regras Negativas

1. **NUNCA** renderize motion graphics ou SFX antes de fechar `timeline_sincronizada.json` a partir da narração neural.
2. **NUNCA** re-codifique o vídeo Remotion no mux final; use `-c:v copy` sobre o render `--crf=14`.
3. **NUNCA** altere a biblioteca global `docs/motion-style/library/` com cores fixas; injete sempre um `BrandTheme` JSON.
4. **NUNCA** grave vídeos, áudios ou artefatos voláteis fora de `docs/video-explicativo/${TEMA}/scratch/` (protegido pelo `.gitignore`).

## 4. Validação

```bash
legoloop validate processos/legoloop-video-explicativo
```

## Nós do processo

- n01_roteiro_copy (P1: Roteiro e copy explicativa por cena), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/${DATA}_ROTEIRO_${TEMA}.json')`.
- n02_voz_neural (P2: Narracao neural PT-BR por cena), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/audio/narracao_48k.wav')`.
- n03_cortes_sincronia (P3: Extracao de cortes e duracoes reais da narracao), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/cortes.json')`.
- n04_timeline_frames (P4: Timeline em frames 30fps sincronizada com a fala), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/timeline_sincronizada.json')`.
- n05_motion_style (P5: Renderizacao Remotion sincronizada com library global e Brand JSON), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/out/video_motion_crf14.mp4')`.
- n06_mix_final_ffmpeg (P6: Sintese de musica e SFX nos cortes reais + mixagem final FFmpeg com ducking), subprocesso. Gate: `file_exists('docs/video-explicativo/${TEMA}/scratch/out/showcase-${TEMA}.mp4')`.
