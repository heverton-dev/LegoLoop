---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-15
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-14]
covers: [porteiro-artefato-do-no]
---

# INTENT: Plano B, ciclo 15 (o porteiro lê o artefato do nó no DAG)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 pelo usuário ("aprovado" à recomendação do ciclo 15) e pela autorização permanente de seguir sem interrupção.
> Origem: o REPORT do ciclo 14 (seção 3) mostrou que `concluir` recebe os arquivos do linter por argumento manual.

## 1. Fatos medidos

- F1 Os DAGs de `processos/` já declaram o artefato de saída de cada nó em `runtime_binding.artifact_path`: 618 ocorrências nos DAGs do acervo (`grep -c` por arquivo, somado).
- F2 A migração trata esse campo como o artefato do nó (`internal/migrar/v5_cobertura.go:22`).
- F3 O caminho pode trazer variável, por exemplo `${PROSA}` no nó `n01_prosa` do `legoloop-dossie-pdf` e `docs/specs/${DATA}_SPEC_${TEMA}.md` em outros.
- F4 O `taxlinter` recusa arquivo ausente com código 2 e lê qualquer arquivo de texto.

## 2. Desvio da recomendação aprovada

- A recomendação pedia o campo novo `output_files` no nó (DAG 5.5 e oráculo novo).
- O campo seria cópia de `runtime_binding.artifact_path` (F1 e F2). O ciclo atinge o mesmo objetivo sem mudar schema, validador, gerador, oráculo ou baseline.
- Se o usuário quiser mesmo o campo 5.5, o ciclo 16 o acrescenta sobre esta base.

## 3. Decisões

- P1 Nenhum DAG, schema, oráculo ou baseline muda.
- P2 `concluir` sem argumentos posicionais usa o `runtime_binding.artifact_path` do nó como argumento dos linters. Argumentos posicionais continuam valendo e têm prioridade.
- P3 `--var NOME=valor` (repetível) troca `${NOME}` no caminho. Variável sem valor recusa o pedido com código 1 e não conta falha no disjuntor, porque é erro de uso.
- P4 O caminho resolvido precisa ser relativo e ficar dentro de `--raiz`. Caminho absoluto ou com `..` recusa o pedido.
- P5 Nó sem `artifact_path` roda os linters sem argumento, como hoje.
- P6 O estado de cada nó guarda o motivo do último bloqueio, e `status` o mostra.

## 4. Fora do escopo

- Campo `output_files`, DAG 5.5 e oráculo novo.
- Rodar nó determinístico ou chamar agente.
- Gancho no harness que obriga o uso do porteiro.
- Commit e push.

## 5. Critérios de aceite

- AC-1 `ArtefatoDoNo` resolve variáveis, recusa variável sem valor e recusa caminho absoluto ou com `..`.
- AC-2 `concluir` do `n01_prosa` do DAG real passa o artefato ao `taxlinter` só com `--var`: arquivo limpo libera, arquivo com termo proibido bloqueia.
- AC-3 `status` mostra o motivo do último bloqueio.
- AC-4 `go test -count=1 ./...` em grupos, `funclen`, `go vet`, `gofmt` e `espinha verificar` limpos.
