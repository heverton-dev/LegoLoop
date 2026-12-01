---
name: legoloop-filmaker-assets
description: "Coleta, organiza e prepara logos, prints de aplicativos, ícones e imagens exigidos pelo mapa de animações antes do render Remotion. Use em /legoloop-filmaker-assets após motion-mapa."
---

# legoloop-filmaker-assets

Reúne todos os ativos visuais (logos, ícones SVG/PNG, capturas de tela de apps, fundos) que o `motion-mapa` pediu e confere resolução e transparência antes da etapa de render. Se o mapa não exigir ativos externos, marque como `nao_precisa`.

- **Lê:** seção `motions` em `_AGENTS/projeto.json`, `Assets/` do vídeo, `docs/motion-style/brands/`.
- **Escreve:** arquivos padronizados em `Assets/` do vídeo e manifesto de ativos em `_AGENTS/projeto.json` (ligado a cada `moNN`).
- **Próximo passo:** `/legoloop-filmaker-motion-render`.

Se `motion_mapa` não estiver `concluido`, pare e sugira concluí-la.

## Ofício
- **Inventário antes de baixar:** conferir primeiro o que já existe em `Assets/` do vídeo, em `docs/motion-style/brands/` (ex.: `logos/studio-bi.png`, `logos/studio-racha.png`) e em `docs/edicoes-video/_ferramentas/`.
- **Qualidade mínima:** preferir SVG ou PNG com fundo transparente e resolução suficiente para 1080p sem serrilhado; nunca usar captura borrada ou marca d'água.
- **Prints de aplicativos próprios:** quando um item `moNN` exigir tela de um aplicativo do usuário, listar exatamente qual tela/estado capturar ou capturar via Chrome CDP quando o app estiver rodando localmente.
- **Nomes limpos:** salvar com prefixo do item ou papel (`mo02_logo_studio_bi.png`, `mo05_tela_dashboard.png`) sem espaço nem acento.
- **Ativo faltando não trava sem aviso:** listar claramente o que foi encontrado e o que precisa ser fornecido pelo usuário.

## Passo a passo
1. Ler status (`ver.py <pasta> status`) e extrair todos os ativos citados nos itens `moNN`.
2. Conferir o que já existe localmente e coletar/padronizar o que puder ser obtido automaticamente.
3. Apresentar tabela curta no chat: item `moNN`, ativo, status (`pronto` ou `falta`) e caminho em `Assets/`.
4. Se faltar algo do usuário (ex.: print específico), marcar `assets=aguardando_aprovacao` e aguardar os arquivos em `Assets/`.
5. Com tudo pronto e validado, atualizar `_AGENTS/projeto.json`, marcar `assets=concluido` e sugerir `/clear` e `/legoloop-filmaker`.

## Regras comuns
Leia `skills/legoloop-filmaker/regras-comuns.md` uma vez por sessão.
