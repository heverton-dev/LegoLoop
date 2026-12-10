---
id: SPEC-adequacao-dag-v5-fase-4
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5-fase-4]
covers: [R1, R2, R3, R4, R5, R6, R7, AC-E00.1, AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E03.3, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-E05.3, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 📋 SPEC: Fase 4 da adequação à DAG IR-First v5.3 (fábrica e fechamento)

> **Status:** APPROVED (Stop-Gate 02: o usuário respondeu "1" e aceitou D26 a D33 e A1 a A3)  
> **Data:** 2026-12-10  
> **Versão:** 0.1.0  
> **Autor:** Claude Code  
> **Iteração:** Adequação à DAG IR-First v5, Plano A, Fase 4  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5-fase-4.md](../intents/2026-12-10_INTENT_adequacao-dag-v5-fase-4.md)  
> **Alvo Primário:** `internal/cli` (`validate`, `fabricar plano`), `internal/triagem`, `internal/fabricar` (camada 4), `internal/fechar` (etapa 4)  
> **Consome:** INTENT APPROVED (Stop-Gate 01; P1 a P6 aceitas) e a Fase 3 (commit `a7f55a6b`) · **Produz:** PLAN e ROUTE da Fase 4  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`, só biblioteca padrão. Nenhuma dependência nova.
2. A referência é a v5.3. Todo DAG emitido tem `version` e `registry_version` `5.3.0` e passa em `v5.Validar`. Nenhum arquivo novo cita v5.2.
3. O padrão continua `legado`. Sem `--dialeto v5`, nenhuma saída muda um byte.
4. O DAG v5 do processo mora em `docs/dags/<data>_DAG_<NOME>.v5.json`, ao lado do legado `<data>_DAG_<NOME>.json` (mesmo lugar que `legoloop dag-v5` já grava). O padrão `*_DAG_<NOME>.json` do fechamento não casa com `.v5.json` (`internal/fechar/fechar.go:207`).
5. `dag.Parse`, `internal/dag/v2.go` e `internal/dag/v5` não mudam.
6. Sem variável global mutável nem `regexp` global novo. Funções com até 35 linhas. Sem os termos proibidos pela taxonomia em código e comentários. No máximo 24 erros ignorados com `_ =` em `internal/cli`.
7. Verbos novos da CLI ficam em `espinha/registro.json`. Esta fase não cria verbo; ela só acrescenta flags.

---

## 2. Fronteiras de Ação

### ✅ Sempre
* Todo teste novo nasce vermelho antes do código (Red, depois Green).
* Baseline por hash do caminho legado gravado antes de qualquer mudança (Épico 00).
* Toda flag e todo campo novo é aditivo; o padrão continua legado.

### ⚠️ Perguntar antes
* Mudar a assinatura de `processo.Projetar`, `Converter` ou `fechar.Executar`.
* Mudar o padrão de `--dialeto` (isso é a Fase 7).

### 🚫 Nunca
* Editar `internal/dag/v5/`, `internal/dag/parse.go`, `internal/dag/v2.go`, o oráculo ou o schema v5.3.
* Mudar um byte da saída legada de `fabricar plano`, `validate`, `fabricar` ou `fechar`.
* Commit ou push sem pedido do usuário.

---

## 3. Requisitos

| ID | Requisito | Origem |
| :-- | :-- | :-- |
| R1 | `legoloop validate` valida DAG de major 5 com `v5.Validar`. `dag.Parse` não muda. | F3, P3 |
| R2 | A triagem cobre o nó v5 por `id` ou por `legacy_id`. Triagem existente não muda. | F4, P4, A4.3 |
| R3 | `fabricar plano --dialeto v5 --processo ARQ` grava PLAN, ROUTE v3 e DAG v5.3 pelo caminho oficial, sem passar por `dag.Parse`. | F1, F2, P1, P2, A4.1 |
| R4 | A camada 4 de `fabricar` com `--dialeto v5` grava também o DAG v5.3 do processo. Sem a flag, nada muda. | P6, A4.1 |
| R5 | A etapa 4 de `fechar` valida o DAG v5.3 do processo quando ele existe e exige que `legacy_id` cubra todos os nós do DAG legado. | F5, P5, A4.2 |
| R6 | A paridade Skill×DAG resolve nó por `id` ou `legacy_id`. | F6, A4.2 |
| R7 | Sem `--dialeto v5` e sem `.v5.json`, a saída de `fabricar plano`, `validate`, `fabricar` e `fechar` é igual à de hoje. | Regra "Nunca" |

---

## 4. Decisões de Projeto (para o Stop-Gate 02)

| ID | Decisão | Regra | Motivo |
| :-- | :-- | :-- | :-- |
| D26 | Despacho de `validate` | `loadDAG` lê o campo `version`; major 5 vai para `v5.Validar` e imprime `✓ <dag_id> v<version> — N nós, ondas M`. Qualquer outro caso segue para `dag.Parse`. A triagem do v5 usa a D27. | O arquivo canonico legado não muda. Detecção por conteúdo independe do nome (como D1 do plano mestre). |
| D27 | Triagem por alias | Nova `triagem.ConferirAlias(dir, nos []NoAlias)` com `NoAlias{ID, LegacyID}`. O nó está coberto se a triagem lista o `id` ou o `legacy_id`. `Conferir` fica intacta e `ConferirAlias` a reaproveita. | Estado existente chaveia por ID legado. Renomear quebraria (risco do plano mestre, Seção 10). |
| D28 | `fabricar plano --dialeto v5` | Duas flags novas: `--dialeto` (`legado` padrão ou `v5`) e `--processo ARQ.processo.json`. Com `v5`, `--processo` é obrigatório e `--tickets` é proibido: os Tickets (com `V5`) e o DAG nascem do `Processo` por `processo.GerarCadeiaV5`. A SPEC passada em `--spec` segue verificada por `upstream.VerificarSpec`. Sem `--processo`, o comando recusa com erro claro. | `fabricar plano` não tem `Processo` hoje (F2): ele recebe SPEC e Tickets livres. Ticket livre não carrega contrato nem onda, e misturar daria ROUTE v3 pela metade (`ErrV5Misto`). |
| D29 | `CadeiaV5` expõe os Tickets | `CadeiaV5` ganha o campo `Tickets []plangen.Ticket` (os mesmos usados na ROUTE v3). O progresso do plano nasce deles. Campos atuais não mudam. | `gerarProgressoDoPlano` precisa dos Tickets; sem isso `fabricar plano --dialeto v5` não grava progresso. |
| D30 | Gravação v5 | O DAG v5 é validado por `v5.Validar` e gravado em `docs/dags/<data>_DAG_<NOME>.v5.json`. O DAG legado também é gravado, igual ao de hoje. Falha em qualquer etapa limpa os arquivos gravados (`limparArtefatosPlano`, incluindo o `.v5.json`). | `legoloop validate`, runner e Studio só leem o legado. O v5 é sidecar até a Fase 7. |
| D31 | Camada 4 | `fabricar.Request` ganha `Dialeto string` (`json:"dialeto,omitempty"`). Com `v5`, `plannedFiles` acrescenta o DAG de `processo.ProjetarV5` (`DAGV5`, `DAGV5Nome`). Processo com menos de 3 etapas devolve `ErrV5Pequeno` como aviso e não grava o `.v5.json` (a peça única segue o caminho dela). | `ProjetarV5` já existe (Fase 2). O ganho é só ligar. |
| D32 | Etapa 4 de `fechar` | Novo `auditDAGV5(repoDir, slug, procDAGPath)`: se existir `docs/dags/*_DAG_<SLUG>.v5.json`, valida com `v5.Validar` e exige que todo nó do DAG legado do processo tenha `legacy_id` igual no v5. Sem `.v5.json`, devolve nil. Chamada em `fecharDAG` logo após `auditDAGParity`. | O padrão legado não casa com `.v5.json` (F5), então a nova auditoria não interfere. |
| D33 | Paridade Skill×DAG | `carregarNosParidade` passa a aceitar `id` ou `legacy_id` do nó v5 quando o arquivo é v5. Para DAG legado, nada muda. | A skill cita o ID legado; o v5 preserva esse ID em `legacy_id`. |

### 4.1 Ajustes em relação à INTENT (declarados para o Stop-Gate 02)

| # | INTENT | SPEC | Motivo |
| :-- | :-- | :-- | :-- |
| A1 | P2: com `--dialeto v5` os Tickets ganham `V5` a partir do `Processo`; sem `Processo` recusa. | D28: o comando ganha `--processo` e proibe `--tickets` com `v5`. | O código mostra que `fabricar plano` não tem `Processo`. A recusa da INTENT vira uma flag explícita. |
| A2 | P3: `validate` aceita `.v5.json` por nome e major. | D26: só por major no conteúdo. | O nome não prova nada; o conteúdo prova. |
| A3 | P6: `fabricar plano` e `fabricar` ganham a flag. | D28 e D31. | Os dois pontos são separados e cada um tem seu Épico. |

---

## 5. Contratos

### 5.1 Uso de `fabricar plano`

`legoloop fabricar plano --spec SPEC --tickets T.json [...]` (legado, igual a hoje)
`legoloop fabricar plano --spec SPEC --dialeto v5 --processo ARQ.processo.json [--raiz DIR] [--data AAAA-MM-DD] [--json]`

Saída em `--json` ganha `dag_v5_json_path` (`omitempty`). Sem `--dialeto v5`, o JSON é idêntico.

### 5.2 Erros

| Situação | Resultado |
| :-- | :-- |
| `--dialeto` diferente de `legado` e `v5` | uso, código 2 |
| `--dialeto v5` sem `--processo`, ou com `--tickets` | uso, código 2 |
| Processo com menos de 3 etapas | erro com `ErrV5Pequeno`, nenhum arquivo gravado |
| DAG v5 reprovado em `v5.Validar` | erro, arquivos gravados são removidos |
| `.v5.json` sem `legacy_id` de nó legado, no `fechar` | etapa 4 falha com a lista dos nós |

---

## 6. Arquivos

| Arquivo | Conteúdo |
| :-- | :-- |
| `internal/cli/commands.go` | `loadDAG` despacha major 5 (D26); `cmdValidate` imprime o resumo v5. |
| `internal/cli/validate_v5.go` | `validarDAGV5` e o resumo (novo). |
| `internal/triagem/alias.go` | `NoAlias` e `ConferirAlias` (novo, D27). |
| `internal/cli/fabricar_plano.go`, `fabricar_plano_v5.go` | Flags `--dialeto` e `--processo`; caminho v5 (D28, D30). |
| `internal/processo/v5_cadeia.go` | Campo `Tickets` em `CadeiaV5` (D29). |
| `internal/fabricar/request.go`, `camada4.go` | `Request.Dialeto` e o arquivo `.v5.json` (D31). |
| `internal/fechar/dag_v5.go`, `fechar.go`, `paridade_skill_dag.go` | `auditDAGV5` e a paridade por alias (D32, D33). |
| `internal/*/*_test.go`, `testdata/` | Testes da Seção 7 e baselines por hash. |

---

## 7. Critérios de Aceite e Testes

Corpus: processos de 3, 7 e 8 etapas montados em teste, e `processos/legoloop-fabricar.processo.json`.

### Épico 00: Baseline do caminho legado

* [ ] `AC-E00.1`: **O caminho legado tem baseline por hash**
  * **Dado que:** `fabricar plano` legado sobre uma SPEC e Tickets de teste, `validate` sobre um DAG legado e `fechar` em modo seco sobre um processo de teste.
  * **Quando:** o teste calcula o sha256 de PLAN, ROUTE, DAG e das saídas de texto.
  * **Então:** os hashes ficam em `testdata/` (com `GRAVAR_BASELINE=1`) e o teste compara na execução normal. `go test -count=1 -run 'TestBaselineF4' ./internal/cli/ ./internal/fechar/`

### Épico 01: `validate` e triagem (R1, R2)

* [ ] `AC-E01.1`: **`validate` aceita DAG v5.3**
  * **Dado que:** o DAG de `GerarDAGV5` para o corpus, e um DAG v5 com onda trocada.
  * **Quando:** roda `legoloop validate` sobre cada um.
  * **Então:** o válido sai com 0 e mostra `dag_id`, `version` e as ondas; o inválido sai com código diferente de 0. O baseline legado não muda. `go test -count=1 -run TestValidateV5 ./internal/cli/`
* [ ] `AC-E01.2`: **A triagem cobre por `id` ou `legacy_id`**
  * **Dado que:** triagens que listam IDs legados, IDs novos, os dois e nenhum.
  * **Quando:** chama `ConferirAlias` com nós v5.
  * **Então:** as três primeiras cobrem; a sem nó lista os nós faltantes na mensagem. `Conferir` segue igual. `go test -count=1 ./internal/triagem/`

### Épico 02: `fabricar plano --dialeto v5` (R3)

* [ ] `AC-E02.1`: **A cadeia v5 grava PLAN, ROUTE v3 e DAG v5.3**
  * **Dado que:** uma SPEC aprovada, um processo do corpus e `--dialeto v5 --processo`.
  * **Quando:** roda `fabricar plano`.
  * **Então:** grava PLAN, ROUTE v3 (`schema_version` 3), o DAG legado e o `.v5.json`; o `.v5.json` é igual a `GerarDAGV5(p)` byte a byte e o progresso nasce dos Tickets. `go test -count=1 -run TestFabricarPlanoV5 ./internal/cli/`
* [ ] `AC-E02.2`: **Uso errado e falha não deixam arquivo**
  * **Dado que:** `--dialeto v5` sem `--processo`, com `--tickets`, `--dialeto` desconhecido, processo de 2 etapas e DAG reprovado em `v5.Validar`.
  * **Quando:** roda `fabricar plano`.
  * **Então:** cada caso sai com erro e a pasta `docs/` fica como estava. `go test -count=1 -run TestFabricarPlanoV5Recusa ./internal/cli/`
* [ ] `AC-E02.3`: **Determinismo e legado intacto**
  * **Dado que:** o mesmo processo e a mesma data, 20 execuções; e o baseline do `AC-E00.1`.
  * **Quando:** roda com e sem `--dialeto`.
  * **Então:** os 20 conjuntos têm hash igual; sem `--dialeto`, os hashes do baseline não mudam. `go test -count=1 -run 'TestFabricarPlanoV5Determinismo|TestBaselineF4' ./internal/cli/`

### Épico 03: Camada 4 da fábrica (R4)

* [ ] `AC-E03.1`: **`Request.Dialeto` v5 grava o `.v5.json`**
  * **Dado que:** um pedido de processo completo com `Dialeto` `v5` e modo seco.
  * **Quando:** o motor planeja os arquivos.
  * **Então:** a lista tem o `.v5.json` com o conteúdo de `ProjetarV5`; sem `Dialeto`, a lista é igual à de hoje. `go test -count=1 -run TestCamada4V5 ./internal/fabricar/`
* [ ] `AC-E03.2`: **Valor inválido e processo pequeno**
  * **Dado que:** `Dialeto` `xyz` e um processo de 2 etapas com `v5`.
  * **Quando:** chama `Request.Validate` e o motor.
  * **Então:** `xyz` é recusado; o processo pequeno gera um aviso e nenhum `.v5.json`. `go test -count=1 -run TestCamada4V5Recusa ./internal/fabricar/`
* [ ] `AC-E03.3`: **A flag chega do CLI**
  * **Dado que:** `legoloop fabricar ... --dialeto v5 --dry-run`.
  * **Quando:** a CLI monta o `Request`.
  * **Então:** `Request.Dialeto` vale `v5`; sem a flag, vale vazio. `go test -count=1 -run TestFabricarDialetoFlag ./internal/cli/`

### Épico 04: `fechar` (R5, R6)

* [ ] `AC-E04.1`: **A etapa 4 valida o `.v5.json`**
  * **Dado que:** um processo de teste com DAG legado e `.v5.json` válido; e outro com `.v5.json` adulterado (onda trocada).
  * **Quando:** roda `fecharDAG`.
  * **Então:** o válido passa; o adulterado falha com a mensagem do validador. `go test -count=1 -run TestFecharDAGV5 ./internal/fechar/`
* [ ] `AC-E04.2`: **O `.v5.json` precisa cobrir todo nó legado**
  * **Dado que:** um `.v5.json` válido que não tem `legacy_id` de um nó do legado.
  * **Quando:** roda `fecharDAG`.
  * **Então:** falha com a lista dos nós sem cobertura. `go test -count=1 -run TestFecharDAGV5Cobertura ./internal/fechar/`
* [ ] `AC-E04.3`: **Paridade Skill×DAG por alias, sem mudar o legado**
  * **Dado que:** skill que cita IDs legados e DAG v5 com `legacy_id`; e o baseline do `AC-E00.1`.
  * **Quando:** roda `auditParidadeSkillDAG`.
  * **Então:** a skill confere com o v5 por `legacy_id`; sem `.v5.json`, a saída é a do baseline. `go test -count=1 -run 'TestParidadeSkillDAGV5|TestBaselineF4' ./internal/fechar/`

### Requisitos não funcionais

* [ ] `AC-NF.1`: **Sem dependência nova e sem toque no núcleo**
  * **Quando:** roda `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5`.
  * **Então:** sai com 0.
* [ ] `AC-NF.2`: **Gates mecanicos**
  * **Quando:** roda `taxlinter`, `funclen`, `go vet`, `gofmt -l` nos pacotes tocados, e confere o limite de 24 erros ignorados em `internal/cli`.
  * **Então:** zero violação, `gofmt` vazio, limite respeitado, e nenhum arquivo novo cita v5.2.
* [ ] `AC-NF.3`: **Build, espinha e suíte global verdes**
  * **Quando:** roda `go build -o bin/legoloop.exe ./cmd/legoloop`, `legoloop espinha verificar` e `go test -count=1 ./...` em lotes.
  * **Então:** todos saem com 0.

---

## 8. Riscos

| Risco | Mitigação |
| :-- | :-- |
| O despacho por `version` em `loadDAG` muda a mensagem de erro de DAG legado inválido. | O baseline (AC-E00.1) cobre a mensagem; a leitura de `version` só desvia em major 5. |
| `fabricar plano --dialeto v5` duplica a lógica de `executarFabricarPlano`. | O caminho v5 reaproveita `gerarProgressoDoPlano`, `limparArtefatosPlano` e `concluirFabricarPlano`; testes provam a limpeza. |
| `Request.Dialeto` afeta o JSON do Studio. | O campo é `omitempty`; teste de Studio roda na suíte global. |
| Lentidão: `internal/cli` leva cerca de 94 s e `tools/release` cerca de 85 s. | Rodar em lotes de pacotes (chamada abaixo de 120 s). |
| Limite de 24 erros ignorados em `internal/cli`. | AC-NF.2 confere; os arquivos novos tratam todo erro. |

---

## 9. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/plans/2026-12-10_PLAN_adequacao-dag-v5-fase-4.md` (e TICKETS, ROUTE e DAG), depois do Stop-Gate 02.
* **Gate de Transição:** esta SPEC só vale após a validação humana explícita no chat.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A SPEC atende à sua expectativa? Responda D26 a D33 e os ajustes A1 a A3 (ou aceite como estão).*  
*Somente após a aprovação explícita do usuário, o PLAN da Fase 4 pode ser escrito.*
