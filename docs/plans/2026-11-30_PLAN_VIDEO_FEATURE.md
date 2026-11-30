---
id: PLAN-2026-11-30_ROUTE_VIDEO_FEATURE
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [2026-11-30_SPEC_VIDEO_FEATURE]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E02.1, AC-E02.2, AC-E02.3, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2, AC-E05.1, AC-E05.2, AC-NF.1]
---

# 🗺️ PLAN: legoloop-video-feature — Vídeos Verticais 9:16 de Funcionalidades Individuais

> **Status:** Aprovado pelo Usuário  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_VIDEO_FEATURE.md](../intents/2026-11-30_INTENT_VIDEO_FEATURE.md)  
> **Referência da Especificação:** [docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md](../specs/2026-11-30_SPEC_VIDEO_FEATURE.md)  
> **Espelho Executável JSON:** [docs/routes/2026-11-30_ROUTE_VIDEO_FEATURE.json](../routes/2026-11-30_ROUTE_VIDEO_FEATURE.json)  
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
| **E01** | Contratos 3 Atos, Fonética PT-BR e Safe Zones (`internal/videofeature`) | 1 | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4` | `micro` |
| **E02** | Timeline Audio-First 30fps e Captura Mobile 390x844 | 1 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` | `micro` |
| **E03** | Biblioteca Remotion Vertical 9:16 (`docs/motion-style/library`) | 1 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Orquestrador `Pipeline.Run`, Mux Ducking e CLI `legoloop video-feature` | 2 | `AC-E04.1`, `AC-E04.2`, `AC-NF.1`, `AC-E04.1`, `AC-E04.2`, `AC-NF.1` | `micro` |
| **E05** | Canonização 5 de 5 e Piloto Real no Studio Racha | 1 | `AC-E05.1`, `AC-E05.2`, `AC-NF.1` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Contratos 3 Atos, Fonética PT-BR e Safe Zones (`internal/videofeature`)

#### Ticket `TICK-VF-01` — Contratos FeatureSpec em 3 atos, normalizacao fonetica PT-BR e validacao de Safe Zones 9:16
* **Iniciativa:** `VF` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videofeature/types.go, internal/videofeature/phonetics.go, internal/videofeature/safezone.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videofeature/types_test.go`
* **Outputs:** Artifacts `internal/videofeature/types.go, internal/videofeature/phonetics.go, internal/videofeature/safezone.go, internal/videofeature/types_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videofeature/` · `go vet ./internal/videofeature/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videofeature/types.go') && file_exists('internal/videofeature/phonetics.go') && file_exists('internal/videofeature/safezone.go') && file_exists('internal/videofeature/types_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Timeline Audio-First 30fps e Captura Mobile 390x844

#### Ticket `TICK-VF-02` — Construtor de Timeline audio-first 30fps (15s-30s) e validador de captura PNG mobile 390x844 @2x
* **Iniciativa:** `VF` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-VF-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videofeature/timeline.go, internal/videofeature/viewport.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videofeature/timeline_test.go`
* **Outputs:** Artifacts `internal/videofeature/timeline.go, internal/videofeature/viewport.go, internal/videofeature/timeline_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videofeature/` · `go vet ./internal/videofeature/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videofeature/timeline.go') && file_exists('internal/videofeature/viewport.go') && file_exists('internal/videofeature/timeline_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2, AC-E02.3`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Biblioteca Remotion Vertical 9:16 (`docs/motion-style/library`)

#### Ticket `TICK-VF-03` — Componentes Remotion verticais 9:16 (FeatureHookIntro, FeatureMobileShowcase, FeatureOutroCta) sem regressao no 16:9
* **Iniciativa:** `VF` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-VF-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `docs/motion-style/library/FeatureHookIntro.tsx, docs/motion-style/library/FeatureMobileShowcase.tsx, docs/motion-style/library/FeatureOutroCta.tsx, docs/motion-style/library/index.ts` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `docs/motion-style/library/FeatureHookIntro.tsx, docs/motion-style/library/FeatureMobileShowcase.tsx, docs/motion-style/library/FeatureOutroCta.tsx, docs/motion-style/library/index.ts`
* **Verificação (argv, sem shell):** `cd docs/motion-style/5w1MaQHh-xc/scratch/out/remotion` · `npx remotion compositions src/index-racha.ts`
* **Gate (DSL):** `exit_code == 0 && file_exists('docs/motion-style/library/FeatureHookIntro.tsx') && file_exists('docs/motion-style/library/FeatureMobileShowcase.tsx') && file_exists('docs/motion-style/library/FeatureOutroCta.tsx') && file_exists('docs/motion-style/library/index.ts')`
* **Spec Ref:** `AC-E03.1, AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Orquestrador `Pipeline.Run`, Mux Ducking e CLI `legoloop video-feature`

#### Ticket `TICK-VF-04` — Orquestrador Pipeline.Run com MediaRunner, Path Jail, mux FFmpeg ducking, ffprobe gate e FEATURE_RECEIPT.json
* **Iniciativa:** `VF` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-VF-02","TICK-VF-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/videofeature/pipeline.go, internal/videofeature/runner.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/videofeature/pipeline_test.go`
* **Outputs:** Artifacts `internal/videofeature/pipeline.go, internal/videofeature/runner.go, internal/videofeature/pipeline_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/videofeature/` · `go run ./tools/funclen internal/videofeature`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/videofeature/pipeline.go') && file_exists('internal/videofeature/runner.go') && file_exists('internal/videofeature/pipeline_test.go')`
* **Spec Ref:** `AC-E04.1, AC-E04.2, AC-NF.1`

#### Ticket `TICK-VF-05` — Subcomando CLI legoloop video-feature, despachante e recompilacao fresca bin/legoloop.exe
* **Iniciativa:** `VF` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-VF-04","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/video_feature.go, internal/cli/cli.go` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/video_feature_test.go`
* **Outputs:** Artifacts `internal/cli/video_feature.go, internal/cli/video_feature_test.go, internal/cli/cli.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/ -run TestVideoFeature` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/video_feature.go') && file_exists('internal/cli/video_feature_test.go') && file_exists('internal/cli/cli.go')`
* **Spec Ref:** `AC-E04.1, AC-E04.2, AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Canonização 5 de 5 e Piloto Real no Studio Racha

#### Ticket `TICK-VF-06` — Canonizacao 5 de 5 (processos/legoloop-video-feature, Skill, manual, livro) e piloto real 9:16 Pix no Studio Racha
* **Iniciativa:** `VF` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-VF-05","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `processos/legoloop-video-feature/pipeline.dag.json, skills/legoloop-video-feature/SKILL.md, docs/manuals/2026-11-30_MANUAL_VIDEO_FEATURE.md, docs/video-feature/studio-racha/pix/scratch/out/feature-studio-racha-pix.mp4` · Spec Anchor `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md#AC-E05.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `processos/legoloop-video-feature/pipeline.dag.json, skills/legoloop-video-feature/SKILL.md, docs/manuals/2026-11-30_MANUAL_VIDEO_FEATURE.md, docs/video-feature/studio-racha/pix/scratch/out/feature-studio-racha-pix.mp4`
* **Verificação (argv, sem shell):** nenhuma (confirmação manual pelo gate)
* **Gate (DSL):** `prompt('Execute manualmente e confirme exit code 0: bin/legoloop.exe validate processos/legoloop-video-feature/pipeline.dag.json')`
* **Spec Ref:** `AC-E05.1, AC-E05.2, AC-NF.1`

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
*Plano de execução fatiado com 6 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
