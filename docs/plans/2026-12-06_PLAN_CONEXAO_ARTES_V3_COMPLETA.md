---
id: PLAN-2026-12-06_ROUTE_CONEXAO_ARTES_V3_COMPLETA
status: DRAFT
date: 2026-12-06
schema_version: 2
upstream: [2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA]
covers: []
---

# 🗺️ PLAN: 2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA

> **Status:** Em Planejamento  
> **Data:** 2026-12-06  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md](../intents/2026-12-04_INTENT_CONEXAO_ARTES.md)  
> **Referência da Especificação:** [docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md](../specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md)  
> **Espelho Executável JSON:** [docs/routes/2026-12-06_ROUTE_CONEXAO_ARTES_V3_COMPLETA.json](../routes/2026-12-06_ROUTE_CONEXAO_ARTES_V3_COMPLETA.json)  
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
| **E01** | Épico E01 | 1 | `EARS-R1` | `micro` |
| **E02** | Épico E02 | 1 | `EARS-R2` | `micro` |
| **E03** | Épico E03 | 1 | `EARS-R3` | `micro` |
| **E04** | Épico E04 | 1 | `EARS-R4` | `micro` |
| **E05** | Épico E05 | 1 | `EARS-R5` | `micro` |
| **E06** | Épico E06 | 1 | `EARS-R6` | `micro` |
| **E07** | Épico E07 | 1 | `EARS-R7` | `micro` |
| **E08** | Épico E08 | 1 | `EARS-R8` | `micro` |

> Regra de cobertura: a união da coluna "Critérios de Aceite Cobertos" deve ser igual ao conjunto de `AC-*` da SPEC.

---

## 3. Decomposição Estruturada de Tickets (Espelho 1:1 com ROUTE.json)

### Épico 01 — Épico E01

#### Ticket `TICK-CA3-01` — n00/n01: Entrevista planilha-primeiro, fio condutor, gatilhos, copy dupla (com-preco/sem-preco) e preservacao de faixas
* **Iniciativa:** `CA3` | **Épico:** `E01` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `[]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_preparar-briefing.py, skills/legoloop-conexao-artes/SKILL.md` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R1` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_preparar-briefing.py, skills/legoloop-conexao-artes/SKILL.md`
* **Verificação (argv, sem shell):** `uv run --with pytest python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_briefing_copy_e_faixas`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_preparar-briefing.py') && file_exists('skills/legoloop-conexao-artes/SKILL.md')`
* **Spec Ref:** `EARS-R1`

### 🛑 STOP-GATE HUMANO (`SG-E01`)
* **Gate (DSL):** `prompt('Evidências do Épico 01 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 02 — Épico E02

#### Ticket `TICK-CA3-02` — n02: Desmembramento unitario estrito, FTS5 sem silencio de erro e matriz peca->codigos em selecao-produtos.json
* **Iniciativa:** `CA3` | **Épico:** `E02` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-01","SG-E01"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_desmembrar-ativos.py, skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-folha-ativos.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R2` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_desmembrar-ativos.py, skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-folha-ativos.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow --with numpy python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_selecao_mapa_pecas`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_desmembrar-ativos.py') && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-folha-ativos.py')`
* **Spec Ref:** `EARS-R2`

### 🛑 STOP-GATE HUMANO (`SG-E02`)
* **Gate (DSL):** `prompt('Evidências do Épico 02 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 03 — Épico E03

#### Ticket `TICK-CA3-03` — n03: Engenharia reversa OCR/fundo, separacao DNA da Rota vs catalogo de arquetipos de grid e absorcao PSD multi-prancheta
* **Iniciativa:** `CA3` | **Épico:** `E03` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-02","SG-E02"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-previa-conceito.py, skills/legoloop-conexao-artes/scripts/2026-12-05_absorver-conceito-psd.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R3` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-previa-conceito.py, skills/legoloop-conexao-artes/scripts/2026-12-05_absorver-conceito-psd.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_conceito_dna_e_arquetipos`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_gerar-previa-conceito.py') && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_absorver-conceito-psd.py')`
* **Spec Ref:** `EARS-R3`

### 🛑 STOP-GATE HUMANO (`SG-E03`)
* **Gate (DSL):** `prompt('Evidências do Épico 03 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 04 — Épico E04

#### Ticket `TICK-CA3-04` — n04: Filtro estrito de herois por peca via selecao-produtos.json, catalogo de grids sem repeticao consecutiva, suporte a faixas e copy de objetivo em sem-preco
* **Iniciativa:** `CA3` | **Épico:** `E04` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-03","SG-E03"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_produzir-campanha.py, skills/legoloop-conexao-artes/scripts/2026-12-04_auditar-psd.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R4` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_produzir-campanha.py, skills/legoloop-conexao-artes/scripts/2026-12-04_auditar-psd.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_producao_herois_e_grids`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_produzir-campanha.py') && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-04_auditar-psd.py')`
* **Spec Ref:** `EARS-R4`

### 🛑 STOP-GATE HUMANO (`SG-E04`)
* **Gate (DSL):** `prompt('Evidências do Épico 04 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 05 — Épico E05

#### Ticket `TICK-CA3-05` — n05: Suporte a grupos heterogeneos por arquetipo no diff H4 e validacao ativo<->copy
* **Iniciativa:** `CA3` | **Épico:** `E05` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-04","SG-E04"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_refinar-e-comparar.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R5` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_refinar-e-comparar.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_refinamento_heterogeneo`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_refinar-e-comparar.py')`
* **Spec Ref:** `EARS-R5`

### 🛑 STOP-GATE HUMANO (`SG-E05`)
* **Gate (DSL):** `prompt('Evidências do Épico 05 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 06 — Épico E06

#### Ticket `TICK-CA3-06` — n06: Manifesto com arquetipo/ativos, storyboard e PDF 7 pags com fio condutor, diversidade estrutural e comparativo com-preco vs sem-preco
* **Iniciativa:** `CA3` | **Épico:** `E06` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-05","SG-E05"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_empacotar-entrega.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R6` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_empacotar-entrega.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py -k test_entrega_e_manifesto`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_empacotar-entrega.py')`
* **Spec Ref:** `EARS-R6`

### 🛑 STOP-GATE HUMANO (`SG-E06`)
* **Gate (DSL):** `prompt('Evidências do Épico 06 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 07 — Épico E07

#### Ticket `TICK-CA3-07` — n07 e DAG: Promocao de todos arquetipos aprovados ao FTS5, atualizacao de pipeline.dag.json e documentacao viva
* **Iniciativa:** `CA3` | **Épico:** `E07` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-06","SG-E06"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/2026-12-05_retrospectiva-processo.py, processos/legoloop-conexao-artes/pipeline.dag.json, docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R7` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/2026-12-05_retrospectiva-processo.py, processos/legoloop-conexao-artes/pipeline.dag.json, docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md`
* **Verificação (argv, sem shell):** `legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/2026-12-05_retrospectiva-processo.py') && file_exists('processos/legoloop-conexao-artes/pipeline.dag.json') && file_exists('docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md')`
* **Spec Ref:** `EARS-R7`

### 🛑 STOP-GATE HUMANO (`SG-E07`)
* **Gate (DSL):** `prompt('Evidências do Épico 07 aprovadas? Autoriza iniciar o próximo épico?')`
- [ ] Tickets anteriores executados com sucesso (PASS nos gates mecânicos).
- [ ] Evidências de testes unitários verdes apresentadas ao usuário.
- [ ] Autorização explícita do usuário concedida para prosseguir.

---

### Épico 08 — Épico E08

#### Ticket `TICK-CA3-08` — Suite unitaria completa e Teste E2E limpo com fixtures_black_friday apos as correcoes
* **Iniciativa:** `CA3` | **Épico:** `E08` | **Nature:** `micro` | **Tipo:** `unit_no` | **Modo de Execução:** `tdd_red_green` | **Status:** `PENDING`
* **Dependências:** `["TICK-CA3-07","SG-E07"]`
* **Isolamento:** Workspace `local` · Executor `orchestrix_hermetic` · Subagentes `false` · Write Boundary `strict`
* **Roteamento:** Harness `9router` · Modelo `code-pro` · Effort `high` · Fallback Harness `antigravity` · Modelo `flash`
* **Tooling:** Runtime `legoloop` · MCPs Requeridos `false` · Allowlist `[]`
* **Limites & Resiliência:** Timeout `180s` · Retries `1` · Entrada `16000` tokens · Teto de saída `600` tokens · Rollback `stash_changes`
* **Inputs:** Source Files `skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py` · Spec Anchor `docs/specs/2026-12-06_SPEC_CONEXAO_ARTES_V3_COMPLETA.md#EARS-R8` · Context Artifacts `[]`
* **Alvo de Teste TDD:** `nenhum`
* **Outputs:** Artifacts `skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py`
* **Verificação (argv, sem shell):** `uv run --with pytest --with pillow --with openpyxl --with numpy python -m pytest skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py`
* **Gate (DSL):** `exit_code == 0 && file_exists('skills/legoloop-conexao-artes/scripts/test_conexao_artes_v3.py')`
* **Spec Ref:** `EARS-R8`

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
*Plano de execução fatiado com 8 tickets. Deseja aprovar o plano e liberar a execução autônoma do BUILD?*  
*Aprovado este documento e gerado o ROUTE correspondente, o BUILD pode ser iniciado.*
