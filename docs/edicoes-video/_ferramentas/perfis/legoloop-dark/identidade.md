# Identidade Visual — legoloop-dark

Origem: marcas canônicas em `docs/motion-style/brands/` (aprovado em 2026-11-30). Tendência, não regra.

## Marca padrão (`legoloop-amber`)
- Fundo principal: `#070C18` (`docs/motion-style/brands/legoloop-amber.json`).
- Painel / vidro translúcido: `rgba(15, 23, 42, 0.78)` com borda sutil (`legoloop-amber.json`).
- Texto principal: `#FFFFFF`; texto secundário (muted): `#94A3B8` (`legoloop-amber.json`).
- Acento primário: `#F59E0B`; acento secundário: `#F97316`; status OK: `#22C55E` (`legoloop-amber.json`).
- Tipografia: `Inter, Montserrat, Segoe UI, sans-serif` (títulos bold/extrabold, corpo legível em 720p/1080p).
- Material: dark-mode editorial com superfícies translúcidas (glass/dark panel), cantos suaves e contraste alto.

## Troca de marca por vídeo (multi-marca)
- Cada vídeo pode declarar `marca` no briefing (`legoloop-amber`, `legoloop-esmeralda`, `studio-bi`, `studio-racha` ou novo JSON em `docs/motion-style/brands/`).
- Quando um vídeo apresentar um aplicativo próprio (ex.: Studio BI, Studio Racha), carregar o JSON correspondente em `docs/motion-style/brands/<marca>.json` para alinhar paleta e logo (`logoPath`).

## O que nunca usar
- Fundos brancos estourados em tela cheia (exceto dentro de capturas reais de tela do aplicativo).
- Textos com baixo contraste sobre capturas de tela sem placa/gradiente escuro por trás.
- Mais de 2 cores de acento simultâneas na mesma cena.

## Regras de contraste e bordas (obrigatório)
- **WCAG AAA (>= 7:1):** todo texto, badge e elemento legível em motion graphics deve atingir >= 7:1 tanto em Light quanto em Dark (`auditar_wcag.py`).
- **Cards sem borda espessa unilateral:** proibida qualquer borda espessa em um lado só (`borderLeft`, `borderTop`, `borderRight`, `borderBottom`). Use borda uniforme nos 4 lados ou nenhuma borda.
