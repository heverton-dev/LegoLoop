---
name: legoloop-video-render-cortes
description: Etapa 8b do video animado: produz cortes de 15 a 59s em renders/shorts/.
---

# Geracao de cortes verticais 9:16 para shorts (Etapa 8b)

Etapa 8b do video animado: produz cortes de 15 a 59s em renders/shorts/.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-render-cortes
```

## Nós do processo

- n01_cortes_verticais (Extracao automatica de cortes de ritmo 9:16), script. Gate: `file_exists('renders/shorts/corte_01.mp4')`.
- n02_stop_gate_cortes (Aprovacao humana dos cortes verticais), parada humana. Gate: `prompt('Você aprova os cortes verticais?')`.
