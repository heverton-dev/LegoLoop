---
name: legoloop-video-ativos-storyboard
description: Etapa 5 do video animado: combina script, sprites e cenarios gerando cenas.json.
---

# Montagem de storyboard e cenas (Etapa 5)

Etapa 5 do video animado: combina script, sprites e cenarios gerando cenas.json.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-ativos-storyboard
```

## Nós do processo

- n01_montar_storyboard (Montagem estruturada de storyboard), script. Gate: `file_exists('cenas.json')`.
- n02_stop_gate_storyboard (Aprovacao humana do storyboard de cenas), parada humana. Gate: `prompt('Você aprova o storyboard de cenas?')`.
