---
name: video
description: Orquestrador e roteador unificado de vídeo (aciona brain recommend e encaminha para qualquer processo video-*).
---

Execute o roteador unificado `legoloop-video` carregando a skill `legoloop-video` (`call_skill` em `legoloop-video`).

Argumentos recebidos: $ARGUMENTS

Passos obrigatórios:
1. Rode `legoloop video --q "$ARGUMENTS" --json` (e `python tools/brain_rag.py recommend --q "$ARGUMENTS"` se `tools/brain_rag.py` existir no workspace) para ranquear todos os processos de vídeo indexados.
2. Mostre a recomendação principal (`legoloop-video-estudio` ou outro processo compatível do catálogo completo) e as rotas alternativas ranqueadas.
3. Ao seguir para o processo selecionado (como `/video-estudio`), repasse todos os parâmetros informados (`--tema`, `--canal`, `--estilo`, `--template`, `--formato`, `--duracao`, `--elenco`, `--legendas`, `--voz`, `--motor`, `--creditos`), mantendo pergunta interativa para os omitidos.
