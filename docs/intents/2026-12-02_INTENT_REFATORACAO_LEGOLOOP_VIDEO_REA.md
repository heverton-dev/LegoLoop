---
id: INTENT-VIDEO-REA-V2
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [CHAT-APPROVAL-2026-12-02]
covers: [Q1]
---

# 🎯 INTENT: Refatoração Completa do Processo legoloop-video-rea (V2)

> **Status:** APPROVED
> **Data:** 2026-12-02
> **Autor:** Heverton & Ecossistema LegoLoop
> **Iniciativa:** Evolução Estrutural do Macroprocesso Video-REA
> **Alvo:** internal/videorea, internal/cli, processos/legoloop-video-rea, skills/legoloop-video-rea
> **Sessão:** 09025983-5e68-4c5c-99d7-7feb8de4515b
> **Confiança da Entrevista:** 100%
> **Template:** TEMPLATE_INTENT.md v2.0.0

## 1. Contexto e Motivação
* **O Problema Real:** O motor `internal/videorea` gera um DAG estático de edição (`legoloop video-motion run`) para qualquer vídeo, ignora `internal/matriz`, trava custos pagos em R$ 180,00 fixos, rejeita URLs fora de 3 domínios (como LinkedIn, sites e arquivos locais diretos), não coleta links da descrição e não emite `triagem.json` nem nós executáveis fiéis ao vídeo analisado.
* **Quem Sofre:** O operador que entrega uma URL ou arquivo de vídeo esperando replicar o método do autor com peças do LegoLoop e ferramentas gratuitas do SO, mas recebe um grafo que não executa o processo do vídeo.
* **O Porquê:** Fazer o `legoloop-video-rea` cumprir fielmente sua intenção original para qualquer domínio de vídeo (marketing, automação, desenvolvimento, YouTube, edição, design).
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** `video-rea` funciona por coincidência apenas para vídeos de edição compatíveis com `video-motion` e produz artefatos estáticos.
  * **Amanhã:** `video-rea` aceita vídeo local ou online de qualquer fonte suportada, extrai materiais gratuitos e links, consulta `internal/matriz` e ferramentas do SO, soma custos reais, gera DAG dinâmico por etapa do vídeo com `triagem.json` validável por `legoloop validate`, Stop-Gate configurável e livro PDF auditado.

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [x] Objetivo 1: Aceitar URLs de YouTube, Instagram, TikTok, LinkedIn, páginas web genéricas e caminhos locais de vídeo/áudio na entrada (`DetectPlatform` e `DownloadWithRunner`).
* [x] Objetivo 2: Extrair links externos da descrição, baixar materiais gratuitos acessíveis e diagnosticar ferramentas do SO além de consultar o registro real do Cofre (`internal/matriz`).
* [x] Objetivo 3: Calcular custos reais somados das ferramentas pagas e mapear substitutos soberanos completos (incluindo `Gemini`, `ChatGPT`, `Photoshop`, `YouTube Studio`, `Canva`, `Midjourney`, `Runway`, `Higgsfield`, `Claude`).
* [x] Objetivo 4: Gerar DAG dinâmico em `pipeline.dag.json` com nós espelhando as etapas reais do vídeo e as peças ranqueadas do Cofre, acompanhado de `triagem.json` e `anticorpos.json` válidos no `legoloop validate`.
* [x] Objetivo 5: Suportar modo `--stop-gate` em `video-rea run` para pausa humana obrigatória antes da materialização e emitir `ROUTE.json` alinhada ao DAG dinâmico.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não alterar o aplicativo Orca ou binários externos ao repositório LegoLoop.
* ⛔ Não burlar logins, CAPTCHAs ou paywalls ao tentar baixar materiais externos da descrição.
* ⛔ Não quebrar contratos públicos ou testes existentes da suíte `internal/videorea` e `internal/cli`.

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | `internal/videorea` | Ingestão universal, coleta de links, matriz real, DAG dinâmico e PDF real. |
| `PECA-02` | `unit_no` | `internal/cli/video_rea.go` | CLI completa com `--stop-gate`, diagnóstico de SO e integração com `matriz`. |
| `PECA-03` | `script` | `go test -count=1 ./...` | Regressão mecânica com TDD Red-Green-Refactor. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca e execução real ponta a ponta no vídeo alvo. |

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual` (`legoloop video-rea run --url <URL_OU_CAMINHO>`).
* **Nível de Risco & Blast Radius:** Baixo (execução hermética dentro de `docs/videorea/<slug>/` sem poluir `processos/` da raiz até fechamento explícito).
* **Política de Privacidade & Orçamento Cognitivo:** Transcrição local `faster-whisper` offline; cérebro via `brain.Pick` quando disponível; zero dependência de SaaS pago.
* **Contrato de Evidência Factual:** `legoloop validate docs/videorea/<slug>/processo/pipeline.dag.json` retorna exit 0; `pipeline.dag.json` tem nós dinâmicos do vídeo; PDF válido; testes verdes.
* **Premissas Assumidas:** `internal/matriz.LerRegistro` e `matriz.Rank` permanecem compatíveis; `pandoc` e `typst` estão disponíveis no host.
* **Riscos e Perguntas em Aberto:** Links externos da descrição protegidos por login/rate-limit são registrados como `link_externo_requer_acao` em vez de travar o fluxo.

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todos os 7 gaps cobertos por testes TDD Red-Green | Suíte verde sem skips | `go test -count=1 ./internal/videorea/... ./internal/cli -run TestVideoRea` |
| 2 | DAG gerado passa em `legoloop validate` com múltiplos nós dinâmicos | Exit code 0 | `bin/legoloop.exe validate docs/videorea/<slug>/processo/pipeline.dag.json` |
| 3 | Gates de código e espinha dorsal verdes | Zero violações | `go vet`, `funclen`, `gofmt`, `TestCmdEspinhaVerificarRepositorioReal` |
