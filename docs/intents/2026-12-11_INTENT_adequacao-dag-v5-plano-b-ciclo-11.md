---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-11
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-10]
covers: [migracao-do-acervo-5-3-para-5-4]
---

# INTENT: Plano B, ciclo 11 (migrar o acervo do DAG 5.3 para 5.4)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11 por autorização geral do usuário ("seguir com todos os ciclos sem interrupção, só chamar quando precisar de intervenção humana"). Não houve leitura item a item.
> Origem: o REPORT do ciclo 10 sugeriu este ciclo. A auditoria `legoloop dag linters --auditar` lista 118 nós agênticos sem linter em 26 Processos.

## 1. Por que este ciclo vem antes do PDF

- A direção D3 do ciclo 10 pede que `legoloop-ciclo` e `fabricar` terminem com uma etapa de PDF, e a D5 pede que essa etapa seja agêntica com o `verificar_dossie.py` como linter.
- Um nó agêntico só declara linter na versão 5.4. Os DAGs desses dois Processos estão em 5.3.0.
- Por isso a migração do acervo para 5.4 passa a ser o ciclo 11, e o PDF final passa a ser o ciclo 12. A ordem dos dois mudou em relação à sugestão do ciclo 10.

## 2. Fatos medidos

- F1 O acervo tem 53 DAGs v5.3.0 em `processos/*/` (arquivo do DAG do Processo). Em 26 deles há 118 nós agênticos (`legoloop dag linters --auditar`).
- F2 `internal/migrar` já tem a máquina de migração: `MontarDocumentoV5`, `RegravarV5`, `SwapLoteV5` e o comando `legoloop migrar-v5` (`cmd/legoloop/migrar_v5.go`). `RegravarV5` troca o v5 antigo e guarda o original em `.legoloop-bak`.
- F3 `MontarEntradaV5` não preenche `EntradaV5.VersaoDag`, por isso a migração grava 5.3.0 (ciclo 10, `internal/processo/v5_gerar.go`).
- F4 Os testes `TestOnda*V5` (`internal/migrar/onda_real_test.go`) exigem que o arquivo gravado seja igual ao do montador byte a byte e que o oráculo Python 5.3 aprove. Ao subir a versão do montador, esses testes passam a cobrar o acervo em 5.4 e o oráculo 5.4.
- F5 `processos/` tem 600 arquivos com hash gravado antes do ciclo 10 (`hashes-processos.c10.antes.txt` no scratchpad). Este ciclo muda os DAGs de propósito; os outros arquivos ficam iguais.

## 3. Decisões (automáticas, dentro da autorização geral)

- P1 Escopo: migrar os 53 DAGs, não só os 26 com nó agêntico. Todo o acervo fica na mesma versão, e o validador não precisa de regra mista.
- P2 Linter de cada nó agêntico: `taxlinter`, o mesmo padrão do gerador. Escolher o linter por tipo de artefato fica para o ciclo 13. Não invento linter fora do cadastro.
- P3 Caminho: `MontarEntradaV5` passa a gravar `VersaoDag` 5.4.0; `legoloop migrar-v5 <slug> --gravar --regravar` troca o DAG de cada Processo. O backup do DAG 5.3 fica em `.legoloop-bak`, para `--reverter` funcionar.
- P4 Antes de tocar `processos/`, ensaio numa cópia no scratchpad com 1 Processo e depois com os 53 DAGs v5. Só depois aplico no acervo real.
- P5 Prova: `legoloop dag linters --auditar` sai com 0 lacunas e `TestOnda*V5` passam com o oráculo 5.4.

## 4. Fora do escopo

- A etapa de PDF (ciclo 12) e a ligação do runtime ao runner (ciclo 13).
- Mudar `ids.v5.json`, `triagem.json`, `anticorpos.json` e `memoria_execucao.json`.
- Commit e push (só se o usuário pedir).

## 5. Critérios de aceite

- AC-1 Os 53 DAGs do acervo têm `version` 5.4.0 e passam em `v5.Validar` e no oráculo Python 5.4.
- AC-2 `legoloop dag linters --auditar` dá 0 lacunas.
- AC-3 Os arquivos de `processos/` fora dos DAGs ficam idênticos (hash).
- AC-4 O backup de cada DAG 5.3 existe e `--reverter` volta o hash original num Processo de ensaio.
- AC-5 `go test -count=1 ./...` passa em grupos; funclen, vet, gofmt e espinha limpos.
