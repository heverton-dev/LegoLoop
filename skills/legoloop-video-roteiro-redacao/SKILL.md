---
name: legoloop-video-roteiro-redacao
description: Etapa 2 do video animado: redige script.json e plano.md com base na pauta aprovada.
---

# Redacao de roteiro e plano de cenas (Etapa 2)

Etapa 2 do video animado: redige script.json e plano.md com base na pauta aprovada.

## Operacao

Execute este Processo via CLI ou despachante swarm:
```bash
legoloop exec legoloop-video-roteiro-redacao
```

## Nós do processo

- n01_redacao_roteiro (Redacao epistemica de script.json), skill. Gate: `file_exists('script.json')`.
- n02_stop_gate_roteiro (Aprovacao humana do roteiro e plano de cenas), parada humana. Gate: `prompt('Você aprova o roteiro e o plano de cenas?')`.
