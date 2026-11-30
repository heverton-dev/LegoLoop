---
id: SPEC-VIDEO-FEATURE
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [INTENT-VIDEO-FEATURE]
covers: [R1, R2, R3, R4, R5]
---

# 📋 SPEC: legoloop-video-feature — Vídeos Verticais 9:16 de Funcionalidades Individuais

> **Status:** Aprovado pelo Usuário  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity + Usuário (Fusão Addy Osmani + Matt Pocock + AIDD-Spec)  
> **Iniciativa:** Expansão Audiovisual LegoLoop — Vídeos Verticais de Funcionalidade  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_VIDEO_FEATURE.md](../intents/2026-11-30_INTENT_VIDEO_FEATURE.md)  
> **Alvo Primário:** `internal/videofeature`, `cmd/legoloop`, `docs/motion-style/library`, `processos/legoloop-video-feature`, `skills/legoloop-video-feature`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas (Addy Osmani)

> [!IMPORTANT]
> A IA lista abaixo todas as premissas técnicas adotadas para evitar decisões silenciosas. Alerte no Stop-Gate 02 caso alguma premissa esteja incorreta:
1. **Runtime e dependências:** Go conforme `go.mod` atual (apenas biblioteca padrão no núcleo Go, zero novas dependências em `go.mod`); ferramentas externas invocadas por subprocesso controlado (`exec.CommandContext`) são Playwright (Python), Edge-TTS, Node.js/Remotion e FFmpeg/FFprobe.
2. **Armazenamento e isolamento:** Artefatos de execução são gravados em `docs/video-feature/<slug>/<feature>/scratch/` sob proteção de Path Jail (`internal/jail`), sem banco externo e sem tocar `~/.aidd` em testes.
3. **Resolução e zonas seguras:** Todo vídeo produzido por este Processo tem resolução fixa `1080x1920` (proporção `9:16`), `30 fps`, duração total entre `15.0s` e `30.0s` (`450` a `900` quadros) e respeita zonas seguras de Reels/TikTok/Shorts (`top >= 140px`, `bottom >= 220px`, `right >= 110px`, `left >= 48px`).
4. **Captura mobile nativa e reuso:** A interface da funcionalidade é capturada em viewport mobile `390x844` com `deviceScaleFactor: 2` (`780x1688` pixels reais), encaixada em chassi mobile vertical sem barras laterais pretas; `legoloop-video-explicativo` permanece intacto e soberano para `16:9`.

---

## 2. Fronteiras de Ação & Regras de Governança (Boundaries — Addy Osmani)

O Processo e os agentes devem respeitar estritamente o sistema de fronteiras em 3 níveis:
* **Sempre Fazer:**
  * Desenvolver via TDD estrito (teste unitário falhando antes do código de produção).
  * Manter funções pequenas, enxutas e de responsabilidade única (`<= 35` linhas, validado por `tools/funclen`).
  * Validar rigorosamente todos os inputs, slugs, durações e caminhos via `internal/jail` (sem `..`, sem caminho fora da raiz).
  * Tratar caminhos de forma compatível com Windows e POSIX (`filepath.Join` / `filepath.ToSlash`).
  * Aplicar normalização fonética PT-BR antes do Edge-TTS para eliminar siglas soletradas incorretamente.
  * Recompilar o binário ao final de qualquer ticket que altere Go (`go build -o bin/legoloop.exe ./cmd/legoloop`).
* **Perguntar Antes:**
  * Adicionar qualquer nova dependência externa no `go.mod` ou `package.json`.
  * Alterar schemas persistidos no disco que possam quebrar retrocompatibilidade.
  * Alterar contratos públicos de CLI existentes, da API do Studio ou de `legoloop-video-explicativo`.
  * Modificar regras globais de conduta no `AGENTS.md`.
* **Nunca Fazer:**
  * Criar funções vazias com `TODO`, `pass` ou mocks simulados em código de produção (Lei #1: Zero Stubs). Dublês de teste ficam apenas em `_test.go` nas bordas de subprocesso/E/S.
  * Commitar arquivos temporários, segredos ou variáveis de ambiente no git.
  * Ignorar testes falhando ou quebrar a suíte global de testes.
  * Comprimir screenshots horizontais `1920x1080` dentro do quadro `9:16` deste Processo (exige captura mobile `390x844` ou rejeição explícita).

---

## 3. Visão Geral, Arquitetura & Costuras de Teste (Test Seams — Pocock)

O pacote `internal/videofeature` orquestra a produção determinística audio-first de pílulas verticais de `15s` a `30s` estruturadas em exatamente 3 atos (`hook`, `demo`, `cta`). Primeiro valida o manifesto da funcionalidade e normaliza o texto narrado; em seguida gera os clipes de voz 48 kHz mono PCM 16-bit e deriva a timeline exata em quadros a 30 fps; captura os estados `antes` e `depois` da funcionalidade em viewport mobile `390x844 @2x`; renderiza a composição Remotion `9:16` usando três cenas verticais dedicadas (`FeatureHookIntro`, `FeatureMobileShowcase`, `FeatureOutroCta`); por fim executa o mux FFmpeg (`-c:v copy` + sidechain ducking) e valida o MP4 resultante com `ffprobe`.

### Diagrama de Fronteiras (Mermaid)

```mermaid
flowchart TD
    subgraph Entrada ["Camada de Entrada"]
        In1["Manifesto da Feature + Brand JSON"]
    end

    subgraph Nucleo ["Motor Go internal-videofeature"]
        M1["Validador 3 Atos e Fonetica PT-BR"] --> M2["Audio Neural 48kHz e Timeline 30fps"]
        M2 --> M3["Captura Mobile 390x844 @2x"]
        M3 --> M4["Render Remotion 1080x1920"]
        M4 --> M5["Mux FFmpeg Ducking e Probe Gate"]
    end

    subgraph Saida ["Camada de Saida"]
        Out1["MP4 9x16 + Timeline JSON + Check PNGs"]
    end

    In1 --> M1
    M5 --> Out1
```

### Costuras de Teste (Test Seams — Pocock)
* **Costura Primária (Highest Seam):** `Pipeline.Run(ctx context.Context, spec FeatureSpec) (FeatureResult, error)` recebendo a interface `MediaRunner` injetável para as quatro bordas externas (TTS, captura mobile, render Remotion e mux/probe FFmpeg).
* **Justificativa:** Permite testar 100% da máquina de estados, cálculo de quadros, limites de duração (15–30s), zonas seguras, Path Jail e tratamento de falhas em milissegundos de forma hermética, mantendo um teste real de integração para o piloto.
* **Costuras Secundárias:** `NormalizePTBR(text string) string`, `BuildTimeline(acts []ActSpec, durations []float64) (Timeline, error)` e `ValidateSafeZone(box SafeBox) error`.
* **Dublês Permitidos (somente nas bordas):** Implementação fake de `MediaRunner` em `videofeature_test.go` gravando WAV/PNG/MP4 sintéticos mínimos em `t.TempDir()`.

---

## 4. Contratos de Dados & Schemas Formais

```go
package videofeature

import (
	"errors"
	"strings"
)

var (
	ErrSpecInvalida     = errors.New("videofeature: especificacao invalida")
	ErrAtosInvalidos    = errors.New("videofeature: exigidos exatamente 3 atos (hook, demo, cta)")
	ErrDuracaoForaFaixa = errors.New("videofeature: duracao total deve ficar entre 15s e 30s")
	ErrSafeZoneViolada  = errors.New("videofeature: coordenadas violam safe zone 9:16")
	ErrViewportInvalida = errors.New("videofeature: captura exige viewport mobile 390x844")
)

const (
	CanvasWidth   = 1080
	CanvasHeight  = 1920
	TargetFPS     = 30
	MinTotalSec   = 15.0
	MaxTotalSec   = 30.0
	MobileWidth   = 390
	MobileHeight  = 844
	SafeTopPx     = 140
	SafeBottomPx  = 220
	SafeRightPx   = 110
	SafeLeftPx    = 48
)

type ActKind string

const (
	ActHook ActKind = "hook"
	ActDemo ActKind = "demo"
	ActCTA  ActKind = "cta"
)

type TapStep struct {
	Label            string  `json:"label"`
	XPct             float64 `json:"x_pct"`
	YPct             float64 `json:"y_pct"`
	BeforeScreenPath string  `json:"before_screen_path"`
	AfterScreenPath  string  `json:"after_screen_path"`
}

type ActSpec struct {
	Kind      ActKind   `json:"kind"`
	Headline  string    `json:"headline"`
	Accent    string    `json:"accent"`
	Narration string    `json:"narration"`
	Steps     []TapStep `json:"steps,omitempty"`
}

type FeatureSpec struct {
	AppSlug     string    `json:"app_slug"`
	FeatureSlug string    `json:"feature_slug"`
	BrandPath   string    `json:"brand_path"`
	AppURL      string    `json:"app_url"`
	OutputDir   string    `json:"output_dir"`
	Acts        []ActSpec `json:"acts"`
}

func (s FeatureSpec) Validate() error {
	if strings.TrimSpace(s.AppSlug) == "" || strings.TrimSpace(s.FeatureSlug) == "" {
		return ErrSpecInvalida
	}
	if len(s.Acts) != 3 {
		return ErrAtosInvalidos
	}
	if s.Acts[0].Kind != ActHook || s.Acts[1].Kind != ActDemo || s.Acts[2].Kind != ActCTA {
		return ErrAtosInvalidos
	}
	if len(s.Acts[1].Steps) == 0 {
		return ErrSpecInvalida
	}
	return nil
}
```

---

## 5. Critérios Binários de Aceite por Nó / Ticket (BDD)

### Épico 01 — Contratos 3 Atos, Fonética PT-BR e Safe Zones (`internal/videofeature`)

* [x] `AC-E01.1`: **Validação da estrutura obrigatória em 3 atos**
  * **Dado que:** Um `FeatureSpec` com `AppSlug="studio-racha"`, `FeatureSlug="pix"` e 3 atos na ordem `hook`, `demo`, `cta` com ao menos 1 `TapStep` no ato `demo`.
  * **Quando:** `spec.Validate()` é invocado.
  * **Então:** Retorna `nil` sem erro.
* [x] `AC-E01.2`: **Rejeição de atos fora da ordem ou incompletos (caminho de falha)**
  * **Dado que:** Um `FeatureSpec` com 2 atos, 4 atos ou ordem diferente de `hook -> demo -> cta`.
  * **Quando:** `spec.Validate()` é invocado.
  * **Então:** Retorna `errors.Is(err, ErrAtosInvalidos)` verdadeiro.
* [x] `AC-E01.3`: **Normalização fonética PT-BR anti-alucinação**
  * **Dado que:** Uma narração contendo `"Gere QR Code Pix EMVCo e envie no WhatsApp via URL /r/token"`.
  * **Quando:** `NormalizePTBR` é executada.
  * **Então:** Substitui siglas críticas por formas fonéticas pronunciáveis sem soletração truncada e preserva pontuação final.
* [x] `AC-E01.4`: **Bloqueio de violação das Safe Zones de Reels (caminho de falha)**
  * **Dado que:** Um retângulo de elemento interativo/texto com `Top=80` (`< 140`) ou `Bottom=1800` (`> 1920-220=1700`) ou `Right=1010` (`> 1080-110=970`).
  * **Quando:** `ValidateSafeZone` é executada.
  * **Então:** Retorna `errors.Is(err, ErrSafeZoneViolada)` verdadeiro.

### Épico 02 — Timeline Audio-First 30fps e Captura Mobile 390x844

* [x] `AC-E02.1`: **Cálculo determinístico de quadros em 30 fps dentro de 15s a 30s**
  * **Dado que:** Áudios medidos de `3.8s` (`hook`), `12.4s` (`demo`) e `4.1s` (`cta`) com gaps padronizados.
  * **Quando:** `BuildTimeline` é invocada.
  * **Então:** Gera `Timeline` contínua sem lacunas (`start_frame` sequencial), `fps == 30` e `total_sec` entre `15.0` e `30.0`.
* [x] `AC-E02.2`: **Rejeição de vídeo curto demais ou longo demais (caminho de falha)**
  * **Dado que:** Clipes cuja soma resulta em `11.2s` (`< 15s`) ou `34.5s` (`> 30s`).
  * **Quando:** `BuildTimeline` é invocada.
  * **Então:** Retorna `errors.Is(err, ErrDuracaoForaFaixa)` verdadeiro e não dispara renderização.
* [x] `AC-E02.3`: **Validação de dimensões da captura mobile @2x**
  * **Dado que:** Imagens PNG capturadas para `before_screen_path` e `after_screen_path`.
  * **Quando:** O validador de captura inspeciona o cabeçalho PNG.
  * **Então:** Aceita `780x1688` (`390x844 @2x`) ou `390x844` e rejeita capturas horizontais (`width >= height`) com `ErrViewportInvalida`.

### Épico 03 — Biblioteca Remotion Vertical 9:16 (`docs/motion-style/library`)

* [x] `AC-E03.1`: **Três componentes verticais dedicados exportados na biblioteca**
  * **Dado que:** O pacote `docs/motion-style/library`.
  * **Quando:** `FeatureHookIntro.tsx`, `FeatureMobileShowcase.tsx` e `FeatureOutroCta.tsx` são compilados pelo bundler Remotion em composição `1080x1920`.
  * **Então:** O comando `npx remotion compositions` lista a composição `9:16` com `1080x1920` a `30 fps` e exit code `0`.
* [x] `AC-E03.2`: **Preservação intacta do showcase horizontal 16:9**
  * **Dado que:** As composições existentes `StudioRachaExplainer` e `StudioBiExplainer` (`1920x1080`).
  * **Quando:** O bundle Remotion é validado após adicionar os componentes verticais.
  * **Então:** Ambas continuam listadas em `1920x1080` sem regressão de tipagem TypeScript.

### Épico 04 — Orquestrador `Engine.Run`, Mux Ducking e CLI `legoloop video-feature`

* [x] `AC-E04.1`: **Execução completa do motor via CLI e geração de recibo JSON**
  * **Dado que:** Um manifesto JSON válido de funcionalidade e `MediaRunner` operacional.
  * **Quando:** `legoloop video-feature --spec <manifesto.json> [--json]` é executado.
  * **Então:** Grava `feature-<app>-<feature>.mp4`, `timeline_sincronizada.json` e `FEATURE_RECEIPT.json` com exit code `0`.
* [x] `AC-E04.2`: **Interrupção imediata em falha do Probe Gate ou Path Jail (caminho de falha)**
  * **Dado que:** `OutputDir` contendo `../../fora` ou MP4 com resolução diferente de `1080x1920`.
  * **Quando:** `Engine.Run` ou a CLI é executada.
  * **Então:** Bloqueia a operação com erro explícito, exit code diferente de `0` e zero escrita fora da raiz.

### Épico 05 — Canonização 5 de 5 e Piloto Real no Studio Racha

* [x] `AC-E05.1`: **Processo `legoloop-video-feature` canonizado 5 de 5**
  * **Dado que:** A pasta `processos/legoloop-video-feature/` e `skills/legoloop-video-feature/SKILL.md`.
  * **Quando:** Os testes de integridade de processos e `legoloop espinha verificar` rodam.
  * **Então:** Validam `pipeline.dag.json`, `triagem.json`, `anticorpos.json`, `memoria_execucao.json` e `SKILL.md` com exit code `0`.
* [x] `AC-E05.2`: **Piloto real 9:16 "Pix e Compartilhamento" do Studio Racha validado por ffprobe**
  * **Dado que:** A aplicação real do Studio Racha servida localmente com URL canônica `studio-racha.hevertonperes.org`.
  * **Quando:** O piloto `feature-studio-racha-pix.mp4` é gerado pela esteira completa.
  * **Então:** `ffprobe` comprova `width=1080`, `height=1920`, `r_frame_rate=30/1`, `sample_rate=48000` e duração entre `15.0s` e `30.0s`, com 3 quadros PNG de checagem salvos em disco.

### Requisitos Não Funcionais

* [x] `AC-NF.1`: **Cobertura e Limite de Tamanho de Função**
  * **Dado que:** O pacote `internal/videofeature`.
  * **Quando:** `go run ./tools/cobertura` e `go run ./tools/funclen internal/videofeature` são executados.
  * **Então:** A cobertura de statements é `>= 90%` e nenhuma função excede `35` linhas.

### Rastreabilidade Requisito para Critério

| R | Requisito | AC |
| :--- | :--- | :--- |
| `R1` | Estrutura obrigatória de 3 atos, fonética PT-BR e safe zones Reels | `AC-E01.1`, `AC-E01.2`, `AC-E01.3`, `AC-E01.4` |
| `R2` | Timeline 30 fps (15–30s) e captura mobile nativa 390x844 | `AC-E02.1`, `AC-E02.2`, `AC-E02.3` |
| `R3` | Componentes Remotion verticais 9:16 sem regressão no 16:9 | `AC-E03.1`, `AC-E03.2` |
| `R4` | Motor Go, CLI `legoloop video-feature`, Path Jail e recibo | `AC-E04.1`, `AC-E04.2`, `AC-NF.1` |
| `R5` | Canonização 5 de 5 e piloto real Studio Racha validado | `AC-E05.1`, `AC-E05.2` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global (Addy Osmani)

### Comandos de Verificação Mecânica
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Test:** `go test -count=1 ./...`
* **Funclen & Cobertura:** `go run ./tools/funclen internal` e `go run ./tools/cobertura --limites espinha/cobertura.json`
* **Estática e formatação:** `go vet ./...` e `gofmt -l .` (saída vazia)
* **Dependências intactas:** `git diff --exit-code -- go.mod go.sum`

### Critério de Done Global
A especificação técnica é considerada **100% CONCLUÍDA** quando:
- [ ] 100% dos critérios binários `AC-E01.*` a `AC-E05.*` e `AC-NF.1` estiverem atendidos (`[x]`).
- [ ] O comando de **Test** passar com exit code 0.
- [ ] `go vet ./...`, `funclen` e `gofmt -l .` não reportarem violações.
- [ ] O comando de **Build** recompilar com sucesso `bin/legoloop.exe`.
- [ ] Zero arquivos temporários ou órfãos residuais.

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*As premissas assumidas, as fronteiras, os contratos em 3 atos e os 14 critérios binários acima atendem à sua expectativa?*  
*Opções: [1] seguir para PLAN, ROUTE e DAG | [2] personalizar especificação | [0] cancelar*
