# Identidade Visual — legoloop-light (Studio Apps)

Origem: `BRAND_GUIDE_STUDIO_APPS.md` (`studio-apps-youtube.zip`), pedido em 2026-11-30.

## Princípios da marca
- **Estética:** Light Minimalista (estilo editorial suíço / Design System V5), 85% superfícies acromáticas e 15% acentos modulares.
- **Acessibilidade obrigatória:** 100% dos textos, ícones e blocos em **WCAG AAA (contraste >= 7:1)**.
- **Zero emojis:** apenas SVGs proprietários de traço geométrico limpo e tipografia nítida.
- **Símbolo oficial:** squircle `#09090B` com os 4 módulos (`#96A0F8`, `#5EEAD4`, `#FCD34D` e `#FDA4AF` rotacionado a 45°).

## Paleta oficial (WCAG AAA)
- Fundo principal (Light-First): `#F8F9FA` (Paper Light).
- Superfície elevada / cartões: `#FFFFFF` (Pure White); secundária: `#F3F4F6` (Muted Gray).
- Bordas / grade arquitetônica: `#E4E4E7` (Zinc 200).
- Tinta primária (títulos e marca): `#09090B` (Zinc 950, 18,87:1).
- Texto secundário: `#3F3F46` (Zinc 700, 9,91:1).
- Acento técnico (links, badges e rótulos): `#312E81` (Indigo 900, 10,84:1).
- 4 Módulos da suíte sobre `#09090B`: Periwinkle `#96A0F8`, Teal `#5EEAD4`, Amber `#FCD34D`, Coral `#FDA4AF`.

## Tipografia oficial
- Logotipo: `Inter` — **Studio** (`900`, `-0.03em`) + **Apps** (`300`, `-0.02em`).
- Títulos e interface: `Inter` (`700` / `600` / `400`).
- Badges, URLs e metadados: `Noto Sans Mono` ou `JetBrains Mono` (`600`, caixa alta, `+0.04em`).
- Separador padrão: ponto médio `•`.

## Regras invioláveis de uso do símbolo
- Margem de respiro ao redor do squircle >= 20% da largura.
- **Nunca** aplicar gradientes, sombras 3D, brilho neon ou distorções sobre o símbolo.
- Arquivos oficiais em `docs/edicoes-video/_ferramentas/perfis/legoloop-light/marca/`.

## Regras de contraste e bordas (obrigatório)
- **WCAG AAA (>= 7:1):** todo texto, badge e elemento legível em motion graphics deve atingir >= 7:1 tanto em Light quanto em Dark (`auditar_wcag.py`).
- **Cards sem borda espessa unilateral:** proibida qualquer borda espessa em um lado só (`borderLeft`, `borderTop`, `borderRight`, `borderBottom`). Use borda uniforme nos 4 lados ou nenhuma borda.
- **Tipografia Studio Apps:** `Studio` em peso `900` (Black) e o nome do aplicativo em peso `300` (Light).
