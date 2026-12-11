# REPORT: adequação ao DAG v5 (Plano B), ciclo 8

Data: 2026-12-11. Intenção e SPEC: `docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-8.md` e `docs/specs/2026-12-11_SPEC_adequacao-dag-v5-plano-b-ciclo-8.md`.

## Resultado

- Item A: o skill `legoloop-dossie-pdf` lê o DAG v5. O gerador e o verificador usam o adaptador `dag_v5.py`.
- Item B: `TestDAGsDoRepositorioValidam` (`internal/dag`) e `TestDAGsDeDocsValidam` (`tools/route2dag`) passam. Os dois ignoram os arquivos `_PROPOSTA_DAG_` e `_PROSA_` de `docs/dags/`.
- Exceção autorizada pelo usuário: `processos/legoloop-dossie-pdf/anticorpos.json` estava fora do esquema `anticorpos.v1`. Agora cumpre o esquema, com o mesmo conteúdo (AC-DOSSIE-001).
- Os 102 pacotes Go passam em 5 grupos. `go vet`, `gofmt -l` e `go build ./...` saem limpos.
- `tools/funclen` não acusa os arquivos tocados. Restam as 4 funções longas de `internal/studioapps`, que já existiam e não mudaram.
- `bin/legoloop.exe espinha verificar` sai com 0 linhas.
- `processos/` tem 600 arquivos. Só 2 hashes mudaram: `anticorpos.json` e `ANTICORPOS.md` de `legoloop-dossie-pdf`.

## Código novo

- `skills/legoloop-dossie-pdf/scripts/dag_v5.py`: `eh_v5`, `adaptar` e `ajustar_prosa`. Devolve o mesmo objeto se o DAG não for v5.
- `skills/legoloop-dossie-pdf/scripts/teste_dag_v5.py`: 11 testes do adaptador e uma prova do acervo (`--acervo processos`: 53 DAGs v5, 307 nós).
- `gerar_dossie.py` e `verificar_dossie.py`: carregam `dag_v5.py` por `importlib`, sem criar `__pycache__`.
- `internal/dag/insumo_dossie_test.go` e `tools/route2dag/insumo_dossie_test.go`: guardam contra filtro frouxo. Um DAG inválido com nome comum continua reprovado.
- `SKILL.md` e `referencias/layout.md`: descrevem os formatos aceitos e o aviso de ids v5.

## Provas de ponta a ponta

- a: DAG v5 de `legoloop-conexao-artes` com prosa em ids v5. Resultado: 13 páginas, 9 nós, gerar e verificar com exit 0.
- b: o mesmo DAG com prosa em ids antigos. Resultado: 9 avisos de troca de id, exit 0 nos dois scripts.
- c: `PROPOSTA` e `PROSA` de `video-tutorial`. Resultado: 25 páginas, 17 nós, exit 0 nos dois scripts.
- Saídas no scratchpad (`dossie-c8/a.pdf`, `b.pdf`, `c.pdf`).

## Desvios

- Os ids v5 são renumerados. `n01_entrevista` tem `legacy_id` `n00_entrevista`. O adaptador usa o id v5 e troca o id antigo da prosa com aviso.
- Os testes `TestBaselineB2`, `TestBaselineB3` e `TestProcessosCincoPorCinco` falharam por causa do `anticorpos.json` fora do esquema (`dominio` era o número 1). Corrigi o arquivo, rodei `anticorpos sync` e regravei B2 e B3 com `GRAVAR_BASELINE=1`.
- O diff dos baselines tem a linha do `anticorpos.json` e as linhas dos dois JSON de dossiê da outra sessão. Nada mais mudou.
- A SPEC e o TICK-04.2 foram emendados para aceitar a exceção em `processos/legoloop-dossie-pdf/`.
- Os dois JSON `PROPOSTA` e `PROSA` seguem em `docs/dags/`. Os testes Go agora os ignoram por nome.

## Sugestões

- Ciclo 9: refatorar as 4 funções longas de `internal/studioapps` (P8).
- Rodar `go test ./internal/processo/` antes de todo commit que toque `processos/`. O `TestProcessosCincoPorCinco` já valida o esquema e pegou o defeito, mas o commit `7a8845ad` passou sem esse teste.
- Mover `PROPOSTA` e `PROSA` de dossiê para uma pasta própria (por exemplo `docs/dossies/`). Assim os testes deixam de filtrar por nome.
- Fazer o `legoloop anticorpos` registrar anticorpos de domínio com um comando. A edição manual causou o defeito.
