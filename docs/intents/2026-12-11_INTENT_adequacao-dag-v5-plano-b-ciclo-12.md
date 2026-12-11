---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-12
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-11]
covers: [etapa-final-de-pdf-no-ciclo-e-no-fabricar]
---

# INTENT: Plano B, ciclo 12 (etapa final de PDF no `legoloop-ciclo` e no `legoloop-fabricar`)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 por autorização geral do usuário (execução sem interrupção). As direções D3, D4 e D5 vêm do INTENT do ciclo 10, seção 3.1, aprovada pelo usuário.
> Origem: o REPORT do ciclo 11 deixou o acervo em 5.4.0, com 0 lacunas de linter. Agora os dois Processos terminam com o dossiê em PDF.

## 1. Direções do usuário que este ciclo cumpre

- D3 `legoloop-ciclo` e `fabricar` terminam com o PDF da skill `legoloop-dossie-pdf`.
- D4 O PDF substitui o manual e o livro que `internal/fabricar/camada4.go:190-191` planeja. A skill `legoloop-legopress` e a pasta `docs/books` não mudam sem ordem expressa.
- D5 A etapa do PDF é agêntica e o `verificar_dossie.py` é o primeiro linter dela.

## 2. Fatos medidos

- F1 O cadastro de linters já tem `verificar_dossie` (`internal/dag/v5/linters.go`, comando `python -I skills/legoloop-dossie-pdf/scripts/verificar_dossie.py`) e o Python do oráculo 5.4 tem o mesmo id.
- F2 `declararLintersV5` (`internal/processo/v5_gerar.go:80`) grava sempre `taxlinter`. Nenhuma etapa escolhe o linter.
- F3 `Etapa` (`internal/processo/processo.go:47`) e `NoEntradaV5` (`internal/processo/v5_montar.go:13`) não têm campo de linter, mas `NoEntradaV5.Gate` já traz o gate do nó, que cita o arquivo entregue.
- F4 `camada4.go:190-191` e `auditoria.go:599-600` planejam os arquivos `manual` e `livro`. Nenhum teste fora de `internal/processo` lê esses dois tipos pelo nome.
- F5 `processos/legoloop-fabricar.processo.json` tem 7 etapas, a última é `n07_projecao_cofre`. O DAG v5 dele está em `processos/legoloop-fabricar/`.
- F6 `legoloop-ciclo` tem 3 nós `subprocesso` (concepcao, especificacao, planejamento) e não tem arquivo `.processo.json`. A fonte dele é o DAG legado em `.legoloop-bak/`.
- F7 A skill do PDF exige prosa escrita por agente, Python 3.12 ou maior, PyMuPDF e Chrome headless. O Go não gera esse PDF.

## 3. Decisões (automáticas, dentro da autorização geral)

- P1 O artefato do nó escolhe o linter do nó agêntico: o gate que cita um arquivo `.pdf` recebe `verificar_dossie`; todo outro nó mantém `taxlinter`. A regra fica em `LintersDoNoV5` (`internal/processo/v5_gerar.go`) e vale para o gerador e para a migração, porque os dois usam `declararLintersV5`. Não mudo o modelo `Etapa` nem o formato `.processo.json`. A escolha pela peça falhou: o nó `n01_prosa` do Processo `legoloop-dossie-pdf` usa a mesma skill e ainda não tem PDF. Isso antecipa a escolha de linter por tipo de artefato do ciclo 13; o ciclo 13 fica só com a ligação ao executor.
- P2 Um teste prova que todo id escolhido existe no cadastro `v5.Linters()`.
- P3 `legoloop-fabricar` ganha a etapa `n08_dossie_pdf`: execução agêntica, peça `legoloop-dossie-pdf`, depende de `n07_projecao_cofre`, linter `verificar_dossie`. O PDF narra o Processo que o fabricar acabou de gravar.
- P4 `legoloop-ciclo` ganha o nó final `dossie_pdf` (mesma skill, mesmo linter), depois de `planejamento`.
- P5 O fabricar deixa de planejar os arquivos `manual` e `livro` (`camada4.go` e `auditoria.go`). As projeções `pr.Manual` e `pr.Livro` continuam no código de `internal/processo`; só o planejamento de gravar deixa de usar. `docs/books` e `legopress` ficam como estão.
- P6 A aprovação humana do PDF fica no nó `n03_aprovacao` da skill. Não crio gate novo no Processo.
- P7 Ensaio em cópia no scratchpad antes de tocar `processos/`, como no ciclo 11. A cadeia por Processo é `--reverter`, `--gravar --regravar`, `--swap`.

## 4. Fora do escopo

- Ligar `ExecutarLinters` ao executor de DAG (ciclo 13).
- Mudar `legoloop-legopress`, `docs/books` e os 4 arquivos do oráculo 5.4.
- Gerar o PDF de verdade: precisa de agente, Chrome e PyMuPDF. A prova deste ciclo cobre o DAG, o gerador e o cadastro, não o PDF final.
- Commit e push.

## 5. Critérios de aceite

- AC-1 A regra de linter por artefato existe, o gerador e a migração a usam e todo id escolhido está no cadastro. Os baselines antigos não mudam.
- AC-2 `legoloop-fabricar` e `legoloop-ciclo` têm a etapa final de PDF agêntica com `verificar_dossie` e passam no validador Go e no Python 5.4.
- AC-3 O fabricar não planeja mais `manual` e `livro`, e os testes de `internal/fabricar` refletem isso.
- AC-4 `legoloop dag linters --auditar` continua com 0 lacunas. Fora dos 2 Processos, os hashes de `processos/` ficam iguais.
- AC-5 `go test -count=1 ./...` em grupos, funclen, vet, gofmt e espinha limpos.
