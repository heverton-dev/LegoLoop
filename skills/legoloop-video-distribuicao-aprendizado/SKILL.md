---
name: legoloop-video-distribuicao-aprendizado
description: Etapas 12 e 13 do video animado: coleta comentarios e atualiza aprendizado.md com insights.
---

# Coleta de comentarios e retroalimentacao (Etapa 12)

Etapas 12 e 13 do video animado: coleta comentarios e atualiza aprendizado.md com insights.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-distribuicao-aprendizado
```

## Nós do processo

- n01_coletar_metricas (Coleta de engajamento e rascunho de respostas), script. Gate: `file_exists('respostas.json')`.
- n02_stop_gate_aprendizado (Aprovacao humana e consolidacao do aprendizado), parada humana. Gate: `prompt('Você aprova a consolidação do aprendizado?')`.
