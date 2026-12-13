---
id: PLAN-2026-12-13_ROUTE_SHOWCASE_LANDING
status: DRAFT
date: 2026-12-13
schema_version: 2
upstream: [2026-12-13_SPEC_SHOWCASE_LANDING]
covers: [AC-E01.1, AC-E01.2]
---

# 🗺️ PLAN: legoloop-showcase-landing

> **Status:** Em Planejamento  
> **Data:** 2026-12-13  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** Não informada na SPEC  
> **Referência da Especificação:** [docs/specs/2026-12-13_SPEC_SHOWCASE_LANDING.md](../specs/2026-12-13_SPEC_SHOWCASE_LANDING.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-13_ROUTE_SHOWCASE_LANDING.json](../routes/2026-12-13_ROUTE_SHOWCASE_LANDING.json)  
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
| **E01** | legoloop-showcase-landing | 2 | `AC-E01.1`, `AC-E01.2` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — legoloop-showcase-landing

#### Ticket `TICK-01.1` — `e01` — Transformar — peça `curadoria-externa-transformar`
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `out/01_transformar.md` · Spec Anchor `docs/specs/2026-12-13_SPEC_SHOWCASE_LANDING.md#AC-E01.1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `out/01_transformar.md`
* **Verificação (argv, sem shell):** `legoloop validate ~/.aidd/canonical/processos/legoloop-showcase-landing/pipeline.dag.json`
* **Gate (DSL):** `file_exists('out/01_transformar.md') && word_count('out/01_transformar.md') >= 30 && !has_pattern('out/01_transformar.md', '\{\{')`
* **Spec Ref:** `AC-E01.1`

#### Ticket `TICK-01.2` — `e02` — Publicar — peça `laravel-security`
* **Iniciativa:** `nenhum` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `sequential` | **Status:** `PENDING`
* **Dependências:** `["TICK-01.1"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `out/02_publicar.md` · Spec Anchor `docs/specs/2026-12-13_SPEC_SHOWCASE_LANDING.md#AC-E01.2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `out/02_publicar.md`
* **Verificação (argv, sem shell):** `legoloop validate ~/.aidd/canonical/processos/legoloop-showcase-landing/pipeline.dag.json`
* **Gate (DSL):** `file_exists('out/02_publicar.md') && word_count('out/02_publicar.md') >= 30 && !has_pattern('out/02_publicar.md', '\{\{')`
* **Spec Ref:** `AC-E01.2`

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
*Plano de execução fatiado com 2 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
