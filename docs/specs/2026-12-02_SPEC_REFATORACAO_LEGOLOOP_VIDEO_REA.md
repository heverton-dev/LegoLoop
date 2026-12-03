---
id: SPEC-VIDEO-REA-V2
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTENT-VIDEO-REA-V2]
covers: [R1, R2, R3, R4, R5, R6, R7]
---

# 📋 SPEC: Refatoração Completa do legoloop-video-rea (V2)

> **Status:** Aprovado pelo Usuário
> **Data:** 2026-12-02
> **Versão:** 2.0.0
> **Autor:** LegoLoop (Fusão Addy Osmani + Matt Pocock + AIDD-Spec)
> **Iniciativa:** Evolução Estrutural do Macroprocesso Video-REA
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_REFATORACAO_LEGOLOOP_VIDEO_REA.md](../intents/2026-12-02_INTENT_REFATORACAO_LEGOLOOP_VIDEO_REA.md)
> **Alvo Primário:** internal/videorea, internal/cli
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE
> **Template:** TEMPLATE_SPEC.md v2.0.0

---

## 1. Premissas Técnicas Assumidas (Addy Osmani)

1. Runtime Go conforme `go.mod`, sem novas dependências externas.
2. Reuso direto de `internal/matriz` (`LerRegistro`, `Rank`) para ranquear peças do Cofre contra as necessidades do vídeo.
3. Uso de `yt-dlp` com fallback `--compat-options no-certifi` em erro SSL para fontes online e leitura direta/FFmpeg para vídeos locais.
4. Geração hermética de todos os artefatos do bundle dentro de `docs/videorea/<slug>/` sem poluir `processos/` e `skills/` da raiz até fechamento explícito (mantendo retrocompatibilidade de `MaterializeAndProject` quando `repoRoot` é passado explicitamente por testes/chamadores).

---

## 2. Fronteiras de Ação & Regras de Governança

* **Sempre Fazer:** TDD Red-Green-Refactor; funções <= 35 linhas (`funclen`); zero stubs; path jail; `go vet`, `gofmt`, `go build -o bin/legoloop.exe ./cmd/legoloop`.
* **Perguntar Antes:** Alterar contratos públicos ou schemas JSON quebrando testes existentes.
* **Nunca Fazer:** Gravar stub de zeros como PDF; ignorar erros com `_ =`; forçar bypass de login/CAPTCHA.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams — Pocock)

```mermaid
flowchart TD
    subgraph Entrada ["Ingestao Universal"]
        In1["URL (YouTube/Insta/TikTok/LinkedIn/Web) ou Local"] --> C1["DetectPlatform + DownloadWithRunner"]
        C1 --> L1["ExtractDescriptionLinks + Keyframes OCR"]
    end

    subgraph Nucleo ["Forense e Curadoria Real"]
        L1 --> F1["ExtractForensicsWithBrain"]
        F1 --> M1["CurateAgainstMatrixWithVault (internal/matriz + SO)"]
        M1 --> SG1["Stop-Gate (--stop-gate ou --approve)"]
    end

    subgraph Fabrica ["Materializacao Dinamica"]
        SG1 --> D1["buildDynamicDAG + triagem.json + anticorpos.json"]
        D1 --> B1["compileBookPDF (pandoc + typst) + SKILL.md + Governanca"]
    end
```

### Costuras de Teste (Test Seams — Pocock)
* **Costura Primária:** `videorea.MaterializeAndProjectWithBrain(ctx, report, baseDir, repoRoot, b)` e `cli.Run(ctx, args, deps)`.
* **Costuras Secundárias:** `DetectPlatform`, `DownloadWithRunner`, `ExtractDescriptionLinks`, `CurateAgainstMatrixWithVault`, `BuildOriginalMatrix`, `BuildDynamicDAG`.
* **Dublês Permitidos:** `Runner` e `brain.Brain` em `_test.go`.

---

## 4. Contratos de Dados & Schemas Formais

```go
package videorea

const (
	PlatformLinkedIn Platform = "linkedin"
	PlatformWeb      Platform = "web"
)

type ExtractedLink struct {
	URL         string `json:"url"`
	Kind        string `json:"kind"` // github | free_asset | tool | reference
	Downloaded  bool   `json:"downloaded,omitempty"`
	LocalPath   string `json:"local_path,omitempty"`
	Note        string `json:"note,omitempty"`
}

type MatchedVaultPiece struct {
	Ref     string  `json:"ref"`
	Nome    string  `json:"nome"`
	Tipo    string  `json:"tipo"`
	Aptidao float64 `json:"aptidao"`
	Motivo  string  `json:"motivo"`
}
```

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

### Épico 01 — Entrada Universal e Coleta de Links / Keyframes

* [ ] `AC-E01.1`: **Detecção de LinkedIn, sites web e arquivos locais diretos**
  * **Dado que:** URLs `https://www.linkedin.com/posts/abc`, `https://site.com/video.mp4` e caminho `C:\videos\aula.mp4` ou `./demo.mp4`
  * **Quando:** `DetectPlatform` é invocada
  * **Então:** retorna `PlatformLinkedIn`, `PlatformWeb` e `PlatformLocal` respectivamente sem erro; URLs vazias ou `ftp://` continuam retornando `ErrInvalidURL`
* [ ] `AC-E01.2`: **Extração de links da descrição e descarga segura de materiais gratuitos**
  * **Dado que:** descrição contendo `https://github.com/obra/superpowers` e `https://exemplo.com/guia.txt`
  * **Quando:** `ExtractDescriptionLinks` e `CollectFreeAssets` são executados com HTTP fetcher injetável
  * **Então:** lista os links classificados em `ExternalLinks` e baixa o material gratuito acessível para `scratch/assets/`, sem falhar o pipeline se um link externo retornar erro HTTP

### Épico 02 — Curadoria Conectada ao Cofre (`internal/matriz`) e Custos Reais

* [ ] `AC-E02.1`: **Consulta ao registro real do Cofre via `internal/matriz`**
  * **Dado que:** `ForensicsDossier` com necessidades/etapas e um `registry_matrix.json` com peças tipadas
  * **Quando:** `CurateAgainstMatrixWithVault` é invocada
  * **Então:** `MatchedVaultPieces` contém as peças ranqueadas pelo `matriz.Rank` com `Ref`, `Aptidao` e `Motivo` reais
* [ ] `AC-E02.2`: **Soma real de custos pagos e cobertura ampliada de ferramentas**
  * **Dado que:** `ForensicsDossier` citando `Higgsfield` (R$ 49), `Claude` (R$ 110) e `Photoshop`
  * **Quando:** `BuildOriginalMatrix` e `CurateAgainstMatrix` são executadas
  * **Então:** `TotalMonthlyCost` reflete a soma real das ferramentas identificadas (não `R$ 180,00` fixo) e `Photoshop` recebe substituto gratuito soberano com diagnóstico no SO

### Épico 03 — DAG Dinâmico, Paridade de Fábrica e Stop-Gate

* [ ] `AC-E03.1`: **DAG dinâmico fiel às etapas do vídeo**
  * **Dado que:** dossiê de um vídeo que não é de edição (ex.: crescimento no YouTube com passos de nicho, roteiro e thumbnail)
  * **Quando:** `MaterializeAndProject` gera `processo/pipeline.dag.json`
  * **Então:** o DAG possui nós correspondentes às etapas reais do vídeo (e peças do Cofre casadas), NÃO contém `legoloop video-motion run` hardcoded, e inclui `triagem.json` e `anticorpos.json` válidos no `legoloop validate`
* [ ] `AC-E03.2`: **Controle explícito de Stop-Gate em `video-rea run`**
  * **Dado que:** execução de `legoloop video-rea run --url ... --stop-gate`
  * **Quando:** a curadoria conclui antes da materialização
  * **Então:** grava `raw.json`, `dossier.json` e `curation.json` com `approved: false`, não cria `governance/` nem `processo/` finais e imprime instrução de retomada com `video-rea gate --approve`

### Épico 04 — Validação Global e Reexecução Real

* [ ] `AC-E04.1`: **Isolamento de raiz em `video-rea run` e execução real ponta a ponta**
  * **Dado que:** execução de `bin/legoloop.exe video-rea run --url https://www.youtube.com/watch?v=omTkOkjWYyQ` sem `--repo` de projeção na raiz
  * **Quando:** o processo conclui
  * **Então:** o bundle em `docs/videorea/<slug>/` contém DAG dinâmico válido em `bin/legoloop.exe validate`, `triagem.json`, PDF legível (> 50KB) e a raiz `processos/` permanece íntegra para `TestCmdEspinhaVerificarRepositorioReal`

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Entrada universal | `AC-E01.1` |
| `R2` | Coleta de links e materiais gratuitos | `AC-E01.2` |
| `R3` | Curadoria integrada com `internal/matriz` | `AC-E02.1` |
| `R4` | Soma real de custos e substitutos ampliados | `AC-E02.2` |
| `R5` | DAG dinâmico + `triagem.json` + `anticorpos.json` | `AC-E03.1` |
| `R6` | Stop-Gate explícito `--stop-gate` | `AC-E03.2` |
| `R7` | Isolamento hermético e execução real | `AC-E04.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global

* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./internal/videorea/... ./internal/cli -run "TestVideoRea|TestCmdEspinhaVerificarRepositorioReal|TestInstalarSkills"`
* **Estática e formatação:** `go vet ./internal/videorea/... ./internal/cli/...`, `go run ./tools/funclen internal/videorea internal/cli/video_rea.go`, `gofmt -l .`
* **Validação de DAG:** `bin/legoloop.exe validate docs/videorea/<slug>/processo/pipeline.dag.json`
