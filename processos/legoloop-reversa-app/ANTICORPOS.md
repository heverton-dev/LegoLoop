# Anticorpos — legoloop-reversa-app

## AC-REV-01 — Leitura integral obrigatória
Nunca aceitar envelope de evidência com `arquivos_lidos < arquivos_total` ou sem SHA-256 válido de 64 caracteres hexadecimais.

## AC-REV-02 — Zero engenharia reversa preguiçosa
Toda funcionalidade extraída exige `evidence_id` único, `origem_ref` e nível de confiança explícito (`observacao`, `derivacao`, `inferencia` ou `desconhecido`).

## AC-REV-03 — Zero código preguiçoso e quebra de vendor-lock
Todo item migrado ou substituído na matriz de paridade exige `destino_proprietario` sem termos de casca e `prova_teste_ref` real.
