---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-7
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-plano-b-ciclo-6]
covers: [baselines-sem-artefato-de-plano, swap-em-lote-por-onda, prova-funcional-do-skill-dossie-pdf]
---

# INTENT: Plano B, ciclo 7 (fechar as pendências do ciclo 6)

> Data: 2026-12-11
> Status: APPROVED (o usuário respondeu "1" e aceitou P1 a P9 como sugeridas)
> Origem: o REPORT do ciclo 6 registrou uma fragilidade e uma melhoria. O usuário ordenou que nada fique para trás.

## 1. Objetivo

- Os baselines B1, B2 e B3 deixam de depender do DAG que `fabricar plano` gera para cada ciclo.
- O swap de um grupo de Processos vira um comando só, com recusa total se algum falhar.
- O skill `legoloop-dossie-pdf` ganha prova de execução depois da troca de termos feita no ciclo 6.

## 2. Fatos medidos

- F1 `caminhosLegados` em `internal/migrar/baseline_b1_test.go:19` inclui todo `docs/dags/*.json`. Isso pega os DAGs gerados dos ciclos 2 a 6.
- F2 O diff da regravação do B3 no ciclo 6 acrescentou o hash de `docs/dags/2026-12-10_DAG_adequacao-dag-v5-plano-b-ciclo-6.json`. Regerar esse DAG reprova B1, B2 e B3.
- F3 `bin/legoloop.exe migrar-v5` troca um slug por vez (`cmd/legoloop/migrar_v5.go:89`, `trocarUmProcesso`). O ciclo 6 usou um laço de shell para 52 slugs.
- F4 O seletor de onda já existe em `internal/migrar/v5_ondas.go` (`SelecionarOndaUm`, `SelecionarOndaDois`, `SelecionarOndaTres`). O comando `onda` só grava, não troca.
- F5 No ciclo 6, os scripts `gerar_dossie.py` e `verificar_dossie.py` só passaram por `py_compile`. Ninguém rodou o gerador com a chave `etapas`.

## 3. Decisões abertas (cada uma com sugestão)

- P1 Baselines: sugestão excluir de B1, B2 e B3 os arquivos `docs/dags/*_DAG_adequacao-dag-v5-plano-b-ciclo-*.json`. Motivo: são saída do `fabricar plano`, não legado de Processo. Alternativa: manter e regravar a cada ciclo.
- P2 Como provar P1: sugestão teste vermelho primeiro. O teste regera um DAG de ciclo em cópia temporária e exige que B1, B2 e B3 continuem verdes. Depois a regravação dos três baselines, com o diff completo mostrado antes. O diff só remove linhas.
- P3 Swap em lote: sugestão estender `migrar-v5 onda <0|1|2|3>` com `--swap` e `--reverter`. Reaproveita `SwapV5` e `ReverterV5`, sem mexer em `internal/migrar/migrar.go`.
- P4 Regra do lote: sugestão tudo ou nada. Se um slug recusar, o comando reverte os já trocados na mesma execução e sai com código 1. Processo já trocado conta como "já feito" e não reprova. Motivo: o ciclo 6 mostrou que lote parcial custa diagnóstico.
- P5 Teste do lote: sugestão teste vermelho primeiro, em cópia temporária do acervo (`montarPasta`). Casos: troca tudo, repete sem erro, falha no meio e reverte, `--reverter` devolve os bytes. Funções de até 35 linhas.
- P6 Acervo real: sugestão não tocar `processos/`. O acervo já está todo trocado. O comando novo só roda em cópia.
- P7 Skill `legoloop-dossie-pdf`: sugestão rodar `gerar_dossie.py` e `verificar_dossie.py` com o modelo `prosa.exemplo-dag-v3.json` e o DAG do próprio Processo. A saída vai para o scratchpad, nunca para o repositório. Se a dependência Python faltar, registrar e propor a instalação antes de seguir.
- P8 Aceite do P7: sugestão exit 0 nos dois scripts e o PDF com as 5 Etapas. Se falhar, corrigir o skill no mesmo ciclo.
- P9 Gates humanos: sugestão dois. Depois do teste vermelho do P5 e dos baselines (antes de tocar o código de produção) e no fim do ciclo.

## 4. Fora do escopo

- Trocar ou reverter Processos do acervo real.
- Mudar o formato v5 ou o `dag.Parse`.
- Commit e push (só se o usuário pedir).

## 5. Critérios de aceite

- AC-1 Regerar o DAG de um ciclo não reprova B1, B2 nem B3.
- AC-2 `migrar-v5 onda <n> --swap` troca o grupo, e `--reverter` devolve os bytes, em cópia temporária.
- AC-3 Falha no meio do lote deixa a cópia como estava (tudo ou nada).
- AC-4 Os dois scripts do skill rodam com exit 0 sobre o exemplo.
- AC-5 Os 102 pacotes passam. `espinha verificar` sai com 0 linhas. `git status` mostra só os arquivos do ciclo.
