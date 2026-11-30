---
id: INTENT-intv_1796041130785873400
status: APPROVED
date: 2026-11-30
schema_version: 2
upstream: [INTERVIEW-intv_1796041130785873400]
covers: [Q1]
---

# 🎯 INTENT: legoloop-motion-style — Recriar o estilo de qualquer motion graphic em Remotion

> **Status:** APPROVED (Stop-Gate 02 aprovado pelo usuário em 2026-11-30)  
> **Data:** 2026-11-30  
> **Autor:** Antigravity AI + Usuário (via Entrevista Socrática Addy Osmani)  
> **Alvo:** `legoloop-motion-style`  
> **Sessão:** intv_1796041130785873400  
> **Confiança da Entrevista:** 100% (validada em auditoria humana no Stop-Gate 02)  
> **Template:** TEMPLATE_INTENT.md v2.2.0  

---

## 1. Contexto e Motivação
* **O Problema Real:** Recriar o estilo de qualquer motion graphic em Remotion com identidade da marca do usuario (BRAND.md), audio procedural em WAV 48kHz e loop de auditoria visual por nota x/10
* **Quem Sofre:** Criadores de conteúdo e designers de marca.
* **O Porquê:** Automatizar a replicação de estilos de vídeo garantindo consistência de marca com validação multimodal.
* **Estado Atual vs. Estado Desejado:**
  * **Hoje:** Conforme a ideia inicial da entrevista (ver O Problema Real).
  * **Amanhã:** Gerador automatizado de Remotion que recria motion graphics de vídeos locais ou URLs, aplicando BRAND.md, roteiro, áudio WAV 48kHz e auditoria visual iterativa.

---

## 2. Escopo Inegociável

### O que ESTÁ no Escopo (Objetivos Primários):
* [ ] Objetivo 1: Gerador automatizado de Remotion que recria motion graphics de vídeos locais ou URLs, aplicando BRAND.md, roteiro, áudio WAV 48kHz e auditoria visual iterativa.
* [ ] Objetivo 2: critérios de sucesso:
  * Nota mínima 8/10 na auditoria visual multimodal (focada em motion/layout, ignorando BRAND.md), teto de 2 rodadas de correção cirúrgica (CHANGE ONLY THIS), e entrega do vídeo Remotion renderizado com stems de áudio WAV 48kHz separados.

### O que NÃO ESTÁ no Escopo (Não-Objetivos / Out-of-Scope):
* ⛔ Não faremos refatorações oportunistas fora das Peças declaradas em `Alvo`.
* ⛔ Não alteraremos contratos públicos de API/JSON sem spec formal prévia.
* ⛔ Não criaremos dependências externas novas além das já autorizadas no projeto.
* ⛔ Suporte a múltiplos estilos simultâneos no mesmo comando e renderização em resoluções acima de 4K.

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
  * Nota mínima 8/10 na auditoria visual multimodal (focada em motion/layout, ignorando BRAND.md), teto de 2 rodadas de correção cirúrgica (CHANGE ONLY THIS), e entrega do vídeo Remotion renderizado com stems de áudio WAV 48kHz separados.
* **Restrições Inegociáveis:**
  * Uso estrito de BRAND.md
  * áudio WAV 48kHz obrigatório
  * teto rígido de 2 rodadas de correção no loop visual.
* **Premissas Assumidas (a confirmar no Stop-Gate 01):** Nenhuma premissa registrada na entrevista.
* **Riscos e Perguntas em Aberto:** Confiança de 10%: as lacunas restantes devem ser tratadas no Stop-Gate 01.

---

## 5. Critérios de Sucesso de Alto Nível
Cada critério precisa ter uma forma mecânica de prova.

| # | Critério | Como se prova | Comando / Evidência |
| :--- | :--- | :--- | :--- |
| 1 | Todas as invariantes do Processo passam com zero stubs e zero mocks provisórios. | Suíte verde e busca por stubs vazia | `go test ./...` com exit code 0 |
| 2 | Cobertura de testes mantida ou expandida (TDD Red-Green). | Teste novo falhando antes do código | Relatório de testes do ticket |
| 3 | Nota mínima 8/10 na auditoria visual multimodal (focada em motion/layout, ignorando BRAND.md), teto de 2 rodadas de correção cirúrgica (CHANGE ONLY THIS), e entrega do vídeo Remotion renderizado com stems de áudio WAV 48kHz separados. | Critério de sucesso acordado na entrevista | A definir na SPEC como `AC-XX` binário |

---

## 6. Handoff de Governança
* **Próximo Documento Mandatório:** [`docs/specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md`](../specs/2026-11-30_SPEC_RECRIAR_O_ESTILO_DE_QUALQUER_M.md)
* **Gate de Transição:** Este Intent só é considerado aprovado após a validação humana explícita (*Gate Humano*) no chat e com confiança da entrevista ≥ 95%, antes de qualquer linha de especificação ser redigida.

---

🛑 **STOP-GATE 01 DE AUDITORIA HUMANA:**  
*A intenção consolidada com 10% de certeza factual atende à sua expectativa?*  
*Somente após a aprovação explícita do usuário, deve-se gerar a SPEC (`TEMPLATE_SPEC.md`).*
