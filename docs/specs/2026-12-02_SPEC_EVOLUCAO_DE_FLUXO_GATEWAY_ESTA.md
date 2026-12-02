---
id: SPEC-INTV-1796223611279646600
status: APPROVED
date: 2026-12-02
schema_version: 2
upstream: [INTENT-intv_1796223611279646600]
covers: [R1, R2, R3, R4, R5, R6, R7]
---

# 📋 SPEC: Evolução de Fluxo, Gateway Único, Estado Unificado e Painel Ao Vivo

> **Status:** APPROVED (Stop-Gate 02 aprovado pelo operador em 2026-12-02)  
> **Data:** 2026-12-02  
> **Versão:** 1.0.0  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md](../intents/2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md)  
> **Alvo Primário:** `internal/triagem`, `internal/upstream`, `internal/prevoo`, `internal/orchestrix`, `internal/roteamento`, `internal/runner`, `internal/progresso`, `internal/dag`, `internal/a2ui`, `internal/studio/static`  
> **Consome:** INTENT aprovada · **Produz:** PLAN, ROUTE e DAG  
> **Template:** TEMPLATE_SPEC.md v2.2.0

---

## 1. Premissas Técnicas Assumidas

1. **Runtime:** Go 1.24+ com `go.mod` e `go.sum` congelados (zero dependências externas novas).
2. **Persistência:** Arquivos JSON/Markdown locais do workspace (`docs/progress/`, `espinha/`, `docs/dags/`, cofre de sessões), sem Redis ou banco externo.
3. **Comunicação/Segurança:** SSE (Server-Sent Events) sobre HTTP loopback na A2UI (`internal/a2ui`), validação de catálogo seguro (`DefaultCatalog`) e bloqueio estrito de HTML/JS hostil (`ErrPayloadHostil`).
4. **Reuso Obrigatório de Pacotes Existentes:**
   - `internal/triagem`, `internal/upstream` e `internal/prevoo` para elegibilidade expressa e pré-voo determinístico enxuto.
   - `internal/orchestrix`, `internal/roteamento` e `internal/runner` para despacho unificado via gateway e calibração de fallback por telemetria (`Harness`, `Via`, `Notes`).
   - `internal/progresso` e `internal/dag` para fonte única de estado entre definição do DAG e progresso vivo.
   - `internal/a2ui` (`catalog.go`, `concepcao.go`, `timer_status.go`, `swarm_surface.go`) e `internal/studio/static/` (`sessao.html`, `processos-vivos.js`, `style.css`, `components/legoloop-catalog.js`, `components/a2ui-bundle.js`) para painel visual, `LegoLogStream`, som de Stop-Gate e trava anti-duplo-clique.

---

## 2. Fronteiras de Ação & Regras de Governança

### Sempre Fazer:
- **TDD Estrito:** teste novo falha antes do código de produção (Red-Green-Refactor) e cobertura global do pacote alterado >= 95%.
- **Funções Enxutas:** `go run ./tools/funclen internal` aprovado (função <= 35 linhas, `AGENTS.md:23`).
- **Validação de Caminho e Entrada:** usar `internal/jail`, proibir `..` ou escrita fora da fronteira, e decodificar JSON com `encoding/json`.
- **Formatação e Análise:** `gofmt -l .` vazio, `go vet ./...` limpo e `git diff --exit-code -- go.mod go.sum` limpo.
- **Zero Stub:** nenhum `TODO`, função vazia ou mock simulado em produção.
- **Recompilação Fresca:** `go build -o bin/legoloop.exe ./cmd/legoloop` após alterar código Go.

### Nunca Fazer:
- Tocar ou alterar qualquer arquivo pertencente à iniciativa ativa `SX` (`legoloop-studio-apps-expansao`) ou apps Studio de `SX`.
- Adicionar dependências novas em `go.mod`.
- Injetar HTML bruto (`<style>`, `<script>`, `<svg>` inline hostil), `alert()`, `confirm()` ou `prompt()` na UI A2UI (`ErrPayloadHostil`).
- Acoplar a superfície A2UI dentro de renderizações proprietárias fechadas de chats externos (portabilidade via A2UI web SSE + TUI).

---

## 3. Visão Geral, Arquitetura & Costuras de Teste

```mermaid
flowchart TD
    In1["Demanda Micro ou Nano"] -->|"triagem e upstream"| M1["Via Expressa e Pre-voo Enxuto"]
    In2["No do DAG"] -->|"roteamento e telemetria"| M2["Gateway Unico e Fallback"]
    M1 -->|"estado unico"| M3["Progresso Vivo e DAG"]
    M2 -->|"Harness Via Notes"| M3
    M3 -->|"SSE em tempo real"| M4["Painel A2UI Cores LogStream e Som"]
    M4 -->|"trava anti duplo clique"| M3
```

### Costuras de Teste
- **Costura 1 (Via Expressa & Pré-Voo):** `internal/triagem` + `internal/upstream` + `internal/prevoo` (validação pura de elegibilidade `micro`/`nano` <= 3 arquivos e pré-voo determinístico sem LLM).
- **Costura 2 (Gateway & Calibração):** `internal/orchestrix` (`unit_harness.go`) + `internal/roteamento` (`resolver.go`) + `internal/runner` (`runner.go`) (despacho unificado com telemetria e ranqueamento histórico por falhas registradas).
- **Costura 3 (Estado Único):** `internal/progresso` + `internal/dag` (resolução única do estado corrente sem `"status": "PENDING"` enganoso em execução).
- **Costura 4 (Painel Ao Vivo, LogStream & Anti-Duplo-Clique):** `internal/a2ui` + `internal/studio/static/components/` (envelopes tipados `LegoLogStream`, `RequiresAttention`, CSS semântico por tokens/classes e testes unitários/JS de trava de clique).

---

## 4. Contratos de Dados & Schemas Formais

1. **Contrato de Elegibilidade Expressa (`internal/triagem` / `internal/upstream`):**
   - `RegraExpressa`: exige `natureza` em `{"micro", "nano"}`, `len(Alvos) >= 1 && len(Alvos) <= 3` (caminhos validados por `internal/jail`), e flags obrigatórias de portão (`go test`, `go vet`, `funclen <= 35`, `gofmt`, zero stubs). Violações retornam erro sentinela (`ErrViaExpressaNegada`) com motivo explícito.
2. **Contrato de Telemetria e Calibração (`internal/runner` / `internal/roteamento`):**
   - `EventoTelemetria`: registra `NodeID`, `Harness`, `Via`, `Model`, `Gatilho` em `{"executor_error", "http_429", "timeout", "gate_repeated"}` e `Notes`, alimentando a função pura de ranqueamento em `internal/roteamento` para selecionar o próximo candidato disponível.
3. **Contrato de Estado Único (`internal/progresso` / `internal/dag`):**
   - Remoção de ambiguidade entre o campo estático do nó na DAG e o estado vivo em `internal/progresso` (visão consolidada onde `progresso.json` é a fonte autoritativa de runtime e o resumo/inspector reflete um único `Status` por nó).
4. **Contrato Visual & Sonoro A2UI (`internal/a2ui` / `internal/studio/static`):**
   - `ControlEvent` e `Envelope`: suporte a entradas estruturadas de `LegoLogStream` em `proc:concepcao` e `proc:swarm`/processos vivos; atributo `RequiresAttention: true` dispara sinal sonoro agnóstico via Web Audio API no navegador (com fallback visual de badge colorido por status quando áudio estiver bloqueado pelo navegador); botão com `action` entra em estado `disabled` + feedback imediato até receber o próximo evento SSE de atualização.

---

## 5. Critérios Binários de Aceite por Épico

### Épico 01: Via Expressa e Pré-Voo Enxuto
* [ ] `AC-E01.1`: **Via expressa valida natureza e limite de arquivos** — Dado pedido com `natureza="micro"` e 2 alvos válidos, libera rota expressa (exit 0); dado pedido `macro` ou 4 alvos, retorna `ErrViaExpressaNegada` sem escapar da trava `upstream_ok` para demandas comuns.
* [ ] `AC-E01.2`: **Via expressa mantém portões obrigatórios** — A rota expressa exige execução de `go test`, `go vet`, `funclen <= 35`, `gofmt` e verificação zero stubs antes de concluir.
* [ ] `AC-E01.3`: **Pré-voo determinístico enxuto** — `internal/prevoo` valida pré-requisitos estruturais (jail, datas, taxonomia/regras repetitivas) antes de acionar LLM, com teste unitário cobrindo aprovação e rejeição determinística.

### Épico 02: Gateway Único e Calibração por Telemetria
* [ ] `AC-E02.1`: **Despacho unificado via gateway** — `internal/orchestrix/unit_harness.go` roteia todos os executores homologados pelo adaptador único de gateway, eliminando divergências ad-hoc e preenchendo `Harness`, `Via` e `Notes` em `runner.Result`.
* [ ] `AC-E02.2`: **Calibração e fallback pelos 4 gatilhos** — Ocorrências de `executor_error`, HTTP `429`/quota, `timeout` excedido ou falha repetida de Gate gravam evento estruturado e acionam automaticamente o próximo candidato em `internal/roteamento`, priorizando no histórico modelos com maior taxa de sucesso.

### Épico 03: Estado Único DAG + Progresso Vivo
* [ ] `AC-E03.1`: **Fonte autoritativa única de estado** — Consultar o estado de execução de um Processo/Ticket devolve um único `Status` (`PENDING`, `IN_PROGRESS`, `PASSED`, `FAILED`, `BLOCKED`) reconciliado de `internal/progresso`, sem exibir `"PENDING"` enganoso para nós em andamento/concluídos.
* [ ] `AC-E03.2`: **Rejeição de inconsistência de IDs** — Nós duplicados ou órfãos entre DAG e `progresso.json` retornam erro explícito sem corromper o estado salvo.

### Épico 04: Painel Ao Vivo Agnóstico, LogStream e Trava de Envio (inclui Emenda 2026-12-02)
* [ ] `AC-E04.1`: **Cores semânticas e Stop-Gate visual/sonoro agnóstico** — O painel A2UI (`proc:concepcao` e `processos-vivos`) exibe estados coloridos por classe CSS segura (sem HTML bruto, mantendo `ErrPayloadHostil` intacto) e dispara alerta sonoro agnóstico no navegador ao receber `RequiresAttention: true` / Stop-Gate.
* [ ] `AC-E04.2`: **Emenda 2026-12-02 (`LegoLogStream` na espera)** — Envelopes de espera e execução incluem `LegoLogStream` estilizado com altura vertical ampliada, recebendo linhas dinâmicas via `sessao_status`/SSE sem bloquear a interação.
* [ ] `AC-E04.3`: **Emenda 2026-12-02 (Trava anti-duplo-clique)** — Ao acionar envio ou decisão de Stop-Gate na A2UI, o botão entra imediatamente em `disabled` com indicador de envio e ignora novos cliques até o próximo evento SSE de resposta/superfície.
* [ ] `AC-NF.1`: **Qualidade, Hermeticidade e Cobertura Global** — `go test -count=1 ./...`, `go vet ./...`, `go run ./tools/funclen internal`, `gofmt -l .`, `go run ./tools/taxlinter ...`, cobertura >= 95% nos pacotes alterados, `go.mod`/`go.sum` intocados e zero alterações na iniciativa `SX`.

---

## 6. Rastreabilidade Intenção → Critérios

| ID | Melhoria da INTENT | Critérios de Aceite |
| --- | --- | --- |
| R1 | Via expressa oficial para micro-mudanças | `AC-E01.1`, `AC-E01.2` |
| R2 | Gateway único com telemetria | `AC-E02.1` |
| R3 | Estado único DAG + Progresso vivo | `AC-E03.1`, `AC-E03.2` |
| R4 | Pré-voo determinístico enxuto | `AC-E01.3` |
| R5 | Painel real-time A2UI (cores + som Stop-Gate, agnóstico) | `AC-E04.1` |
| R6 | Calibração de roteamento e fallback (4 gatilhos) | `AC-E02.2` |
| R7 | Emenda 2026-12-02 (`LegoLogStream` na espera + trava anti-duplo-clique) | `AC-E04.2`, `AC-E04.3`, `AC-NF.1` |

---

## 7. Comandos de Verificação Global

```bash
go test -count=1 -cover ./internal/triagem/... ./internal/upstream/... ./internal/prevoo/... ./internal/orchestrix/... ./internal/roteamento/... ./internal/runner/... ./internal/progresso/... ./internal/dag/... ./internal/a2ui/... ./internal/studio/...
go test -count=1 ./...
go vet ./...
go run ./tools/funclen internal
gofmt -l .
git diff --exit-code -- go.mod go.sum
go build -o bin/legoloop.exe ./cmd/legoloop
```

---

🛑 **STOP-GATE 02 DE AUDITORIA HUMANA:**  
*Você aprova esta SPEC corrigida com os pacotes reais do LegoLoop, os 4 Épicos e a Emenda A2UI (`[1] seguir | [2] personalizar | [0] cancelar`)?*  
*Somente após sua aprovação explícita seguiremos para `legoloop-planejamento` (`PLAN`, `ROUTE` e `DAG`).*
