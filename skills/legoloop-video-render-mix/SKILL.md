---
name: legoloop-video-render-mix
description: Etapa 8 do video animado: renderiza o video final mp4 e legendas srt.
---

# Renderizacao final e mixagem de video (Etapa 8)

Etapa 8 do video animado: renderiza o video final mp4 e legendas srt.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-render-mix
```

## Nós do processo

- n01_render_video_mix (Renderizacao e mixagem audiovisual via ffmpeg), script. Gate: `file_exists('renders/v1.mp4')`.
- n02_stop_gate_mix (Aprovacao humana do video renderizado), parada humana. Gate: `prompt('Você aprova o vídeo renderizado?')`.
