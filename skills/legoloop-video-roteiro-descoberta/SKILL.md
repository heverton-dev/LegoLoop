---
name: legoloop-video-roteiro-descoberta
description: Etapa 1 do video animado: sonda fontes gratuitas e bloqueia temas repetidos para escolha da pauta.
---

# Descoberta de pauta e temas (Etapa 1)

Etapa 1 do video animado: sonda fontes gratuitas e bloqueia temas repetidos para escolha da pauta.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-roteiro-descoberta
```

## Nós do processo

- n01_sonda_fontes (Gate de entrada: sonda HTTP de fontes gratuitas), script. Gate: `file_exists('acervo/temas.json')`.
- n02_stop_gate_pauta (Escolha e aprovacao humana da pauta), parada humana. Gate: `prompt('Você aprova a pauta escolhida?')`.
