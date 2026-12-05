---
id: SPEC-CONEXAO-ARTES-V3-SUBETAPAS
status: DRAFT
date: 2026-12-05
schema_version: 2
upstream: [INTENT-CONEXAO-ARTES]
covers: [R1, R2]
---

# 📋 SPEC: Refatoração da Pré-Arquitetura com Sub-etapas em `n02_selecao_ativos` e `n03_conceito` (`legoloop-conexao-artes` v3)

> **Status:** Proposta para Revisão e Refatoração Futura  
> **Data:** 2026-12-05 (Revisão 2 — Briefing Guiado, Copy, OCR Reverso, Anti-Oclusão e Luz)  
> **Versão:** 3.1.0-draft  
> **Autor:** Antigravity AI + Usuário  
> **Referência da Intenção:** [docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md](file:///C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md)  
> **Caderno de Origem:** [docs/sessions/2026-12-04_CADERNO_AUDITORIA_PROCESSOS.md](file:///C:/Users/trcnologia/Desktop/LegoLoop/docs/sessions/2026-12-04_CADERNO_AUDITORIA_PROCESSOS.md)  
> **Alvo Primário:** `processos/legoloop-conexao-artes/pipeline.dag.json`, `skills/legoloop-conexao-artes/scripts/`

---

## 1. Motivação e Premissas Técnicas

1. Na execução real da campanha `black-friday-esteira` (05/12/2026), duas etapas monolíticas mostraram falha estrutural:
   - **`n02_selecao_ativos`:** exibia composições agrupadas (`familia-implantes-001`, `familia-flex`, `completos-componentes`, `analogos`, `he-rd`, `fit-01`), elementos gráficos não-produto (retângulo cinza) e imagens com fundo opaco nos cantos, além de silenciosamente falhar ao indexar recortes no SQLite FTS5.
   - **`n03_conceito`:** misturava arquitetura, direção de arte e dados em um único script simplificado, gerando wireframe com 1 ativo, sem luz/sombra, sem planos de profundidade, com placeholders (`"OPÇÃO 01..03"`) e espaçamento frouxo (`95 px`) entre título e subtítulo.
2. **Princípio arquitetural v3:** Toda criação complexa é dividida em **sub-etapas atômicas determinísticas**, tomando a **peça mais complexa** do briefing como piloto antes da produção em lote.
3. Zero caminhos hardcoded de campanhas anteriores; execução hermética via `uv run --with pillow --with openpyxl --with numpy python` + `photocraft-cli.exe`.

---

## 2. Fluxo Macro das Sub-etapas (Mermaid)

```mermaid
flowchart LR
    N00A["n00a Planilha Primeiro e Perguntas"] --> N01A["n01a Ingestao e H1"]
    N01A --> N01B["n01b Preflight Fontes e SQLite"]
    N01B --> N01C["n01c Copy Criativa em Prosa"]
    N01C --> N02A["n02a Triagem e Desmembramento"]
    N02A --> N02B["n02b Persistencia Satelite e FTS5"]
    N02B --> N02C["n02c Folha Completa e H3"]
    N02C --> N03A["n03a Engenharia Reversa OCR e Piloto H2a"]
    N03A --> N03B["n03b Direcao de Arte Rotas H2"]
    N03B --> N03C["n03c Contrato de Heranca"]
    N03C --> N04A["n04a Mapeamento Oferta e Ativos"]
    N04A --> N04B["n04b Composicao Rica e Contraste"]
    N04B --> N05["n05 Refinamento e H4"]
```

---

## 2A. Especificação das Sub-etapas de Briefing e Copy (`n00` e `n01`)

### 2A.1. `n00a_entrevista_guiada` — Entrevista Sequencial com Planilha Primeiro
- **Objetivo:** Coletar insumos sem sobrecarga cognitiva, conduzindo **uma pergunta por vez** e ancorando o projeto nos dados reais das ofertas logo no início.
- **Regras Determinísticas:**
  1. **Planilha / Tabela de Ofertas como Pergunta nº 1:** Na ativação do processo, solicitar primeiro a planilha (`.xlsx`/`.csv`) ou print da tabela promocional para inferir famílias de produtos, peça mais complexa, necessidade de copy e recomendações visuais.
  2. **Perguntas Subsequentes (1 por turno):** Só após validar as ofertas extraídas pedir, em turnos isolados ou blocos curtos confirmáveis: (a) tema/vigência da campanha, (b) referências visuais (caso queira seguir layout), (c) diretrizes/tom da marca.
  3. **Isolamento de Diretório:** Criar exclusivamente `<raiz-projetos>/<slug-campanha>/` antes de escrever arquivos.

### 2A.2. `n01c_copy_criativa` — Criação e Aprovação da Copy em Prosa
- **Objetivo:** Separar **headline editorial persuasiva (prosa)** de **especificação técnica de itens/preços**, eliminando títulos redundantes com o conteúdo dos cards.
- **Entradas:** `00-briefing/briefing.json`, ofertas estruturadas (`n01a`), referências de campanha.
- **Regras Determinísticas:**
  1. **Prosa Obrigatória no Título (`04_TITULO`):** Cada peça (`00_capa` e promocionais) recebe título editorial curto em prosa (foco em benefício clínico, economia ou urgência), **proibido** concatenar literalmente os nomes dos itens listados no card abaixo (ex.: nunca repetir `"20 IMPLANTES + START + PROTÉTICO"` quando o card já diz `"20x Implantes / 1x Kit Start Flex / 1x Kit Protético"`).
  2. **Derivação Dupla (`com-preco` vs. `sem-preco`):** Gerar copy própria para peças com valor monetário e peças sem preço (ênfase em portfólio, precisão protética e condição comercial sob consulta).
  3. **Saída e Gate:** Gravar `00-briefing/copy-aprovada.json` (`headline`, `subtitulo`, `cta`, `hook_sem_preco` por peça) validado junto ao briefing antes da seleção de ativos/conceito.

---

## 3. Especificação das Sub-etapas da Etapa 2 (`n02_selecao_ativos`)

### 3.1. `n02a_triagem_desmembramento` — Triagem Semântica e Recorte Unitário
- **Objetivo:** Garantir que apenas **produtos individuais com fundo transparente limpo** avancem para seleção, eliminando composições agrupadas e artefatos gráficos.
- **Entradas:** `00-briefing/briefing.json`, catálogo FTS5 (`F:\02--imagens-de-produtos\00--catalogo\2026-12-04_catalogo-produtos.sqlite`).
- **Regras Determinísticas (`eh_unitario_valido`):**
  1. **Prioridade de Unitários Existentes:** Consultar primeiro no FTS5 se os unitários necessários já existem na pasta `00--unitarios-desmembrados/` antes de recortar novamente.
  2. **Detecção de Composições:** Qualquer imagem com `> 1` componente conexo no canal alpha (`alpha > 20`) passa obrigatoriamente pelo motor `2026-12-05_desmembrar-ativos.py` em resolução original com margem de `24 px`.
  3. **Filtro Anti-Ruído / Anti-Gráfico:** Rejeitar qualquer recorte com `min(largura, altura) < 130 px` ou desvio padrão RGB nos pixels opacos `< 12.0` (descarta retângulos sólidos, linhas e ícones gráficos).
  4. **Filtro de Transparência Real:** Exigir `max(alpha_cantos) < 15` nos 4 vértices da imagem e fração transparente `>= 12%` da área total (rejeita arquivos `.png` com fundo opaco ou sombra cortada).
  5. **Cobertura de Briefing:** Selecionar candidatos cobrindo **todas** as famílias mencionadas nas ofertas (`kits`, `implantes`, `componentes`, `conjuntos`), evitando perspectivas duplicadas no mesmo produto.
- **Saída:** `01-selecao-ativos/ativos-unitarios/<origem>/<origem>_uNN.png` e `01-selecao-ativos/triagem-unitarios.json`.

### 3.2. `n02b_persistencia_fts5` — Persistência Satélite e Reindexação
- **Objetivo:** Evitar retrabalho em campanhas futuras persistindo todo recorte válido no acervo oficial e indexando-o com SHA-256 e FTS5.
- **Entradas:** `01-selecao-ativos/triagem-unitarios.json`.
- **Regras Determinísticas:**
  1. Gravar cópia canônica em `F:\02--imagens-de-produtos\classificadas\00--produtos-conexao\00--unitarios-desmembrados\<origem>\<origem>_uNN.png`.
  2. Calcular SHA-256, bytes, mtime, largura e altura reais.
  3. Inserir/atualizar na tabela `arquivo` (usando o schema real: `caminho`, `nome`, `ext`, `bytes`, `mtime`, `sha256`, `largura`, `altura`, `modo`, `transparente`, `recortado`, `tags`) e na tabela FTS5 `busca (caminho, tags)`.
  4. **Proibido engolir erro SQLite (`except sqlite3.Error: pass`):** Qualquer falha de schema ou escrita aborta a etapa com exit code != 0 e diagnóstico explícito.
- **Saída:** `01-selecao-ativos/catalogo-candidatos.json` (somente unitários validados e rastreados por SHA-256).

### 3.3. `n02c_folha_selecao_h3` — Folha Completa e Stop-Gate H3
- **Objetivo:** Apresentar ao humano todos os produtos unitários candidatos em folha limpa para decisão única.
- **Regras Determinísticas:**
  1. Grade dinâmica: `cols = 4` até 20 ativos, `cols = 6` acima de 20 ativos, linhas ilimitadas sobre fundo `#0E1522`.
  2. Sugestão técnica distribuída entre todas as famílias da campanha, exibindo `SUGERIDO` em `#D9BC6E` antes do H3.
  3. Após aprovação humana (Stop-Gate H3), gerar `2026-12-05_folha-selecao-aprovada.png` com borda/badge `#22C55E` nos escolhidos e P&B nos descartados, copiando para `04-entrega/01-folha-selecao/`.
- **Saída:** `01-selecao-ativos/selecao-produtos.json` (`status: "aprovado_h3"`).

---

## 4. Especificação das Sub-etapas da Etapa 3 (`n03_conceito`)

### 4.1. `n03a_arquitetura_e_ocr` — Engenharia Reversa por OCR Adaptativo, Piloto e Inventário Estrutural
- **Objetivo:** Reconstruir a geometria exata e a anatomia de fundo a partir de referência visual (quando fornecida) ou projetar a planta da peça mais complexa, registrando cada estrutura como ativo reutilizável antes da arte.
- **Entradas:** `00-briefing/briefing.json`, `00-briefing/copy-aprovada.json`, `00-briefing/referencias/*`, `01-selecao-ativos/selecao-produtos.json`, catálogo de estruturas (`00--biblioteca-design`).
- **Regras Determinísticas:**
  1. **Engenharia Reversa por OCR Adaptativo e Visão (quando houver referência visual):** Medir com precisão milimétrica (coordenadas normalizadas e `px` para `1080x1920`) cada zona da referência: posição do herói/produtos, `04_TITULO`, `05_SUBTITULO`, logo da marca, componentes visuais (tabelas, cards, badges, faixas), `CTA` e rodapé legal.
  2. **Decomposição Obrigatória do Background:** Extrair da referência como o fundo é construído (`tipo`: `gradiente`, `textura`, `imagem`, `tipografia-fundo`, direção/ângulo, stops cromáticos, foco e natureza da iluminação: `rim-light`, `spotlight`, `glow-difuso`, `sombra-contato`).
  3. **Extração de Novos Componentes Visuais:** Identificar componentes de layout inéditos na referência (ex.: estilo de tabela, selo, moldura de faixa) e catalogá-los no inventário `00--biblioteca-design` (`biblioteca-design.sqlite`).
  4. **Persistência da Estrutura como Ativo FTS5:** Toda arquitetura validada em blocos (JSON de zonas + planta PNG + ficha de background) é persistida na pasta oficial `00--estruturas/` e indexada com FTS5 em `biblioteca-design.sqlite` para consulta automática em campanhas futuras.
  5. **Peça Mais Complexa e Cabimento (`overflow == 0`):** Ranquear ofertas por densidade informacional, testar os textos reais de `copy-aprovada.json` + itens/faixas via `textbbox` provando `overflow == 0` dentro das margens de cada zona.
  6. **Stop-Gate Estrutural (`H2a`):** Renderizar `02-conceito/<data>_piloto-arquitetura.png` (blocos delimitados e rotulados sem estouro) para aprovação humana da planta antes da direção de arte.
- **Saída:** `02-conceito/piloto-arquitetura.json`, `02-conceito/<data>_piloto-arquitetura.png`, `02-conceito/engenharia-reversa-ref.json` (se houver referência) e registro FTS5 no inventário de estruturas.

### 4.2. `n03b_direcao_arte_rotas` — Variabilidade Estrutural, Anti-Oclusão e Iluminação Real (3 Rotas H2)
- **Objetivo:** Aplicar identidade da marca, produtos nítidos e iluminação volumétrica real sobre uma ou mais estruturas do inventário, apresentando 3 rotas realmente distintas no Stop-Gate H2.
- **Entradas:** `02-conceito/piloto-arquitetura.json`, inventário de estruturas (`00--estruturas/`), `01-selecao-ativos/selecao-produtos.json`, `00-briefing/copy-aprovada.json`.
- **Regras Determinísticas:**
  1. **Variabilidade Estrutural nas 3 Rotas:** Cada rota do comparativo H2 (`rota-A`, `rota-B`, `rota-C`) pode aplicar uma **estrutura arquitetural diferente** do inventário (ou derivada de engenharia reversa), adaptada com a paleta, logo, tipografia e produtos da Conexão — proibindo 3 telas quase idênticas que mudam só o tom de azul.
  2. **Regra Inviolável de Profundidade 3D, Simetria & Anti-Oclusão (`area_visivel >= 85%`):** Proibido colocar kits secundários do mesmo tamanho que o herói (evita leitura de empilhamento 2D); o plano recuado usa `72%..80%` da escala visual do plano frontal (medido via `Image.getbbox()`), com **simetria lateral do conjunto** (`|margem_esq - margem_dir| <= 25 px`), implantes menores em perspectiva e `area_visivel >= 85%`.
  3. **Iluminação Volumétrica Real por Rota (`02_LUZ-SOMBRA` individualizada):** Proibido compartilhar o mesmo PNG genérico de glow/sombra entre as rotas ou aplicar elipse preta reta desconectada. Cada rota gera iluminação compatível com seu background e sombras de contato alinhadas à base opaca real de cada produto.
  4. **Tipografia Editorial, Headline em Camada Única & Componente Justo ao Conteúdo (`Zero Coluna Vazia`):** Headline (`TITULO`) obrigatoriamente em **uma única camada de texto** (com quebra `\n` sem palavra órfã, base leve `300`/`400` branca e destaque cirúrgico via `"range": [ini, fim]` em `900` dourado `#D9BC6E`). Painéis dimensionados pela largura real do texto + fonte ampliada (`>= 29 px`) e CTA centralizado com `fonte_cta >= 0.36 * altura_cta`.
  5. **PSD Único Multi-Prancheta & Anatomia Estrita de Camadas/Grupos Nativos (`H2`):** Toda etapa `n03b` gera **1 único PSD com 3 pranchetas** (`<data>_conceito-3-rotas.psd`: `rota-A`, `rota-B`, `rota-C`) + `<data>_rotas-comparativo.png`. **Todo elemento do PSD é camada nativa individual dentro de grupos nomeados logicamente** (`01_FUNDO`, `02_ILUMINACAO` via `shape.create` radial + `Screen`, `03_SOMBRAS` via `shape.create` radial + `Multiply`, `04_PRODUTOS`, `05_TIPOGRAFIA`, `06_CARD-OFERTA`, `07_CTA`, `08_ACABAMENTO-LEGAL`), **proibido gerar PNGs auxiliares de luz/sombra no disco**.
- **Saída:** `02-conceito/<data>_conceito-3-rotas.psd` (3 pranchetas em camadas/grupos), `02-conceito/rota-{A,B,C}-spec.json`, `02-conceito/<data>_rotas-comparativo.png` e, após H2, `02-conceito/rota-escolhida.json`.

### 4.3. `n03c_contrato_heranca` — Congelamento para Produção e Desdobramento (`n04_arte_final` -> `n05_refinamento`)
- **Objetivo:** Garantir que todas as peças da campanha (`00_capa` + promocionais em `com-preco` e `sem-preco`) herdem integralmente a arquitetura (`n03a`), luz/planos (`n03b`) e rota aprovada (H2).
- **Regras Determinísticas:**
  1. **Desdobramento Proporcional (`9x16`, `4x5`, `1x1`):** Adaptar todos os formatos preservando **escala proporcional de kits, implantes em perspectiva, destaque 900 seletivo no título, razão fonte/botão CTA e sombras** conforme a área útil de cada prancheta.
  2. **Gate de Preservação + G01-G22:** Nenhum card ou texto pode ter placeholder ou estouro de margem (`G01-G22` verdes em todas as peças).
  3. **Prancha Antes/Depois Obrigatória (H4):** Comparar cada peça produzida contra a rota piloto aprovada para validação final antes de `n06_exportacao_entrega`.

---

## 5. Critérios de Aceitação (Formato EARS)

- **EARS-01 (`n02a`):** *Quando* um ativo candidato possuir mais de 1 componente conexo no canal alpha, *o sistema deve* desmembrá-lo em produtos unitários filtrados por `eh_unitario_valido` antes de compor a folha de seleção.
- **EARS-02 (`n02b`):** *Quando* produtos unitários forem recortados, *o sistema deve* persistir cada PNG na pasta satélite `00--unitarios-desmembrados/` e indexá-lo com SHA-256 no SQLite FTS5 sem suprimir erros de banco.
- **EARS-03 (`n03a`):** *Quando* o projeto possuir referência visual ou ofertas complexas, *o sistema deve* executar engenharia reversa por OCR/visão (zonas, componentes e anatomia de background), persistir a estrutura no inventário FTS5, provar `overflow == 0` via `textbbox` e exibir a planta em Stop-Gate `H2a`.
- **EARS-04 (`n03b`):** *Quando* renderizar as 3 rotas do Stop-Gate H2, *o sistema deve* permitir variabilidade estrutural entre rotas, garantir nitidez sem oclusão (`area_visivel >= 85%` por produto) e aplicar iluminação/sombras volumétricas próprias por rota e por plano de ativo.
- **EARS-08 (`n00a`/`n01c`):** *Quando* iniciar o briefing, *o sistema deve* fazer uma pergunta por vez começando pela planilha de ofertas, e *quando* concluir a ingestão, *o sistema deve* gerar copy editorial em prosa sem repetir o texto técnico dos cards.
- **EARS-05 (`n03c`):** *Quando* `n04_arte_final` produzir `00_capa` e os promocionais, *o sistema deve* herdar o layout, iluminação e tipografia da rota piloto aprovada em H2 preservando legibilidade em `9x16`, `4x5` e `1x1`.

---

## 6. Adendo de Auditoria Completa — Lacunas Adicionais Identificadas (Etapas 0, 1, 2 e 4)

### 6.1. Etapa 0 e 1 (`n00a_isolamento_diretorio` + `n01a_ingestao_ofertas`)
- **`n00a_isolamento_diretorio`:** Todo projeto novo cria sua própria subpasta exclusiva (`<raiz-projetos>/<slug-campanha>/`) antes do scaffold. Proibido inicializar na pasta pai ou mover diretórios irmãos pré-existentes.
- **`n01a_ingestao_ofertas`:** Quando a entrada for imagem/print de tabela (sem `.xlsx`), o agente transcreve para JSON tipado (`grupo`, `titulo`, `itens`, `bruto_total`, `preco`, `desconto`, `faixas`, `observacao`), valida schema e submete os números extraídos para confirmação explícita no Stop-Gate H1.
- **`n01b_preflight_catalogo`:** Validar caminho e schema real (`arquivo` + `busca`) do catálogo SQLite antes de prosseguir.

### 6.2. Complemento na Etapa 2 (`n02a` e `n02c`)
- **Detecção de Perspectivas Duplicadas (`n02a`):** Comparar descritores/hash perceptivo entre candidatos do mesmo produto para impedir duas imagens idênticas de ângulo em proporções diferentes na sugestão técnica (ex.: `frontal` + `01`).
- **Ciclo de Substituição H3 (`n02c`):** Quando o operador pedir troca de um código (ex.: `C02`), filtrar o acervo pela família do item, exibir variações de ângulo/resolução e regerar a folha antes do fechamento do Stop-Gate H3.

### 6.3. Sub-etapas da Etapa 4 (`n04a_mapeamento_ativos` + `n04b_composicao_por_tipo`)
- **`n04a_mapeamento_ativos`:** Proibido reutilizar apenas um único `03_KEY-VISUAL` do piloto para todas as peças. Cada oferta (`00_capa` e `01..NN`) recebe um mapa explícito `oferta_id -> {heroi, secundarios[]}` usando os ativos unitários aprovados em H3 correspondentes ao produto ofertado (ex.: Combo Start Flex usa Start Flex + Implante; Componentes usa unitários de componentes).
- **`n04b_composicao_por_tipo`:**
  - Renderizar estrutura tabular/card específica por tipo de oferta (`combo_com_itens`, `faixas_desconto`, `conjuntos_preco_minimo`) em vez de linha única truncada (`detalhe_oferta[:58]`).
  - Separar semanticamente `com-preco/` (valores líquidos, brutos riscados, % OFF) e `sem-preco/` (benefícios clínicos/diferenciais sem valores monetários).
  - **Correção de Contraste Legal:** Substituir `#393939` no rodapé legal (`2026-12-05_produzir-campanha.py:198-203`) sobre fundos escuros por cor com contraste legível (`>= 4.5:1`, ex.: `#94A3B8` ou `#CBD5E1`).

### 6.4. Critérios EARS Adicionais
- **EARS-06 (`n00a`/`n01a`):** *Quando* iniciar nova campanha a partir de imagem, *o sistema deve* isolar o scaffold em subpasta dedicada e validar a transcrição estruturada das ofertas no Stop-Gate H1.
- **EARS-07 (`n04a`/`n04b`):** *Quando* gerar as peças finais da campanha, *o sistema deve* associar a cada oferta seus próprios ativos unitários aprovados, renderizar suas faixas/itens reais sem truncamento e garantir contraste legível também no texto legal.
