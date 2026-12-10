---
id: SPEC-adequacao-dag-v5-fase-5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-5]
covers: [R1, R2, R3, R4, R5, R6, R7, R8, AC-E00.1, AC-E01.1, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-E06.1, AC-E07.1, AC-E08.1, AC-NF.1, AC-NF.2, AC-NF.3]
---

# SPEC: Fase 5 da adequação à DAG IR-First v5.3 (runtime, honestidade primeiro)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D34 a D43 e A1 e A2)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code  
> **Iteração:** Adequação à DAG IR-First v5, Plano A, Fase 5  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-5.md)  
> **Alvo Primário:** novo pacote `internal/runtimev5`; `internal/orchestrix` (teste de prompt hermético)  
> **Consome:** INTENT APPROVED (Stop-Gate 01; P1 a P8 aceitas) e a Fase 4 (commit `553129a1`) · **Produz:** TICKETS, PLAN, ROUTE e DAG da Fase 5  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova (`modernc.org/sqlite` já consta).
2. O pacote `internal/runtimev5` lê `v5.Document` e não altera `dag.Parse`, `runner.Run`, `ExecuteWithAndon` nem o validador.
3. O `runner.Run` (`internal/runner/runner.go:112`) só executa `dag.DAG` legado. A ligação do runtime v5 ao runner é a Fase 7.
4. O gerador continua emitindo `requires_runtime_adapter` (`internal/processo/v5_montar.go:173`). Os baselines ficam intactos.
5. A onda do gerador é o caminho mais longo até a raiz (`internal/processo/v5_ondas.go:52`). O validador só exige `wave` maior que a das dependências (`internal/dag/v5/ondas.go:27`).
6. Só o nó `agentic_cluster` tem orçamento maior que zero (`internal/processo/v5_gerar.go:55`).
7. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos pela taxonomia. No máximo 24 erros ignorados com `_ =` em `internal/cli` (esta fase não toca `internal/cli`). Nenhum arquivo novo cita a versão 5.2.
8. Sem OTel (P7). O mecanismo de auditoria é JSONL.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash do gerador v5 gravado antes de qualquer mudança (Épico 00).
* O status `implemented` só existe com teste de contrato verde.

### Perguntar antes
* Mudar a assinatura de `runner.Run`, `ExecuteWithAndon` ou `dag.Node`.
* Acrescentar dependência ao `go.mod`.

### Nunca
* Editar `internal/dag/v5/`, `internal/dag/parse.go`, `internal/dag/v2.go`, o oráculo ou o schema v5.3.
* Declarar `implemented` sem teste verde.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `ConferirOndas` recalcula a camada de cada nó pelo caminho mais longo e compara com `wave`. | A5.1, F3 |
| R2 | `ConferirOrcamento` recusa nó com `llm_tokens_budget` 0 que peça LLM e dispara o andon quando a entrada passa de `max_input_tokens`. | A5.2, F4 |
| R3 | `MontarPrompt` monta prompt só com ContextIn, Inputs, ferramentas e prompt mínimo, e recusa política não hermética. | A5.2b, P3 |
| R4 | `Chave` e `Armazem` dão idempotência por `sha256(run_id:node_id:contract_version:input_ir_digest)` em SQLite WAL. | A5.3, P4 |
| R5 | `Aprovar` e `ConferirAprovacao` exigem aprovação com hash do nó quando `hash_pinned` é verdadeiro. | A5.4, P5 |
| R6 | `Disjuntor` e `Espera` dão circuit breaker e retry exponencial com jitter determinístico. | A5.5, P6 |
| R7 | `Auditoria` grava um evento JSONL por nó, com `trace_id` e `span_id`. | A5.6, P7 |
| R8 | `Vinculos` expõe o status de cada `runtime_binding` com o nome do teste que o prova. | P2 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D34 | O pacote novo `internal/runtimev5` concentra o runtime v5 e importa só `internal/dag/v5`, biblioteca padrão e `modernc.org/sqlite`. | P1 | O runner legado não roda v5 (F1). Pacote separado não quebra o legado. |
| D35 | `ConferirOndas` recalcula a camada por Kahn sobre `depends_on` e devolve `ErrOnda` com a lista `id: declarada X, real Y`. | R1 | O validador só confere ordem relativa. A camada real fecha a lacuna. |
| D36 | `ConferirOrcamento(n, tokens)` calcula tokens como bytes/4, igual a `estimatePromptTokens` (`runner/token_budget.go:25`). Orçamento 0 com `execution_type` agêntico devolve `ErrSemOrcamento`. Entrada acima de `max_input_tokens` devolve `ErrAndon`. | R2 | Mantém a mesma conta do runner legado e faz o andon explícito. |
| D37 | `MontarPrompt` reaproveita `orchestrix.buildPrompt` por uma função exportada `orchestrix.PromptHermetico(n, work)`. O teste planta um histórico pai e prova que ele não entra. | R3, P3 | Um construtor só evita deriva entre os dois prompts. |
| D38 | Política `inherit_parent_history` verdadeira ou `allow_full_repo_scan` verdadeiro devolve `ErrContextoAberto`. `max_input_tokens` limita o prompt montado. | R3 | A recusa fica no runtime, não só no schema. |
| D39 | `Armazem` abre `<projeto>/.legoloop/idempotencia.db` com `journal_mode=WAL`. `Registrar(chave)` é atômico por `INSERT ... ON CONFLICT DO NOTHING` e diz se a chave é nova. | R4, P4 | Mesma chave nunca executa duas vezes, mesmo em corrida. |
| D40 | `Aprovar(dir, no)` grava em `aprovacoes.json` o sha256 do nó serializado. `ConferirAprovacao` recusa nó `hash_pinned` sem aprovação ou com hash diferente. | R5, P5 | Alterar o nó depois da aprovação invalida a aprovação. |
| D41 | `Disjuntor` tem estados fechado, aberto e meio-aberto, com limiar e janela injetados e relógio injetado. `Espera(tentativa, semente)` devolve `base * 2^tentativa` mais jitter vindo de gerador semeado. | R6, P6 | Relógio e semente injetados tornam o teste determinístico. |
| D42 | `Auditoria` grava JSONL com `ts`, `trace_id`, `span_id`, `node_id`, `evento` e `status`. Sem OTel. | R7, P7 | Atende `structured_jsonl_audit_log` sem dependência nova. |
| D43 | `Vinculos()` devolve `[]Vinculo{Nome, Status, Teste}`. O teste confere que todo `implemented` aponta para um `Test*` que existe no pacote. O gerador segue com `requires_runtime_adapter`. | R8, P2 | A honestidade fica no código e o baseline fica intacto. |

### Ajustes em relação à INTENT

| # | INTENT | SPEC | Motivo |
| :-- | :-- | :-- | :-- |
| A1 | P3: testar o hermético em `internal/orchestrix`. | D37: o teste mora em `orchestrix` e o `runtimev5` chama a função exportada. | Evita copiar o construtor. |
| A2 | P8: ciclo único com seis épicos. | Oito épicos (00 a 08): baseline, ondas, orçamento, hermético, idempotência, aprovação, disjuntor, auditoria. | Cada item tem um ticket com prova própria. |

---

## 5. Contratos

### 5.1 API do pacote

`ConferirOndas(d v5.Document) error`
`ConferirOrcamento(n v5.Node, tokens int) error`
`MontarPrompt(n v5.Node, d v5.Document, work *os.Root) (string, error)`
`Chave(runID, nodeID, contrato, digestEntrada string) string`
`AbrirArmazem(dir string) (*Armazem, error)` e `(*Armazem).Registrar(chave string) (bool, error)`
`Aprovar(dir string, n v5.Node) error` e `ConferirAprovacao(dir string, n v5.Node) error`
`NovoDisjuntor(limiar int, janela time.Duration, agora func() time.Time) *Disjuntor`
`Espera(tentativa int, semente int64) time.Duration`
`NovaAuditoria(w io.Writer, traceID string) *Auditoria`
`Vinculos() []Vinculo`

### 5.2 Erros

| Situação | Resultado |
| :-- | :-- |
| `wave` diferente da camada real | `ErrOnda` com a lista dos nós |
| Orçamento 0 em nó agêntico | `ErrSemOrcamento` |
| Entrada maior que `max_input_tokens` | `ErrAndon` |
| Histórico pai ou varredura total ligados | `ErrContextoAberto` |
| Chave já registrada | `Registrar` devolve `false`, sem erro |
| Nó `hash_pinned` sem aprovação ou com hash antigo | `ErrSemAprovacao` |
| Disjuntor aberto | `ErrDisjuntorAberto` |

---

## 6. Arquivos

| Arquivo | Conteúdo |
| :-- | :-- |
| `internal/runtimev5/ondas.go` | `ConferirOndas` (D35). |
| `internal/runtimev5/orcamento.go` | `ConferirOrcamento` (D36). |
| `internal/runtimev5/prompt.go` | `MontarPrompt` (D37, D38). |
| `internal/runtimev5/idempotencia.go` | `Chave` e `Armazem` (D39). |
| `internal/runtimev5/aprovacao.go` | `Aprovar` e `ConferirAprovacao` (D40). |
| `internal/runtimev5/disjuntor.go` | `Disjuntor` e `Espera` (D41). |
| `internal/runtimev5/auditoria.go` | `Auditoria` (D42). |
| `internal/runtimev5/vinculos.go` | `Vinculos` (D43). |
| `internal/orchestrix/prompt_hermetico.go` | `PromptHermetico` exportada (D37). |
| `internal/*/*_test.go`, `testdata/` | Testes da Seção 7 e baseline por hash. |

---

## 7. Critérios de Aceite e Testes

Corpus: DAGs v5 de `GerarDAGV5` para processos de 3, 7 e 8 etapas, mais variações adulteradas em teste.

### Épico 00: Baseline do gerador v5

* [ ] `AC-E00.1`: **O gerador v5 tem baseline por hash**
  * **Dado que:** `GerarDAGV5` sobre o corpus.
  * **Quando:** o teste calcula o sha256 de cada DAG.
  * **Então:** os hashes ficam em `testdata/` e a execução normal compara. `go test -count=1 -run TestBaselineF5 ./internal/processo/`

### Épico 01: Ondas reais (R1)

* [ ] `AC-E01.1`: **A onda declarada confere com a camada real**
  * **Dado que:** um DAG válido e um DAG com `wave` inflada que o validador aceita.
  * **Quando:** chama `ConferirOndas`.
  * **Então:** o válido passa; o inflado devolve `ErrOnda` com o nó. `go test -count=1 -run TestConferirOndas ./internal/runtimev5/`

### Épico 02: Orçamento e andon (R2)

* [ ] `AC-E02.1`: **Orçamento 0 recusa nó agêntico**
  * **Dado que:** nó agêntico com `llm_tokens_budget` 0 e nó determinístico com 0.
  * **Quando:** chama `ConferirOrcamento`.
  * **Então:** o agêntico devolve `ErrSemOrcamento`; o determinístico passa. `go test -count=1 -run TestOrcamentoZero ./internal/runtimev5/`
* [ ] `AC-E02.2`: **Entrada acima do limite dispara o andon**
  * **Dado que:** nó com `max_input_tokens` 100 e entradas de 100 e de 500 tokens.
  * **Quando:** chama `ConferirOrcamento`.
  * **Então:** 100 passa; 500 devolve `ErrAndon`. `go test -count=1 -run TestOrcamentoAndon ./internal/runtimev5/`

### Épico 03: Contexto hermético (R3)

* [ ] `AC-E03.1`: **O prompt só leva o que o nó declara**
  * **Dado que:** um histórico pai plantado no diretório de trabalho e um nó com ContextIn e Inputs.
  * **Quando:** chama `MontarPrompt`.
  * **Então:** o prompt contém ContextIn, Inputs, ferramentas e prompt mínimo, e não contém o histórico plantado. `go test -count=1 -run TestPromptHermetico ./internal/orchestrix/ ./internal/runtimev5/`
* [ ] `AC-E03.2`: **Política aberta e limite de entrada**
  * **Dado que:** `inherit_parent_history` verdadeiro, `allow_full_repo_scan` verdadeiro e entrada acima de `max_input_tokens`.
  * **Quando:** chama `MontarPrompt`.
  * **Então:** os dois primeiros devolvem `ErrContextoAberto`; o terceiro devolve `ErrAndon`. `go test -count=1 -run TestPromptRecusa ./internal/runtimev5/`

### Épico 04: Idempotência (R4)

* [ ] `AC-E04.1`: **A chave é estável e sensível a cada campo**
  * **Dado que:** quatro campos e variações de cada um.
  * **Quando:** chama `Chave`.
  * **Então:** mesma entrada dá mesma chave; mudar um campo muda a chave. `go test -count=1 -run TestChave ./internal/runtimev5/`
* [ ] `AC-E04.2`: **O armazém bloqueia a repetição, inclusive em corrida**
  * **Dado que:** um banco SQLite WAL temporário e 20 goroutines com a mesma chave.
  * **Quando:** todas chamam `Registrar`.
  * **Então:** exatamente uma recebe `true`; o banco reaberto continua recusando a chave. `go test -count=1 -run TestArmazem ./internal/runtimev5/`

### Épico 05: Aprovação humana (R5)

* [ ] `AC-E05.1`: **Nó `hash_pinned` exige aprovação**
  * **Dado que:** nó `hash_pinned` sem aprovação e nó sem `hash_pinned`.
  * **Quando:** chama `ConferirAprovacao`.
  * **Então:** o primeiro devolve `ErrSemAprovacao`; o segundo passa. `go test -count=1 -run TestAprovacaoExige ./internal/runtimev5/`
* [ ] `AC-E05.2`: **Alterar o nó invalida a aprovação**
  * **Dado que:** nó aprovado e depois alterado.
  * **Quando:** chama `ConferirAprovacao`.
  * **Então:** devolve `ErrSemAprovacao`; o nó original ainda passa. `go test -count=1 -run TestAprovacaoHash ./internal/runtimev5/`

### Épico 06: Disjuntor e retry (R6)

* [ ] `AC-E06.1`: **O disjuntor abre, espera e fecha**
  * **Dado que:** limiar 3, janela de 10 s e relógio injetado.
  * **Quando:** registra 3 falhas, avança o relógio e registra um sucesso.
  * **Então:** abre na terceira falha, devolve `ErrDisjuntorAberto`, entra em meio-aberto após a janela e fecha no sucesso. `Espera` cresce de forma exponencial e repete o valor para a mesma semente. `go test -count=1 -run 'TestDisjuntor|TestEspera' ./internal/runtimev5/`

### Épico 07: Auditoria (R7)

* [ ] `AC-E07.1`: **Um evento JSONL por nó**
  * **Dado que:** uma execução simulada de 3 nós.
  * **Quando:** a `Auditoria` grava os eventos.
  * **Então:** a saída tem 3 linhas JSON válidas com `trace_id` igual e `span_id` distinto. `go test -count=1 -run TestAuditoria ./internal/runtimev5/`

### Épico 08: Honestidade dos vínculos (R8)

* [ ] `AC-E08.1`: **Todo `implemented` aponta teste verde**
  * **Dado que:** o resultado de `Vinculos()`.
  * **Quando:** o teste lê os arquivos `_test.go` do pacote.
  * **Então:** todo vínculo `implemented` cita um `Test*` que existe, e o gerador ainda emite `requires_runtime_adapter`. `go test -count=1 -run TestVinculos ./internal/runtimev5/`

### Requisitos não funcionais

* [ ] `AC-NF.1`: **Sem dependência nova e sem toque no núcleo**
  * **Quando:** roda `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner`.
  * **Então:** sai com 0.
* [ ] `AC-NF.2`: **Gates mecânicos**
  * **Quando:** roda `taxlinter`, `funclen` (um diretório por chamada), `go vet` e `gofmt -l` nos pacotes tocados.
  * **Então:** zero violação, `gofmt` vazio, e nenhum arquivo novo cita a versão 5.2.
* [ ] `AC-NF.3`: **Build, espinha e suíte global verdes**
  * **Quando:** roda `go build -o bin/legoloop.exe ./cmd/legoloop`, `legoloop espinha verificar` e `go test -count=1 ./...` em lotes.
  * **Então:** todos saem com 0.

---

## 8. Riscos

| Risco | Mitigação |
| :-- | :-- |
| O runtime v5 fica sem chamador até a Fase 7. | O REPORT declara isso. `Vinculos()` só marca `implemented` o que tem teste de contrato. |
| `PromptHermetico` exportada muda a superfície de `orchestrix`. | A função só delega a `buildPrompt`; teste de regressão do prompt atual roda na suíte. |
| SQLite WAL em caminho longo no Windows. | O teste usa diretório temporário curto e `GOTMPDIR` não definido. |
| Corrida no `Registrar`. | `INSERT ... ON CONFLICT DO NOTHING` e teste com 20 goroutines. |
| Compilação fria lenta. | `GOCACHE` isolado e testes em lotes de pacotes. |

---

## 9. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-5.md` (e TICKETS, ROUTE e DAG), depois do Stop-Gate 02.
* **Gate de Transição:** esta SPEC só vale após a validação humana explícita no chat.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D34 a D43 e os ajustes A1 e A2 (ou aceite como estão).*  
*Somente após a aprovação explícita do usuário, o PLAN da Fase 5 pode ser escrito.*
