---
schema: anticorpos.v1
processo: legoloop-dossie-pdf
total_anticorpos: 1
globais: 0
dominio: 1
regras_inviolaveis:
  - pacote: "legoloop-dossie-pdf"
    antidoto: "AC-DOSSIE-001 (alta): toda DAG entregue ao gerar_dossie.py deve declarar `clusters` (lista com id, role, leader, spec..."
---

# 🛡️ Banco de Anticorpos — legoloop-dossie-pdf

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (1)

### `legoloop-dossie-pdf`
- **Antídoto:** AC-DOSSIE-001 (alta): toda DAG entregue ao gerar_dossie.py deve declarar `clusters` (lista com id, role, leader, specialists) na raiz e `required` (lista de campos obrigatorios) em cada contrato de `ir.contract_registry`.
- **Erro Evitado:** Uso apenas de `invariants` nos contratos e omissao da lista `clusters` na raiz gerou tabela de contratos com 0 campos obrigatorios e ocultou a secao de clusters.
- **Causa Raiz:** Uso apenas de `invariants` nos contratos e omissao da lista `clusters` na raiz gerou tabela de contratos com 0 campos obrigatorios e ocultou a secao de clusters.
- **Assinatura:** `sha256:250e45a10a3343efeaca9b3d15938584ca8e13fd756b5fb3a9a0e6467e16969f`

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._

