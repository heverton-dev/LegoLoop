# Anticorpos e Auditoria Frame a Frame — Rotas A, B, B2 e C vs Referência

> **Baseline de Referência (`hh-short-01/study/ref/study.json` + `frame_2.png`, `frame_12.png`, `frame_25.png`, `frame_42.png`):**
> Canal `@HeyHistorically` (`Rt6JZNOGlwU`) · `1080x1920`, `60 fps`, `motion=1.67`, `still_pct=17%`, `dark_lines=0.056`, `brightness=0.652`, `saturation=0.424`, `lufs=-15.4`.
> Características visuais da referência: traço preto grosso consistente, cel-shading limpo (`flat_fill=0.73`), personagens com mãos/dedos segurando props à frente do corpo (`frame_12.png`, `frame_42.png`), inserts circulares com seta de destaque (`frame_2.png`, `frame_25.png`), expressões faciais variadas e enquadramento sem cortes horizontais secos no torso.

---

## 1. Inventário de Assets do Google Flow (`0` créditos) — Uso vs Desperdício

Foram gerados **17 assets distintos** no projeto Flow (salvos em `flow-mcp-out/.../clip-21.jpeg` a `clip-38.jpeg`):
- **4 Sheets de Personagens:** `gros` (Jules Gros), `guigues` (Jean-Ferréol Guigues), `miner` (Garimpeiro), `official` (Oficial francês).
- **3 Cenários vazios:** `paris-cafe`, `studio`, `jungle`.
- **3 Stills pintados:** `still-map` (mapa Amapá/Brasil/Guiana), `still-proclaim` (mesa com decreto/lacre), `still-close` (mapa antigo detalhado com bússola).
- **3 Props isolados:** `prop-scroll` (pergaminho), `prop-gold` (pepita de ouro), `prop-stamp` (selo/carimbo).
- **4 Countryballs:** `ball-cunani`, `ball-brazil`, `ball-france`, `ball-switzerland`.

| Rota | Assets do Flow Utilizados | Assets do Flow Ignorados / Desperdiçados |
|---|---|---|
| **Rota A** | `gros`, `guigues`, `miner`, `official`, `paris-cafe`, `studio`, `jungle`, `still-map`, `still-proclaim`, `still-close`, `prop-scroll`, `prop-gold`, `prop-stamp` (13/17) | Os 4 countryballs (`ball-*`, exclusivos da Rota C). |
| **Rota B** | **0/17** (apenas áudio/legendas) | **Todos os 17 assets visuais do Flow** foram ignorados; usou apenas cilindros/esferas/caixas procedurais em Three.js. |
| **Rota B2** | **0/17** (apenas áudio/legendas) | **Todos os 17 assets visuais do Flow** foram ignorados; usou apenas cilindros/esferas/caixas procedurais no Blender. |
| **Rota C** | `ball-cunani`, `ball-brazil`, `ball-france`, `ball-switzerland`, `still-map`, `still-close` (6/17) | **11/17 ignorados:** todos os 4 personagens (`gros`, `guigues`, `miner`, `official`), os 3 cenários (`paris-cafe`, `studio`, `jungle`), `still-proclaim` e os 3 props (`scroll`, `gold`, `stamp`). |

---

## 2. Auditoria Minuciosa por Rota (Frame a Frame)

### 2.1 Rota A (`comparativo-cunani/route-a/renders/cunani-route-a.mp4`)
- **Métricas (`verify_benchmark.py`):** `30 fps` · `motion=0.88 [FAIL]` · `still_pct=24% [FAIL]` · `dark_lines=0.032 [FAIL]` · `brightness=0.691 [PASS]` · `saturation=0.364 [PASS]` · `lufs=-14.1 [PASS]` (**3/6 PASS**).
- **Observação nos frames (`audit_sheets/route-a_grid.jpg` + `make_spec.py`):**
  1. **Corte seco no peito/cintura em 5 de 9 planos (`t=1, 20, 33, 39, 56`):** os overlays frontais `paris-cafe-front.png` e `studio-front.png` (mesas/escrivaninhas) cortam `gros`, `guigues` e `official` numa linha horizontal reta na altura do colarinho/peito. Os personagens parecem bustos flutuando sem tronco nem braços.
  2. **Desaparecimento de braços e props (`t=1, 14, 20, 33, 39, 56`):** embora `make_spec.py` declare `holds` com `SCROLL`, `GOLD` e `STAMP` e `acts` (`wave`, `point`, `raise`, `stamp`), em `t=14` (`miner` na selva sem `front`) os braços estão escondidos/colados atrás do tronco e a pepita de ouro está no chão; atrás da mesa (`t=1, 20, 33, 39, 56`), os braços e props ficam oclusos pelo `front` da mesa.
  3. **Rig pobre e rigidez (`make_spec.py:4`):** usou `"rig": "r6"` em vez de `rig_geom`/articulação completa, resultando em `motion=0.88` (quase metade da referência `1.67`) e `still_pct=24%` (excesso de quadros parados nos `kind: "still"` de `5.7s`–`8.5s`).
  4. **Pontos positivos:** melhor fidelidade visual de **cenário e arte 2D** ao estilo ilustrado (café parisiense, selva, biblioteca, mapas detalhados) e legendas legíveis na zona inferior sem sobrepor rostos.

### 2.2 Rota B (`comparativo-cunani/route-b/renders/cunani-route-b.mp4`)
- **Métricas (`verify_benchmark.py`):** `60 fps` · `motion=1.44 [FAIL]` · `still_pct=9% [PASS]` · `dark_lines=0.176 [PASS]` · `brightness=0.497 [PASS]` · `saturation=0.555 [PASS]` · `lufs=-14.1 [PASS]` (**5/6 PASS**).
- **Observação nos frames (`audit_sheets/route-b_grid.jpg`):**
  1. **Personagens "cilíndricos" sem identidade:** cabeça esférica, tronco e braços em cilindros lisos sem textura do Flow (`gros`, `guigues`, `miner`, `official` não foram mapeados nem estilizados). Parecem bonecos de bloco primitivo, distantes do desenho 2D da referência.
  2. **Cortes severos de enquadramento (`t=1, 20, 39, 56`):** no `t=1s`, o segundo personagem na direita aparece **cortado pela metade** na borda direita; em `t=20s`, ambos ficam cortados nas laterais; em `t=39s`, o topo da cabeça e o rosto de ambos são **cortados fora da tela** pela câmera mal enquadrada.
  3. **Cenários pobres e repetitivos:** `t=8, 26, 48` usam exatamente o mesmo palco minimalista de chão bege com círculo vermelho e bandeira; na selva (`t=14s`), há apenas 2 árvores de esfera/cilindro e uma esfera amarela no chão representando ouro.
  4. **Iluminação escura e saturada:** `brightness=0.497` (bem abaixo da ref `0.652`) e `saturation=0.555` (acima da ref `0.424`), com sombras duras no rosto/chão.
  5. **Pontos positivos:** fluidez a `60 fps` (`still_pct=9%`), câmera 3D contínua e boa legibilidade das legendas.

### 2.3 Rota B2 (`comparativo-cunani/route-b2/renders/cunani-route-b2.mp4`)
- **Métricas (`verify_benchmark.py`):** `60 fps` · `motion=1.16 [FAIL]` · `still_pct=18% [PASS]` · `dark_lines=0.055 [PASS]` · `brightness=0.642 [PASS]` · `saturation=0.222 [FAIL]` · `lufs=-14.1 [PASS]` (**4/6 PASS**).
- **Observação nos frames (`audit_sheets/route-b2_grid.jpg`):**
  1. **Pior resultado visual geral (confirmando o feedback do usuário):** combina os mesmos bonecos cilíndricos e cortes laterais/superiores da Rota B (`t=1, 20, 39` com cabeças/rostos cortados na borda) com uma **paleta acinzentada e lavada** (`saturation=0.222`, metade da ref `0.424`). Os bonecos têm pele cinza-morta em vez de tom quente/claro.
  2. **Bandeira ilegível nos planos de mapa (`t=8, 26, 48`):** a câmera está quase perpendicular à bandeira, deixando-a reduzida a uma linha fina vertical de perfil — impossível ler o símbolo de Cunani.
  3. **Custo/Tempo desproporcional:** levou `15m59s` no Blender + `3m42s` no HyperFrames (`~19m41s` totais) para entregar qualidade inferior à Rota B e sem aproveitar nenhum asset do Flow.

### 2.4 Rota C (`comparativo-cunani/route-c/renders/cunani-route-c.mp4`)
- **Métricas (`verify_benchmark.py`):** `60 fps` · `motion=1.68 [FAIL — marginal 0.01 acima de 1.67]` · `still_pct=8% [PASS]` · `dark_lines=0.018 [FAIL]` · `brightness=0.734 [PASS]` · `saturation=0.373 [PASS]` · `lufs=-14.1 [PASS]` (**4/6 PASS**).
- **Observação nos frames (`audit_sheets/route-c_grid.jpg`):**
  1. **Melhor fluidez e ritmo (`motion=1.68` vs `1.67` da ref, `still_pct=8%`):** os countryballs saltam, quicam, mudam expressão de olhos (`t=8` França brava vs Brasil) e fazem fade/transição limpa (`t=48`), mantendo o olho do espectador engajado como nos vídeos de countryballs/animação rápida.
  2. **Ausência total de personagens humanos e cenários narrativos:** em todos os `59.2s` só existem **2 fundos** (`still-map` de `0–24s` e `still-close` de `24–59s`). Não aparecem o café parisiense, a selva do Amapá, o garimpeiro, Jules Gros, Guigues nem os selos/decretos.
  3. **Pequeno corte de título no topo (`t=26, 33, 39, 48, 56`):** a borda superior do mapa `still-close` ("CARTE DU TERRITOIRE CONTESTÉ...") aparece cortada pela metade no topo da tela por conta do zoom/pan.
  4. **Baixo `dark_lines` (`0.018` vs `0.056` da ref):** os mapas têm contorno fino e suave, faltando o traço cartunesco marcante da referência nos fundos/objetos.

### 2.5 Rota D (`comparativo-cunani/route-d/renders/cunani-route-d.mp4`) — Sem Anticorpos
- **Métricas (`verify_benchmark.py`):** `60 fps` · `motion=1.34 [FAIL]` · `still_pct=10% [PASS]` · `dark_lines=0.176 [PASS]` · `brightness=0.525 [PASS]` · `saturation=0.416 [PASS]` · `lufs=-14.1 [PASS]` (**5/6 PASS**).
- **Custo de Créditos Flow:** iniciou com **`1050` créditos** e terminou com **`1002` créditos** (`48` créditos gastos em `2` clipes `Omni 1.2 Flash 720p` de `8s` + `0` créditos nas `4` imagens do `flow_agent_images`).
- **Observação nos frames (`audit_sheets/route-d_grid.jpg`):**
  1. **Qualidade visual superior em todas as frentes:** personagens expressivos com mãos segurando pergaminho, pepita, decreto e carimbo (`t=1, 8, 20, 33, 48`), zero corte horizontal no torso e saturação (`0.416`) quase idêntica à referência (`0.424`).
  2. **Pequenos pontos de melhoria:** os 2 vídeos `Omni 1.2 Flash` saíram em `16:9` (`1280x720`) exigindo crop `9:16` (o que aproximou um pouco o chapéu do garimpeiro em `t=14s`), e os blocos `18–59.2s` usaram zoom/pan em stills `0`-créditos para respeitar o limite de `50` créditos.

---

## 3. Arquivo de Anticorpos (`AC-ROTAS`) — Regras para Correção e Rota D

- **AC-ROTAS-01 (Proibir corte horizontal de tronco por `front` na Rota A):**
  - *Causa:* `paris-cafe-front.png` e `studio-front.png` sobem demais (`collar_y=1060..1080`) e engolem peito, braços e props.
  - *Anticorpo:* Reduzir altura do `front` para no máximo `y >= 1320` (ou posicionar personagens **acima** da mesa com `collar_y <= 920` e `scale` ajustado), garantindo braços e mãos segurando `prop-scroll`, `prop-gold` e `prop-stamp` **à frente** do plano frontal, igual a `frame_42.png` da referência.
- **AC-ROTAS-02 (Exigir `rig_geom` + `armkit` e reduzir `still` longo na Rota A):**
  - *Causa:* `rig="r6"` + `still` de `5.7s–8.5s` derrubou `motion` para `0.88` e subiu `still_pct` para `24%`.
  - *Anticorpo:* Trocar `"rig": "r6"` por `rig_geom` com articulação de ombro/cotovelo/pulso + piscada/boca ativa e inserir micro-animações/inserts circulares com seta (estilo `frame_2.png` / `frame_25.png` da ref) sobre os `still`s para manter `motion >= 1.4` e `still_pct <= 18%`.
- **AC-ROTAS-03 (Proibir primitivos cilíndricos sem textura/personagem nas Rotas B e B2):**
  - *Causa:* Three.js e Blender usaram cilindros/esferas lisas e ignoraram os 17 assets do Flow.
  - *Anticorpo:* Toda cena 3D (B/B2) deve usar cenários reais/texturizados (`paris-cafe`, `jungle`, `still-map` como backdrops/planos 3D) e personagens com proporções estilizadas + shaders cel-shaded com saturação controlada (`0.38–0.46`, nunca cinza `0.222`), além de `safe margins` de câmera (`15%` de folga nas bordas) para nunca cortar cabeças (`t=1, 20, 39`).
- **AC-ROTAS-04 (Rota C híbrida: unir fluidez Countryball com cenários e personagens):**
  - *Causa:* Rota C venceu em fluidez (`motion=1.68`), mas usou apenas 2 mapas e 4 bolas, desperdiçando 11 assets do Flow.
  - *Anticorpo:* Intercalar nos cortes principais (`t=12.9`, `t=18.0`, `t=31.5`, `t=36.6`) os cenários `jungle`, `paris-cafe`, `studio` e `still-proclaim` com inserts circulares/props animados (`prop-gold`, `prop-scroll`, `prop-stamp`) e/ou bustos expressivos com o mesmo squash-and-stretch (`key.py`) da Rota C.
- **AC-ROTAS-05 (Enquadramento seguro de texto em mapas e UI):**
  - *Causa:* Topo do `still-close` cortou o título francês impresso no mapa (`t=26..56` na Rota C).
  - *Anticorpo:* Aplicar `scale >= 1.12` com `focus` abaixo da borda superior ou crop limpo quando a imagem-fonte tiver texto decorativo na margem.
- **AC-ROTAS-06 (Checklist pré-render para a Rota D):**
  - Antes de gastar créditos pagos na Rota D (`flow_generate`), validar que os prompts de vídeo preservam: (1) continuidade dos personagens (`gros`, `guigues`, `miner`, `official`), (2) enquadramento vertical `9:16` sem corte de cabeça na zona segura de legendas (`y < 1450`), (3) estilo cel-shaded 2D consistente com a referência (`dark_lines ~0.05`, `saturation ~0.42`).
- **AC-ROTAS-07 (Rota D v2 — `Veo 3.1 - Lite` `9:16` nativo sem fala em inglês):**
  - *Validado em `cunani-route-d-v2.mp4` (`1002 -> 952` créditos, `50` gastos):* `model: "Veo 3.1 - Lite"` + `max_credits: 12` + `aspect_ratio: "9:16"` elimina cortes de crop, entrega `motion=2.00` (acima da ref `1.67`) e elimina falas em inglês usando `"mouth closed, silent expressive acting"` (sem termos negativos proibidos pelo playbook).
  - *Nota operacional:* `scene-10` consumiu `10` créditos no servidor, mas falhou no clique do menu de download (`"Flow's tile menu did not open."`); foi substituída com `0` créditos por `scene-16.jpeg` (`9:16` Ken Burns). Thumbnail `16:9` (`thumbnail-16x9.png`) e CTA final (`t=55.0..59.2s`) custaram `0` créditos.
- **AC-ROTAS-08 (Rota D2 Pura — Consistência de Estilo 01 + SFX Nativos + Sincronia Fala-Cena):**
  - *Validado em `cunani-route-d-v2-pura.mp4` (`0` créditos extras; `clip-01.mp4` recuperado via `flow_assets` + `flow_download`):*
  - **Regra de pureza visual:** Nunca misturar stills de estilos diferentes (`Estilo 03 quadrinhos-flow-stills` ou `Estilo 02 rota-d1-omni`) dentro de um vídeo do **Estilo 01 (`rota-d2-veo`)**; até o CTA final deve usar pergaminho dourado e selo de cera no mesmo estilo (`biblioteca_estilos.md`).
  - **Regra de áudio SFX:** Sempre preservar os canais estéreo nativos (`48kHz`) gerados pelo `Veo 3.1 - Lite` e mixá-los com `voice.wav` usando `sidechaincompress` (`threshold=0.025`, `ratio=4`, `loudnorm=-14`).
  - **Próximo formato em estudo (Página Viva / Storyboard Animado):** Folha de quadrinho/jornal `9:16` ou `16:9` usando os primeiros frames dos clipes como thumbnail/gancho, com câmera GSAP dando zoom-in no quadro ativo, reprodução animada, freeze no último frame e zoom-out para o quadro seguinte.
- **AC-ROTAS-09 (Sem nomes próprios de figuras históricas nos prompts do Flow):**
  - *Causa (`hh-short-02`):* Incluir `"James Harden-Hickey"` nos prompts de cena disparou o bloqueio `"This prompt might violate our policies about generating prominent people"` no Google Flow.
  - *Anticorpo:* Nunca colocar nomes próprios de pessoas reais ou figuras históricas no prompt de imagem/vídeo do Flow; usar exclusivamente arquétipo + ficha visual fixa (idade, bigode, corte, cor do traje).
- **AC-ROTAS-10 (Geração obrigatória de `captions.html` a partir do `words.json` do episódio):**
  - *Causa (`hh-short-02`, render v1):* Copiar `compositions/captions.html` de outro episódio (`hh-short-01` Cunani) queimou legendas totalmente diferentes da narração de Trindade.
  - *Anticorpo:* É proibido reutilizar `captions.html` estático de outro projeto. Todo episódio deve executar `gen_captions.py` lendo exclusivamente seu próprio `assets/words.json` (gerado a partir de `voice.wav` via `whisper-cli`) antes da renderização e validar o texto queimado na grade visual pós-render.
- **AC-ROTAS-11 (Dois enquadramentos por clipe `Veo` de `8s` + cortes `3–4s` 100% animados):**
  - *Causa (`hh-short-02`):* Manter o mesmo enquadramento por `8–9s` reduz o ritmo de retenção; intercalar imagens estáticas derrubaria o `motion`.
  - *Anticorpo:* Em todo prompt `Veo 3.1 - Lite` (`8s`), especificar dois beats visuais no mesmo plano contínuo (`0.0–4.0s` plano aberto/médio -> `4.0–8.0s` detalhe ou mudança de ângulo de câmera) para fatiar os `5` clipes em `10–12` tomadas de `3–4s` com 100% de movimento animado dentro dos `50` créditos.
- **AC-ROTAS-12 (Thumbnail com `reference_images` de quadro do vídeo):**
  - *Causa (`hh-short-02`):* Gerar a thumbnail por texto puro alterou o rosto do protagonista em relação aos clipes.
  - *Anticorpo:* Extrair 1 frame nítido do protagonista nos clipes gerados e passá-lo em `reference_images` no `Nano Banana` (`0` créditos) para travar a identidade visual da thumbnail.
- **AC-ROTAS-13 (Isolamento obrigatório de projeto no Google Flow por episódio):**
  - *Causa (`hh-short-03`):* O `flow_generate` publica sempre no projeto Flow aberto no navegador (`flow.google.com/project/<id>`); passar um nome de pasta diferente em `project` altera apenas o diretório local (`flow-mcp-out`), não cria projeto novo na nuvem.
  - *Anticorpo:* Antes de disparar `flow_generate` de um novo episódio, validar via `flow_status` que `flow.url` aponta para um `project/<id>` novo e exclusivo; se ainda estiver no projeto do episódio anterior, pausar e solicitar a abertura de um **Novo Projeto** no Google Flow.
- **AC-ROTAS-14 (Clean Feed sem legenda queimada + SRT limpo agrupando sub-tokens BPE):**
  - *Causa (`hh-short-03`):* Ler `tokens` crus do `whisper-cli -ojf` em `words.json` quebrou palavras na legenda (`"A FRAN ÇA"`, `"IS DEN"`) e queimar legenda no vídeo polui a arte.
  - *Anticorpo:* Sempre agrupar sub-tokens BPE (juntando todo token cujo `text` não começa com espaço ao token anterior), alinhar a grafia ao `script.txt`, exportar `subtitles.srt` padrão e renderizar o vídeo final **sem legenda queimada** (`clean feed`) para upload nativo de `.srt` no YouTube e legenda nativa no Reels.
- **AC-ROTAS-15 (Trava de escala entre personagens e cores exatas da Bandeira do Brasil):**
  - *Causa (`hh-short-03`, `scene-01` e `scene-02`):* Pescador em bote no primeiro plano apareceu gigante/desproporcional em relação ao barco vizinho; bandeira brasileira no navio saiu com faixa vermelha inexistente no topo.
  - *Anticorpo:* Em cenas com múltiplos barcos ou figuras em profundidades próximas, explicitar `"anatomically proportional human scale across all boats, natural perspective"`; ao incluir bandeira do Brasil, explicitar `"authentic Brazilian flag strictly green, yellow diamond, and blue globe only, no red color on the flag"`.
- **AC-ROTAS-16 (Proibição de termos estáticos e exigência de movimento contínuo + câmera dinâmica no Veo):**
  - *Causa (`hh-short-05`, lote v1):* Prompts com adjetivos estáticos (`anchored calmly`, `resting`, `aimed steadily`, `standing alone`) geraram clipes quase congelados (`mean_diff < 0.5`).
  - *Anticorpo:* Proibir termos estáticos nos prompts do `Veo 3.1 - Lite`; exigir verbo de ação contínua (ondas quebrando, fumaça densa subindo, mãos escrevendo, chamas oscilando) e movimento explícito de câmera (`dolly`, `tracking`, `pan`, `tilt`, `crane`) em `SHOT A` e `SHOT B`, validando `mean_diff >= 0.8` antes da montagem.
- **AC-ROTAS-17 (Unicidade de mãos e objetos em plano-detalhe):**
  - *Causa (`hh-short-05`, `0:30` `scene-03 SHOT B`):* Close de escrita gerou duas mãos simultâneas segurando duas canetas diferentes escrevendo ao mesmo tempo.
  - *Anticorpo:* Em planos-detalhe de escrita ou manipulação de objeto, especificar `"only one single right hand holding one single fountain pen writing swiftly, left hand resting empty or absent from frame"` e incluir negativo `"two hands, two pens, duplicate hands, extra fingers"`.
- **AC-ROTAS-18 (Proibição de colisão física / atravessamento de geometria):**
  - *Causa (`hh-short-05`, `0:07` `scene-01 SHOT B`):* Pernas de marinheiros em plano baixo atravessaram visualmente a barra de madeira do convés.
  - *Anticorpo:* Evitar personagens caminhando colados a corrimãos ou vigas em plano baixo fechado; priorizar objeto isolado em espaço aberto ou personagens com folga clara de obstáculos, incluindo negativo `"clipping through wood, intersecting geometry, legs passing through rails"`.
- **AC-ROTAS-19 (Separação limpa e escala consistente de figurantes em estruturas e maquinários):**
  - *Causa (`hh-short-05`, `0:19` `scene-02`):* Figurante secundário apareceu em escala reduzida fundido à lateral da torre metálica do canhão, com cordas cruzando e se fundindo às rodas de bronze.
  - *Anticorpo:* Em cenas com maquinário complexo, cordames ou torres metálicas, limitar a contagem explícita de personagens em primeiro plano (`"exactly two foreground sailors"`), proibir figurantes de fundo em plataformas estreitas e incluir `"consistent human scale, clear spatial separation from metal turret and ropes, no tiny merged background figures, no ropes clipping through wheels"`.
- **AC-ROTAS-20 (Lock Exclusivo Global do Google Flow contra Paralelismo entre Sessões):**
  - *Causa (sessões paralelas de `legoloop-pagina-viva-v1`):* Duas sessões simultâneas usaram o mesmo `flow-mcp` (Chrome porta `9222`), misturando cenas da Dança da Peste de Estrasburgo e do Dilúvio de Melaço dentro do mesmo `flow.google.com/project/<id>`.
  - *Anticorpo:* Etapas locais (estudo, roteiro, Kokoro, Whisper, HyperFrames) podem rodar em paralelo, mas o acesso ao Google Flow é **estritamente serializado**: (1) adquirir lock atômico em `%TEMP%\legoloop-flow.lock` antes de iniciar o Cluster 4 (se ocupado por outro episódio, pausar e aguardar); (2) registrar `flow_project_id -> slug` em `%TEMP%\legoloop-flow-projects.json` e abortar se o `project/<id>` atual já pertencer a outro episódio; (3) validar `flow_status` antes de **cada** chamada `flow_generate` e liberar o lock no `finally`.
- **AC-ROTAS-21 (Nascimento Canônico de Projetos no Flow e Artefatos Padronizados):**
  - *Causa:* Projetos no Google Flow nasciam com nome automático de data/hora (`dez. 12 - ...`) ou duplicados (ex.: `elenco-bento-tamandua` separado de `elenco-mascotes-neutros`), enquanto arquivos de entrega e intermediários ficavam espalhados com nomes variados.
  - *Anticorpo:* (1) Ao criar ou reaproveitar um projeto no Flow, **renomeá-lo imediatamente** na UI para o identificador canônico (`ep-NNN-slug-kebab` ou `elenco-mascotes-neutros`) antes de disparar `flow_generate`; (2) nunca criar projeto duplicado para um ativo faltante de grupo já existente (reaproveitar o `project/<id>` registrado); (3) salvar sempre os artefatos com nomes canônicos: ativos em `03-ativos/` (`scene-01..05.mp4`, `voice.wav`, `words.json`, `thumbnail_*`), intermediários/QC em `04-montagem/` e entrega limpa em `05-entrega/ep-NNN-slug-kebab.mp4`, `ep-NNN-slug-kebab.srt`, `thumbnail-16x9.*` e `thumbnail-9x16.*`.
- **AC-ROTAS-22 (Voz Padrão Kokoro `pm_santa` Modulada Obrigatória e Trava Comercial):**
  - *Causa:* Síntese com `speed=1.08` e pausa `0.25s` constantes achatava a curva emocional da narração e não propagava emoção por segmento para `words.json`; motores alternativos locais como `F5-TTS-pt-br` possuem licença `cc-by-nc-4.0`.
  - *Anticorpo:* (1) Validar `kokoro` + `pm_santa` no Passo 0 via `scripts/preflight_env.py` + `requirements.txt` como requisito *sine qua non*; (2) gravar sempre com `tools/voice_kokoro_modulado.py` lendo `02-roteiro-voz/roteiro_voz.json` + `biblioteca/voz/presets.json`, emitindo `voice.wav`, `voice_segments.json`, `words.json` (com `emotion` e `segment_id`) e `.srt` limpo; (3) usar `Edge TTS`, `Qwen3-TTS-0.6B-Base` ou `F5-TTS-pt-br` apenas sob pedido explícito, bloqueando `F5-TTS-pt-br` em produções monetizadas.
