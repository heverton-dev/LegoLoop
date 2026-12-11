---
name: legoloop-video-render-voz
description: Etapa 6 do video animado: sintetiza voz com edge-tts e gera audio/voice.wav e timings.json.
---

# Sintese de voz e temporizacao (Etapa 6)

Etapa 6 do video animado: sintetiza voz com edge-tts e gera audio/voice.wav e timings.json.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-render-voz
```

## Nós do processo

- n01_sintetizar_voz (Sintese de locucao e marcadores foneticos), script. Gate: `file_exists('audio/voice.wav')`.
- n02_stop_gate_voz (Aprovacao humana do audio gerado), parada humana. Gate: `prompt('Você aprova o áudio gerado?')`.
