---
id: INTENT-STUDIO-DISCOVERY
status: APPROVED
date: 2026-12-01
schema_version: 2
upstream: [INTERVIEW-STUDIO-DISCOVERY]
covers: [Q1, Q2, Q3, Q4]
---

# 🎯 INTENT: Processo Canonizado legoloop-studio-discovery

> **Status:** APPROVED  
> **Data:** 2026-12-01  
> **Autor:** Antigravity (Google DeepMind)  
> **Iniciativa:** Processo universal de descoberta de mercado, ranqueamento Top 50 → Top 10, manifesto de onda e auditoria de specs (`legoloop-studio-discovery`)  
> **Alvo:** `internal/studiodiscovery`, `internal/browser`, `internal/cli`, `skills/legoloop-studio-discovery`, `processos/legoloop-studio-discovery`, `docs/manuals`  
> **Sessão:** 6a327f95-70e5-4071-bd51-22f9c190a1ac  
> **Confiança da Entrevista:** 96%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** O documento `PROC-STUDIO-DISCOVERY-TO-SPEC-V1` define a metodologia completa para descobrir 50 oportunidades de um vertical, ranquear as Top 10 e produzir 10 especificações + 1 bastão de handoff para a Suíte Studio. Porém, hoje ele existe apenas como texto solto fora do LegoLoop, sofrendo com três falhas reais registradas na última onda: ruído/colisão na geração simultânea de 11 arquivos, cálculo manual de contraste WCAG AAA sem verificação matemática e ausência de auditoria binária determinística dos artefatos gerados.
* **Quem Sofre:** O operador da Suíte Studio ao abrir cada nova onda (Finanças, Jurídico, Saúde, Logística, Marketing), gastando tempo revisando colisões de cores, nomes fora de padrão (`AC-TAXONOMY-001`), chaves inválidas no `studio-app.json` (`AC-MANIFEST-001`) e arquivos corrompidos em lote.
* **O Porquê:** Industrializar a descoberta e a geração de especificações como o primeiro elo do Macro Processo `legoloop-studio-apps` (`legoloop-browser-automation` → `legoloop-studio-discovery` → `legoloop-studio-creator` → `legoloop-studio-deploy`), garantindo determinismo matemático em Go e saída pronta para alimentar `legoloop-studio-creator`.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Processo manual em chat web sem manifesto único de onda (`wave_manifest.json`), sem validador sRGB AAA, sem auditoria automática dos `N+1` arquivos e sem integração com `legoloop-browser-automation`.
  * **Amanhã:** O comando `legoloop studio-discovery` executa a máquina de estados F0–F4 com Chrome 9222 (`legoloop-browser-automation`) como padrão opcional (e modo `local` para testes/offline), calcula o ranking 30/30/20/20, fecha o `wave_manifest.json` com cores AAA sem colisão e taxonomia normalizada, gera as specs em sub-lotes seguros (`AC-BATCH-001`) e audita os `N+1` arquivos com saída binária (`0`/`1`) e recibo `DISCOVERY_RECEIPT.json`.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Criar o motor determinístico `internal/studiodiscovery` em Go (stdlib pura) com: fórmula de ranqueamento `30/30/20/20` (`Score = 0.30*D + 0.30*P + 0.20*R + 0.20*V`), normalizador de taxonomia (`AC-TAXONOMY-001`), alocador/validador matemático de contraste sRGB WCAG AAA (`>= 7:1` contra `#111827`, `#18181B`, `#FFFFFF`, `#F8F9FA`) com bloqueio de paleta global (`AC-PALETTE-LOCK-001`) e gerador de `wave_manifest.json`.
* [ ] Objetivo 2: Implementar o auditor binário de saída (`AuditarLote`) que valida os `N+1` arquivos Markdown gerados (`spec_01_...` a `spec_N_...` + handoff), verificando contagem exata, nomes únicos (`AC-BATCH-001`), taxonomia (`AC-TAXONOMY-001`), exatas 12 chaves permitidas de `studio-app.json` (`AC-MANIFEST-001`), ausência de colisão de cor e geração atômica de `DISCOVERY_RECEIPT.json`.
* [ ] Objetivo 3: Integrar `internal/browser` (`legoloop-browser-automation`) como driver padrão opcional (`--alvo chrome`, porta 9222 e conta ativa) para orquestrar os prompts de pesquisa/síntese em sub-lotes de até 5 arquivos + handoff isolado, mantendo `--alvo local` para operação determinística offline/hermética.
* [ ] Objetivo 4: Expor o subcomando CLI `legoloop studio-discovery` (`planejar`, `ranquear`, `manifesto`, `auditar`, `executar`) com `--json`, canonizar o Processo 5 de 5 em `processos/legoloop-studio-discovery/`, criar a Skill em `skills/legoloop-studio-discovery/SKILL.md` e o manual didático em `docs/manuals/`, fechando com todos os portões verdes.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não geraremos código-fonte das aplicações da Suíte Studio dentro de `legoloop-studio-discovery` (isso pertence a `legoloop-studio-creator`).
* ⛔ Não dependeremos de URLs privadas de chat compartilhado (`AC-INGEST-001`); todos os contratos normativos entram via arquivos locais `.md`.
* ⛔ Não adicionaremos dependências externas no `go.mod`.
* ⛔ Não burlaremos login, 2FA ou CAPTCHA do Google (sessão via `legoloop-browser-automation`).

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | `internal/studiodiscovery` | Motor Go de ranking 30/30/20/20, sRGB AAA, `wave_manifest.json`, sub-lotes, auditoria binária e `DISCOVERY_RECEIPT.json`. |
| `PECA-02` | `unit_no` | `internal/browser` | Sessão Chrome 9222 padrão opcional via `legoloop-browser-automation`. |
| `PECA-03` | `unit_no` | `internal/cli` | Subcomando `legoloop studio-discovery` (`planejar`, `ranquear`, `manifesto`, `auditar`, `executar`). |
| `PECA-04` | `skill` | `skills/legoloop-studio-discovery` | Contrato de uso para agentes e encadeamento no Macro Processo `legoloop-studio-apps`. |
| `PECA-05` | `dag` | `processos/legoloop-studio-discovery` | Manifesto canônico 5 de 5 com os 5 anticorpos (`AC-INGEST-001`, `AC-DIFF-SPEC-001`, `AC-PALETTE-LOCK-001`, `AC-BATCH-001`, `AC-RESEARCH-001`). |
| `PECA-06` | `manual` | `docs/manuals/` | Manual didático em linguagem simples para operar novas ondas. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` via CLI (`legoloop studio-discovery`) ou como 1ª etapa do Macro Processo `legoloop-studio-apps`.
* **Nível de Risco & Blast Radius:** `Baixo (gera apenas arquivos .md e .json no diretório da onda; proíbe geração de código)`.
* **Política de Privacidade & Orçamento Cognitivo:** Toda validação matemática (pontuação, sRGB AAA, taxonomia, 12 chaves do manifesto, contagem de lote) roda 100% em Go sem LLM; a exploração web usa opcionalmente a sessão Chrome 9222 autenticada pelo usuário.
* **Contrato de Evidência Factual:** Testes TDD com cobertura >= 90% em `internal/studiodiscovery`, validação real auditando a onda existente em `C:\Users\trcnologia\Desktop\APPS\10 APPS Analistas` (ou fixture real equivalente) e portões da Lei 8 100% verdes.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Ranking determinístico `30/30/20/20` ordena Top 50 → Top 10 sem duplicar catálogo. | Teste unitário TDD | `go test -count=1 ./internal/studiodiscovery/...` |
| 2 | Validador sRGB garante contraste WCAG AAA (`>= 7:1`) e zero colisão na paleta global. | Teste matemático exato | `go test -count=1 -run TestContraste ./internal/studiodiscovery/...` |
| 3 | `wave_manifest.json` fecha metadados e divide geração em sub-lotes seguros (`<= 5` + handoff). | Teste unitário + JSON | `legoloop studio-discovery manifesto --json` |
| 4 | Auditor binário valida `N+1` arquivos, `AC-TAXONOMY-001` e 12 chaves de `AC-MANIFEST-001`. | Teste unitário + validação real | `legoloop studio-discovery auditar --dir <pasta> --json` |
| 5 | Processo 5 de 5, Skill, manual leigo e espinha dorsal verdes. | Portões da Lei 8 | `legoloop espinha verificar`, `go vet`, `funclen`, `gofmt`, `taxlinter` |
