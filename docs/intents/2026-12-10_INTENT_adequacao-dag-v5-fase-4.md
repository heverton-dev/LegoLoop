---
id: INTENT-adequacao-dag-v5-fase-4
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-3]
covers: [D2, D6]
---

# INTENT: adequação ao DAG v5.3, Fase 4 (fábrica e fechamento)

> Data: 2026-12-10
> Status: APPROVED (Stop-Gate 01: o usuário respondeu "1" e aceitou as sugestões P1 a P6).
> Origem: REPORT mestre `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seção 8, Fase 4) e REPORT da Fase 3 (`docs/reports/2026-12-10_REPORT_adequacao-dag-v5-fase-3.md`).
> Base: commit `a7f55a6b` (Fase 3 concluída, 22/22 tickets).

## 1. Objetivo

A fábrica (`legoloop fabricar`) e o fechamento (`legoloop fechar`) passam a produzir e a conferir o DAG v5.3 pelo caminho oficial, com a ROUTE v3 da Fase 3.
O dialeto legado continua o padrão até a Fase 7.

## 2. Itens do plano mestre

- A4.1 `fabricar`: flag `--dialeto` (padrão `legado`). Com `v5`, a fábrica usa a ROUTE v3 e `routedag.ConverterV5`.
- A4.2 `fechar`: a etapa 4 valida o DAG com o validador v5 quando o DAG declara major 5. A paridade Skill×DAG resolve por `id` ou `legacy_id`.
- A4.3 `exigirTriagem` e `triagem.Conferir` resolvem por alias (`legacy_id`).
- Aceite: `legoloop fabricar --dry-run --dialeto v5` e `legoloop fechar` passam num processo de teste.

## 3. Achados verificados no código

- F1. `fabricar plano` chama `routedag.Converter` e depois `dag.Parse` (`internal/cli/fabricar_plano.go:164` e `:171`). `dag.Parse` não aceita major 5 (`internal/dag/parse.go` fica intocado desde a Fase 1). Um DAG v5 gravado por esse caminho seria recusado.
- F2. `fabricar plano` gera a ROUTE por `plangen.Render` sem a opção `ComV5` (`fabricar_plano.go:~88`). A ROUTE v3 só existe hoje via `processo.GerarCadeiaV5` (API Go).
- F3. `cmdValidate` usa `loadDAG` → `dag.Parse` (`internal/cli/commands.go:139-144`). Não há despacho por major para `internal/dag/v5`. O comando `legoloop dag-v5` (`internal/cli/dag_v5.go`) grava o `.v5.json` ao lado e não valida por `validate`.
- F4. `exigirTriagem` só roda para os nomes `dag.json` e `pipeline.dag.json` e lê `p.Nodes[].ID` (`commands.go:149-158`). O DAG v5 tem `id` novo (`nNN_slug`) e `legacy_id`; a triagem existente chaveia por ID legado.
- F5. `fechar` etapa 4 é `fecharDAG` (`internal/fechar/fechar.go:87-88`) e compara SHA-256 entre `docs/dags` e a pasta de processos (`ErrDAGDivergente`). O nome `.v5.json` não entra nessa comparação.
- F6. A paridade Skill×DAG lê nós por `carregarNosParidade` (`internal/fechar/paridade_skill_dag.go:80`) com IDs do DAG legado.

## 4. Decisões abertas (cada uma com sugestão)

- P1. Como o `fabricar` grava o DAG v5 sem `dag.Parse`? Sugestão: com `--dialeto v5`, o fabricar valida com `v5.Validar` (e não `dag.Parse`) e grava `<data>_DAG_<NOME>.v5.json` ao lado do legado. O legado continua sendo gravado, porque o `legoloop validate` e o runner só leem o legado.
- P2. A ROUTE passa a ser v3 quando o dialeto é v5? Sugestão: sim. `executarFabricarPlano` passa `plangen.ComV5` e os Tickets ganham o campo `V5` a partir do `Processo`. Sem `Processo` (caminho com Tickets livres), `--dialeto v5` recusa com erro claro, sem mistura (`ErrV5Misto`).
- P3. `legoloop validate` aceita `.v5.json`? Sugestão: sim, por despacho no nome e no campo `version` major 5, chamando `v5.Validar`. `dag.Parse` não muda.
- P4. Triagem por alias. Sugestão: `triagem.Conferir` aceita `id` ou `legacy_id` de cada nó v5. Sem renomear estado existente.
- P5. `fechar` etapa 4. Sugestão: se existir `*.v5.json` do processo, validar com `v5.Validar` e exigir que `legacy_id` cubra todos os nós do DAG legado. Sem `.v5.json`, o comportamento atual não muda.
- P6. Escopo de `--dialeto`. Sugestão: `fabricar plano` e `fabricar` (camada 4) ganham a flag; o padrão fica `legado`. A virada do padrão é a Fase 7.

## 5. Fora do escopo

- Runtime (Fase 5), Studio e templates (Fase 6), virada do padrão (Fase 7) e migração dos legados (Plano B).
- Alterar `dag.Parse`, `internal/dag/v2.go` ou `internal/dag/v5`.
- LLM no caminho v5: o `plangen.Generate` segue sem contrato.

## 6. Riscos

- Regressão no legado: mitigar com a suíte atual (`./internal/cli/`, `./internal/fechar/`, `./internal/fabricar/`) e baselines de saída sem `--dialeto`.
- Dois arquivos de DAG por processo: mitigar com o teste de paridade `ConverterV5(ROUTE v3) == GerarDAGV5(p)` da Fase 3.
- Testes lentos: `internal/cli` leva cerca de 94 s e `tools/release` cerca de 85 s; rodar em lotes.

## 7. Próximo passo

Após o Stop-Gate 01: gerar SPEC, TICKETS, PLAN, ROUTE e DAG da Fase 4 com `legoloop fabricar plano`, como na Fase 3.
