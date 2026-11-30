# Capítulo 2 — Arquitetura Meso

O motor reside em `internal/motion` e expõe a costura principal `Engine.Process(ctx, MotionInput) (MotionOutput, error)`:

1. `ParseBrand` e `ParseAndApplyBrand` (`internal/motion/brand.go`): carregam `BRAND.md` e o arquivo de estilo, validando caminhos sem `..`.
2. `BuildScenePlan` e `ValidateReadingTime` (`internal/motion/engine.go`): garantem legibilidade mínima de 0,3 s por palavra e 0,8 s por cena.
3. `GenerateAudioStems` e `ValidateAudioSpec` (`internal/motion/audio.go`): escrevem `music.wav` e `sfx.wav` em PCM 16-bit 48000 Hz com cabeçalho RIFF/WAVE válido.
4. `VisualAuditor` (`internal/motion/engine.go`): avalia fidelidade de movimento e layout até atingir nota ≥ 8,0/10 em no máximo 2 rodadas.
