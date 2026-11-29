---
id: PLAN-2026-11-28_ROUTE_AUTONOMIA_POR_GRADUA_O_DE_STOP
status: DRAFT
date: 2026-11-28
schema_version: 2
upstream: [2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP]
covers: [AC-E01.1, AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E01.6, AC-E02.1, AC-E02.2, AC-E02.3, AC-E02.4, AC-E02.5, AC-E03.1, AC-E03.2, AC-E03.3, AC-NF.1, AC-NF.2, AC-NF.3]
---

# 🗺️ PLAN: Autonomia por graduação de Stop-Gates

> **Status:** Em Planejamento  
> **Data:** 2026-11-28  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md](../intents/2026-11-28_INTENT_AUTONOMIA_POR_GRADUA_O_DE_STOP.md)  
> **Referência da Especificação:** [docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md](../specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md)  
> **Espelho Executável JSON:** [docs/routes/2026-11-28_ROUTE_AUTONOMIA_POR_GRADUA_O_DE_STOP.json](../routes/2026-11-28_ROUTE_AUTONOMIA_POR_GRADUA_O_DE_STOP.json)  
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
| **E01** | Registro e contagem | 2 | `AC-E01.1`, `AC-E03.1`, `AC-NF.2`, `AC-NF.3`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4`, `AC-E01.5`, `AC-E01.6` | `micro` |
| **E02** | Pedido explícito e reversão | 2 | `AC-E02.2`, `AC-E02.3`, `AC-E02.5`, `AC-E02.1`, `AC-E02.4`, `AC-NF.1` | `micro` |
| **E03** | Recibo e pontuação | 1 | `AC-E03.2`, `AC-E03.3` | `micro` |
| **E04** | Épico E04 | 1 | `AC-E02.1`, `AC-E02.4`, `AC-NF.1` | `micro` |
| **E05** | Épico E05 | 1 |  | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Registro e contagem

#### Ticket `TICK-01.1` — Registro graduacao.json: tipos, validação, criação tardia, recibos só de acréscimo, caminho seguro e arquivo corrompido
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/graduacao/registro.go` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/graduacao/registro_test.go`
* **Outputs:** Artifacts `internal/graduacao/registro.go, internal/graduacao/registro_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/graduacao/` · `go vet ./internal/graduacao/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/graduacao/registro.go') && file_exists('internal/graduacao/registro_test.go')`
* **Spec Ref:** `AC-E01.1, AC-E03.1, AC-NF.2, AC-NF.3`

#### Ticket `TICK-01.2` — Avaliar: conta execução limpa, gradua na sétima, zera por discordância ou correção humana
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/graduacao/avaliar.go` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/graduacao/avaliar_test.go`
* **Outputs:** Artifacts `internal/graduacao/avaliar.go, internal/graduacao/avaliar_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/graduacao/` · `go vet ./internal/graduacao/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/graduacao/avaliar.go') && file_exists('internal/graduacao/avaliar_test.go')`
* **Spec Ref:** `AC-E01.2, AC-E01.3, AC-E01.4, AC-E01.5, AC-E01.6`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Pedido explícito e reversão

#### Ticket `TICK-02.1` — Reversão automática por falha mecânica ou mudança de contrato, com contador recomeçando do zero
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/graduacao/reversao.go` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E02.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/graduacao/reversao_test.go`
* **Outputs:** Artifacts `internal/graduacao/reversao.go, internal/graduacao/reversao_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/graduacao/` · `go vet ./internal/graduacao/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/graduacao/reversao.go') && file_exists('internal/graduacao/reversao_test.go')`
* **Spec Ref:** `AC-E02.2, AC-E02.3, AC-E02.5`

#### Ticket `TICK-02.2` — Pedir: graduação e reversão por pedido explícito, com origem no recibo e imunidade dos Stop-Gates críticos
* **Iniciativa:** `nenhum` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.2","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/graduacao/pedir.go` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/graduacao/pedir_test.go`
* **Outputs:** Artifacts `internal/graduacao/pedir.go, internal/graduacao/pedir_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/graduacao/` · `go vet ./internal/graduacao/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/graduacao/pedir.go') && file_exists('internal/graduacao/pedir_test.go')`
* **Spec Ref:** `AC-E02.1, AC-E02.4, AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Recibo e pontuação

#### Ticket `TICK-03.1` — Historico e ligação com a pontuação: matriz.Generate lê o graduacao.json do Processo
* **Iniciativa:** `nenhum` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-02.1","TICK-02.2","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/graduacao/historico.go, internal/matriz/generate.go` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E03.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/graduacao/historico_test.go`
* **Outputs:** Artifacts `internal/graduacao/historico.go, internal/graduacao/historico_test.go, internal/matriz/generate.go, internal/matriz/generate_test.go`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/graduacao/ ./internal/matriz/` · `go vet ./internal/graduacao/ ./internal/matriz/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/graduacao/historico.go') && file_exists('internal/graduacao/historico_test.go') && file_exists('internal/matriz/generate.go') && file_exists('internal/matriz/generate_test.go')`
* **Spec Ref:** `AC-E03.2, AC-E03.3`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-04.1` — Verbo legoloop graduacao nas 3 vias (CLI, agentes, Studio): avaliar, graduar e reverter, com exit code 2 para gate imune
* **Iniciativa:** `nenhum` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-03.1","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `internal/cli/graduacao.go, internal/cli/cli.go, espinha/registro.json` · Spec Anchor `docs/specs/2026-11-28_SPEC_AUTONOMIA_POR_GRADUA_O_DE_STOP.md#AC-E02.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `internal/cli/graduacao_test.go`
* **Outputs:** Artifacts `internal/cli/graduacao.go, internal/cli/graduacao_test.go, internal/cli/cli.go, espinha/registro.json`
* **Verificação (argv, sem shell):** `go test -count=1 ./internal/cli/ ./internal/espinha/` · `go vet ./internal/cli/`
* **Gate (DSL):** `exit_code == 0 && file_exists('internal/cli/graduacao.go') && file_exists('internal/cli/graduacao_test.go') && file_exists('internal/cli/cli.go') && file_exists('espinha/registro.json')`
* **Spec Ref:** `AC-E02.1, AC-E02.4, AC-NF.1`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-05.1` — Fechamento: build, vet, gofmt, dependências intactas, binário recompilado e documentação viva atualizada
* **Iniciativa:** `nenhum` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-04.1","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `native_swarm` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `AGENTS.md, README.md, bin/legoloop.exe` · Spec Anchor `nenhum` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `AGENTS.md, README.md, bin/legoloop.exe`
* **Verificação (argv, sem shell):** `go build -o bin/legoloop.exe ./cmd/legoloop` · `go vet ./...` · `git diff --exit-code go.mod go.sum`
* **Gate (DSL):** `exit_code == 0 && file_exists('AGENTS.md') && file_exists('README.md') && file_exists('bin/legoloop.exe')`
* **Spec Ref:** `nenhum`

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
