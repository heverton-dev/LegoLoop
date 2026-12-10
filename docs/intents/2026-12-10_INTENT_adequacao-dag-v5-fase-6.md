---
id: INTENT-adequacao-dag-v5-fase-6
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-5]
covers: [D2, I3, I4]
---

# INTENT: adequação ao DAG v5.3, Fase 6 (Studio, templates e docs)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1" e aceitou as sugestões P1 a P8)
> Origem: REPORT mestre `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seções 8 Fase 6, 15 e 16) e REPORT da Fase 5.
> Base: Fase 5 concluída (15/15 tickets). A Fase 5 ainda não foi commitada.

## 1. Objetivo

O usuário que abre `docs/templates` encontra um modelo v5.3 válido, com HITL de exemplo, `legacy_id` e `trigger`.
O modelo nasce do `Processo` Go e um teste de deriva prova que o arquivo confere com o gerador e com o validador.
O Studio lê o DAG v5.3. A documentação e as leis do repositório apontam para o dialeto novo.

## 2. Itens do plano mestre

- A6.1 Novo template v5 (o nome não cita 5.2) e atualização do `docs/dags/README.md`, que ainda cita v1.
- A6.2 `DerivarStudio` lê o dialeto v5.3.
- A6.3 Lei curta no `AGENTS.md` (teto 24000 B) e atualização da skill `legoloop-fabricar` e de `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`.
- I3 Os templates sem `schema_version` (LEGOPRESS, VIDEOREA, ROUTE_LEGOPRESS, PIECE_LOOP) passam a declarar o campo.
- I4 Teste de deriva: o template v5 confere com o gerador Go e com `v5.Validar`.

## 3. Achados verificados no código

- F1 `docs/templates` não tem template v5. Os DAGs são `TEMPLATE_DAG.json`, `_LEGOPRESS` e `_VIDEOREA`. `templates.go` embute cada um por `go:embed`.
- F2 `DerivarStudio(dagJSON, agora)` (`internal/processo/paridade_studio.go:19`) lê `dag.DAG` legado. Com DAG v5 devolve documento sem nós úteis.
- F3 `studiodoc.Processo.Nodes` é `[]dag.Node` (`internal/studiodoc/types.go:38`). O nó v5 não tem esse formato.
- F4 `internal/cli/validate_studio.go` e `internal/processo/projecoes.go:87` chamam `DerivarStudio` e `ParidadeStudio`.
- F5 `docs/templates/README.md:187` e `docs/dags/README.md:5` citam `dag.v1.json`.
- F6 `AGENTS.md` tem 3045 B (teto 24000 B). Não cita v5 nem `--dialeto`.
- F7 `TEMPLATE_ROUTE.json` não mostra a ROUTE v3 que a Fase 3 passou a emitir.

## 4. Decisões abertas (cada uma com sugestão)

- P1 Nome do template: sugestão `TEMPLATE_DAG_V5.json`. O plano mestre diz `TEMPLATE_DAG_V5_2.json`, mas nenhum arquivo novo cita 5.2.
- P2 Origem do template: sugestão gerar com `processo.GerarDAGV5` a partir de um `Processo` de exemplo com 4 etapas (uma `human_in_the_loop`, `trigger` manual). Um teste grava e confere o arquivo (`GRAVAR_BASELINE=1`), como nos baselines.
- P3 Studio: sugestão função nova `DerivarStudioV5` que mapeia o nó v5 para `dag.Node` por `execution_type` (agentic_cluster → skill, deterministic → script, human_in_the_loop → stop_gate). `DerivarStudio` não muda. `ParidadeStudio` ganha a variante v5.
- P4 Despacho: sugestão escolher o dialeto pela versão major do DAG (como o `loadDAG` da Fase 4). Sem v5, a saída não muda um byte.
- P5 Variantes v5 de LEGOPRESS e VIDEOREA: sugestão adiar para o Plano B (migração dos legados). Nesta fase só recebem `schema_version` (I3) e uma nota apontando o template novo.
- P6 ROUTE v3: sugestão acrescentar `TEMPLATE_ROUTE_V3.json` gerado por `routedag.ConverterV5` com teste de deriva. Os templates ROUTE atuais ficam intactos, com nota.
- P7 Docs e leis: sugestão 3 linhas no `AGENTS.md` (dialeto v5, flag `--dialeto`, ponteiro para o template), atualizar a skill e o PIPELINE_CRIACAO, e conferir com `tools/skillgate` e o teto de 24000 B.
- P8 Ciclo: sugestão um ciclo único, baseline primeiro, depois A6.1, A6.2, I3, A6.3, com gate humano só no último ticket.

## 5. Fora do escopo

- Virar o padrão do `fabricar` para v5 (Fase 7).
- Variantes v5 de LEGOPRESS e VIDEOREA e a migração dos legados (Plano B).
- Alterar `dag.Parse`, `internal/dag/v2.go`, `internal/dag/v5`, o runner ou o gerador de DAG v5.
- Templates que não são DAG (`PIECE_GATE`, `PIECE_MCP`, `TRIAGEM`, `ANTICORPOS`, `MEMORIA_EXECUCAO`, sexteto `.md`).

## 6. Riscos

- Mudar template existente quebra teste em `docs/templates`: rodar `go test ./docs/templates/...` e `internal/studio` como regressão.
- `DerivarStudioV5` perde informação do nó v5: declarar no REPORT o que o Studio não mostra.
- `AGENTS.md` crescer acima do teto: conferir o tamanho em bytes no ticket de docs.
- Testes lentos: rodar em lotes de pacotes.

## 7. Próximo passo

Após o Stop-Gate 01: gerar SPEC, TICKETS, PLAN, ROUTE e DAG da Fase 6 com `legoloop fabricar plano`, como na Fase 5.
