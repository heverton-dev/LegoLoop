---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-7
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-7]
covers: [AC-F00.1, AC-F01.1, AC-F02.1, AC-F03.1, AC-F04.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 7 (fechar as pendências do ciclo 6)

> Status: APPROVED (o usuário aprovou a INTENT P1 a P9 com "1"; as decisões abaixo detalham as sugeridas)
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-7.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-7.md)
> Consome: INTENT APPROVED (P1 a P9) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 7

## 1. Regras do ciclo

1. Teste vermelho antes de todo código novo de produção.
2. `internal/migrar/migrar.go` e `internal/runtimev5` não mudam.
3. `processos/` não muda. O acervo já está trocado; o comando novo só roda em cópia temporária.
4. Qualquer regravação de baseline mostra o diff completo ao usuário.
5. Todo comando de shell usa `timeout` e `< /dev/null`. Edição só com `edit_file` ou `write_file`.
6. Funções com até 35 linhas. Sem os termos proibidos pelo taxlinter.

## 2. Decisões (cada uma com sugestão)

- D1 Padrão de exclusão: o nome do arquivo contém `_DAG_adequacao-dag-v5-plano-b-ciclo-`. Um único auxiliar de teste, `ehDagDePlano(caminho)`, serve a B1, B2 e B3. Motivo: os DAGs históricos reais de `docs/dags/` não têm esse trecho e continuam cobertos.
- D2 Prova do D1: um teste que lista os caminhos de B1, B2 e B3 e exige zero arquivo de plano. Vermelho primeiro. Depois um segundo teste regera o DAG de um ciclo em cópia e exige os três baselines verdes.
- D3 Regravação: `GRAVAR_BASELINE=1` regrava B1, B2 e B3. O diff esperado só remove linhas de `docs/dags/2026-12-10_DAG_adequacao-dag-v5-plano-b-ciclo-*.json`. Qualquer outra mudança reprova o ticket.
- D4 API do lote em `internal/migrar/v5_swap_lote.go`: `SwapLoteV5(dir string, slugs []string) (ResultadoLoteV5, error)` e `ReverterLoteV5(dir string, slugs []string) (ResultadoLoteV5, error)`. `ResultadoLoteV5` tem `Feitos`, `JaFeitos` e `Revertidos` (listas de slug).
- D5 Tudo ou nada: o lote troca em ordem. Se um slug falha, reverte os que este lote trocou, na ordem inversa, e devolve o erro com o slug. Se a reversão também falha, junta os erros com `errors.Join`.
- D6 Idempotência: slug já trocado (backup existe e v5 ao lado não existe) vai para `JaFeitos` e não reprova. No `ReverterLoteV5`, slug já no estado legado vai para `JaFeitos`.
- D7 Comando: `migrar-v5 onda <0|1|2|3> --swap` e `--reverter`, com `--dir`. Os dois são exclusivos entre si e com `--gravar`. Saída JSON com `onda`, `total`, `feitos`, `ja_feitos`, `falhas`. Código 0 em sucesso, 1 em falha, 2 em uso errado. Um único `rodarOndaSwap` novo em `cmd/legoloop/migrar_v5_onda.go`.
- D8 Teste do lote em `internal/migrar/v5_swap_lote_test.go`, em cópia temporária (`montarPasta`): troca tudo; repete sem erro; falha no meio (um slug sem v5) devolve a cópia como estava; `ReverterLoteV5` devolve os bytes. Teste do comando em `cmd/legoloop/migrar_v5_onda_swap_test.go`.
- D9 Prova do skill: com `gerar_dossie.py` e `verificar_dossie.py`, `PyMuPDF` (`fitz`) e o Chrome local. Entrada: o modelo `prosa.exemplo-dag-v3.json` e o DAG cujos nós ele cobre. Saída só no scratchpad. Cada chamada leva `timeout 170s`.
- D10 Risco do D9: depois do swap, o DAG do Processo é v5, e o gerador pode não ler esse formato. Se falhar, o ticket registra o erro exato, roda a prova com o legado em `.legoloop-bak/` e abre decisão ao usuário no gate final. Sugestão de correção: o gerador converter o v5 para o legado antes de ler. Nada fica sem tratamento.
- D11 Gates: depois do TICK-02.1 (testes vermelhos e baselines prontos, antes do código de produção) e depois do TICK-04.2 (final).

## 3. Critérios de aceite

- AC-F00.1 Hash de referência de `processos/` e dos baselines antes do ciclo.
- AC-F01.1 B1, B2 e B3 ignoram DAGs de plano; regerar um DAG de ciclo não reprova nenhum.
- AC-F02.1 Testes vermelhos do lote e do comando escritos antes do código.
- AC-F03.1 `SwapLoteV5` e `ReverterLoteV5` passam os testes do D8. `migrar-v5 onda <n> --swap` e `--reverter` passam o teste do comando.
- AC-F04.1 Os dois scripts do skill rodam com exit 0 sobre o exemplo, ou o ticket registra o erro, corrige o skill e repete.
- AC-NF.1 `go vet`, `gofmt -l` e `tools/funclen` limpos nos arquivos tocados. Os 102 pacotes passam. `espinha verificar` sai com 0 linhas.

## 4. Tickets previstos

- TICK-00.1 Hash de referência.
- TICK-01.1 Teste vermelho dos baselines (D2).
- TICK-01.2 Exclusão nos três baselines e regravação com diff (D1, D3).
- TICK-02.1 Testes vermelhos do lote (D8). Gate humano depois.
- TICK-02.2 `SwapLoteV5` e `ReverterLoteV5` (D4 a D6).
- TICK-02.3 Comando `onda --swap` e `--reverter` com teste (D7).
- TICK-03.1 Prova funcional do skill (D9, D10).
- TICK-04.1 vet, gofmt, funclen, build e os 102 pacotes.
- TICK-04.2 REPORT e produção intacta. Gate final.
