# INTENT APROVADA — Autonomia por graduação de Stop-Gates

> **Data:** 2026-11-28
> **Stop-Gate 01:** APROVADO pelo usuário no chat (resposta "APROVO").
> **INTENT:** `docs/intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md` (`status: APPROVED`).
> **INTERVIEW:** `intv_1795885040202209700` (cofre de sessões), registrada em `docs/intents/2026-11-28_INTERVIEW_AUTONOMIA_STOPGATES.md`.
> **Espelho Canônico:** `docs/intents/2026-11-28_ESPELHO_CANONICO_AUTONOMIA_STOPGATES.md`.
> **Confiança do motor:** 10% (meta 95%). O motor encerrou a sessão e recusou `concluir`. O usuário decidiu cada ponto no chat.

## Decisão
O usuário aprova formalmente a INTENT de graduar Stop-Gates humanos para mecânicos:
1. Graduação: 7 execuções seguidas aprovadas sem correção humana, com 100% de concordância do teste mecânico em sombra; ou pedido explícito do humano por CLI, agentes ou Studio.
2. Registro: `graduacao.json` na pasta do Processo, criado na primeira execução de um Stop-Gate, só de acréscimo, com recibo por Stop-Gate. Ele alimenta `successRuns` e `totalRuns` da pontuação (hoje `ScorePiece(..., 0, 0)` em `internal/matriz/generate.go:214`).
3. Reversão: falha do teste mecânico, mudança de contrato ou pedido explícito devolvem o gate ao humano; o contador recomeça do zero.
4. Limite: Stop-Gates de instalação de dependências e de publicação externa nunca graduam.
5. Fora de escopo: motor de agentes LLM, banco relacional, ciclo de fechamento da memória.

## Handoff
Autoriza a geração da SPEC (`docs/specs/`, processo `legoloop-especificacao`, Stop-Gate 02).
