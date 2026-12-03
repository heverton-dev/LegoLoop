---
id: INTENT-STUDIO-PIPE
status: APPROVED
date: 2026-12-03
schema_version: 2
upstream: [INTERVIEW-STUDIO-PIPE]
covers: [Q1]
---

# 🎯 INTENT: Studio Pipe — Reconstrução Híbrida (Daemon Rust + App Go)

> **Status:** APPROVED  
> **Data:** 2026-12-03  
> **Autor:** Heverton Eduardo Peres / Antigravity  
> **Iniciativa:** Studio Pipe (Reconstrução Clean-Room sob Licença MIT)  
> **Alvo:** Daemon Rust (`studio-pipe-daemon`) + App Go Tier 2 (`studio-pipe`) em `projetos/studio-apps/` seguindo `spec_suite_studio_apps_v8.md`  
> **Sessão:** df815348-89fc-4e77-bd5c-ae1a3d2c90aa  
> **Confiança da Entrevista:** 97%  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** O aplicativo desktop oficial do Screenpipe possui paywall no plano gratuito e licença comercial restritiva (`LICENSE.md`), enquanto a CLI isolada gera fricção visual no dia a dia.
* **Quem Sofre:** O operador no uso diário de desenvolvimento, busca de contexto histórico e automação de rotinas.
* **O Porquê:** Construir uma solução própria em código limpo (clean-room) sob licença MIT, eliminando lock-in de terceiros e unindo captura nativa de alta eficiência em Rust com a engenharia modular Go da `spec_suite_studio_apps_v8.md`.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Existe apenas a CLI externa `screenpipe 0.4.59` sujeita à licença comercial e sem interface própria.
  * **Amanhã:** Um binário daemon próprio em Rust captura tela (UIA/OCR) e áudio (WASAPI/Whisper) gravando em SQLite WAL local, enquanto o binário principal `Studio Pipe` em Go 1.24+ (`CGO_ENABLED=0`) entrega a interface web AAA, busca FTS5, servidor MCP e gestão de retenção e privacidade.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Construir o daemon nativo em Rust (`studio-pipe-daemon`, licença MIT, código original) para captura contínua de tela, árvore de acessibilidade, OCR, áudio WASAPI e transcrição local, gravando em SQLite WAL + blocos locais.
* [ ] Objetivo 2: Construir o aplicativo principal `Studio Pipe` (`studio-pipe`) em Go 1.24+ seguindo Modular Monolith + VSA e Design System AAA da `spec_suite_studio_apps_v8.md` (Tier 2 com `modernc.org/sqlite`), com linha do tempo visual, busca FTS5, visualizador de contexto e painel de fluxos.
* [ ] Objetivo 3: Entregar servidor MCP local compatível com o `legoloop mcp-router`, controle do daemon Rust, filtros de janelas sensíveis e política automática de retenção/limpeza de disco.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Copiar ou incorporar código-fonte ou binários sob `Screenpipe Commercial License` (toda a base será escrita do zero sob licença MIT).
* ⛔ Engenharia reversa de binários via Ghidra para reprodução de código proprietário.
* ⛔ Quebrar a regra `CGO_ENABLED=0` no binário Go (toda captura de hardware/SO fica isolada no daemon Rust).
* ⛔ Poluir a raiz do repositório `LegoLoop` (artefatos de código e build ficam isolados em `projetos/studio-apps/studio-pipe/`).

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `spec_suite_studio_apps_v8.md` | Definir SPEC formal com contrato IPC/SQLite WAL entre daemon Rust e app Go. |
| `PECA-02` | `unit_no` | Código Rust (`cargo`) | Implementar daemon nativo de captura (tela, UIA/OCR, áudio, Whisper, WAL). |
| `PECA-03` | `unit_no` | Código Go 1.24+ (VSA) | Implementar domínios (`busca`, `retencao`, `mcp`, `daemon`) via TDD Red-Green. |
| `PECA-04` | `script` | `go test -tags=gate ./...` + `cargo test` | Validar Quality Gates Go e testes unitários/integração Rust. |
| `PECA-05` | `stop_gate` | `go build -trimpath` + `cargo build --release` | Compilar ambos os binários autônomos e validar fluxo completo local. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` (app Go sobe e supervisiona o daemon Rust localmente).
* **Nível de Risco & Blast Radius:** `Baixo (workspace local)` — banco SQLite WAL e mídia armazenados em diretório local dedicado; exclusão automática apenas conforme retenção configurada.
* **Política de Privacidade & Orçamento Cognitivo:** `Exclusivamente Local` — processamento 100% offline sem telemetria externa; bloqueio padrão de janelas sensíveis antes da indexação.
* **Contrato de Evidência Factual (Definition of Done Visual/Real):** Binários `studio-pipe-daemon.exe` e `studio-pipe.exe` compilados, `cargo test`, `go test -count=1 ./...` e `go test -tags=gate ./...` verdes, e UI exibindo capturas reais e respondendo via MCP.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  1. Reconstrução limpa (clean-room) em Rust + Go sob licença MIT própria.
  2. Comunicação entre daemon Rust e app Go via SQLite WAL compartilhado + HTTP local.
  3. Aplicação Go seguirá integralmente a `spec_suite_studio_apps_v8.md` (`CGO_ENABLED=0`, VSA, UI acromática AAA).
* **Riscos e Perguntas em Aberto:**
  1. Modelo de transcrição local padrão (Whisper base/small via `whisper-rs` ou modelo configurável) será fechado na SPEC.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Zero stubs e zero código sob licença comercial externa. | Suíte verde e auditoria de dependências/licenças | `go test -tags=gate ./...` e `cargo test` |
| 2 | Cobertura TDD Red-Green nos módulos Rust e Go. | Testes falhando antes da implementação | `go test -cover ./...` e `cargo test` |
| 3 | Integração real daemon Rust -> SQLite WAL -> UI Go + MCP. | Captura real indexada e consultada pela UI e MCP | Execução local dos binários compilados |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-03_SPEC_STUDIO_PIPE.md`](../specs/2026-12-03_SPEC_STUDIO_PIPE.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (Stop-Gate 01) no chat, antes de qualquer linha de especificação ou código ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 97% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, o status passa a `APPROVED` e gera-se a SPEC (`2026-12-03_SPEC_STUDIO_PIPE.md`).*
