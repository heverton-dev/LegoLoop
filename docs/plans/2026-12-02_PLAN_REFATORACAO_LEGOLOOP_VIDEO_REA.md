---
id: PLAN-2026-12-02_ROUTE_REFATORACAO_LEGOLOOP_VIDEO_REA
status: DRAFT
date: 2026-12-02
schema_version: 2
upstream: [2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1]
---

# 🗺️ PLAN: Refatoração Completa do legoloop-video-rea (V2)

> **Status:** Em Planejamento  
> **Data:** 2026-12-02  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_REFATORACAO_LEGOLOOP_VIDEO_REA.md](../intents/2026-12-02_INTENT_REFATORACAO_LEGOLOOP_VIDEO_REA.md)  
> **Referência da Especificação:** [docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md](../specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-02_ROUTE_REFATORACAO_LEGOLOOP_VIDEO_REA.json](../routes/2026-12-02_ROUTE_REFATORACAO_LEGOLOOP_VIDEO_REA.json)  
> **Template:** TEMPLATE_PLAN.md v2.2.0 (espelha TEMPLATE_ROUTE.json v2.2.0)  

---

## 1. Estratégia de Execução & Governança de Loteamento

* **Engine:** `orchestrix_hermetic` (execução isolada por Peça, sem context bloat)
* **Nível de Supervisão:** `epic`
* **Permissão de Subagentes:** `false` ou `ephemeral` (AGENTS.md, regra 4: agente de harness proibido; subagente efêmero só com as seis condições)
* **TDD Estrito:** `true` (Red ➔ Green ➔ Refactor obrigatório antes de qualquer código de produção)
* **Limite de Workers Paralelos:** `2`
* **Timeout Padrão por Peça:** `180s`
* **Política de Rollback:** global `abort_processo`; por nó `stash_changes`

---

## 2. Mapa Geral de Épicos & Rastreabilidade de Critérios

| Épico ID | Nome do Épico | Total Tickets | Critérios de Aceite Cobertos | Natureza Dominante |
|---|---|---|---|---|
| **E01** | Entrada Universal e Coleta de Links / Keyframes | 2 | `AC-E01.1`, `AC-E01.2` | `micro` |
| **E02** | Curadoria Conectada ao Cofre (`internal/matriz`) e Custos Reais | 2 | `AC-E02.1`, `AC-E02.2` | `micro` |
| **E03** | DAG Dinâmico, Paridade de Fábrica e Stop-Gate | 2 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Validação Global e Reexecução Real | 1 | `AC-E04.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Entrada Universal e Coleta de Links / Keyframes

#### Ticket `TICK-01.1` — Suportar LinkedIn, web genérica e caminhos locais em DetectPlatform e DownloadWithRunner
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videorea/types.go, internal/videorea/crawler.go, internal/videorea/crawler_download.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videorea/crawler_test.go`
* **Outputs:** Artifacts `internal/videorea/types.go, internal/videorea/crawler.go, internal/videorea/crawler_download.go, internal/videorea/crawler_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea -run TestDetectPlatform`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videorea/types.go') && file_exists('internal/videorea/crawler.go') && file_exists('internal/videorea/crawler_download.go') && file_exists('internal/videorea/crawler_test.go')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — Extrair links externos da descrição e coletar materiais gratuitos em scratch/assets
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videorea/assets_collect.go, internal/videorea/crawler_download.go, internal/videorea/forensics.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/videorea/assets_collect.go, internal/videorea/crawler_download.go, internal/videorea/forensics.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea -run TestCollectFreeAssets`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videorea/assets_collect.go') && file_exists('internal/videorea/crawler_download.go') && file_exists('internal/videorea/forensics.go')`
* **Spec Ref:** `AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Curadoria Conectada ao Cofre (`internal/matriz`) e Custos Reais

#### Ticket `TICK-02.1` — Conectar curadoria ao registro do Cofre via internal/matriz e ranquear peças
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videorea/vault_match.go, internal/videorea/curator.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videorea/curator_test.go`
* **Outputs:** Artifacts `internal/videorea/vault_match.go, internal/videorea/curator.go, internal/videorea/curator_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea -run TestCurateAgainstMatrixWithVault`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videorea/vault_match.go') && file_exists('internal/videorea/curator.go') && file_exists('internal/videorea/curator_test.go')`
* **Spec Ref:** `AC-E02.1`

#### Ticket `TICK-02.2` — Calcular soma real de custos pagos e ampliar substitutos soberanos e diagnóstico de SO
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videorea/original_matrix.go, internal/videorea/curator.go, internal/videorea/fit_diagnosis.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videorea/original_matrix_test.go`
* **Outputs:** Artifacts `internal/videorea/original_matrix.go, internal/videorea/curator.go, internal/videorea/fit_diagnosis.go, internal/videorea/original_matrix_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea -run TestOriginalMatrix`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videorea/original_matrix.go') && file_exists('internal/videorea/curator.go') && file_exists('internal/videorea/fit_diagnosis.go') && file_exists('internal/videorea/original_matrix_test.go')`
* **Spec Ref:** `AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — DAG Dinâmico, Paridade de Fábrica e Stop-Gate

#### Ticket `TICK-03.1` — Gerar DAG dinâmico fiel às etapas do vídeo com triagem.json e anticorpos.json válidos
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videorea/dag_dynamic.go, internal/videorea/bundle_factory.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videorea/bundle_test.go`
* **Outputs:** Artifacts `internal/videorea/dag_dynamic.go, internal/videorea/bundle_factory.go, internal/videorea/bundle_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea -run TestTargetBundle`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videorea/dag_dynamic.go') && file_exists('internal/videorea/bundle_factory.go') && file_exists('internal/videorea/bundle_test.go')`
* **Spec Ref:** `AC-E03.1`

#### Ticket `TICK-03.2` — Adicionar controle --stop-gate em video-rea run e validar fluxo na CLI
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/video_rea.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/video_rea_test.go`
* **Outputs:** Artifacts `internal/cli/video_rea.go, internal/cli/video_rea_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli -run TestVideoRea`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/video_rea.go') && file_exists('internal/cli/video_rea_test.go')`
* **Spec Ref:** `AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Validação Global e Reexecução Real

#### Ticket `TICK-04.1` — Isolar raiz no video-rea run, validar gates globais, recompilar e reexecutar no vídeo alvo
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.2","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/video_rea.go, internal/videorea/bundle_factory.go` · Spec Anchor `docs/specs/2026-12-02_SPEC_REFATORACAO_LEGOLOOP_VIDEO_REA.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `internal/cli/video_rea.go, internal/videorea/bundle_factory.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videorea/... ./internal/cli -run TestVideoRea|TestCmdEspinhaVerificarRepositorioReal|TestInstalarSkills`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/video_rea.go') && file_exists('internal/videorea/bundle_factory.go')`
* **Spec Ref:** `AC-E04.1`

## 4. Homologação Final & Fechamento da Demanda (`SG-FINAL`)

Ao concluir todos os épicos, executar nesta ordem (cada comando é um argv, sem shell):
1. Suíte de regressão global: `go test ./...`
2. Estática e formatação: `go vet ./...` e `gofmt -l .` (saída vazia). `golangci-lint run ./...` apenas se instalado e configurado.
3. Recompilação obrigatória do binário: `go build -o bin/legoloop.exe ./cmd/legoloop`
4. Emissão do relatório formal em `docs/reports/`
5. Registro de histórico da sessão via `faz-session --id <ID> --format all`

* **Gate (DSL):** `exit_code == 0 && file_exists('bin/legoloop.exe')`

---

🛑 **STOP-GATE 03 DE AUDITORIA HUMANA:**  
*Plano de execução fatiado com 7 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
