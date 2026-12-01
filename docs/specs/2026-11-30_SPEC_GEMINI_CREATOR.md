---
id: SPEC-GEMINI-CREATOR-01
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [INTENT-GEMINI-CREATOR]
covers: [Q1, Q2, Q3]
---

# 📋 SPEC: Processo Canonizado legoloop-gemini-creator

> **Status:** Aprovado pelo Usuário  
> **Data:** 2026-11-30  
> **Versão:** 1.0.0  
> **Autor:** Antigravity (Google DeepMind)  
> **Referência da Intenção:** [docs/intents/2026-11-30_INTENT_GEMINI_CREATOR.md](../intents/2026-11-30_INTENT_GEMINI_CREATOR.md)  
> **Alvo Primário:** `internal/geminicreator`, `internal/browser`, `cmd/legoloop`, `skills/legoloop-studio-creator`, `processos/legoloop-studio-creator`  
> **Consome:** INTENT aprovada · **Produz:** PLAN e ROUTE  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas
1. Go conforme `go.mod` do repositório, usando apenas stdlib e pacotes internos já existentes (`internal/browser`), sem novas dependências externas.
2. O usuário mantém sessão autenticada no Chrome (perfil CDP 9222) e no aplicativo desktop `Gemini.exe` (`%LOCALAPPDATA%\Google\Gemini\Gemini.exe`).
3. O bastão de handoff contém a lista de aplicações da onda (`* [ ]` / `* [x]`) e o bloco de código com o prompt pronto sob a seção `## 0.2`.
4. O modo `chrome` opera sobre CDP na porta 9222 (reaproveitando `internal/browser`) e o modo `gemini-app` opera via Windows UI Automation (PowerShell + `UIAutomationClient`) sem alterar binários.
5. O recibo `CREATOR_RECEIPT.json` é gravado atomicamente no diretório de saída informado (`--saida`).

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* Desenvolver via TDD estrito (teste unitário falhando antes do código de produção).
* Manter funções com no máximo 35 linhas (`go run ./tools/funclen internal`), zero stubs e zero `TODO`.
* Validar rigorosamente todos os caminhos de entrada e decodificações JSON com erros sentinela (`errors.Is`).
* Tratar caminhos com `filepath.Join` e `filepath.ToSlash`.
* Recompilar `bin/legoloop.exe` após qualquer alteração em Go (`go build -o bin/legoloop.exe ./cmd/legoloop`).

### Perguntar Antes
* Adicionar qualquer dependência externa no `go.mod`.
* Alterar schemas persistidos (`CREATOR_RECEIPT.json`) ou contratos públicos de CLI/DAG.

### Nunca Fazer
* Modificar, patchear ou burlar o binário `Gemini.exe` ou fuses do Electron.
* Tentar contornar telas de login, MFA ou CAPTCHA (retornar erro claro `ErrSessaoBloqueada`).
* Criar funções vazias ou mocks simulados em produção.
* Quebrar `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .` ou `git diff --exit-code -- go.mod go.sum`.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

### Diagrama de Fronteiras (Mermaid)
```mermaid
flowchart TD
    subgraph Entrada ["Camada de Entrada"]
        In1["Bastao de Handoff"] --> M1["Parser e Pre-voo"]
        In2["Spec Individual"] --> M1
        In3["Spec Mestre"] --> M1
    end

    subgraph Nucleo ["Motor geminicreator"]
        M1 --> M2["Orquestrador Unitario e Lote"]
        M2 --> M3["Gravador de Recibo"]
    end

    subgraph Drivers ["Alvos de Execucao"]
        M2 --> D1["Driver Chrome CDP 9222"]
        M2 --> D2["Driver Gemini.exe UIA"]
    end

    subgraph Saida ["Artefatos"]
        M3 --> Out1["CREATOR_RECEIPT.json"]
        D1 --> Out2["Preview HTML e ZIP e Proximo Bastao"]
        D2 --> Out2
    end
```

### Costuras de Teste
* **Costura Primária:** `internal/geminicreator.Executar(ctx, cfg, driver)` — orquestra pré-voo, parsing, execução unitária ou em lote e escrita atômica do recibo.
* **Costuras Secundárias:**
  * `ParseBastao(caminho)` — extrai slug, nome, prompt pronto da seção `## 0.2`, lista pendente e próximo bastão esperado.
  * `DriverChrome` (CDP 9222 com transporte HTTP/WebSocket injetável em teste).
  * `DriverGeminiApp` (UIA com runner de comando PowerShell injetável em teste).

---

## 4. Contratos de Dados & Schemas Formais

```go
package geminicreator

import "errors"

var (
	ErrEntradaInvalida = errors.New("geminicreator: entrada invalida")
	ErrAlvoInvalido    = errors.New("geminicreator: alvo invalido (use chrome ou gemini-app)")
	ErrSessaoBloqueada = errors.New("geminicreator: sessao requer login ou verificacao humana")
	ErrTimeoutGeracao  = errors.New("geminicreator: tempo limite excedido aguardando geracao")
)

type Alvo string

const (
	AlvoChrome    Alvo = "chrome"
	AlvoGeminiApp Alvo = "gemini-app"
)

type ItemOnda struct {
	Numero    string `json:"numero"`
	Nome      string `json:"nome"`
	Slug      string `json:"slug"`
	Concluido bool   `json:"concluido"`
}

type Bastao struct {
	Caminho        string     `json:"caminho"`
	Slug           string     `json:"slug"`
	Nome           string     `json:"nome"`
	Prompt         string     `json:"prompt"`
	ProximoBastao  string     `json:"proximo_bastao,omitempty"`
	Itens          []ItemOnda `json:"itens"`
}

type Solicitacao struct {
	Alvo     Alvo     `json:"alvo"`
	Bastao   Bastao   `json:"bastao"`
	Arquivos []string `json:"arquivos"` // [bastao, spec, mestre]
	DirSaida string   `json:"dir_saida"`
	DryRun   bool     `json:"dry_run"`
}

type ResultadoItem struct {
	Slug       string   `json:"slug"`
	Status     string   `json:"status"` // "sucesso" | "dry-run" | "erro" | "timeout"
	Arquivos   []string `json:"arquivos_enviados"`
	Saidas     []string `json:"artefatos_coletados,omitempty"`
	Erro       string   `json:"erro,omitempty"`
	DuracaoMs  int64    `json:"duracao_ms"`
}

type Recibo struct {
	Alvo       Alvo            `json:"alvo"`
	ModoLote   bool            `json:"modo_lote"`
	DryRun     bool            `json:"dry_run"`
	Itens      []ResultadoItem `json:"itens"`
	IniciadoEm string          `json:"iniciado_em"`
	Concluido  string          `json:"concluido_em"`
}
```

---

## 5. Critérios Binários de Aceite por Épico

### Épico 01: Parser do Bastão e Pré-voo
* [ ] `AC-E01.1`: **Extração completa do bastão real da Onda 3**
  * **Dado que:** Um arquivo de bastão no formato real (`roadmap_suite_studio_financas_handoff_05_terminal.md`) com seção `## 0.2` contendo bloco de código cercado por crases e checklist `* [x]`/`* [ ]`.
  * **Quando:** `ParseBastao` é executado.
  * **Então:** Extrai o `Prompt` integral da seção `0.2`, identifica `Slug: "studio-terminal"`, `Nome: "Studio Terminal"`, `ProximoBastao: "roadmap_suite_studio_financas_handoff_06_valuation.md"` e os 10 `Itens` (4 concluídos, 6 pendentes).
* [ ] `AC-E01.2`: **Rejeição de entrada inválida ou arquivo ausente**
  * **Dado que:** Bastão sem seção `## 0.2`, prompt vazio, ou qualquer um dos 3 arquivos de entrada inexistente.
  * **Quando:** `ValidarEntrada` ou `ParseBastao` é executado.
  * **Então:** Retorna `ErrEntradaInvalida` sem criar artefatos no disco.

### Épico 02: Driver Chrome (CDP 9222)
* [ ] `AC-E02.1`: **Conexão CDP 9222 e abertura do Gemini Web**
  * **Dado que:** Porta 9222 ativa (ou abertura sob demanda via `internal/browser`).
  * **Quando:** `DriverChrome.Executar` é chamado.
  * **Então:** Abre nova aba em `https://gemini.google.com/app`, detecta se há tela de login (retornando `ErrSessaoBloqueada`), anexa os 3 arquivos via `DOM.setFileInputFiles`, insere o prompt e dispara o envio.
* [ ] `AC-E02.2`: **Espera determinística e coleta de saída no Chrome**
  * **Dado que:** Prompt enviado e geração em andamento com `--timeout`.
  * **Quando:** O indicador de geração encerra e o texto estabiliza (ou estoura `--timeout`).
  * **Então:** Salva o markdown/blocos da resposta e registra downloads no `DirSaida`, ou retorna `ErrTimeoutGeracao` em caso de timeout.

### Épico 03: Driver Gemini.exe (Windows UI Automation)
* [ ] `AC-E03.1`: **Descoberta, abertura e envio via UIA no `Gemini.exe`**
  * **Dado que:** `Gemini.exe` instalado em `%LOCALAPPDATA%\Google\Gemini\Gemini.exe` (ou caminho `--gemini-exe`).
  * **Quando:** `DriverGeminiApp.Executar` é chamado.
  * **Então:** Garante o aplicativo aberto sem alterar o binário, localiza a janela principal via Windows UI Automation, aciona novo chat, anexa os 3 arquivos, envia o prompt e aguarda o término da geração dentro do `--timeout`.
* [ ] `AC-E03.2`: **Tratamento seguro de ausência de binário ou sessão bloqueada**
  * **Dado que:** `Gemini.exe` ausente ou janela de login ativa.
  * **Quando:** `DriverGeminiApp.Executar` é chamado.
  * **Então:** Retorna erro claro (`ErrEntradaInvalida` ou `ErrSessaoBloqueada`) sem loop infinito.

### Épico 04: Orquestração Unitária, Modo Lote, CLI e Recibo
* [ ] `AC-E04.1`: **Modo `--dry-run` e recibo atômico `CREATOR_RECEIPT.json`**
  * **Dado que:** `--dry-run` ativo com os 3 arquivos válidos e `--alvo chrome` ou `--alvo gemini-app`.
  * **Quando:** `legoloop gemini-creator` é executado.
  * **Então:** Não abre navegador nem `Gemini.exe`, valida tudo e grava `CREATOR_RECEIPT.json` com `status: "dry-run"` e lista dos 3 arquivos.
* [ ] `AC-E04.2`: **Modo `--lote` com encadeamento de handoffs**
  * **Dado que:** `--lote` ativo e o bastão atual gera o próximo bastão em `DirSaida` (com spec correspondente na pasta `--dir-specs`).
  * **Quando:** `Executar` processa a fila.
  * **Então:** Executa item por item até esgotar os pendentes (ou atingir `--limite`), parando imediatamente em caso de erro e gravando o recibo completo.

### Épico 05: Canonização 5 de 5 e Fechamento
* [ ] `AC-E05.1`: **Processo, Skill, Manual e Portões Verdes**
  * **Dado que:** Implementação concluída em `internal/geminicreator` e `cmd/legoloop`.
  * **Quando:** Rodam `go test -count=1 ./...`, `go vet ./...`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal cmd loops skills docs/templates`, `gofmt -l .` e `legoloop espinha verificar`.
  * **Então:** Todos os portões passam com exit code 0, cobertura em `internal/geminicreator` >= 90%, `processos/legoloop-studio-creator/` tem manifesto 5 de 5 e `skills/legoloop-studio-creator/SKILL.md` existe e é válida.

### Rastreabilidade Requisito para Critério
| R | Requisito | AC |
| :--- | :--- | :--- |
| Q1 | Parser do bastão e pré-voo dos 3 arquivos | `AC-E01.1`, `AC-E01.2` |
| Q2 | Dois drivers: Chrome CDP 9222 e `Gemini.exe` UIA | `AC-E02.1`, `AC-E02.2`, `AC-E03.1`, `AC-E03.2` |
| Q3 | CLI unitário/lote, recibo e canonização 5 de 5 | `AC-E04.1`, `AC-E04.2`, `AC-E05.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Testes:** `go test -count=1 ./...` e `go test -cover ./internal/geminicreator/...`
* **Estática e Governança:** `go vet ./...`, `gofmt -l .`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal cmd loops skills docs/templates`, `legoloop espinha verificar`
* **Dependências:** `git diff --exit-code -- go.mod go.sum`

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A especificação técnica (`2026-11-30_SPEC_GEMINI_CREATOR.md`) atende à sua expectativa para avançarmos para o PLAN, ROUTE, DAG e implementação TDD?*
