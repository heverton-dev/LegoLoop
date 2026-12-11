---
id: INTENT-adequacao-dag-v5-plano-b-ciclo-10
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-9]
covers: [invariante-linter-deterministico-no-no-agentico]
---

# INTENT: Plano B, ciclo 10 (invariante: todo nó agêntico declara linter determinístico)

> Data: 2026-12-11
> Status: APPROVED em 2026-12-11. O usuário aprovou P1 a P8 com as sugestões e suspendeu o item 20 do `AGENTS.md` só para esta invariante.
> Origem: prompt de outro agente, escrito a partir do PDF de ideação do Processo Video Tutorial (`docs/reports/2026-12-11_DOSSIE_video-tutorial-*.pdf`). O usuário pediu a análise e um ticket para a adequação.

## 1. Veredito da análise

- A ideia faz sentido. Um nó que gasta token precisa de uma prova feita por código puro, sem custo de token.
- Nada disso existe hoje. `deterministic_linters` não aparece em nenhum arquivo do repositório.
- O prompt não pode entrar como está. Cinco pontos pedem decisão antes (P1 a P5).

## 2. Fatos medidos

- F1 Os arquivos citados existem em `internal/dag/v5/oraculo/`: `dag-ir-v5.3.schema.json`, `validate_dag_ir_v5.3.py`, o template `*.ir.v5.3.template.json` e `mandatory-rules.md`. O validador Go fica em `internal/dag/v5` (`orcamento.go`, `documento.go:122`, `nos.go`).
- F2 O `internal/processo/projecoes.go` não gera o v5. Ele projeta o DAG legado. O gerador v5 é `internal/processo/v5_gerar.go` (`orcamentoNoV5`: só o nó do tipo `ExecAgentico` recebe `llm_tokens_budget` 3000).
- F3 O schema já tem 3 regras `if/then` em `allOf` (`dag-ir-v5.3.schema.json:340-420`). Uma delas: `llm_tokens_budget > 0` obriga `max_input_tokens` entre 1 e 32000. A regra nova entra ao lado dela.
- F4 Todo nó já tem `quality_gate` obrigatório, por exemplo `{"type": "contract_and_tdd_check", "min_score": 0.95}`. É um limiar declarativo. Não aponta para código que roda. A regra nova complementa o `quality_gate`.
- F5 "Agêntico" tem 2 sinais: `execution_type: agentic_cluster` e `llm_tokens_budget > 0`. Os tipos de custo zero (`deterministic`, `deterministic_barrier`, `subprocess_call`) obrigam orçamento 0. Outros tipos (por exemplo `parallel_branch`) podem ter orçamento maior que 0. O critério `llm_tokens_budget > 0` cobre os dois sinais.
- F6 O acervo tem 53 DAGs v5. Em 26 deles há nós agênticos, no total de 118 nós (`jq` sobre o DAG de cada `processos/*/` com `ir_contract_registry`). A regra nova reprova os 118 até cada um declarar um linter.
- F7 `AGENTS.md`, item 20, diz que o validador `internal/dag/v5` não muda. O pedido contradiz essa regra. O usuário precisa suspendê-la de forma explícita.
- F8 O ciclo 9 proibe mexer em `internal/dag` e em `processos/`. Por isso a mudança vira ciclo próprio.
- F9 O prompt usa `deterministic_linters` como lista de textos. O schema não consegue provar que o texto aponta para um linter real. Um valor como `"true"` passaria.

## 3. Decisões abertas (cada uma com sugestão)

- P1 Escopo da versão: sugestão mudar o v5.3 no lugar, com a regra em duas etapas. Etapa 1: a regra vale só para DAGs gerados daqui em diante e o acervo recebe aviso. Etapa 2: depois do preenchimento do acervo, o aviso vira falha. Alternativa: criar v5.4. Descarto, porque duplica schema, oráculo e espelho.
- P2 Acervo (118 nós em 26 DAGs): sugestão um ciclo 11 separado preenche os linters de cada nó com a ferramenta que o Processo já usa (`taxlinter`, `funclen`, `ticketgate`, `skillgate`). Sem inventar nome de linter. Se faltar linter real, o nó fica com a lacuna declarada.
- P3 Forma do valor: sugestão lista de textos não vazios (`minItems: 1`, `minLength: 1`), cada texto com o id de um linter registrado. O validador Go confere o id contra um cadastro em `internal/dag/v5`. Isso corta o caso `"true"` da F9. Alternativa: aceitar qualquer texto. Descarto.
- P4 Alvo do gerador: sugestão `internal/processo/v5_gerar.go`, no ponto de `orcamentoNoV5`. Preenche com o linter padrão do tipo agente. Descarto `projecoes.go`.
- P5 `AGENTS.md`: sugestão trocar o item 20 por uma frase nova que libera a mudança no validador só para esta invariante, e registrar a invariante em `mandatory-rules.md` (não só no `AGENTS.md`). A regra fica com o oracle, que o `legoloop-ciclo` lê.
- P6 Paridade Go e Python: sugestão um caso negativo `agentico_sem_linter` em `internal/dag/v5/testdata/casos/` e outro `agentico_linter_vazio`. Os dois testes de paridade existentes (`oraculo_test.go`, `schema_espelho_test.go`) passam a cobrir os dois casos.
- P7 Template: sugestão o nó `n02_core_transform_a` (`agentic_cluster`, 12000 tokens) recebe `deterministic_linters` com 1 linter e o template de `docs/templates/TEMPLATE_DAG_V5.json` acompanha.
- P8 Prova: sugestão `go test -count=1 ./...` verde, paridade mantida, os dois casos negativos reprovam, o DAG do próprio ciclo valida e o REPORT lista os 118 nós do acervo em aviso.

## 3.1 Direção do usuário (2026-12-11, depois da análise)

- D1 Texto livre não basta. O linter vira item de um cadastro com id, comando e saída esperada. O validador Go confere o id contra o cadastro.
- D2 O runtime executa o linter do nó agêntico e bloqueia o nó se o linter falhar. Declarar sem executar não conta como prova.
- D3 O Processo `legoloop-ciclo` e o `fabricar` terminam com um PDF do `legoloop-dossie-pdf`, para registro e auditoria humana. Isso vira o ciclo 11.
- D4 O PDF substitui o manual e o livro que `internal/fabricar/camada4.go:190-191` grava hoje. O Processo `legoloop-legopress` e `docs/books` só mudam com ordem expressa do usuário.
- D5 A etapa do PDF é agêntica, porque a prosa vem de agente. O `verificar_dossie.py` serve de linter dela e serve de primeiro item do cadastro.

## 4. Fora do escopo

- Preencher os 118 nós do acervo (ciclo 11, P2).
- Mudar o contrato dos tipos de custo zero.
- Mexer em `processos/` neste ciclo.
- Commit e push (só se o usuário pedir).

## 5. Critérios de aceite

- AC-1 Nó com `llm_tokens_budget > 0` sem `deterministic_linters`, ou com lista vazia, dá FAIL no Go e no Python.
- AC-2 Nó de custo zero sem o campo continua válido.
- AC-3 O template e o gerador v5 produzem nó agêntico com ao menos 1 linter.
- AC-4 `mandatory-rules.md` e `AGENTS.md` registram a invariante.
- AC-5 `go test -count=1 ./...` passa. A paridade Go e Python se mantém.
