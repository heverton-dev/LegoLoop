# Espelho Canônico: Autonomia por graduação de Stop-Gates

Sessão: intv_1795885040202209700. Data: 2026-11-28. Reconhecido pelo usuário no chat.

- **resultado_esperado:** sistema de graduação de Stop-Gates, guardado em `graduacao.json` na pasta do Processo, que alimenta a pontuação (`successRuns` e `totalRuns` em `internal/matriz/generate.go:214`).
- **quem_se_beneficia:** quem usa a CLI, os agentes ou o Studio.
- **por_que_agora:** o Macroprocesso precisa passar de validação humana para validação mecânica e determinística. O histórico da pontuação está desligado hoje (`ScorePiece(..., 0, 0)`).
- **criterio_de_sucesso:** 7 execuções seguidas, aprovadas sem correção humana e com 100% de concordância entre o teste mecânico em sombra e o humano, graduam o Stop-Gate. O pedido explícito do humano também gradua. Falha do teste mecânico, mudança de contrato ou pedido explícito revertem o gate para humano e o contador recomeça do zero.
- **restricoes_inegociaveis:** os Stop-Gates de instalação de dependências e de publicação externa (`--confirmo-publico`) ficam sempre humanos. O `graduacao.json` só nasce na primeira execução de um Stop-Gate, é só de acréscimo e não nasce com o Processo. Não há banco relacional. Não se usa a memória de execução nem os anticorpos atuais como base.
- **fora_de_escopo:** motor de agentes LLM, banco relacional, ciclo de fechamento da memória.

Observação: a confiança do motor ficou em 10%. O motor encerrou a sessão e recusou `concluir`. O usuário reconheceu o Espelho no chat.
