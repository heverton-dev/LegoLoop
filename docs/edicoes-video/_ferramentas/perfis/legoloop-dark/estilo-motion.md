# Estilo de Motion — legoloop-dark

Origem: biblioteca `docs/motion-style/library/` (34 cenas Remotion TSX) e entrevista em 2026-11-30. Tendência, não regra.

## §1 Velocidade e duração
- Entradas de elementos: ~12 a 18 frames em 30fps (~0,4s a 0,6s), resposta rápida e firme (padrão inicial, refinar com referências).
- Saídas de elementos: mais curtas que as entradas (~8 a 12 frames em 30fps).
- Permanência de cards/rótulos: tempo suficiente para leitura confortável, ancorado nas palavras do WhisperX.

## §2 Curvas e overshoot
- Preferência por curvas `expo.out` / `power3.out` em entradas e `power2.in` em saídas (padrão editorial dark).
- Overshoot discreto (1% a 3% em spring do Remotion) apenas em selos, badges e chamadas de atenção.

## §3 Movimento secundário e cena
- Micro-movimento contínuo no fundo (`BackgroundFX.tsx`) para evitar tela morta em vídeos narrados.
- Em capturas de tela de aplicativos, preferir sobreposições transparentes (setas, caixas de destaque, legendas curtas) em vez de cobrir o app inteiro.

## §4 Densidade por trecho
- Gancho (primeiros 20–30s): densidade alta, ritmo ágil, abertura com cena forte (`FeatureHookIntro`, `AtelierTitleIntroScene` ou `KineticGlowTypo`).
- Corpo (tutoriais/explicações): densidade moderada e funcional — só anima o que esclarece o passo ou evita monotonia.
- Fechamento: cena limpa de CTA (`FeatureOutroCta` ou `OutroLogoScene`).
- Cortes 9:16 (até 60s): densidade alta do início ao fim, textos maiores na zona segura central.
