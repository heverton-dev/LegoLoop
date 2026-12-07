---
schema: anticorpos.v1
processo: legoloop-piece-upgrader
total_anticorpos: 1
globais: 0
dominio: 1
regras_inviolaveis:
  - pacote: "internal/studiodoc"
    antidoto: "Exigir diagnóstico e aprovação mecânica via legoloop upgrade antes de emitir out/upgrade_result.json."
---

# Banco de Anticorpos — legoloop-piece-upgrader

## Regras de Domínio (1)

### `internal/studiodoc`
- **Antídoto:** Exigir diagnóstico e aprovação mecânica via `legoloop upgrade` antes de emitir `out/upgrade_result.json`.
- **Erro Evitado:** Elevação declarada manualmente sem nota mecânica comprovada.
- **Causa Raiz:** Execução direta da skill sem passar pelos portões determinísticos `--diagnose` e `--apply`.
