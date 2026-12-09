---
schema: progresso.v1
iniciativa: "2026-12-09_PLAN_taxonomia-de-processos.md"
plano: "docs/plans/2026-12-09_PLAN_taxonomia-de-processos.md"
atualizado_em: "2026-12-09T16:19:00Z"
---

# Progresso Vivo: 2026-12-09_PLAN_taxonomia-de-processos.md

> Gerado automaticamente a partir do estado validado por Gate. Não edite à mão.

## Resumo

| Total | Aprovados (PASSED) | Em andamento (IN_PROGRESS) | Reprovados (FAILED) | Bloqueados (BLOCKED) | Pendentes (PENDING) |
|---:|---:|---:|---:|---:|---:|
| 11 | 0 | 0 | 0 | 0 | 11 |

## Ponto de Retomada (Em Andamento)

| Ticket | Épico | Responsável | Último registro |
|---|---|---|---|
| nenhum | - | - | - |

## Reprovados ou Bloqueados

| Ticket | Épico | Estado | Exit | Prova |
|---|---|---|---:|---|
| nenhum | - | - | - | - |

## Pendentes

| Ticket | Épico | Título | Critérios |
|---|---|---|---|
| `TICK-01.1` | E01 | Corrigir o dicionario canonico: termo Nivel com os cinco valores e sair de macro da lista proibida de Skill | AC-E05.1, AC-E05.2, AC-E05.3 |
| `TICK-02.1` | E02 | Aceitar o campo opcional nivel no DAG e rejeitar valor desconhecido no Parse estrito | AC-E01.1, AC-E01.2, AC-E01.3 |
| `TICK-02.2` | E02 | Propagar o campo nivel pelo parseSubDAG e pelo studiodoc ate o DAG filho | AC-E01.4 |
| `TICK-03.1` | E03 | Calcular o nivel pela composicao com resolvedor injetado, de NANO ate MEGA | AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.7 |
| `TICK-03.2` | E03 | Tratar ref nao resolvida e ciclo de composicao com erro tipado, sem panico | AC-E02.5, AC-E02.6 |
| `TICK-03.3` | E03 | Contar etapas folha, mapear faixas e medir o desempenho com 1000 nos | AC-NF.1 |
| `TICK-04.1` | E04 | Imprimir nivel e avisos de divergencia e de faixa no legoloop validate, com exit 0 | AC-E03.1, AC-E03.2, AC-E03.3 |
| `TICK-05.1` | E05 | Provar que os 75 DAGs legados recebem nivel sem mudar o SHA-256 de nenhum arquivo | AC-E04.1, AC-E04.2 |
| `TICK-06.1` | E06 | Inferir o nivel proposto na entrevista do fabricar e gravar nivel_proposto no plano | AC-E06.1 |
| `TICK-06.2` | E06 | Mostrar proposto e calculado no stop-gate e gravar sempre o calculado quando divergem | AC-E06.2, AC-E06.3 |
| `TICK-07.1` | E07 | Fechar com build fresco, go vet e suite global verdes | AC-E01.1, AC-E02.1, AC-E03.1, AC-E04.1, AC-E05.1, AC-E06.1 |

## Aprovados com Prova

| Ticket | Épico | Exit | Prova | Atualizado em |
|---|---|---:|---|---|
| nenhum | - | - | - | - |
