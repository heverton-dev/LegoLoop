Análise de gaps · n03a_anatomia_arte e Gêmeo Estrutural · 2026-12-08

Escopo lido: 2026-12-06_anatomia-arte.py (1256 linhas), 2026-12-07_extrator_nano.py (442), 2026-12-07_gemeo_estrutural.py (trechos 1-1064), 2026-12-07_ativo_3d_flow.py (preparo de referência), 2026-12-05_gerar-previa-conceito.py e 2026-12-05_produzir-campanha.py (pontos de consumo), SKILL.md, CADERNO_REFATORACAO.md.
Nenhum código foi alterado.

Diagnóstico central
O processo mede a referência, mas o gêmeo não nasce da medição.
O gêmeo nasce de coordenadas digitadas à mão para 4 arquivos específicos.
A medição alimenta só ajustes pequenos (ângulo, raio, blur) e desenhos de conferência.
Por isso, nenhuma melhoria em OCR, rembg ou OpenCV muda o resultado final de forma visível.
O modelo correto é "decompor -> cena única -> renderizar -> comparar -> otimizar", e o modelo atual é "medir -> arquétipo fixo -> renderizar".

G01 · O gêmeo é uma tabela fixa, não uma reconstrução
Prova: 2026-12-07_gemeo_estrutural.py:60-135 define rect_ref_pct, ângulo, z_order, font_size_rel e font_weight à mão para capa, rota-A, rota-B e rota-C.
Prova: 2026-12-07_gemeo_estrutural.py:137 amarra cada rota a um arquivo fixo (capa-ref-01-13552993.jpg, promo-ref-04, promo-ref-03, promo-ref-01).
Prova: 2026-12-07_gemeo_estrutural.py:166 escolhe a lista pelo rota_id; 2026-12-05_gerar-previa-conceito.py:586 atribui rota-A/B/C pela posição, não pela referência eleita.
Impacto: qualquer referência nova vira o layout da promo-ref-04, 03 ou 01; a estrutura, as posições e a hierarquia do original são ignoradas.
Correção: gerar a árvore de elementos a partir da medição (schema único "cena-gemeo/v1"); as listas fixas passam a ser só fixtures de teste.

G02 · Medições produzidas e descartadas (contrato quebrado)
Prova: tipografia_nano (tamanho, peso, tracking, leading, alinhamento, cor) nasce em 2026-12-07_extrator_nano.py:101-150 e nenhum script a consome (grep "tipografia_nano|font_weight_est|leading_ratio|tracking_est" só acha o produtor).
Prova: vetor_luz_graus nasce em 2026-12-06_anatomia-arte.py:264 e só aparece no mapa de conferência (linha 750); o render usa sombra fixa angle 90/120 (2026-12-07_gemeo_estrutural.py:745, 780, 849, 976).
Prova: normalizar_para_formatos descarta o cy medido e usa y_her0 + idx*passo_h com largura base fixa (2026-12-06_anatomia-arte.py:558 e 563).
Prova: o DNA nano casa com o gêmeo por ordem de índice, não por posição (2026-12-07_gemeo_estrutural.py:175); a pílula 1 medida pode cair no elemento errado.
Impacto: tipografia, luz, sombra e posição do resultado não têm relação com a referência.
Correção: um campo medido sem consumidor é falha de gate; criar teste de contrato "todo campo da cena tem consumidor no spec PhotoCraft".

G03 · Segmentação por saliência, não por instância
Prova: rembg com u2net gera uma máscara única de objeto saliente (2026-12-06_anatomia-arte.py:86).
Prova: a máscara de texto é retangular e é subtraída da máscara de produto (linha 216); produto atrás de texto ganha buracos.
Prova: componentes só entram na faixa 22%-88% da altura e no máximo 4 planos (_segmentar_planos_herois); o maior plano vira produto_heroi por regra (_classificar_semantica_planos).
Impacto: produtos sobrepostos viram um blob; adornos, cards e selos somem ou viram "herói"; contagem, tamanho e z-order saem errados.
Correção: segmentação por instância com SAM 2 (gerador automático) ou GroundingDINO + SAM com prompts "implant, product box, coin, badge, button, card, logo"; BiRefNet para alfa fino; rótulo semântico por Florence-2 ou CLIP; texto como polígono, não retângulo.

G04 · Não existe decomposição em camadas nem fundo limpo
Prova: a cor de fundo é a mediana da borda (2026-12-06_anatomia-arte.py:159; 2026-12-07_extrator_nano.py:326); gradiente, vinheta e textura não são modelados.
Prova: o fundo do render é um gradiente padrão #0A1E4D/#09173B/#040A19 quando a rota não traz outro (2026-12-07_gemeo_estrutural.py, raw_stops).
Impacto: luz ambiente, textura e atmosfera do original se perdem; a distância de cor (>28) usada em várias máscaras falha em fundos com gradiente.
Correção: após as máscaras, fazer inpainting (LaMa ONNX) para obter a placa de fundo limpa; ajustar modelo de gradiente linear/radial por mínimos quadrados; medir textura por estatística de ruído e FFT.

G05 · Tipografia estimada por heurística frágil e ignorada no render
Prova: tamanho da fonte = altura da caixa OCR x 1920 x 0.92 (2026-12-07_extrator_nano.py:140); a caixa inclui acentos, descendentes e folga, e o 1920 supõe referência 9:16.
Prova: peso por razão traço/altura da caixa com limiares fixos (linha 55); largura do glifo chutada como 0.55 x altura (linha 94).
Prova: caixas OCR rotacionadas viram caixas alinhadas ao eixo (2026-12-06_anatomia-arte.py:127-130).
Prova: o render fixa Roboto 900, base 84-142 px (2026-12-07_gemeo_estrutural.py:734 e 744) e ajusta pelo número de caracteres x 0.5 (linha 511), sem métrica real da fonte.
Impacto: tamanho, peso, respiro, tracking e hierarquia tipográfica divergem do original.
Correção: medir cap-height e x-height por projeção horizontal da máscara de glifos dentro do polígono rotacionado; converter para corpo com as métricas da Roboto via fontTools (capHeight/unitsPerEm); achar peso, largura (eixos wght e wdth) e tracking por síntese: renderizar o texto OCR com candidatos e minimizar a diferença de máscara; leading = distância entre baselines; o spec usa textbbox real do Pillow para encaixe.

G06 · Papel dos textos decidido por faixa fixa de altura
Prova: _classificar_zona_ocr define título se y < 0.31, legal se y >= 0.87, CTA se y >= 0.76 (2026-12-06_anatomia-arte.py:104-113).
Impacto: só acerta um layout; título lateral, preço no topo ou CTA no meio recebem papel errado e a hierarquia sai invertida.
Correção: papel por conteúdo e escala: regex de preço e percentual, verbo de ação dentro de pílula, menor corpo na base para legal, maior cap-height para título; escala tipográfica por agrupamento dos tamanhos medidos.

G07 · Luz e sombra globais, não por objeto
Prova: o vetor de luz é a diferença de luminância entre metades da imagem inteira (2026-12-06_anatomia-arte.py:253); texto claro e fundo dominam a medida.
Prova: blur 18/26 e opacidade 0.68/0.45 da sombra são escolhidos por um booleano (linhas 266-270).
Impacto: direção da luz, sombra de contato, brilho especular e profundidade do original não se repetem.
Correção: por objeto, medir o gradiente de sombreamento dentro da máscara; detectar a sombra como região mais escura que a placa limpa (G04) e adjacente ao objeto; medir deslocamento, blur pela largura da transição, opacidade pela razão placa/sombra e cor; Depth Anything V2 (ONNX) para ordem de profundidade e DOF.

G08 · Rotação truncada e perspectiva ausente
Prova: o ângulo medido é multiplicado por 0.35 e limitado a ±18° (2026-12-06_anatomia-arte.py:284); sem medição, o ângulo é inventado em -6° ou +7° (linha 287).
Impacto: inclinações e diagonais do original ficam mais fracas ou falsas; cards e placas em perspectiva viram retângulos planos.
Correção: usar o ângulo real; para elementos planos, aproximar quadrilátero (approxPolyDP com 4 vértices), calcular homografia e aplicar transformação de perspectiva no spec.

G09 · Troca de proporção distorce a estrutura
Prova: referências 3:4 e 1:1 são esticadas no eixo vertical para 9:16 (2026-12-07_gemeo_estrutural.py:236 e projetar_rect_3x4_para_9x16).
Prova: o produto entra por "contain" na caixa (linha 433), então o tamanho visual difere do original.
Impacto: proporções, respiros e relações de tamanho mudam antes de qualquer validação.
Correção: primeiro reconstruir na proporção nativa da referência e validar a fidelidade; só depois derivar 9:16, 4:5 e 1:1 por solver de restrições (kiwisolver/Cassowary) com âncoras, alinhamentos e gaps medidos.

G10 · O pré-processamento contamina a medição
Prova: a análise abre a imagem com upscale, CLAHE e unsharp (2026-12-07_ativo_3d_flow.py:52-83; 2026-12-06_anatomia-arte.py:604).
Impacto: paleta, luminância, contraste e luz são medidos em pixels alterados.
Correção: usar a versão realçada só no OCR; medir cor e luz no original em sRGB linear; paleta em CIELAB com distância ΔE2000.

G11 · Não existe métrica de fidelidade nem laço fechado
Prova: grep por ssim, iou, delta_e e fidelidade nos scripts não acha medida entre gêmeo e referência; P4 · Anatomia é aprovação só visual.
Impacto: ninguém sabe quão perto o gêmeo está; cada ajuste é tentativa e erro; regressões passam nos testes.
Correção: renderizar o gêmeo, comparar com a referência e otimizar; metas sugeridas: IoU de máscara por elemento >= 0.85, erro de centro <= 1.5% da largura, erro de cap-height <= 5%, ΔE2000 da paleta <= 3, SSIM de luminância e distância de Chamfer de bordas; otimizador (busca por coordenadas ou CMA-ES) até a meta; novo gate G23 · Fidelidade do Gêmeo com nota no P4.

G12 · Respiro, grade e alinhamento não são medidos
Prova: zonas_livres usa 6 quadrantes fixos (_extrair_relacoes_espaciais); não há margem, gutter, eixo de alinhamento nem ritmo vertical.
Impacto: o respiro e a ordem visual do designer se perdem, mesmo com caixas certas.
Correção: medir margens seguras, eixos de alinhamento por agrupamento de bordas (esquerda, centro, direita), gaps entre blocos e ritmo vertical; tudo vira restrição do solver (G09).

G13 · Conteúdo e ativos fixos dentro do gêmeo
Prova: textos fixos (2026-12-07_gemeo_estrutural.py:609 e 628), preço padrão "R$ 3.900", logo em caminho F:\ fixo e códigos de produto C07/C03/C01 fixos.
Impacto: texto real de outro tamanho quebra o encaixe medido; o gêmeo mistura estrutura com conteúdo.
Correção: separar estrutura (cena) de conteúdo (copy-aprovada.json e selecao-produtos.json); o encaixe usa métrica real da fonte.

G14 · Defeitos pontuais
Prova: 2026-12-07_extrator_nano.py:239 tem precedência errada ("a and b or c"); toda forma com cx > 0.75 vira adorno_3d.
Prova: processos/legoloop-conexao-artes/memoria_execucao.json tem 394 entradas de caminhos pytest-of; os testes gravam na memória real do processo.
Impacto: classificação errada de formas e memória de retomada poluída.
Correção: parênteses explícitos na condição; testes com diretório de memória isolado.

Arquitetura recomendada (ordem de execução)
E1 · Decomposição: OCR com polígonos por palavra, SAM 2 por instância, BiRefNet para alfa, LaMa para placa de fundo.
E2 · Semântica: Florence-2 ou CLIP rotula cada máscara; regras de conteúdo rotulam cada texto.
E3 · Medição por elemento: geometria, homografia, z-order, tipografia por síntese, luz e sombra por objeto, profundidade.
E4 · Cena única "cena-gemeo/v1": fonte de verdade para P4, conceito e produção.
E5 · Render na proporção nativa com os ativos e fontes da marca.
E6 · Comparação e otimização até as metas do G23.
E7 · Substituição de conteúdo e reflow multi-formato por restrições.
Ordem de ataque sugerida: G01 + G02 primeiro (maior ganho, baixo custo), depois G11 (sem métrica não há convergência), depois G03/G04, G05, G07, G09.
Todos os modelos citados têm versão ONNX ou leve que roda em CPU.
