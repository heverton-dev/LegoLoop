---
id: SPEC-adequacao-dag-v5-fase-6
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-6]
covers: [R1, R2, R3, R4, R5, R6, R7, AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E04.1, AC-E05.1, AC-E05.2, AC-NF.1, AC-NF.2, AC-NF.3]
---

# SPEC: Fase 6 da adequação à DAG IR-First v5.3 (Studio, templates e docs)

> **Status:** DRAFT (aguarda Stop-Gate 02)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code  
> **Iteração:** Adequação à DAG IR-First v5, Plano A, Fase 6  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-6.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-6.md)  
> **Alvo Primário:** `docs/templates`, `internal/processo` (Studio), `AGENTS.md`, skill `legoloop-fabricar`, docs  
> **Consome:** INTENT APPROVED (Stop-Gate 01; P1 a P8 aceitas) e a Fase 5 (15/15 tickets) · **Produz:** TICKETS, PLAN, ROUTE e DAG da Fase 6  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`. Nenhuma dependência nova.
2. O DAG v5 do template nasce de `processo.GerarDAGV5` e a ROUTE v3 nasce de `processo.GerarCadeiaV5`. Nenhum dos dois muda.
3. `dag.Parse`, `internal/dag/v2.go`, `internal/dag/v5`, `internal/runner` e `internal/runtimev5` não mudam.
4. Os testes de `docs/templates` varrem `*.json` e usam `termoProibido` sem exceção (`docs/templates/templates_test.go:413` e `:438`). O valor `human_in_the_loop` tem a palavra `loop`, que o dicionário probe (`internal/taxonomy/dictionary.json:11`). O `taxlinter` já abre exceção para esse valor (`tools/taxlinter/exceptions.go:21`). A D46 faz o mesmo nos testes de template. Os caminhos citados existem: `skills/legoloop-fabricar/SKILL.md` e `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`.
5. O gate do Studio em `validate` só roda para `DAG.json` e `processo-DAG` (`internal/cli/validate_studio.go:26`). O despacho v5 mora dentro de `DerivarStudio` e `ParidadeStudio`, sem mudar assinatura.
6. `AGENTS.md` tem 3045 B e o teto é 24000 B.
7. Sem variável global mutável. Funções com até 35 linhas. Sem os termos proibidos em código e comentários. Nenhum arquivo novo cita a versão 5.2.

---

## 2. Fronteiras de Ação

### Sempre
* Todo teste novo nasce vermelho antes do código.
* Baseline por hash do que não muda (Épico 00).
* Mudança em template existente é só o campo `schema_version`.

### Perguntar antes
* Mudar a assinatura de `DerivarStudio` ou `ParidadeStudio`.
* Mudar o conteúdo de template além de `schema_version`.

### Nunca
* Editar `internal/dag/v5/`, `internal/dag/parse.go`, `internal/dag/v2.go`, o runner ou `internal/runtimev5`.
* Mudar um byte da saída de `DerivarStudio` e `ParidadeStudio` para DAG legado.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `docs/templates/TEMPLATE_DAG_V5.json` existe, passa em `v5.Validar`, tem HITL de exemplo, `legacy_id` e `trigger`. | A6.1, P1 |
| R2 | O template v5 confere byte a byte com `GerarDAGV5` do `Processo` de exemplo. | I4, P2 |
| R3 | `DerivarStudio` e `ParidadeStudio` leem DAG v5 pelo major da versão. O legado não muda. | A6.2, P3, P4 |
| R4 | Os 4 templates sem `schema_version` passam a declarar o campo e seguem passando nos testes de `docs/templates`. | I3, P5 |
| R5 | `docs/templates/TEMPLATE_ROUTE_V3.json` existe e confere com `GerarCadeiaV5`. O `ConverterV5` dele devolve o DAG do template v5. | P6 |
| R6 | `AGENTS.md`, a skill `legoloop-fabricar`, `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`, `docs/dags/README.md` e `docs/templates/README.md` descrevem o dialeto v5 e a flag `--dialeto`. | A6.3, P7 |
| R7 | Os testes de template não reprovam o literal `human_in_the_loop`. | Premissa 4 |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D44 | O template v5 chama `TEMPLATE_DAG_V5.json`. `templates.go` o embute e `DAGV5()` o devolve. | R1, P1 | Nenhum arquivo novo cita 5.2. |
| D45 | O `Processo` de exemplo tem 4 etapas (agentic_cluster, deterministic, human_in_the_loop, agentic_cluster) e mora no teste `docs/templates/v5_deriva_test.go`. O teste grava o arquivo com `GRAVAR_BASELINE=1` e compara na execução normal. | R2, P2 | O template nasce do gerador Go e não deriva dele. |
| D46 | Os testes `TestTemplatesSemTermoProibido` e `TestTaxonomiaTemplatesZeroViolacoes` removem o literal `human_in_the_loop` antes de contar palavras. Só esse literal tem exceção. | R7 | Espelha `tools/taxlinter/exceptions.go:21`. |
| D47 | `DerivarStudio` e `ParidadeStudio` leem o campo `version`. Major 5 desvia para `derivarStudioV5` e `paridadeStudioV5` em `internal/processo/paridade_studio_v5.go`. Outro valor segue o caminho de hoje. | R3, P3, P4 | Assinatura igual, caminho legado intacto. |
| D48 | `derivarStudioV5` mapeia `execution_type`: agentic_cluster vira skill, deterministic e deterministic_barrier viram script, human_in_the_loop vira stop_gate, subprocess_call vira subprocesso. O `id` do Studio é o `legacy_id` quando existe, senão o `id`. `depends_on` e `name` passam direto. | R3 | O Studio só conhece `dag.Node`. |
| D49 | `paridadeStudioV5` compara, na ordem, `id`, tipo e `depends_on` do nó v5 mapeado com o nó do Studio. Diferença devolve `ErrDriftStudio`. | R3 | O gate de deriva vale nos dois dialetos. |
| D50 | As variantes v5 de LEGOPRESS e VIDEOREA ficam para o Plano B. Os 4 templates recebem `schema_version` 2, igual ao `TEMPLATE_DAG.json`. As notas vão ao README, nunca ao JSON. | R4, P5 | JSON de template não aceita campo extra de nota. |
| D51 | `TEMPLATE_ROUTE_V3.json` vem de `GerarCadeiaV5(processo de exemplo, data fixa).RouteV3`. Teste de deriva igual ao da D45. | R5, P6 | Fecha a lacuna F7 da INTENT. |
| D52 | A lei de `AGENTS.md` tem no máximo 3 linhas: dialeto v5, flag `--dialeto` e ponteiro para o template. O teste confere o teto de 24000 B. | R6, P7 | Ponteiro curto, como manda a regra de governança. |

### Ajustes em relação à INTENT

| # | INTENT | SPEC | Motivo |
| :-- | :-- | :-- | :-- |
| A1 | P3: função nova `DerivarStudioV5` pública. | D47: funções internas, despacho pelo major dentro das funções atuais. | O gate de `validate` e `projecoes.go` já chamam as funções atuais; o v5 passa a valer sem tocar os chamadores. |
| A2 | P5: nota nos templates v5/legado. | D50: nota só no README. | O template legado não aceita campo de nota. |
| A3 | P6: um template ROUTE v3. | D51 mais teste cruzado com `ConverterV5`. | Prova que ROUTE e DAG do template contam a mesma história. |
| A4 | Fora da INTENT. | D46: exceção do literal nos testes de template. | A INTENT não viu que `loop` reprovaria o template novo. |

---

## 5. Contratos

### Contratos de API

`templates.DAGV5() []byte` e `templates.RouteV3() []byte` (cópias dos arquivos embutidos).
`processo.DerivarStudio(dagJSON []byte, agora time.Time) ([]byte, error)` e `processo.ParidadeStudio(dagJSON, studioJSON []byte) error` (assinaturas iguais).

### Erros

| Situação | Resultado |
| :-- | :-- |
| DAG v5 com `execution_type` sem mapeamento | `ErrInvalido` com o tipo |
| Nó do Studio diferente do nó v5 mapeado | `ErrDriftStudio` com o id |
| DAG v5 inválido em `v5.Validar` | `ErrInvalido` com o resumo do validador |

---

## 6. Arquivos

| Arquivo | Conteúdo |
| :-- | :-- |
| `docs/templates/TEMPLATE_DAG_V5.json` | Template v5 (D44). |
| `docs/templates/TEMPLATE_ROUTE_V3.json` | Template ROUTE v3 (D51). |
| `docs/templates/templates.go` | `go:embed` e acessores. |
| `docs/templates/v5_deriva_test.go` | `Processo` de exemplo e testes de deriva (D45, D51). |
| `docs/templates/templates_test.go` | Exceção do literal (D46). |
| `docs/templates/TEMPLATE_DAG_LEGOPRESS.json`, `_VIDEOREA.json`, `TEMPLATE_ROUTE_LEGOPRESS.json`, `TEMPLATE_PIECE_LOOP.json` | Só `schema_version` (D50). |
| `internal/processo/paridade_studio.go`, `paridade_studio_v5.go` | Despacho e mapeamento (D47 a D49). |
| `AGENTS.md`, `skills/legoloop-fabricar/SKILL.md`, `PIPELINE_CRIACAO_NOVOS_PIPELINES_LEGOLOOP.md`, `docs/dags/README.md`, `docs/templates/README.md` | Texto (D52). |

---

## 7. Critérios de Aceite e Testes

### Épico 00: Baseline do que não muda

* [ ] `AC-E00.1`: **O legado tem baseline por hash**
  * **Dado que:** `DerivarStudio` sobre 3 DAGs legados de teste, e o sha256 dos templates que não mudam (`TEMPLATE_DAG.json`, `TEMPLATE_ROUTE.json`, `TEMPLATE_PIECE_PROCESSO.json`, `TEMPLATE_PIECE_UNIT.json`, `TEMPLATE_PIECE_GATE.json`, `TEMPLATE_PIECE_MCP.json`, `internal/studio/templates.json`).
  * **Quando:** o teste calcula os hashes.
  * **Então:** eles ficam em `testdata/` (com `GRAVAR_BASELINE=1`) e a execução normal compara. `go test -count=1 -run TestBaselineF6 ./internal/processo/ ./docs/templates/`

### Épico 01: Template v5 (R1, R2, R7)

* [ ] `AC-E01.1`: **O template v5 nasce do gerador e é válido**
  * **Dado que:** o `Processo` de exemplo da D45.
  * **Quando:** o teste gera o DAG com `GerarDAGV5` e lê `TEMPLATE_DAG_V5.json`.
  * **Então:** os bytes são iguais; `v5.Validar` aprova; há um nó `human_in_the_loop` com `hash_pinned`, todo nó tem `legacy_id` e o documento tem `trigger`. `go test -count=1 -run TestTemplateDAGV5 ./docs/templates/`
* [ ] `AC-E01.2`: **Os testes de taxonomia aceitam só o literal do contrato**
  * **Dado que:** o template v5 com `human_in_the_loop`, e um arquivo de teste com a palavra `loop` solta.
  * **Quando:** roda `TestTaxonomiaTemplatesZeroViolacoes`.
  * **Então:** o template v5 passa; a palavra solta ainda reprova. `go test -count=1 -run 'TestTaxonomia|TestTemplatesSemTermo' ./docs/templates/`

### Épico 02: Studio lê v5 (R3)

* [ ] `AC-E02.1`: **`DerivarStudio` projeta o DAG v5**
  * **Dado que:** o DAG do template v5.
  * **Quando:** chama `DerivarStudio`.
  * **Então:** o documento tem um nó por nó v5, com o tipo da D48 e `id` igual ao `legacy_id`. `go test -count=1 -run TestDerivarStudioV5 ./internal/processo/`
* [ ] `AC-E02.2`: **`ParidadeStudio` pega deriva no v5**
  * **Dado que:** o documento derivado, e uma cópia com um nó de tipo trocado e outra sem um nó.
  * **Quando:** chama `ParidadeStudio`.
  * **Então:** o derivado passa; as duas cópias devolvem `ErrDriftStudio`. `go test -count=1 -run TestParidadeStudioV5 ./internal/processo/`
* [ ] `AC-E02.3`: **O legado não muda um byte**
  * **Dado que:** o baseline do `AC-E00.1`.
  * **Quando:** roda `DerivarStudio` e `ParidadeStudio` sobre os 3 DAGs legados.
  * **Então:** os hashes batem. `go test -count=1 -run 'TestBaselineF6|TestParidadeStudio' ./internal/processo/`

### Épico 03: `schema_version` nos 4 templates (R4)

* [ ] `AC-E03.1`: **Os 4 templates declaram o campo e seguem válidos**
  * **Dado que:** `TEMPLATE_DAG_LEGOPRESS.json`, `TEMPLATE_DAG_VIDEOREA.json`, `TEMPLATE_ROUTE_LEGOPRESS.json` e `TEMPLATE_PIECE_LOOP.json`.
  * **Quando:** roda os testes do diretório.
  * **Então:** cada um tem `schema_version` 2 e a suíte `./docs/templates/...` fica verde. `go test -count=1 ./docs/templates/`

### Épico 04: Template ROUTE v3 (R5)

* [ ] `AC-E04.1`: **A ROUTE v3 do template confere com a cadeia e com o DAG**
  * **Dado que:** o `Processo` de exemplo e a data fixa.
  * **Quando:** o teste gera a cadeia e converte `TEMPLATE_ROUTE_V3.json` com `routedag.ConverterV5`.
  * **Então:** o arquivo é igual a `RouteV3` da cadeia, e o DAG convertido é igual ao `TEMPLATE_DAG_V5.json`. `go test -count=1 -run TestTemplateRouteV3 ./docs/templates/`

### Épico 05: Docs e leis (R6)

* [ ] `AC-E05.1`: **Os textos citam o dialeto v5 e a flag**
  * **Dado que:** `AGENTS.md`, a skill, o PIPELINE_CRIACAO e os dois README.
  * **Quando:** o teste lê cada arquivo.
  * **Então:** cada um cita `--dialeto v5` e `TEMPLATE_DAG_V5.json`; `docs/dags/README.md` e `docs/templates/README.md` não citam mais `dag.v1.json` como schema vigente. `go test -count=1 -run TestDocsDialetoV5 ./docs/templates/`
* [ ] `AC-E05.2`: **O teto de `AGENTS.md` e o gate de skill valem**
  * **Quando:** o teste mede `AGENTS.md` e roda `tools/skillgate` sobre a skill.
  * **Então:** `AGENTS.md` tem no máximo 24000 B e o skillgate sai com 0. `go test -count=1 -run TestAgentsTeto ./docs/templates/` e `go run ./tools/skillgate`

### Requisitos não funcionais

* [ ] `AC-NF.1`: **Sem dependência nova e sem toque no núcleo**
  * **Quando:** roda `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5 internal/runner internal/runtimev5`.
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
| `schema_version` 2 pode ligar regras extras de `dag.Parse` nos 4 templates. | `dag_parse_test.go` roda no AC-E03.1. Se falhar, o ticket declara o desvio e a correção. |
| O texto do template v5 pode ter outra palavra proibida além de `loop`. | O AC-E01.2 roda a taxonomia sobre o arquivo gerado; o ticket corrige o `Processo` de exemplo, não o gerador. |
| `DerivarStudio` v5 perde informação (contratos, orçamento). | O REPORT lista o que o Studio não mostra. |
| `AGENTS.md` ou a skill passarem de teto ou reprovarem o skillgate. | AC-E05.2 mede e roda o gate. |
| Lentidão da suíte. | Lotes de pacotes, `GOCACHE` isolado. |

---

## 9. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-6.md` (e TICKETS, ROUTE e DAG), depois do Stop-Gate 02.
* **Gate de Transição:** esta SPEC só vale após a validação humana explícita no chat.

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D44 a D52 e os ajustes A1 a A4 (ou aceite como estão).*  
*Somente após a aprovação explícita do usuário, o PLAN da Fase 6 pode ser escrito.*
