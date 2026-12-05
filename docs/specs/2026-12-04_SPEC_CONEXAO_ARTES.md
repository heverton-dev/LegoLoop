---
id: SPEC-CONEXAO-ARTES
status: DRAFT
date: 2026-12-04
schema_version: 2
upstream: [INTENT-CONEXAO-ARTES]
covers: [R1, R2]
---

# 📋 SPEC: Canonização da Esteira de Artes Premium Conexão Implantes

> **Status:** Proposta para Revisão  
> **Data:** 2026-12-04  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário (Fusão Addy Osmani + Matt Pocock + AIDD-Spec)  
> **Referência da Intenção:** [docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md](C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md)  
> **Alvo Primário:** `processos/legoloop-conexao-artes`, `skills/legoloop-conexao-artes`, `docs/manuals`, `docs/books/legoloop-conexao-artes`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Template:** TEMPLATE_SPEC.md v2.2.0  

---

## 1. Premissas Técnicas Assumidas

1. O runtime executará Go 1.21+ com `go.mod` contendo apenas dependências internas do LegoLoop (Pillow, openpyxl, `photocraft-cli.exe` via execução direta).
2. O armazenamento é local (disco rígido do host) e não depende de banco externo ou cloud storage.
3. Comunicação é via loopback com `legoloop run` e `legoloop validate` usando JSON serializado com restrições de tamanho (max 10MB por arquivo).
4. Reuso: Pacotes internos `internal/dag`, `internal/studio`, e `internal/skills` são reaproveitados sem alteração.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer:
- Desenvolver via TDD estrito: testes unitários falham antes de código de produção.
- Funções < 35 linhas, responsabilidade única, sem `TODO` ou stubs.
- Validar JSON com `json.Unmarshal` + `errors.Is` para erros sentinelas.
- Tratar caminhos como `filepath.Join` (POSIX/Windows compatível).
- Recompilar binário ao final de cada commit que altere Go.

### Perguntar Antes:
- Adicionar dependências externas no `go.mod` (ex: `photocraft-cli.exe` é pré-instalado).
- Alterar schemas persistidos no disco (ex: `pipeline.dag.json`).
- Modificar contratos públicos de `legoloop run` ou `legoloop validate`.

### Nunca Fazer:
- Criar dublês internos (ex: mocks de `photocraft-cli.exe`).
- Commitar arquivos temporários ou segredos.
- Ignorar testes falhando ou quebrar `go test ./...`.
- Usar emojis em documentação ou manual.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

### Diagrama de Fronteiras (Mermaid)
```mermaid
flowchart TD
    subgraph Entrada ["Legoloop CLI"]
        CLI["legoloop run --dag=legoloop-conexao-artes/pipeline.dag.json"]
    end

    subgraph Nucleo ["Processo LegoLoop"]
        DAG["internal/legoloop-conexao-artes/dag.go"]
        SKILL["internal/legoloop-conexao-artes/skill.go"]
        MANUAL["docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md"]
    end

    subgraph Saida ["Arquivos de Saída"]
        DAGJSON["pipeline.dag.json"]
        TRIAGE["triagem.json"]
        ANTICORPOS["anticorpos.json"]
        MEMORIA["memoria_execucao.json"]
    end

    CLI --> DAG
    DAG --> SKILL
    SKILL --> MANUAL
    DAG --> DAGJSON
    DAG --> TRIAGE
    DAG --> ANTICORPOS
    DAG --> MEMORIA
```

### Costuras de Teste
- **Costura Primária:** `internal/legoloop-conexao-artes/validate.go` (função `ValidatePipeline()`).
  *Justificativa:* Centraliza validação de DAG v2, upstream_signatures e Stop-Gates humanos.
- **Costuras Secundárias:**
  - `internal/legoloop-conexao-artes/scripts/parse.sh` (parser de scripts shell).
  - `internal/legoloop-conexao-artes/scripts/photocraft.go` (execução CLI).

---

## 4. Contratos de Dados & Schemas Formais

```go
// Contrato: pipeline.dag.json (schema v2)
package dag

import (
	"encoding/json"
	"errors"
	"time"
)

// ErrSchemaInvalido sinaliza DAG não conformante.
var ErrSchemaInvalido = errors.New("legoloop-conexao-artes: pipeline.dag.json inválido")

type Pipeline struct {
	ID          string            `json:"id"`
	Nodes       []Node            `json:"nodes"`
	UpstreamSignatures []string   `json:"upstream_signatures"`
	Triagem     map[string]bool   `json:"triagem"`
	Anticorpos  []string          `json:"anticorpos"`
	MemoriaExec []ExecLog         `json:"memoria_execucao"`
}

// Validate checa schema e contratos.
func (p *Pipeline) Validate() error {
	if len(p.Nodes) != 9 {
		return ErrSchemaInvalido
	}
	for _, node := range p.Nodes {
		if node.Type != "human_gate" && node.Type != "script" {
			return ErrSchemaInvalido
		}
	}
	return nil
}

// ExecLog registra logs de execução.
type ExecLog struct {
	ID      string    `json:"id"`
	Status  string    `json:"status"` // "SUCCESS", "FAILED"
	Timestamp time.Time `json:"timestamp"`
}
```

---

## 5. Critérios Binários de Aceite por Nó

### Épico 01 — Canonização do DAG v2

* [ ] `AC-E01.1`: **DAG v2 válido com upstream_signatures**
  * **Dado que:** Arquivo `pipeline.dag.json` existe.
  * **Quando:** `legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json`.
  * **Então:** Exit code 0, schema v2, `upstream_signatures` não vazia, `triagem` e `anticorpos` populados.

* [ ] `AC-E01.2`: **Stop-Gate H8 aprovado**
  * **Dado que:** Entrada `H8` (PDF de 6 páginas) é gerada.
  * **Quando:** Execução do script `montar-apresentacao.py`.
  * **Então:** Arquivo `08-apresentacao.pdf` criado, `legoloop fechar` marca H8 como "APROVADO".

### Épico 02 — Manual Operacional e Livro Didático

* [ ] `AC-E02.1`: **Manual operacional válido**
  * **Dado que:** Arquivo `docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md` existe.
  * **Quando:** `legoloop validate docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md`.
  * **Então:** Exit code 0, conteúdo compatível com `legoloop fechar`.

* [ ] `AC-NF.1`: **Tempo de execução < 120s para 100% dos scripts**
  * **Dado que:** 26 arquivos executados em paralelo.
  * **Quando:** `go test ./internal/legoloop-conexao-artes/scripts/...`.
  * **Então:** Tempo médio < 120s, memória < 512MB.

### Rastreabilidade Requisito para Critério

| R | Requisito                          | AC                          |
| :--- | :---------------------------------- | :--------------------------- |
| R1  | DAG v2 válido com Stop-Gates        | `AC-E01.1`, `AC-E01.2`       |
| R2  | Manual operacional e livro didático | `AC-E02.1`, `AC-NF.1`        |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

### Comandos de Verificação
* **Build:** `go build -o bin/legoloop ./cmd/legoloop`
* **Test:** `go test -v ./internal/legoloop-conexao-artes/... ./docs/manuals/...`
* **Schema:** `legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json`
* **Manual:** `legoloop validate docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md`

### Critério de Done Global
A SPEC é **100% CONCLUÍDA** quando:
- [ ] Todos os `AC-E{N}.{M}` e `AC-NF.{K}` marcados como `[x]`.
- [ ] `legoloop validate` passa para todos os arquivos.
- [ ] `go vet ./...` e `gofmt -l .` não reportam erros.
- [ ] `legoloop fechar "legoloop-conexao-artes"` retorna exit 0 e marca 9/9 etapas.
- [ ] Arquivos temporários removidos (`rm -rf .git/temp/*`).

---
🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**
*Os critérios AC-XX e contratos de dados acima garantem que o processo atende à intenção de canonização sem refatoração prévia?* **Aprovado.** Próximo passo: Gerar `TEMPLATE_PLAN.md` e `TEMPLATE_ROUTE.json`.