---
schema: anticorpos.v1
processo: legoloop-conexao-artes
total_anticorpos: 41
globais: 2
dominio: 39
regras_inviolaveis:
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: "legoloop-conexao-artes"
    antidoto: "sempre criar subpasta nomeada da campanha dentro de projetos/<processo>/<slug-campanha> antes de rodar preparar-brief..."
  - pacote: "legoloop-conexao-artes"
    antidoto: "listar diretorio antes de mover e mover apenas os artefatos da campanha atual (00-briefing a 05-processo e memoria)"
  - pacote: "legoloop-conexao-artes"
    antidoto: "usar 00--catalogo/2026-12-04_catalogo-produtos.sqlite com tabelas busca e arquivo resolvendo caminho relativo contra ..."
  - pacote: "legoloop-conexao-artes"
    antidoto: "usar 2026-12-05_desmembrar-ativos.py para recortar unitarios, persistir no acervo/FTS5 e exibir todos na folha P3 Ativos"
  - pacote: "legoloop-conexao-artes"
    antidoto: "exigir eh_unitario_valido (std RGB >= 12, min dim >= 130, 4 cantos alpha < 15) e desmembrar qualquer composicao antes..."
  - pacote: "legoloop-conexao-artes"
    antidoto: "usar schema real arquivo/busca do catalogo e nunca silenciar sqlite3.Error"
  - pacote: "legoloop-conexao-artes"
    antidoto: "desmembrar direcao de arte em 3A arquitetura da peca mais complexa, 3B luz/profundidade/rotas reais, 3C heranca e des..."
  - pacote: "legoloop-conexao-artes"
    antidoto: "Quebrar texto por largura util da zona e medir textbbox antes de gravar piloto-arquitetura.json com overflow=0"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Garantir area_visivel >= 85 por cento por produto via mascara alpha antes de renderizar rotas (n03b)"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Gerar camada 02_LUZ-SOMBRA propria por rota com rim-light e sombra calibrada para cada produto"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Criar copy-aprovada.json na etapa n01c separando headline editorial em prosa de especificacoes tecnicas"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Aplicar n00a guiado com planilha em 1o lugar e n03a com engenharia reversa OCR/background persistida no inventario"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Agrupar heroi e secundarios proximos em bloco compacto proporcional (>= 85% visivel com sobreposicao sutil de borda)"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Limitar dourado a palavra de destaque 900, selo de desconto, bordas finas, filetes e CTA"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Aplicar _quebrar_titulo_sem_orfa (>= 2 palavras por linha) e pos_texto peso 900 #D9BC6E na palavra-chave"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Centralizar CTA (500x68) exatamente no meio vertical entre fim do painel e inicio do rodape legal"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Enviar range:[ini,fim] em type.setStyle para destacar apenas a frase-foco em peso 900 dourado"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Reduzir implantes para escala realista, incluir par HE+CM em perspectiva e ampliar kit protetico"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Aplicar fonte_cta >= 0.36 * altura_cta em 9x16, 4x5 e 1x1 para leitura proporcional"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Medir proporcao e centro visual real via Image.getbbox() para escalar e posicionar sombra pelo objeto opaco"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Exigir escala plano_recuado 0.72-0.80x heroi, simetria |esq-dir|<=25px e dimensionamento justo do painel pela largura..."
  - pacote: "legoloop-conexao-artes"
    antidoto: "Gerar 1 camada individual por luz e por sombra em grupos organizados e consolidar rotas em 1 PSD de 3 pranchetas"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Emitir 1 unica camada de texto com quebra \\n para a headline inteira mantendo range seletivo"
  - pacote: "legoloop-conexao-artes"
    antidoto: "Criar luzes e sombras nativamente no PhotoCraft com shape.create (gradient radial + opacityStops + blend) sem gerar P..."
  - pacote: "n03_conceito"
    antidoto: "Rodar 2026-12-05_absorver-conceito-psd.py na passagem de n03_conceito para n04_arte_final gravando ajustes_p5 e diff-..."
  - pacote: "n03_conceito"
    antidoto: "Mover grupos com layer.moveTo position=into, rasterizar CLIP-* com layer.rasterize.fillContent e propagar ajustes ent..."
  - pacote: "n04_arte_final"
    antidoto: "Vincular peca a ativos em selecao-produtos.json e filtrar 04_PRODUTOS, 02_ILUMINACAO e 03_SOMBRAS por peca"
  - pacote: "n04_arte_final"
    antidoto: "Herdar apenas DNA visual de n03_conceito e aplicar arquetipo de grid unico por arte sem repeticao consecutiva"
  - pacote: "n01_briefing"
    antidoto: "Coletar fio condutor e gatilhos em n00/n01 com copy_com_preco e copy_sem_preco por peca"
  - pacote: "n04_arte_final"
    antidoto: "Suportar faixas e tabelas escalonadas com componente visual dedicado em n04_arte_final"
  - pacote: ""
    antidoto: ""
  - pacote: ""
    antidoto: ""
  - pacote: "n03_conceito"
    antidoto: "Unificar palco dos heróis em vitrine horizontal ampla (x≈70..986) com kit ~1.63x (74% da largura), componentes ancorados à direita em planos Z1..ZN distintos e 02_LUZ-AZUL ampla (~1216x904, opacidade ~0.95)"
  - pacote: "n03_conceito"
    antidoto: "Aplicar dourado #D9BC6E (text-gold-on-dark) em 05_EYEBROW-TOPO e escalar 04_TITULO e 05_SUBTITULO em ~1.20x (62 pt e 26 pt no 3:4; 74 pt e 31 pt no 9:16) centralizados"
  - pacote: "n03_conceito"
    antidoto: "Organizar faixa editorial inferior em 2 colunas equilibradas abaixo da vitrine: 05_OFERTA-TAG centralizada exatamente acima da 05_PILULA-BENEFICIO à esquerda, e 05_OFERTA-IMPACTO (~67 pt no 3:4, percentual em #D9BC6E) + 05_OFERTA-APOIO (~25 pt) à direita"
  - pacote: "n03_conceito"
    antidoto: "Ampliar respiro vertical acima do rodapé, escalar 07_CTA-PILULA em ~1.29x (373x67 px no 3:4, texto ~19 pt) ancorada à direita e alinhar exatamente ao centro Y de 06_LOGO-CONEXAO"
  - pacote: "n03_conceito"
    antidoto: "Detectar modo split_assim_esq_dir automaticamente em _detectar_topologia, travar coluna editorial à esquerda (x=96, align=left, max_w=400.0), isolar vitrine à direita (vis_box[0]>=524) e emitir CTA único no rodapé"
  - pacote: "n03_conceito"
    antidoto: "Medir ink_box real via getchannel('A').getbbox() após renderização com tracking e compensar dx/dy para centralização ótica real"
  - pacote: "n03_conceito"
    antidoto: "Renderizar faixa de oferta bipartida horizontal em 2 card_surface sóbrios (05_CARD-OFERTA-ESQ + 05_CARD-OFERTA-DIR) com #D9BC6E restrito a impacto e preço final respeitando G12 <= 5.0%"
---

# 🛡️ Banco de Anticorpos — legoloop-conexao-artes

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json`.

## Regras de Domínio (39)

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### `legoloop-conexao-artes`
- **Antídoto:** sempre criar subpasta nomeada da campanha dentro de projetos/<processo>/<slug-campanha> antes de rodar preparar-briefing.py
- **Erro Evitado:** scaffold criado na raiz projetos/legoloop-conexao-artes sem subpasta da campanha
- **Causa Raiz:** agente confundiu pasta-base de projetos do processo com a pasta da campanha
- **Assinatura:** `sha256:59862e8aefba4e716e3fd31794b4bcf67414914bb5f6c49a037e39a3df629331`

### `legoloop-conexao-artes`
- **Antídoto:** listar diretorio antes de mover e mover apenas os artefatos da campanha atual (00-briefing a 05-processo e memoria)
- **Erro Evitado:** pasta de projeto anterior novembro-2026 movida para dentro de black-friday-esteira
- **Causa Raiz:** Move-Item com Exclude generico arrastou pasta irma pre-existente para dentro da campanha nova
- **Assinatura:** `sha256:407731b48bbd6025bc1da63c36b029a175cb6db150322c2e8a40a0db490f54bd`

### `legoloop-conexao-artes`
- **Antídoto:** usar 00--catalogo/2026-12-04_catalogo-produtos.sqlite com tabelas busca e arquivo resolvendo caminho relativo contra parent.parent
- **Erro Evitado:** gerar-folha-ativos retornava 0 candidatos por path e schema errados do catalogo sqlite
- **Causa Raiz:** CATALOGO_PROD_DEFAULT apontava para raiz sem 00--catalogo e SQL consultava tabela produtos inexistente
- **Assinatura:** `sha256:327a4a41a04b7f91b7f35f231da21b09195306a7741614cce697628320eca735`

### `legoloop-conexao-artes`
- **Antídoto:** usar 2026-12-05_desmembrar-ativos.py para recortar unitarios, persistir no acervo/FTS5 e exibir todos na folha P3 Ativos
- **Erro Evitado:** folha de selecao exibia composicoes agrupadas em vez de produtos unitarios recortados
- **Causa Raiz:** faltava motor de desmembramento de componentes conexos no canal alpha em n02_selecao_ativos
- **Assinatura:** `sha256:43afd5df69b1b67ae1f2033faea71c9ed909ef7df6fec04041b7b9aebefc0e0b`

### `legoloop-conexao-artes`
- **Antídoto:** exigir eh_unitario_valido (std RGB >= 12, min dim >= 130, 4 cantos alpha < 15) e desmembrar qualquer composicao antes da folha
- **Erro Evitado:** ativos compostos, retangulo cinza grafico ou imagens com fundo entraram na folha P3 Ativos
- **Causa Raiz:** faltava filtro de desvio RGB minimo, transparencia nos 4 cantos e desmembramento de todos os grupos
- **Assinatura:** `sha256:9f160c07d2ce67a58091ac43631dc70e886f9fdf56a7e32367d71c1326846f0e`

### `legoloop-conexao-artes`
- **Antídoto:** usar schema real arquivo/busca do catalogo e nunca silenciar sqlite3.Error
- **Erro Evitado:** desmembrar-ativos engolia erro SQLite por nomes de colunas errados e nao indexava FTS5
- **Causa Raiz:** except sqlite3.Error: pass mascarou mismatch de colunas (bytes/tags vs tamanho_bytes/texto)
- **Assinatura:** `sha256:6b7961e968b434a4335e598c7e285179f1a8d433a265556b9c5f70d4e29c1e92`

### `legoloop-conexao-artes`
- **Antídoto:** desmembrar direcao de arte em 3A arquitetura da peca mais complexa, 3B luz/profundidade/rotas reais, 3C heranca e desdobramento
- **Erro Evitado:** gerar-previa-conceito produzia wireframe sem luz, perspectiva, espacamento justo ou textos reais
- **Causa Raiz:** script misturava esboco de layout com conceito final usando placeholders OPCAO 01 e ativo unico
- **Assinatura:** `sha256:4a10f4481f7f332a88fa485a920bc65f41cd2b44fe4178b372994f01aa861029`

### `legoloop-conexao-artes`
- **Antídoto:** Quebrar texto por largura util da zona e medir textbbox antes de gravar piloto-arquitetura.json com overflow=0
- **Erro Evitado:** Rotulos das zonas 04 e 05 transbordavam as caixas delimitadas na planta piloto
- **Causa Raiz:** Desenho de texto sem quebra de linha por largura util nem verificacao de bounding box via textbbox
- **Assinatura:** `sha256:87d980fd131e5bc1806a0aca3a508a35aa3ccc7ff00e4dffd3dfd9a41deff4f4`

### `legoloop-conexao-artes`
- **Antídoto:** Garantir area_visivel >= 85 por cento por produto via mascara alpha antes de renderizar rotas (n03b)
- **Erro Evitado:** Produto secundario (Kit Protetico) ficou escondido atras do heroi no comparativo P5 Conceito
- **Causa Raiz:** Posicionamento de camadas sem calculo de oclusao alpha permitiu sobreposicao acima de 70 por cento
- **Assinatura:** `sha256:5b1e18931a69f18f35495a8132f91c3d40bdc8843b636bf7c5d851fcaee5d8dd`

### `legoloop-conexao-artes`
- **Antídoto:** Gerar camada 02_LUZ-SOMBRA propria por rota com rim-light e sombra calibrada para cada produto
- **Erro Evitado:** Iluminacao e sombra genericas identicas e desconectadas nas tres rotas P5 Conceito
- **Causa Raiz:** Uso de PNG estatico unico em _gerar_luz_sombra_piloto sem aderencia as bases e paleta de cada rota
- **Assinatura:** `sha256:bb33ad3a0fcfe778dcb38f369a72554ce25bfc54a02e4d27bda9bea340db7c7d`

### `legoloop-conexao-artes`
- **Antídoto:** Criar copy-aprovada.json na etapa n01c separando headline editorial em prosa de especificacoes tecnicas
- **Erro Evitado:** Titulo duplicou a lista tecnica do card em vez de trazer copy criativa em prosa
- **Causa Raiz:** Falta de subetapa n01c_copy_criativa para redigir headlines distintas dos dados tabulares
- **Assinatura:** `sha256:63cc150711235750af9a7e5924f45e374d65bb2c98c6bb1f1b8687e2f7d8c650`

### `legoloop-conexao-artes`
- **Antídoto:** Aplicar n00a guiado com planilha em 1o lugar e n03a com engenharia reversa OCR/background persistida no inventario
- **Erro Evitado:** Briefing e conceito nao previam 1 pergunta por vez com planilha primeiro nem OCR reverso de referencia
- **Causa Raiz:** Monolito n00/n03 ignorava arquitetura estrutural de referencias e persistencia de estruturas em FTS5
- **Assinatura:** `sha256:1f4d68c3492129347a89950e18a9062c1a16da01d0b38a3e2ffb2f7ec0f3f9a5`

### `legoloop-conexao-artes`
- **Antídoto:** Agrupar heroi e secundarios proximos em bloco compacto proporcional (>= 85% visivel com sobreposicao sutil de borda)
- **Erro Evitado:** Produtos dispersos e pequenos demais para evitar oclusao no heroi
- **Causa Raiz:** Afastamento excessivo das coordenadas sec_esq/sec_dir reduziu a presenca e coesao visual do conjunto
- **Assinatura:** `sha256:e56560ae0f0c08310315936f9a8460fca38488cb4800a433e7db1cc7358a75bc`

### `legoloop-conexao-artes`
- **Antídoto:** Limitar dourado a palavra de destaque 900, selo de desconto, bordas finas, filetes e CTA
- **Erro Evitado:** Card inteiro preenchido em dourado violando cota cromatica da marca
- **Causa Raiz:** Rota assimetrica aplicou #D9BC6E como fundo de bloco inteiro 310x415 em vez de detalhe/borda
- **Assinatura:** `sha256:17d338330c46340d0cfa68d82f93351a3c23206a6d2eb2d66c44a0e581723054`

### `legoloop-conexao-artes`
- **Antídoto:** Aplicar _quebrar_titulo_sem_orfa (>= 2 palavras por linha) e pos_texto peso 900 #D9BC6E na palavra-chave
- **Erro Evitado:** Titulo com quebra de linha orfa (1 palavra) e sem palavra destacada peso 900 dourado
- **Causa Raiz:** Quebra simples sem regra sem_viuva e ausencia de runs pos_texto na camada 04_TITULO
- **Assinatura:** `sha256:b5c83d4bff9ef4fd7be7aa4752019827c1fa5f94e21a99cdf0d4dedf94edd562`

### `legoloop-conexao-artes`
- **Antídoto:** Centralizar CTA (500x68) exatamente no meio vertical entre fim do painel e inicio do rodape legal
- **Erro Evitado:** CTA pequeno e colado ao painel de oferta fora do ponto medio vertical
- **Causa Raiz:** Posicionamento fixo y=1550 e dimensao 412x56 abaixo do rodape do painel em 1480
- **Assinatura:** `sha256:7200c052ba48958e92e9ac80d5af0892e84d809adbf25d27bf7300fa6dfb2332`

### `legoloop-conexao-artes`
- **Antídoto:** Enviar range:[ini,fim] em type.setStyle para destacar apenas a frase-foco em peso 900 dourado
- **Erro Evitado:** type.setStyle pintou linha inteira do titulo em dourado 900 ignorando destaque seletivo
- **Causa Raiz:** Spec usava chaves start/end em vez de range:[ini,fim] exigido pelo photocraft-cli
- **Assinatura:** `sha256:9151fb7331f0b960907a07708fc2d2fe4f8b93759cce544c4025eb86d76ec0f2`

### `legoloop-conexao-artes`
- **Antídoto:** Reduzir implantes para escala realista, incluir par HE+CM em perspectiva e ampliar kit protetico
- **Erro Evitado:** Implante desproporcionalmente grande frente aos kits e kit protetico ilegivel em mobile
- **Causa Raiz:** Escala maxima do implante (240x435) maior que a altura visual dos kits sem par em perspectiva
- **Assinatura:** `sha256:7a958e10dba0adceff057d665f0ba977d06190c8da3a3bf9519dbbd3649a223a`

### `legoloop-conexao-artes`
- **Antídoto:** Aplicar fonte_cta >= 0.36 * altura_cta em 9x16, 4x5 e 1x1 para leitura proporcional
- **Erro Evitado:** Fonte interna do botao CTA pequena demais para a altura da pilula
- **Causa Raiz:** Botao ampliado de 56 para 68 px sem escalar size proporcional da fonte (ficou 22 px)
- **Assinatura:** `sha256:89371e8c058993612ae20d4a3715312a275a0114840046fb9c429b00cb29e494`

### `legoloop-conexao-artes`
- **Antídoto:** Medir proporcao e centro visual real via Image.getbbox() para escalar e posicionar sombra pelo objeto opaco
- **Erro Evitado:** Escala calculada pelo canvas bruto do PNG encolhia kits com grande margem transparente
- **Causa Raiz:** Calculo min(max_w/w0, max_h/h0) sobre tamanho bruto (3840x4972 no kit protetico com apenas 2448px uteis)
- **Assinatura:** `sha256:5298657f5c75c932deabc9ce48d27aa5504eca9ef50e04dff231c260760d9618`

### `legoloop-conexao-artes`
- **Antídoto:** Exigir escala plano_recuado 0.72-0.80x heroi, simetria |esq-dir|<=25px e dimensionamento justo do painel pela largura real dos textos
- **Erro Evitado:** Kits no mesmo tamanho geravam empilhamento 2D sem perspectiva nem simetria e painel tinha coluna vazia
- **Causa Raiz:** Falta de escala hierarquica de profundidade (72-80%), balanco de margens laterais do grupo e ajuste conteudo-fonte no painel
- **Assinatura:** `sha256:c498f4bba4f9822f0c843842f204bfc87e5cd9f2a7aadfeb5dee0f8c46f6696d`

### `legoloop-conexao-artes`
- **Antídoto:** Gerar 1 camada individual por luz e por sombra em grupos organizados e consolidar rotas em 1 PSD de 3 pranchetas
- **Erro Evitado:** Sombras e luzes estavam achatadas em um unico PNG e PSDs de conceito vinham avulsos
- **Causa Raiz:** Geracao de luz_sombra unico impedia mover sombra por produto e separava rotas em 3 PSDs
- **Assinatura:** `sha256:c840b1118826df39a3ce4d06f94deef041c55b6f2918e62b90cacfb666a558f1`

### `legoloop-conexao-artes`
- **Antídoto:** Emitir 1 unica camada de texto com quebra \\n para a headline inteira mantendo range seletivo
- **Erro Evitado:** Headline dividida em duas camadas separadas de texto no PSD
- **Causa Raiz:** Loop criava 04_TITULO e 04_TITULO-2 por linha quebrada dificultando edicao no Photoshop
- **Assinatura:** `sha256:82f9aaf71c2105e419e4b17cd2d5a7c8642a11bda5f4bd35e8575dc9a861dcf9`

### `legoloop-conexao-artes`
- **Antídoto:** Criar luzes e sombras nativamente no PhotoCraft com shape.create (gradient radial + opacityStops + blend) sem gerar PNGs auxiliares
- **Erro Evitado:** Geracao de dezenas de PNGs temporarios de luz e sombra inflando o projeto em vez de usar camadas nativas do PhotoCraft
- **Causa Raiz:** Script gerava bitmaps PNG no disco com Pillow e os embedava via file.placeEmbedded em vez de usar shape.create radial
- **Assinatura:** `sha256:1ef9363307a3ae7db51f267aa25f0ccdc64e90300f86410ee018d2fdd1e977fd`

### `n03_conceito`
- **Antídoto:** Rodar 2026-12-05_absorver-conceito-psd.py na passagem de n03_conceito para n04_arte_final gravando ajustes_p5 e diff-conceito-p5.json
- **Erro Evitado:** Edicoes manuais no PSD de 3 rotas de n03_conceito eram ignoradas por n04_arte_final
- **Causa Raiz:** n04_arte_final lia apenas rota-escolhida.json e *-spec.json sem comparar o PSD editado
- **Assinatura:** `sha256:06f46b0a73073fab6a90a5125f22885637cc0b74daacee9c2448803ec4743da4`

### `n03_conceito`
- **Antídoto:** Mover grupos com layer.moveTo position=into, rasterizar CLIP-* com layer.rasterize.fillContent e propagar ajustes entre rotas
- **Erro Evitado:** Grupos fora da prancheta e camadas Fill clipadas bloqueando edicao humana no Photoshop
- **Causa Raiz:** layer.groupLayers deixava grupos na raiz do documento e gradient.fill.create mantinha tipo Fill
- **Assinatura:** `sha256:fc8a058b66e106f7e7dbbd4c870b6a5dc62935a7a6f78f9c436012a9dbd95f94`

### `n04_arte_final`
- **Antídoto:** Vincular peca a ativos em selecao-produtos.json e filtrar 04_PRODUTOS, 02_ILUMINACAO e 03_SOMBRAS por peca
- **Erro Evitado:** Todas as artes clonam os mesmos herois do conceito piloto ignorando os produtos reais da oferta
- **Causa Raiz:** 2026-12-05_produzir-campanha.py nao le selecao-produtos.json e copia 04_PRODUTOS de spec_conceito
- **Assinatura:** `sha256:28a8e053d10694b76fcceaeba5f5a33e803121bf9eb994016ae983d62c407857`

### `n04_arte_final`
- **Antídoto:** Herdar apenas DNA visual de n03_conceito e aplicar arquetipo de grid unico por arte sem repeticao consecutiva
- **Erro Evitado:** Todas as artes usam o mesmo grid e componentes visuais gerando monotonia
- **Causa Raiz:** LAYOUT_FMT e _camadas_prancheta usam estrutura unica hardcoded para toda a campanha
- **Assinatura:** `sha256:1e8bcd42517e8cf3bc9234764716002b015b4bb87e1f122875cdb011bee8c0ab`

### `n01_briefing`
- **Antídoto:** Coletar fio condutor e gatilhos em n00/n01 com copy_com_preco e copy_sem_preco por peca
- **Erro Evitado:** Versao sem-preco apenas troca rotulos genericos sem fio condutor e gatilhos mentais
- **Causa Raiz:** Briefing e n04 nao distinguem narrativa com-preco de copy orientada a objetivo clinico
- **Assinatura:** `sha256:12b14bf8830b1a2a7961167b44b3bb5fd4fb18978e9543e2a1f63d7f6e5984aa`

### `n04_arte_final`
- **Antídoto:** Suportar faixas e tabelas escalonadas com componente visual dedicado em n04_arte_final
- **Erro Evitado:** Pecas com faixas de quantidade caem em itens fallback genericos
- **Causa Raiz:** _coletar_pecas_briefing le apenas chave itens ignorando chave faixas
- **Assinatura:** `sha256:2ea0be14fa0d3873ab06f3b80b9adb692270d04dad7b9c18d2d821c319693560`

### `n02_selecao_ativos`
- **Antídoto:** Exigir especificacao positiva por termo ou oferta em P2, desmembrar compostos pendentes via 2026-12-05_desmembrar-ativos.py e bloquear borda_opaca > 0.05 ou qtd_caixas > 1 com exit_code != 0 em P3
- **Erro Evitado:** Folha P3 exibia produtos agrupados (ti-base-s-e-l-juntos, mu com fundo escuro) e implantes nao incluidos no briefing (Ptery NP, Fast)
- **Causa Raiz:** _garantir_unitarios_necessarios parava cedo em count(*) > 0, faltava whitelist positiva por oferta no briefing e faltava gate fisico antes da folha
- **Assinatura:** `sha256:8f2e4c9a1d73b05e9a4b7f12d83e56c04b117a29e3d5f802c4e1a9d63f7b2014`

### `n03_conceito` (AC-077)
- **Antídoto:** Unificar palco dos heróis em vitrine horizontal ampla (x≈70..986) com kit ~1.63x (74% da largura), componentes ancorados à direita em planos Z1..ZN distintos e 02_LUZ-AZUL ampla (~1216x904, opacidade ~0.95)
- **Erro Evitado:** Heróis empilhados estreitos à esquerda (x=95..612) comprimiam a coluna editorial lateral e geravam vazio vertical, com 02_LUZ-AZUL tímida
- **Causa Raiz:** layout v6 comprimia herois a esquerda e subdimensionava luz azul frente a vitrine horizontal
- **Gate:** `deterministico: planos_profundidade + escala_fisica + zero_colisoes`
- **Assinatura:** `sha256:77e32b24587c698507b65a1a59a5ef8e4154d84fc6ffff5b0b823fb68f884287`

### `n03_conceito` (AC-078)
- **Antídoto:** Aplicar dourado #D9BC6E (text-gold-on-dark) em 05_EYEBROW-TOPO e escalar 04_TITULO e 05_SUBTITULO em ~1.20x (62 pt e 26 pt no 3:4; 74 pt e 31 pt no 9:16) centralizados
- **Erro Evitado:** Topo com eyebrow branco neutro sem hierarquia de campanha e título/subtítulo tímidos frente à vitrine ampliada
- **Causa Raiz:** topo sem destaque dourado no eyebrow e titulo/subtitulo subdimensionados
- **Gate:** `deterministico: G22 >= 8.0 + G12 <= 5.0%`
- **Assinatura:** `sha256:c6f59f65da4ab4fd1f47676ee799cefad65694b62f7d5182b9942c4656f6fae8`

### `n03_conceito` (AC-079)
- **Antídoto:** Organizar faixa editorial inferior em 2 colunas equilibradas abaixo da vitrine: 05_OFERTA-TAG centralizada exatamente acima da 05_PILULA-BENEFICIO à esquerda, e 05_OFERTA-IMPACTO (~67 pt no 3:4, percentual em #D9BC6E) + 05_OFERTA-APOIO (~25 pt) à direita
- **Erro Evitado:** Bloco editorial comprimido ao lado do herói e 05_OFERTA-IMPACTO sem destaque cromático nem hierarquia de escala
- **Causa Raiz:** faixa editorial sem divisao em 2 colunas nem dual-run dourado em 05_OFERTA-IMPACTO
- **Gate:** `deterministico: centro_x_tag_pilula <= 2.0 px + dual_run_dourado_psd`
- **Assinatura:** `sha256:568eac1a078fe1d6410826a0d0ecba494339022d0d1983c3241a51fe2110f35c`

### `n03_conceito` (AC-080)
- **Antídoto:** Ampliar respiro vertical acima do rodapé, escalar 07_CTA-PILULA em ~1.29x (373x67 px no 3:4, texto ~19 pt) ancorada à direita e alinhar exatamente ao centro Y de 06_LOGO-CONEXAO
- **Erro Evitado:** Rodapé próximo demais da faixa editorial e 07_CTA-PILULA menor que o peso visual do bloco inferior
- **Causa Raiz:** rodape sem alinhamento vertical exato entre logo e CTA nem escala proporcional
- **Gate:** `deterministico: abs(centroY_logo - centroY_cta) <= 2.0 px`
- **Assinatura:** `sha256:d74c54786cb4f64a6efdcf6b853b5c18efc26456ab3bd243933891a3688b12a4`

### `n03_conceito` (AC-081)
- **Antídoto:** Detectar modo split_assim_esq_dir automaticamente em _detectar_topologia, travar coluna editorial à esquerda (x=96, align=left, max_w=400.0), isolar vitrine à direita (vis_box[0]>=524) e emitir CTA único no rodapé
- **Erro Evitado:** Topologia split assimétrica corria risco de colisão entre título à esquerda e herói à direita, além de duplicar CTA no rodapé
- **Causa Raiz:** transpilador sem separacao estrita de coluna esquerda vs vitrine direita e controle de CTA unico
- **Gate:** `deterministico: colisoes_texto_heroi == 0 + len(ctas) == 1`
- **Assinatura:** `sha256:303ad9c3f2da114765e36d849d9f3cef25ba595417065448cca724bf4cb89eab`

### `n03_conceito` (AC-082)
- **Antídoto:** Medir ink_box real via getchannel('A').getbbox() após renderização com tracking e compensar dx/dy para centralização ótica real
- **Erro Evitado:** Centralização geométrica por metrics de fonte deixava texto de pílulas (07_CTA-PILULA, 05_PILULA-BENEFICIO) deslocado visualmente
- **Causa Raiz:** centralizacao apenas por metricas nominais da fonte ignorando ink_box real com tracking
- **Gate:** `deterministico: erro_centro_x_px <= 1.0 e erro_centro_y_px <= 1.0`
- **Assinatura:** `sha256:d3f157d31d997083a6ecb7fe22216e9b014b7aca15df67a97a482c25f9606444`

### `n03_conceito` (AC-083)
- **Antídoto:** Renderizar faixa de oferta bipartida horizontal em 2 card_surface sóbrios (05_CARD-OFERTA-ESQ + 05_CARD-OFERTA-DIR) com #D9BC6E restrito a impacto e preço final respeitando G12 <= 5.0%
- **Erro Evitado:** Bloco de oferta único em peça promocional split perdia clareza entre benefício/desconto e preço De/Por
- **Causa Raiz:** peca split sem componente bipartido horizontal para desconto e preco De/Por
- **Gate:** `deterministico: G12 <= 5.0% + G22 >= 8.0`
- **Assinatura:** `sha256:395a26a0e03d805e5f305e7b7d729b6549a19b73703ca7a54a9a8f78a5782ce3`

## Regras Globais (2)

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

### ``
- **Antídoto:** 
- **Erro Evitado:** 
- **Assinatura:** `sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`

