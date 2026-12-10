---
id: SPEC-adequacao-dag-v5-fase-2
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-2]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E04.3, AC-E05.1, AC-E05.2, AC-E06.1, AC-E06.2, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 📋 SPEC: Fase 2 da adequação à DAG IR-First v5 (gerador a partir do `Processo`)

> **Status:** Aprovada (Stop-Gate 02, 2026-12-10; D11 a D17 aceitas como estão)  
> **Data:** 2026-12-10  
> **Versão:** 0.1.0  
> **Autor:** Claude Code  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 2  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-2.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-2.md)  
> **Alvo Primário:** `internal/processo` (arquivos novos `v5_*.go`; alteração aditiva em `processo.go` e `projecoes.go`)  
> **Consome:** INTENT APPROVED (Stop-Gate 01, P1 a P4 aceitas) · **Produz:** PLAN e ROUTE da Fase 2  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`, só biblioteca padrão. Nenhuma dependência nova.
2. O validador `internal/dag/v5` é a autoridade. O gerador chama `v5.Validar(dados, v5.Opcoes{})` e recusa o que ele reprova.
3. O gerador escreve o documento como árvore genérica (`map[string]any`), não como `v5.Document`. O `Document` da Fase 1 não tem `max_parallel_subagents`, `retry_and_recovery` nem `budget_governance` (`internal/dag/v5/documento.go`, struct `Politica`). Gravar por ele descartaria campos que o validador exige (`secoes()` em `estrutura.go`).
4. A saída é determinística: sem relógio, sem `math/rand` e sem depender da ordem de mapa. `encoding/json` ordena as chaves de mapa; a lista de nós segue `Processo.Ordem()`.
5. O pacote `processo` já importa `internal/dag`. Importar `internal/dag/v5` não cria ciclo, porque o `v5` não importa o `processo`.
6. Sem variável global mutável e sem `regexp` global novo. Funções com até 35 linhas. Sem os termos proibidos pela taxonomia em código e comentários (`fase`, `pipeline`, `loop`, `fluxo`, `task`, `bloco`, `capacidade`, `estágio`, `módulo`).
7. O gerador não faz E/S. Não lê o `Esquema` do artefato; só propaga o caminho dele.
8. Um nó v5 por etapa. O gerador não inventa nó de ingresso nem de manifesto (INTENT, P2).

---

## 2. Fronteiras de Ação

### ✅ Sempre
* Todo DAG v5 emitido passa em `v5.Validar` antes de sair. Se não passa, o gerador devolve erro e nenhum byte.
* Todo campo novo da `Etapa` e do `Projecoes` é aditivo, com `omitempty`.
* Todo teste novo nasce vermelho antes do código (Red, depois Green).

### ⚠️ Perguntar antes
* Mudar a assinatura de `Projetar`, `Verificar` ou de qualquer um dos 7 pontos de chamada.
* Gravar DAG v5 em `processos/<slug>/` ou em `docs/dags/`.

### 🚫 Nunca
* Editar `internal/dag/v5/` (exceto defeito do validador achado pelo gerador, com teste e registro), `internal/dag/parse.go`, `internal/dag/v2.go`, o oráculo ou o schema.
* Mudar um byte da saída do `Projetar` atual.
* Inventar `execution_type`, contrato ou nó que o `Processo` não declara.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `Etapa` ganha o campo opcional `Execucao`. `Processo.Validate` recusa valor fora do conjunto declarável e a combinação com `Compoe`. Os 5 `*.processo.json` atuais seguem válidos. | A2.1, P1 |
| R2 | `ClassificarEtapa(e Etapa) string` é pura e devolve o `execution_type`. | A2.2, P1 |
| R3 | `GerarDAGV5(p Processo) ([]byte, error)` gera o documento v5 completo, determinístico, validado. | A2.3 |
| R4 | `wave`, `complexity_tier`, `parallelism_opportunities_detected` e `atomic_decomposition_rationale` saem do grafo e da contagem, por regra. | A2.5 |
| R5 | Processo com menos de 3 etapas falha com `ErrV5Pequeno`, sem DAG parcial. | P2, F3 |
| R6 | `ProjetarV5(p, now)` chama `Projetar` e acrescenta `DAGV5` e `DAGV5Nome` em `Projecoes`. `Projetar` não muda. | A2.4, P3 |
| R7 | `(*Projecoes).VerificarV5(p)` prova que o DAG v5 lista as mesmas etapas, por `legacy_id`, na mesma ordem. | A2.4, F5 |
| R8 | Os testes cobrem o corpus (P4), o determinismo e a paridade com o Python (com `skip`). | A2.6, P4 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D11 | Geração por árvore genérica | O gerador monta `map[string]any` e serializa com `json.MarshalIndent(..., "", "  ")` mais `\n`. Blocos fixos (política, observabilidade, roteamento, registro) saem de funções pequenas e puras, com os valores do template resolvido do oráculo. | Premissa 3. O `Document` perderia campos obrigatórios. |
| D12 | IDs | `id` = `n` + dois dígitos (três se houver mais de 99 etapas) + `_` + slug. O slug usa o id da etapa em minúsculas, troca todo caractere fora de `[a-z0-9]` por `_`, junta repetições e apara as pontas. Slug vazio vira `etapa`. `legacy_id` recebe o id original da etapa (D6). | O prefixo numérico evita colisão. O padrão é `^n[0-9]{2,3}_[a-z0-9_]+$` (`campos.go`). |
| D13 | `Execucao` e classificação | Valores declaráveis: `deterministic`, `deterministic_barrier`, `human_in_the_loop`, `agentic_cluster`. Etapa com `Compoe` vira `subprocess_call` e não aceita `Execucao`. Vazio e sem `Compoe` vira `agentic_cluster`. `mcp_call`, `parallel_branch`, `barrier_router`, `conditional_gate` e `async_sandbox_eval` não são declaráveis nesta fase e a validação os recusa com mensagem clara. | `mcp_call` exige `server` e `tool`, que a `Etapa` não tem. Os outros exigem desenho de fan-out e de eval fora do escopo. |
| D14 | Cluster e `runtime_binding` | Um cluster por tipo de execução presente: `cluster_deterministic` (deterministic, deterministic_barrier, subprocess_call), `cluster_agentic` (agentic_cluster), `cluster_human` (human_in_the_loop). Só emite o cluster que tem nó (o validador reprova cluster morto, `referencias.go`). `runtime_binding.status` é sempre `requires_runtime_adapter`, e `script_ref` recebe `skills/<peca>` (ou o `Compoe`). | Honestidade: não existe runtime v5 (REPORT mestre, Seção 2). A Fase 5 muda o status com teste. |
| D15 | Contratos IR | Um contrato de saída por nó, nomeado `N<NN><Pascal(slug)>IR@<versao do processo>`, que casa `^[A-Za-z0-9_]+IR@[0-9]+\.[0-9]+\.[0-9]+$` (`schema:243`). `input_contracts` do nó = contratos de saída das dependências diretas (o que torna o fluxo transitivo, regra A5, verdadeiro por construção). Corpo: `required_fields` = `[artifact_path, checksum_sha256]`; `preconditions` = `<dep>.valid` de cada dependência; `postconditions` = `[integrity_verified]`; `failure_policy` = `retry_then_escalate`. Com `Produz.Esquema` preenchido, o corpo ganha `schema_ref` com o caminho; sem ele, ganha `provisional: true`. | REPORT mestre, Seção 7.2. Não lê arquivo (premissa 7). |
| D16 | Orçamento e gate | `deterministic`, `deterministic_barrier`, `subprocess_call` e `human_in_the_loop`: `llm_tokens_budget` 0 e `max_input_tokens` 0. `agentic_cluster`: `max_input_tokens` 10000 e `llm_tokens_budget` 3000, os mesmos valores que o gerador legado grava (`projecoes.go`, `adicionarMetadadosCognitivos`). `human_in_the_loop` leva `hash_pinned: true`. `quality_gate` = `{type: gate_expression, min_score: 1.0, expression: <Gate da etapa>}`. | Regras A1 e A4 (`governanca.go`, `orcamento.go`). Sem número novo inventado. |
| D17 | API e metadados | `GerarDAGV5` não usa relógio. `metadata.created_at` = `p.CriadoEm` em UTC, formato RFC 3339. `metadata` guarda `legacy_name`, `legacy_version` e, se houver, `nivel_legoloop` (D3). `ProjetarV5` nomeia o arquivo trocando `.json` por `.v5.json` em `DAGNome`. | Determinismo. Mapeamento do REPORT mestre, Seção 7.2. |

---

## 5. Contrato do Documento Gerado

Campos de topo: `dag_id` = `p.Nome`; `version` = `5.3.0`; `architecture_pattern` = texto do template; `status` = `draft`.

`process_conformation_analysis`:
* `source_process_summary` = objetivo limpo (`limpo(p.Objetivo)`).
* `complexity_tier`: `micro` para 3 a 7 etapas, `standard` para 8 a 18, `enterprise` para 19 ou mais (`faixaTier` em `orcamento.go`).
* `atomic_decomposition_rationale`: texto por regra com a contagem de etapas, o tier, a faixa, o número de ondas e o `nivel` quando declarado. A coerência `nivel` × `tier` entra aqui como informação e não como erro.
* `parallelism_opportunities_detected` = existe onda com mais de um nó.
* `requires_human_approval_gates` = existe etapa `human_in_the_loop`.
* `requires_independent_qa` = `false`. A `Etapa` não declara QA, e o gerador não inventa nem nó de remediação.

`runtime_execution_policy`: `engine_target` = `legoloop`; `trigger` = `{type: manual}` (o gerador legado emite `manual`, `projecoes.go:125`); `max_parallel_workers` = 4; `max_parallel_subagents` = 8; `context_isolation_policy` = `hermetic_ir_only`, `inherit_parent_history` false, `allow_full_repo_scan` false; `tdd_policy.enforce_on_stages` = ids v5 dos nós `agentic_cluster` (lista pode ficar vazia); demais chaves do template.

`dynamic_routing_engine`: duas rotas (`route_a_primary`, `route_b_safe_fallback`) e duas regras (`select` e `default`), todas apontando para rota existente (A6).

`ir_contract_registry`: `registry_version` 5.3.0, `enforcement_mode` `strict_executable_boundary`, `hash_algorithm` `sha256`, um contrato por nó (D15).

Ondas: raíz tem `wave` 0 (como o template, `01_base_resolvido.json`); nó com dependências tem `1 + max(wave das dependências)`. O cálculo segue `Processo.Ordem()`.

---

## 6. Erros

| Sentinela | Quando |
| :-- | :-- |
| `ErrV5Pequeno` | O processo tem menos de 3 etapas. Embrulhado com `ErrInvalido`: `errors.Is` vale para os dois. |
| `ErrV5Invalido` | O documento gerado reprovou em `v5.Validar`. A mensagem traz até 3 erros do validador (código e caminho). Indica defeito do gerador. |
| `ErrInvalido` (existente) | `Execucao` fora do conjunto, ou combinada com `Compoe`. |

---

## 7. Arquivos

| Arquivo | Conteúdo |
| :-- | :-- |
| `internal/processo/processo.go` | Campo `Execucao` na `Etapa` e `validarExecucao` (alteração aditiva). |
| `internal/processo/v5_execucao.go` | Constantes, `ClassificarEtapa`, `slugV5`, `idV5`. |
| `internal/processo/v5_ondas.go` | `ondasV5`, `tierV5`, `racionalV5`. |
| `internal/processo/v5_contratos.go` | `contratoV5`, registro e nomes. |
| `internal/processo/v5_politica.go` | Blocos fixos (política, observabilidade, roteamento, metadados). |
| `internal/processo/v5_gerar.go` | `GerarDAGV5`, nós, clusters, serialização e validação. |
| `internal/processo/v5_projecao.go` | `ProjetarV5`, `VerificarV5` e os campos novos de `Projecoes` (em `projecoes.go`, aditivo). |
| `internal/processo/v5_*_test.go` | Testes da Seção 8. |
| `internal/processo/testdata/v5/` | Casos de `Processo` montados em JSON (corpus P4). |

---

## 8. Critérios de Aceite e Testes

Regra de leitura: "reprova com X" significa que o erro devolvido atravessa `errors.Is` com X. Os critérios abaixo trocam a tabela da versão 0.1.0 pelo formato BDD que o `plangen` lê. As decisões D11 a D17 não mudaram. Três critérios são novos, porque o plano precisa de um Ticket por critério: `AC-E00.1` (baseline do `Projetar`), `AC-E02.3` (tier e justificativa, que já estavam em R4) e `AC-E06.2` (oráculo do schema, que já estava na Seção 9).

### Épico 00: Baseline antes de qualquer mudança

* [ ] `AC-E00.1`: **O `Projetar` tem baseline gravado antes da extensão da `Etapa`**
  * **Dado que:** dois `Processo` de teste (um com 3 etapas e outro com subprocesso) e uma data fixa.
  * **Quando:** o teste chama `Projetar` e calcula o sha256 de cada projeção (`Spec`, `Plan`, `Skill`, `Route`, `DAG`, `Studio`, `Triagem`, `Livro`, `Manual`).
  * **Então:** os hashes são iguais aos de `testdata/v5/projetar_baseline.json`, gravado com `GRAVAR_BASELINE=1` antes de o campo `Execucao` existir. `go test -count=1 -run TestProjetarBaseline ./internal/processo/`

### Épico 01: Etapa e classificação (R1, R2)

* [ ] `AC-E01.1`: **Os 5 `*.processo.json` seguem válidos e `Execucao` é validada**
  * **Dado que:** os 5 arquivos de `processos/` e etapas com `Execucao` vazia, declarável, inválida e combinada com `Compoe`.
  * **Quando:** `Processo.Validate` roda sobre cada um.
  * **Então:** os 5 arquivos passam; `Execucao` fora dos 4 valores declaráveis e `Execucao` com `Compoe` reprovam com `ErrInvalido`. `go test -count=1 -run TestProcessosExistentes ./internal/processo/`
* [ ] `AC-E01.2`: **`ClassificarEtapa` é pura e cobre a tabela da D13**
  * **Dado que:** etapas com cada valor declarável, vazio, com `Compoe` e com cada um dos 5 valores recusados.
  * **Quando:** chama `ClassificarEtapa`.
  * **Então:** devolve `deterministic`, `deterministic_barrier`, `human_in_the_loop`, `agentic_cluster` (vazio) e `subprocess_call` (`Compoe`), na tabela de testes. `go test -count=1 -run TestClassificarEtapa ./internal/processo/`

### Épico 02: Regras puras (R4, D12)

* [ ] `AC-E02.1`: **O id v5 segue a D12**
  * **Dado que:** ids de etapa como `TICK-01.1`, `SG-E1`, `Coleta Dados`, `ação/única`, vazio após limpeza e um processo de 100 etapas.
  * **Quando:** chama `idV5`.
  * **Então:** o resultado casa `^n[0-9]{2,3}_[a-z0-9_]+$`, usa dois dígitos até 99 etapas e três depois, e dois ids parecidos não colidem. `go test -count=1 -run TestIDsV5 ./internal/processo/`
* [ ] `AC-E02.2`: **A onda vem do grafo**
  * **Dado que:** uma cadeia, um fan-out, um fan-in e um processo com raízes múltiplas.
  * **Quando:** chama `ondasV5`.
  * **Então:** a raiz tem onda 0 e o nó com dependências tem `1 + max(onda das dependências)`. `go test -count=1 -run TestOndasGeradas ./internal/processo/`
* [ ] `AC-E02.3`: **Tier e justificativa saem da contagem**
  * **Dado que:** processos de 3, 7, 8, 18 e 19 etapas.
  * **Quando:** chama `tierV5` e `racionalV5`.
  * **Então:** o tier é `micro`, `micro`, `standard`, `standard` e `enterprise`; a justificativa cita contagem, tier, faixa e ondas, e não tem marcador de chaves duplas. `go test -count=1 -run TestTierV5 ./internal/processo/`

### Épico 03: Contratos e blocos fixos (D14, D15, D16)

* [ ] `AC-E03.1`: **Contratos IR derivados do artefato**
  * **Dado que:** etapas com e sem `Produz.Esquema` e com dependências.
  * **Quando:** chama `contratoV5` e monta o registro.
  * **Então:** o nome casa `^[A-Za-z0-9_]+IR@[0-9]+\.[0-9]+\.[0-9]+$`; `input_contracts` do nó são as saídas das dependências diretas; contrato sem esquema leva `provisional: true` e com esquema leva `schema_ref`. `go test -count=1 -run TestContratosV5 ./internal/processo/`
* [ ] `AC-E03.2`: **Os blocos fixos trazem toda chave obrigatória**
  * **Dado que:** as funções de política, observabilidade, roteamento e metadados.
  * **Quando:** o teste confere cada seção contra a lista de chaves obrigatórias do validador.
  * **Então:** nenhuma chave falta, o gatilho é `manual` e `context_isolation_policy` é hermético. `go test -count=1 -run TestPoliticaV5 ./internal/processo/`

### Épico 04: Gerador (R3, R5)

* [ ] `AC-E04.1`: **O documento gerado passa em `v5.Validar`**
  * **Dado que:** processos de 3, 7, 8, 18 e 19 etapas, com subprocesso, com `human_in_the_loop`, com `deterministic` e com ids incomuns.
  * **Quando:** chama `GerarDAGV5`.
  * **Então:** `v5.Validar` aprova, `max_parallel_workers` é 4, cada cluster tem nó e `runtime_binding.status` é `requires_runtime_adapter`. `go test -count=1 -run TestDAGV5Valido ./internal/processo/`
* [ ] `AC-E04.2`: **Processo pequeno falha com erro tipado**
  * **Dado que:** processos de 0, 1 e 2 etapas.
  * **Quando:** chama `GerarDAGV5`.
  * **Então:** devolve `ErrV5Pequeno` (que também atravessa `ErrInvalido`) e nenhum byte. `go test -count=1 -run TestProcessoPequeno ./internal/processo/`
* [ ] `AC-E04.3`: **A saída é determinística**
  * **Dado que:** um processo de 8 etapas.
  * **Quando:** chama `GerarDAGV5` 50 vezes.
  * **Então:** os 50 hashes são iguais. `go test -count=1 -run TestDeterminismoV5 ./internal/processo/`

### Épico 05: Projeção e verificação (R6, R7)

* [ ] `AC-E05.1`: **`ProjetarV5` e `VerificarV5` conferem o `legacy_id`**
  * **Dado que:** o resultado de `ProjetarV5` e variações com `legacy_id` trocado e com ordem trocada.
  * **Quando:** chama `VerificarV5`.
  * **Então:** aprova o resultado íntegro e reprova as variações com `ErrIncoerente`; `DAGV5Nome` termina em `.v5.json`. `go test -count=1 -run TestVerificarV5 ./internal/processo/`
* [ ] `AC-E05.2`: **O `Projetar` e os 7 pontos de chamada seguem intactos**
  * **Dado que:** o baseline do `AC-E00.1` e os pacotes `compor`, `fabricar` e `refinar`.
  * **Quando:** o teste de baseline e as suítes desses pacotes rodam depois da extensão.
  * **Então:** os hashes não mudam e as suítes passam. `go test -count=1 -run TestProjetarBaseline ./internal/processo/ && go test -count=1 ./internal/compor/ ./internal/fabricar/ ./internal/refinar/`

### Épico 06: Oráculos externos (R8)

* [ ] `AC-E06.1`: **O validador Python aprova a saída**
  * **Dado que:** o corpus do `AC-E04.1` e o `validate_dag_ir_v5.3.py` do oráculo.
  * **Quando:** o teste roda `python -I` com tempo máximo de 60 s (padrão de `internal/dag/v5/externo_test.go`).
  * **Então:** o veredicto é PASS em todo caso; `skip` se faltar o Python. `go test -count=1 -run TestGeradorParidadePython ./internal/processo/`
* [ ] `AC-E06.2`: **O schema aprova a saída**
  * **Dado que:** o corpus do `AC-E04.1` e `oraculo_schema.py` com `jsonschema`.
  * **Quando:** o teste roda o script sobre cada documento (mesmo padrão).
  * **Então:** nenhum erro de schema; `skip` se faltar Python ou `jsonschema`. `go test -count=1 -run TestGeradorSchema ./internal/processo/`

### Requisitos não funcionais

* [ ] `AC-NF.1`: **Sem dependência nova e sem toque nos arquivos proibidos**
  * **Dado que:** o diff do trabalho.
  * **Quando:** roda `git diff --exit-code go.mod go.sum internal/dag/v2.go` e confere que o diff de `internal/dag/parse.go` tem só as 3 linhas da Fase 1 (`git diff --numstat internal/dag/parse.go | cut -f1 | grep -qx 3`). O diretório `internal/dag/v5` é novo e sem commit; a suite dele segue verde (`go test ./internal/dag/...`).
  * **Então:** os comandos saem com 0. Ajuste de achado F8: a Fase 1 não tem commit, e por isso `git diff` de `parse.go` não fica vazio.
* [ ] `AC-NF.2`: **Os gates mecânicos passam sobre o código novo**
  * **Dado que:** os arquivos `v5_*.go` de `internal/processo`.
  * **Quando:** roda `taxlinter`, `funclen`, `go vet` e `gofmt -l`.
  * **Então:** zero violação nova e saída vazia do `gofmt`.
* [ ] `AC-NF.3`: **Build, espinha e suíte global verdes**
  * **Dado que:** todos os Tickets concluídos.
  * **Quando:** roda `go build -o bin/legoloop.exe ./cmd/legoloop`, `legoloop espinha verificar` e `go test -count=1 ./...` (em lotes de pacotes).
  * **Então:** todos saem com 0.

### 8.1 Corpus real (P4) e achado

Contagem de etapas dos 5 `*.processo.json`, por `grep -c '"gate"'` (uma chave `gate` por etapa): `legoloop-canonizar` 2, `legoloop-fabricar` 8, `legoloop-fabricar-peca-unica` 1, `legoloop-video-rea-relatorio` 1, `legoloop-video-rea-transcrever` 1.

So `legoloop-fabricar` (8 etapas, tier `standard`) gera DAG v5. Os outros 4 falham com `ErrV5Pequeno`. O teste `TestProcessosExistentes` grava essa tabela e quebra se uma contagem mudar. A cobertura real de DAG v5 vem do corpus montado em `testdata/v5/` (`AC-E04.1`).

---

## 9. Riscos

| Risco | Mitigação |
| :-- | :-- |
| A árvore genérica omite uma chave que o schema exige e o validador Go não cobre (ele não replica o schema todo, D10 da Fase 1). | `AC-E06.1` roda o validador Python e `AC-E06.2` roda o oráculo do schema (`oraculo_schema.py`), os dois com `skip` sem Python. |
| `metadata` com chaves de legado (`legacy_*`) reprovar no schema. | O schema só veda chaves extras em `ir_contract_registry.contracts` (`schema:253`). O teste do schema confirma. |
| 4 de 5 processos reais não geram v5 (Seção 8.1). | Declarado. A decisão sobre peça única fica no Plano B (INTENT, P2). |
| Mudar `Etapa` afetar `compor`, `refinar` e `fabricar`, que a serializam. | Campo `omitempty`. `AC-E00.1`, `AC-E01.1` e `AC-E05.2` provam que os bytes legados não mudam. |
| Id v5 de 3 dígitos e colisão de slug. | D12 e o caso de 19+ etapas e de ids parecidos em `AC-E02.1` e `AC-E04.1`. |

---

## 10. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-2.md` (e TICKETS, ROUTE e DAG), depois do Stop-Gate 02.
* **Gate de Transição:** esta SPEC só vale após a validação humana explícita no chat.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D11 a D17 (ou aceite as decisões como estão).*  
*Somente após a aprovação explícita do usuário, o PLAN da Fase 2 pode ser escrito.*
