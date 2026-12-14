---
schema: anticorpos.v1
processo: legoloop-dossie-pdf
total_anticorpos: 2
globais: 0
dominio: 2
regras_inviolaveis:
  - pacote: "legoloop-dossie-pdf"
    antidoto: "AC-DOSSIE-001 (alta): toda DAG entregue ao gerar_dossie.py deve declarar `clusters` (lista com id, role, leader, spec..."
  - pacote: "legoloop-dossie-pdf"
    antidoto: "AC-DOSSIE-002 (critica): nunca gerar prosa.json ou PDF de dossie por script ad-hoc; sempre usar gerar_prosa_base.py, completar_prosa.py, gerar_dossie.py e validar com verificar_dossie.py (exit 0)."
---

# 🛡️ Banco de Anticorpos — legoloop-dossie-pdf

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (2)

### `legoloop-dossie-pdf`
- **Antídoto:** AC-DOSSIE-001 (alta): toda DAG entregue ao gerar_dossie.py deve declarar `clusters` (lista com id, role, leader, specialists) na raiz e `required` (lista de campos obrigatorios) em cada contrato de `ir.contract_registry`.
- **Erro Evitado:** Uso apenas de `invariants` nos contratos e omissao da lista `clusters` na raiz gerou tabela de contratos com 0 campos obrigatorios e ocultou a secao de clusters.
- **Causa Raiz:** Uso apenas de `invariants` nos contratos e omissao da lista `clusters` na raiz gerou tabela de contratos com 0 campos obrigatorios e ocultou a secao de clusters.
- **Assinatura:** `sha256:250e45a10a3343efeaca9b3d15938584ca8e13fd756b5fb3a9a0e6467e16969f`

### `legoloop-dossie-pdf` (AC-DOSSIE-002)
- **Antídoto:** AC-DOSSIE-002 (critica): nunca gerar prosa.json ou PDF de dossie por script ad-hoc; sempre usar `gerar_prosa_base.py`, `completar_prosa.py`, `gerar_dossie.py` e validar com `verificar_dossie.py` (exit 0).
- **Erro Evitado:** Sessao `9c6c9b7b-e19f-45ea-a48f-09999216066d` gerou `2026-12-13_DOSSIE_showcase-landing.pdf` (58 KB, fora do padrao) e `PROSA` invalido via script Playwright ad-hoc, pulando `gerar_dossie.py` e `verificar_dossie.py`.
- **Causa Raiz:** Agente ignorou os scripts oficiais de `skills/legoloop-dossie-pdf/scripts/` e nao executou `verificar_dossie.py` antes do fechamento.
- **Assinatura:** `sha256:ac0d0551e0029c6c9b7be19f45eaa48f09999216066d00000000000000000002`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

