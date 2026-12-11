# Anticorpos de Vídeo IA e Recuperação Muse MCP (`AC-VID-001` a `AC-VID-012`)

## 1. Anticorpos de Consistência Visual e Áudio

| Código | Regra | Motivo / Falha Evitada |
| :--- | :--- | :--- |
| `AC-VID-001` | Folha de modelo em fundo neutro na proporção nativa do vídeo (`704x1248` em `9:16`), sem texto ou tarjas externas | Impede distorção de escala, *letterbox* e artefatos de texto |
| `AC-VID-002` | Só usar corte de plano se houver mudança real de escala; preferir `AC-VID-012` para continuidade | Evita teletransporte de cenário e mudança abrupta de pose |
| `AC-VID-003` | Auditar folha de 5 pontos (`0.0s`, `0.2s`, `0.5s`, `meio`, `fim-0.2s`) antes de avançar para a próxima cena | Detecta mutação tardia antes de propagar erro em cadeia |
| `AC-VID-004` | Falas nominais curtas no idioma solicitado em cada clipe | Garante ritmo oral natural e evita falas genéricas |
| `AC-VID-006` | Máximo de **1 falante por cena de 10s**, com ordem explícita de boca fechada em silêncio ao outro personagem | Elimina vazamento de *lip-sync* para o personagem silencioso |
| `AC-VID-007` | Anatomia e postura explícitas o tempo todo (ex.: quatro patas no chão) | Evita postura bípede/humanoide improvisada |
| `AC-VID-008` | Hard gate: resolução idêntica à do `anexo 1`, áudio presente e `ssim_start >= 0.85` (`ssim_00_02 >= 0.85` salvo movimento rápido validado) | Bloqueia fallback text-to-video (`720x1280`) e salto de cor inicial |
| `AC-VID-010` | Tolerância zero para perda de coleira/acessório, manchas novas ou achatamento facial | Mantém identidade fixa ao longo de todo o vídeo |
| `AC-VID-011` | Anti-drift `5s–10s`: evitar movimentos bruscos na sombra; explicitar rosto liso, cor iluminada de focinho e pelagem curta lisa | Impede escurecimento tardio do focinho, rugas extras e deriva de raça |
| `AC-VID-012` | Cadeia contínua frame a frame: extrair `exit_frame(N)` com olhos abertos após a fala, gerar `N+1` a partir dele (`start=0.0`) e montar via `concat` sem `xfade` visual | Elimina cortes abruptos e pausas longas sem fala |
| `AC-VID-013` | Anti-drift `1.5s–5.0s` de escala/raça: travar âncora espacial (*"topo da cabeça abaixo da coleira do maior"*) e cor uniforme no prompt; auditar `7` pontos (`0.0s`, `0.2s`, `1.5s`, `3.5s`, `5.0s`, `7.5s`, `9.8s`) | Impede que personagem menor dobre de tamanho ou mude de raça/cor após `0.5s` |

## 2. Recuperação de Sessão Muse CDP (`127.0.0.1:9222`)

1. Se `muse_status` ou `muse_chat` falhar por sessão não autenticada enquanto o navegador Chrome do usuário já está aberto e logado na porta `127.0.0.1:9222`:
   * Não chame `muse_login` sobre perfil vazio.
   * Execute `muse_close` para limpar o handle travado.
   * Execute `muse_chats` e depois `muse_status` para reanexar à aba já logada.
2. Em `muse_chat`, se o prompt começar com `"Refaça o vídeo..."`, o modelo costuma ignorar a âncora visual; reescreva iniciando sempre com `"Anime EXATAMENTE a imagem anexa (anexo 1)..."`.
