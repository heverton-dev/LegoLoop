---
name: legoloop-video-roteiro-entrevista
description: Etapa 0 do video animado: coleta ideia, nicho e referencias do usuario gerando projeto.json e marca.json.
---

# Entrevista de briefing de video animado (Etapa 0)

Etapa 0 do video animado: coleta ideia, nicho e referencias do usuario gerando projeto.json e marca.json.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-roteiro-entrevista
```

## Nós do processo

- n01_entrevista (Entrevista estruturada e extracao de marca), skill. Gate: `file_exists('projeto.json')`.
- n02_stop_gate_config (Aprovacao humana da configuracao de projeto e marca), parada humana. Gate: `prompt('Você aprova a configuração do projeto e a marca?')`.
