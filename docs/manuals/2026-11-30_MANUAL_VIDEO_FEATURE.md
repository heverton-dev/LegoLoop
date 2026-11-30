# Manual Operacional — `legoloop-video-feature`

Data: 2026-11-30. Versão: 1.0.0.

## 1. Finalidade

Operar o Processo `legoloop-video-feature` para fabricar vídeos curtos verticais nativos `9:16` (`1080x1920`, `30 fps`, `15s` a `30s`) focados em demonstrar uma funcionalidade individual de aplicação para Instagram Reels, TikTok, YouTube Shorts e WhatsApp Stories.

Referências da cadeia amarrada:
- INTENT: `docs/intents/2026-11-30_INTENT_VIDEO_FEATURE.md`
- SPEC: `docs/specs/2026-11-30_SPEC_VIDEO_FEATURE.md`
- PLAN: `docs/plans/2026-11-30_PLAN_VIDEO_FEATURE.md`
- ROUTE: `docs/routes/2026-11-30_ROUTE_VIDEO_FEATURE.json`

## 2. Metodologia em 3 Nós Canônicos

1. **`n01_captura_mobile`:** captura os estados antes e depois da funcionalidade em viewport mobile nativa `390x844` com `deviceScaleFactor: 2` (`780x1688` pixels) e valida com `ValidateMobilePNG`.
2. **`n02_voz_e_timeline_3atos`:** aplica normalização fonética PT-BR (`NormalizePTBR`), sintetiza os 3 atos (`hook`, `demo`, `cta`) em WAV PCM 16-bit `48000 Hz` e constrói `timeline_sincronizada.json` dentro da janela obrigatória de `15.0s` a `30.0s`.
3. **`n03_render_mux_probe_9x16`:** renderiza a composição `VideoFeature9x16` em Remotion (`--crf=14`), executa mux com ducking em FFmpeg (`-c:v copy`), confere `1080x1920 @ 30fps` via `ffprobe` e emite `FEATURE_RECEIPT.json`.

## 3. Comando CLI

```bash
legoloop video-feature --spec <MANIFESTO.json> [--raiz DIR] [--public DIR] [--remotion DIR] [--json]
```

## 4. Zonas Seguras Obrigatórias (9:16)

Todo componente respeita `ValidateSafeZone`:
- Topo livre: `>= 140px`
- Base livre (legenda/áudio): `>= 220px`
- Direita livre (botões sociais): `>= 110px`
- Esquerda livre: `>= 48px`
