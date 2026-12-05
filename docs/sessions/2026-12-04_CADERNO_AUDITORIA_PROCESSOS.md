# Caderno de Auditoria de Processos — `legoloop-auditoria-processos`

> **Data:** 2026-12-04
> **Processo auditado:** `legoloop-conexao-artes` (`processos/legoloop-conexao-artes/pipeline.dag.json`)
> **Objetivo:** Registrar passo a passo o rito de auditoria humana de Processos do LegoLoop, acertos, falhas e melhorias para gerar a skill `legoloop-auditoria-processos`.

## 1. Rito Definido pelo Operador
1. **Passo 0 — Visão Geral do Processo:** Explicar em prosa clara e bem diagramada o que é o Processo, para que foi criado, qual dor atende, como resolve e a anatomia de suas etapas. **Pausa para leitura e autorização.**
2. **Loop por Nó (1 de cada vez):**
   - **Antes da execução:** Explicar o nó em prosa sucinta (dependências, entradas, processamento, saídas, gate, executor, isolamento, timeout e parâmetros da DAG). **Pausa para autorização.**
   - **Execução:** Rodar apenas o nó autorizado.
   - **Pós-execução:** Explicar em um parágrafo o que o nó entregou e os caminhos exatos dos artefatos. **Pausa para auditoria do operador.**
3. **Tags do Caderno (aplicação em lote ao final, salvo `[BLOQUEANTE]`):**
   - `[CORRECAO]`: falha estrutural na DAG, schema, script ou contrato que deve ser corrigida no lote final.
   - `[APRENDIZADO]`: melhoria de método, fluxo ou experiência identificada durante a auditoria.
   - `[ANTICORPO]`: regra preventiva para nunca repetir o erro (vira anticorpo do processo ou da skill).
   - `[BLOQUEANTE]`: falha que impede o próximo nó de rodar e exige correção imediata.
4. **Fechamento da Auditoria:** Aplicar o lote de correções no Processo auditado e gerar a skill `skills/legoloop-auditoria-processos/SKILL.md`.

## 2. Achados Prévios Já Registrados (Pré-Rito)
- `[ANTICORPO]` Nunca montar PSD antes da aprovação visual da Folha de Seleção de Ativos (Stop-Gate H3).
- `[ANTICORPO]` Nunca escolher foto de produto no chute: fotos frontais vs anguladas mudam a proporção na peça.
- `[CORRECAO]` Ordenar chaves da DAG de forma lógica (`id`, `name`, `type`, `nature` no topo) — já aplicado em `pipeline.dag.json`.
- `[APRENDIZADO]` Folha visual em grade com códigos (`M1..M4`, `S1..S3`, etc.) acelera a escolha humana sem abrir 16 arquivos.
- `[CORRECAO]` Auto-detecção de `photocraft-cli.exe` e `ESTEIRA_FONTES` no Windows — já aplicado nos scripts.

## 3. Diário da Auditoria (em andamento)
- **Passo 0 (Visão Geral):** Pasta `novembro-2026` zerada. Visão geral apresentada e aprovada pelo operador.
- **Nó 1 (`n01_briefing`) — Achados:**
  - `[CORRECAO]` `n01_briefing` tem `context_in: []` na DAG, mas precisa de inputs do usuário (fase, planilha, referências). Criar nó anterior `n00_entrevista` (interativo) gravando `00-briefing/inputs-entrevista.json` como `context_in` de `n01_briefing`.
  - `[APRENDIZADO]` Na skill `legoloop-auditoria-processos`, sempre verificar no primeiro nó se a coleta interativa de inputs iniciais está explícita na DAG.
  - `[APRENDIZADO]` O nó `n00_entrevista` deve produzir um artefato único `00-briefing/inputs-entrevista.json` compatível com os três vértices (CLI via `--var` ou prompt, Chat interativo e formulário do Studio), servindo de `context_in` obrigatório para `n01_briefing`.
  - `[APRENDIZADO]` Memória de execução (`processos/legoloop-conexao-artes/memoria_execucao.json` e `<projeto>/AAAA-MM-DD_memoria-execucao.json`): deve ser atualizada ao fim de cada nó (`etapa_atual`, `proximo_passo`, artefatos e status dos Stop-Gates) para garantir retomada exata por CLI, Agente/Chat ou Studio em caso de pausa ou falha.
  - **Execução de `n01_briefing` (+ Etapa 0R):** Executado com 8 referências enviadas (`ref-01.jpg..ref-08.jpg`) e planilha de novembro. Entregues `inputs-entrevista.json`, `2026-12-04_ficha-reinterpretacao-0r.md`, `2026-12-04_ofertas-novembro.json`, `2026-12-04_ficha-campanha.md` e `2026-12-04_memoria-execucao.json`.
  - `[APRENDIZADO]` Quando há referências na entrevista, a Etapa 0R (Ficha de Reinterpretação) deve rodar dentro/antes do briefing para separar o que preservar (estrutura das 6 frentes) do que descartar (dourado > 5%, erros ortográficos de IA, fundo ruidoso).
  - `[ANTICORPO]` Nunca aceitar texto gerado por IA em referências sem checar ortografia e texto legal exato (`resevrvados`, `trabaho` detectados nas referências).
- **Nó 2 (`n02_conceito`) — Achados:**
  - `[CORRECAO]` `context_in` declara apenas `00-briefing/briefing.json`; alinhar no lote final para refletir os artefatos reais (`ficha-campanha.md`, `ofertas-novembro.json` e `ficha-reinterpretacao-0r.md`).
  - `[APRENDIZADO]` Além do JSON `01-conceito/rota-escolhida.json`, `n02_conceito` deve gerar uma prévia visual comparativa em PNG das 3 rotas para o usuário escolher no Stop-Gate H2.
  - `[CORRECAO]` Não existe script dedicado para a Etapa 2 em `scripts/`: hoje a LLM define as 3 rotas de forma criativa e usa Python/Pillow (ou PhotoCraft) manualmente para desenhar a prévia. Criar script determinístico `gerar-previa-conceito.py` (ou usar PhotoCraft) para separar criação de parâmetros (LLM) da renderização da prévia (motor determinístico).
  - `[APRENDIZADO]` Papel das referências na Etapa 2 (`n02_conceito`): a Ficha 0R guia a estrutura de leitura, agrupamento das ofertas e blocos de CTA das 3 rotas, filtrando violações (dourado > 5%, fundo ruidoso).
  - `[CORRECAO]` Regra de motor gráfico: usar sempre `photocraft-cli.exe` como motor primário (gera PSD em camadas + PNG) e Python/Pillow apenas como fallback ou para folhas de contato/auditoria. Remotion (`still`) não substitui o PhotoCraft porque não exporta PSD editável em camadas.
  - `[CORRECAO]` Padrão oficial de `n02_conceito`: renderizar as 3 rotas (`rota-A.png`, `rota-B.png`, `rota-C.png`) diretamente via `photocraft-cli.exe` usando o esqueleto da referência (Etapa 0R) + design system, e gerar 1 prancha comparativa lado a lado (`2026-12-04_rotas-comparativo.png`) para o Stop-Gate H2.
  - **Execução de `n02_conceito`:** Renderizadas 3 rotas via `photocraft-cli.exe` (`ROTA_A/B/C_CODE=0`, zero avisos) + `2026-12-04_rotas-comparativo.png`. Achado visual na inspeção: topo dos implantes encosta levemente no subtítulo central; fácil de ajustar na etapa final reduzindo ou descendo o par de implantes.
  - **Auditoria H2 do Operador (Reprovado com Feedback):**
    - `[ANTICORPO]` Todos os cards da mesma grade devem ter exatamente o mesmo tamanho e borda fina (`<= 1 px`), nunca tamanhos diferentes ou bordas grossas.
    - `[ANTICORPO]` Não posicionar produto sobrepondo cards ou subtítulo sem plano e perspectiva; aplicar sombra de contato por objeto, luz/halo e textura.
    - `[APRENDIZADO]` Incluir gradiente `preto (#0D0D0D) -> azul (#0A3A7A) -> preto (#0D0D0D)` e rodar checagem de contraste `>= 8:1` já nas rotas do `n02_conceito`.
    - `[APRENDIZADO]` Em Stop-Gate reprovado, o rito da skill `legoloop-auditoria-processos` deve registrar o feedback como anticorpo e re-executar o mesmo nó antes de avançar.
    - `[ANTICORPO]` Título de destaque obrigatório: nunca usar título pequeno em peso e cor únicos; aplicar tamanho amplo (`>= 72 px`) com diferenciação por run (`Light #FFFFFF` + `ExtraBold #D9BC6E`, eixos `[peso, largura]`).
    - `[ANTICORPO]` Princípios integrais de design gráfico (respiro `>= 40%`, hierarquia visual/tipográfica, blocagem uniforme, luz e sombra por objeto, textura, perspectiva de planos e contraste `>= 8:1`) devem ser aplicados de primeira já no `n02_conceito`, sem esperar correção humana.
  - **Re-execução de `n02_conceito` (v2):** Renderizadas 3 rotas via `photocraft-cli.exe` (`ROTA_A/B/C_CODE=0`, zero avisos) com gradiente 3 paradas, cards `280x320` uniformes borda `1 px`, sombras de contato, luz e implantes em dois planos. Achado na inspeção visual: `type.setStyle` com `start/end` deixou `"COMBOS EXCLUSIVOS"` todo dourado; verificar sintaxe exata de runs parciais no `photocraft-cli.exe` na Etapa 4.
  - **Aprovação Stop-Gate H2:** Operador escolheu **Rota C** (Editorial Minimalista Escuro). Ajustes registrados para Etapa 4: `"COMBOS"` em ExtraBold dourado (`#D9BC6E`) + `"EXCLUSIVOS"` em Light branco (`#FFFFFF`), e subtítulo maior (`>= 30 px`) mais próximo do título.
    - `[ANTICORPO]` Quando o operador aprova uma rota com ajustes no H2, renderizar e mostrar a rota ajustada antes de avançar para o `n03_key_visual`.
    - `[BLOQUEANTE]` Descoberta técnica crítica no Windows: `C:\Windows\Fonts` tinha apenas `Roboto-Regular.ttf`, fazendo o `photocraft-cli.exe` renderizar `weight: 900` e `300` sempre como `400`. O pré-voo do Processo precisa garantir que `Roboto[wdth,wght].ttf` e `JetBrainsMono[wght].ttf` estejam instaladas no SO (`%LOCALAPPDATA%\Microsoft\Windows\Fonts`), não apenas em `ESTEIRA_FONTES`.
    - `[APRENDIZADO]` Proposta do Operador — **Inventário/Biblioteca Versionada de Componentes de Design**: manter catálogo hasheado e versionado de componentes já validados (cards, botões, títulos, tabelas, composições 1/2/N produtos, backgrounds, luz, sombra, textura). Na Etapa 0R ou Etapa 2, o agente consulta esse inventário para reusar peças aprovadas ou registrar novas evoluções.
      - Local físico definido: dentro de `F:\02--imagens-de-produtos\` (ex.: `00--biblioteca-design\` com subpastas organizadas por categoria: `cards/`, `botoes/`, `titulos/`, `fundos/`, `luz-sombra/`, `composicoes/`, `fontes/`, `tabelas/`).
      - Indexação: **SQLite FTS5 + SHA-256** (mesmo padrão de `00--catalogo\2026-12-04_catalogo-produtos.sqlite`) permitindo busca rápida pelo agente e promoção automática de componentes após campanha aprovada.
- **Nó 3 (`n03_key_visual`) — Execução:** Gerada folha visual com 20 ativos recortados (`M1..M4`, `S1..S3`, `I1..I3`, `P1..P2`, `F1..F4`, `C1..C4`) e hashes SHA-256 em `02-key-visual/2026-12-04_catalogo-candidatos.json`.
  - `[CORRECAO]` `n03_key_visual` também não tem script próprio em `scripts/` para montar a folha visual automaticamente a partir do SQLite FTS5; criar `gerar-folha-ativos.py` na refatoração.
  - **Aprovação Stop-Gate H3 & Achados:** Operador aprovou a sugestão (`M4, S3, I3, P1, F3, C1`) e definiu três regras permanentes:
    - `[APRENDIZADO]` A Etapa 3 (`n03_key_visual`) deve sempre apresentar uma sugestão técnica justificada de quais códigos escolher.
    - `[APRENDIZADO]` Pós-escolha H3: persistir `2026-12-04_folha-selecao-aprovada.png` mantendo o fundo azul padrão (`#0E1522`) em todos os cards, destacando escolhidos apenas com borda e tag verde (`#22C55E`) e deixando não-escolhidos em P&B esmaecido.
    - `[APRENDIZADO]` Preferir ativos individuais recortados (ex.: `implante-esq`/`dir` em vez de par único; `C2/C3/C4` em vez de grupo `C1`) quando houver composição em planos e perspectiva, preservando o pixel-hash do G11 e sombra individual por objeto.
- **Nó 4 (`n04_arte_final`) — Execução & Achados:**
  - `[CORRECAO]` `lote-combos.sh` na DAG ainda chama `gerar-spec-combo.py` da campanha anterior; precisará consumir `00-briefing/`, `01-conceito/` e `02-key-visual/selecao-produtos.json`.
  - `[CORRECAO]` G06 (viúvas), G07 (`#080A0F`/`#E8D48B` fora de `cores_texto`), G08 (`06_LOGO-CONEXAO` em `y=96` < 100) e G10 (herói 782px) reprovaram na auditoria automática.
  - `[ANTICORPO]` Conflito descoberto entre Rota C aprovada pelo operador (`#080A0F -> #0E2D63 -> #080A0F`) e o gate **G13** (`regras-gate.json` exige gradiente monotônico claro->escuro sem subidas). Na refatoração, G13 deve aceitar perfis de gradiente aprovados no Conceito H2.
  - `[ANTICORPO]` **Fidelidade absoluta ao Conceito aprovado (H2 -> Etapa 4):** Nunca alterar posição, escala ou ângulo dos produtos aprovados na Rota do H2 ao gerar a Arte Final da Etapa 4. A Etapa 4 herda o arquivo `.json` da Rota aprovada e altera apenas a tag e os textos de versão (preço/benefício).
  - `[CORRECAO]` **Inversão de ordem na DAG (`n02_conceito` vs `n03_key_visual`):** É ilógico gerar as 3 rotas visuais (`n02_conceito`) antes de escolher as fotos dos produtos na Folha Visual (`n03_key_visual`). Na refatoração, inverter a ordem para: `n01_briefing` -> **Seleção de Ativos / Folha Visual (com sugestão)** -> **Conceito (3 rotas já com os ativos escolhidos)** -> `n04_arte_final`.
  - `[APRENDIZADO]` **Contrato de Herança (Etapa 4):** A Etapa 4 deve fazer apenas o *merge* determinístico de 3 fontes: `Briefing JSON` (textos/preços/datas), `Seleção JSON` (ativos) e `Conceito JSON` (layout e camadas visuais).
  - `[ANTICORPO]` **Gate de Preservação de Composição H2->Etapa 4:** Criar checagem automática comparando bounding boxes e hashes dos produtos/cards entre a rota aprovada no H2 e os PSDs gerados na Etapa 4, bloqueando desvios antes de exibir ao operador.
  - `[CORRECAO]` **Parametrização de Nomes pelo Slug:** Os nomes dos PSDs/PNGs da Etapa 4 devem derivar do `slug` da campanha em `inputs-entrevista.json` (`<data>_<slug>-preco.psd`, `<data>_<slug>-beneficio.psd`), eliminando nomes fixos de campanhas anteriores.
- **Nó 5 (`n05_refinamento`) — Execução:** Executado sem alterações manuais nos PSDs; gravado `04-refinamento/psd-revisado.json` apontando para os dois PSDs/PNGs aprovados de `03-arte-final/`.
  - `[APRENDIZADO]` **Papel do `n05_refinamento`:** Este nó é a janela opcional para o humano abrir o `.psd` no Photoshop/PhotoCraft e ajustar camadas; ao retornar, `comparar-psd.py` + `absorver-edicao.py` extraem o diff para aprendizado contínuo. Quando não há ajuste manual, o nó apenas carimba `psd-revisado.json` e avança.
  - `[APRENDIZADO]` **Prancha visual de auditoria no `n05_refinamento`:** O nó 5 deve sempre gravar em `04-refinamento/` uma prancha PNG comparativa (antes vs depois lado a lado quando houver edição manual, ou espelho validado quando não houver), garantindo acesso visual imediato na pasta da etapa.
- **Nó 6 (`n06_desdobramento`) — Execução & Achados:**
  - Executado desdobramento via `photocraft-cli.exe` para 4:5 (`feed`) e 1:1 (`quadrado`) nas versões `preco` e `beneficio`, além da exportação JPG por canal (`whatsapp-story`, `instagram-feed`, `linkedin`) e gravação de `05-desdobramento/canais-exportados.json` (6 artefatos, exit 0).
  - `[CORRECAO]` `2026-12-04_exportar-canais.sh` aponta para `photocraft-cli` Linux hardcoded, glob com data fixa `2026-12-04_*-story.psd` e não gera `05-desdobramento/canais-exportados.json` exigido na DAG.
  - `[CORRECAO]` `2026-12-04_desdobrar-formato.py` comprime largura (`px`/`t`) de forma genérica; em grades de 3 cards na largura 1080 px, o desdobramento 4:5 e 1:1 deve preservar a largura útil dos cards (`280 px`) e adaptar apenas alturas, margens verticais e escala do herói.
  - `[ANTICORPO]` **Proporção do Herói no Desdobramento (4:5 e 1:1):** Nunca aplicar fator de escala uniforme ao desdobrar 9:16 para 4:5 ou 1:1; manter herói dominante (`>= 88%` no 4:5 e `>= 82%` no 1:1) e compactar os cards (`175 px` no 4:5 e `152 px` no 1:1) para que o texto nunca roube o foco dos produtos.
  - `[APRENDIZADO]` **Inspeção Visual Pós-Desdobramento:** A checagem via `read_file` após o desdobramento detectou colisão da 3ª linha do Combo 03 com o preço no 1:1 e permitiu corrigir a altura do card antes da entrega ao operador.
  - `[ANTICORPO]` **Centralização Ótica do CTA e Margem Superior:** Em botões tipo pílula, usar sempre `align: "center"` com `x` no centro exato da forma (`rect.x + rect.w/2`) e `y` no centro ótico vertical, evitando alinhamento à esquerda que sobra espaço vazio à direita. Manter logo e tag de campanha com margem superior `>= 84 px` (1:1) e `>= 102 px` (4:5).
- **Nó 7 (`n07_pacote`) — Achados:**
  - `[CORRECAO]` `2026-12-04_empacotar-entrega.py` exige 3 argumentos (`<pasta> <AAAA-MM-DD> <nome>`), mas a DAG passa apenas `${PROJETO}`.
  - `[CORRECAO]` `empacotar-entrega.py` procura specs/PSDs apenas em `03-arte-final/` com glob `*_spec-*.json`, busca exportações em `05-exportacao/` (em vez de `05-desdobramento/canais/`), usa caminho Linux hardcoded para PhotoCraft e grava `D_manifesto-entrega.json` em vez de `07-entrega/manifesto.json` esperado pela DAG.
  - `[CORRECAO]` `empacotar-entrega.py` lê fontes de `~/.fonts` quando `ESTEIRA_FONTES` não está definido; precisa auto-detecção da pasta de fontes do Windows/projeto.
  - **Auditoria do Operador no Nó 7 — Achados Críticos:**
    - `[CORRECAO]` **Manifesto único:** `manifesto.json` vs `D_manifesto-entrega.json` foi duplicidade entre DAG e script legado; padronizar apenas `YYYY-MM-DD_manifesto-entrega.json` (Lei 19).
    - `[CORRECAO]` **Storyboard legível:** Miniaturas em grade única ficaram pequenas; gerar storyboard com miniaturas grandes (ex.: 2-3 peças por linha ou páginas separadas por formato/versão no PDF e JPG).
    - `[CORRECAO]` **Capa da Campanha obrigatória:** Faltou gerar a Capa da Campanha nas duas versões (`com-preco` e `sem-preco`) e nos três formatos (`9:16`, `4:5`, `1:1`).
    - `[ANTICORPO]` **1 Projeto = 1 Campanha = 1 Capa (Campanha vs Promocional):** Cada projeto representa uma campanha completa (ex.: Aniversário ou Black Friday) com nome, fase e slogan próprios. Toda campanha possui **uma única Capa** (em `9:16`, `4:5` e `1:1`, `com-preco` e `sem-preco`) exibindo o **nome e slogan da campanha inteira**, nunca o título de um promocional isolado. Os múltiplos promocionais da planilha vêm na sequência da capa.
    - `[CORRECAO]` **Cobertura integral da planilha:** A planilha de novembro tem múltiplos promocionais (`7 combos_gerais` + `clientes_novos_combos` + unitários em `2026-12-04_ofertas-novembro.json`), mas apenas 1 promocional (`clientes_novos_combos`) foi gerado. A Etapa 4 deve gerar a campanha inteira (todos os promocionais + capa).
    - `[CORRECAO]` **Organização da entrega (`07-entrega/`):** Estruturar `com-preco/` e `sem-preco/` como pastas principais, e dentro de cada uma as subpastas `9x16/`, `4x5/` e `1x1/` contendo capa + artes daquele formato.
    - `[CORRECAO]` **Ordem do Scaffold do Projeto:** Inverter `processo` para o último diretório (`08-processo` depois de `07-entrega` e aprovação da diretoria), pois só recebe artefatos de aprendizado ao final da campanha.
    - `[APRENDIZADO]` **PNG vs JPG Q90 na entrega final:** Manter ambos os formatos (PNG lossless ~2 MB para arquivamento/LinkedIn/WhatsApp Documento e JPG Q90 ~330 KB, ~16% do tamanho, para publicação rápida sem recompressão agressiva) organizados dentro de `com-preco/<formato>/` e `sem-preco/<formato>/`.
    - `[DECISAO]` **Arquitetura Unificada (Capa integrada + 1 PSD com 3 Pranchetas + Novo Scaffold):**
      1. **Capa como peça-mestre:** A capa (`00_capa`) não é etapa isolada; nasce no briefing (título/slogan) e passa por arte final, auditoria, refinamento H4 e desdobramento junto aos promocionais.
      2. **1 PSD por peça com 3 pranchetas (`9:16`, `4:5`, `1:1`):** Usa `layer.new.artboard` e `file.export.artboardsToFiles` do PhotoCraft (~130 MB por peça em vez de >2 GB único), facilitando o ajuste visual lado a lado e a exportação automática dos 3 formatos.
      3. **Novo Scaffold cronológico sem dispersão:**
         - `00-briefing/` (entrevista, 0R, planilha/JSON, textos e título/slogan da capa)
         - `01-selecao-ativos/` (folha visual H3 com sugestão, borda/tag verde e escolhidos)
         - `02-conceito/` (3 rotas com ativos escolhidos + rota aprovada H2)
         - `03-producao/<com-preco|sem-preco>/<00_capa|01_promo-...>/` (oficina única por peça: `.psd` 3 pranchetas, specs, logs, auditoria, prancha antes/depois H4)
         - `04-entrega/` (`01-folha-selecao/`, `02-psd/`, `com-preco/{9x16,4x5,1x1}/`, `sem-preco/{9x16,4x5,1x1}/`, `03-storyboard/`, `04-auditoria/`, `YYYY-MM-DD_manifesto-entrega.json`, `apresentacao-diretoria.pdf`)
         - `05-processo/` (último diretório: memória, diffs absorvidos, promoção no inventário FTS5 e anticorpos)
- **Nó 8 (`n08_aprovacao_diretoria`) — Achados:**
  - `[CORRECAO]` `2026-12-04_montar-apresentacao.py` contém textos, marca e globs hardcoded da campanha anterior (`Combo Fluxo Digital`, `Aidite Rapid 3`, `05-exportacao`, `2026-12-04_apresentacao-diretoria.pdf`) além de `~/.fonts` no Windows; na refatoração, deve ler dinamicamente `00-briefing/textos/ficha-campanha.md` e `manifesto-entrega.json`.
  - `[APRENDIZADO]` **Separação Pag. 6 (Checklist + Decisão) e Pag. 7 (Folha pautada inteira) no PDF H8:** A página de aprovação (`06/07`) concentra o checklist interativo de conferência de qualidade (preços/planilha, textos/validade, fotos oficiais, legibilidade dos formatos, versões preço/benefício e autorização das capas/pilotos), os checkboxes de decisão (`Aprovado`, `Aprovado com ajustes`, `Reprovado`) e as assinaturas; já a página `07/07` dedica uma folha inteira pautada (estilo caderno) exclusivamente ao registro detalhado de ajustes por peça ou motivo da reprovação, evitando aperto quando a campanha possui capa + múltiplos promocionais.
  - `[ANTICORPO]` **Linguagem executiva no PDF H8:** Nunca vazar termos internos do pipeline (`Rota C`, `H8`, `caderno de auditoria`, `refactor`, `scaffold`) na apresentação para a diretoria; o foco é 100% negócio, peças, formatos e revisão.

## 4. Fechamento da Auditoria & Lote Aplicado (2026-12-05)
- `[DECISAO]` Todas as correções, aprendizados e anticorpos (`AC-059`..`AC-069`) foram aplicados em lote em `processos/legoloop-conexao-artes/` (`pipeline.dag.json` v2.0.0, `anticorpos.json`, `ANTICORPOS.md`, `triagem.json`), `skills/legoloop-conexao-artes/` (`SKILL.md` + 7 novos scripts modulares `2026-12-05_*.py` + correções nos scripts legados) e `docs/manuals/2026-12-04_MANUAL_CONEXAO_ARTES.md`.
- `[APRENDIZADO]` Criada e canonizada a skill `skills/legoloop-auditoria-processos/SKILL.md` e seu modelo `modelos/caderno-auditoria.md` para replicar este rito em qualquer outro Processo do LegoLoop.
- `[DECISAO]` Validado E2E em execução real com `uv run --with pillow --with openpyxl python` + `photocraft-cli.exe` (1 PSD de 3 pranchetas por peça, exportação `com-preco/` e `sem-preco/`, storyboard ampliado, PDF executivo 7 páginas e inventário SQLite FTS5 `00--biblioteca-design/biblioteca-design.sqlite`).
