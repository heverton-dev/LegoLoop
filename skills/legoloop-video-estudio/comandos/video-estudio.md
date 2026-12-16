---
name: video-estudio
description: Atalho curto de /legoloop-video-estudio com todos os parâmetros opcionais e fallback interativo.
---

Execute o processo `legoloop-video-estudio` carregando a skill `legoloop-video-estudio` (`call_skill` em `legoloop-video-estudio`) e repassando todos os argumentos recebidos via CLI (`legoloop video-estudio`).

Argumentos recebidos: $ARGUMENTS

Parâmetros aceitos:
- `--tema` · `--canal` · `--estilo` · `--template` · `--formato` · `--duracao` · `--elenco` · `--legendas` · `--voz` · `--motor` · `--creditos`

Regra de padrão:
- Aplique os parâmetros fornecidos em `$ARGUMENTS`.
- Mantenha a pergunta interativa do Passo 1 (Kickoff) para qualquer parâmetro omitido.
