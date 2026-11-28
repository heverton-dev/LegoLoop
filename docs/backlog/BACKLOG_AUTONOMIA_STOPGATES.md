# Backlog: autonomia por graduação de Stop-Gates

Data: 2026-11-28. Origem: ideia do usuário durante a entrevista de "Elevar Etapas a Processos". Status: FUTURO, para lapidar com `legoloop-ciclo`.

## Ideia (palavras do usuário, resumidas)
- Hoje há Stop-Gates humanos e Stop-Gates mecânicos (linters, exit code 0, 1 ou 2).
- Na fase de criação e teste, os Stop-Gates precisam ser humanos: observabilidade, auditoria e prova de que o artefato está correto.
- Depois da lapidação, os Stop-Gates humanos viram Stop-Gates mecânicos, determinísticos e matemáticos.
- Resultado desejado: o usuário invoca o Macroprocesso por qualquer das 3 vias (CLI, agentes, Studio) e ele entrega tudo sozinho.
- Possibilidade: um Processo que faça essa transformação, só para Processo, Etapa ou Macroprocesso com funcionamento comprovado.

## Perguntas para o ciclo
- Critério de graduação: quantas execuções aprovadas por humano, com que métricas, comprovam que o Stop-Gate pode virar mecânico.
- Como cada artefato (voz, vídeo, roteiro) vira verificação matemática (por exemplo, WER, LUFS, ritmo de cortes, schema, artefato de referência aprovado).
- Reversão: o que faz um Stop-Gate graduado voltar a humano (regressão, falha, mudança de contrato).
- Limites: instalação de dependências e publicação externa (`--confirmo-publico`) seguem humanos ou também graduam. Decisão do usuário.
- Registro: a graduação precisa de recibo auditável por Stop-Gate.

## Dependências
- A iniciativa "Elevar Etapas a Processos" entrega os 14 Processos, cada um com entrada, saída e Stop-Gate próprios. Isso dá a unidade de graduação.
