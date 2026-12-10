---
id: SPEC-adequacao-dag-v5-fase-1
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-1]
covers: [R1, R2, R3, R4, R5]
---

# 📋 SPEC: Fase 1 da adequação à DAG IR-First v5 (contrato e validador em Go)

> **Status:** Aprovada (Stop-Gate 02, 2026-12-10; D8 a D10 e Q1 aceitas)  
> **Data:** 2026-12-10  
> **Versão:** 0.1.0  
> **Autor:** Claude Code  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 1  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-1.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-1.md)  
> **Alvo Primário:** `internal/dag/v5`, `internal/dag/v5/testdata`, `internal/dag/parse.go`, `internal/dag/parse_v5.go`  
> **Consome:** INTENT APPROVED (Stop-Gate 01, P1 a P3 aceitas) · **Produz:** PLAN e ROUTE da Fase 1  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas (Addy Osmani)

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`, só biblioteca padrão (`encoding/json`, `errors`, `sort`, `strings`, `testing`). Nenhuma dependência nova.
2. O validador lê o documento como árvore genérica (`any`) com acessores seguros. Assim, tipo errado vira FAIL, nunca pânico. As structs tipadas (`Document`) só nascem depois da aprovação.
3. O pacote `v5` não importa `internal/dag` (o `Parse` importa o `v5`; o inverso criaria ciclo).
4. Sem `regexp` global e sem variável global mutável (a espinha recusa; erro já visto na Fase 0). Só erros sentinela, como no pacote `oraculo`.
5. Sem os termos da taxonomia proibidos (`fase`, `pipeline`, `loop`, `fluxo`, `task`) em código e comentários do `internal/dag/v5`, fora do pacote `oraculo`.
6. Cada função tem até 35 linhas (`funclen`).
7. O oráculo é a v5.3 congelada na Fase 0. Python só entra em teste opcional, com `skip` quando faltar.
8. O schema v5.3 só veda campos extras em 1 objeto (`dag-ir-v5.3.schema.json:253`). O Go não replica `additionalProperties`; o oráculo opcional do schema (I9) cobre essa regra.

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries)

* **Sempre Fazer:**
  * Escrever o teste antes do código (Red, depois Green) em todo ticket.
  * Gravar cada divergência do Python como caso da suíte `endurecida-go`, com o motivo no nome do caso.
  * Rodar `go test -count=1 ./internal/dag/...` ao fim de cada ticket.
  * Recompilar o binário ao final (AGENTS.md, regra 5).
* **Perguntar Antes:**
  * Adicionar dependência no `go.mod`.
  * Aceitar versão nova do oráculo.
  * Alterar `AGENTS.md`.
* **Nunca Fazer:**
  * Editar os 4 arquivos do oráculo ou `schemas/dag.v5.3.schema.json`.
  * Usar `gate.ValidateJSONSchema` com o schema v5.3 (I6).
  * Alterar `internal/dag/v2.go` ou o dialeto legado. No `parse.go` só entra o ramo do major 5 (máximo de 8 linhas acrescentadas, nenhuma removida).
  * Criar função vazia, `TODO` ou mock em código de produção (Lei #1: Zero Stubs).
  * Usar `recover()` para esconder pânico. O fuzz tem de provar que não há pânico.
  * Commitar sem pedido do usuário.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams)

```mermaid
flowchart TD
    J[bytes JSON] --> V[Validar]
    V -->|árvore genérica| R1[regras estruturais]
    V --> R2[regras semânticas A1 a A6]
    R1 --> RES[Resultado]
    R2 --> RES
    RES -->|aprovado| D[Decodificar em Document]
    P[dag.Parse] -->|major 5| V
    T[testdata: 51 fixtures] --> S[suítes base-v5.3 e endurecida-go]
    S --> V
    O[oraculo Python opcional] -.skip se faltar.-> S
```

### Costuras de Teste (Test Seams)
* **Costura Primária:** `Validar(dados []byte, op Opcoes) Resultado`. O teste injeta bytes de fixture e confere decisão e códigos de erro.
* **Justificativa:** entrada só em bytes e saída só em valor. Sem disco, sem rede, sem relógio.
* **Costuras Secundárias:** `Decodificar(dados) (*Document, error)`; `ParseV5` em `internal/dag/parse_v5.go`.
* **Dublês Permitidos:** nenhum. Os fixtures são JSON real.

---

## 4. Contratos de Dados & Schemas Formais

```go
// Pacote v5: validador da DAG IR-First v5.3. Imports: encoding/json, errors, fmt, sort, strings.
package v5

type Opcoes struct {
	PermitirMarcadores bool // espelha --allow-placeholders do Python
}

// Erro liga um código estável a um caminho no documento e a uma mensagem.
type Erro struct {
	Codigo   error  // sentinela; errors.Is funciona via Unwrap
	Caminho  string // ex.: nodes[1].context_budget.max_input_tokens
	Mensagem string
}
func (e Erro) Error() string
func (e Erro) Unwrap() error

type Resumo struct {
	DagID, Versao, Tier string
	Nos, Clusters, Contratos, Ondas int
	Aciclico bool
}

type Resultado struct {
	Aprovado bool
	Erros    []Erro // ordem determinística
	Resumo   Resumo
}

// Validar nunca entra em pânico, qualquer que seja a entrada.
func Validar(dados []byte, op Opcoes) Resultado

// Decodificar valida e devolve o documento tipado; erro se Validar reprovar.
func Decodificar(dados []byte) (*Document, error)
```

Códigos sentinela (todos `errors.New`):

| Código | Regra | Origem |
| :-- | :-- | :-- |
| `ErrV5A1` | `requires_human_approval_gates` exige nó HITL; todo nó HITL exige `hash_pinned: true` | Achado A1 do REPORT; Python seção 8 |
| `ErrV5A2` | `requires_independent_qa` exige nó com `remediation_policy`; `max_cycles <= 3`; destinos existem | Achado A2 |
| `ErrV5A3` | Contagem de nós × `complexity_tier` (micro 3-7, standard 8-18, enterprise 19+) | Achado A3; Python seção 3 |
| `ErrV5A4` | Orçamento: nó determinístico com `llm_tokens_budget` 0; nó agêntico com `max_input_tokens` de 1 a 32000 | Achado A4; Python seção 8 |
| `ErrV5A5` | `input_contracts` vêm de ancestral transitivo (Kahn); contrato registrado | Achado A5 / AJ2 |
| `ErrV5A6` | `selection_rules` e `enforce_on_stages` apontam para rota e nó reais | Achado A6 |
| `ErrV5Estrutura` | Chave obrigatória ausente, tipo errado, enum, padrão de `dag_id`, `version`, ids (L1, L2, L3, L4, L8, L9) | Schema e Python |
| `ErrV5Contexto` | `context_isolation_policy` fora do modo hermético | Python seção 4 |
| `ErrV5Onda` | `wave` de nó menor ou igual ao de uma dependência; paralelismo com `max_parallel_workers < 2` | Python seção 8 e 9 |
| `ErrV5Ciclo` | Ciclo no grafo (Kahn) | Python seção 8 |
| `ErrV5Referencia` | Referência a cluster, nó ou contrato inexistente; cluster morto | Python seções 7 e 8 |
| `ErrV5Duplicado` | `id` ou `legacy_id` repetido (L10) | Python seção 8; L10 |
| `ErrV5Marcador` | Marcador de chaves duplas ou bloco `_harness_conformation_protocol` sem `PermitirMarcadores` | Python seção 1 |
| `ErrV5Chamada` | Nó `mcp_call` sem `mcp_call.server` e `mcp_call.tool` (L11); `subprocess_call` não ganha regra extra | Decisão D8 |
| `ErrV5JSON` | Entrada vazia, JSON inválido ou raiz que não é objeto | Python `main` |

O `Document` espelha o schema v5.3: `DagID`, `Version`, `ArchitecturePattern`, `Status`, `Analise` (`process_conformation_analysis`), `Metadata`, `Politica` (`runtime_execution_policy`, com `Trigger`), `Observabilidade`, `Roteamento`, `Registro` (`ir_contract_registry`), `Clusters` e `Nodes` (cada nó com `LegacyID`, `Wave`, `ExecutionType`, `ContextBudget`, `QualityGate`, `RuntimeBinding`, `McpCall`, `Command`). Os nomes JSON ficam idênticos aos do schema.

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

Regra de leitura: "reprova com X" significa que `Erros` contém um erro com o código X (um fixture pode violar mais de uma regra).

### Épico 01: Núcleo, erros e leitura segura

* [ ] `AC-E01.1`: **Entrada inválida vira FAIL, nunca pânico**
  * **Dado que:** as entradas `nil`, vazia, `null`, `[]`, `"x"`, `{` e `{}`.
  * **Quando:** chama `Validar(entrada, Opcoes{})` para cada uma.
  * **Então:** `Aprovado` é falso, e `errors.Is(Erros[0], ErrV5JSON)` vale para as seis primeiras. Para `{}` o código é `ErrV5Estrutura`.
* [ ] `AC-E01.2`: **Os códigos são distintos e atravessam `errors.Is`**
  * **Dado que:** os 15 sentinelas da Seção 4.
  * **Quando:** o teste compara cada par e embrulha cada um em `Erro`.
  * **Então:** nenhum par é igual, e `errors.Is(Erro{Codigo: c}, c)` vale para os 15.
* [ ] `AC-E01.3`: **O template resolvido vira `Document` tipado**
  * **Dado que:** o template v5.3 com os marcadores de chaves duplas trocados por `abcd` e sem `_harness_conformation_protocol`.
  * **Quando:** chama `Decodificar` sobre os bytes.
  * **Então:** devolve `Document` com 3 nós, 2 clusters e 3 contratos, e `Version` igual a `5.3.0`.

### Épico 02: Regras estruturais

* [ ] `AC-E02.1`: **Chave obrigatória ausente reprova sem pânico (L1, L8)**
  * **Dado que:** os fixtures `sem_observability` e `sem_dynamic_routing`.
  * **Quando:** chama `Validar`.
  * **Então:** `Aprovado` falso e código `ErrV5Estrutura` com o caminho da chave ausente.
* [ ] `AC-E02.2`: **Tipo errado reprova sem pânico (L8)**
  * **Dado que:** os fixtures `nos_nao_objeto`, `wave_string`, `agentico_max_string` e `depends_on_string`.
  * **Quando:** chama `Validar`.
  * **Então:** `Aprovado` falso e código `ErrV5Estrutura` em cada um.
* [ ] `AC-E02.3`: **Campos que o Python aprova e o schema reprova agora reprovam (L2, L3, L4, L9)**
  * **Dado que:** os fixtures `versao_5_2_0`, `dag_id_invalido`, `sem_quality_gate`, `sem_runtime_binding`, `sem_name_no` e `trigger_invalido`.
  * **Quando:** chama `Validar`.
  * **Então:** `Aprovado` falso e código `ErrV5Estrutura` em cada um.
* [ ] `AC-E02.4`: **Identidade e chamadas (L10, L11)**
  * **Dado que:** os fixtures `legacy_id_duplicado` e `mcp_call_sem_campos`, e o fixture `subprocess_zero` (aprovado).
  * **Quando:** chama `Validar`.
  * **Então:** os dois primeiros reprovam com `ErrV5Duplicado` e `ErrV5Chamada`; `subprocess_zero` aprova.
* [ ] `AC-E02.5`: **Contexto hermético, execução e observabilidade**
  * **Dado que:** os fixtures `ctx_mode_aberto`, `ctx_herda_historico`, `ctx_scan_repo`, `idempotencia_off`, `tdd_off`, `otel_ausente`, `w3c_ausente` e `um_contrato_so`.
  * **Quando:** chama `Validar`.
  * **Então:** os 8 reprovam; os três primeiros com `ErrV5Contexto`, os demais com `ErrV5Estrutura`.

### Épico 03: Regras semânticas A1 a A6

* [ ] `AC-E03.1`: **Governança A1 e A2**
  * **Dado que:** os fixtures `A1_hitl_ausente`, `hitl_sem_hash`, `A2_qa_sem_remediacao`, `remediacao_ciclos_5` e `remediacao_destino_ruim`, mais `hitl_com_hash` e `remediacao_ok_com_qa`.
  * **Quando:** chama `Validar`.
  * **Então:** os cinco primeiros reprovam (`ErrV5A1` os dois primeiros, `ErrV5A2` os três seguintes); os dois últimos aprovam.
* [ ] `AC-E03.2`: **Tier × contagem (A3) e orçamento (A4)**
  * **Dado que:** os fixtures `A3_tier_standard_3nos`, `A3_tier_enterprise_3nos`, `A3_tier_invalido`, `zero_token_com_llm`, `agentico_max_40000`, `agentico_max_zero` e `subprocess_com_llm`.
  * **Quando:** chama `Validar`.
  * **Então:** os três primeiros reprovam com `ErrV5A3` (o terceiro com `ErrV5Estrutura`) e os quatro últimos com `ErrV5A4`. Um documento `micro` com 2 nós reprova com `ErrV5A3` (INTENT, P3).
* [ ] `AC-E03.3`: **Fluxo de contrato transitivo (A5, AJ2)**
  * **Dado que:** os fixtures `A5_contrato_de_descendente`, `A5_contrato_nao_registrado`, `A5_ancestral_transitivo` e `A5_pai_mais_avo`.
  * **Quando:** chama `Validar`.
  * **Então:** os dois primeiros reprovam com `ErrV5A5`; os dois últimos aprovam.
* [ ] `AC-E03.4`: **Rotas e estágios (A6)**
  * **Dado que:** os fixtures `A6_rota_inexistente`, `A6_default_inexistente` e `A6_tdd_estagio_inexistente`.
  * **Quando:** chama `Validar`.
  * **Então:** os três reprovam com `ErrV5A6`.
* [ ] `AC-E03.5`: **Grafo, onda e demais invariantes do Python**
  * **Dado que:** os fixtures `onda_igual_a_dependencia`, `workers_1_com_paralelo`, `ciclo`, `cluster_morto`, `id_no_invalido`, `eval_sem_guardrail`.
  * **Quando:** chama `Validar`.
  * **Então:** reprovam com `ErrV5Onda` (os dois primeiros), `ErrV5Ciclo`, `ErrV5Referencia`, `ErrV5Estrutura` e `ErrV5Estrutura`, nessa ordem.

### Épico 04: Suítes e fixtures

* [ ] `AC-E04.1`: **51 fixtures versionados**
  * **Dado que:** `internal/dag/v5/testdata/casos/` e `internal/dag/v5/testdata/expectativas.json`.
  * **Quando:** roda `ls internal/dag/v5/testdata/casos | wc -l`.
  * **Então:** a saída é `51`, e `expectativas.json` lista os 51 nomes com decisão do Python, decisão do Go e suíte (`base-v5.3` ou `endurecida-go`).
* [ ] `AC-E04.2`: **Suíte `base-v5.3` (paridade com o Python)**
  * **Dado que:** os 38 casos em que o Python decide PASS ou FAIL corretamente.
  * **Quando:** roda `go test -count=1 -run TestSuiteBase ./internal/dag/v5/`.
  * **Então:** exit code 0, com a decisão do Go igual à do Python nos 38 casos.
* [ ] `AC-E04.3`: **Suíte `endurecida-go` (13 casos onde o Python cai ou erra)**
  * **Dado que:** 5 casos em que o Python cai (L8) e 8 em que aprova de forma indevida (L2, L3, L4, L9, L10, L11).
  * **Quando:** roda `go test -count=1 -run TestSuiteEndurecida ./internal/dag/v5/`.
  * **Então:** exit code 0, com FAIL do Go nos 13 casos, cada um com o motivo no nome.
* [ ] `AC-E04.4`: **Template v5.3**
  * **Dado que:** o template original e o resolvido do oráculo.
  * **Quando:** roda `go test -count=1 -run TestTemplate ./internal/dag/v5/`.
  * **Então:** o original reprova com `ErrV5Marcador` sem a opção e aprova com `PermitirMarcadores`; o resolvido aprova.

### Épico 05: Robustez e oráculo opcional

* [ ] `AC-E05.1`: **Fuzz sem pânico (I11)**
  * **Dado que:** `FuzzValidar` com os 51 fixtures e o template como sementes (`f.Add`).
  * **Quando:** roda `go test -count=1 -run FuzzValidar ./internal/dag/v5/` e depois `go test -run '^$' -fuzz FuzzValidar -fuzztime 20s ./internal/dag/v5/`.
  * **Então:** os dois saem com código 0, sem entrada em `testdata/fuzz` que cause falha.
* [ ] `AC-E05.2`: **Oráculo opcional do schema (I9)**
  * **Dado que:** Python com `jsonschema` instalado.
  * **Quando:** roda `go test -count=1 -run TestOraculoSchema ./internal/dag/v5/`.
  * **Então:** em cada fixture em que o schema reprova, o Go também reprova. O teste usa `t.Skip` com motivo quando o Python ou o módulo faltam, e não falha o CI.
* [ ] `AC-E05.3`: **O validador Python concorda no que é completo**
  * **Dado que:** Python disponível.
  * **Quando:** roda `go test -count=1 -run TestParidadePython ./internal/dag/v5/`.
  * **Então:** nos 38 casos da suíte `base-v5.3` a decisão do Python (`validate_dag_ir_v5.3.py`, com `-I`) é igual à do Go. O teste faz `skip` sem Python.

### Épico 06: Entrada pelo `Parse`

* [ ] `AC-E06.1`: **Baseline dos legados gravado antes de mexer no `Parse`**
  * **Dado que:** o `parse.go` ainda está intacto.
  * **Quando:** o ticket grava `internal/dag/testdata/legados_baseline.json` com o desfecho (`ok` ou o texto do erro) de cada arquivo `docs/dags/*.json` e `processos/*/pipeline.dag.json`.
  * **Então:** o arquivo existe, `git diff --exit-code internal/dag/parse.go` sai com 0 nesse momento, e o teste `TestLegadosBaseline` passa.
* [ ] `AC-E06.2`: **`Parse` detecta major 5 sem alterar o legado (Q1)**
  * **Dado que:** o ramo de major 5 em `parse.go` e `ParseV5` em `parse_v5.go`.
  * **Quando:** roda `go test -count=1 ./internal/dag/...`.
  * **Então:** exit code 0; `TestLegadosBaseline` confirma o mesmo desfecho em todos os arquivos do baseline; `Parse` sobre o template resolvido devolve erro que satisfaz `errors.Is(err, ErrMajor5)` e nenhum `*DAG`; `ParseV5` devolve `*v5.Document`.
* [ ] `AC-E06.3`: **Documento v5 inválido carrega o código da regra**
  * **Dado que:** o fixture `A5_contrato_de_descendente`.
  * **Quando:** chama `Parse` e `ParseV5`.
  * **Então:** os dois erros satisfazem `errors.Is(err, v5.ErrV5A5)`; `Parse` também satisfaz `errors.Is(err, ErrMajor5)`.
* [ ] `AC-E06.4`: **Mudança mínima no `parse.go`**
  * **Dado que:** o ticket do `Parse` terminou.
  * **Quando:** roda `git diff --numstat internal/dag/parse.go`.
  * **Então:** a coluna de remoções vale 0 e a de inclusões é no máximo 8.

### Épico 07: Sem regressão e gates mecânicos

* [ ] `AC-NF.1`: **Gates do CI sobre o código novo**
  * **Dado que:** a Fase 1 terminou.
  * **Quando:** roda `go run ./tools/taxlinter internal/dag/v5`, `go run ./tools/funclen internal/dag/v5 internal/dag/parse_v5.go` e `gofmt -l internal/dag`.
  * **Então:** os três saem com código 0 e `gofmt` não imprime nada.
* [ ] `AC-NF.2`: **Espinha, dependências e suite global**
  * **Dado que:** a Fase 1 terminou.
  * **Quando:** roda `legoloop espinha verificar`, `git diff --exit-code go.mod go.sum internal/dag/v2.go` e `go test -count=1 ./...`.
  * **Então:** os três saem com código 0, exceto as falhas já registradas no REPORT da Fase 0 (`taxlinter` em `skills/legoloop-mega-pipeline`, `funclen` em `internal/studioapps/iniciar.go`), que ficam fora do alvo.
* [ ] `AC-NF.3`: **Os 4 arquivos do oráculo seguem intactos**
  * **Dado que:** a Fase 1 terminou.
  * **Quando:** roda `go test -count=1 ./internal/dag/v5/oraculo/...`.
  * **Então:** exit code 0 (hash e espelho do schema inalterados).
* [ ] `AC-NF.4`: **Só os caminhos do alvo mudaram**
  * **Dado que:** a Fase 1 terminou.
  * **Quando:** roda `git status --porcelain`.
  * **Então:** toda linha nova da Fase 1 cita `docs/`, `internal/dag/v5/`, `internal/dag/parse.go`, `internal/dag/parse_v5.go`, `internal/dag/parse_v5_test.go`, `internal/dag/testdata/legados_baseline.json` ou `tools/taxlinter`.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Validador Go com as regras do Python e as endurecidas A1 a A6, sem pânico | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E02.1`, `AC-E02.2`, `AC-E02.3`, `AC-E02.4`, `AC-E02.5`, `AC-E03.1`, `AC-E03.2`, `AC-E03.3`, `AC-E03.4`, `AC-E03.5` |
| `R2` | Duas suítes e 51 fixtures versionados, com o template v5.3 | `AC-E04.1`, `AC-E04.2`, `AC-E04.3`, `AC-E04.4` |
| `R3` | Robustez (fuzz) e oráculos opcionais (schema e Python) | `AC-E05.1`, `AC-E05.2`, `AC-E05.3` |
| `R4` | `Parse` reconhece major 5 sem tocar no legado | `AC-E06.1`, `AC-E06.2`, `AC-E06.3`, `AC-E06.4` |
| `R5` | Sem regressão, gates do CI verdes, oráculo e dependências intactos | `AC-NF.1`, `AC-NF.2`, `AC-NF.3`, `AC-NF.4` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./internal/dag/...` (e `go test -count=1 ./...` ao fechar o ticket)
* **Estática e formatação:** `go vet ./...` e `gofmt -l .` (saída vazia).
* **Taxonomia e tamanho:** `go run ./tools/taxlinter internal/dag/v5` e `go run ./tools/funclen internal/dag/v5`
* **Espinha:** `legoloop espinha verificar`
* **Dependências intactas:** `git diff --exit-code go.mod go.sum`

### Critério de Done Global
A Fase 1 é **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios `AC-E01.*` a `AC-E06.*` e `AC-NF.*` estiverem atendidos.
- [ ] O comando de **Test** passar com exit code 0.
- [ ] `go vet ./...` e `gofmt -l .` não reportarem nada.
- [ ] O **Build** recompilar `bin/legoloop.exe` com sucesso.
- [x] O usuário aprovou as decisões D8 a D10 e a pergunta Q1 no Stop-Gate 02 (2026-12-10).
- [ ] Zero arquivos temporários ou órfãos residuais.

---

## 7. Decisões desta fase e perguntas para o Stop-Gate 02

| ID | Decisão | Consequência |
| :-- | :-- | :-- |
| D8 | O schema v5.3 não diz onde ficam os dados de `mcp_call` (REPORT, L11). O Go adota o objeto `mcp_call` do nó com `server` e `tool` não vazios. O `subprocess_call` não recebe campo novo: o vínculo fica em `runtime_binding.script_ref`, e o fixture `subprocess_zero` aprova (achado da execução do TICK-02.3, corrigido na SPEC). | Regra só da suíte `endurecida-go`. Se o oráculo mudar, muda só esta regra. |
| D9 | O achado A4 do REPORT (orçamento de tokens) recebe o código `ErrV5A4`; a regra de `hash_pinned` do HITL fica em `ErrV5A1`. | Os seis códigos A1 a A6 cobrem os seis achados do REPORT. |
| D10 | O Go valida a árvore genérica e não replica `additionalProperties`. O oráculo opcional do schema cobre essa regra. | Nenhuma biblioteca de schema entra no `go.mod`. |

| ID | Pergunta | Sugestão |
| :-- | :-- | :-- |
| Q1 | `dag.Parse` devolve `*DAG` legado, que o runtime executa. Um documento v5 não cabe nesse tipo sem um adaptador, e o adaptador pertence à Fase 5 (runtime). A INTENT (Objetivo 6) pede que o `Parse` “delegue”. | O `Parse` valida o major 5 pelo `v5` e devolve `ErrMajor5` (com o código da regra quando reprova), sem `*DAG`. A leitura de verdade fica em `ParseV5`, que devolve `*v5.Document`. O adaptador `Document` para `DAG` entra na Fase 5. |

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas, as fronteiras, o contrato do validador, os critérios binários, as decisões D8 a D10 e a pergunta Q1 atendem à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar o PLAN e a ROUTE da Fase 1.*
