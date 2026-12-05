# Manual de marca normalizado · Conexão Implantes · v0.2 (proposta)
Base: Manual de Identidade Visual v0.1 (Revisão V5, ago/2026) + design system no Claude + decisões aprovadas nas campanhas de dez/2026 (lançamento Rapid 3 e Combo Fluxo Digital). Onde o v0.1 e a prática divergiam, vale a coluna **Norma v0.2**; cada mudança cita a origem.

## 1. Cor
| Item | v0.1 | Norma v0.2 | Origem |
|---|---|---|---|
| Azul institucional | #034C8C · apoio #508BBF | mantido | manual |
| Fundo de peça escura | marinho #0B1B3A ou Profundidade #034C8C→#0D0D0D; story #12377F com "26" | **gradiente Campanha #0A3A7A → #0D0D0D, vertical, uniforme**, grão ~4%, marca-d'água do símbolo (−9,1°, opacidade 0,039, de filete a filete) | usuário, AC-052 |
| Dourado | ≤ 5%, #C9A655 + metálico | **≤ 5% medido por gate (G12)**; só filetes, CTA e destaque de 1 palavra | usuário ("aceito") |
| Dourado em texto | não previsto | **#D9BC6E** (contraste ≥ 8:1 no fundo escuro) | AC-047/G22 |
| Texto em fundo escuro | branco | principal #FFFFFF · secundário #DCE3EC | G22 |
| Legal | itálico cinza #94A3B8 | **#393939**, baixo contraste intencional, única exceção ao contraste | usuário |
| Artes antigas com dourado > 5% e rosa SLIM | divergência aberta | **não seguir**; cor de família só como código de produto | manual |

## 2. Tipografia
- Roboto (variável; eixos na ordem `[peso, largura]`) para todo texto; JetBrains Mono para eyebrow, dado técnico e datas.
- **Poppins sai das peças premium** (era par 03 nas artes antigas); fica só para reproduzir templates legados.
- Título em run duplo Light + Bold (a palavra-chave em Bold); sem itálico; tracking neutro ou levemente aberto, nunca apertado.
- **Sem viúvas:** título ≥ 2–3 palavras por linha; subtítulo ≥ 3.
- Contraste de texto **≥ 8:1** (AAA reforçado), medido contra o pior pixel do fundo. O manual pedia 4,5:1.

## 3. Elementos
- **Filetes:** gradiente dourado [#A8873A, #E8D48B 40%, #A8873A 70%, #C9A655], **dois por peça** (topo fino ~0,5% da altura, base ~1%). v0.1 dizia "um por peça". Origem: usuário.
- **Halos/blur e reflexos:** fora das peças de produto (AC-043 revogado → AC-044). Produto sempre nítido.
- **Sombra:** v0.1 proíbe sombra projetada. v0.2: **uma sombra de contato suave por objeto** em composição com vários produtos, para assentar no piso; nenhuma outra sombra.
- **Cantos:** chrome de marca raio 0; CTA de campanha em pílula; card de oferta pode ter raio grande.
- **Logo:** só arquivo oficial (PNG até chegar o vetor), área de proteção respeitada, nunca recolorido.

## 4. Produto
- Sempre o arquivo oficial da biblioteca (F:\02--imagens-de-produtos\00--biblioteca-oficial), identidade conferida por pixel-hash.
- Herói ≥ 55% da largura útil; recorte limpo; nunca pixelado (upscale só com IA dedicada e conferência a 200%).
- Vários produtos: simetria, piso comum, dois planos próximos sem tocar, luz difusa única.

## 5. Formatos e grade
| Formato | Uso | Zona segura |
|---|---|---|
| 1080×1920 (9:16) | **principal** · WhatsApp, stories | conteúdo y 100–1700, legal 1780–1900 |
| 1080×1350 (4:5) | feed Instagram, LinkedIn | margem 80 px |
| 1080×1080 (1:1) | feed, LinkedIn | margem 72 px |
v0.1 tratava 4:5 como padrão; a prática da equipe é 9:16 primeiro. Margem mínima 6%.

## 6. Texto e legais
- Copyright exato: `© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.` (**conferir com o jurídico:** o v0.1 escreve "Conexão Sistemas de Próteses").
- Data: `<mês> • <ano>`, mês abreviado minúsculo (ex.: `dez • 2026`).
- Promoção: duas versões (com preço / sem preço) e o disclaimer `Imagens meramente ilustrativas. Válido em <mês> de <ano> ou enquanto durarem os estoques.`
- Desconto: `DE R$ x` riscado secundário / `POR R$ y` principal; valores só da planilha.
- Proibido: promessa clínica, superlativo sem lastro, emoji, informalidade.

## 7. Arquivos
- Nome: `AAAA-MM-DD_nome-do-arquivo.ext`, até 4 palavras. Camadas PSD `NN_NOME` (01_FUNDO … 08_LEGAL).

## Pendências do manual
1. Vetor do logo (SVG/EPS) e versão negativa da Aidite.
2. Confirmar razão social do copyright.
3. Revisar limiar G14 (equilíbrio de quadrantes) no 1:1.
4. ~~Aplicar a v0.2 no design system compartilhado~~ feito em 04/12/2026.
