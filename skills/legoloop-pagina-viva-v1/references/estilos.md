# Biblioteca Dinâmica de Folhas de Estilo — `legoloop-pagina-viva-v1`

> **Fonte Canônica no Workspace:** `proj--video-animado-002/biblioteca/estilos/<style_id>/` (`estilo.md` com 14 blocos + `ancora.png`).  
> **Regra de Nome:** kebab-case com no máximo **3 palavras** (ex.: `ilustracao-semi-realista`, `cartum-minimalista-2d`).  
> **Três Eixos Independentes:** `template_id` + `style_id` + `cast_mode`.

## Estilos Catalogados
1. **`ilustracao-semi-realista`** — Pintura 2D histórica pictórica com `subtle warm film grain`, contorno orgânico (`1.5–2.5px`) e luz âmbar dramática. Compatível com `pagina-viva-v3`.
2. **`desenho-animado-classico`** — Animação 2D cel-shaded polida (2–3 tons), contorno preto uniforme (`2.5–3.5px`), guache limpo e `rim light` dourado.
3. **`quadrinhos-ligne-claire`** — HQ Franco-Belga diurna, linha preta regular, preenchimento plano/aquarela leve e papel impresso.
4. **`cartum-minimalista-2d`** — Bonecos brancos minimalistas (`@HeyHistorically`), contorno preto `3–4px`, `flat_fill >= 0.60`, fundo plano pastel sem sombreamento realista. **Obrigatório usar `ancora.png` como referência no Flow e `template_id = cortes-diretos-blueprint`.**
5. **`retro-ink-noturno`** — Estilo ink-line retrô atmosférico clonado de `@ZelvaStudio` (`motion 33.26`, `flat_fill 78.59%`, `dark_lines 18.94%`), contorno orgânico `1.5–2.5px`, pele rosada com *stippling* e luz noturna índigo + âmbar. Ideal para `motion-editorial-25d` e `cortes-diretos-blueprint`.

## Schema Obrigatório para Novos Estilos Clonados (14 Blocos)
1. Origem e Validade · 2. Descrição Geral · 3. Traço e Contorno · 4. Sombreamento, Textura e Granulação · 5. Paleta e Iluminação · 6. Personagens e Anatomia · 7. Ficha Fixa de Consistência (Character Anchor) · 8. Movimento dos Personagens · 9. Movimento do Cenário e Ambiente · 10. Câmera e Enquadramento · 11. Efeitos Sonoros (SFX) e Trilha · 12. Thumbnail Compatível · 13. CTA e UI Compatíveis · 14. Prompt-Base + Tokens Negativos.
