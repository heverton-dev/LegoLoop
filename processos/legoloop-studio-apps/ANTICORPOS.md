---
schema: anticorpos.v1
processo: legoloop-studio-apps
total_anticorpos: 2
globais: 0
dominio: 2
regras_inviolaveis:
  - pacote: "processos/legoloop-studio-apps"
    antidoto: "sempre validar BROWSER_SESSION.json antes de acionar studio-discovery ou studio-creator no modo chrome"
  - pacote: "processos/legoloop-studio-apps"
    antidoto: "exigir DISCOVERY_RECEIPT.json aprovado como pre-condicao antes de iniciar studio-creator"
---

# 🛡️ Banco de Anticorpos — legoloop-studio-apps

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (2)

### `processos/legoloop-studio-apps`
- Validar `BROWSER_SESSION.json` na abertura da cadeia antes de qualquer operação no Chrome 9222.
- Nunca iniciar `legoloop-studio-creator` sem `DISCOVERY_RECEIPT.json` aprovado (`codigo_saida: 0`).
