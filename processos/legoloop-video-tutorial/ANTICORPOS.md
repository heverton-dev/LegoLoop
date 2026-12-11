# Anticorpos — `legoloop-video-tutorial`

- **AC-TUT-001 (Zero credencial em disco):** Nenhum IR guarda senha, token ou chave. O nó `e01_workspace` varre todos os `*.ir.json` e recusa o padrão de segredo.
- **AC-TUT-002 (Contraste AAA calculado):** O texto da marca tem razão de contraste de pelo menos 7:1 contra o fundo, pela fórmula WCAG. O nó `e02_marca` recusa a razão menor.
- **AC-TUT-003 (Função com evidência real):** Cada função descoberta tem rota ou seletor e evidência do DOM, e estimativa de pelo menos 30 s. O nó `e03_funcoes` recusa o que não tem prova.
- **AC-TUT-004 (Imagem real, sem tela fictícia):** A imagem do tutorial é a gravação do app, sem trecho parado de 2 s, e cada ação cai até 250 ms do timestamp da voz. O nó `e07b_captura` mede com ffmpeg `freezedetect`.
- **AC-TUT-005 (Áudio de 48 kHz e 30 s mínimos):** Todo WAV e todo tutorial têm 48 kHz, e cada tutorial de função tem pelo menos 30 s. Os nós `e06_voz` e `e09_qa` medem com ffprobe, sem confiar no valor declarado.
- **AC-TUT-006 (Aprovar antes da vitrine):** Só entra na vitrine o vídeo que o humano aprovou. O nó `e11_vitrine` recusa vídeo não aprovado e vitrine com edição manual.
- **AC-TUT-007 (Zip sem .env nem segredo):** O pacote do Launcher traz `Dockerfile`, `docker-stack.yml`, `.env.example` e `studio-app.json`, e nenhum `.env`. O nó `e12_zip` abre o zip e recusa `.env` e segredo em texto (AC-ZIP-001).
- **AC-TUT-008 (Deploy só no que foi confirmado):** A VPS e o subdomínio vêm da confirmação humana, o hash do zip confere e o recibo tem HTTP 200 no mesmo subdomínio. O nó `e14_publicar` recusa qualquer divergência.
