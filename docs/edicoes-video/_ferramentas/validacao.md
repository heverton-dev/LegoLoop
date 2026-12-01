# Validação de Ferramentas — legoloop-filmaker

Registrado na primeira execução real (Fase 6 — `2026-11-30_Studio_Terminal`):

- **Estado (`ver.py`):** validado em 2026-11-30 (escrita atômica em `_AGENTS/projeto.json`).
- **Narração (`narrar_edgetts.py`):** validado em 2026-11-30 (`pt-BR-ThalitaMultilingualNeural`, 82,66s, WAV 48 kHz `-14 LUFS`).
- **Transcrição (`transcrever_whisperx.py`):** validado em 2026-11-30 (`CUDA: True`, RTX 3050 6GB, `medium float16`, 191 palavras alinhadas).
- **Captura de App (`capturar_app.py`):** validado em 2026-11-30 (Playwright 1920x1080 modo Light, 4 telas reais do Studio Terminal).
- **Remotion (`_ferramentas/remotion/`):** validado em 2026-11-30 (`StudioAppsBlockIntro` 54 frames 1920x1080 H.264 renderizado em ~3s -> `teste_vinheta_v01.mp4`, 103.8 kB).
- **Cortes (`ajustar_bordas.py`, `render_corte.py`):** criados e validados em 2026-12-01 (`2026-12-01_Studio_Ponto`): 19 segmentos, 89,50s -> 85,03s, pausas medidas de 0,2s e 0,35s no MP4, H.264 + AAC 48 kHz, aprovado no VLC pelo usuário.
- **Render (`render_final.py`, `gerar_srt_roteiro.py`, `mixar_sfx.py`):** criados e validados em 2026-12-01 (`2026-12-01_Studio_Ponto`): rascunho 720p com 86,83 s, `-14,0 LUFS`, pico `-3,0 dBFS`; `.srt` do texto do roteiro com 23 legendas; `gerar_thumbnail.py` agora recebe app, categoria, subtítulo, pílulas, URL e ícone (rodar com o Python do sistema, que tem Playwright).
