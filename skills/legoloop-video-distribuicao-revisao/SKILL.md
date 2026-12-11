---
name: legoloop-video-distribuicao-revisao
description: Etapa 9 do video animado: inspeciona artefatos e gera parecer humano de publicacao.
---

# Revisao final de qualidade e parecer ENVIAR (Etapa 9)

Etapa 9 do video animado: inspeciona artefatos e gera parecer humano de publicacao.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-distribuicao-revisao
```

## Nós do processo

- n01_analise_qualidade (Inspecao de integridade de video e metadados), script. Gate: `file_exists('review/v1_parecer.json')`.
- n02_stop_gate_revisao (Aprovacao humana final de publicacao (parecer ENVIAR)), parada humana. Gate: `prompt('Você aprova a publicação final (parecer ENVIAR)?')`.
