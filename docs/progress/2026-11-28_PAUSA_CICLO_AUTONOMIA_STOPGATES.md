# PAUSA: Ciclo da Autonomia por graduação de Stop-Gates

Data: 2026-11-28. Motivo: o usuário ordenou corrigir os motores antes de continuar.

## Estado no momento da pausa
- Stop-Gate 01: APROVADO ("APROVO"). `docs/intents/2026-11-28_INTENT_APROVADA_AUTONOMIA_STOPGATES.md`.
- SPEC gerada e revisada: `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md`.
- Stop-Gate 02: aguardando a aprovação do usuário.
- Sessão da entrevista: `intv_1795885040202209700`.
- Origem: `docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md`.

## Problema que causou a pausa
- Os motores e as skills gravam artefatos sem data (`SPEC.md`, `PLAN.md`, `INTENT.md`, `ROUTE.json` e outros).
- O padrão correto é `YYYY-MM-DD_<TIPO>_<TEMA>.<ext>`.
- Regra gravada na memória: `feedback-artefatos-datados-sem-alias.md`.

## Como retomar
1. Terminar a correção dos motores (ticket de padronização de nomes).
2. Restaurar os 5 arquivos sem data que o ciclo sobrescreveu (`INTENT.md`, `ESPELHO_CANONICO.md`, `INTENT_APROVADA.md`, `INTERVIEW.md`, `SPEC.md`) a partir dos arquivos datados de "Elevar Etapas".
3. Voltar ao Stop-Gate 02 da SPEC acima.
4. Gerar PLAN, ROUTE e DAG com nomes datados (Stop-Gate 03).

## Atualização: correção dos motores (2026-11-28)
Feito, com teste Red antes e verde depois:
- `internal/artefato` (novo): `Datado` e `Derivar` garantem `YYYY-MM-DD_TIPO_TEMA.ext`.
- `internal/specgen`: a SPEC sai datada mesmo com INTENT sem data (`specLocation`).
- `internal/plangen`: PLAN e ROUTE saem datados mesmo com SPEC sem data (`newPathSet`).
- `internal/cli/fabricar_plano.go`: a limpeza não deriva mais nome sem data.
- `internal/gate`: gate novo `artefato_datado(pasta, tipo)`; alias sem data não vale.

Aberto, depende de decisão do usuário:
- Skills `legoloop-{ciclo,concepcao,especificacao,planejamento}` e DAGs em `processos/` (ciclo, concepcao, especificacao, planejamento, addy-osmani, lauren-tan, matt-pocock) ainda usam caminhos literais sem data em `artifact`, `gate`, `context_in` e `context_out`.
- `internal/cli` não compila por trabalho em andamento de "Elevar Etapas" (`diorama_roteiro.go:167`), então o binário não foi recompilado.

## Atualização 2: padronização concluída (2026-11-28)
- Runner: `internal/runner/artefatos_vars.go` expande `${DATA}` e `${TEMA}` em `artifact`, `sub_artifact`, `context_in` e `context_out`. Sem valor, o runner recusa o DAG.
- 9 DAGs em `processos/` (addy-osmani, ciclo, concepcao, especificacao, fabricar, lauren-tan, matt-pocock, mega-pipeline, planejamento) usam o nome datado com variáveis.
- 7 skills (addy-osmani, ciclo, concepcao, especificacao, lauren-tan, matt-pocock, planejamento) citam só o nome datado e não mandam mais criar alias.
- `internal/videorea/bundle_factory.go` grava governança com nome datado.
- Lei 19 no `AGENTS.md` e em `espinha/registro.json` (verificador `internal/artefato`).
- Removidos 6 arquivos sem data idênticos (sha256) a arquivos datados: `INTENT.md`, `ESPELHO_CANONICO.md`, `INTENT_APROVADA.md`, `INTERVIEW.md`, `SPEC.md`, `PLAN_APROVADO.md`.
- Binário `bin/legoloop.exe` recompilado.

Decisão aberta (arquivos da iniciativa "Elevar Etapas", sem cópia datada): `docs/plans/PLAN.md`, `docs/routes/ROUTE.json`, `docs/specs/SPEC_APROVADA.md` e `docs/dags/2026-11-28_DAG_ROUTE.json`.

## Retomada
SPEC datada `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md` aguarda o Stop-Gate 02. Depois: `legoloop fabricar plano --spec <SPEC datada> --tickets docs/plans/2026-11-28_TICKETS_AUTONOMIA_STOPGATES.json`.

## Encerramento do Ciclo (2026-11-28)
Stop-Gate 01, 02 e 03 aprovados pelo usuário. Aprovação do plano: `docs/plans/2026-11-28_PLAN_APROVADO_AUTONOMIA_STOPGATES.md`.
Próximo passo: executar os 7 tickets de `docs/plans/2026-11-28_TICKETS_AUTONOMIA_STOPGATES.json`, quando o usuário pedir.
Backlog de origem: `docs/backlog/BACKLOG_AUTONOMIA_STOPGATES.md`.
