# SPEC aprovada: taxonomia de processos

Stop-Gate 02: APROVADO pelo usuário, com a palavra "aprovo", em 2026-12-09.
SPEC aprovada: `docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md` (versão 1.1.0).
INTENT de origem: `docs/intents/2026-12-09_INTENT_taxonomia-de-processos.md` (APPROVED).

Decisões confirmadas pela aprovação:

1. D1: nível = 1 + o maior nível entre os filhos. Processo sem `subprocesso` é NANO. Profundidade 5 ou mais é MEGA.
2. D2: a faixa de etapas conta os nós folha. NANO 1 a 3, MICRO 4 a 5, MACRO 6 a 10, HIPER 11 a 15, MEGA 16 ou mais.
3. D3: processo plano com mais de 3 nós é NANO pela composição e recebe só aviso de tamanho.

Próximo documento: PLAN, ROUTE e DAG em `docs/plans/2026-12-09_PLAN_taxonomia-de-processos.md`.

## Emenda de 2026-12-09: D3 pela faixa

O usuário aprovou a revisão da D3 com a palavra "ok", após a proposta "aprovo D3 pela faixa".
Um processo sem `subprocesso` recebe o nível da faixa de etapas. A composição só sobe o nível de quem compõe.
Motivo: a regra original gerava 45 avisos de faixa em 73 legados. A regra revisada gera 8.
Critério alterado: `AC-E02.1`. Testes: `internal/dag/nivel_calculo_test.go` e `internal/cli/validate_nivel_test.go`.
