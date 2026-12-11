---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-8
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-7]
covers: [gerador-dossie-le-dag-v5, testes-ignoram-insumos-de-dossie]
---

# INTENT: Plano B, ciclo 8 (gerador de dossiê lê o v5 e testes verdes)

> Data: 2026-12-11
> Status: APPROVED (o usuário respondeu "1" e aceitou P1 a P9 como sugeridas)
> Origem: o REPORT do ciclo 7 registrou dois achados. O usuário autorizou o ciclo 8 para tratá-los.

## 1. Objetivo

- O skill `legoloop-dossie-pdf` passa a gerar e verificar o dossiê a partir de um DAG v5 real.
- Os testes `TestDAGsDoRepositorioValidam` e `TestDAGsDeDocsValidam` voltam a passar com os insumos de dossiê em `docs/dags/`.

## 2. Fatos medidos

- F1 O gerador falha com o DAG v5 em `skills/legoloop-dossie-pdf/scripts/gerar_dossie.py:514-515`: `clusters` é um mapa no v5 e o código itera como lista.
- F2 Chaves de topo do v5 (`processos/legoloop-conexao-artes`): `clusters`, `dag_id`, `ir_contract_registry`, `nodes`, `metadata` e outras. O gerador lê `ir.contract_registry`, `execution_strategy` e `compatibility`.
- F3 Chaves do nó v5: `cluster_id`, `execution_type`, `output_contracts`, `quality_gate`, `legacy_id`, `runtime_binding`. O gerador lê `type`, `cluster_policy`, `ir_contract`, `context_out` e `limits`.
- F4 Cada nó v5 guarda o nó legado inteiro em `runtime_binding.legacy_node` (`context_in`, `context_out`, `limits`, `routing`). A SPEC mede o que mais falta.
- F5 Os ids do v5 são renumerados. O nó `n01_entrevista` tem `legacy_id: n00_entrevista`.
- F6 A PROPOSTA `docs/dags/2026-12-11_PROPOSTA_DAG_video-tutorial-*.json` usa `clusters` em lista, `ir` e `execution_strategy`. É o formato que o gerador lê hoje. A PROSA é o `prosa.json` do skill.
- F7 `internal/dag/executor_repo_test.go` filtra só o sufixo `.v5.json` em `docs/dags/`. `tools/route2dag/route2dag_test.go` faz o mesmo no laço do `Glob`. Os dois recusam PROPOSTA e PROSA (`dag_id` e `titulo` são campos desconhecidos).
- F8 O anticorpo `AC-DOSSIE-001` do Processo `legoloop-dossie-pdf` exige `clusters` em lista e `required` nos contratos. O adaptador não pode quebrar essa regra para o formato antigo.

## 3. Decisões abertas (cada uma com sugestão)

- P1 Como ler o v5: sugestão um adaptador em Python dentro de `gerar_dossie.py`. Ele detecta o v5 por `ir_contract_registry` e `runtime_binding`, e monta o formato antigo. O skill continua autônomo com `python -I`. Alternativa: converter em Go (`dagbruto.DoLegado`) e passar o resultado ao script.
- P2 O verificador: sugestão o `verificar_dossie.py` usa o mesmo adaptador. Com `python -I` o script não importa arquivo vizinho. A SPEC escolhe entre carregar o arquivo por caminho e duplicar a função com um teste que compara as duas.
- P3 Ids da prosa: sugestão a prosa casa com o `id` v5. Se faltar nó, aceita o `legacy_id` e avisa na saída. Assim as prosas antigas continuam valendo.
- P4 Compatibilidade: sugestão o formato antigo segue aceito sem mudança. A regressão roda a PROPOSTA de `video-tutorial` e o legado de `legoloop-conexao-artes` (AC-DOSSIE-001 preservado).
- P5 Prova: sugestão teste vermelho primeiro, com unittest do adaptador (`python -I -m unittest`), mais uma execução completa sobre o DAG v5 real. O PDF vai só para o scratchpad.
- P6 Testes vermelhos: sugestão os dois testes ignoram nomes com `_PROPOSTA_DAG_` e `_PROSA_`, que são insumo de dossiê e não DAG executável. Não movo arquivo da outra sessão. Alternativa: mover os dois JSON para outra pasta, o que exige mudar o `SKILL.md`.
- P7 Prova do P6: sugestão um teste novo garante que o filtro não esconde DAG de verdade: um arquivo `*_DAG_*.json` inválido em `docs/dags/` ainda reprova.
- P8 As 4 funções longas de `internal/studioapps` (`go run ./tools/funclen`): sugestão ciclo 9. São de outro domínio e o ajuste tem risco próprio. O ciclo 8 não as toca.
- P9 Gates humanos: sugestão dois. Depois dos testes vermelhos do P5 e do P7 (antes do código de produção e do skill) e no fim do ciclo.

## 4. Fora do escopo

- Mudar o formato v5 ou `dag.Parse`.
- Trocar ou reverter Processos do acervo.
- Mover ou apagar arquivos da outra sessão.
- Commit e push (só se o usuário pedir).

## 5. Critérios de aceite

- AC-1 `gerar_dossie.py` e `verificar_dossie.py` saem com 0 sobre o DAG v5 de `legoloop-conexao-artes`.
- AC-2 Os mesmos scripts saem com 0 sobre a PROPOSTA de `video-tutorial` (formato antigo).
- AC-3 `go test ./internal/dag/ ./tools/route2dag/` passa e o teste do P7 reprova um DAG inválido em `docs/dags/`.
- AC-4 Os 102 pacotes passam. `espinha verificar` sai com 0 linhas.
- AC-5 `git status` mostra só os arquivos do ciclo. `processos/` não muda.
