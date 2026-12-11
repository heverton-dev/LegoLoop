---
id: SPEC-adequacao-dag-v5-plano-b-ciclo-8
status: APPROVED
date: 2026-12-11
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-plano-b-ciclo-8]
covers: [AC-F00.1, AC-F01.1, AC-F02.1, AC-F03.1, AC-F04.1, AC-NF.1]
---

# SPEC: Plano B, ciclo 8 (gerador de dossiê lê o v5 e testes verdes)

> Status: APPROVED (o usuário aprovou a INTENT P1 a P9 com "1"; as decisões abaixo detalham as sugeridas)
> Data: 2026-12-11
> **Referência da Intenção:** [docs/intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-8.md](../intents/2026-12-11_INTENT_adequacao-dag-v5-plano-b-ciclo-8.md)
> Consome: INTENT APPROVED (P1 a P9) · Produz: TICKETS, PLAN, ROUTE e DAG do ciclo 8

## 1. Regras do ciclo

1. Teste vermelho antes de todo código novo (Go e Python).
2. `internal/migrar/migrar.go` e `internal/runtimev5` não mudam. Em `internal/dag` e `tools/route2dag` só mudam arquivos `_test.go`.
3. `processos/` não muda, com uma exceção autorizada pelo usuário em 2026-12-11: `processos/legoloop-dossie-pdf/` (`anticorpos.json` e `ANTICORPOS.md`) sai do esquema `anticorpos.v1` e volta a ele, com o mesmo conteúdo. O DAG v5 do acervo é só leitura.
4. Os arquivos da outra sessão (PROPOSTA, PROSA, DOSSIE e `dados/`) não mudam nem se movem.
5. O usuário aprovou editar o skill `legoloop-dossie-pdf` ao aprovar a INTENT (P1 a P5).
6. Todo comando de shell usa `timeout` e `< /dev/null`. Edição só com `edit_file` ou `write_file`.
7. Funções Go com até 35 linhas. Sem os termos proibidos pelo taxlinter. Os textos do skill não levam o nome literal do arquivo DAG antigo.

## 2. Medições que sustentam as decisões

- M1 O acervo tem 53 DAGs v5 e 307 nós. Os 307 nós têm `runtime_binding.legacy_node` e `cluster_id` (jq sobre `processos/*/` filtrando `ir_contract_registry`).
- M2 O `legacy_node` traz `type`, `command`, `ref`, `context_in`, `context_out`, `limits`, `verification`, `routing`. Não traz `ir_contract` nem `cluster_policy`.
- M3 O gerador lê do nó: `id`, `name`, `type`, `depends_on`, `command`, `ref`, `context_in`, `context_out`, `limits`, `verification.gate`, `cluster`, `cluster_policy`, `ir_contract`. Do topo lê `nodes`, `clusters` (lista), `ir.contract_registry`, `execution_strategy`, `compatibility`, `global_invariants`.
- M4 O verificador lê `nodes` e `clusters`. Nenhum arquivo fora do skill cita os dois scripts (grep no repositório), então um arquivo novo em `scripts/` não afeta lista ou hash.
- M5 No v5, `clusters` é um mapa `id -> {role, lead_agent, subagents}`. Cada contrato tem `required_fields`, `preconditions` e `postconditions`. O gerador lê `required` e `invariants`.

## 3. Decisões (cada uma com sugestão)

- D1 Arquivo novo `skills/legoloop-dossie-pdf/scripts/dag_v5.py` com `adaptar(d)`. Se `d` não for v5, devolve o mesmo objeto sem mudar nada. É v5 quando `ir_contract_registry` existe e todo nó tem `runtime_binding.legacy_node`.
- D2 Mapeamento do nó v5 para o formato antigo: copia `legacy_node`; `id` e `depends_on` vêm do nó v5 (ids v5); `cluster` = `cluster_id`; `ir_contract` = `{input: input_contracts[0], output: output_contracts[0]}` quando existirem; guarda `legacy_id`.
- D3 Mapeamento do topo: `clusters` vira lista `{id, role, leader: lead_agent, specialists: subagents}`; `ir.contract_registry` recebe cada contrato com `required` = `required_fields` e `invariants` = `postconditions`; `execution_strategy` e `compatibility` seguem como estão, se existirem.
- D4 Os dois scripts carregam `dag_v5.py` por caminho com `importlib.util.spec_from_file_location`, a partir de `__file__`. Isso funciona com `python -I`. Antes do carregamento, `sys.dont_write_bytecode = True`, para não criar `__pycache__` no repositório. Uma cópia só do adaptador.
- D5 Ids da prosa: `ajustar_prosa(P, d)` em `dag_v5.py`. Se uma chave de `nos` ou de `etapas[].nos` não existe no DAG mas é um `legacy_id`, troca pelo id v5 e devolve um aviso. Os dois scripts imprimem o aviso.
- D6 Teste do adaptador: `skills/legoloop-dossie-pdf/scripts/teste_dag_v5.py` (`unittest`, roda com `python -I`). Casos: DAG antigo volta igual; v5 pequeno (fixture em linha, 3 nós) vira formato antigo com ids v5, `cluster`, `ir_contract` e `clusters` em lista; contrato mapeia `required` e `invariants`; prosa com ids antigos troca por ids v5 com aviso. Argumento opcional `--acervo processos` confere os 53 DAGs v5: todo `depends_on` resolve e todo nó tem `id`, `name` e `type`.
- D7 Testes Go: auxiliar `ehInsumoDeDossie(nome)`, verdadeiro se o nome contém `_PROPOSTA_DAG_` ou `_PROSA_`. Uma cópia em `internal/dag/executor_repo_test.go` (filtro de `coletarDAGsDoRepositorio`) e outra em `tools/route2dag/route2dag_test.go` (laço do `Glob`, extraído para `arquivosDeDagEmDocs`). Pacotes de teste diferentes não compartilham auxiliar.
- D8 Guarda contra filtro frouxo: um teste em cada pacote monta uma pasta temporária com `docs/dags/2026-12-11_DAG_invalido.json` e `docs/dags/2026-12-11_PROPOSTA_DAG_x.json`. O coletor devolve o primeiro e não devolve o segundo.
- D9 Prova de ponta a ponta (cada uma exige exit 0 em `gerar_dossie.py` e em `verificar_dossie.py`): (a) DAG v5 de `legoloop-conexao-artes` com prosa de ids v5; (b) o mesmo DAG com a prosa de ids antigos do ciclo 7 (esperado: aviso e exit 0); (c) a PROPOSTA e a PROSA de `video-tutorial` (formato antigo). PDFs e dados só no scratchpad.
- D10 Documentação: `SKILL.md` e `referencias/layout.md` dizem que o skill aceita DAG v5 e antigo, e que a prosa casa com o id lido (aceita `legacy_id` com aviso).
- D11 Gates: depois do TICK-01.2 (testes vermelhos de Go e Python prontos, antes do código) e depois do TICK-04.2 (final).

## 4. Critérios de aceite

- AC-F00.1 Hash de referência de `processos/` e do `git status` antes do ciclo.
- AC-F01.1 Testes Go e Python vermelhos escritos antes do código (o Go falha por compilação ou comportamento; o Python falha por arquivo ausente).
- AC-F02.1 `go test ./internal/dag/ ./tools/route2dag/` passa, com PROPOSTA e PROSA ainda em `docs/dags/`. O teste do D8 passa.
- AC-F03.1 `teste_dag_v5.py` passa, inclusive `--acervo processos` (53 DAGs, 307 nós).
- AC-F04.1 As três provas do D9 saem com 0.
- AC-NF.1 `go vet`, `gofmt -l` e `tools/funclen` limpos nos arquivos Go tocados. Os 102 pacotes passam. `espinha verificar` sai com 0 linhas. `git status` mostra só arquivos do ciclo. `processos/` mantém os 600 hashes, salvo os dois arquivos de `legoloop-dossie-pdf` da exceção da regra 3. Os baselines B2 e B3 são regravados com `GRAVAR_BASELINE=1`.

## 5. Tickets previstos

- TICK-00.1 Hash de referência.
- TICK-01.1 Testes Go vermelhos (D7, D8).
- TICK-01.2 Teste Python vermelho (D6). Gate humano depois.
- TICK-02.1 Filtro nos dois testes Go (D7).
- TICK-02.2 `dag_v5.py` e uso nos dois scripts (D1 a D5).
- TICK-02.3 `SKILL.md` e `layout.md` (D10).
- TICK-03.1 Três provas de ponta a ponta e o acervo (D9, D6).
- TICK-04.1 vet, gofmt, funclen, build, 102 pacotes, `espinha verificar`, hashes.
- TICK-04.2 REPORT e código protegido intacto. Gate final.
