# Montagem do fluxo de edição

Fase atual: 2 (Entrevista em andamento — decisões 1 a 8 registradas) · Atualizado em 2026-11-30

## Ambiente
- Sistema: Windows NT 10.0.26200.0 · Python: 3.14.7 · FFmpeg: 7.1 · Node.js: v26.7.0 (npx 12.0.2) · Git: 2.52.0 · GPU: NVIDIA GeForce RTX 3050 6GB Laptop GPU
- Player de revisão: VLC Media Player (`C:\Program Files\VideoLAN\VLC\vlc.exe`)
- Motion verificado: `hyperframes` instalado em `C:\Users\trcnologia\.bun\bin\hyperframes.exe`; `remotion` ausente do PATH (usar projeto Remotion via Node/npx); biblioteca TSX existente em `docs/motion-style/library/` (34 cenas + `catalog.json` + `theme.tsx`) e marcas em `docs/motion-style/brands/`
- Pacotes Python verificados: `edge_tts` (OK), `torch` (OK), `whisperx` (ausente — instalar após Fase 2)
- Instalado nesta montagem: nenhum até o momento

## Decisões
- Revisão: vídeo pronto (Caminho C — render FFmpeg em MP4, revisão no VLC com ajustes via chat)
- Tipo e formato: canal dark (tutoriais com gravação de tela, explicações de métodos, tutoriais de aplicativos próprios, vídeo narrado com roteiro em texto + narração Edge-TTS Thalita/Antonio/Francisca + alinhamento WhisperX, reels/cortes, podcast); formatos 16:9 (3–10 min) e cortes 9:16 (até 60s dos vídeos longos); 720p a 1080p; 30 a 60 fps reais do material
- Pastas: repositório universal `C:\Users\trcnologia\Desktop\LegoLoop\edicoes-video\`; ferramentas em `edicoes-video\_ferramentas\` (scripts, perfil, sons) e `edicoes-video\montagem.md`; cada vídeo em `edicoes-video\<AAAA-MM-DD_Nome>\` com `Brutos/`, `Assets/`, `Docs/`, `Renders/` e `_AGENTS/`
- Transcrição: WhisperX local na GPU RTX 3050 (tempo por palavra preciso, gratuito e privado) + Edge-TTS para narração
- Notas faladas: `[NOTA: ...]` em roteiros narrados e `"nota de edição" ... "fim da nota"` em gravações com voz real
- Cortes: ritmo dinâmico (pausas curtas), corte automático de hesitações, na dúvida preservar o trecho com marcação; roteiro usado para reconhecer takes e grafia
- Animação: Remotion (preferência do usuário) reutilizando e expandindo a biblioteca TSX em `docs/motion-style/library/` (34 cenas + `catalog.json`); motion forte no gancho e moderado no corpo, tela cheia e sobreposições transparentes (`hyperframes` disponível como alternativa secundária)
- Câmera: zoom dinâmico em elementos da tela/apps, Ken Burns suave em imagens, movimentos casados após as animações prontas, e YuNet só quando houver apresentador/podcast
- Som: pendente (decisão 9)
- Revisões: pendente (decisão 10)
- Nomes: pendente (decisão 11)

## Perfil
- Pendente (Fase 3)

## Fluxo aprovado
- Pendente (Fase 4)

## Skills escritas
- Nenhuma ainda (Fase 5)

## Próximo passo
Concluir decisões 6 a 11 da Fase 2 (cortes, animação, câmera, som, revisões e nomes).
