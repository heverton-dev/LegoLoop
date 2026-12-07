---
schema: anticorpos.v1
processo: legoloop-cadeia-fabricacao
total_anticorpos: 1
globais: 0
dominio: 1
regras_inviolaveis:
  - pacote: "internal/studiodoc"
    antidoto: "Garantir profundidade de subprocessos abaixo de MaxSubprocessoDepth e zero ciclos transitivos."
---

# Banco de Anticorpos — legoloop-cadeia-fabricacao

## Regras de Domínio (1)

### `internal/studiodoc`
- **Antídoto:** Garantir profundidade de subprocessos abaixo de MaxSubprocessoDepth e zero ciclos transitivos.
- **Erro Evitado:** Cadeia de fabricação iniciada sem ciclo prévio ou acima da profundidade permitida.
- **Causa Raiz:** Composição de hiperprocesso sem validação recursiva de subprocessos e contratos de saída.
