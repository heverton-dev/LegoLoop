---
name: legoloop-video-render-timeline
description: Etapa 7 do video animado: constroi timeline.json sincronizando cenas, sprites e timings.
---

# Montagem de timeline de animacao (Etapa 7)

Etapa 7 do video animado: constroi timeline.json sincronizando cenas, sprites e timings.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-render-timeline
```

## Nós do processo

- n01_compor_timeline (Composicao matematica da timeline de animacao), script. Gate: `file_exists('timeline.json')`.
- n02_stop_gate_timeline (Aprovacao humana da cena de 10s da timeline), parada humana. Gate: `prompt('Você aprova a cena de 10s da timeline?')`.
