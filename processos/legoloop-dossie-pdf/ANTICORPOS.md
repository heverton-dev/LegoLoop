---
schema: anticorpos.v1
processo: legoloop-dossie-pdf
total_anticorpos: 1
globais: 0
dominio: 1
regras_inviolaveis:
  - AC-DOSSIE-001
---

# 🛡️ Banco de Anticorpos — legoloop-dossie-pdf

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (1)

- **AC-DOSSIE-001** (alta): Toda DAG entregue ao `gerar_dossie.py` deve declarar `clusters` (lista com `id`, `role`, `leader`, `specialists`) na raiz e `required` (lista não-vazia de campos obrigatórios) em cada contrato de `ir.contract_registry`.

## Regras Globais (0)

_Nenhuma regra cadastrada nesta seção._
