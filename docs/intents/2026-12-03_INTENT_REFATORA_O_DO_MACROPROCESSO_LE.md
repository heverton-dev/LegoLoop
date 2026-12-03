---
id: INTENT-intv_1796308391582911900
status: UNDER_REVIEW
date: 2026-12-03
schema_version: 2
upstream: [INTERVIEW-intv_1796308391582911900]
covers: [Q1]
---

# 🎯 INTENT: Refatoração do macroprocesso legoloop-studio-apps com trigger tripartido (CLI com flags, agentes de…

> **Status:** UNDER_REVIEW  
> **Data:** 2026-12-03  
> **Autor:** Antigravity AI + Usuário (via Entrevista Socrática Addy Osmani)  
> **Alvo:** A definir na SPEC  
> **Sessão:** intv_1796308391582911900  
> **Confiança da Entrevista:** 96% (mínimo de 95% para sair de DRAFT)  
> **Template:** TEMPLATE_INTENT.md v2.2.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Refatoração do macroprocesso legoloop-studio-apps com trigger tripartido (CLI com flags, agentes de IA por linguagem natural ou slash commands, e botão Executar no LegoLoop Studio), aceitando link de referência externa, criação de apenas um aplicativo e aplicativos densos (porte medio/macro).
* **Quem Sofre:** Quem aciona o macroprocesso por qualquer dos três gatilhos (terminal, agente de IA, Studio) e passa a obter apps densos a partir de uma referência. Os termos exatos das personas não foram detalhados na entrevista.
* **O Porquê:** Hoje o macroprocesso não cobre apps únicos e densos (médio/macro) partindo de uma referência externa. A motivação foi decidida nesses termos, sem dor adicional detalhada.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Conforme a ideia inicial da entrevista (ver O Problema Real).
  * **Amanhã:** O macroprocesso `legoloop-studio-apps` refatorado com trigger tripartido (CLI com flags, agente de IA por linguagem natural ou slash command, botão Executar no Studio). Cada gatilho gera um único aplicativo denso, de porte médio (Tier 2 SQLite) ou macro (Tier 3 Postgres), até o pacote auditado. A entrada aceita, no mesmo campo, página comercial ou repositório GitHub, e pede caminho local ou descrição quando o link não é acessível na rede. Para página comercial, extrai funcionalidades visíveis e proposta. Para repositório acessível, extrai estrutura e fluxos. Quando há referência ou pedido de app único, o Discovery não busca Top 10: valida a aplicação de referência e pesquisa concorrentes e funcionalidades de mercado que faltam nela, para enriquecer a especificação do novo app. Mantém compatibilidade com as ondas micro.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: O macroprocesso `legoloop-studio-apps` refatorado com trigger tripartido (CLI com flags, agente de IA por linguagem natural ou slash command, botão Executar no Studio). Cada gatilho gera um único aplicativo denso, de porte médio (Tier 2 SQLite) ou macro (Tier 3 Postgres), até o pacote auditado. A entrada aceita, no mesmo campo, página comercial ou repositório GitHub, e pede caminho local ou descrição quando o link não é acessível na rede. Para página comercial, extrai funcionalidades visíveis e proposta. Para repositório acessível, extrai estrutura e fluxos. Quando há referência ou pedido de app único, o Discovery não busca Top 10: valida a aplicação de referência e pesquisa concorrentes e funcionalidades de mercado que faltam nela, para enriquecer a especificação do novo app. Mantém compatibilidade com as ondas micro.
* [ ] Objetivo 2: critérios de sucesso:
  * Os três gatilhos (CLI, agente/slash e Studio) geram o app completo e denso até o pacote auditado.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Cópia de código não-MIT.
* ⛔ Engenharia reversa.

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
* **Nível de Risco & Blast Radius:** A definir no Stop-Gate 01
* **Política de Privacidade & Orçamento Cognitivo:** A definir no Stop-Gate 01
* **Contrato de Evidência Factual (Definition of Done Visual/Real):**
  * Os três gatilhos (CLI, agente/slash e Studio) geram o app completo e denso até o pacote auditado.
* **Restrições Inegociáveis:**
  * 1. Não copiar código de repositórios sem licença permissiva (MIT ou equivalente).
  * 2. Manter todos os gates intactos.
  * 3. Manter a jaula de pasta única intacta.
  * 4. Manter compatibilidade com as ondas micro.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** Nenhuma premissa registrada na entrevista.
* **Riscos e Perguntas em Aberto:** Confiança de 96%: as lacunas restantes devem ser tratadas no Stop-Gate 01.

---

## 5. Critérios de Sucesso de Alto Nível
Cada critério precisa ter uma forma mecânica de prova.

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test ./...` com exit code 0 |
| 2 | Cobertura de testes mantida ou expandida (TDD Red-Green). | Teste novo falhando antes do código | Relatório de testes do ticket |
| 3 | Os três gatilhos (CLI, agente/slash e Studio) geram o app completo e denso até o pacote auditado. | Critério de sucesso acordado na entrevista | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-12-03_SPEC_REFATORA_O_DO_MACROPROCESSO_LE.md`](../specs/2026-12-03_SPEC_REFATORA_O_DO_MACROPROCESSO_LE.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (*Gate Humano*) no chat e com confiança da entrevista ≥ 95%, antes de qualquer linha de especificação ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 96% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
