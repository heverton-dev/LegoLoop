---
id: SPEC-intv_1796041130785873400
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [INTENT-intv_1796041130785873400]
covers: [R1, R2, Q1]
---

# 📋 SPEC: legoloop-motion-style — Recriar o estilo de qualquer motion graphic em Remotion

> **Status:** Proposta para Revisão  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário (Fusão Addy Osmani + Matt Pocock + AIDD-Spec)  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_RECRIAR_O_ESTILO_DE_QUALQUER_M.md](C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-11-30_INTENT_RECRIAR_O_ESTILO_DE_QUALQUER_M.md)  
> **Alvo Primário:** `legoloop-motion-style`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Template:** TEMPLATE_SPEC.md v2.2.0  

---

## 1. Premissas Técnicas Assumidas (Addy Osmani)

1. Runtime Go conforme o `go.mod`, tipos nativos, zero dependências externas novas além do Node.js/Remotion para renderização e ffmpeg para processamento de áudio.
2. Armazenamento em arquivos locais do SO (`internal/motion/storage`), sem banco de dados externo.
3. Comunicação via CLI e chamadas de subprocesso controladas (`exec.CommandContext`) com sanitização rígida de caminhos.
4. Reuso total do pacote interno existente de utilitários de arquivo e logging, criando o novo pacote isolado `internal/motion`.

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries — Addy Osmani)

* **Sempre Fazer:**
  * Desenvolver via TDD estrito (teste unitário falhando antes do código de produção).
  * Manter funções pequenas, enxutas e de responsabilidade única (< 35 linhas).
  * Validar rigorosamente todos os inputs e decodificações de JSON, incluindo caminhos (sem `..`, sem caminho absoluto fora da raiz).
  * Tratar caminhos de forma compatível com Windows e POSIX (`filepath.Join` / `filepath.ToSlash`).
  * Recompilar o binário ao final de qualquer ticket que altere Go (AGENTS.md, regra 5).
* **Perguntar Antes:**
  * Adicionar qualquer nova dependência externa no `go.mod` ou `package.json`.
  * Alterar schemas persistidos no disco que possam quebrar retrocompatibilidade.
  * Alterar contratos públicos de CLI, do DAG do Processo ou de `ROUTE.json`.
  * Modificar regras globais no `AGENTS.md`.
* **Nunca Fazer:**
  * Criar funções vazias com `TODO`, `pass`, `// implementar depois` ou mocks simulados em código de produção (Lei #1: Zero Stubs). Dublês de teste ficam em `_test.go`, apenas nas bordas (E/S, LLM, relógio).
  * Commitar arquivos temporários, segredos ou variáveis de ambiente no git.
  * Ignorar testes falhando ou quebrar a suíte global de testes.
  * Usar `alert()`, `confirm()` ou emojis em frontend (quando houver UI).
  * Permitir mais de 2 rodadas de correção no loop visual sem intervenção explícita.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams — Pocock)

Implementação do motor de recriação de motion graphics (`internal/motion`) que ingere vídeo/URL, aplica `BRAND.md`, gera áudio WAV 48kHz, gera bundle Remotion e executa auditoria visual multimodal iterativa com teto de 2 rodadas.

### Diagrama de Fronteiras (Mermaid)

```mermaid
flowchart TD
    subgraph Entrada ["Camada de Entrada"]
        In1["Video / URL & BRAND.md"]
    end

    subgraph Nucleo ["Núcleo / Engine internal/motion"]
        M1["Analyzer & Roteiro"] --> M2["Remotion Generator"]
        M2 --> M3["Audio WAV 48kHz"]
        M3 --> M4["Auditor Visual Iterativo (max 2)"]
    end

    subgraph Saida ["Camada de Saída"]
        Out1["Vídeo Renderizado & Stems WAV"]
    end

    In1 --> M1
    M4 --> Out1
```

### Costuras de Teste (Test Seams — Pocock)
* **Costura Primária (Highest Seam):** `internal/motion.Engine.Process(ctx, input MotionInput) (MotionOutput, error)`
* **Justificativa:** Isola a lógica de orquestração de ponta a ponta, permitindo injetar mocks apenas nos adaptadores de LLM e motor Remotion/ffmpeg.
* **Costuras Secundárias (opcionais):** `ParseBrand(path string)` e `ValidateAudioSpec(path string)`.
* **Dublês Permitidos (somente nas bordas):** LLM multimodal, sistema de arquivos temporários, execução de CLI Remotion/ffmpeg.

---

## 4. Contratos de Dados & Schemas Formais

```go
// Contrato formal: tipos, erros sentinela e regras de validação.
package motion

import (
	"errors"
	"strings"
)

var (
	ErrInvalidInput = errors.New("motion: entrada inválida ou vazia")
	ErrMaxRoundsExceeded = errors.New("motion: limite de 2 rodadas de auditoria visual excedido")
)

type MotionInput struct {
	SourcePath string `json:"source_path"`
	BrandPath  string `json:"brand_path"`
	OutputDir  string `json:"output_dir"`
}

type MotionOutput struct {
	RenderedVideoPath string  `json:"rendered_video_path"`
	AudioStemsPath    string  `json:"audio_stems_path"`
	VisualScore       float64 `json:"visual_score"`
	AuditRounds       int     `json:"audit_rounds"`
}

func (m MotionInput) Validate() error {
	if strings.TrimSpace(m.SourcePath) == "" || strings.TrimSpace(m.OutputDir) == "" {
		return ErrInvalidInput
	}
	return nil
}
```

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

### Épico 01 — Parser de Estilo e Aplicação de BRAND.md

* [ ] `AC-E01.1`: **Análise bem-sucedida de vídeo e marca**
  * **Dado que:** Um arquivo de vídeo válido em `internal/motion/testdata/sample.mp4` e um `BRAND.md` preenchido
  * **Quando:** A função `ParseAndApplyBrand` for invocada
  * **Então:** Retorna erro `nil` e estrutura de metadados contendo as diretrizes de tipografia e paleta do brand.
* [ ] `AC-E01.2`: **Rejeição de entrada vazia**
  * **Dado que:** Uma struct `MotionInput` com `SourcePath` vazio
  * **Quando:** O método `Validate()` for executado
  * **Então:** Retorna o erro sentinela `ErrInvalidInput`.

### Épico 02 — Renderização Remotion, Áudio WAV 48kHz e Auditoria Visual

* [ ] `AC-E02.1`: **Geração de áudio WAV 48kHz e vídeo com nota >= 8/10**
  * **Dado que:** O projeto Remotion gerado e stems de áudio processados
  * **Quando:** O pipeline de auditoria visual iterativa for executado
  * **Então:** O `VisualScore` resultante é `>= 8.0` e os arquivos de áudio WAV possuem taxa de amostragem de exatamente 48000Hz.
* [ ] `AC-NF.1`: **Teto rígido de rodadas de auditoria visual**
  * **Dado que:** Uma iteração de auditoria visual que falhe em atingir nota 8/10 após 2 tentativas consecutivas
  * **Quando:** A segunda rodada de correção cirúrgica falhar
  * **Então:** O processo é interrompido imediatamente retornando `ErrMaxRoundsExceeded`.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Recriação de motion com BRAND.md e áudio 48kHz | `AC-E01.1`, `AC-E02.1` |
| `R2` | Auditoria visual iterativa com nota 8/10 e teto de 2 rodadas | `AC-E01.2`, `AC-NF.1` |
| `Q1` | Invariantes e testes cobertos | `AC-E01.1`, `AC-E02.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global (Addy Osmani)

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -v ./...`
* **Estática e formatação:** `go vet ./...` e `gofmt -l .` (saída vazia).
* **Dependências intactas:** `git diff --exit-code go.mod go.sum`

### Critério de Done Global
A especificação técnica é considerada **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios binários `AC-E{N}.{M}` e `AC-NF.{K}` estiverem marcados como atendidos (`[x]`).
- [ ] O comando de **Test** passar com exit code 0.
- [ ] `go vet ./...` e `gofmt -l .` não reportarem nada.
- [ ] O comando de **Build** recompilar com sucesso o binário `bin/legoloop.exe`.
- [ ] Zero arquivos temporários ou órfãos residuais.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas assumidas, as fronteiras (boundaries), os contratos e os critérios binários acima atendem à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar o PLAN (`TEMPLATE_PLAN.md`) e a ROUTE (`TEMPLATE_ROUTE.json`).*