---
id: SPEC-STUDIO-ARCHITECT-01
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTENT-STUDIO-ARCHITECT]
covers: [Q1, Q2, Q3, Q4]
---

# SPEC: Processo Canonizado legoloop-studio-architect

> **Status:** APPROVED (Stop-Gate 02 aprovado em 2026-12-02; Emenda 1 abaixo, na seção 7)
> **Data:** 2026-12-02 · **Versão:** 1.0.0
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_STUDIO_ARCHITECT.md](../intents/2026-12-02_INTENT_STUDIO_ARCHITECT.md)
> **Alvo Primário:** `internal/studioarchitect`, `internal/cli`, `skills/legoloop-studio-architect`, `processos/legoloop-studio-architect`
> **Consome:** INTENT aprovada · **Produz:** PLAN, ROUTE e DAG
> **Template:** TEMPLATE_SPEC.md v2.0.0

---

## 1. Premissas Técnicas Assumidas
1. Go conforme `go.mod`, só stdlib e pacotes internos (`internal/jail` para fronteira de escrita), sem dependência nova.
2. A skill de origem tem 5 etapas (`SKILL.md`, seção Steps), 5 módulos de referência e 5 templates. O Processo preserva os 5 módulos e os 5 templates sem alterar conteúdo.
3. O operador declara o porte (`micro`, `medio`, `macro`). A flag `--legado DIR` marca refatoração legada e exige também o porte do alvo.
4. Mapa de carga lazy (derivado das descrições dos módulos no `SKILL.md`): n02 carrega `[CORE-GO]` e `[CORE-OPS]` (mais `[REFACTOR]` se houver `--legado`); n04 carrega `[CORE-GO]` e `[CORE-UI]`; n05 carrega `[QUALITY]`.
5. O n04 gera código de app em pasta de projeto do operador, nunca dentro do repositório LegoLoop.
6. Todo `exec` de `go` usa `exec.CommandContext` com timeout e saída em buffer (AC-PROC-002/003). Nenhum servidor sobe em segundo plano.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* TDD estrito em `internal/studioarchitect`, cobertura >= 95%, funções com no máximo 35 linhas, zero stubs e zero `TODO`.
* Escrever somente dentro de `--dest`, via `internal/jail`.
* Gravar um JSON por nó (`porte.json`, `especificacao.json`, `fundacao.json`, `fatias.json`, `gate.json`), em UTF-8 sem BOM.
* Recompilar `bin/legoloop.exe` após mudança em Go.

### Perguntar Antes
* Dependência externa no `go.mod`.
* Sobrescrever arquivo existente em `--dest` (padrão: recusar; `--force` exige confirmação).

### Nunca Fazer
* Colocar LLM nos nós n01, n03 e n05.
* Pular a pausa `[1] seguir | [2] personalizar | [0] cancelar` do n02.
* Gravar segredo em `gate.json` ou em qualquer saída.
* Quebrar `go test -count=1 ./...`, `go vet ./...`, `gofmt -l .` ou `git diff --exit-code -- go.mod go.sum`.
* Fundir este Processo com `studio-creator`, `studio-deploy` ou `studio-discovery`.

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

```mermaid
flowchart TD
    A["Operador: porte, slug, legado"] --> N1["n01 classificar - Go"]
    N1 --> N2["n02 especificar - LLM + Stop-Gate"]
    N2 --> N3["n03 fundacao - Go"]
    N3 --> N4["n04 fatias - LLM em loop por fatia"]
    N4 --> N5["n05 gate e empacotar - Go"]
    N5 --> Z["studio-slug.zip + gate.json"]
```

### Costuras de Teste
* **Primária:** `studioarchitect.Executar(ctx, cfg, deps)` coordena n01, n03 e n05. Os nós n02 e n04 são do agente; o motor só valida o artefato deles.
* **Secundárias:** `Classificar(cfg)`, `Fundar(cfg, fs)`, `RodarGate(ctx, cfg, exec)`, `Empacotar(cfg, fs)`.
* **Injeção:** `Executor` (função que roda `go vet`, `go test`, `govulncheck`) e `FS` (jaula de arquivos), ambos substituíveis em teste.

---

## 4. Contratos de Dados & Schemas Formais

```go
package studioarchitect

import "errors"

var (
	ErrPorteInvalido   = errors.New("studioarchitect: porte invalido")
	ErrSlugInvalido    = errors.New("studioarchitect: slug deve ser uma palavra minuscula")
	ErrDestExistente   = errors.New("studioarchitect: arquivo existente em dest")
	ErrGateReprovado   = errors.New("studioarchitect: quality gate reprovado")
	ErrEspecSemAprovo  = errors.New("studioarchitect: especificacao sem aprovacao")
)

type Porte string

const (
	PorteMicro Porte = "micro"
	PorteMedio Porte = "medio"
	PorteMacro Porte = "macro"
)

type Classificacao struct {
	Slug    string   `json:"slug"`
	Porte   Porte    `json:"porte"`
	Tier    int      `json:"tier"`    // 1, 2 ou 3
	Motor   string   `json:"motor"`   // json_atomico | sqlite_wal | postgres_pgx
	Legado  bool     `json:"legado"`
	Modulos map[string][]string `json:"modulos"` // chave: n02, n04, n05
}

type Check struct {
	ID      string `json:"id"`      // ex.: AC-MODAL-001
	Status  string `json:"status"`  // aprovado | reprovado | dispensado
	Detalhe string `json:"detalhe,omitempty"`
}

type ResultadoGate struct {
	Slug    string  `json:"slug"`
	Checks  []Check `json:"checks"`
	Pacote  string  `json:"pacote,omitempty"` // studio-<slug>.zip
	Status  string  `json:"status"`           // aprovado | reprovado
	Timestamp string `json:"timestamp"`        // UTC RFC 3339
}
```

Mapa porte para motor (`references/go-vsa-architecture.md:108-112`): `micro` = Tier 1 `json_atomico`; `medio` = Tier 2 `sqlite_wal`; `macro` = Tier 3 `postgres_pgx`.

---

## 5. Critérios Binários de Aceite por Épico

### Épico 01: n01 Classificar o porte (determinístico)
* [ ] `AC-E01.1`: **Porte decide o motor**
  * **Dado que:** `--porte micro|medio|macro` e `--slug <palavra>`.
  * **Quando:** `Classificar` roda.
  * **Então:** grava `porte.json` com Tier 1, 2 ou 3 e o motor do mapa da seção 4. Porte fora da lista retorna `ErrPorteInvalido`.
* [ ] `AC-E01.2`: **Slug e taxonomia**
  * **Dado que:** slug com maiúscula, hífen ou mais de uma palavra.
  * **Quando:** `Classificar` roda.
  * **Então:** retorna `ErrSlugInvalido` (AC-TAXONOMY-001, AC-CAT-001). O pacote final se chama `studio-<slug>.zip`.
* [ ] `AC-E01.3`: **Carga lazy por nó**
  * **Dado que:** `--legado DIR` ausente ou presente.
  * **Quando:** `Classificar` roda.
  * **Então:** `modulos` segue a premissa 4. `[REFACTOR]` só aparece com `--legado`.

### Épico 02: n02 Especificar com Stop-Gate (LLM)
* [ ] `AC-E02.1`: **Artefato de especificação completo**
  * **Dado que:** o agente grava `especificacao.md` em `--dest`.
  * **Quando:** o gate do nó roda.
  * **Então:** o arquivo contém as 4 seções do `SKILL.md` (árvore VSA; entidades, erros e interfaces; persistência e migrações; rotas e `studio-app.json`). Sem alguma seção, o gate reprova.
* [ ] `AC-E02.2`: **Aprovação humana registrada**
  * **Dado que:** o operador responde `[1]`.
  * **Quando:** o agente grava `especificacao.json` com `aprovado: true` e a data.
  * **Então:** o n03 só roda com esse arquivo. Sem ele, retorna `ErrEspecSemAprovo`.
* [ ] `AC-E02.3`: **Refatoração legada exige matriz**
  * **Dado que:** `--legado DIR`.
  * **Quando:** o gate do n02 roda.
  * **Então:** exige a Matriz de Rastreabilidade (`AC-REA-001`) com cada feature original marcada como migrada, adiada com motivo ou descartada com motivo.

### Épico 03: n03 Fundação (determinístico)
* [ ] `AC-E03.1`: **Templates copiados e parametrizados**
  * **Dado que:** `--dest` vazio e a especificação aprovada.
  * **Quando:** `Fundar` roda.
  * **Então:** cria `AGENTS.md`, `arch_test.go`, `docker-stack.yml`, `studio-app.json` e `tokens.css` com o slug aplicado. Cria `internal/platform/`. Grava `fundacao.json` com SHA-256 de cada arquivo.
* [ ] `AC-E03.2`: **Não sobrescreve**
  * **Dado que:** um dos 5 arquivos já existe em `--dest`.
  * **Quando:** `Fundar` roda sem `--force`.
  * **Então:** retorna `ErrDestExistente` e não altera nenhum arquivo.
* [ ] `AC-E03.3`: **Fronteira de escrita**
  * **Dado que:** `--dest` com caminho que escapa (`..`).
  * **Quando:** `Fundar` roda.
  * **Então:** a jaula recusa a escrita.

### Épico 04: n04 Fatias (LLM)
* [ ] `AC-E04.1`: **Fatia verde antes da próxima**
  * **Dado que:** o agente conclui uma fatia `internal/<dominio>/`.
  * **Quando:** o gate do nó roda.
  * **Então:** `go vet ./...` e `go test -race ./...` em `--dest` retornam exit 0, e o `arch_test.go` passa. O resultado entra em `fatias.json`.

### Épico 05: n05 Quality Gate e empacotamento (determinístico)
* [ ] `AC-E05.1`: **Checks binários do `AC-GATE-001`**
  * **Dado que:** projeto em `--dest`.
  * **Quando:** `RodarGate` roda.
  * **Então:** cobre `go vet`, `go test -race`, `arch_test.go`, `alert(`/`confirm(`/`prompt(` zero em `web/`, `studio-app.json` com `DisallowUnknownFields`, `docker-stack.yml` (labels em `deploy.labels`, `network_conexao`, `tls=true`, um `Host(...)`), arquivos proibidos (`.env`, `*.key`, `*.pem`, `*_data.json`) e `GET /` com 200 sem 301.
* [ ] `AC-E05.2`: **`govulncheck` falha fechado**
  * **Dado que:** `govulncheck` ausente no ambiente.
  * **Quando:** `RodarGate` roda sem `--sem-vuln "<motivo>"`.
  * **Então:** o check reprova. Com a flag e o motivo, o check vira `dispensado` e o motivo entra em `gate.json`.
* [ ] `AC-E05.3`: **Validação visual declarada**
  * **Dado que:** o gate não abre navegador.
  * **Quando:** `RodarGate` roda.
  * **Então:** `gate.json` traz o check `visual-1280-390` como `reprovado` até o operador registrar `legoloop web-qa` aprovado ou usar `--sem-visual "<motivo>"`.
* [ ] `AC-E05.4`: **Pacote sem wrapper e sem segredo**
  * **Dado que:** todos os checks aprovados ou dispensados com motivo.
  * **Quando:** `Empacotar` roda.
  * **Então:** grava `studio-<slug>.zip` com `Dockerfile` e `docker-stack.yml` na raiz do zip, sem pasta wrapper, sem arquivo proibido, e `gate.json` com `status: aprovado`.

### Épico 06: DAG, skill, CLI e canonização
* [ ] `AC-E06.1`: **DAG válido**
  * **Dado que:** `processos/legoloop-studio-architect/pipeline.dag.json` com 5 nós.
  * **Quando:** `legoloop validate` roda.
  * **Então:** exit 0. Os nós n01, n03 e n05 são `script` com `routing.model: none`. Os nós n02 e n04 têm `routing` com modelo.
* [ ] `AC-E06.2`: **Skill com carga lazy**
  * **Dado que:** `skills/legoloop-studio-architect/` com `SKILL.md`, `references/` (5 arquivos) e `templates/` (5 arquivos).
  * **Quando:** o `skill_search` indexa a skill.
  * **Então:** o `SKILL.md` carrega cada módulo só na etapa do mapa da premissa 4. Os 44 `AC-*` ficam em `references/antibodies-and-gates.md`.
* [ ] `AC-E06.3`: **CLI e portões**
  * **Dado que:** subcomando `legoloop studio-architect classificar|fundacao|gate`.
  * **Quando:** rodam `go test -count=1 -cover ./internal/studioarchitect/...`, `go test -count=1 ./...`, `go vet ./...`, `funclen`, `taxlinter` e `gofmt -l .`.
  * **Então:** cobertura >= 95%, zero violação, `legoloop anticorpos status legoloop-studio-architect` com exit 0.
* [ ] `AC-E06.4`: **Fechamento canônico**
  * **Dado que:** os épicos 01 a 06 aprovados.
  * **Quando:** `legoloop fechar legoloop-studio-architect` roda.
  * **Então:** as 9 etapas concluím, e `docs/PROCESSOS_CANONIZADOS.md` registra o Processo.

---

## 6. Comandos Operacionais & Critério de Conclusão Global
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop` e `go install ./cmd/legoloop`
* **Testes:** `go test -count=1 -cover ./internal/studioarchitect/...` (>= 95%) e `go test -count=1 ./internal/cli/...`
* **Estática:** `go vet ./...`, `gofmt -l .`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal/studioarchitect skills/legoloop-studio-architect processos/legoloop-studio-architect`
* **Dependências:** `git diff --exit-code -- go.mod go.sum`
* **DAG:** `legoloop validate processos/legoloop-studio-architect/pipeline.dag.json`

---

**STOP-GATE 02 DE AUDITORIA HUMANA:**
*A especificação técnica atende à sua expectativa para gerarmos o PLAN, o ROUTE e o DAG?*
*Decisões embutidas para você confirmar: `govulncheck` falha fechado (AC-E05.2); a validação visual 1280/390 fica como check reprovado até o `web-qa` (AC-E05.3); o porte é declarado, e `--legado` exige porte (premissa 3).*

---

## 7. Emenda 1 (2026-12-02): alinhamento com a spec v8

A expansão do macroprocesso `legoloop-studio-apps` adota a spec v8 como fonte. Esta emenda atualiza a SPEC sem trocar os critérios já aprovados.

* **Fonte:** `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md` (cópia com as Leis 10 a 14 e SHA-256 em `REFERENCIAS.json`). A reconciliação de IDs está em `docs/analises/2026-12-02_RECONCILIACAO_SPEC_V8.md`.
* **Premissa 2 (templates):** a fundação cria 6 templates e, nos Tiers 2 e 3 e nas refatorações, o sétimo: `MAPA_MODULOS.md`. O novo `gate_test.go` roda com `go test -tags=gate ./...` (AC-GATE-001). O hash de cada arquivo entra em `fundacao.json`.
* **Premissa 4 (carga lazy):** n02 e n04 carregam `[TIER-DB]` nos portes `medio` e de maior porte. O n04 carrega `[EDGE-OFFLINE]` com a flag `--edge`.
* **Gate do n05:** passa de 13 para 23 checks. O check `go-versao` exige Go 1.24 ou maior. Entram os checks `web-cabecalho-sem-badge`, `web-rodape-sem-botao`, `web-botnav-svg-palavra`, `web-scrollbar`, `web-border-left`, `web-aria-live`, `rotas-manifesto`, `saude-pronto` e `pdf-cinza-estatico`.
* **Comando `classificar`:** aceita `--spec-app ARQ` e `--bastao ARQ`. O n01 grava o caminho e o SHA-256 de cada arquivo em `porte.json` (campos `spec_app` e `bastao`). Arquivo ausente retorna `ErrInsumoAusente`, sai com 2 e não grava `porte.json`.
