---
name: muse-video-pipeline
description: >-
  Use when producing consistent multi-scene animated videos via Muse MCP and FFmpeg
  with character continuity across cuts, single-speaker lip-sync per clip, 5-point
  visual quality control, and silence-trimmed frame-chained assembly.
---

# Muse Video Pipeline (Agnóstico e Contínuo)

Produz vídeos animados em qualquer formato, duração e elenco mantendo consistência
visual entre cenas por contratos IR, folha de modelo fixa e cadeia contínua frame a frame.

## 1. Preparação e Sessão Muse MCP

1. Confirme `muse_status` (`loggedIn: true`, `composerReady: true`). Se a sessão cair com
   o Chrome aberto em `127.0.0.1:9222`, chame `muse_close`, depois `muse_chats` e `muse_status`.
2. Defina o contrato de história com **1 falante por clipe de 10s** (`AC-VID-006`) e ação/fala
   iniciando entre `0.3s` e `1.0s` para evitar pausas mortas.
3. Gere a folha de modelo de personagens em fundo neutro e o quadro inicial na resolução
   exata alvo (ex.: `704x1248` para `9:16`), sem texto na imagem.

## 2. Geração Encadeada de Cenas (Cluster de Produção)

1. Anexe os arquivos **sempre na ordem**: `[quadro_saida_anterior.png, folha_modelo.png]`.
2. Use `timeout_sec: 150` (mínimo) no `muse_chat`.
3. Inicie o prompt obrigatoriamente com:
   `"Anime EXATAMENTE a imagem anexa (anexo 1)... começando exatamente do frame 0 idêntico ao anexo 1 (zero salto inicial), usando o anexo 2 como folha de modelo fixa."`
4. Inclua no prompt:
   * Postura e anatomia fixas (ex.: 4 patas, sem rugas extras, pelagem/acessórios exatos).
   * Cor iluminada de detalhes sensíveis (focinho, olhos, manchas unilaterais).
   * Ordem explícita ao personagem não-falante: `"BOCA ESTRITAMENTE FECHADA EM SILÊNCIO durante os 10 segundos inteiros."`
   * Fala curta e nominal no idioma alvo concentrada entre `0.4s` e `6.5s`.

## 3. Auditoria de 5 Pontos (`qc_5pontos.py`)

Após baixar cada clipe via `muse_media_full(..., last_frame: true)`:
1. Execute `python .agents/skills/muse-video-pipeline/scripts/qc_5pontos.py <video.mp4> <anexo1.png> <prefixo> <qc.json>`.
2. Exija resolução igual à do `<anexo1.png>`, `has_audio: true` e `ssim_start >= 0.85` (se `ssim_00_02 < 0.85`, valide visualmente se houve movimento intencional rápido ou salto de cor).
3. Inspecione visualmente os 5 pontos (`0.0s`, `0.2s`, `0.5s`, `5.0s`, `9.8s`): reprove qualquer mutação tardia, perda de acessório, inversão de mancha ou movimento labial no personagem silencioso.
4. Detecte silêncios (`ffmpeg silencedetect`) e extraia o frame de saída ativa (`exit_frame(N)`) **após o fim da fala e com olhos abertos** para servir de `anexo 1` da cena `N+1`.

## 4. Montagem Contínua (`montar_cadeia.py`)

1. Monte um JSON de segmentos `[{"clip": "...", "start": ..., "end": ...}]` onde `C1` remove apenas silêncio inicial opcional e termina exatamente em `exit_frame(1)` (`end + 1 frame`), e todas as cenas `C2..CN` usam **`start = 0.0`** até seu `exit_frame(i)`.
2. Execute `python .agents/skills/muse-video-pipeline/scripts/montar_cadeia.py <segments.json> <out.mp4> <master.json>` (concatenação de vídeo sem `xfade` + `afade 30ms` no áudio + normalização EBU R128).
3. Valide `sync_delta_sec < 0.1` e extraia pares visuais nas emendas do MP4 final para comprovar continuidade.

Consulte [references/anticorpos-video.md](./references/anticorpos-video.md) para detalhes de recuperação de falhas.
