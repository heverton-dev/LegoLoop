---
name: legoloop-video-ativos-cenarios
description: Etapa 4 do video animado: produz quadros de cenario e objetos de cena.
---

# Composicao de cenarios e objetos (Etapa 4)

Etapa 4 do video animado: produz quadros de cenario e objetos de cena.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-ativos-cenarios
```

## Nós do processo

- n01_gerar_cenarios (Renderizacao de quadros-teste de cenario), script. Gate: `file_exists('cenarios/cenarios.json')`.
- n02_stop_gate_cenarios (Aprovacao humana dos quadros-teste de cenario), parada humana. Gate: `prompt('Você aprova os quadros-teste de cenário?')`.
