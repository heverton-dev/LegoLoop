---
id: ESPELHO-intv_1796223611279646600
status: COMPLETED
date: 2026-12-02
schema_version: 2
sessao: intv_1796223611279646600
confianca: 95
---

# ESPELHO CANÔNICO: Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop

> **Sessão:** `intv_1796223611279646600`  
> **Confiança final:** 95% (meta: 95%)  
> **INTENT gerada:** [`docs/intents/2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md`](2026-12-02_INTENT_EVOLUCAO_DE_FLUXO_GATEWAY_ESTA.md)

## 1. `resultado_esperado`
Evolução de Fluxo, Gateway, Estado Único e Painel Ao Vivo no LegoLoop, consolidando as seis melhorias da auditoria:
1. Via expressa oficial: vale só para demandas de natureza `micro` ou `nano`, com no máximo 3 arquivos alvo. Mantém obrigatórios `go test`, `go vet`, `funclen`, `gofmt` e zero stubs.
2. Gateway único: o despacho de executores é padronizado atrás de um gateway, via protocolo unificado com telemetria `Harness`/`Via`/`Notes` (`internal/runner/runner.go:41-43`).
3. Estado único: o JSON da DAG e o progresso vivo passam a compartilhar um único estado.
4. Pré-voo enxuto: a governança fica mais simples, com pré-voo determinístico de regras.
5. Painel único em tempo real: agnóstico de harness, LLM e SO, com visualização colorida via A2UI e alerta sonoro para Stop-Gates.
6. Calibração de roteamento e fallback: guiada por telemetria real e histórico. O fallback e a calibração são acionados por erro de executor, HTTP 429/quota, timeout excedido ou falha repetida de Gate em runtime (`Notes` em `internal/runner/runner.go:43`).

## 2. `quem_se_beneficia`
Quem opera o LegoLoop: desenvolvedores e operadores que executam fluxos, fazem micro-mudanças e acompanham Stop-Gates e progresso no painel.

## 3. `por_que_agora`
Consolidar as seis melhorias levantadas na auditoria técnica em uma única iniciativa coerente e isolada da demanda `SX` ativa.

## 4. `criterio_de_sucesso`
* A via expressa rejeita demandas que não sejam `micro`/`nano` ou que tenham mais de 3 arquivos alvo, e exige `go test`, `go vet`, `funclen`, `gofmt` e zero stubs.
* Todo despacho de executor passa pelo gateway único, com telemetria `Harness`/`Via`/`Notes`.
* Existe uma única fonte de estado para DAG e progresso vivo.
* O painel exibe o estado em tempo real, com cores via A2UI e alerta sonoro ao ocorrer um Stop-Gate, sem depender de harness, LLM ou SO.
* Os quatro gatilhos (erro de executor, HTTP 429/quota, timeout, falha repetida de Gate) acionam o fallback e a calibração por histórico.
* Cobertura de testes igual ou superior a 95%.
* Emenda 2026-12-02: modal/painel A2UI de espera exibe `LegoLogStream` ao vivo estilizado com altura vertical ampliada, e botões de envio/Stop-Gate aplicam trava imediata anti-duplo-clique até o próximo evento SSE.

## 5. `restricoes_inegociaveis`
* Zero stubs.
* Cobertura de testes igual ou superior a 95%.
* `funclen` menor ou igual a 35 linhas por função (`AGENTS.md:23`).
* Isolamento total da iniciativa `SX` em curso.

## 6. `fora_de_escopo`
* Qualquer alteração em arquivos da iniciativa `SX` ou em aplicativos e código da suíte Studio em `SX`.
* Acoplamento de A2UI dentro de chats fechados proprietários de harnesses externos (portabilidade via A2UI web SSE e TUI).
