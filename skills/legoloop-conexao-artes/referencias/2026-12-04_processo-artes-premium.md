# Processo · Artes promocionais premium

| # | Etapa | Recebe | Entrega | Gate determinístico | Gate humano |
|---|---|---|---|---|---|
| 1 | Briefing | Pedido, fase (teaser/revelação/lançamento/sustentação) | Brief estruturado | Campos completos; sem termos proibidos; limite de palavras | H1 · marketing aprova brief e texto |
| 2 | Conceito | Brief + design system | 3 rotas 1080×1920 (canvas) | Ponto focal, paleta e proporção declarados | H2 · direção escolhe 1 rota |
| 3 | Key visual | Rota escolhida | Imagem principal | Resolução ≥ 2×; recorte limpo; faixa de cor | H3 · sem artefato de IA ou clichê |
| 4 | Arte final | Key visual + textos + tokens | PSD-mestre em camadas (PhotoCraft) | Lint de camadas: texto vivo, fontes homologadas, cores oficiais, margens, nomes, área do logo, dourado | — |
| 5 | Refinamento | PSD-mestre | PSD revisado | Respiro ≥ 40%; ≤ 3 níveis tipográficos | H4 · auditoria camada por camada |
| 6 | Desdobramento | PSD aprovado | 9:16, 4:5, 1:1, site | Dimensões, sRGB, peso, zonas seguras, nome de arquivo | Aprovação final (e do parceiro) |

## Camadas padrão do PSD
01_FUNDO · 02_HALO · 03_KEY-VISUAL · 04_TITULO · 05_TEXTO · 06_LOGO · 07_FILETE · 08_LEGAL

## Formatos
- Matriz: 1080×1920 (WhatsApp, Stories, Status) — texto e logo entre y 250 e y 1580.
- Instagram feed: 1080×1350 · LinkedIn: 1080×1350 ou 1200×627 · Quadrado: 1080×1080 · Site: a definir.
- Ferramenta: PhotoCraft 0.23.1 (headless, comandos de motor) · PSD abre no PhotoCraft Windows e no Photoshop.

## Etapa 0R · Criação a partir de referência (opcional, antes da etapa 1)
Quando o pedido vem com uma referência externa (ex.: a arte de parceria enviada pelo parceiro).

| Recebe | Entrega | Gate determinístico | Gate humano |
|---|---|---|---|
| Imagem de referência | Ficha de reinterpretação: (1) o que preservar: ideia, narrativa, estrutura, ordem de leitura; (2) o que descartar: cada violação do manual e de direção de arte, com a regra violada; (3) tradução para o design system: cor, tipo, filete, luz, grade | Lista de violações gerada contra o checklist (dourado %, itálico em título, nº de níveis tipográficos, nº de elementos decorativos, margens, viúvas) | Confirmar o que da referência é intocável |

A ficha vira entrada da etapa 1 (briefing). A referência nunca é copiada: só a ideia passa.

## Regras tipográficas fixas
- Sem viúvas: título com no mínimo 2–3 palavras por linha; subtítulo com no mínimo 3.
- Quebras de linha definidas à mão nas camadas de texto, não pelo editor.

## Checklist de direção de arte (rubrica 0–3 no gate H4)
Textura · profundidade · luz e sombra · hierarquia visual · hierarquia tipográfica · refinamento · camadas · respiro · diagramação · cor e aplicação do design system.

## Textos legais obrigatórios (camadas 08_LEGAL)
- 08_LEGAL-COPYRIGHT: `© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.` — texto exato, Roboto Light itálico (itálico permitido em copyright pelo manual), ≥ 16 pt, cinza #94A3B8, à esquerda.
- 08_LEGAL-DATA: `<mês> • <ano>` com mês abreviado em minúsculas (jan, fev, mar, abr, mai, jun, jul, ago, set, out, nov, dez). Ex.: `dez • 2026`. À direita, mesma linha de base.
- Ficam dentro da zona segura (acima de y 1580 no story), entre o rodapé de parceria e o filete.
- Gate G15 confere texto exato, formato da data e tamanho mínimo.

## Contraste (regra crítica)
- Todo texto ≥ 8:1 contra o pior pixel do fundo (gate G22). Exceção única: 08_LEGAL em #393939, baixo contraste intencional.
- Tokens de texto em fundo escuro: principal #FFFFFF · secundário #DCE3EC · dourado de texto #D9BC6E (metade inferior) · legal #393939.

## Promocionais: duas versões por oferta
- **Com preço:** preço em destaque, forma de pagamento, bônus e condições.
- **Sem preço:** mesma composição; o bloco de preço vira benefício ("Condições especiais de pagamento").
- Disclaimer de promoção (08_LEGAL, extremamente sutil, menos é mais): `Imagens meramente ilustrativas. Válido em dezembro de 2026 ou enquanto durarem os estoques.`

## Nota para quando houver desconto
- Formato do manual: `DE R$ 3.291,00` (riscado, secundário #DCE3EC) / `POR R$ 1.150,00` (principal, peso maior). Centavos sobrescritos.
- Percentual opcional em selo (ex.: `-15%`), contando como um dos usos de dourado.
- Os dois valores vêm da planilha (gate G20 confere DE, POR e %, e se POR < DE). Sem preço de referência na planilha, não se mostra desconto.

## Etapa 7 · Pacote de entrega (07-entrega/)
Gerado por `empacotar-entrega.py` ao fim de cada projeto. Envia-se a pasta inteira (Drive) ou por subpasta.

| Pasta / arquivo | Conteúdo |
|---|---|
| 01-folha-selecao | Folha gerada das specs (todo produto, logo e elemento usado, com pixel-hash) + folhas de contato do projeto |
| 02-psd | PSD-mestre de cada peça, em camadas |
| 03-alta-resolucao | PNG em resolução total |
| 04-redes-sociais | JPG por canal (whatsapp-story, instagram-feed, linkedin) |
| 05-storyboard | Todas as peças lado a lado, com formato e status do gate (JPG + PDF) |
| 06-auditoria | Gates, checklist humano, diffs de edição |
| AAAA-MM-DD_manifesto-entrega.json | Peças, hashes, ativos, decisões e pendências (para máquinas) |
| AAAA-MM-DD_leia-me.md | Guia rápido do pacote (para pessoas) |
| (sem zip) | A pasta é o pacote; PSDs grandes não são zipados pela esteira (AC-055) |

Gate da etapa 7: toda peça aprovada no gate tem PSD, PNG, JPG por canal e aparece no storyboard; o manifesto bate com os arquivos da pasta.

## Estrutura padrão de projeto (scaffold)
Local: `F:\03--campanhas-e-design\artes--<projeto>\` — todos os projetos no mesmo lugar, perto da biblioteca de produtos (F:\02) e das campanhas anteriores.

```
artes--<projeto>/
├── AAAA-MM-DD_leia-me.md · AAAA-MM-DD_memoria-execucao.json
├── 00-briefing/  dados/ (planilhas) · referencias/ (imagens, artes de terceiros, originais recebidos) · textos/ (copy aprovada)
├── 01-conceito/  rotas, folhas de contato e de seleção
├── 02-key-visual/  produtos/ (cópias da biblioteca oficial) · elementos/ (luz, sombra, textura) · parceiro-*/
├── 03-arte-final/  specs .json, PSDs-mestre, prévias, regras do gate
├── 04-auditoria/  gates, checklist humano, diffs de edição
├── 05-exportacao/  whatsapp-story · instagram-feed · linkedin
├── 06-processo/  processo, ferramentas/, memoria/ (anticorpos, livro, índice FTS5)
└── 07-entrega/  pacote final
```
Tudo que chega de fora (planilha, print, arte de referência, foto do parceiro) vai para 00-briefing antes de qualquer trabalho, renomeado no padrão.

## Campanha: ficha + capa (etapa 1, obrigatória)
- 00-briefing/textos/AAAA-MM-DD_ficha-campanha.md: nome, assinatura, copy-mãe, copies por versão (o que cada uma comunica), lista de peças, dados, referências.
- Capa da campanha = primeira peça (gerar-spec-combo.py … capa): copy-mãe, número de peças, "a partir de" (mínimo da planilha), mesmos elementos de série.

## Etapa 8 · Apresentação para aprovação da diretoria (final)
- montar-apresentacao.py → 07-entrega/AAAA-MM-DD_apresentacao-diretoria.pdf (A4 paisagem, abre em qualquer lugar e imprime).
- Páginas: abertura com a capa · a campanha (nome, assinatura, copies, o que cada versão comunica, formatos, padrões) · peças por versão · aprovação (o que foi conferido, pendências, campos de assinatura).
- PDF e não HTML/PNG: abre no celular, no e-mail e no WhatsApp, e pode ser impresso e assinado.


## Fechamento do projeto combos (2026-12-04)
- Etapas 6 (desdobramento), 7 (entrega) e 8 (apresentação à diretoria) rodadas de ponta a ponta.
- Ferramentas novas: `desdobrar-formato.py` (9:16 → 4:5/1:1 por fatores fixos), `lote-formatos.sh`, `exportar-canais.sh`, `empacotar-entrega.py`, `montar-apresentacao.py` (6 páginas).
- Anticorpos novos: AC-053 a AC-056.
- Pendente de revisão humana: limiar G14 do 1:1 (2,5%).

## Leia-me em cada pasta (obrigatório)
- `gerar-leia-me.py <projeto>` cria em toda pasta um `AAAA-MM-DD_leia-me.md`: para que serve a pasta, subpastas, o que tem dentro agora e, na raiz, a tabela "Quero… → Vá em".
- Roda sozinho no scaffold (`novo-projeto.sh`), no fim dos lotes, da exportação, do pacote e da apresentação. Leia-me escrito à mão nunca é sobrescrito: o mapa entra no fim.
- Gate da etapa 7: toda pasta do projeto tem leia-me.
