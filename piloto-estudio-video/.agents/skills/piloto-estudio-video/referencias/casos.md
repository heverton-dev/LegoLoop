# Receitas por caso

Em todas: lê `marca/MARCA.md` e `marca/REGRAS.md` primeiro, e acaba com o passo 7 do SKILL.md (verificar).

## A. Gravação de ecrã → resumo (30–90 s)

1. `ver.mjs --video bruto/<gravação>.mp4`. Olha para todas as folhas e lê `esperas_paradas` e `cortes_de_cena` em `ver.json`.
2. Escreve a história em 4–8 momentos: o pedido, cada coisa visível que acontece, o resultado. Marca o segundo de cada momento no original.
3. **Privacidade:** tira um frame inteiro (`ffmpeg -ss <t> -i <vídeo> -frames:v 1 frame.png`) no início, a meio e no fim, e procura avatares, e-mails, nomes de conta, separadores de conta e notificações. Mede a caixa de cada um em píxeis do original (com 10 px de folga) e põe-nas em `desfocar`. Se mudarem de sítio, usa `de`/`ate`.
4. `plano_cortes.json`: os momentos a 1× (3–8 s cada) e as esperas entre eles aceleradas (8×–30×), para caber no tempo pedido. Uma espera acelerada nunca dura mais de 3 s no resultado. `cortar.mjs --plano plano_cortes.json` → `estudio/assets/resumo.mp4`.
5. Confirma o desfoque: frames do resultado nos mesmos sítios. Se ainda se lê alguma coisa, aumenta a caixa e corta de novo.
6. Composição: o `resumo.mp4` em ecrã inteiro (mudo, se não tiver voz) e por cima:
   - um título curto (2–5 palavras) em cada momento ("1. Cria a personagem");
   - zoom suave (1,0 → 1,6–2,2 em 0,6–0,9 s, `power2.inOut`) para a zona onde está a ação, e volta a 1,0 antes do momento seguinte. O zoom é no elemento `<video>` (escala + origem no ponto da ação), nunca no ficheiro;
   - um indicador de velocidade ("×20") nos troços acelerados;
   - música da pasta `musica/`, se existir; efeitos só em cliques e cortes que se veem.
7. Render, verificar e olhar com atenção redobrada para as contas desfocadas.

## B. Voz + material → vídeo com marca

1. Nivela a voz para `estudio/assets/voz.wav` com `nivelar.mjs --entrada voz/<take> --saida estudio/assets/voz.wav`. Se houver texto, `transcrever.mjs --audio assets/voz.wav --guiao ../voz/<texto>.txt` (corre dentro de `estudio/`). Se o alinhamento disser menos de 60 %, o texto não é o desta voz: pergunta.
2. Divide em cenas pelas frases (`palavras.json`): uma ideia por cena, 3–8 s cada. A voz é o relógio: cada imagem e cada título entra na palavra que o diz.
3. Para cada cena, escolhe o material que mostra o que a frase diz (clip > imagem animada > gráfico desenhado). Diz que cenas não têm material e propõe o que pôr (captura, gráfico, prompt para o Flow ou para a Gemini).
4. Movimento: clips tocam; imagens têm sempre movimento (aproximação lenta 1,00 → 1,08, deslize, ou entrada em recorte); gráficos crescem quando a voz os nomeia. Nada parado mais de 4 s.
5. **A voz manda nos gráficos:** quando a voz diz um número ("trinta euros", "cinquenta por cento"), entra um contador que sobe até esse valor; quando diz "primeiro", "segundo"…, entram passos numerados. Usa os tempos de `palavras.json`.
6. Legendas palavra a palavra com as cores da marca (`hyperframes/references/captions.md`), grupos de 3–4 palavras, palavra dita a destaque.
7. Marca: cores e letras nas variáveis; logo como a marca manda; final da marca, se houver.
8. Música debaixo da voz (≈0,14), a entrar no início e a subir só nas mudanças de tema; nada de música por cima de palavras importantes.
9. Render, verificar.

## C. Vídeo longo → short 9:16 (20–45 s)

1. Transcreve o vídeo (`transcrever.mjs --audio <vídeo>`) e lê o texto todo.
2. Escolhe o momento com princípio, meio e fim que se perceba sozinho, que comece com a frase mais forte. Propõe 2–3 e espera pela escolha (ou escolhe tu se a pessoa disse "sem perguntas").
3. Corta com `cortar.mjs` (com `"audio": true`), em silêncios.
4. Composição 1080×1920: o vídeo reenquadrado no centro da ação (não esticado), legendas grandes acima do terço inferior (fora da zona dos botões: a base da legenda pelo menos 672 px acima do fundo), título nos primeiros 2 s.
5. Render, verificar.

## D. Texto → voz grátis da Google → caso B

1. A pessoa precisa de uma chave grátis do Google AI Studio (aistudio.google.com/apikey) guardada em `.env` como `GEMINI_API_KEY=…`. Ela é que a cria e cola; tu nunca a escreves nem a mostras.
2. Texto em `voz/texto.txt`, parágrafos separados por uma linha em branco (cada parágrafo é um pedido).
3. `voz-google.mjs --texto voz/texto.txt --saida estudio/assets/voz.wav --voz Kore` (mulher) ou `--voz Charon` (homem); `--estilo` muda o tom ("Calm documentary tone").
4. Pede à pessoa para ouvir antes de montar: sotaque, nomes próprios, siglas. Se uma palavra sair mal, escreve-a como se diz (ex.: "i-á" em vez de "IA") e gera só esse parágrafo outra vez.
5. Segue o caso B com `--guiao voz/texto.txt`.

## E. Pessoa a falar → vídeo limpo (venda, tutorial com cara, podcast, palestra)

1. Áudio da gravação: `ffmpeg -i bruto/<gravação>.mp4 -vn -ac 1 -ar 16000 estudio/assets/bruto.wav`. Transcreve **sem** `--guiao` (`transcrever.mjs --audio assets/bruto.wav`, dentro de `estudio/`).
2. `limpar.mjs --video ../bruto/<gravação>.mp4` → `plano_limpeza.json`, `assets/palavras_limpas.json` e `LIMPEZA.md`. Lê o relatório: pausas, "hãã" e frases recomeçadas (fica sempre a última tentativa). Se uma repetição era de propósito, tira-a do plano. Depois `cortar.mjs --plano plano_limpeza.json` → `assets/limpo.mp4` (com som, cortes em silêncio, sem estalos).
3. Lê `palavras_limpas.json` e marca os momentos: quando fala do produto, do ecrã, de um número, de passos.
4. Composição (16:9):
   - a pessoa em ecrã inteiro a abrir e a fechar;
   - quando fala do produto, do ecrã ou do gráfico, a pessoa encolhe para o canto (picture-in-picture, `hyperframes/references/overlays.md`, 28 px das bordas, cantos redondos, sombra suave) em 0,5–0,7 s com `power2.inOut`, e o material ocupa o ecrã;
   - volta a ecrã inteiro quando a frase acaba;
   - zoom suave (1,00 → 1,08) nos cortes de pausa, para o salto não se notar;
   - nome e preço do produto, contadores e passos presos às palavras (caso B, passo 5);
   - legendas palavra a palavra.
5. Podcast com 2 pessoas: em vez do canto, alterna o plano de quem fala, e os dois lado a lado nas trocas rápidas.
6. Render, verificar. No relatório, diz quantos segundos tiraste e quantos "hãã" e repetições.

## F. Cena 3D (5–15 s)

1. Lê `hyperframes/references/types/3d.md` e `runtimes.md` (Three.js com `hf-seek`: desenha sempre a partir do tempo, nunca do relógio).
2. **Three.js local, nunca de um CDN no render:** na pasta do subprojeto, `npm install three@0.170` e copia para `lib/` os ficheiros `node_modules/three/build/three.module.min.js` e `node_modules/three/examples/jsm/environments/RoomEnvironment.js` (com a licença). No `RoomEnvironment.js`, muda o import para `./three.module.min.js`. Carrega a cena com `<script type="module">` no `index.html` do subprojeto e espera pelo `compileAsync` antes de dar a cena por pronta. Na versão 0.170 as luzes usam unidades físicas: as intensidades são maiores do que nos exemplos antigos.
3. Modelo: primeiro, formas feitas em código (cilindros, caixas, texto 3D). Um modelo descarregado (.glb) ou texturas só de fontes com licença CC0 (ex.: Poly Haven), com o link e a licença em `material/CREDITOS.md`. Pergunta antes de descarregar.
4. **Vidro que parece vidro:**
   - `MeshPhysicalMaterial` com `transmission` 1, `thickness`, `ior` 1,5 e `roughness` baixa, mais um mapa de ambiente (`RoomEnvironment` + `PMREMGenerator`).
   - Líquido dentro de vidro: um objeto transparente esconde outro transparente que esteja por trás dele, por isso faz em duas passagens:
     - 1.ª passagem: tudo menos o vidro (fundo, pedestal, líquido) para uma render target.
     - 2.ª passagem: essa imagem num plano atrás de tudo (`renderOrder` −1, sem depth test), e depois o vidro e a tampa por cima.
     - Usa camadas (layers) diferentes e luzes em todas as camadas.
   - Líquido âmbar: `thickness` ~0,6, `attenuationDistance` ~0,85 (com valores mais baixos fica vermelho), e uma luz quente suave atrás. Uma luz azul atrás faz o âmbar parecer castanho.
5. Luz de estúdio (uma chave, um contra, um ambiente suave), câmara com um só movimento lento (órbita ou aproximação), fundo com as cores da marca.
6. Sem GPU, o render é mais lento: começa com uma demo de 3 s em `--quality draft`.
7. Render, verificar com `--sem-som` (nada parado: a câmara ou o objeto mexem-se sempre).

## G. Dados → gráfico animado (8–20 s)

1. Dados em `material/dados.csv` (data, valor). Escreve no ecrã de onde vêm ("Fonte: …") e a data. Nunca inventes números: se forem de exemplo, o ecrã diz "dados de exemplo".
2. Gráfico em SVG: a linha desenha-se da esquerda para a direita (stroke-dashoffset), o eixo entra primeiro, o último valor conta até ao número real, uma etiqueta marca o máximo ou a queda que importa.
3. Cores da marca: subida e descida com duas cores claras, nunca só vermelho e verde (daltonismo).
4. Render, verificar (os números no ecrã batem com o CSV).
