# Anticorpos — `legoloop-video-explicativo`

1. **`sfx-dessincronizado-por-timeline-estatica`**: Sempre executar áudio-first (voz neural -> `timeline_sincronizada.json` -> Remotion + SFX nos mesmos timestamps).
2. **`banding-em-fundo-escuro-remotion`**: Renderizar o vídeo Remotion com `--crf=14` e usar `-c:v copy` no mux final FFmpeg para manter nitidez máxima.
