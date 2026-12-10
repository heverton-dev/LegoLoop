---
id: INTENT-adequacao-dag-v5-fase-3
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-2, SPEC-adequacao-dag-v5]
covers: [D2, D6]
---

# 🎯 INTENT: Fase 3 da adequação do LegoLoop à DAG IR-First v5 (SPEC, PLAN e ROUTE v3)

> **Status:** Aprovada (Stop-Gate 01, 2026-12-10; P1, P2, P3 e P4 aceitas com as sugestões; o usuário exigiu que tudo siga a referência da v5.3)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code (sessão com o usuário)  
> **Iteração:** Adequação à DAG IR-First v5, Plano A, Fase 3  
> **Alvo:** `internal/processo/` (projeção da SPEC), `internal/plangen/` (Ticket e ROUTE), `internal/routedag/` (conversor), `schemas/`. Nenhuma mudança em `internal/dag/v5/` nem em `parse.go`, exceto correção de defeito achado pela fase.  
> **Sessão:** 6006bf89-2228-4d8e-bd8f-a5e0ed36f30f  
> **Confiança da Entrevista:** não se aplica. Não houve entrevista; a origem é o REPORT mestre (`docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md`, Seções 5, 7 e 8, Fase 3) e o REPORT de fechamento da Fase 2.  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** a Fase 2 entregou `GerarDAGV5` e `ProjetarV5` (17 de 17 tickets `PASSED`). O DAG v5 já nasce do `Processo`. Mas a cadeia de documentos que o antecede e o sucede não conhece o v5: a SPEC não declara a decomposição, o PLAN e a ROUTE não carregam contratos nem onda, e o conversor ROUTE para DAG só emite o dialeto legado (`dag.v1`).
* **Quem Sofre:** a Fase 4 (`fabricar` e `fechar`), que precisa de ROUTE com contrato para produzir o v5 pelo caminho oficial da fábrica, e o Plano B (migração dos legados).
* **O Porquê:** o REPORT mestre (Seção 5, itens 1 e 2) manda a decomposição virar obrigação explícita na SPEC e cada fronteira virar contrato no PLAN. A decisão D2 mantém o `Processo` como fonte de verdade. A D6 manda alias (`legacy_id`).
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** a SPEC vem de `projetarSpec` (`internal/processo/textos.go:13`, chamada em `projecoes.go:91`) ou do LLM (`specgen.Generate`, `internal/specgen/specgen.go:80`). O PLAN e a ROUTE v2 vêm de `plangen.Render` (`plangen.go:135`), chamado por `projetarPlano` (`projecoes.go:243`). `routedag.Converter` (`convert.go`) lê a ROUTE e grava `dag.v1`. O único ponto de chamada fora do pacote é `internal/cli/fabricar_plano.go:164`.
  * **Amanhã:** a SPEC projetada do `Processo` traz o bloco `process_conformation_analysis`. O `Ticket` e a ROUTE v3 carregam contrato de entrada, contrato de saída e onda. `routedag` converte ROUTE v3 em DAG v5 válido, de forma determinística. Os caminhos v1 e v2 ficam intactos.

### 1.1 Achados que corrigem o plano mestre (verificados no código)

| # | Achado | Prova | Efeito |
| :-- | :-- | :-- | :-- |
| F1 | O plano A3.1 manda o `specgen` emitir `process_conformation_analysis`. O `specgen` é LLM e roda antes de existir `Processo`: ele não conhece etapas, tier nem onda. O bloco não existe em nenhum gerador hoje. | `grep -rIl conformation` acha só `internal/dag/v5/`, o DAG gerado e os documentos. `specgen.go:80` (`Generate` com `interview.LLMClient`) | Decisão sobre onde o bloco nasce (P1). |
| F2 | O `Ticket` não tem contrato nem onda. A ROUTE v2 também não: nós com `depends_on`, `output.artifacts` e `output.gate`, sem `execution_type`. | `plangen.go:30-45` (struct `Ticket`); `convert.go` (`routeNode`) | Os campos novos nascem no `Ticket` e na ROUTE (P2). |
| F3 | A ROUTE v2 tem `contractVersion = 2` fixo, e o `$schema` aponta para `schemas/route.v2.json`. Esse schema não tem `additionalProperties`, e nenhum código Go o carrega: o URL é só texto. Campo novo não quebra leitor atual. | `route.go:12,15,200`; `grep -c additionalProperties schemas/route.v2.json` = 0; `grep route.v2.json` em `.go` acha só `route.go:12` | A evolução para v3 é aditiva e segura (P2). |
| F4 | O plano mestre fala em DAG v5.2. O oráculo congelado e o schema do repositório são v5.3. | `schemas/dag.v5.3.schema.json`; REPORT da Fase 2 | Esta fase usa v5.3 em todo texto e teste. |
| F5 | Dois produtores gerariam o mesmo DAG v5: `GerarDAGV5(p)` (Fase 2) e o novo `routedag` (ROUTE v3). Sem prova de equivalência, eles divergem com o tempo. | `internal/processo/v5_gerar.go` (`GerarDAGV5`); A3.3 do plano | Teste de paridade entre os dois caminhos (P3). |
| F6 | `plangen.Generate` (via LLM) e `plangen.Render` (determinístico) coexistem. A ROUTE de um Processo vem de `Render`, com `ticketsDe(ord, ...)`. O LLM só preencheria contrato se o prompt pedisse. | `plangen.go:102,135`; `projecoes.go:243` | O contrato do ticket vem do `Processo`, não do LLM (P4). |

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1 (A3.1): a SPEC projetada do `Processo` ganha o bloco `process_conformation_analysis` (resumo, tier, justificativa, paralelismo, HITL, QA independente), calculado pelas funções da Fase 2 (`tierV5`, `racionalV5`, `ondasV5`).
* [ ] Objetivo 2 (A3.2): `Ticket` ganha `contrato_in`, `contrato_out` e `wave` (todos `omitempty`). A ROUTE nova (`route.v3`) leva esses campos mais o `execution_type` por nó. A v2 continua lida e continua o padrão.
* [ ] Objetivo 3 (A3.3): `routedag.ConverterV5` lê ROUTE v3 e emite DAG v5.3 que passa em `v5.Validar`. O `Converter` v1/v2 não muda.
* [ ] Objetivo 4: determinismo da cadeia ROUTE para DAG (mesma entrada, mesmos bytes).
* [ ] Objetivo 5 (F5): paridade entre `GerarDAGV5(p)` e `ConverterV5(ROUTE v3 de p)`: mesmos nós, `legacy_id`, ondas, tipos e contratos.
* [ ] Objetivo 6: schema `schemas/route.v3.json` aditivo, com teste de que a ROUTE gerada o cumpre.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não alteramos `fabricar` nem `fechar` (Fase 4). O ponto `fabricar_plano.go:164` continua chamando `Converter`.
* ⛔ Não alteramos o prompt do `specgen` nem o do `plangen` (LLM). Eles seguem emitindo v2 sem bloco.
* ⛔ Não tocamos runtime (Fase 5), Studio e templates (Fase 6) nem migramos legados (Plano B).
* ⛔ Não mudamos o padrão de `Projetar`: a ROUTE v2 continua a saída padrão.
* ⛔ Não editamos o oráculo, o schema v5.3 nem `parse.go`.
* ⛔ Não corrigimos as falhas preexistentes do CI (`taxlinter` em `video_rea_test.go`, `funclen` em `studio_apps_adaptar.go` e `video_rea.go`).
* ⛔ Sem commit nem push sem pedido do usuário.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | Go (`internal/processo`) | Baseline das projeções atuais (SPEC, PLAN, ROUTE v2) antes de qualquer mudança. |
| `PECA-02` | `unit_no` | Go (`internal/processo`) | Bloco `process_conformation_analysis` na SPEC projetada. |
| `PECA-03` | `unit_no` | Go (`internal/plangen`) | Campos novos do `Ticket` e ROUTE v3 aditiva, com `schemas/route.v3.json`. |
| `PECA-04` | `unit_no` | Go (`internal/processo`) | `ticketsDe` preenche contrato e onda a partir da Fase 2. |
| `PECA-05` | `unit_no` | Go (`internal/routedag`) | `ConverterV5` (ROUTE v3 para DAG v5.3). |
| `PECA-06` | `unit_no` | Go (testes) | Determinismo, paridade com `GerarDAGV5` e leitura da v2 intacta. |
| `PECA-07` | `script` | `go test`, `go vet`, `gofmt`, `taxlinter`, `funclen`, `espinha verificar` | Regressão e gates mecânicos. |
| `PECA-08` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`.
* **Nível de Risco & Blast Radius:** Médio. `plangen.Render` e `projetarSpec` alimentam `compor`, `fabricar` e `refinar` (7 pontos de chamada de `Projetar`). O risco cai porque a v2 continua padrão e todo campo novo é `omitempty`. O baseline da `PECA-01` prova que a saída atual não muda byte a byte.
* **Política de Privacidade & Orçamento Cognitivo:** nuvem autorizada. Nenhum segredo envolvido.
* **Contrato de Evidência Factual (Definition of Done):** `go test -count=1 ./...` com exit 0 (em lotes), `go vet ./...`, `gofmt -l .` vazio, `go run ./tools/taxlinter` e `go run ./tools/funclen` sem violação nova nos pacotes tocados, `legoloop espinha verificar` com exit 0, `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  * O validador `internal/dag/v5` é a autoridade. DAG que ele recusa é defeito do conversor.
  * Código novo segue as regras da Fase 2: funções com até 35 linhas, sem variável global mutável e sem os termos proibidos pela taxonomia (`fase`, `pipeline`, `loop`, `fluxo`, `task`, `bloco`, `capacidade`, `estágio`, `módulo`) em código e comentários.
  * O primeiro ticket do plano grava o baseline das projeções atuais, como na Fase 2.
* **Riscos e Perguntas em Aberto:**
  * **P1 (F1):** onde nasce o bloco `process_conformation_analysis`? Sugestão: na SPEC projetada do `Processo` (`projetarSpec`), de forma determinística, reaproveitando `tierV5` e `racionalV5`. O `specgen` (LLM) não muda nesta fase: ele roda antes de existir `Processo`, e a Fase 4 liga os dois quando o `fabricar` passar a produzir o v5. O bloco só entra na SPEC quando o `Processo` tem 3 etapas ou mais; abaixo disso a SPEC fica como hoje.
  * **P2 (F2, F3):** quando a ROUTE sai v3? Sugestão: `plangen.Render` emite v3 só quando algum ticket traz contrato (`schema_version: 3`, `$schema` de `route.v3.json`). Sem contrato, sai v2 idêntica à de hoje. Assim `Projetar` e os 7 pontos de chamada não mudam, e a v3 nasce só pelo caminho novo.
  * **P3 (F5):** como provar que `ConverterV5` e `GerarDAGV5` concordam? Sugestão: teste de paridade estrutural sobre o corpus da Fase 2 (nós, `legacy_id`, ondas, `execution_type` e nomes de contrato iguais). Igualdade byte a byte fica fora: a ROUTE não carrega `metadata` nem `observability`, e o conversor os completa com os mesmos valores padrão. Se a paridade estrutural falhar, a correção fica no conversor.
  * **P4 (F6):** quem preenche o contrato do ticket? Sugestão: `ticketsDe` (código, do `Processo`), não o LLM. O caminho LLM (`plangen.Generate`) segue sem contrato até a Fase 4 decidir o prompt.
  * **Risco:** a ROUTE v3 pode ficar maior e quebrar teste que compara a ROUTE inteira. Mitigação: o baseline da `PECA-01` mostra o que fica fixo, e a v3 só aparece por opt-in.
  * **Risco:** o v5 exige `ir_contract_registry` com 2 contratos ou mais. Processo de 3 etapas com artefatos repetidos pode ter menos de 2. A Fase 2 já resolveu com um contrato por nó (`N<NN><Pascal>IR@<versão>`); a ROUTE v3 reusa a mesma regra de nome.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | A saída atual (SPEC, PLAN e ROUTE v2) não muda para processos sem contrato. | Baseline por hash gravado antes da mudança | `go test -count=1 -run TestProjetarBaseline ./internal/processo/...` |
| 2 | A SPEC projetada traz `process_conformation_analysis` com tier e justificativa corretos para 3, 7, 8, 18 e 19 etapas. | Tabela de testes | `go test -count=1 -run TestSpecConformacao ./internal/processo/...` |
| 3 | O `Ticket` aceita contrato e onda e continua lendo JSON antigo. | Teste de ida e volta | `go test -count=1 -run TestTicketV3 ./internal/plangen/...` |
| 4 | A ROUTE v3 cumpre `schemas/route.v3.json`; a v2 continua lida. | Teste de schema e de leitura | `go test -count=1 -run TestRouteV3 ./internal/plangen/...` |
| 5 | `ConverterV5` gera DAG v5.3 válido para o corpus. | Teste sobre o corpus | `go test -count=1 -run TestConverterV5Valido ./internal/routedag/...` |
| 6 | Mesma ROUTE, mesmos bytes. | Duas execuções e hash | `go test -count=1 -run TestConverterV5Determinismo ./internal/routedag/...` |
| 7 | `ConverterV5` e `GerarDAGV5` concordam na estrutura. | Teste de paridade | `go test -count=1 -run TestParidadeRouteProcesso ./internal/routedag/...` |
| 8 | O caminho legado (`Converter`, `tools/route2dag`, `fabricar_plano`) não muda. | Suíte dos pacotes e diff | `go test -count=1 ./internal/routedag/... ./tools/route2dag/... ./internal/cli/...` |
| 9 | Sem regressão global e sem toque no núcleo. | Suíte completa e diff | `go test -count=1 ./...` (em lotes) e `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go internal/dag/v5` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-3.md` (ainda não existe; nasce depois da aprovação desta INTENT).
* **Gate de Transição:** esta INTENT só vale após a validação humana explícita (Stop-Gate) no chat.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada (sem entrevista; origem nos REPORTs da adequação) atende à sua expectativa? Responda também P1, P2, P3 e P4 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, a SPEC da Fase 3 pode ser escrita.*
