---
id: INTENT-intv_1796832371897247700
status: APPROVED
date: 2026-12-09
schema_version: 2
upstream: [INTERVIEW-intv_1796832371897247700]
covers: [Q1]
---

# 🎯 INTENT: Taxonomia de processos do LegoLoop (nano, micro, macro, hiper, mega) por composição

> **Status:** APPROVED  
> **Data:** 2026-12-09  
> **Autor:** Antigravity AI + Usuário (via Entrevista Socrática Addy Osmani)  
> **Alvo:** A definir na SPEC  
> **Sessão:** intv_1796832371897247700  
> **Confiança da Entrevista:** 99% (mínimo de 95% para sair de DRAFT)  
> **Template:** TEMPLATE_INTENT.md v2.2.0  
> **Reconciliação:** o texto do motor foi corrigido contra as decisões do usuário (ver `2026-12-09_ESPELHO_CANONICO_taxonomia-de-processos.md`).

---

## 1. Contexto e Motivação
* **O Problema Real:** Padronizar a taxonomia de processos do LegoLoop por composição: nano faz uma única coisa; micro junta nanos; macro junta micros; hiper junta macros; mega junta hipers. Definir o campo `nivel` no DAG, o cálculo pelo validador, o tratamento dos 75 processos legados e a inferência do nível pela entrevista socrática do fabricar.
* **Quem Sofre:** Desenvolvedores (ambiguidade na governança de processos), equipe de governança (sem padrão de composição) e usuários do Studio (fluxos pouco previsíveis).
* **O Porquê:** "Macro" é usado de modo informal e inconsistente (`docs/analises/analise_legoloop-studio-apps.md:25`). Os 75 DAGs legados não têm nível. O dicionário proíbe "macro" como sinônimo de Skill (`internal/taxonomy/dictionary.json:32`), e essa colisão precisa de solução.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Nenhum DAG declara nível. O parser rejeita campo desconhecido (`internal/dag/parse.go:78`). A composição já existe pelo nó `subprocesso` (17 DAGs o usam).
  * **Amanhã:** O DAG aceita o campo opcional `nivel` (`NANO`, `MICRO`, `MACRO`, `HIPER`, `MEGA`). O validador calcula o nível pela composição do grafo. A entrevista do fabricar propõe o nível pelas respostas do usuário. O usuário confirma no stop-gate. Em caso de divergência, o cálculo do validador vence. A contagem de etapas fora do nível calculado gera só aviso.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: campo `nivel` no DAG (`internal/dag/types.go`) e cálculo do nível pela composição no validador.
* [ ] Objetivo 2: os 75 DAGs legados recebem nível calculado, sem nenhuma edição de arquivo.
* [ ] Objetivo 3: a entrevista do fabricar propõe o nível, e o stop-gate o confirma ou o ajusta.
* [ ] Objetivo 4: correção do dicionário canônico antes do uso dos termos nano, micro, macro, hiper e mega.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Forçar nível sem validação automática.
* ⛔ Criar níveis além dos cinco.
* ⛔ Usar métricas externas de complexidade.

---

## 3. Mapeamento Preliminar de Peças
Identificação das Skills que o futuro Processo precisará acionar. Tipos permitidos: os tipos de nó do DAG e do ROUTE, descritos no README, seção 6.

| Identificador | Tipo da Peça | Especialidade / Skill | Papel no Processo |
| :--- | :--- | :--- | :--- |
| `PECA-01` | `skill` | `skills/aidd-spec` | Elaborar a especificação formal com critérios BDD. |
| `PECA-02` | `unit_task` | Código de produção | Implementação da lógica via TDD Red-Green. |
| `PECA-03` | `script` | `go test ./...` | Regressão mecânica e integridade. |
| `PECA-04` | `stop_gate` | `go build -o bin/legoloop.exe ./cmd/legoloop` | Recompilação fresca obrigatória (AGENTS.md, regra 5). |

---

## 4. Governança Operacional e Restrições Inegociáveis
* **Gatilho Operacional de Disparo (Trigger):** `manual`  
  *(Define como este Processo acordará no dia a dia quando estiver construído.)*
* **Nível de Risco & Blast Radius:** A definir no Stop-Gate 01. Base: o parser estrito e 146 arquivos Go que importam `internal/dag`.
* **Política de Privacidade & Orçamento Cognitivo:** A definir no Stop-Gate 01
* **Contrato de Evidência Factual (Definition of Done Visual/Real):**
  * 100% dos 75 DAGs legados recebem nível calculado.
  * Nenhum legado falha por causa do nível.
  * A divergência entre cálculo e declaração vira só aviso.
* **Restrições Inegociáveis:**
  * 1. Zero Stubs: o validador roda código real, sem mocks.
  * 2. Graph-First: o nível depende só do grafo (nós e arestas).
  * 3. Legado imutável: nenhum DAG legado é editado.
  * 4. Dicionário primeiro: o dicionário é corrigido antes do uso dos termos.
  * 5. Nome do campo: `nivel`, para não colidir com `natureza`.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** Nenhuma premissa registrada na entrevista.
* **Riscos e Perguntas em Aberto:** Confiança de 99%. Risco: o usuário declara um nível e o grafo calcula outro; o cálculo vence.

---

## 5. Critérios de Sucesso de Alto Nível
Cada critério precisa ter uma forma mecânica de prova.

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test ./...` com exit code 0 |
| 2 | Cobertura de testes mantida ou expandida (TDD Red-Green). | Teste novo falhando antes do código | Relatório de testes do ticket |
| 3 | 100% dos 75 legados recebem nível calculado, sem erro causado pelo nível. | Critério acordado na entrevista | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-09_SPEC_taxonomia-de-processos.md`](../specs/2026-12-09_SPEC_taxonomia-de-processos.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (*Gate Humano*) no chat e com confiança da entrevista ≥ 95%, antes de qualquer linha de especificação ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 99% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
