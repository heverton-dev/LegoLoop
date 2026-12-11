---
name: legoloop-video-distribuicao-vitrine
description: Etapa 10 do video animado: elabora titulos de alto clique, descricoes e capas.
---

# Criacao de vitrine: titulos, capas e sinopses (Etapa 10)

Etapa 10 do video animado: elabora titulos de alto clique, descricoes e capas.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-distribuicao-vitrine
```

## Nós do processo

- n01_gerar_vitrine (Criacao de variantes de titulos e copys), script. Gate: `file_exists('vitrine/copys.json')`.
- n02_stop_gate_vitrine (Aprovacao humana da vitrine e capas), parada humana. Gate: `prompt('Você aprova a vitrine e as capas?')`.
