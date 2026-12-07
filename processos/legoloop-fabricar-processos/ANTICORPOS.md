---
schema: anticorpos.v1
processo: legoloop-fabricar-processos
total_anticorpos: 1
globais: 0
dominio: 1
regras_inviolaveis:
  - pacote: "internal/dag"
    antidoto: "Validar encadeamento sequencial de fabricação de Processo, canonização e auditoria de Processos sem ciclos."
---

# Banco de Anticorpos — legoloop-fabricar-processos

## Regras de Domínio (1)

### `internal/dag`
- **Antídoto:** Validar encadeamento sequencial de fabricação de Processo, canonização e auditoria de Processos sem ciclos.
- **Erro Evitado:** Processo novo entregue no cofre sem canonização nem auditoria de Processos.
- **Causa Raiz:** Execução de `legoloop-fabricar` encerrada antes da padronização e auditoria.
