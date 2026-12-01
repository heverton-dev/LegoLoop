# Estilo de Som — legoloop-dark

Origem: entrevista de 2026-11-30 (Google Flow Music + biblioteca local). Tendência, não regra.

## Densidade e papel do som
- Efeitos sonoros pontuais e funcionais: sublinham transições de cena, entradas de cards, cliques em tela e alertas de status, sem poluir a explicação (entrevista 2026-11-30).
- Gancho (0–30s): mais presente; corpo do tutorial: discreto e limpo.

## Biblioteca e geração
- Pasta curada: `docs/edicoes-video/_ferramentas/sons/` organizada por categoria (`whoosh`, `impacto`, `pop`, `clique`, `glitch`, `riser`, `trilhas`).
- Novos SFX e trilhas de fundo podem ser gerados via Google Flow Music (PWA Chrome via CDP porta 9222) e catalogados na pasta local para reuso.

## Níveis de referência (ponto de partida)
- Voz / narração (Edge-TTS ou microfone): alvo `-14 LUFS` (pico máximo `-1 dBTP`).
- SFX pontuais: `-18 dB` a `-12 dB` abaixo da voz, sempre com fade curto (1 frame) nas pontas para evitar estalos.
- Trilha musical de fundo (quando usada): `-24 dB` a `-20 dB` sob a voz (ducking suave durante a fala).
