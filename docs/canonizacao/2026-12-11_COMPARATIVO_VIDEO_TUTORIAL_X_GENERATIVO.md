# Comparativo: sessão bffa61c0 (vídeo tutorial) x sessão 1fb3d4ff (vídeo generativo)

## Veredito
Os dois assuntos NÃO concordam. São dois processos distintos.
A sessão bffa61c0 é sobre o Studio Mapas. O tema vídeo aparece no meio dela, como `legoloop-video-tutorial`.
PDF: o dossiê de 2026-12-11 do video-tutorial, em `docs/reports/`.
DAG proposto: o arquivo PROPOSTA_DAG de 2026-12-11 do video-tutorial, em `docs/dags/` (17 nós, status "proposta, aguarda legoloop fabricar").
O diretório `processos/legoloop-video-tutorial` NÃO existe. Nada foi fabricado.

## O que muda
| Ponto | video-tutorial (bffa61c0) | video-generativo (1fb3d4ff) |
|---|---|---|
| Objetivo | Tutorial e showroom de um app real da Consórcio/Conexão | Qualquer vídeo (animação, cinema) por contrato IR |
| Gera pixels com IA? | Não. Nenhum modelo de vídeo generativo | Sim, via Muse, Flow ou Vids; local só para motion |
| Imagem | Gravação real do app (Playwright) dentro de mockup (`DeviceMockups.tsx`) | Folha de modelo, keyframes, cenas geradas |
| Voz | Edge-TTS PT-BR com timestamps | Kokoro, Gemini TTS, lip-sync nativo |
| Estrutura | 17 nós lineares com 4 portas humanas | 8 clusters (0 a 7) com líderes e especialistas |
| Entrega | Vitrine Netflix (`tutorial.py`) e zip Swarm no Launcher | Master `.mp4` |
| Agnóstico | Não, é específico de app | Sim, backend trocável por IR |

## O que não muda (reuso)
Roteiro, voz, render, QA de duração/áudio e distribuição existem nos dois.
Os dois podem reaproveitar os processos `legoloop-video-roteiro-*`, `legoloop-video-render-*`, `legoloop-video-distribuicao-*` e `legoloop-video-explicativo`.
O tutorial usa o `legoloop-video-explicativo` no nó n07a (Showroom).
Os dois terminam em QC local com `ffmpeg` e `ffprobe`.

## Decisão
São dois processos. Não fundir.
Novo nome no checklist: `legoloop-video-tutorial` (nº 10).
O `legoloop-video-generativo` (nº 8) segue como está.
