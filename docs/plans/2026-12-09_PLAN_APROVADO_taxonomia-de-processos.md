# PLAN aprovado: taxonomia de processos

Stop-Gate 03: APROVADO pelo usuário, com a palavra "aprovo", em 2026-12-09.
PLAN: `docs/plans/2026-12-09_PLAN_taxonomia-de-processos.md`.
ROUTE: `docs/routes/2026-12-09_ROUTE_taxonomia-de-processos.json`.
DAG: `docs/dags/2026-12-09_DAG_taxonomia-de-processos.json` (18 nós, sem ciclos).
TICKETS de origem: `docs/plans/2026-12-09_TICKETS_taxonomia-de-processos.json`.

Escopo aprovado: 11 tickets em 7 épicos, cobrindo os 23 critérios `AC-*` da SPEC.
Ordem: dicionário (TICK-01.1), campo `nivel` (TICK-02.x), cálculo (TICK-03.x), `legoloop validate` (TICK-04.1), legados (TICK-05.1), entrevista e stop-gate (TICK-06.x), fechamento (TICK-07.1).

Achado registrado para o BUILD: o `Ticket` já usa `nature: nano|micro` (`internal/plangen/plangen.go:34`), a granularidade do ticket. Isso colide com o nível do processo e precisa de nome distinto na documentação.

A execução dos tickets não começou. Nenhum código Go foi alterado neste ciclo.
