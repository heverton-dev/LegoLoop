---
schema: anticorpos.v1
processo: legoloop-studio-apps-harness
total_anticorpos: 2
globais: 0
dominio: 2
regras_inviolaveis:
  - pacote: "processos/legoloop-studio-apps-harness"
    antidoto: "rodar studio-apps confirmar --modo harness no n00 antes de qualquer outro no; MODO.json de automacao nunca segue neste Processo"
  - pacote: "processos/legoloop-studio-apps-harness"
    antidoto: "manter o discovery em --alvo local e nunca exigir BROWSER_SESSION.json neste Processo"
---

# Banco de Anticorpos: legoloop-studio-apps-harness

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (2)

### `processos/legoloop-studio-apps-harness`
- Rodar `studio-apps confirmar --modo harness` no n00; `MODO.json` de automação nunca segue neste Processo.
- Manter o discovery em `--alvo local` e nunca exigir `BROWSER_SESSION.json` neste Processo.
