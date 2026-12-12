# AGENTS.md — Leis do LegoLoop

> Integral e protocolos em `docs/governanca/AGENTS_COMPLETO.md`.

## 1. Leis Invioláveis

1. **Zero Stubs:** entregue código real e testado, sem TODO ou mock.
2. **Graph-First (Lei #14):** consulte `codebase-memory-mcp` antes de ler arquivos longos e reindexe ao fim.
3. **Economia de tokens:** thinking telegráfico; resposta <= 300 tokens; sem polling nem eco de artefato.
4. **Orchestrix & Subagentes:** só carregue ferramentas necessárias; pós-plano segue `docs/routes/` estéril (`subagents_allowed: false`). Exceção (subagente efêmero, `subagents_allowed: "ephemeral"`):
   1. Nó `unit_no` sem ferramentas de subagente ou MCPs extras.
   2. Prompt estéril com resumo do contrato, sem histórico pai.
   3. Escopo `write_boundary: "strict"` restrito ao worktree do nó.
   4. Concorrência limitada por nó (`max_parallel_subagents`).
   5. Sem acesso a segredos ou rede fora do gate.
   6. Isolamento com `write_boundary` `strict` validado na saída.
5. **TDD & Build:** Red-Green-Refactor; ticket `go build -o bin/legoloop.exe ./cmd/legoloop`; épico `go install ./cmd/legoloop`.
6. **Quinteto ISO:** artefatos em `docs/` usam `YYYY-MM-DD_<NOME>.<ext>` e templates v2 (`docs/templates/`).
7. **Idioma:** PT-BR em documentação, planos, especificações e respostas.
8. **Verdade & Prova:** rode gates (`go test -count=1 ./...`, `go vet ./...`, `funclen`, `gofmt`, `go.mod`); testes herméticos; nunca `taskkill /IM legoloop.exe`; proibido "Não verificado" ou pendência.
9. **Mermaid:** sem HTML nos nós, rótulos com aspas duplas e arestas sem `/`.
10. **STE-PT:** fonte única `internal/ste` (`legoloop stept manual`); pausa `[1] seguir | [2] personalizar | [0] cancelar`.
11. **Fechamento:** execute `legoloop fechar "<slug>"` ao concluir épico.
12. **Taxonomia ASD-STE100 (Lei #15):** um termo por entidade; Exceção de marca: `"LegoLoop"`; gate `go run ./tools/taxlinter internal cmd loops skills docs/templates`.
13. **Legado & Lexicais (Leis 10 e 15):** regras detalhadas em `docs/governanca/AGENTS_COMPLETO.md`.
16. **Lacuna Zero:** corrija achados na mesma execução; registre anticorpos e atualize `AGENTS.md`, `README.md`, `MEMORY.md` e grafo.
17. **Pergunta com sugestão:** toda pergunta ao usuário traz a melhor opção técnica e o motivo.
18. **Cadeia `upstream_ok`:** SPEC, PLAN, ROUTE e DAG exigem INTENT `APPROVED` (`internal/upstream`).
19. **Artefatos datados:** INTERVIEW, INTENT, ESPELHO_CANONICO, SPEC, PLAN, TICKETS, ROUTE e DAG usam `YYYY-MM-DD_<TIPO>_<TEMA>.<ext>`.
20. **DAG v5:** `legoloop fabricar plano --dialeto v5` grava o DAG v5.4 ao lado do legado; modelo em `docs/templates/TEMPLATE_DAG_V5.json`; o validador `internal/dag/v5` só muda para o suporte à v5.4 e para a invariante A7: todo nó agêntico declara `deterministic_linters` com ao menos 1 id do cadastro (`internal/dag/v5/linters.go`). O oráculo v5.3 fica congelado; o v5.4 vive em `internal/dag/v5/oraculo54/`.

## 2. Rotas & Comandos

* **Gates:** `legoloop espinha verificar`, `go run ./tools/cobertura|mutar`, `go test -count=1 -tags e2e ./internal/e2e/...`.
* **Processos & Lazy:** `legoloop fabricar|matriz|listar|refinar|remover|compor|fechar|progresso|renomear`, `skills-custo|skills-migrar|sync-harnesses|instalar-skills`, `stept`, `studio-apps --onda`.
* **Referências:** `docs/PROCESSOS_CANONIZADOS.md` (congelado), `docs/DEMANDAS_ANTERIORES.md`, `MEMORY.md`, `docs/reports/`, `docs/manuals/`.

## 3. Invariantes de canonização (learn 2026-12-12)

* **Contadores:** skill ou Processo novo obriga subir `instalar_skills_test.go`, `onda_real_test.go`, `paridade_v5_test.go` e `baseline_b3_test.go`; regravar baselines com `GRAVAR_BASELINE=1` só se a mudança for intencional.
* **Termo proibido:** nenhuma skill contém "loop" (`TestSkillsSemTermoProibido`).
* **Processo novo:** exige `espinha/registro.json` e `ANTICORPOS.md`.
* **DAG v5 já migrado:** editar o legado em `.legoloop-bak/`, rodar `migrar-v5 <slug> --gravar --regravar`, mover `pipeline.dag.v5.json` sobre `pipeline.dag.json`, depois `fechar <slug> --skip-build`.
