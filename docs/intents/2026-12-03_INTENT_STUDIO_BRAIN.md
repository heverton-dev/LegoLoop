---
id: INTENT-intv_1796320026344882800
status: APPROVED
date: 2026-12-03
schema_version: 2
upstream: [INTERVIEW-intv_1796320026344882800]
covers: [Q1]
---

# 🎯 INTENT: Studio Brain (slug studio-brain): memória de longuíssimo prazo de todas as sessões de agentes de IA…

> **Status:** UNDER_REVIEW  
> **Data:** 2026-12-03  
> **Autor:** Claude (Opus 5.5) + Usuário (entrevista socrática no chat)  
> **Alvo:** novo app `studio-brain` (Tier 2, Go 1.24+, SQLite WAL `modernc.org/sqlite`, Modo A); pasta definida na SPEC  
> **Sessão:** intv_1796320026344882800  
> **Confiança da Entrevista:** 98% no motor; decisões D3 a D12 colhidas no chat após o motor fechar a sessão  
> **Template:** TEMPLATE_INTENT.md v2.2.0  
> **Registros:** `2026-12-03_INTERVIEW_STUDIO_BRAIN.md` (D1 a D12), `2026-12-03_ESPELHO_CANONICO_STUDIO_BRAIN.md`, `2026-12-03_REA_STUDIO_BRAIN.md`  

Correção do documento do motor: o motor gravou `2026-12-03_INTENT_STUDIO_BRAIN_SLUG_STUDIO_BRAIN.md` com o Espelho do modelo code-fast.
O arquivo foi renomeado para o nome do Gate e reescrito pelo Espelho Canônico reconhecido pelo usuário.

---

## 1. Contexto e Motivação
* **O Problema Real:** Studio Brain (slug studio-brain): memória de longuíssimo prazo de todas as sessões de agentes de IA deste computador. Organiza as sessões por projeto, por harness e por data, com busca FTS5 e anticorpos. O agente consulta o cérebro e recebe só os trechos relevantes, sem estourar o contexto. Fontes: claude, agy, mimo, opencode, omp e hermes, só leitura. Spec v8, Go 1.24+, Tier 2, SQLite WAL modernc, Modo A. Base: docs/intents/2026-12-03_ANALISE_FAZ_SESSION_BIGBRAIN.md, docs/intents/2026-12-03_FEATURES_STUDIO_BRAIN.md e docs/intents/2026-12-03_REA_STUDIO_BRAIN.md.
* **Quem Sofre:** o operador deste computador, que perde decisões antigas e não acha a sessão em que algo foi decidido; e os agentes dos 6 harnesses, que não têm memória entre sessões.
* **O Porquê:** as fontes somam cerca de 2,7 GB em 4,5 meses, sem busca. As transcrições podem sumir: o Claude caiu de 526 para 524 arquivos entre duas medições de 2026-12-03, e `cleanupPeriodDays` não está definido. O faz-session descarta erros de ferramenta e ignora 76 subagentes do Claude e 229 arquivos do omp; sem eles, os anticorpos não nascem.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** o faz-session (`session_sync.py`, 1.627 linhas) gera Markdown por sessão, sem índice de busca, sem erros de ferramenta e com 6 comandos de retomada fixos. Estão sincronizadas 61 sessões de cerca de 2.236.
  * **Amanhã:** um app local que ingere todas as sessões dos 6 harnesses, guarda o bruto num cofre, indexa o texto redigido em FTS5 e devolve ao agente só os trechos relevantes, com citação da origem.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários, fase 1):
* [ ] Objetivo 1 (D2): ingestão de todas as sessões dos 6 harnesses, sem filtro de tamanho nem data. Subagentes do Claude e sessões aninhadas do omp ficam ligados à sessão-mãe. Sessões sem turno ficam só como metadado.
* [ ] Objetivo 2 (D3, D7): índice FTS5 (`unicode61 remove_diacritics 2`, BM25) com pedidos, respostas, erros de ferramenta e marcações `#anticorpo`, `#padrao`, `#lei`, `#aprendizado` em estado `candidato`. A marcação só conta em mensagem do usuário, no início de linha e fora de bloco de código.
* [ ] Objetivo 3 (D3, D8): abas Painel, Projetos, Harness, Calendário e Sessão, mais o campo de busca no cabeçalho com filtros de projeto, harness e data.
* [ ] Objetivo 4 (D3): features 10 (sentinela de retenção) e 15 (lançador de retomada, que absorve a 13: só o comando do harness de origem, `cd` no cwd, perfil de origem, modelos editados com `{id}`, `{cwd}`, `{model}`, `{effort}`).
* [ ] Objetivo 5 (D10): redação de segredos (feature 11) em duas camadas antes de gravar texto no índice, com lista manual de inclusão e lista de exceções guardadas só como hash.
* [ ] Objetivo 6 (D5): atualização por gatilho nativo de cada harness (só com teste real de disparo), varredura com cursor a cada 1 minuto e tarefa agendada do Windows com o app fechado.
* [ ] Objetivo 7 (D6): cofre bruto completo, só de acréscimo, em membros gzip por sessão; nunca indexado nem servido por HTTP.
* [ ] Objetivo 8 (D8): `studio-brain recall` com teto de 4 KB (máximo 12 KB), pelas portas skill `legoloop-brain`, `/brain` nativo, linguagem natural e busca no app, nos 6 harnesses.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das pré-aprovadas na spec v8 (`modernc.org/sqlite`, `github.com/google/uuid`).
* ⛔ Fase 2: features 2, 6 e 12 e gatilhos automáticos de anticorpo.
* ⛔ Fase 3: features 1, 3, 4, 5, 7, 8, 9 e 14; vetores; injeção automática a cada pedido.
* ⛔ Aba Identidade White-Label (D11).
* ⛔ Ingestão e recall dentro do bigbrain.exe (D9).
* ⛔ Fontes `.gemini/tmp`, Cline e Cursor.
* ⛔ Qualquer escrita nas fontes dos harnesses.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `legoloop-especificacao` | SPEC formal EARS/ASD-STE100 com AC binários. |
| `PECA-02` | `unit_task` | Código de produção Go (VSA) | Implementação por TDD Red-Green. |
| `PECA-03` | `script` | `go vet ./...`, `go test -race ./...`, `go test -tags=gate ./...`, `govulncheck ./...` | Regressão e Quality Gate da spec v8. |
| `PECA-04` | `stop_gate` | `CGO_ENABLED=0 go build -trimpath ./cmd/server` | Build fresco do binário `studio-brain`. |
| `PECA-05` | `skill` | `legoloop-brain` (nova, no Cofre) | Porta universal de consulta nos 6 harnesses. |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** gatilho nativo por harness, varredura de 1 minuto e tarefa agendada do Windows (D5).
* **Nível de Risco & Blast Radius:** alto em privacidade (sessões com segredos e dados de clientes); baixo em produção (app local, sem deploy). As fontes são só leitura.
* **Política de Privacidade & Orçamento Cognitivo:** bind só em 127.0.0.1; token local em cookie HttpOnly; sem widget.js externo; redação antes do índice; log só com contagem por nome; `recall` com teto de 4 KB.
* **Contrato de Evidência Factual (Definition of Done):**
  1. Cobertura: por harness, sessões no índice = sessões na fonte na carga inicial.
  2. Fontes intactas: SHA-256 e mtime iguais antes e depois do ingest.
  3. Redação: corpus com segredos plantados nas duas camadas dá zero vazamento no índice.
  4. `recall` devolve no máximo 4 KB por padrão e cita harness, sessão, turno e data.
  5. `recall` p95 abaixo de 300 ms sobre o índice completo (benchmark Go).
  6. Sessão nova no índice em até 1 minuto pela varredura e até 5 s pelo gatilho provado.
  7. Sessão de teste apagada da fonte continua legível e marcada "fonte apagada, cópia no cofre".
  8. O comando do lançador retoma a sessão no harness de origem, testado nos 6.
  9. `go vet`, `go test -race`, `go test -tags=gate`, `arch_test.go` e `govulncheck` com saída 0; tela validada em 1280 px e 390 px; caderno de auditoria gerado.
* **Restrições Inegociáveis:**
  * Fontes só leitura (SQLite `mode=ro`); nunca alterar nem apagar transcrições originais.
  * Redação de segredos antes de gravar texto no índice.
  * Tudo vale para os 6 harnesses; nada fica restrito a um harness.
  * Spec v8: VSA, `arch_test.go`, `gate_test.go`, 14 Leis, AAA, zero `alert/confirm/prompt`, `100dvh`.
  * Cor Orchid `#F0ABFC`; `--kf-app-brand-text` claro `#5B4160` (>= 7,16:1) e escuro `#F0ABFC` (>= 8,47:1) (D12).
  * Comandos com `timeout Ns` e `< /dev/null`; nunca subir servidor pelo shell.
  * Sem subagentes; sem commit ou push sem pedido; artefatos com nome datado.
* **Premissas Assumidas (exceções declaradas à spec v8, D4):** sem deploy na VPS (Dockerfile e docker-stack.yml ficam no pacote para o gate); sem SSO do Launcher (token local); sem widget.js (o botão Roteador abre lista local).
* **Riscos e Perguntas em Aberto:** `mimo --pure` desliga plugins, e a varredura cobre esse caso. Senha curta de uma classe, solta e sem contexto, depende da lista manual. O cofre cresce cerca de 275 MB por mês com 48 GB livres no disco C:.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Cobertura total das 6 fontes | Contagem por harness no índice contra a fonte | Teste de carga inicial + `select count(*)` |
| 2 | Fontes intactas | SHA-256 e mtime antes e depois | Teste Go de ingest |
| 3 | Zero vazamento de segredo | Corpus com segredos plantados | `go test` da redação |
| 4 | Recall enxuto e citado | Tamanho e campos da saída | `go test` do recall |
| 5 | Recall rápido | p95 < 300 ms | `Benchmark*` com `b.ReportAllocs()` |
| 6 | Frescor | Sessão nova visível em 1 min / 5 s | Teste de varredura e de gatilho por harness |
| 7 | Zero perda | Sessão apagada da fonte legível pelo cofre | Teste com fonte sintética |
| 8 | Retomada universal | Comando do lançador funciona nos 6 | Teste manual registrado por harness |
| 9 | Conformidade spec v8 | Gates com saída 0 e telas validadas | `go test -tags=gate ./...`, prints 1280/390, caderno |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-03_SPEC_STUDIO_BRAIN.md`](../specs/2026-12-03_SPEC_STUDIO_BRAIN.md)
* **Gate de Transição:** este Intent só é aprovado com validação humana explícita no chat, registrada em `2026-12-03_INTENT_APROVADA_STUDIO_BRAIN.md`, antes de qualquer linha da SPEC.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
