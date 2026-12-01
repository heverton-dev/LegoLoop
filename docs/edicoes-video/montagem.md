# Montagem do fluxo de edição

Fase atual: 7 (Concluída — fluxo `/legoloop-filmaker` em operação) · Atualizado em 2026-12-01

## Ambiente
- Sistema: Windows NT 10.0.26200.0 · Python: 3.14.7 · FFmpeg: 7.1 · Node.js: v26.7.0 (npx 12.0.2) · Git: 2.52.0 · GPU: NVIDIA GeForce RTX 3050 6GB Laptop GPU
- Player de revisão: VLC Media Player (`C:\Program Files\VideoLAN\VLC\vlc.exe`) + Remotion Studio (`npx remotion studio`, gratuito no navegador)
- Motion verificado: `hyperframes` instalado em `C:\Users\trcnologia\.bun\bin\hyperframes.exe`; `remotion` ausente do PATH (usar projeto Remotion via Node/npx); biblioteca TSX existente em `docs/motion-style/library/` (34 cenas + `catalog.json` + `theme.tsx`) e marcas em `docs/motion-style/brands/`
- Som verificado: Google Flow Music instalado como PWA do Chrome (`Profile 2`, app-id `jbeomfneciljmajboijhomjjmhjhpejp`); sem MCP dedicado no cofre — integração via Chrome CDP (porta 9222) e mapeamento REA (`aidd-rea`) quando necessário
- Pacotes Python verificados: ambiente dedicado `docs/edicoes-video/_ferramentas/.venv/Scripts/python.exe` (Python 3.12.14) com `torch==2.8.0+cu126` (`CUDA: True`, NVIDIA GeForce RTX 3050 6GB), `torchaudio==2.8.0+cu126`, `whisperx==3.8.6` e `edge-tts==7.4.2`
- Instalado nesta montagem: `.venv` Python 3.12.14 + PyTorch 2.8.0 CUDA 12.6 + WhisperX 3.8.6 + Edge-TTS 7.4.2 em `docs/edicoes-video/_ferramentas/.venv`

## Decisões
- Revisão: vídeo pronto (Caminho C — preview interativo gratuito no Remotion Studio + render MP4 assistido no VLC, ajustes via chat)
- Tipo e formato: canal dark (tutoriais com gravação de tela, explicações de métodos, tutoriais de aplicativos próprios, vídeo narrado com roteiro em texto + narração Edge-TTS Thalita/Antonio/Francisca + alinhamento WhisperX, reels/cortes, podcast); formatos 16:9 (3–10 min) e cortes 9:16 (até 60s dos vídeos longos); 720p a 1080p; 30 a 60 fps reais do material
- Pastas: repositório universal `C:\Users\trcnologia\Desktop\LegoLoop\docs\edicoes-video\`; ferramentas em `docs/edicoes-video\_ferramentas\` (scripts, perfil, sons) e `docs/edicoes-video\montagem.md`; cada vídeo em `docs/edicoes-video\<AAAA-MM-DD_Nome>\` com `Brutos/`, `Assets/`, `Docs/`, `Renders/` e `_AGENTS/`
- Transcrição: WhisperX local na GPU RTX 3050 (tempo por palavra preciso, gratuito e privado) + Edge-TTS para narração
- Notas faladas: `[NOTA: ...]` em roteiros narrados e `"nota de edição" ... "fim da nota"` em gravações com voz real
- Cortes: ritmo dinâmico (pausas curtas), corte automático de hesitações, na dúvida preservar o trecho com marcação; roteiro usado para reconhecer takes e grafia
- Animação: Remotion (preferência do usuário) reutilizando e expandindo a biblioteca TSX em `docs/motion-style/library/` (34 cenas + `catalog.json`); motion forte no gancho e moderado no corpo, tela cheia e sobreposições transparentes (`hyperframes` disponível como alternativa secundária)
- Câmera: zoom dinâmico em elementos da tela/apps, Ken Burns suave em imagens, movimentos casados após as animações prontas, e YuNet só quando houver apresentador/podcast
- Som: SFX em camadas + trilhas geradas via Google Flow Music (PWA Chrome conectado por CDP porta 9222, mapeado via `aidd-rea` se necessário) salvos na biblioteca local `docs/edicoes-video\_ferramentas\sons\`
- Revisões: roteiro e mapa de motion aprovados no chat; preview interativo no Remotion Studio (gratuito) e revisão do MP4 no VLC após cortes, câmera e render
- Nomes: prefixo `legoloop-filmaker-` e skill mestra `/legoloop-filmaker` (canonizável no padrão 5 de 5 do LegoLoop)

## Perfil
- `legoloop-dark` criado em `docs/edicoes-video/_ferramentas/perfis/legoloop-dark/` (`identidade.md`, `estilo-motion.md`, `estilo-camera.md`, `estilo-cortes.md`, `estilo-som.md`, `catalogo.md`), com troca multi-marca via `docs/motion-style/brands/` (`legoloop-amber`, `legoloop-esmeralda`, `studio-bi`, `studio-racha`). Referências em vídeo podem ser adicionadas depois em `referencias/` para refinar curvas e ritmo.

## Fluxo aprovado
Skill mestra: `/legoloop-filmaker` · Regras comuns: `skills/legoloop-filmaker/regras-comuns.md` · Prefixo: `legoloop-filmaker-`

1. `iniciar` — abre pasta do vídeo (`_AGENTS/`), briefing, marca (`brands/`) e formato (16:9 ou 9:16).
2. `roteiro` — escreve/revisa roteiro em texto e gera narração Edge-TTS (Thalita, Antonio ou Francisca) para vídeos narrados.
3. `preparar` — inventaria mídia, sincroniza áudio/vídeo, roda WhisperX (tempo por palavra na RTX 3050) e extrai notas de edição.
4. `cortes` — seleciona takes, remove hesitações/pausas longas e entrega o corte base para revisão.
5. `motion-mapa` — planeja cenas Remotion (`docs/motion-style/library/`) e câmera em volta delas, sem renderizar ainda.
6. `assets` — busca ou gera logos, prints de apps, ícones e capturas exigidos pelo mapa.
7. `motion-render` — constrói/expande cenas no Remotion, revisa no Remotion Studio (gratuito) e renderiza as animações.
8. `camera` — aplica zoom dinâmico em tela/apps, Ken Burns e movimentos casados às animações (YuNet em podcast).
9. `sfx` — gera/seleciona SFX e trilhas (Google Flow Music via CDP + `_ferramentas/sons/`) e mixa em camadas.
10. `render` — compõe MP4 final (16:9 e cortes 9:16 até 60s) via FFmpeg para revisão no VLC.

## Skills escritas
- [x] `skills/legoloop-filmaker/regras-comuns.md`
- [x] `skills/legoloop-filmaker/SKILL.md` (skill mestra `/legoloop-filmaker`)
- [x] `skills/legoloop-filmaker-iniciar/SKILL.md`
- [x] `skills/legoloop-filmaker-roteiro/SKILL.md`
- [x] `skills/legoloop-filmaker-preparar/SKILL.md`
- [x] `skills/legoloop-filmaker-cortes/SKILL.md`
- [x] `skills/legoloop-filmaker-motion-mapa/SKILL.md`
- [x] `skills/legoloop-filmaker-assets/SKILL.md`
- [x] `skills/legoloop-filmaker-motion-render/SKILL.md`
- [x] `skills/legoloop-filmaker-camera/SKILL.md`
- [x] `skills/legoloop-filmaker-sfx/SKILL.md`
- [x] `skills/legoloop-filmaker-render/SKILL.md`

## Próximo passo
Montagem concluída! Para editar qualquer vídeo (nos 5 estilos: `explicativo`, `tutorial`, `anatomia`, `caso-de-uso`, `comparativo`), abra o agente na pasta do projeto e digite `/legoloop-filmaker`.
Primeiro vídeo entregue na Fase 6/7: `docs/edicoes-video/2026-11-30_Studio_Terminal/Renders/2026-11-30_Studio_Terminal_16x9_v06.mp4` (+ `.srt` + `thumb_v01.png`).
