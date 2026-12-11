---
name: legoloop-video-ativos-elenco
description: Etapa 3 do video animado: gera sprites de personagens e valida estilo visual.
---

# Geracao e validacao do elenco de sprites (Etapa 3)

Etapa 3 do video animado: gera sprites de personagens e valida estilo visual.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-ativos-elenco
```

## Nós do processo

- n01_gerar_elenco (Geracao de sprites de personagens), script. Gate: `file_exists('sprites/elenco.json')`.
- n02_stop_gate_elenco (Aprovacao humana do elenco de personagens), parada humana. Gate: `prompt('Você aprova o elenco de personagens?')`.
