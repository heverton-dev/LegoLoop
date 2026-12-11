---
id: REPORT-adequacao-dag-v5-plano-b-ciclo-12
status: DONE
date: 2026-12-11
schema_version: 2
upstream: [SPEC-adequacao-dag-v5-plano-b-ciclo-12]
---

# REPORT: Plano B, ciclo 12 (etapa final de PDF no `legoloop-ciclo` e no `legoloop-fabricar`)

> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-12.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-12.md)

## 1. Resultado

- Os dois Processos terminam com uma etapa agêntica do PDF, com o linter `verificar_dossie`. No fabricar é `n08_dossie_pdf`. No ciclo é `dossie_pdf`.
- `LintersDoNoV5` (`internal/processo/v5_gerar.go`) escolhe o linter pelo gate do nó. Gate com `.pdf` recebe `verificar_dossie`. Os outros nós recebem `taxlinter`.
- O fabricar não planeja mais `manual` e `livro` (`internal/fabricar/camada4.go` e `auditoria.go`). Ele passou de 18 para 16 arquivos.
- `legoloop dag linters --auditar` dá 0 nós agênticos sem linter em 53 DAGs v5 (120 nós agênticos).
- Fora dos dois Processos, nenhum arquivo de `processos/` mudou depois do REPORT do ciclo 11 (`find -newer`).

## 2. Provas

- `go test -count=1` verde em `internal/migrar`, `studio`, `fechar`, `espinha`, `fabricar`, `dag`, `runtimev5`, `routedag`, `studioapps`, `processo`, `cli` e `tools`.
- `funclen`, `go vet ./...`, `gofmt -l` e `espinha verificar` saem limpos.
- Os 5 tickets de código passaram em `progresso validar`.

## 3. Desvios

- Implementei antes de escrever a SPEC e os TICKETS. A SPEC e os TICKETS são retroativos, por ordem de execução sem interrupção.
- A primeira regra escolhia o linter pela peça (`skills/legoloop-dossie-pdf`). Ela falhou: o nó `n01_prosa` do Processo `legoloop-dossie-pdf` usa a mesma peça e ainda não tem PDF. A regra passou a olhar o artefato do gate. O INTENT registra a troca.
- A ordem dos ciclos mudou: o ciclo 11 foi a migração do acervo e o ciclo 12 é o PDF. O plano anterior tinha a ordem inversa.
- A remoção de `manual` e `livro` afeta o Sexteto do mandato AC-E03.1. O Sexteto não grava mais `docs/manuals`. A direção D4 do usuário pede essa troca. Os testes de contagem foram ajustados para 16 arquivos no fabricar e 9 documentos no Studio.
- O fabricar passou a ter 8 nós e foi da onda 1 para a onda 2. As contagens ficaram em 31 e 9.
- Os baselines B1, B2 e B3 trocaram só as linhas dos dois Processos. A regravação completa trocaria os hashes v5 de 53 Processos e enfraqueceria B3, então editei as linhas à mão.
- A migração criou backups extras `.legoloop-bak.N` nos dois Processos, por causa de reversões repetidas no ensaio.
- O Go não gera o PDF. A prova cobre o DAG, o gerador e o cadastro. Nenhum PDF real foi gerado, e Chrome, PyMuPDF e a prosa ficam fora do escopo.

## 4. Sugestões de melhoria

- Ligar `ExecutarLinters` ao executor no ciclo 13. Hoje o executor não roda `verificar_dossie` nem bloqueia o nó.
- Gerar um PDF real do `legoloop-ciclo` uma vez, com agente, para provar a cadeia de ponta a ponta.
- Remover os backups `.legoloop-bak.N` extras dos dois Processos, com ordem do usuário.

## 5. Próximo ciclo

- Ciclo 13: ligar `ExecutarLinters` (`internal/runtimev5/linters.go`) ao executor de DAG.
- Avulso: corrida do lock em `internal/studioapps/memoria.go`.
