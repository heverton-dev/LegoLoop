---
schema: progresso.v1
iniciativa: "ELEV"
plano: "docs/plans/PLAN.md"
atualizado_em: "2026-11-28T00:00:00Z"
---

# Progresso Vivo: ELEV

> Gerado automaticamente a partir do estado validado por Gate. Não edite à mão.

## Resumo

| Total | Aprovados (PASSED) | Em andamento (IN_PROGRESS) | Reprovados (FAILED) | Bloqueados (BLOCKED) | Pendentes (PENDING) |
|---:|---:|---:|---:|---:|---:|
| 28 | 0 | 0 | 0 | 0 | 28 |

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
| `TICK-ELEV-00` | E07 | T00: molde universal de pre-voo (internal/prevoo) com requisitos, entradas, Stop-Gate 1/2/0, 3 SO e agregador | AC-E07.1, AC-E07.2, AC-E07.3, AC-E07.4, AC-E07.6, AC-E03.1, AC-E03.2, AC-E03.3, AC-E03.4, AC-E03.5, AC-E03.6, AC-E03.7, AC-E03.8, AC-E03.10 |
| `TICK-ELEV-01` | E07 | Migrar o pre-voo de roteiro e ativos para delegar ao molde | AC-E07.5 |
| `TICK-ELEV-02` | E01 | Validador de DAG: no de Stop-Gate com entrada e saida, id e nome obrigatorios (ErrInvalidProcess) | AC-E01.2, AC-E01.3 |
| `TICK-ELEV-03` | E01 | Processo legoloop-video-roteiro-entrevista (Etapa 0) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-04` | E01 | Processo legoloop-video-roteiro-descoberta (Etapa 1) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-05` | E01 | Processo legoloop-video-roteiro-redacao (Etapa 2) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-06` | E01 | Processo legoloop-video-ativos-elenco (Etapa 3) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-07` | E01 | Processo legoloop-video-ativos-cenarios (Etapa 4) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-08` | E01 | Processo legoloop-video-ativos-storyboard (Etapa 5) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-09` | E01 | Processo legoloop-video-render-voz (Etapa 6) com Stop-Gate novo de aprovacao do audio | AC-E01.1, AC-E01.4, AC-E01.7 |
| `TICK-ELEV-10` | E01 | Processo legoloop-video-render-timeline (Etapa 7) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-11` | E01 | Processo legoloop-video-render-mix (Etapa 8) com Stop-Gate novo de aprovacao do video renderizado | AC-E01.1, AC-E01.5, AC-E01.7 |
| `TICK-ELEV-12` | E01 | Processo legoloop-video-render-cortes (Etapa 8b) sobre internal/video/motor/cortes.go | AC-E01.1, AC-E01.6, AC-E01.7 |
| `TICK-ELEV-13` | E01 | Processo legoloop-video-distribuicao-revisao (Etapa 9) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-14` | E01 | Processo legoloop-video-distribuicao-vitrine (Etapa 10) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-15` | E01 | Processo legoloop-video-distribuicao-agenda (Etapas 11 e 11b) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-16` | E01 | Processo legoloop-video-distribuicao-aprendizado (Etapas 12 e 13) | AC-E01.1, AC-E01.7 |
| `TICK-ELEV-17` | E02 | Composto legoloop-video-roteiro chama os 3 filhos por subprocesso | AC-E02.1 |
| `TICK-ELEV-18` | E02 | Composto legoloop-video-ativos chama os 3 filhos por subprocesso | AC-E02.1 |
| `TICK-ELEV-19` | E02 | Composto legoloop-video-render chama os 4 filhos por subprocesso | AC-E02.1 |
| `TICK-ELEV-20` | E02 | Composto legoloop-video-distribuicao chama os 4 filhos por subprocesso | AC-E02.1 |
| `TICK-ELEV-21` | E02 | Macroprocesso legoloop-video-animado compoe os 4 compostos; comandos atuais intactos | AC-E02.2, AC-E02.3, AC-E02.4 |
| `TICK-ELEV-22` | E03 | Pre-voo agregador do macro e de cada composto, sem requisito repetido, em ate 300 ms | AC-E03.9 |
| `TICK-ELEV-23` | E03 | Pre-voo nas vias do Studio (cartao com 3 botoes) e de agentes (pergunta no chat) | AC-E03.11 |
| `TICK-ELEV-24` | E04 | Sonda HTTP de fontes vira Gate de entrada do Processo descoberta | AC-E04.1, AC-E04.2, AC-E04.3 |
| `TICK-ELEV-25` | E05 | Flow na porta 9222, na aba do usuario, sem 9333 e sem new_page | AC-E05.1, AC-E05.2, AC-E05.3, AC-E05.4, AC-E05.5 |
| `TICK-ELEV-26` | E06 | Corrigir o BL-03 do backlog: cortes 9:16 ja existem | AC-E06.1 |
| `TICK-ELEV-27` | E08 | Fechamento: suite completa, vet em 3 SO, gofmt, sem TODO, go.mod e motor-local intactos | AC-NF.1, AC-NF.2, AC-NF.3, AC-NF.4, AC-NF.5, AC-NF.6 |

## Aprovados com Prova

| Ticket | Épico | Exit | Prova | Atualizado em |
|---|---|---:|---|---|
| nenhum | - | - | - | - |
