# REPORT: adequação ao DAG v5 (Plano B), ciclo 7

Data: 2026-12-11. Intenção e SPEC: `docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-7.md` e `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-7.md`.

## Resultado

- Item A (baselines): B1, B2 e B3 ignoram os DAGs que `fabricar plano` gera por ciclo. Cada arquivo perdeu 6 linhas (os DAGs de plano dos ciclos 1 a 6). `git diff --stat -- internal/migrar/testdata` mostra 18 remoções e 0 inclusões.
- Item B (swap em lote): `migrar-v5 onda <0|1|2|3> --swap` e `--reverter` trocam a onda inteira, tudo ou nada. Se um Processo falha, o lote desfaz os já trocados em ordem inversa e sai com código 1.
- Item C (skill `legoloop-dossie-pdf`): o gerador e o verificador rodaram de verdade sobre um DAG real. Houve um achado, descrito abaixo.
- Código de produção intacto: `git diff --exit-code -- internal/runtimev5 internal/migrar/migrar.go` sai com 0.
- `go vet`, `gofmt -l` e `go build ./...` saem limpos para `internal/migrar` e `cmd/legoloop`.
- `bin/legoloop.exe espinha verificar` sai com 0 linhas.

## Código novo

- `internal/migrar/v5_swap_lote.go`: `SwapLoteV5`, `ReverterLoteV5`, `ResultadoLoteV5` (`Feitos`, `JaFeitos`, `Revertidos`).
- `internal/migrar/v5_swap_lote_test.go`: 5 testes (troca tudo, repetição sem falha, falha no meio reverte tudo, reverter devolve os bytes, reverter de quem já está no legado).
- `cmd/legoloop/migrar_v5_onda.go`: flags `--swap` e `--reverter`, exclusivas entre si e com `--gravar`; saída JSON com `onda`, `total`, `feitos`, `ja_feitos`, `revertidos`, `falhas`; código 0, 1 ou 2.
- `cmd/legoloop/migrar_v5_onda_swap_test.go`: 3 testes (troca e reverter por onda, falha não troca nada, modos exclusivos). Todos rodam em cópia temporária.
- `internal/migrar/baseline_plano_test.go` e `semDagDePlano` em `baseline_b1_test.go`: 2 testes novos garantem que nenhum DAG de plano entra nos baselines.

## Prova do skill (item C)

- Comando: `python -I skills/legoloop-dossie-pdf/scripts/gerar_dossie.py` sobre o DAG legado de `legoloop-conexao-artes` (em `.legoloop-bak/`), com prosa mínima de 9 nós escrita para a prova.
- Resultado: PDF de 11 páginas, 9 nós, 361083 bytes. O verificador interno e o `verificar_dossie.py` separado saíram com 0.
- Saída só no scratchpad: `C:/Users/trcnologia/AppData/Local/Temp/claude/c--Users-trcnologia-Desktop-LegoLoop/6006bf89-2228-4d8e-bd8f-a5e0ed36f30f/scratchpad/dossie-c7/saida.pdf`.
- Achado: o gerador não lê o DAG v5. No v5, `clusters` é um mapa. O gerador itera como lista em `gerar_dossie.py:514-515` e falha com `'str' object has no attribute 'get'`. O mesmo vale para `ir.contract_registry` e para os campos de nó (`type`, `cluster_policy`, `ir_contract`, `context_out`).
- O modelo `prosa.exemplo-dag-v3.json` cobre 23 nós (`n00_intake` a `n19_retrospective`). Nenhum DAG do repositório tem esses ids. Por isso escrevi uma prosa própria.
- Por D10 da SPEC, o achado vira decisão do usuário no gate. Não editei o skill neste ciclo.

## Achados externos ao ciclo

- Dois arquivos novos, sem commit, não foram criados por este ciclo: `docs/dags/2026-12-11_PROPOSTA_DAG_video-tutorial-*.json` e `docs/dags/2026-12-11_PROSA_video-tutorial-*.json`. Datam de 07:54. Também surgiram `docs/reports/2026-12-11_DOSSIE_video-tutorial-*.pdf` e `docs/reports/dados/`.
- Esses dois JSON reprovam `TestDAGsDoRepositorioValidam` (`internal/dag`) e `TestDAGsDeDocsValidam` (`tools/route2dag`). A PROPOSTA usa `dag_id` e a PROSA usa `titulo`, campos que `dag.Ler` recusa. Os outros 100 pacotes passam.
- `processos/legoloop-dossie-pdf/anticorpos.json` e `ANTICORPOS.md` mudaram às 08:02 (anticorpo `AC-DOSSIE-001`). Outra sessão gravou o arquivo. Os outros 598 hashes de `processos/` seguem iguais aos de antes do ciclo. O anticorpo confirma o achado do gerador: o `gerar_dossie.py` exige `clusters` em lista.
- Não movi nem apaguei nenhum desses arquivos.
- `go run ./tools/funclen` lista 4 funções acima de 35 linhas, todas em `internal/studioapps` (`AdaptarSpecProcesso`, `montarStudioAppJSON`, `Iniciar`, `obterDadosReversa`). `git diff HEAD -- internal/studioapps` está vazio: já existiam antes do ciclo.

## Desvios

1. O arquivo `hashes-processos.c7.antes.txt` não tem ordem fixa. A comparação usou `sort` nos dois lados.
2. O teste do comando usa três Processos válidos em cópia temporária, porque os fixtures antigos das ondas não têm `command` no nó de script.

## Sugestões

1. Ensinar o `gerar_dossie.py` a ler o v5 (converter para legado com a mesma regra de `dagbruto.DoLegado` ou ler os campos v5 direto). Sem isso, o skill só funciona com o legado do backup.
2. Mover a PROPOSTA e a PROSA de `docs/dags/` para outra pasta, ou ensinar os dois testes a ignorar esses nomes. Hoje 2 testes ficam vermelhos por causa deles.
3. Abrir um ciclo curto para as 4 funções longas de `internal/studioapps`.
4. Trocar o modelo de prosa por um que case com os DAGs reais do repositório.
