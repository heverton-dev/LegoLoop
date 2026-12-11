---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-10
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-10]
covers: [AC-F00.1, AC-F01.1, AC-F02.1, AC-F03.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 10 (todo nó agêntico declara e executa linter determinístico, no DAG v5.4)

> Status: APPROVED em 2026-12-11 (o usuário aprovou D1 a D10). Emenda 1 no mesmo dia: o usuário escolheu o caminho 2 (oráculo v5.4 ao lado do v5.3), porque os 4 arquivos do oráculo v5.3 são congáveis por hash (`internal/dag/v5/oraculo/oraculo.go:1-2` e `:22-29`).
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-10.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-10.md)
> Consome: INTENT APPROVED (P1 a P8 e D1 a D5 do usuário) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 10

## 1. Regras do ciclo

1. Os casos de teste novos nascem antes do código e falham pelo motivo certo (vermelho), depois passam (verde).
2. Os 4 arquivos do oráculo v5.3 e os 4 hashes de `Esperado()` não mudam. O oráculo v5.4 é um conjunto novo em `internal/dag/v5/oraculo54/`.
3. O item 20 do `AGENTS.md` fica suspenso só para a invariante deste ciclo e para o suporte do validador Go à versão 5.4. Qualquer outra mudança em `internal/dag/v5` continua proibida.
4. Go e Python usam o mesmo critério de nó agêntico: `execution_type: agentic_cluster` ou `llm_tokens_budget > 0`. Os dois dão o mesmo resultado em todos os casos da suíte nova.
5. DAG com `version` 5.3.x segue as regras de hoje, sem a regra nova. DAG com `version` 5.4.x recebe a regra nova sempre, sem modo de aviso.
6. `processos/` não muda neste ciclo. A migração do acervo de 5.3 para 5.4 é o ciclo 12.
7. O PDF final do `legoloop-ciclo` e do `fabricar` é o ciclo 11. Fica fora deste ciclo.
8. Todo comando de shell usa `timeout` e `< /dev/null`. Edição só com `edit_file` ou `write_file`.
9. Os textos do ciclo não levam os termos proibidos pelo taxlinter.
10. Um assunto por ticket. Depois de cada um, os testes do pacote tocado passam.
11. Commit e push só por pedido do usuário.

## 2. Medições que sustentam as decisões

- M1 O validador Go checa `max_input_tokens` só para `agentic_cluster` e zero token só para os tipos de custo zero (`internal/dag/v5/orcamento.go:40-50`). O oráculo Python usa `llm_tokens_budget > 0` (`validate_dag_ir_v5.3.py:174-203`). A regra nova precisa de um critério único (D1).
- M2 O Go tem 1 erro por achado (`ErrV5A1` a `ErrV5A6`, `internal/dag/v5/erro.go:11-16`). A regra nova vira `ErrV5A7`.
- M3 `internal/dag/v5/testdata/casos/` tem 51 casos e `expectativas.json` com o resultado esperado em `python` e `go`. Os testes fixam contagens: 51 casos, suíte base 38, suíte endurecida 13 e 6 casos PASS (`internal/dag/v5/fixtures_test.go`). Os casos novos pedem uma suíte nova e a atualização dessas contagens.
- M4 O gerador do v5 é `internal/processo/v5_gerar.go` e grava `version` 5.3.0 em `internal/processo/v5_montar.go:137` e `:144`. O `projecoes.go` não gera v5.
- M5 O acervo tem 53 DAGs v5, 26 com nós agênticos e 118 nós agênticos (referencia gravada em `linters.c10.antes.txt` no TICK-00.1).
- M6 Ferramentas reais que servem de linter: `tools/taxlinter`, `tools/funclen`, `tools/ticketgate`, `tools/skillgate` e `skills/legoloop-dossie-pdf/scripts/verificar_dossie.py`.
- M7 O `runtimev5` tem `orcamento.go`, `disjuntor.go`, `aprovacao.go` e `auditoria.go`. Não tem execução de linter.
- M8 O teste de paridade Python roda `python -I` e pula se o Python ou o `jsonschema` não existem (`internal/dag/v5/externo_test.go:31-47`). O script de apoio é `testdata/oraculo_schema.py`.

## 3. Decisões (cada uma com sugestão)

- D1 Critério de nó agêntico: função `noAgentico(n)` no Go e regra equivalente no Python. Verdadeira se `execution_type == agentic_cluster` ou `llm_tokens_budget > 0`.
- D2 Campo novo no nó: `deterministic_linters`, lista de textos. Cada texto é o id de um linter do cadastro. Lista com 1 item no mínimo, sem repetição. Nó de custo zero pode omitir o campo.
- D3 Cadastro de linters em `internal/dag/v5/linters.go`. Cada item tem id, comando, argumentos, tempo limite e saída esperada (código de saída 0). Ids iniciais: `taxlinter`, `funclen`, `ticketgate`, `skillgate`, `verificar_dossie`. Nenhum nome inventado: cada id aponta para uma ferramenta que existe (M6).
- D4 Oráculo v5.4 em `internal/dag/v5/oraculo54/`: cópias dos 4 arquivos do v5.3 com os nomes `dag-ir-v5.4.schema.json`, `validate_dag_ir_v5.4.py`, `mandatory-rules.md` e o modelo `*.ir.v5.4.template.json`. As diferenças ficam só em: `version` 5.4.0, regra `if/then` (`llm_tokens_budget > 0` obriga `deterministic_linters`), `enum` com os ids do cadastro e a regra nova no Python e no `mandatory-rules.md`. O pacote tem o seu `Esperado()` com os hashes e os mesmos testes de integridade do v5.3. Um teste de espelho garante que o `enum` e o cadastro Go têm os mesmos ids.
- D5 Validador Go: aceita `version` 5.4.x além de 5.3.x. Para 5.4.x aplica a regra `ErrV5A7`. Para 5.3.x nada muda. Sem campo de política e sem modo de aviso.
- D6 Suíte nova `linters-v5.4` com 6 casos: `agentico_sem_linter` (FAIL), `agentico_linter_vazio` (FAIL), `agentico_linter_desconhecido` (FAIL), `agentico_linter_repetido` (FAIL), `agentico_com_linter` (PASS) e `zero_token_sem_linter` (PASS). Todos com `version` 5.4.0 e resultado igual em Go e Python. Um caso extra `agentico_sem_linter_em_5_3` (PASS) prova que o 5.3 não mudou. As contagens fixas dos testes sobem para 58 casos e 10 PASS.
- D7 Gerador: `v5_montar.go` e `v5_gerar.go` passam a gravar `version` 5.4.0, `registry_version` 5.4.0 e `deterministic_linters` em cada nó agêntico (linter padrão `taxlinter`). O ticket mede antes quais testes e referências dependem de 5.3.0 e atualiza só esses. O modelo `docs/templates/TEMPLATE_DAG_V5.json` acompanha.
- D8 Documentação: a regra entra em `internal/dag/v5/oraculo54/mandatory-rules.md` e no `AGENTS.md`, que troca o item 20 por uma frase que libera a mudança só para esta invariante e para o suporte à 5.4.
- D9 Execução no runtime: `internal/runtimev5/linters.go` executa cada linter do nó agêntico com `exec.CommandContext` e tempo limite, depois da saída do agente. Código de saída diferente de 0, tempo esgotado ou comando ausente bloqueia o nó e grava na auditoria. Testes usam um duplo de comando, sem processo real.
- D10 Auditoria do acervo: comando `legoloop dag linters --auditar` lista, por Processo e nó, os nós agênticos 5.3 sem linter. Só lê. Não altera arquivo. Base do ciclo 12.

## 4. Critérios de aceite

- AC-F00.1 Referência gravada antes: hashes de `processos/`, resultado de `go test ./internal/dag/... ./internal/processo/... ./internal/runtimev5/...`, lista dos 118 nós.
- AC-F01.1 Os 7 casos de D6 existem. Go e Python concordam em todos. O teste de espelho de D4 passa. Os hashes do oráculo v5.3 continuam iguais.
- AC-F02.1 O gerador e o modelo produzem nó agêntico com linter e `version` 5.4.0. O DAG do próprio ciclo 10 valida.
- AC-F03.1 O runtime bloqueia o nó quando o linter falha, estoura o tempo ou não existe. O nó passa quando o linter sai com 0.
- AC-NF.1 `go test -count=1 ./...` verde em grupos. `funclen` exit 0. `espinha verificar` com 0 linhas. `processos/` com os mesmos hashes. `git status` só com arquivos do ciclo.

## 5. Tickets previstos

- TICK-00.1 Referência antes do ciclo e lista dos 118 nós (M5). Concluído.
- TICK-01.1 Oráculo v5.4: cópias, regra, `Esperado()` e testes de integridade (D4).
- TICK-01.2 Casos da suíte nova, `expectativas.json` e contagens dos testes, vermelhos pelo motivo certo (D6).
- TICK-01.3 Cadastro `linters.go`, `ErrV5A7`, `noAgentico` e suporte à 5.4 no validador Go (D1 a D3, D5).
- TICK-01.4 Paridade Python e teste de espelho (D4). Gate humano depois: Go e Python em paridade.
- TICK-02.1 Gerador e modelo (D7).
- TICK-02.2 `mandatory-rules.md` e `AGENTS.md` (D8).
- TICK-03.1 Execução no runtime (D9).
- TICK-03.2 Auditoria do acervo (D10).
- TICK-04.1 Prova final (AC-NF.1).
- TICK-04.2 REPORT. Gate final.
