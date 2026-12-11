---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-12
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-12]
covers: [AC-F01.1, AC-F02.1, AC-F03.1, AC-F04.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 12 (etapa final de PDF no `legoloop-ciclo` e no `legoloop-fabricar`)

> Status: APPROVED em 2026-12-11 por autorização geral do usuário (execução sem interrupção).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-12.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-12.md)
> Consome: INTENT APPROVED (P1 a P7) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 12

## 1. Regras fixas

- O oráculo v5.3, o oráculo v5.4 e os hashes deles não mudam.
- Fora de `legoloop-ciclo` e `legoloop-fabricar`, os arquivos de `processos/` ficam com o mesmo hash.
- `legoloop-legopress` e `docs/books` não mudam. O PDF substitui só o planejamento de `manual` e `livro` no fabricar.
- Sem commit e sem push.

## 2. Decisões

- D1 `LintersDoNoV5` (`internal/processo/v5_gerar.go`) escolhe o linter pelo gate do nó: gate que cita `.pdf` recebe `verificar_dossie`, os demais recebem `taxlinter`.
- D2 `legoloop-fabricar` ganha a etapa `n08_dossie_pdf` (agêntica, peça `legoloop-dossie-pdf`, depende de `n07_projecao_cofre`).
- D3 `legoloop-ciclo` ganha o nó final `dossie_pdf` (mesma peça), depois de `planejamento`.
- D4 `camada4.go` e `auditoria.go` deixam de planejar `manual` e `livro`. O fabricar passa de 18 para 16 arquivos.
- D5 A migração dos dois Processos segue a cadeia `--reverter`, `--gravar --regravar`, `--swap`. Os `triagem.json` passam a cobrir o nó novo.
- D6 Os baselines B1, B2 e B3 de `internal/migrar/testdata` trocam só as linhas dos dois Processos. As contagens das ondas passam a 31 (onda 1) e 9 (onda 2), porque o fabricar tem 8 nós.

## 3. Critérios de aceite

- AC-F01.1 A regra de linter por artefato existe e todo id escolhido está no cadastro (`TestLinterPorArtefatoDoDossie`, `TestEscolhaDeLinterNoCadastro`).
- AC-F02.1 `legoloop-fabricar` e `legoloop-ciclo` têm a etapa final de PDF com `verificar_dossie` e passam no validador Go e no Python 5.4.
- AC-F03.1 O fabricar não planeja `manual` e `livro`, e os testes de `internal/fabricar`, `internal/cli` e `internal/studio` refletem isso.
- AC-F04.1 `legoloop dag linters --auditar` dá 0 lacunas e os hashes de `processos/` fora dos dois Processos batem.
- AC-NF.1 `go test -count=1 ./...` verde em grupos. `funclen` exit 0, `go vet` limpo, `gofmt` limpo e `espinha verificar` com 0 linhas.

## 4. Tickets previstos

- TICK-01.1 Regra de linter por artefato e testes (D1).
- TICK-02.1 Etapas de PDF no fabricar e no ciclo, e migração dos dois Processos (D2, D3, D5).
- TICK-03.1 Fabricar sem `manual` e `livro` (D4).
- TICK-04.1 Baselines e contagens das ondas (D6).
- TICK-05.1 Prova final (AC-F04.1 e AC-NF.1).
- TICK-06.1 REPORT.
