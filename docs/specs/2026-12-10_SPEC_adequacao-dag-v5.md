---
id: SPEC-adequacao-dag-v5
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [INTENT-adequacao-dag-v5]
covers: [R1, R2, R3]
---

# 📋 SPEC: Fase 0 da adequação à DAG IR-First v5 (oráculo v5.3 e decisões)

> **Status:** Aprovada (Stop-Gate 02, 2026-12-10)  
> **Data:** 2026-12-10  
> **Versão:** 1.0.0  
> **Autor:** Claude Code  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 0  
> **Referência da Intenção:** [docs/intents/2026-12-10_INTENT_adequacao-dag-v5.md](../intents/2026-12-10_INTENT_adequacao-dag-v5.md)  
> **Alvo Primário:** `internal/dag/v5/oraculo`, `schemas`, `docs/specs`  
> **Consome:** INTENT em DRAFT · **Produz:** PLAN e ROUTE da Fase 0  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas (Addy Osmani)

> [!IMPORTANT]
> Alerte no Stop-Gate 02 se alguma premissa estiver incorreta:
1. Runtime: Go conforme o `go.mod`, sem dependências novas. O teste usa só a biblioteca padrão (`crypto/sha256`, `os`, `errors`, `testing`).
2. Armazenamento: arquivos locais. Os 4 arquivos do oráculo são cópias byte a byte; nenhum é editado.
3. Segurança: os caminhos do teste são fixos e relativos ao pacote. Nenhuma entrada externa define caminho (sem `..`, sem caminho absoluto).
4. Reuso: `internal/dag/parse.go`, `internal/dag/v2.go` e o runtime não são tocados. O pacote novo não importa `internal/dag`.
5. Origem: a v5.3 é entrada da Fase 0 (REPORT, Seção 13.2), aceita depois de rodar o validador no template e em 51 mutações (REPORT, Seções 14 e 17).

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries)

* **Sempre Fazer:**
  * Escrever o teste de hash antes de copiar os arquivos (Red), depois copiar (Green).
  * Manter funções pequenas (< 35 linhas) e de responsabilidade única.
  * Tratar caminhos com `filepath.Join`, compatível com Windows e POSIX.
  * Recompilar o binário ao final (AGENTS.md, regra 5), pois entra Go novo.
* **Perguntar Antes:**
  * Aceitar uma versão nova do oráculo (v5.4 ou hash diferente).
  * Adicionar qualquer dependência no `go.mod`.
  * Alterar `AGENTS.md`.
* **Nunca Fazer:**
  * Editar um arquivo do oráculo. Versão nova significa novo hash e novo aceite.
  * Alterar `parse.go`, `v2.go`, o runtime ou qualquer DAG legado nesta fase.
  * Criar função vazia, `TODO` ou mock em código de produção (Lei #1: Zero Stubs).
  * Commitar sem pedido do usuário.
  * Usar `alert()`, `confirm()` ou `prompt()` (sem UI nesta fase).

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams)

A Fase 0 congela a origem da verdade e registra as decisões. Ela não executa DAG v5. Entram 1 pacote Go pequeno (verificação de hash), 4 arquivos copiados e 1 cópia do schema em `schemas/`.

```mermaid
flowchart TD
    subgraph Origem [Origem externa]
        O1[4 arquivos da v5.3 no Desktop]
    end
    subgraph Repo [Repositório]
        C1[internal/dag/v5/oraculo - 4 arquivos]
        C2[schemas/dag.v5.3.schema.json]
        T1[oraculo_test.go - sha256]
    end
    O1 --> C1
    C1 --> C2
    C1 --> T1
```

### Costuras de Teste (Test Seams)
* **Costura Primária:** `VerificarOraculo(dir string, esperado map[string]string) error`. O teste aponta `dir` para um diretório temporário e injeta o mapa de hashes esperado.
* **Justificativa:** a função não conhece o caminho real do repositório. O teste cobre sucesso, arquivo ausente e arquivo alterado sem tocar nos arquivos reais.
* **Costuras Secundárias:** `TestOraculoReal` aplica `Esperado()` ao diretório real do pacote.
* **Dublês Permitidos:** nenhum. O teste usa `t.TempDir()` com arquivos reais.

---

## 4. Contratos de Dados & Schemas Formais

```go
// Contrato da Fase 0: congela o oráculo v5.3 por sha256.
// Imports: crypto/sha256, encoding/hex, errors, fmt, os, path/filepath.
package oraculo

// Esperado devolve um mapa novo de nome de arquivo para sha256 aceito (REPORT, Seção 14).
// É função, não variável global: a espinha (`global-mutavel-nao-justificada`) recusa global mutável.
func Esperado() map[string]string {
	return map[string]string{
		`validate_dag_ir_v5.3.py`:            `75bc64b9c641797b50fc56a0e787fedb75dab9cc67f4fee04509c7f65d63532f`,
		`dag-ir-v5.3.schema.json`:            `cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a`,
		`mandatory-rules.md`:                 `6c08737e574b507aa9eab81d1250659fff7eea3921b12fd28b88491917796144`,
		`pipeline.dag.ir.v5.3.template.json`: `fbdfc4df1c6861d8a98a4e2efa220bde593feb066ca52e58a37dad52b5fe11ab`,
	}
}

var (
	ErrArquivoAusente = errors.New(`oraculo: arquivo ausente`)
	ErrHashDivergente = errors.New(`oraculo: hash divergente`)
)

// VerificarOraculo confere cada arquivo de esperado dentro de dir.
// Devolve ErrArquivoAusente ou ErrHashDivergente, com o nome do arquivo na mensagem.
func VerificarOraculo(dir string, esperado map[string]string) error
```

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

### Épico 01: Oráculo congelado

* [ ] `AC-E01.1`: **Os 4 arquivos reais conferem com o hash aceito (caminho feliz)**
  * **Dado que:** os 4 arquivos estão copiados em `internal/dag/v5/oraculo/`.
  * **Quando:** roda `go test -count=1 -run TestOraculoReal ./internal/dag/v5/oraculo/`.
  * **Então:** exit code 0, e `VerificarOraculo` devolve `nil` para os 4 nomes de `Esperado()`.
* [ ] `AC-E01.2`: **Um byte alterado reprova (caminho de falha)**
  * **Dado que:** um diretório temporário com os 4 arquivos, um deles com 1 byte trocado.
  * **Quando:** chama `VerificarOraculo(dir, Esperado())`.
  * **Então:** devolve erro que satisfaz `errors.Is(err, ErrHashDivergente)` e cita o nome do arquivo alterado.
* [ ] `AC-E01.3`: **Arquivo ausente reprova (caminho de falha)**
  * **Dado que:** um diretório temporário sem `validate_dag_ir_v5.3.py`.
  * **Quando:** chama `VerificarOraculo(dir, Esperado())`.
  * **Então:** devolve erro que satisfaz `errors.Is(err, ErrArquivoAusente)`; nenhum arquivo é criado no diretório.
* [ ] `AC-E01.4`: **O schema em `schemas/` é idêntico ao do oráculo**
  * **Dado que:** `schemas/dag.v5.3.schema.json` e `internal/dag/v5/oraculo/dag-ir-v5.3.schema.json` existem.
  * **Quando:** roda `sha256sum` nos dois.
  * **Então:** os dois hashes são iguais a `cdebd9c716b21cfbbe9f6b7da6a07b9abf509cda4308c4673d2fb88ac243ff5a`.

* [ ] `AC-E01.5`: **O linter de taxonomia aceita o oráculo (achado da aprovação do Stop-Gate 02)**
  * **Dado que:** o CI roda `taxlinter` sobre `internal`, e os arquivos do oráculo trazem `pipeline`, `loop` e `task` (REPORT, Seção 17.5).
  * **Quando:** roda `go run ./tools/taxlinter internal/dag/v5/oraculo`.
  * **Então:** exit code 0, com exceções só por arquivo e por termo em `tools/taxlinter/exceptions.go`. Nenhum byte do oráculo muda.

### Épico 02: Decisões registradas

* [ ] `AC-E02.1`: **D1-D7 registradas**
  * **Dado que:** a Seção 7 desta SPEC existe.
  * **Quando:** roda `grep -c '^| D[1-7] |' docs/specs/2026-12-10_SPEC_adequacao-dag-v5.md`.
  * **Então:** a saída é `7`.
* [ ] `AC-E02.2`: **Ajustes do parecer e lacunas registrados**
  * **Dado que:** as tabelas AJ e L existem na Seção 7.
  * **Quando:** roda `grep -c '^| AJ[1-3] |'` e `grep -c '^| L[0-9]* |'` no mesmo arquivo.
  * **Então:** as saídas são `3` e `11`.
* [ ] `AC-E02.3`: **Inclusões registradas**
  * **Dado que:** a tabela I existe na Seção 7.
  * **Quando:** roda `grep -c '^| I[0-9]* |'` no mesmo arquivo.
  * **Então:** a saída é `14`.

### Épico 03: Sem regressão

* [ ] `AC-NF.1`: **Parser e runtime intactos**
  * **Dado que:** a Fase 0 terminou.
  * **Quando:** roda `git diff --exit-code internal/dag/parse.go internal/dag/v2.go` e `git diff --exit-code go.mod go.sum`.
  * **Então:** os dois comandos saem com código 0.
* [ ] `AC-NF.2`: **Só os caminhos do alvo mudaram**
  * **Dado que:** a Fase 0 terminou.
  * **Quando:** roda `git status --porcelain`.
  * **Então:** toda linha cita `docs/intents`, `docs/specs`, `docs/reports`, `docs/plans`, `docs/routes`, `docs/dags`, `docs/progress`, `internal/dag/v5/oraculo`, `schemas/dag.v5.3.schema.json` ou `tools/taxlinter`.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Oráculo v5.3 congelado no repositório com hash verificado por teste | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4`, `AC-E01.5` |
| `R2` | Decisões, ajustes, lacunas e inclusões registrados para aprovação humana | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` |
| `R3` | Nenhuma regressão no parser, no runtime e nas dependências | `AC-NF.1`, `AC-NF.2` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./internal/dag/...` (e `go test -v ./...` ao fechar o ticket)
* **Estática e formatação:** `go vet ./...` e `gofmt -l .` (saída vazia).
* **Dependências intactas:** `git diff --exit-code go.mod go.sum`

### Critério de Done Global
A Fase 0 é **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios `AC-E01.*`, `AC-E02.*` e `AC-NF.*` estiverem atendidos.
- [ ] O comando de **Test** passar com exit code 0.
- [ ] `go vet ./...` e `gofmt -l .` não reportarem nada.
- [ ] O **Build** recompilar `bin/legoloop.exe` com sucesso.
- [x] O usuário aprovou D1-D7, AJ1-AJ3, L1-L11 e I1-I14 no Stop-Gate 02 (2026-12-10).
- [ ] Zero arquivos temporários ou órfãos residuais.

---

## 7. Decisões e inclusões registradas (insumo das Fases 1 a 7)

Origem: `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md`, Seções 6, 13, 14 e 16.

### 7.1 Decisões arquiteturais

| ID | Decisão | Consequência |
| :-- | :-- | :-- |
| D1 | O mesmo `Parse` aceita o dialeto de major 5; `pipeline.dag.json` aceita os dois dialetos. | Um parser, dois dialetos, detecção explícita. |
| D2 | O `Processo` (Go) continua a fonte de verdade; o DAG v5 é projeção. | `processo.Etapa` ganha os campos v5. |
| D3 | Manter `nivel` (composição) e `complexity_tier` (contagem de nós). | Validar a coerência entre os dois. |
| D4 | Estender com `subprocess_call`, `mcp_call` e `trigger`. A v5.3 já traz as três. | Ficam na suíte `endurecida-go`. |
| D5 | Validador em Go (`internal/dag/v5`); o Python é oráculo de paridade só onde é completo. | Só o validador é portado, não os 213 scripts. |
| D6 | IDs por alias: `id` novo mais `legacy_id`. | Triagem, memória e paridade resolvem por alias. |
| D7 | Endurecer o validador (achados A1-A6 do REPORT). | Regras extras só na suíte `endurecida-go`. |

### 7.2 Ajustes do parecer externo

| ID | Ajuste | Estado |
| :-- | :-- | :-- |
| AJ1 | Duas suítes: `base-v5.2` (paridade com o Python) e `endurecida-go` (só Go). Resolve D5 contra D7. | Aceito, REPORT Seção 13. |
| AJ2 | Fluxo de contrato transitivo: o `input_contract` vem de qualquer ancestral. | Aceito; a v5.3 já aplica (A5). |
| AJ3 | Teste do contexto hermético no `orchestrix` (A5.2b): histórico pai plantado e `max_input_tokens`. | Aceito, Fase 5. |

### 7.3 Lacunas do validador v5.3 (suíte endurecida-go)

| ID | Lacuna | Prova |
| :-- | :-- | :-- |
| L1 | JSON sem `observability` ou `dynamic_routing_engine` dá `KeyError`, sem FAIL. | `validate_dag_ir_v5.3.py:77` |
| L2 | Nó sem `quality_gate` passa no validador; o schema exige. | Execução em `v53_sem_qg.json` deu PASS. |
| L3 | Nó sem `runtime_binding` passa; o schema exige. | Execução em `v53_sem_rb.json` deu PASS. |
| L4 | `trigger.type` inválido passa; o schema tem enum. | Execução em `v53_trigger_ruim.json` deu PASS. |
| L5 | Sem checagem de campos de `mcp_call` e `subprocess_call`. | Leitura do validador. |
| L6 | `legacy_id` sem checagem de unicidade. | Leitura do validador. |
| L7 | `micro` exige 3 nós ou mais; 26 DAGs de 1 nó e 20 de 2 nós não cabem em nenhum tier. | REPORT, Seção 4.1. |
| L8 | O validador cai com traceback em 5 casos: `max_input_tokens` string, `observability` ausente, `dynamic_routing_engine` ausente, nó não objeto, `wave` string. | REPORT, Seção 17.2. |
| L9 | O validador aprova `version` 5.2.0, `dag_id` inválido e nó sem `quality_gate`, `runtime_binding` ou `name`; o schema reprova. | REPORT, Seção 17.3. |
| L10 | `legacy_id` duplicado passa no validador e no schema. | REPORT, Seção 17.4. |
| L11 | `mcp_call` sem `server` e `tool` passa no validador e no schema. | REPORT, Seção 17.4. |

### 7.4 Inclusões ao plano

| ID | Inclusão | Destino |
| :-- | :-- | :-- |
| I1 | O teste de paridade fixa o sha256 da v5.3. | Esta fase (Épico 01) |
| I2 | O validador Go devolve FAIL, nunca pânico, para JSON incompleto. | Fase 1, suíte endurecida-go |
| I3 | Os templates sem `schema_version` passam a declarar o campo. | Fase 6 |
| I4 | O template novo nasce do `Processo` Go, com teste de deriva contra o validador. | Fase 6 |
| I5 | O B1 corrige as 25 dependências de contexto com produtor não ancestral antes da migração. | Plano B, B1 |
| I6 | Não usar `gate.ValidateJSONSchema` com o schema v5.3: ele ignora `enum`, `pattern`, `minItems`, `maximum` e `if/then/allOf`. | Fase 1 |
| I7 | Fixtures negativos (51 mutações) ficam versionados em `internal/dag/v5/testdata/`. | Fase 1 |
| I8 | As 51 mutações viram tabela de testes Go com a mesma decisão PASS/FAIL do Python. | Fase 1 |
| I9 | Oráculo opcional do schema via Python `jsonschema`, só em teste, com skip se faltar. | Fase 1 |
| I10 | Controle de taxonomia nos arquivos novos de `docs/templates`; o CI roda o `taxlinter` ali. | Fase 6 |
| I11 | Teste de fuzz curto sobre `Parse` v5: nunca pânico. | Fase 1 |
| I12 | Os ids A1-A6 mapeiam para códigos de erro Go estáveis (`ErrV5A1` a `ErrV5A6`). | Fase 1 |
| I13 | A verificação do oráculo roda no `fechar` e no CI; hash divergente bloqueia. | Esta fase (Épico 01) |
| I14 | O hash do oráculo usa bytes LF; o teste normaliza `\r\n` antes. | Esta fase (Épico 01) |

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas, as fronteiras, o contrato do oráculo, os critérios binários e as decisões da Seção 7 atendem à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar o PLAN e a ROUTE da Fase 0.*
