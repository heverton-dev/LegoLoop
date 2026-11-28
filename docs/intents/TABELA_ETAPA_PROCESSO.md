# Tabela Etapa -> Processo (14 Processos)

Data: 2026-11-28. Fonte: docs/intents/2026-11-24_MAPA_MACRO_VIDEO_DIORAMA.md (seção 3) e docs/manuals/2026-11-26_MANUAL_VIDEO_ANIMADO.md. Estado: PROPOSTA, aguardando aprovação do usuário. Todo Processo tem pré-voo próprio.

| # | Processo | Etapa | Entrada | Saída | Stop-Gate |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | legoloop-video-roteiro-entrevista | 0 | ideia e nicho do usuário; vídeo de referência opcional | `projeto.json`, `marca.json` | aprovação da configuração |
| 2 | legoloop-video-roteiro-descoberta | 1 | `projeto.json`, `acervo/temas.json`, `aprendizado.md` | pauta escolhida | escolha da pauta |
| 3 | legoloop-video-roteiro-redacao | 2 | pauta, `projeto.json`, `marca.json` | `script.json`, `plano.md` | aprovação do roteiro |
| 4 | legoloop-video-ativos-elenco | 3 | `script.json`, `marca.json` | `sprites/*.json` | aprovação do elenco |
| 5 | legoloop-video-ativos-cenarios | 4 | `script.json`, elenco, modo do `projeto.json` | cenários e objetos | aprovação dos quadros-teste |
| 6 | legoloop-video-ativos-storyboard | 5 | `script.json`, sprites, cenários | `cenas.json` | aprovação do storyboard |
| 7 | legoloop-video-render-voz | 6 | `script.json`, `pronuncia.json`, voz da marca | `audio/voice.wav`, `timings.json` | NOVO: aprovação do áudio |
| 8 | legoloop-video-render-timeline | 7 | `cenas.json`, `timings.json`, sprites | `timeline.json` | aprovação da cena de 10 s |
| 9 | legoloop-video-render-mix | 8 | `timeline.json`, voz | `renders/vN.mp4`, `legenda.srt` | NOVO: aprovação do vídeo renderizado |
| 10 | legoloop-video-render-cortes | 8b | `timeline.json`, voz | `renders/shorts/` (9:16, 15 a 59 s) | aprovação dos cortes |
| 11 | legoloop-video-distribuicao-revisao | 9 | `renders/`, `script.json` | `review/vN_parecer.json` | aprovação humana final (parecer ENVIAR) |
| 12 | legoloop-video-distribuicao-vitrine | 10 | render aprovado | títulos e capas dos vídeos (o kit de canal sai para o Macroprocesso de canal, ver BACKLOG_MACRO_CANAL.md) | aprovação da vitrine |
| 13 | legoloop-video-distribuicao-agenda | 11 e 11b | vitrine aprovada, `acervo/acervo.json` | agendamento Postiz (privado por padrão) | trava dupla para público (`--confirmo-publico`) |
| 14 | legoloop-video-distribuicao-aprendizado | 12 e 13 | comentários coletados | rascunhos de resposta, `aprendizado.md` | aprovação antes de resposta pública |
