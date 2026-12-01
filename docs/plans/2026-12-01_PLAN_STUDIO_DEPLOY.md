---
id: PLAN-2026-12-01_ROUTE_STUDIO_DEPLOY
status: DRAFT
date: 2026-12-01
schema_version: 2
upstream: [2026-12-01_SPEC_STUDIO_DEPLOY]
covers: [AC-E01.1, AC-E01.2, AC-E02.1, AC-E02.2, AC-E03.1, AC-E03.2, AC-E04.1, AC-E04.2]
---

# 🗺️ PLAN: Processo Canonizado legoloop-studio-deploy

> **Status:** Em Planejamento  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_STUDIO_DEPLOY.md](../intents/2026-12-01_INTENT_STUDIO_DEPLOY.md)  
> **Referência da Especificação:** [docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md](../specs/2026-12-01_SPEC_STUDIO_DEPLOY.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-01_ROUTE_STUDIO_DEPLOY.json](../routes/2026-12-01_ROUTE_STUDIO_DEPLOY.json)  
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
| **E01** | Épico E01 | 1 | `AC-E01.1`, `AC-E01.2` | `micro` |
| **E02** | Épico E02 | 1 | `AC-E02.1`, `AC-E02.2` | `micro` |
| **E03** | Épico E03 | 1 | `AC-E03.1`, `AC-E03.2` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E04.1`, `AC-E04.2` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-SD-01` — Contratos, leitor seguro de .env por perfil e guias passo a passo por provedor
* **Iniciativa:** `SD` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodeploy/types.go, internal/studiodeploy/env_guia.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodeploy/env_guia_test.go`
* **Outputs:** Artifacts `internal/studiodeploy/types.go, internal/studiodeploy/env_guia.go, internal/studiodeploy/env_guia_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studiodeploy/` · `go vet ./internal/studiodeploy/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodeploy/types.go') && file_exists('internal/studiodeploy/env_guia.go') && file_exists('internal/studiodeploy/env_guia_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E01.2`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-SD-02` — Preflight agnostico de zip (Dockerfile e YAML) e cliente Launcher via cookie de sessao
* **Iniciativa:** `SD` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodeploy/pacote.go, internal/studiodeploy/launcher_cookie.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodeploy/launcher_cookie_test.go`
* **Outputs:** Artifacts `internal/studiodeploy/pacote.go, internal/studiodeploy/launcher_cookie.go, internal/studiodeploy/launcher_cookie_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studiodeploy/` · `go vet ./internal/studiodeploy/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodeploy/pacote.go') && file_exists('internal/studiodeploy/launcher_cookie.go') && file_exists('internal/studiodeploy/launcher_cookie_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-SD-03` — Provisionamento de Launcher novo, Swarm direto via SSH e repositorio satelite GitHub
* **Iniciativa:** `SD` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodeploy/swarm_ssh.go, internal/studiodeploy/github_satelite.go` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md#AC-E03.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodeploy/infra_test.go`
* **Outputs:** Artifacts `internal/studiodeploy/swarm_ssh.go, internal/studiodeploy/github_satelite.go, internal/studiodeploy/infra_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/studiodeploy/` · `go vet ./internal/studiodeploy/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodeploy/swarm_ssh.go') && file_exists('internal/studiodeploy/github_satelite.go') && file_exists('internal/studiodeploy/infra_test.go')`
* **Spec Ref:** `AC-E03.1, AC-E03.2`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-SD-04` — Orquestrador com esteira para-deploy para em-producao, subcomando studio-deploy e canonizacao 5 de 5
* **Iniciativa:** `SD` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-SD-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/studiodeploy/runner.go, internal/cli/studio_deploy.go, processos/legoloop-studio-deploy/pipeline.dag.json, skills/legoloop-studio-deploy/SKILL.md` · Spec Anchor `docs/specs/2026-12-01_SPEC_STUDIO_DEPLOY.md#AC-E04.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/studiodeploy/runner_test.go`
* **Outputs:** Artifacts `internal/studiodeploy/runner.go, internal/studiodeploy/runner_test.go, internal/cli/studio_deploy.go, internal/cli/studio_deploy_test.go, processos/legoloop-studio-deploy/pipeline.dag.json, skills/legoloop-studio-deploy/SKILL.md`
* **Verificação (argv, sem shell):** `go test -count=1 -cover ./internal/studiodeploy/` · `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/studiodeploy/runner.go') && file_exists('internal/studiodeploy/runner_test.go') && file_exists('internal/cli/studio_deploy.go') && file_exists('internal/cli/studio_deploy_test.go') && file_exists('processos/legoloop-studio-deploy/pipeline.dag.json') && file_exists('skills/legoloop-studio-deploy/SKILL.md')`
* **Spec Ref:** `AC-E04.1, AC-E04.2`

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
*Plano de execução fatiado com 4 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
