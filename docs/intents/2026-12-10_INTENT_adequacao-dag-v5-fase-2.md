---
id: INTENT-adequacao-dag-v5-fase-2
status: APPROVED
date: 2026-12-10
schema_version: 2
upstream: [REPORT-adequacao-dag-v5-2, REPORT-adequacao-dag-v5-fase-1, SPEC-adequacao-dag-v5]
covers: [D2, D3, D6]
---

# 🎯 INTENT: Fase 2 da adequação do LegoLoop à DAG IR-First v5 (gerador a partir do `Processo`)

> **Status:** Aprovada (Stop-Gate 01, 2026-12-10; P1, P2, P3 e P4 aceitas com as sugestões)  
> **Data:** 2026-12-10  
> **Autor:** Claude Code (sessão com o usuário)  
> **Iniciativa:** Adequação à DAG IR-First v5, Plano A, Fase 2  
> **Alvo:** `internal/processo/` (gerador e verificação), `internal/processo/testdata/` (corpus de aceite). Nenhuma mudança em `internal/dag/v5/`, exceto correção de defeito achado pelo gerador.  
> **Sessão:** 6006bf89-2228-4d8e-bd8f-a5e0ed36f30f  
> **Confiança da Entrevista:** não se aplica. Não houve entrevista; a origem é o REPORT `docs/reports/2026-12-10_REPORT_adequacao-dag-v5-2.md` (Seções 6, 7, 8 e 11) e o REPORT de fechamento da Fase 1.  
> **Template:** TEMPLATE_INTENT.md v2.0.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** a Fase 1 entregou o validador `internal/dag/v5` (22 de 22 tickets `PASSED`), mas nada gera um documento v5. O único gerador de DAG é `dagDe` (`internal/processo/projecoes.go:125`) e ele emite só o dialeto legado: nós `skill` ou `subprocesso` (`noDe`, `projecoes.go:136`), com `token_budget` fixo de 10000 (`adicionarMetadadosCognitivos`, `projecoes.go:159`).
* **Quem Sofre:** a Fase 3 (SPEC, PLAN e ROUTE v3), a Fase 4 (`fabricar` e `fechar`) e o Plano B (migração dos legados). Todos precisam de um DAG v5 que nasça do `Processo`, sem edição manual.
* **O Porquê:** a decisão D2 manda o `Processo` continuar como fonte de verdade e o DAG v5 ser a sétima projeção. A D3 manda manter `nivel` e `complexity_tier` com papéis distintos. A D6 manda alias: `id` novo mais `legacy_id`.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** `Projetar` gera 6 projeções e `Verificar` confere os ids delas (`verificar.go`, lista `dag, studio, route, plan, skill, spec`). `marshalDAG` valida com `dag.Parse` (`projecoes.go:177`), e o `Parse` recusa major 5 com `ErrMajor5` (Fase 1, Q1). Existem 7 pontos de chamada de `processo.Projetar` (`compor.go:512,522`, `auditoria.go:550`, `camada4.go:47,64`, `refinar.go:445,455`).
  * **Amanhã:** uma chamada nova gera o DAG v5 de um `Processo`, de forma determinística, e o resultado passa no validador Go (e no Python quando houver). O caminho legado e os 7 pontos de chamada ficam intactos.

### 1.1 Achados que corrigem o plano mestre (verificados no código)

| # | Achado | Prova | Efeito |
| :-- | :-- | :-- | :-- |
| F1 | O plano A2.2 diz "script vira deterministic, gate humano vira HITL". A `Etapa` não tem campo para isso: `Peca` é só um nome e `Natureza` é `peca`, `subprocesso` ou `processo`. | `internal/processo/processo.go:47-65` (struct `Etapa`) | A fonte do `execution_type` precisa de decisão (P1). |
| F2 | O plano A2 diz "para cada fixture em `internal/golden/testdata/processos/`". Esses arquivos são DAGs (`*.dag.json`, `*.loop.json`), não `Processo`. Só há 5 arquivos `*.processo.json` no repositório, todos em `processos/`. | `ls internal/golden/testdata/processos`; `find . -name '*.processo.json'` = 5 | O corpus de aceite muda (P4). |
| F3 | O validador v5 exige o tier por contagem (`micro` de 3 a 7 nós) e `minItems:2` nós. 46 DAGs legados têm menos de 3 nós, e 26 têm 1 nó. Um `Processo` com 1 ou 2 etapas não gera DAG v5 válido sem nós extras. | REPORT mestre, Seção 4.1; Fase 1, P3 e regra A3 | Decisão sobre processo pequeno (P2). |
| F4 | `marshalDAG` chama `dag.Parse`, que agora recusa major 5. O gerador v5 não pode reaproveitar `marshalDAG`. Ele chama `v5.Validar`. | `projecoes.go:177`; `internal/dag/parse_v5.go` (`ErrMajor5`) | Função de serialização própria do v5. |
| F5 | `Verificar` compara os ids dos nós com os ids das etapas. O DAG v5 terá `id` novo (`nNN_...`) e `legacy_id` igual ao id da etapa (D6). A comparação v5 usa `legacy_id`. | `verificar.go:19-37`; `internal/dag/v5/chamadas.go` (`legacy_id`) | `Verificar` ganha uma projeção opcional. |
| F6 | O documento v5 exige `ir_contract_registry` com ao menos 2 contratos e todo nó consome e emite contratos registrados. A `Etapa` só tem `Consome` e `Produz.Caminho`. O contrato nasce do artefato (REPORT, Seção 7.2, marcador `provisional`). | `processo.go:47-65`; REPORT mestre, Seção 7.2 | Regra de nome e versão do contrato (P3 do SPEC). |

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1 (A2.1): extensão aditiva da `Etapa` e do `Processo`, sem quebrar `*.processo.json` existentes (campos novos com `omitempty`).
* [ ] Objetivo 2 (A2.2): `ClassificarEtapa`, regra determinística e pura, sem LLM, com a tabela do REPORT (Seção 7.1).
* [ ] Objetivo 3 (A2.3): gerador `dagV5De`, ao lado de `dagDe`, com `wave` calculado, `legacy_id`, contratos derivados do artefato, orçamento por nó (zero token nos determinísticos, até 32000 nos agênticos) e `runtime_binding` honesto.
* [ ] Objetivo 4 (A2.4): a sétima projeção `DAGV5` em `Projecoes`, com `Verificar` conferindo `legacy_id`. O dialeto `legado` continua o padrão.
* [ ] Objetivo 5 (A2.5): `complexity_tier` calculado por contagem, `atomic_decomposition_rationale` por regra, e recusa tipada quando o `Processo` não cabe em nenhum tier (F3).
* [ ] Objetivo 6: determinismo. A mesma entrada gera os mesmos bytes (hash igual em duas execuções, sem relógio e sem ordem de mapa).
* [ ] Objetivo 7: o DAG v5 gerado passa em `v5.Validar` e, quando o Python existir, no oráculo da Fase 1 (`TestParidadePython` reaproveitado).

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não alteramos SPEC, PLAN nem ROUTE (Fase 3), `fabricar` nem `fechar` (Fase 4), runtime (Fase 5), Studio e templates (Fase 6).
* ⛔ Não gravamos DAG v5 em `processos/<slug>/`. A fase gera em memória e em teste. Quem grava é a Fase 4.
* ⛔ Não migramos nenhum processo legado (Plano B) e não mudamos o padrão do `Projetar`.
* ⛔ Não criamos o adaptador `Document` para `DAG` (fica para a Fase 5) e não derivamos Studio do v5 (Fase 6).
* ⛔ Não editamos os 4 arquivos do oráculo, o schema v5.3 nem o `parse.go`.
* ⛔ Não corrigimos as falhas preexistentes do CI (`taxlinter` em `skills/legoloop-mega-pipeline`, `funclen` em `internal/studioapps/iniciar.go`).
* ⛔ Sem `budget_governance` nem custo por execução: o `Document` da Fase 1 não tem o campo e o runtime não o aplicaria.
* ⛔ Sem commit nem push sem pedido do usuário.

---

## 3. Mapeamento Preliminar de Peças

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `unit_no` | Go (`internal/processo`) | Extensão aditiva de `Etapa` e `Processo` e teste de compatibilidade dos 5 `.processo.json`. |
| `PECA-02` | `unit_no` | Go (`internal/processo`) | `ClassificarEtapa`, `wave`, tier e justificativa (funções puras). |
| `PECA-03` | `unit_no` | Go (`internal/processo`) | Contratos IR derivados do artefato e `ir_contract_registry`. |
| `PECA-04` | `unit_no` | Go (`internal/processo`) | `dagV5De`, serialização e recusa tipada de processo pequeno. |
| `PECA-05` | `unit_no` | Go (`internal/processo`) | Projeção `DAGV5` e extensão do `Verificar`. |
| `PECA-06` | `unit_no` | Go (testes) | Corpus de aceite, determinismo e paridade com o Python. |
| `PECA-07` | `script` | `go test`, `go vet`, `gofmt`, `taxlinter`, `funclen`, `espinha verificar` | Regressão e gates mecânicos. |
| `PECA-08` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`.
* **Nível de Risco & Blast Radius:** Médio. `internal/processo` é chamado em 7 pontos (`compor`, `fabricar`, `refinar`). O risco cai porque o `Projetar` não muda de assinatura nem de saída, e todo código novo é aditivo. A extensão da `Etapa` toca o formato dos `.processo.json`, e por isso tem teste de compatibilidade antes de qualquer outro trabalho.
* **Política de Privacidade & Orçamento Cognitivo:** nuvem autorizada. Nenhum segredo envolvido.
* **Contrato de Evidência Factual (Definition of Done):** `go test -count=1 ./...` com exit 0 (em lotes), `go vet ./...`, `gofmt -l .` vazio, `go run ./tools/taxlinter internal/processo` e `go run ./tools/funclen internal/processo` sem violação nova, `legoloop espinha verificar` com exit 0, `git diff --exit-code go.mod go.sum`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):**
  * O validador `internal/dag/v5` é a autoridade. Se o gerador produzir algo que ele recusa, o defeito é do gerador, não do validador.
  * O código novo segue as regras da Fase 1: funções com até 35 linhas, sem variável global mutável, sem os termos proibidos pela taxonomia em código e comentários (`fase`, `pipeline`, `loop`, `fluxo`, `task`, `bloco`, `capacidade`, `estágio`, `módulo`).
  * Os 7 pontos de chamada de `Projetar` não mudam nesta fase.
* **Riscos e Perguntas em Aberto:**
  * **P1 (F1):** de onde vem o `execution_type`? Sugestão: campo opcional novo `Execucao` na `Etapa` (`omitempty`, aditivo). Regra: vazio e `Compoe` preenchido vira `subprocess_call`; vazio e peça comum vira `agentic_cluster`; `deterministic`, `deterministic_barrier` e `human_in_the_loop` só quando declarados. Assim nada é inventado e nenhum `.processo.json` atual muda.
  * **P2 (F3):** o que fazer com `Processo` de 1 ou 2 etapas? Sugestão: recusar com erro tipado (`ErrV5Pequeno`), sem criar nós falsos. O Plano B já prevê manter as peças únicas fora do v5 (`peca_unica.go`). Nó de ingresso e de manifesto só entram se o usuário pedir.
  * **P3 (F4, F5):** API nova ou flag no `Projetar`? Sugestão: função nova `ProjetarV5(p, now)` que chama `Projetar` e acrescenta `DAGV5` em `Projecoes`. O `Projetar` fica igual, e a flag `Dialeto` do plano mestre nasce na Fase 4, quando o `fabricar` precisar dela.
  * **P4 (F2):** qual corpus prova a aceitação? Sugestão: os 5 `*.processo.json` de `processos/` mais uma tabela de `Processo` construídos em teste (1 a 19+ etapas, com subprocesso, com composição, com `Execucao` declarada). Os processos que forem pequenos demais devem falhar com `ErrV5Pequeno`, e o teste registra isso.
  * **Risco:** o gerador pode produzir contratos `provisional` demais. Mitigação: a SPEC fixa a regra de derivar `required_fields` do `Esquema` do artefato quando houver.
  * **Risco:** `ir_contract_registry` exige o mínimo de 2 contratos. Processo de 3 etapas com artefatos repetidos pode ficar com 1. A SPEC define a regra de nome único por caminho.

---

## 5. Critérios de Sucesso de Alto Nível

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Os 5 `.processo.json` atuais continuam lendo e validando sem mudança. | Teste de compatibilidade | `go test -count=1 -run TestProcessosExistentes ./internal/processo/...` |
| 2 | A classificação é pura e cobre todos os tipos do REPORT (Seção 7.1). | Tabela de testes | `go test -count=1 -run TestClassificarEtapa ./internal/processo/...` |
| 3 | O `wave` vem do grafo: `1 + max(wave das dependências)`. Ninguém digita `wave`. | Tabela de testes com fan-out | `go test -count=1 -run TestOndasGeradas ./internal/processo/...` |
| 4 | O DAG v5 gerado passa em `v5.Validar` para todo processo do corpus que cabe em um tier. | Teste sobre o corpus | `go test -count=1 -run TestDAGV5Valido ./internal/processo/...` |
| 5 | Processo pequeno demais falha com erro tipado, sem DAG parcial. | Casos negativos | `go test -count=1 -run TestProcessoPequeno ./internal/processo/...` |
| 6 | Mesma entrada, mesmos bytes. | Duas execuções e comparação de hash | `go test -count=1 -run TestDeterminismoV5 ./internal/processo/...` |
| 7 | `Verificar` prova que o DAG v5 lista as mesmas etapas por `legacy_id`. Etapa trocada reprova. | Teste positivo e negativo | `go test -count=1 -run TestVerificarV5 ./internal/processo/...` |
| 8 | O Python aprova o que o gerador emite (com `skip` sem Python). | Reuso do harness da Fase 1 | `go test -count=1 -run TestGeradorParidadePython ./internal/processo/...` |
| 9 | Sem regressão: `Projetar`, os 7 pontos de chamada e os 152 DAGs legados intactos. | Suite completa e diff | `go test -count=1 ./...` e `git diff --exit-code go.mod go.sum internal/dag/v2.go internal/dag/parse.go` |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** `docs/specs/2026-12-10_SPEC_adequacao-dag-v5-fase-2.md` (ainda não existe; nasce depois da aprovação desta INTENT).
* **Gate de Transição:** esta INTENT só vale após a validação humana explícita (Stop-Gate) no chat.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada (sem entrevista; origem nos REPORTs da adequação) atende à sua expectativa? Responda também P1, P2, P3 e P4 (ou aceite as sugestões).*  
*Somente após a aprovação explícita do usuário, a SPEC da Fase 2 pode ser escrita.*
