---
name: legoloop-video-distribuicao-agenda
description: Etapa 11 do video animado: agenda publicacao no Postiz (privado por padrao, trava dupla para publico).
---

# Agendamento de publicacao com trava dupla (Etapa 11)

Etapa 11 do video animado: agenda publicacao no Postiz (privado por padrao, trava dupla para publico).

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-distribuicao-agenda
```

## Nós do processo

- n01_agendar_postiz (Agendamento seguro em modo rascunho privado), script. Gate: `file_exists('agendamento.json')`.
- n02_stop_gate_agenda (Trava dupla para publicacao publica), parada humana. Gate: `prompt('Você confirma a publicação pública do vídeo?')`.
