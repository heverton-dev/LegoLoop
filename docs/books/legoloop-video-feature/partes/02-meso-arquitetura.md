# Parte 2 — Arquitetura Meso: Motor `internal/videofeature` e Biblioteca 9:16

O motor Go valida os contratos de 3 atos, aplica Path Jail via `internal/jail`, normaliza siglas críticas para síntese neural PT-BR limpa, exige capturas mobile `390x844` (`1x` ou `2x`), respeita as zonas seguras de Reels/TikTok/Shorts (`top >= 140`, `bottom >= 220`, `right >= 110`, `left >= 48`) e aciona `FeatureHookIntro`, `FeatureMobileShowcase` e `FeatureOutroCta`.
