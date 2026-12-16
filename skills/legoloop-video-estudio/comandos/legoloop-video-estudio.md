---
name: legoloop-video-estudio
description: Executa o processo legoloop-video-estudio com parâmetros opcionais (omitidos abrem pergunta interativa).
---

Execute o processo `legoloop-video-estudio` carregando a skill `legoloop-video-estudio` (`call_skill` em `legoloop-video-estudio`) e aplicando os parâmetros recebidos via CLI (`legoloop video-estudio`).

Argumentos recebidos: $ARGUMENTS

Parâmetros aceitos:
- `--tema` · `--canal` · `--estilo` · `--template` · `--formato` · `--duracao` · `--elenco` · `--legendas` · `--voz` · `--motor` · `--creditos`

Regra de padrão:
- Use os valores informados em `$ARGUMENTS`.
- Para todo parâmetro omitido, mantenha a pergunta interativa no Passo 1 (Kickoff).
- Quando `--json` ou `--dry-run` for pedido, valide com `legoloop video-estudio $ARGUMENTS`.
