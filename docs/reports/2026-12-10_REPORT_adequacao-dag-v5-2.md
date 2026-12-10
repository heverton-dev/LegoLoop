# REPORT: adequação do LegoLoop à arquitetura DAG IR-First v5.2

> Data: 2026-12-10
> Fonte avaliada: `Desktop/OUTROS/2026-12-10/DAG--v5.0/dags--v5.2/` (4 arquivos: `mandatory-rule.md`, `dag-ir-v5.2.schema.json`, `pipeline.dag.ir.v5.2.template.json`, `validate_dag_ir_v5.2.py`)
> Escopo: raio de impacto, efeito na criação de DAGs novas, plano dos motores geradores e plano dos processos legados.
> Nada foi alterado no código nem commitado. Este arquivo é só análise.

---

## 1. O que a v5.2 exige (resumo verificado)

A v5.2 é um contrato de DAG com seis ideias novas em relação ao LegoLoop atual.

1. **Contexto hermético**: `context_isolation_policy` com `mode=hermetic_ir_only`, `inherit_parent_history=false`, `allow_full_repo_scan=false`. O subagente recebe só `input_contracts`, `authorized_tools` e um prompt mínimo.
2. **Contratos IR versionados** (`<Nome>IR@X.Y.Z`) em `ir_contract_registry`, com `required_fields`, `preconditions`, `postconditions`, `failure_policy`. Todo nó consome e emite contratos registrados. Mínimo de 2 contratos.
3. **Zero token no núcleo determinístico**: nó `deterministic` ou `deterministic_barrier` exige `llm_tokens_budget=0`. Nó com LLM exige `max_input_tokens` entre 1 e 32000.
4. **Matemática de ondas**: campo `wave` por nó, estritamente maior que o `wave` de cada dependência. Kahn para acíclico. `max_parallel_workers>=2` se houver onda paralela.
5. **Governança condicional**: HITL com `hash_pinned:true`; remediação com `max_cycles<=3`; `async_sandbox_eval` com `no_auto_mutation`.
6. **Dimensionamento proporcional**: `micro` 3-7 nós, `standard` 8-18, `enterprise` 19+, justificado em `process_conformation_analysis`. Mais TDD obrigatório e OpenTelemetry 1.x com W3C-TraceContext.

O fluxo mandatório termina num gate de saída: `python validate_dag_ir_v5.2.py pipeline.dag.json` deve dar `PASS`.

### 1.1 Achados sobre a própria v5.2 (rodei o validador)

| # | Achado | Prova |
| :-- | :-- | :-- |
| A1 | O template, com placeholders resolvidos, **falha** no próprio validador: traz `requires_human_approval_gates:true` e zero nó HITL. | Rodei com `--allow-placeholders` = PASS. Rodei sem = FAIL com `0 HITL nodes were defined`. |
| A2 | `requires_independent_qa:true` **não é verificado** por nenhuma regra. O validador só checa `max_cycles` se `remediation_policy` existir. | `validate_dag_ir_v5.2.py`: nenhuma regra lê `requires_independent_qa`. |
| A3 | A regra de tamanho por tier (micro 3-7, etc.) está no texto mas **não está no validador**. | O validador só confere o enum de `complexity_tier`, não a contagem de nós. |
| A4 | Schema e validador divergem: o schema aceita `max_input_tokens:0` em qualquer nó; o validador exige 1..32000 só para nó com LLM. O schema não codifica as invariantes condicionais. | `dag-ir-v5.2.schema.json`: `max_input_tokens` mínimo 0, sem `if/then`. |
| A5 | Não há checagem de **fluxo de contrato**: nada prova que o `input_contract` de um nó é emitido por uma dependência dele. | Validador só confere que o contrato existe no registro. |
| A6 | `tdd_policy.enforce_on_stages`, `routes` e `selection_rules` não são conferidos contra nós reais. | Validador não lê esses campos. |
| A7 | O template marca **todos** os nós do exemplo como `requires_runtime_adapter`. A v5.2 declara de forma honesta que o runtime ainda não existe. | `pipeline.dag.ir.v5.2.template.json`: `runtime_binding.status`. |
| A8 | A v5.2 não tem conceito de **gatilho** (`trigger`), **subprocesso** nem **nível** (NANO..MEGA). | Ausentes no schema. |

Conclusão: a v5.2 é uma especificação de contrato forte, mas com validador permissivo. Adotar a v5.2 sem endurecer o validador entrega só a aparência da garantia.

---

## 2. Estado atual do LegoLoop (verificado no código)

| Área | Fato | Prova |
| :-- | :-- | :-- |
| Parser | Estrito: rejeita campo desconhecido. | `internal/dag/parse.go:78` `dec.DisallowUnknownFields()` |
| Versão | Só aceita major 1 ou 2. Versão 5.x é recusada. | `internal/dag/v2.go` `majorVersion` |
| Identidade | Exige `name`, não `dag_id`. | `internal/dag/parse.go` `validate()` |
| Tipos de nó | 6 tipos: `unit_no`, `script`, `stop_gate`, `skill`, `subprocesso`, `mcp`. | `internal/dag/tipos.go` `TabelaTipos` |
| Contrato de saída | Cada nó exige `output.artifact` e `output.gate` compilável. | `internal/dag/parse.go` `indexNode`, `validateOutput` |
| Roteamento | Cada nó exige `routing.mode` e modelo ou combo. | `internal/dag/parse.go` `validateRouting` |
| Camadas | Kahn por camadas (equivale às ondas, mas implícito). | `internal/dag/parse.go` `topoLayers` |
| Orçamento | `token_budget.max_prompt_tokens` com abort/truncate. | `internal/runner/token_budget.go` |
| Telemetria | JSONL próprio (`EventoTelemetria`, `FlightRecord`). Sem OTel nem W3C. | `internal/runner/telemetry.go`; busca por `traceparent\|TraceContext\|go.opentelemetry` = vazio |
| Idempotência por nó | Não existe. | Busca `idempot` só acha arquivos sem relação com nós |
| HITL com hash | Não existe `hash_pinned`. Existe `upstream_signatures` (sha256 dos documentos ROUTE/SPEC). | Busca `hash_pinned` = vazio |
| Remediação limitada | Não existe `max_cycles`. Existe `retry_policy.max_retries<=2` só em `unit_no`. | `internal/dag/types.go` `MaxUnitRetries` |
| Isolamento | `isolation.executor = orchestrix_hermetic` e `subagents_allowed:false` são **rótulos**: o gerador os escreve e `ValidarExecutores` confere a coerência com o tipo. Nenhum código de `internal/orchestrix` referencia o rótulo. Não há prova de que o runtime bloqueie herança de histórico. O prompt é montado de `ContextIn` e `Inputs` (`internal/orchestrix/prompt.go:35-36`). | `internal/processo/projecoes.go:163`; `internal/dag/executor.go:92-100`; `git grep orchestrix_hermetic` |
| Teto de tokens | Aplicado de verdade antes do despacho. | `internal/runner/runner.go:409` chama `enforceTokenBudget` |
| Vocabulário v5 | `hermetic_ir_only`, `ir_contract_registry`, `IR@`, `architecture_pattern`: **zero ocorrências** no repositório. | `git grep` = vazio |

Sobreposição boa: o LegoLoop já tem a ideia de nó estéril (`orchestrix_hermetic`), orçamento de tokens, Kahn, TDD e hash upstream. A v5.2 **formaliza e endurece** o que já existe. Ela não parte do zero.

---

## 3. Bloqueadores técnicos: por que uma DAG v5.2 não roda hoje

Um `pipeline.dag.json` v5.2 passa por `dag.Parse` e falha em cinco pontos independentes:

1. `DisallowUnknownFields` rejeita `dag_id`, `architecture_pattern`, `runtime_execution_policy`, `observability`, `dynamic_routing_engine`, `ir_contract_registry`, `clusters` e, por nó, `wave`, `cluster_id`, `execution_type`, `input_contracts`, `output_contracts`, `context_budget`, `quality_gate`, `runtime_binding`.
2. `majorVersion` recusa `5.2.0`.
3. `name` é obrigatório e a v5.2 só tem `dag_id`.
4. Nó sem `type` cai em "tipo desconhecido".
5. Nó sem `output.artifact`, `output.gate` e `routing` é inválido.

Adicionalmente, `version>=2` exige `trigger`, que a v5.2 não define.

Consequência: **não dá para só soltar o arquivo novo em `processos/<slug>/`**. Todos os 17 pontos de chamada de `dag.Parse` (`git grep 'dag\.Parse('`) (CLI, Studio, orchestrix, espinha, fabricar, studiodoc, studioapps, mcp swarm) falhariam.

---

## 4. Raio de impacto

### 4.1 Números do acervo (medidos por script)

| Medida | processos/ | docs/dags/ | canais+exemplos |
| :-- | --: | --: | --: |
| Arquivos DAG | 75 | 77 | 11 |
| Nós | 346 | 863 | 26 |
| Com `schema_version:2` | 54 | 26 | 0 |
| Sem `schema_version` (legado puro) | 21 | 51 | 11 |
| Nós `script` | 145 | 67 | 1 |
| Nós `skill` | 66 | 13 | 7 |
| Nós `unit_no` | 57 | 599 | 18 |
| Nós `stop_gate` | 29 | 183 | 0 |
| Nós `subprocesso` | 49 | 1 | 0 |
| Tamanho min/mediana/máx | 1 / 4 / 17 | 1 / 6 / 65 | 2 / 2 / 4 |
| Faixa micro (3-7) | 44 | 17 | 2 |
| Faixa standard (8-18) | 8 | 22 | 0 |
| Faixa enterprise (19+) | 0 | 15 | 0 |
| Abaixo de 3 nós | 23 | 23 | 9 |

Total combinado de `processos/` e `docs/dags/`: **152 DAGs, 1209 nós**.

- **26 DAGs têm 1 nó** e **20 têm 2 nós**. O schema exige `minItems:2` nós e o validador exige 2. As 26 de 1 nó **não podem** ser v5.2 sem ganhar um nó.
- **Só 257 de 1209 IDs (21%)** casam com `^n[0-9]{2,3}_[a-z0-9_]+$`. Só 52 DAGs têm todos os IDs compatíveis. Padrões incompatíveis dominantes: `TICK-#.#` (372), `SG-E#` (132), `TICK-I#-#.#` (52), `TICK-SB-#` (51), `SG-FINAL` (32).
- `docs/dags/` não é espelho dos processos. Só **13 de 77** têm a mesma sequência de IDs de um processo. Os outros **64** são DAGs de ordem de serviço (tickets). Alvos distintos reais: cerca de 75 + 64 = **139**.
- O campo `status` **não serve para separar o que é histórico**: 807 de 863 nós em `docs/dags/` estão `PENDING`, mesmo em trabalho antigo. A triagem precisa de outra evidência (REPORT existente, último commit do arquivo).
- 212 nós `stop_gate`, dos quais 163 têm `prompt(` humano no gate. Eles viram `human_in_the_loop` com `hash_pinned`.

### 4.2 Camadas afetadas

| Camada | Pacote / arquivo | Impacto | Gravidade |
| :-- | :-- | :-- | :-- |
| Contrato e parser | `internal/dag/{types,parse,v2,schema_v2,tipos}.go`, `schemas/dag.v2.json` | Novo dialeto. Parser precisa aceitar major 5, novos campos e tipos novos. | Crítica |
| Runtime | `internal/runner/*`, `internal/orchestrix/*`, `internal/dag/executor.go` | Precisa ler `wave`, `context_budget`, `quality_gate`, `runtime_binding`, idempotência, circuit breaker, OTel. | Crítica |
| Gerador de projeções | `internal/processo/projecoes.go` (`dagDe`, `noDe`), `verificar.go` | Gera o DAG legado a partir do `Processo`. É o gargalo único. Regex de paridade dependem do ID da etapa. | Crítica |
| ROUTE→DAG | `internal/routedag/{convert,node}.go` | Emite `$schema dag.v1.json`, só `unit_no/script/stop_gate`. | Alta |
| ROUTE e PLAN | `internal/plangen/*`, `internal/specgen` | `route.v2.json` não tem `wave`, contratos IR nem cluster. | Alta |
| Fábrica | `internal/fabricar/*` (5 camadas, `engine.go`, `materialize.go`, `peca_unica.go`, `sexteto.go`) | Camada 4 (Tríade) e artefatos `dag` e `dag_iso`. | Alta |
| Fechamento | `internal/fechar/*` (9 etapas; etapa 4 `legoloop validate`) | Gate de validação e paridade Skill×DAG por ID de nó. | Alta |
| CLI | `internal/cli/commands.go` `cmdValidate`, `exigirTriagem` | `triagem.json` precisa cobrir todos os IDs; renomear ID quebra. | Alta |
| Estado por processo | `memoria_execucao.json`, `triagem.json`, `anticorpos.json`, `progresso.json` | Todos chaveiam por ID de nó. | Alta |
| Studio e docs | `internal/studio*`, `studiodoc`, `studioapps`, `DerivarStudio` | Derivam o `.studio.json` do DAG. | Média |
| Fixtures de ouro | `internal/golden/testdata/processos/*.dag.json` | Precisam de versão v5.2 paralela. | Média |
| Templates e docs | `docs/templates/TEMPLATE_DAG*.json`, `docs/dags/README.md`, `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`, livros | Citam `dag.v1`. README de `docs/dags` está desatualizado (cita v1). | Baixa |
| Governança viva | `AGENTS.md` (3045 B, teto 24000), `MEMORY.md`, skills `legoloop-fabricar` | Nova lei e novo gate. | Baixa |

### 4.3 Conflitos de modelo que exigem decisão (não são detalhe)

| Conflito | LegoLoop | v5.2 | Efeito |
| :-- | :-- | :-- | :-- |
| Arquivo canônico | `pipeline.dag.json` é o **executável** | `pipeline.dag.json` é o **documento v5.2** | Mesmo nome, dois formatos. |
| Taxonomia de tamanho | `nivel` NANO..MEGA, por **composição** | `complexity_tier` micro/standard/enterprise, por **contagem de nós** | Duas métricas. Um processo MACRO pode ter 4 nós. |
| Natureza de nó | 6 tipos | 8 `execution_type` | `subprocesso` e `mcp` não têm par. |
| Gatilhos | `manual/cron/file_change/processo_fim` | inexistente | Perda de função se ignorado. |
| Gate | Expressão `output.gate` (`file_exists(...)`) | `quality_gate{type,min_score}` | Semântica diferente (booleano vs. score). |
| Roteamento de modelo | `routing{mode,harness,via,model,combo,effort}` por nó | `dynamic_routing_engine` é rota de **processo**, não de modelo | Os dois coexistem. |
| ID de nó | livre (`TICK-01.1`, `SG-E1`) | `nNN_snake` | Renomear atinge SPEC, PLAN, ROUTE, SKILL, Studio, triagem, memória. |
| Fonte de verdade | `Processo` (Go) projeta 6 artefatos | v5.2 é um documento único | Define quem gera quem. |

---

## 5. Efeito sobre a criação de novas DAGs

Hoje: entrevista socrática → INTENT → SPEC → PLAN → ROUTE → `Processo` → `Projetar` (DAG, Studio, Skill, Triagem, Livro, Manual) → `fechar`.

Com a v5.2, muda o seguinte:

1. **A decomposição vira obrigação explícita.** A SPEC passa a declarar `process_conformation_analysis` (resumo, tier, justificativa, paralelismo, HITL, QA independente). Hoje a SPEC não traz esse bloco.
2. **Cada fronteira vira contrato IR.** O PLAN deixa de listar só "artefato + gate". Passa a listar contrato de entrada e de saída por ticket, com versão.
3. **Cada nó recebe `execution_type`, `wave`, `cluster_id` e `context_budget`.** O gerador precisa **classificar** cada etapa: determinístico, agêntico, HITL, barreira, sandbox.
4. **O orçamento de tokens vira regra de geração.** Nó determinístico sai com 0 token. Nó agêntico sai com teto de entrada até 32000. Hoje o padrão é fixo (`max_prompt_tokens:10000`) para todo nó (`projecoes.go`).
5. **O gate de saída muda.** `legoloop validate` passa a rodar o validador v5.2 (portado para Go) além do parser atual.
6. **O custo da geração sobe.** Mais campos por nó, mais verificações. Compensa com geração **determinística** dos campos que hoje o LLM preenche.
7. **Ganho esperado:** DAGs com contratos checáveis, paralelismo calculado, orçamento por nó e trilha de auditoria. Menos nó "LLM por padrão" (hoje 145 dos 346 nós de `processos/` já são `script`, ou seja, candidatos naturais a zero token).

---

## 6. Decisões arquiteturais obrigatórias (antes de codificar)

| ID | Decisão | Opções | Recomendação |
| :-- | :-- | :-- | :-- |
| D1 | Como o v5.2 convive com o executável atual | (a) substituir o formato; (b) novo dialeto aceito pelo `Parse` por `version` major 5; (c) v5.2 como sidecar compilado | **(b)**, com `pipeline.dag.json` aceitando os dois dialetos, como já se fez com subprocesso/processo_fim (`normalizarDialeto`). Sidecar (c) cria dois arquivos para manter em paridade. |
| D2 | Fonte de verdade | `Processo` Go ou documento v5.2 | **`Processo` (Go) continua a fonte.** Estende-se `Etapa` com os campos v5.2. O DAG v5.2 é projeção, como as outras 6. |
| D3 | `nivel` × `complexity_tier` | unificar ou manter ambos | **Manter ambos**, com papéis distintos: `nivel` = composição; `tier` = dimensionamento por contagem. Validar a coerência entre eles e avisar divergência. |
| D4 | Tipos sem par | `subprocesso`, `mcp`, `trigger` | Estender o enum de `execution_type` com `subprocess_call` e `mcp_call` como **extensão LegoLoop declarada**, e levar `trigger` para `runtime_execution_policy.trigger`. Propor a extensão de volta ao dono da v5.2. |
| D5 | Onde mora o validador | Python (como veio) ou Go | **Go em `internal/dag/v5`**, com o Python como **oráculo de paridade** em teste (mesma entrada, mesmo veredicto). O repositório já tem scripts Python em `scripts/`, mas `legoloop validate` e `fechar` são Go. |
| D6 | IDs de nó | renomear ou aliasar | **Aliasar**: `id` v5.2 novo + `legacy_id` preservado. Triagem, memória e paridade passam a resolver por alias. Renomear sem alias quebra estado. |
| D7 | Rigor do validador | usar como veio ou endurecer | **Endurecer** (achados A1-A6): tier×contagem, `requires_independent_qa` exige nó de remediação, fluxo de contrato input←output, referência de `enforce_on_stages` e rotas. |

---

## 7. Mapeamento legado → v5.2

### 7.1 Tipo de nó

| Legado (`type`) | v5.2 (`execution_type`) | `runtime_binding.status` | `llm_tokens_budget` |
| :-- | :-- | :-- | --: |
| `script` | `deterministic` | `native_script_preserved` | 0 |
| `skill` | `agentic_cluster` | `native_script_preserved` ou `requires_runtime_adapter` | > 0 |
| `unit_no` | `agentic_cluster` | `requires_runtime_adapter` | > 0 |
| `stop_gate` com `prompt(` humano | `human_in_the_loop` + `hash_pinned:true` | `requires_runtime_adapter` | 0 |
| `stop_gate` só mecânico | `deterministic_barrier` | `native_script_preserved` | 0 |
| `subprocesso` | `subprocess_call` (extensão, D4) | `requires_runtime_adapter` | 0 |
| `mcp` | `mcp_call` (extensão, D4) | `requires_runtime_adapter` | depende |

Nós de **fan-out/fan-in** hoje implícitos (camada com mais de um nó) ganham `parallel_branch` e `barrier_router` quando houver barreira real. A triagem marcou 6 DAGs em `processos/` e 23 em `docs/dags/` com fan-out provável (heurística por dependências idênticas).

### 7.2 Campo a campo

| Legado | v5.2 | Regra |
| :-- | :-- | :-- |
| `name` | `dag_id` | slug em minúsculas, `^[a-z0-9][a-z0-9-]*$`. Já é o caso de `legoloop-<slug>`. |
| `version` 1.x/2.x | `version` 5.2.0 | Mantém a versão anterior em `metadata.legacy_version`. |
| `description` | `process_conformation_analysis.source_process_summary` | Cópia. |
| `nivel` | `metadata.nivel_legoloop` | Preservar. |
| `trigger` | `runtime_execution_policy.trigger` | Extensão (D4). |
| `execution_strategy.max_parallel_workers` | `runtime_execution_policy.max_parallel_workers` | Cópia; piso 2 se houver onda paralela. |
| `execution_strategy.rollback_*` | `retry_and_recovery.rollback_policy` | Mapear. |
| `upstream_signatures` | `metadata.upstream_signatures` | Preservar sha256. |
| `token_budget.max_prompt_tokens` | `context_budget.max_input_tokens` | Limitar a 32000. |
| `token_budget.max_completion_tokens` | `context_budget.llm_tokens_budget` | Nó determinístico = 0. |
| `output.artifact` + `output.gate` | `output_contracts` + `quality_gate` | Artefato vira contrato IR; gate vira `quality_gate`. |
| `context_in` / `context_out` | `input_contracts` / `output_contracts` | Um contrato por fronteira. |
| `routing{...}` | `routing` por nó (mantido) | Extensão; v5.2 não tem par. |
| `command` | `runtime_binding.script_ref` | `native_script_preserved`. |
| `depends_on` | `depends_on` + `wave` calculado | `wave = 1 + max(wave das dependências)`. |
| `id` | `id` + `legacy_id` | D6. |

Cada contrato IR é **derivado de um artefato real** (`output.artifact`), não inventado. O `required_fields` nasce do `schema` do nó quando ele existir. Quando não existir, o contrato nasce com `required_fields:["artifact_path","checksum_sha256"]` e é marcado `provisional`.

---

## 8. PLANO DE AÇÃO A: motores geradores

Princípios: um ticket por contexto, TDD estrito, nenhum commit sem pedido, gate `go test -count=1 ./...` e `go vet`, funções com até 35 linhas (regra do repositório).

### Fase 0: decisões e oráculo (1 ticket)

- A0.1 Registrar D1-D7 em INTENT e SPEC datados (`2026-12-10_INTENT_DAG_V5_2.md`, etc.), com stop-gates humanos.
- A0.2 Copiar os 4 arquivos da v5.2 para `schemas/dag.v5.2.schema.json` e `internal/dag/v5/oraculo/` (somente leitura). Registrar o sha256.
- **Aceite:** hashes gravados; D1-D7 aprovadas.

### Fase 1: contrato e validador em Go (núcleo)

- A1.1 Pacote `internal/dag/v5`: structs do documento v5.2 (`Document`, `Node`, `Cluster`, `Contract`, `RuntimePolicy`).
- A1.2 Validador Go com todas as regras do Python e as endurecidas (A1-A6): tier×contagem, QA independente, fluxo de contrato, `enforce_on_stages`, rotas, `hash_pinned`.
- A1.3 Teste em **duas suítes separadas** (corrige conflito entre D5 e D7, parecer externo, ajuste 1):
  - Suíte `base-v5.2`: só as regras que o Python já tem. Mesma entrada, mesmo `PASS/FAIL`, mesma lista de erros.
  - Suíte `endurecida-go`: regras A1-A6, A5 transitivo e extensões D4. Só Go. O Python não participa.
  - Se chegar uma v5.3 do oráculo (validada por nós), os casos migram da suíte `endurecida-go` para a `base`. A Fase 1 não espera a v5.3.
  - Extensões D4 (`subprocess_call`, `mcp_call`) ficam fora do enum do schema v5.2. Elas só passam na suíte `endurecida-go`.
- A1.2b **Fluxo de contrato transitivo** (parecer externo, ajuste 2): todo `input_contract` precisa ser emitido por **algum ancestral transitivo** do nó, não só por pai direto. Vale só para contratos IR. Caminhos externos entram pelo contrato de ingresso.
- A1.4 `Parse` detecta major 5 e delega. Dialeto legado fica intacto. Teste: todos os 152 DAGs atuais continuam parseando.
- **Aceite:** `go test ./internal/dag/...` verde; os 152 DAGs legados inalterados; template v5.2 resolvido passa nos dois validadores.

### Fase 2: gerador a partir do `Processo`

- A2.1 Estender `processo.Etapa` com: `ExecutionType`, `Wave` (calculado), `Cluster`, `ContratosIn/Out`, `LLMBudget`, `MaxInput`, `HITL`.
- A2.2 `ClassificarEtapa(e) ExecutionType`: regra **determinística** (script→deterministic; gate humano→HITL; resto→agentic). O LLM só decide o que não for decidível por regra.
- A2.3 `dagV5De(p, ord)` ao lado de `dagDe`. O gerador legado **não é removido**.
- A2.4 `Projetar` ganha flag `Dialeto` (`legado`|`v5.2`|`ambos`). `Verificar` passa a conferir 7 projeções (inclui o DAG v5.2) com os IDs resolvidos por alias.
- A2.5 Dimensionamento: calcular `complexity_tier` e escrever `atomic_decomposition_rationale` por regra; recusar quando a contagem contradiz o tier.
- **Aceite:** para cada fixture em `internal/golden/testdata/processos/`, o DAG v5.2 gerado passa no validador Go e no Python.

### Fase 3: SPEC, PLAN e ROUTE

- A3.1 `specgen`: emitir o bloco `process_conformation_analysis`.
- A3.2 `plangen`: ticket ganha `contrato_in`, `contrato_out`, `wave`. `route.v2` evolui para `route.v3` (aditivo; v2 continua lido).
- A3.3 `routedag.Converter`: aceitar ROUTE v3 e emitir o DAG v5.2. Manter o caminho v1/v2.
- **Aceite:** a cadeia ROUTE→DAG é determinística (mesma entrada, mesmo hash).

### Fase 4: fábrica e fechamento

- A4.1 `fabricar`: o flag `--dialeto` (padrão `legado` até a Fase 7). Camada 4 passa a produzir o v5.2 quando ligado.
- A4.2 `fechar`: etapa 4 chama o validador v5.2 quando o DAG declara major 5. Paridade Skill×DAG resolve por `id` ou `legacy_id`.
- A4.3 `exigirTriagem` e `triagem.Conferir` resolvem por alias.
- **Aceite:** `legoloop fabricar --dry-run --dialeto v5.2` e `legoloop fechar` passam num processo de teste.

### Fase 5: runtime (honestidade primeiro)

A v5.2 manda marcar `requires_runtime_adapter` onde o runtime não existe. Fazemos igual. Ordem por valor e risco:

- A5.1 `wave` e `max_parallel_workers`: o runner já calcula camadas. Só validar a igualdade entre `wave` declarado e camada real. Baixo risco.
- A5.2 `context_budget` e `llm_tokens_budget=0`: ligar ao `token_budget.go`. Nó determinístico que tente chamar LLM aborta (andon cord).
- A5.2b **Contrato de contexto hermético** (parecer externo, ajuste 3). Hoje `orchestrix_hermetic` é só rótulo. Testes obrigatórios no `orchestrix`:
  - O prompt de um nó contém **apenas** `ContextIn`, `Inputs`, ferramentas autorizadas e o prompt mínimo. Teste com histórico pai plantado: o texto plantado não pode aparecer no prompt.
  - `inherit_parent_history:false` e `allow_full_repo_scan:false` são lidos do documento e **recusam** nó que tente o contrário.
  - O teto `max_input_tokens` de nó agêntico é respeitado (abort ou truncate). O `runner.go:409` já cobre `max_prompt_tokens`; falta mapear `max_input_tokens`.
  - Enquanto o teste não existir, `runtime_binding` do isolamento fica `requires_runtime_adapter`.
- A5.3 Idempotência: chave `sha256(run_id:node_id:contract_version:input_ir_digest)` com cache em SQLite WAL. Hoje não existe.
- A5.4 HITL com `hash_pinned`: aprovação grava o sha256 do artefato aprovado; mudança do artefato invalida a aprovação.
- A5.5 Circuit breaker e retry exponencial com jitter por nó.
- A5.6 Observabilidade: OTel 1.x com W3C-TraceContext. **Maior custo**: o `go.mod` não tem OpenTelemetry hoje. Avaliar dependência nova; começar por exportador `structured_jsonl_audit_log` que já cabe no runner.
- **Aceite por item:** teste de contrato que prova o comportamento; `runtime_binding` só vira `implemented` com o teste verde.

### Fase 6: Studio, templates, docs

- A6.1 `docs/templates/TEMPLATE_DAG_V5_2.json` (com HITL de exemplo, corrigindo o achado A1) e atualizar o README de `docs/dags` (cita v1).
- A6.2 `DerivarStudio` lê o dialeto v5.2.
- A6.3 Lei nova em `AGENTS.md` (ponteiro curto, teto 24000 B) e atualização da skill `legoloop-fabricar` e do `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`.

### Fase 7: virada

- A7.1 Padrão do `fabricar` passa a `v5.2` depois que a Fase 8 (legados) atingir a meta.
- A7.2 Congelar o gerador legado em modo somente leitura por 1 ciclo. Depois remover o ramo morto.

---

## 9. PLANO DE AÇÃO B: processos legados

Regra-mãe: **nunca editar o legado no lugar sem prova de equivalência.** O processo legado continua executando até o v5.2 dele passar. Ferramenta única: `legoloop migrar-v5` (dry-run por padrão), sobre `internal/migrar` que já existe.

### B0 Inventário e triagem (uma vez)

- Emitir `docs/reports/..._INVENTARIO_DAG_V5_2.json` com, por DAG: caminho, nós, tipos, IDs incompatíveis, tier, bloqueios (1 nó, subprocesso, mcp, trigger), último commit, REPORT associado.
- Classificar cada DAG em quatro classes:
  - **C1 Vivo e canônico** (`processos/*` em uso): migrar.
  - **C2 Espelho** (13 de `docs/dags/`): **regenerar** a partir do processo. Nunca migrar à mão.
  - **C3 Ordem de serviço histórica** (cerca de 64 de `docs/dags/`): **não migrar.** Marcar como `arquivado_v2` no índice. São registro, não produto.
  - **C4 Exemplo e canal** (11): migrar como fixtures didáticas, depois dos C1.
- **Aceite:** inventário gerado por script; contagens batem com a Seção 4.1; classe atribuída a 100% dos 152.

### B1 Pré-requisitos por DAG

- **26 DAGs de 1 nó**: decidir um a um. Opção A: ganham nó de ingresso e nó de manifesto (padrão do template, vira 3 nós `micro`). Opção B: ficam como peça única fora do v5.2 (`peca_unica.go` já trata esse caso). **Recomendação: B** para peças únicas, A só se o processo for crescer.
- **IDs**: gerar a tabela `legacy_id → id` por processo (`n01_..`), gravada em `processos/<slug>/ids.v5.json`. Um ID novo nunca reutiliza texto de outro.
- **Estado**: reescrever `triagem.json`, `memoria_execucao.json`, `anticorpos.json`, `progresso.json` com os IDs novos **mantendo** `legacy_id`. Backup `.legoloop-bak` (convenção já usada).

### B2 Ondas de migração (da menor para a maior superfície)

| Onda | Alvo | Qtde aprox. | Motivo da ordem |
| :-- | :-- | --: | :-- |
| 0 | Piloto: 1 processo `micro` com `script` + `skill` + 1 `stop_gate` | 1 | Prova o caminho ponta a ponta. |
| 1 | `processos/` micro (3-7 nós) sem `subprocesso` | cerca de 30 | Maioria, menor risco. |
| 2 | `processos/` standard (8-18) | 8 | Introduz fan-out e `parallel_branch`. |
| 3 | `processos/` com `subprocesso` | cerca de 20 (49 nós) | Dependem da extensão D4 e da migração dos filhos primeiro (ordem topológica entre processos). |
| 4 | Espelhos C2 | 13 | Regeneração automática. |
| 5 | Exemplos e canais C4 | 11 | Fixtures. |

(As quantidades da ordem 1 e 3 são estimativas por faixa de tamanho; o inventário B0 as confirma.)

### B3 Procedimento por processo (receita)

1. `legoloop migrar-v5 <slug> --dry-run`: mostra o v5.2 proposto e o diff semântico.
2. Gerar `pipeline.dag.v5.json` **ao lado** do legado (não sobrescreve).
3. Validar nos dois validadores (Go e oráculo Python).
4. **Prova de equivalência:** o conjunto de artefatos de saída e os gates do v5.2 cobrem 100% dos `output.artifact` e `output.gate` do legado. Falta de cobertura reprova.
5. Rodar o processo no fixture dourado (`fixture_3s.mp4` e afins) nos dois dialetos. Mesmos artefatos, mesmos hashes onde determinístico.
6. Stop-gate humano `[1] seguir | [2] personalizar | [0] cancelar` antes do **swap**.
7. Swap atômico: legado vai para `pipeline.dag.legacy.json`, v5.2 vira `pipeline.dag.json`. Reverter é um `mv`.
8. Atualizar skill, manual, livro e `AGENTS.md`. Rodar `legoloop fechar`.

### B4 Critérios de saída da refatoração

- 100% dos C1, C2 e C4 em v5.2, validados nos dois validadores.
- Zero `Parse` quebrado: `go test -count=1 ./...` verde.
- `legoloop fechar` verde em todos os processos migrados.
- C3 listado e marcado `arquivado_v2` com motivo.
- Relatório final com contagens antes/depois.

---

## 10. Riscos e anticorpos

| Risco | Impacto | Mitigação |
| :-- | :-- | :-- |
| Renomear ID quebra triagem, memória, paridade e SPEC/PLAN | Alto | D6 (alias). Teste que falha se algum arquivo de estado referencia ID inexistente. |
| Parser aceitar v5.2 e afrouxar o legado | Alto | Detecção por major. 152 DAGs legados como suíte de regressão obrigatória. |
| Validador permissivo dá falsa segurança | Alto | Endurecer (D7). Paridade com o oráculo **e** testes negativos próprios. |
| Runtime declarar capacidade que não existe | Alto | `requires_runtime_adapter` honesto. Só vira `implemented` com teste. |
| Dependência OTel em Go | Médio | Começar por JSONL estruturado; decidir a dependência num ticket próprio. |
| Dois formatos no mesmo nome de arquivo | Médio | D1(b): um `Parse`, dois dialetos, detecção explícita. |
| Migrar histórico sem valor (C3) | Médio | Classe C3 não migra. |
| Contratos IR inventados | Médio | Contrato derivado de artefato real; marcador `provisional`. |
| Tamanho do `AGENTS.md` | Baixo | Só ponteiro; detalhe fica neste REPORT e na SPEC. |

---

## 11. Melhorias sugeridas (a cada ticket, conforme a regra)

1. Devolver à origem da v5.2 os achados A1-A6 (e a extensão D4) com testes que os reproduzem.
2. Gerar o JSON Schema condicional (`if/then`) para o schema cobrir as invariantes que hoje só o Python cobre.
3. Calcular `wave` automaticamente no gerador. Ninguém digita `wave` à mão.
4. Painel no Studio com o custo estimado por nó (tokens zero vs. agêntico) usando `context_budget`.
5. Um comando `legoloop dag-v5 explain` que mostra por que o tier, o `execution_type` e o `wave` foram escolhidos.
6. Fixar um orçamento de custo por execução (`budget_governance`) já na Fase 2, mesmo antes do runtime aplicá-lo.

---

## 12. Ordem e esforço relativo

| Fase | Depende de | Esforço relativo | Risco |
| :-- | :-- | :-- | :-- |
| 0 Decisões | - | P | Baixo |
| 1 Validador e parser | 0 | M | Médio |
| 2 Gerador | 1 | G | Médio |
| 3 SPEC/PLAN/ROUTE | 2 | M | Médio |
| 4 Fábrica e fechamento | 2, 3 | M | Médio |
| 5 Runtime | 1 (paralela às 2-4) | GG | Alto |
| 6 Studio e docs | 2 | P | Baixo |
| B0 Inventário | 1 | P | Baixo |
| B1-B3 Migração | 2, 4 | G | Médio |
| 7 Virada | B4 | P | Médio |

Caminho crítico: 0 → 1 → 2 → 4 → B1-B3 → 7. A Fase 5 (runtime) corre em paralelo e não bloqueia a geração, porque a v5.2 aceita `requires_runtime_adapter`.

Esforço é relativo (P < M < G < GG), sem estimativa em horas: não há base medida para converter.

---

## 13. Revisão 2026-12-10: parecer técnico externo (3 ajustes)

Cada ajuste foi conferido no código e nos dados antes de entrar no plano.

| Ajuste | Veredito | Prova | Onde entrou |
| :-- | :-- | :-- | :-- |
| 1. Conflito D5 × D7 (paridade exata × validador endurecido) | **Procede.** O plano original pedia paridade total e endurecimento no mesmo teste. | Seção 8, A1.2 e A1.3 originais. | A1.3 virou duas suítes. A v5.3 não bloqueia a Fase 1. |
| 2. Fluxo de contrato deve ser transitivo | **Procede, com dado.** Nos 152 DAGs: 323 dependências de contexto são de pai direto e **38** vêm de ancestral não direto. Regra só de pai direto rejeitaria os 38. | `transitivo.py` sobre `processos/` e `docs/dags/` (scratchpad). | A1.2b. |
| 3. Fechar o laço hermético | **Procede e é mais forte que o descrito.** O rótulo `orchestrix_hermetic` não é lido pelo `orchestrix`. Corrigi a Seção 2, que antes tratava o rótulo como se fosse garantia. | `git grep orchestrix_hermetic`; `prompt.go:35-36`; `runner.go:409`. | A5.2b e linha de isolamento da Seção 2. |

### 13.1 Achado novo trazido pelo dado

**25 dependências de contexto apontam para um produtor que não é ancestral do nó.** O nó lê um artefato cujo produtor pode rodar depois dele ou em paralelo. Isso é um risco de ordem já presente no acervo legado. A regra transitiva da v5.2 endurecida vai reprovar esses casos.

Consequência para o plano B:

- B0 lista os 25 casos no inventário, com DAG, nó e produtor.
- B1 corrige cada um **antes** da migração: adicionar `depends_on` ou remover o `context_in`. A correção vai para o legado e para o v5.2.
- Os 1817 `context_in` sem produtor no mesmo DAG são entradas externas (arquivos do projeto). Eles entram pelo contrato de ingresso, e a regra não os cobre.

Limite da medição: o script casa `context_in` com `output.artifact` por igualdade exata de caminho. Casos com variável ou curinga contam como externos. O número 25 é piso, não teto.

### 13.2 Sobre a oferta da Tríade v5.3

A oferta é útil e não conflita com o plano. Condições:

1. A v5.3 entra como entrada da Fase 0, não como pré-requisito. A Fase 1 já tem a suíte `endurecida-go`.
2. Antes de virar oráculo, a v5.3 passa pelo mesmo teste que fizemos na v5.2: rodar o validador no template e nos casos negativos de A1-A6.
3. O hash sha256 da v5.3 é gravado na A0.2, como o da v5.2.

## 14. Análise da Tríade v5.3 (2026-12-10)

Hashes sha256 gravados (origem: Desktop/OUTROS/2026-12-10/DAG--v5.0):

- validate_dag_ir_v5.3.py: 75bc64b9c641797b50fc56a0e787fedb75dab9cc67f4fee04509c7f65d63532f
- dag-ir-v5.3.schema.json: cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a
- mandatory-rules.md: 6c08737e574b507aa9eab81d1250659fff7eea3921b12fd28b88491917796144
- pipeline.dag.ir.v5.3.template.json: fbdfc4df1c6861d8a98a4e2efa220bde593feb066ca52e58a37dad52b5fe11ab

Provas executadas:

- Template com --allow-placeholders: PASS (3 nós, 3 contratos). O achado A1 da v5.2 está corrigido.
- Template sem a flag: FAIL só por placeholders e bloco _harness (comportamento correto).
- A5 transitivo, A3 tier, A6 rotas, D4 (subprocess_call, mcp_call) e D6 (legacy_id) existem no validador.

Lacunas encontradas (paridade validador × schema):

- L1: JSON sem observability ou dynamic_routing_engine dá KeyError (validate_dag_ir_v5.3.py:77), sem status FAIL. O retorno antecipado da linha 70 não lista essas duas chaves.
- L2: nó sem quality_gate passa no validador; o schema exige o campo.
- L3: nó sem runtime_binding passa no validador; o schema exige o campo.
- L4: trigger.type inválido ('banana') passa no validador; o schema tem enum.
- L5: nenhuma regra checa campos de mcp_call (servidor, ferramenta) nem de subprocess_call (comando). O Parse do LegoLoop exige esses campos.
- L6: legacy_id não tem checagem de unicidade. D6 exige alias sem colisão.
- L7: tier micro exige 3 nós ou mais. Os 26 DAGs de 1 nó e os 20 de 2 nós do legado não cabem em nenhum tier.

Consequência: a suíte base-v5.2 da Fase 0 usa o Python como oráculo apenas onde o Python é completo. L1-L6 entram na suíte endurecida-go (D7), não na paridade.

## 15. Templates da Fase 6: tabela arquivo → ação (2026-12-10)

Detalha A6.1. Base: leitura e grep de cada arquivo em `docs/templates` e `internal/studio`.

Correção: a lista de 14 JSON que dei antes estava inflada. Seis deles não são dialeto DAG e saem da refatoração.

### 15.1 Refatorar (8 arquivos existentes + 1 novo)

| Template | Evidência | Ação |
|---|---|---|
| `TEMPLATE_DAG.json` | schema_version 2; trigger manual; nós script, skill, subprocesso e stop_gate | Manter como exemplo do dialeto legado v2. Acrescentar nota apontando o novo template. |
| `TEMPLATE_DAG_V5_2.json` (NOVO, nome do A6.1) | A6.1 | Criar a partir do template v5.3 (oráculo aceito na Seção 13), com HITL de exemplo, `legacy_id` e `trigger`. |
| `TEMPLATE_DAG_LEGOPRESS.json` | 5 nós (skill e script); trigger; sem `schema_version` | Declarar `schema_version` e gerar a variante v5.2 com `legacy_id` nos IDs atuais. |
| `TEMPLATE_DAG_VIDEOREA.json` | 12 nós (script, skill, 3 stop_gate); sem `schema_version` | Idem. Cada stop_gate vira HITL (se o gate tem `prompt()`) ou `conditional_gate`. |
| `TEMPLATE_ROUTE.json` | schema_version 2; 5 nós (2 unit_no, 2 stop_gate, 1 subprocesso) | Acrescentar os campos v5.2 que o `routedag.Converter` passar a emitir. Muda junto com o conversor. |
| `TEMPLATE_ROUTE_LEGOPRESS.json` | 6 nós (5 unit_no, 1 stop_gate); sem `schema_version` | Idem, mais declarar `schema_version`. |
| `TEMPLATE_PIECE_UNIT.json` | schema_version 2; trigger; nó unit_no | Mostrar o mapeamento unit_no → agentic_cluster com `context_budget`. |
| `TEMPLATE_PIECE_PROCESSO.json` | schema_version 2; nós skill e stop_gate | Mostrar skill → agentic_cluster e stop_gate → HITL. |
| `TEMPLATE_PIECE_LOOP.json` | `$schema` dag.v2.json; 2 nós skill (n01_spec, n02_plano); gate com `prompt()` no n02 | O nome sugere laço, mas o conteúdo é SPEC → PLAN com aprovação humana. Mapear o `prompt()` para nó HITL. |

### 15.2 Não mudam

| Template | Evidência | Motivo |
|---|---|---|
| `TEMPLATE_PIECE_GATE.json` | `gate-recipe.v2`; receitas mechanical, artifact, schema, human | Não é DAG. As receitas alimentam o `quality_gate`; formato intacto. |
| `TEMPLATE_PIECE_MCP.json` | descritor de servidor (`mcpServers`, `tools`) | Não é DAG. Fora do escopo. |
| `TEMPLATE_TRIAGEM.json`, `TEMPLATE_ANTICORPOS.json`, `TEMPLATE_MEMORIA_EXECUCAO.json` | schema próprio: `triagem.v1`, `anticorpos.v1`, `memoria_execucao.v1` | Não são DAG. Fora do escopo. |
| `internal/studio/templates.json` | catálogo de composições com `block` e `edges`, sem `type` de nó | Outro formato. Arquivo intacto; rodar `internal/studio/templates_test.go` como regressão. |
| `TEMPLATE_SPEC`, `PLAN`, `INTENT`, `REPORT`, `HANDOFF`, `INTERVIEW` (.md) | `schema_version: 2` é a versão do documento do sexteto (`docs/templates/README.md:35`) | Não é versão de DAG. Sem mudança. |

### 15.3 Testes e docs

- `dag_parse_test.go` recebe o caso do template novo.
- `templates_test.go`, `sexteto_test.go` e `unit_template_test.go` rodam como regressão.
- `docs/templates/README.md:187` cita `dag.v1.json`: atualizar para o dialeto v5.
- Aceite: `go test ./docs/templates/...` verde; o template novo passa no `validate_dag_ir_v5.3.py` e no validador Go (suíte base-v5.2).

## 16. Inclusões ao plano (2026-12-10)

Todas têm prova nesta sessão e entram na SPEC da Fase 0 ou nas fases indicadas.

| # | Inclusão | Prova | Destino |
|---|---|---|---|
| I1 | O teste de paridade fixa o sha256 da v5.3 (`75bc64b9...` no validador). Se o hash mudar, o teste falha e exige reaceite. | Seção 14, hashes gravados | Fase 0 |
| I2 | O validador Go devolve FAIL, nunca pânico, para JSON sem `observability` ou `dynamic_routing_engine`. | `validate_dag_ir_v5.3.py:77`, `KeyError` reproduzido | Fase 0, suíte endurecida-go |
| I3 | Os templates sem `schema_version` (LEGOPRESS, VIDEOREA, ROUTE_LEGOPRESS, PIECE_LOOP) passam a declarar o campo. | Seção 15.1 | Fase 6 |
| I4 | O template novo nasce do `Processo` Go (D2). Um teste de deriva compara o template gerado com o arquivo em `docs/templates` e com o validador. | D2; Seção 15.1 | Fase 6 |
| I5 | O B1 corrige, antes da migração, as 25 dependências de contexto com produtor não ancestral. | Seção 13.1 | Plano B, B1 |

## 17. Auditoria exaustiva (2026-12-10): riscos, lacunas e inclusões I6-I14

Método: harness Python com 51 mutações do template v5.3 resolvido, comparando validador (`validate_dag`) contra schema (`jsonschema` 4.26). Fonte: `scratchpad/harness_v53.py`, saída `harness_out.json`. Taxonomia medida com `tools/taxlinter` compilado.

### 17.1 Resultado do harness (51 casos, 23 divergências)

- Validador pega A1, A2, A3, A5 (descendente e contrato não registrado), A6 (rota, default, estágio TDD), onda, ciclo, zero-token, `max_input` 40000/0, HITL sem hash, remediação (5 ciclos, destino ruim), eval sem guardrail, cluster morto, hermético (3 chaves), idempotência, TDD, OTel, W3C, um contrato só, workers 1 com onda paralela. Todos FAIL corretos.
- Fluxo transitivo A5 correto: ancestral e pai+avô passam.
- O schema sozinho NÃO pega nenhuma regra semântica (23 divergências). Conclusão: o schema é só estrutural; o validador é a autoridade. Confirma AJ1.

### 17.2 CRASH do validador (5 casos): lacuna L8

- `max_input_tokens` string: `TypeError`.
- `observability` ausente: `KeyError`.
- `dynamic_routing_engine` ausente: `KeyError`.
- `nodes` com itens não objeto: `AttributeError`.
- `wave` string: `TypeError`.
- Efeito: o gate cai com traceback em vez de erro legível. O validador Go deve devolver erro tipado nesses 5 casos. O teste Go deve exigir mensagem, nunca pânico.

### 17.3 O validador passa e o schema reprova: lacuna L9

- `version` = 5.2.0, `dag_id` inválido, nó sem `quality_gate`, nó sem `runtime_binding`, nó sem `name`, `trigger.type` inválido.
- Efeito: o validador Python sozinho aprova DAG malformada. O validador Go deve cobrir estas 6 regras estruturais por código (sem biblioteca de schema).

### 17.4 Os dois aprovam o que deveria falhar: lacunas L10 e L11

- L10: `legacy_id` duplicado entre dois nós passa. Quebra D6 (alias único). O Go deve exigir unicidade.
- L11: `mcp_call` sem `server`/`tool` passa. O Go deve exigir os campos do descritor.
- `subprocess_call` com `llm_tokens_budget` > 0 falha corretamente (zero-token).

### 17.5 Risco de taxonomia (Lei #15): I10

- O CI roda `go run ./tools/taxlinter internal cmd loops skills docs/templates` (`.github/workflows/ci.yml:37-38`). `docs/` fora de `docs/templates` não é varrido; `docs/templates` tem zero tolerância.
- Arquivos v5.3 medidos: `mandatory-rules.md` 4x `pipeline`; `dag-ir-v5.3.schema.json` 2x `loop`; `pipeline.dag.ir.v5.3.template.json` 1x `pipeline` e 2x `task`.
- Efeito: copiar o template v5.3 para `docs/templates/` ou `internal/` quebra o CI. Obrigatório: ao criar `TEMPLATE_DAG_V5_2.json` trocar por termos aprovados (Processo, Nó) ou registrar exceção em `tools/taxlinter/exceptions.go` só para contrato externo (ex.: nome de arquivo `pipeline.dag.ir...`).
- Chaves do JSON Schema que o oráculo exige (se `loop` for chave do contrato v5.3) pedem exceção por arquivo, nunca troca de chave: trocar quebraria o hash do oráculo.
- REPORT, INTENT e SPEC desta adequação: `fase` 7/18/25x, `pipeline`, `fluxo`, `loop`, `bloco`. Fora do escopo do CI; aceitável, mas o relatório fica fora do padrão. Decisão: aceitar nos documentos de `docs/reports|specs|intents`, proibir em `docs/templates`, `internal`, `skills`.

### 17.6 Inclusões novas

- I6: não usar `gate.ValidateJSONSchema` com o schema v5.3. Ele ignora `enum`, `pattern`, `minItems`, `maximum`, `exclusiveMinimum`, `minLength`, `patternProperties`, `additionalProperties`, `if/then/allOf` (`internal/gate/schema.go`). Um aval dele seria falso.
- I7: versionar fixtures negativos em `internal/dag/v5/testdata/` (51 mutações como JSON). Não deixar no scratchpad.
- I8: traduzir as 51 mutações em tabela de testes Go (nome, entrada, erro esperado). Meta: 100% dos casos com a mesma decisão PASS/FAIL do Python.
- I9: oráculo opcional do schema via Python `jsonschema`, só em teste com `skip` quando o Python faltar. Nunca no caminho de execução.
- I10: controle de taxonomia nos arquivos novos (17.5) com teste que roda o `taxlinter` em `docs/templates`.
- I11: validador Go nunca entra em pânico. Teste de fuzz curto (`testing.F`, 30 s) sobre `Parse` v5 com mutações aleatórias do template.
- I12: `mandatory-rules.md` vira regra viva só como oráculo. Os ids A1-A6 mapeiam para códigos de erro Go estáveis (`ErrV5A1`...`ErrV5A6`).
- I13: o `verificar-oraculo` roda no `fechar` do ticket da Fase 0 e em CI. Hash divergente bloqueia.
- I14: gate de CRLF. `.gitattributes` já tem `* text=auto eol=lf`, mas o hash do oráculo deve ser calculado sobre bytes LF. O teste normaliza `
` antes do hash e registra isso.

### 17.7 Condição da Seção 13.2 cumprida

O validador foi validado nos casos A1-A6 (e em 45 outros) com o harness de 51 casos. Resultado: A1-A6 corretos; 5 CRASH e 6 aprovações indevidas registrados como L8 e L9; L10 e L11 novas.
