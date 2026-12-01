---
id: SPEC-STUDIO-DISCOVERY-01
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTENT-STUDIO-DISCOVERY]
covers: [Q1, Q2, Q3, Q4]
---

# 📋 SPEC: Processo Canonizado legoloop-studio-discovery

> **Status:** APPROVED  
> **Data:** 2026-12-01  
> **Versão:** 1.0.0  
> **Autor:** Antigravity (Google DeepMind)  
> **Referência da Intenção:** [docs/intents/2026-12-01_INTENT_STUDIO_DISCOVERY.md](../intents/2026-12-01_INTENT_STUDIO_DISCOVERY.md)  
> **Alvo Primário:** `internal/studiodiscovery`, `internal/browser`, `internal/cli`, `skills/legoloop-studio-discovery`, `processos/legoloop-studio-discovery`, `docs/manuals`  
> **Consome:** INTENT aprovada · **Produz:** PLAN, ROUTE e DAG  
> **Template:** TEMPLATE_SPEC.md v2.0.0  

---

## 1. Premissas Técnicas Assumidas
1. Go conforme `go.mod` do repositório, usando apenas stdlib e pacotes internos existentes (`internal/browser`), sem novas dependências externas.
2. O documento de origem `PROC-STUDIO-DISCOVERY-TO-SPEC-V1` define a máquina de estados F0–F4 (Ingestão → Gate 1 → Pesquisa/Proxies → Ranking 50→10 → Acoplamento/Manifesto → Gate 2 → Síntese em Sub-lotes e Auditoria Binária).
3. A fórmula determinística de pontuação é `Score = 0.30*Adocao + 0.30*Paywall + 0.20*Dor + 0.20*Gratuidade` (cada dimensão de `0` a `100`, desempate determinístico por `Adocao`, `Paywall` e nome).
4. A taxonomia `AC-TAXONOMY-001` impõe sem exceções: Nome `Studio <Palavra>`, Slug `studio-<palavra>`, Cookie `studio_<palavra>_session`, Pacote `studio-<palavra>.zip`, Subdomínio `<palavra>` e categoria em palavra única (`AC-CAT-001`).
5. O manifesto `studio-app.json` (`AC-MANIFEST-001`) aceita **exatamente** as 12 chaves permitidas na raiz (`schema`, `slug`, `name`, `version`, `category`, `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`), proibindo chaves extras como `description`, `color`, `icon` ou `url`.
6. A paleta de cores (`AC-PALETTE-LOCK-001`) exige unicidade contra todas as cores bloqueadas e contraste sRGB WCAG AAA `>= 7.0`: cor principal (`hex`) contra `#111827` e `#18181B`, e `--kf-app-brand-text` contra `#FFFFFF` e `#F8F9FA`.
7. O acesso ao Chrome 9222 via `internal/browser` (`legoloop-browser-automation`) é o padrão opcional (`--alvo chrome`), enquanto `--alvo local` executa todo o núcleo matemático, geração de prompts/manifesto e auditoria sem depender do navegador.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer
* Desenvolver via TDD estrito (teste unitário falhando antes do código de produção).
* Manter funções com no máximo 35 linhas (`go run ./tools/funclen internal`), zero stubs, zero erros ignorados e zero débito marcado.
* Usar erros sentinela (`errors.Is`) para entrada inválida (`ErrEntradaInvalida`), cor sem contraste AAA (`ErrContrasteInsuficiente`), colisão de paleta (`ErrColisaoPaleta`), taxonomia inválida (`ErrTaxonomiaInvalida`) e auditoria reprovada (`ErrAuditoriaReprovada`).
* Gravar `wave_manifest.json` e `DISCOVERY_RECEIPT.json` atomicamente com `filepath.Join` e `filepath.ToSlash`.
* Recompilar `bin/legoloop.exe` após qualquer alteração em Go (`go build -o bin/legoloop.exe ./cmd/legoloop`).

### Perguntar Antes
* Adicionar qualquer dependência externa no `go.mod`.
* Alterar os schemas de `wave_manifest.json` ou `DISCOVERY_RECEIPT.json`.

### Nunca Fazer
* Gerar código-fonte de aplicações dentro do `legoloop-studio-discovery`.
* Depender de URLs privadas de chat compartilhado (`AC-INGEST-001`).
* Ignorar colisões de cor, contraste abaixo de `7.0` ou chaves desconhecidas no `studio-app.json`.
* Burlar login, 2FA ou CAPTCHA do Google.

---

## 3. Arquitetura e Contratos de Dados

### 3.1 `wave_manifest.json` (`wave_manifest.v1`)
```json
{
  "schema_version": "wave_manifest.v1",
  "vertical_alvo": "Analistas Financeiros",
  "app_ancora": "Studio BI",
  "categoria": "Financas",
  "universo_descoberta": 50,
  "selecao_final": 10,
  "tamanho_sublote": 5,
  "apps": [
    {
      "ordem": 1,
      "nome": "Studio FPA",
      "slug": "studio-fpa",
      "cookie": "studio_fpa_session",
      "pacote": "studio-fpa.zip",
      "arquivo_spec": "spec_01_studio_fpa.md",
      "cor_hex": "#38BDF8",
      "brand_text_hex": "#034E7B",
      "contraste_dark_min": 8.42,
      "contraste_light_min": 8.15,
      "score": 91.5
    }
  ],
  "arquivo_handoff": "roadmap_suite_studio_financas_handoff_01_fpa.md",
  "sublotes": [
    ["spec_01_studio_fpa.md", "spec_02_studio_close.md", "spec_03_studio_fluxo.md", "spec_04_studio_concilia.md", "spec_05_studio_terminal.md"],
    ["spec_06_studio_extrato.md", "spec_07_studio_valuation.md", "spec_08_studio_custo.md", "spec_09_studio_audit.md", "spec_10_studio_sped.md"],
    ["roadmap_suite_studio_financas_handoff_01_fpa.md"]
  ]
}
```

### 3.2 `DISCOVERY_RECEIPT.json` (`discovery_receipt.v1`)
```json
{
  "schema_version": "discovery_receipt.v1",
  "alvo": "local",
  "diretorio_onda": "C:/onda/financas",
  "esperados": 11,
  "encontrados": 11,
  "aprovado": true,
  "codigo_saida": 0,
  "violacoes": [],
  "gerado_em": "2026-12-01T16:40:00Z"
}
```

---

## 4. Requisitos Funcionais (EARS)

- **RF-01 (Ranqueamento determinístico 30/30/20/20):** Quando `Ranquear(candidatos, existentes, limite)` for chamado, o sistema deve calcular `0.30*Adocao + 0.30*Paywall + 0.20*Dor + 0.20*Gratuidade`, filtrar duplicatas contra `existentes`, ordenar de forma determinística do maior para o menor score e retornar o Top `N` (padrão 10).
- **RF-02 (Normalização `AC-TAXONOMY-001` e `AC-CAT-001`):** Quando `NormalizarIdentidade(nomeBruto, categoria)` for chamado, o sistema deve derivar Nome `Studio <Palavra>`, Slug `studio-<palavra>`, Cookie `studio_<palavra>_session`, Pacote `studio-<palavra>.zip` e validar categoria de palavra única sem espaços.
- **RF-03 (Contraste sRGB WCAG AAA e bloqueio de paleta `AC-PALETTE-LOCK-001`):** Quando `CalcularContraste(hex1, hex2)` e `ValidarParCores(corHex, brandTextHex, bloqueadas)` forem chamados, o sistema deve aplicar a luminância relativa sRGB padrão W3C, exigir razão `>= 7.0` de `corHex` contra `#111827` e `#18181B`, exigir razão `>= 7.0` de `brandTextHex` contra `#FFFFFF` e `#F8F9FA`, e rejeitar qualquer hex presente na lista `bloqueadas` (case-insensitive).
- **RF-04 (Manifesto de onda e fatiamento em sub-lotes `AC-BATCH-001`):** Quando `GerarManifestoOnda` for executado, o sistema deve produzir `wave_manifest.json` garantindo unicidade de slugs e cores, alocando cores AAA válidas quando não fornecidas e fatiando os `N+1` arquivos em sub-lotes de no máximo `5` specs por rodada mais `1` sub-lote isolado para o bastão de handoff.
- **RF-05 (Auditoria binária determinística `AC-MANIFEST-001` + `AC-BATCH-001`):** Quando `AuditarLote(dir, manifest, paletaBloqueada)` for executado, o sistema deve validar todos os arquivos `.md` na pasta da onda: contagem exata `N+1`, nomes únicos sem artefatos soltos, existência do handoff, conformidade `AC-TAXONOMY-001`, ausência de colisão de cor, contraste AAA real e, para qualquer bloco JSON de `studio-app.json` encontrado nas specs, validar com `DisallowUnknownFields` que apenas as 12 chaves permitidas existem na raiz. Deve gravar `DISCOVERY_RECEIPT.json` e retornar `codigo_saida = 0` se aprovado ou `1` (`ErrAuditoriaReprovada`) se houver violações.
- **RF-06 (CLI e integração opcional com `legoloop-browser-automation`):** Quando `legoloop studio-discovery <planejar|ranquear|manifesto|auditar|executar>` for invocado, o sistema deve suportar `--alvo chrome|local` (padrão `chrome` em `executar`, reutilizando `internal/browser.VerificarSessao` na porta 9222 sem burlar login, e modo `local` determinístico para `planejar`, `ranquear`, `manifesto` e `auditar`), aceitando `--json` e retornando exit codes `0`/`1`/`2`.

---

## 5. Critérios de Aceitação por Épico

### Épico 01: Ranking 30/30/20/20, Taxonomia e Contraste sRGB WCAG AAA
* [ ] `AC-E01.1`: **Pontuação determinística e deduplicação**
  * **Dado que:** Uma lista de candidatos com notas de Adoção, Paywall, Dor e Gratuidade e uma lista de apps existentes.
  * **Quando:** `Ranquear` é executado.
  * **Então:** Calcula o score exato `30/30/20/20`, remove duplicatas e ordena de forma determinística.
* [ ] `AC-E01.2`: **Taxonomia `AC-TAXONOMY-001` e Contraste sRGB AAA (`>= 7.0`)**
  * **Dado que:** Nomes brutos, cores candidatas e lista de cores bloqueadas.
  * **Quando:** `NormalizarIdentidade` e `ValidarParCores` são executados.
  * **Então:** Normaliza corretamente Nome/Slug/Cookie/Pacote e aprova apenas pares sem colisão com razão sRGB `>= 7.0` nos 4 fundos obrigatórios.

### Épico 02: Manifesto de Onda (`wave_manifest.json`) e Sub-lotes (`AC-BATCH-001`)
* [ ] `AC-E02.1`: **Geração atômica de `wave_manifest.json` com sub-lotes `<= 5`**
  * **Dado que:** Top 10 apps ranqueados, categoria e paleta bloqueada.
  * **Quando:** `GerarManifestoOnda` é executado.
  * **Então:** Grava `wave_manifest.json` com 10 apps únicos, cores exclusivas AAA e 3 sub-lotes (`5 + 5 + 1 handoff`).

### Épico 03: Auditor Binário (`AC-MANIFEST-001`) e Recibo `DISCOVERY_RECEIPT.json`
* [ ] `AC-E03.1`: **Auditoria binária `0`/`1` de `N+1` arquivos e 12 chaves exatas**
  * **Dado que:** Uma pasta com `N` specs + `1` handoff (cenário válido e cenários mutados com chave proibida `description`/`color`, colisão de cor ou arquivo faltante).
  * **Quando:** `AuditarLote` é executado.
  * **Então:** Retorna `0` no cenário válido e `1` (`ErrAuditoriaReprovada`) listando cada violação nos cenários inválidos, gravando `DISCOVERY_RECEIPT.json`.

### Épico 04: CLI `legoloop studio-discovery` e Integração `internal/browser`
* [ ] `AC-E04.1`: **Subações CLI e integração Chrome 9222 opcional**
  * **Dado que:** A CLI recebe `planejar`, `ranquear`, `manifesto`, `auditar` ou `executar` (`--alvo chrome|local`, `--json`).
  * **Quando:** Os testes de `internal/cli` e `internal/studiodiscovery` executam cada subação.
  * **Então:** Retornam exit codes `0`/`1`/`2`, respeitam `browser.VerificarSessao` no modo `chrome` e geram JSON válido.

### Épico 05: Canonização 5 de 5, Manual Leigo e Portões
* [ ] `AC-E05.1`: **Processo 5 de 5, Skill, Manual e Portões Verdes**
  * **Dado que:** Implementação concluída em `internal/studiodiscovery` e `internal/cli`.
  * **Quando:** Rodam testes com cobertura >= 90%, `go vet`, `funclen`, `gofmt`, `taxlinter`, `go build`, `espinha verificar` e auditoria real.
  * **Então:** Todos os portões passam com exit code 0, `processos/legoloop-studio-discovery/` tem manifesto 5 de 5, `skills/legoloop-studio-discovery/SKILL.md` existe e `docs/manuals/2026-12-01_MANUAL_STUDIO_DISCOVERY.md` explica o uso em linguagem simples.

### Rastreabilidade Requisito para Critério
| R | Requisito | AC |
| :--- | :--- | :--- |
| Q1 | Ranking 30/30/20/20, taxonomia e contraste sRGB AAA | `AC-E01.1`, `AC-E01.2` |
| Q2 | `wave_manifest.json` e sub-lotes seguros `AC-BATCH-001` | `AC-E02.1` |
| Q3 | Auditor binário `N+1` e 12 chaves `AC-MANIFEST-001` | `AC-E03.1` |
| Q4 | CLI, Chrome 9222 padrão opcional, Processo 5 de 5 e manual leigo | `AC-E04.1`, `AC-E05.1` |

---

## 6. Comandos Operacionais & Critério de Conclusão Global
* **Build:** `go build -o bin/legoloop.exe ./cmd/legoloop`
* **Testes:** `go test -count=1 -cover ./internal/studiodiscovery/... ./internal/espinha/...` e `go test -count=1 ./internal/cli -run "StudioDiscovery|BrowserAutomation|GeminiCreator|Verbos"`
* **Estática e Governança:** `go vet ./...`, `gofmt -l .`, `go run ./tools/funclen internal`, `go run ./tools/taxlinter internal/studiodiscovery skills/legoloop-studio-discovery processos/legoloop-studio-discovery`, `legoloop espinha verificar`
* **Dependências:** `git diff --exit-code -- go.mod go.sum`

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*A especificação técnica (`2026-12-01_SPEC_STUDIO_DISCOVERY.md`) atende à sua expectativa para avançarmos para o PLAN, ROUTE, DAG e implementação TDD?*
