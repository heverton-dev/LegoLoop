---
name: legoloop-video-feature
description: Use quando precisar produzir vídeos curtos verticais nativos 9:16 (1080x1920, 15 a 30 segundos) focados em demonstrar uma funcionalidade individual de aplicação para Reels, TikTok, Shorts e Stories, usando 3 atos (Gancho, Tela Mobile 390x844 e CTA), narração neural PT-BR 48 kHz e mixagem FFmpeg com ducking. NÃO use para vídeos institucionais panorâmicos 16:9 (use legoloop-video-explicativo).
compatibility: Windows/Linux, PowerShell 5.1+, Go 1.22+, Node.js, FFmpeg, Edge-TTS, Chromium
allowed-tools: read_file write_file edit_file run_command
consumes: Artifact:FeatureSpecJSON
produces: Artifact:FeatureVideoMP4
artifact: docs/video-feature/${TEMA}/scratch/out/${DATA}_RECEIPT_${TEMA}.json
gate: file_exists('docs/video-feature/${TEMA}/scratch/out/${DATA}_RECEIPT_${TEMA}.json')
suggested_model: sonnet
metadata:
  version: "1.0.0"
  tier: "ouro"
  category: "midia"
---

# legoloop-video-feature — Processo Vertical 9:16 de Funcionalidades Individuais

## 1. Finalidade, Nós do DAG e Arquitetura em 3 Atos

Este Processo encadeia 3 Nós determinísticos (`n01_captura_mobile`, `n02_voz_e_timeline_3atos` e `n03_render_mux_probe_9x16`) para gerar pílulas verticais nativas `1080x1920` (`30 fps`, `15s` a `30s`) dedicadas a demonstrar uma única funcionalidade cirúrgica sem espremer telas de computador:

1. **`n01_captura_mobile` + Ato 1 (`hook` — `FeatureHookIntro`):** captura estados mobile em `390x844 @2x` (`780x1688`) e abre com gancho direto sobre a dor do usuário (3 a 5 segundos) dentro da Safe Zone de Reels.
2. **`n02_voz_e_timeline_3atos` + Ato 2 (`demo` — `FeatureMobileShowcase`):** normaliza fonética PT-BR, gera voz 48 kHz, deriva timeline exata em 30 fps e exibe chassi mobile proporcional com indicador tátil circular e transição real antes/depois do toque (10 a 15 segundos).
3. **`n03_render_mux_probe_9x16` + Ato 3 (`cta` — `FeatureOutroCta`):** renderiza `VideoFeature9x16` em Remotion (`--crf=14`), aplica mux com ducking FFmpeg (`-c:v copy`), fecha com assinatura Atelier e valida o MP4 via `ffprobe`.

## 2. Execução pela CLI

```bash
legoloop video-feature --spec docs/video-feature/<app>/<feature>/scratch/manifesto.json --json
```

## 3. Regras Inegociáveis

1. **NUNCA** utilize capturas horizontais `1920x1080` neste Processo; capture sempre em viewport mobile `390x844` (`ValidateMobilePNG` bloqueia formatos desktop).
2. **NUNCA** posicione textos ou botões fora da Safe Zone vertical (`top >= 140px`, `bottom >= 220px`, `right >= 110px`, `left >= 48px`).
3. **NUNCA** grave vídeos ou áudios fora de `docs/video-feature/<slug>/<feature>/scratch/`.

## 4. Validação

```bash
legoloop validate processos/legoloop-video-feature
```
