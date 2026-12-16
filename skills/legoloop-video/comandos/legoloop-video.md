---
name: legoloop-video
description: Forma completa do orquestrador/roteador /video (chama brain recommend sobre todo o catálogo de vídeo).
---

Execute o roteador unificado `legoloop-video` carregando a skill `legoloop-video` (`call_skill` em `legoloop-video`).

Argumentos recebidos: $ARGUMENTS

Passos obrigatórios:
1. Rode `legoloop video --q "$ARGUMENTS" --json` (e `python tools/brain_rag.py recommend --q "$ARGUMENTS"` se `tools/brain_rag.py` existir no workspace).
2. Ranqueie o catálogo completo de processos de vídeo sem teto estático e encaminhe para o processo escolhido preservando todos os parâmetros fornecidos.
