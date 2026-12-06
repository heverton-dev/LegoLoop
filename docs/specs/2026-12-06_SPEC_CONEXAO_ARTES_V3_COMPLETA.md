---
id: SPEC-CONEXAO-ARTES-V3
status: APPROVED
date: 2026-12-06
schema_version: 2
upstream: [INTENT-CONEXAO-ARTES]
covers: [R1, R2, R3, R4, R5, R6, R7, R8]
---

# SPEC: Refatoração Completa do Macro Processo `legoloop-conexao-artes` (v3.2)

> **Status:** APPROVED
> **Data:** 2026-12-06
> **Versão:** 3.2.0
> **Referência da Intenção:** [docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md](file:///C:/Users/trcnologia/Desktop/LegoLoop/docs/intents/2026-12-04_INTENT_CONEXAO_ARTES.md)
> **Caderno de Origem:** [2026-12-04_CADERNO_AUDITORIA_PROCESSOS.md](file:///C:/Users/trcnologia/Desktop/LegoLoop/docs/sessions/2026-12-04_CADERNO_AUDITORIA_PROCESSOS.md)
> **Alvo Primário:** `processos/legoloop-conexao-artes/`, `skills/legoloop-conexao-artes/`

## 1. Premissas e Leis Inegociáveis

1. **Fio Condutor Único (Storytelling):** Toda a campanha comunica uma única linha narrativa coerente do início ao fim.
2. **Copy Guiada pelo Fio Condutor:** Todas as artes seguem o fio condutor e os gatilhos mentais definidos no briefing.
3. **Foco `com-preco`:** Artes com preço comunicam o fio condutor destacando preço, desconto, condição comercial e economia.
4. **Foco `sem-preco`:** Artes sem preço comunicam o fio condutor destacando o objetivo clínico, institucional e o benefício prático (proibido apenas trocar rótulos).
5. **Heróis Exclusivos por Peça:** Cada peça exibe apenas os produtos unitários ligados à sua oferta em `selecao-produtos.json`, nunca clonando os heróis da capa piloto.
6. **Estrutura Única por Arte:** Cada arte da campanha tem arquétipo de grid e apresentação visual únicos dentro da linguagem da marca, proibindo repetição consecutiva.
7. **Anatomia PSD & PhotoCraft:** Grupos nativos (`01_FUNDO`..`08_ACABAMENTO-LEGAL`) dentro de cada prancheta (`9x16`, `4x5`, `1x1`), luzes/sombras individuais (`shape.create` radial, sem PNGs auxiliares), headline em 1 única camada com `\n` e destaque seletivo via `range`.
8. **Execução Hermética e Portátil:** Zero caminhos hardcoded de campanhas antigas; uso de `uv run --with pillow --with openpyxl --with numpy python` e `photocraft-cli.exe`.

## 2. Raio de Impacto por Etapa (`n00` a `n07`)

### R1 — `n00_entrevista` e `n01_briefing` (Storytelling, Gatilhos, Planilha e Copy Dupla)
- **n00a:** Planilha/tabela de ofertas é a pergunta nº 1; coleta obrigatória de `fio_condutor`, `gatilhos_mentais`, objetivo estratégico de `sem-preco` e ângulo narrativo por oferta.
- **n01a/n01b/n01c:** `2026-12-05_preparar-briefing.py` gera contrato completo por peça em `briefing.json` e `copy-aprovada.json` com `copy_com_preco`, `copy_sem_preco`, `gatilhos`, `arquetipo_grid` sugerido e preservação integral de `itens` e `faixas`.
- Proibido título concatenando os itens do card abaixo; rodapé legal com contraste >= 4.5:1.

### R2 — `n02_selecao_ativos` (Desmembramento Unitário, FTS5 e Matriz Peça -> Ativos)
- **n02a:** Desmembrar composições agrupadas (`2026-12-05_desmembrar-ativos.py`), aplicar `eh_unitario_valido` (`min(w,h) >= 130`, `std(RGB) >= 12.0`, `max(alpha_cantos) < 15`, transparência `>= 12%`) e impedir perspectivas duplicadas.
- **n02b:** Persistir cópia canônica em `00--unitarios-desmembrados/` e indexar SHA-256 no SQLite FTS5 sem suprimir erros.
- **n02c:** `2026-12-05_gerar-folha-ativos.py` evolui `selecao-produtos.json` de lista plana para incluir mapa explícito `mapa_pecas` (`peca_codigo -> codigos_unitarios_aprovados`) validado no Stop-Gate H3.

### R3 — `n03_conceito` (Engenharia Reversa OCR, DNA Visual e Catálogo de Arquétipos)
- **n03a:** Engenharia reversa por OCR/visão em referências, decomposição do background, persistência de estruturas no inventário FTS5 e checagem matemática `overflow == 0` na peça piloto (`H2a`).
- **n03b:** 3 rotas realmente distintas (`1 PSD` com 3 pranchetas), profundidade 3D (`72%..80%` plano recuado via `Image.getbbox()`), simetria lateral (`<= 25 px`), `area_visivel >= 85%`, luz/sombra nativas e absorção via `2026-12-05_absorver-conceito-psd.py`.
- **Separação DNA vs Grid:** `02-conceito/rota-escolhida.json` exporta **DNA da Rota** (paleta, tipografia, estilo de luz/sombra, bordas, CTA) e registra o catálogo de arquétipos de grid/componentes em vez de impor uma composição fixa única para toda a campanha.

### R4 — `n04_arte_final` (Heróis Filtrados por Peça, Grids Variáveis, Faixas e `sem-preco` Real)
- `2026-12-05_produzir-campanha.py` lê obrigatoriamente `01-selecao-ativos/selecao-produtos.json` (`mapa_pecas`) e instancia `04_PRODUTOS`, `02_ILUMINACAO` e `03_SOMBRAS` exclusivos daquela peça.
- Implementar catálogo de arquétipos de grid distintos (ex.: capa heroica, split assimétrico, card faixa horizontal, tabela escalonada para `faixas`, destaque lateral com selo, composição minimalista de objetivo para `sem-preco`), garantindo zero repetição consecutiva.
- Suportar integralmente ofertas com `faixas` (ex.: recompra) sem cair em itens fallback genéricos.
- Renderizar `sem-preco` com `copy_sem_preco` orientada ao objetivo clínico e componente visual compatível.
- Auditoria determinística G01-G22 ampliada: reprovar `heroi_intruso > 0`, `repeticao_consecutiva_grid` ou `fallback_generico == true`.

### R5 — `n05_refinamento` (Diffs Heterogêneos e Integridade Ativo-Copy)
- `2026-12-05_refinar-e-comparar.py` suporta grupos e camadas variáveis por arquétipo de grid no `diff-h4.json` e verifica preservação do vínculo ativo <-> copy.

### R6 — `n06_exportacao_entrega` (Storyboard, Manifesto e PDF Executivo v3)
- `2026-12-05_empacotar-entrega.py` registra `arquetipo_grid` e `ativos_usados` no manifesto datado, exibe matriz de diversidade estrutural, fio condutor e comparativo `com-preco` vs `sem-preco` no storyboard e no PDF de 7 páginas (mantendo página 6 checklist e página 7 pautada inteira).

### R7 — `n07_retrospectiva_processo` (Promoção Ampliada ao FTS5)
- `2026-12-05_retrospectiva-processo.py` promove para o inventário SQLite FTS5 (`biblioteca-design.sqlite`) todos os novos arquétipos de grid e componentes aprovados na campanha, não apenas a capa `9x16`.

### R8 — Testes Unitários Herméticos e Validação E2E Completa
- Testes unitários automatizados cobrindo contrato de briefing/copy dupla, filtro de ativos por peça (`heroi_intruso == 0`), rotação de arquétipos sem repetição consecutiva, suporte a `faixas`, e auditoria G01-G22.
- Validação do DAG (`legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json`) e execução E2E limpa usando os insumos preservados em `skills/legoloop-conexao-artes/referencias/fixtures_black_friday/`.

## 3. Critérios de Aceitação (Formato EARS)

- **EARS-R1:** *Quando* iniciar briefing e copy (`n00`/`n01`), *o sistema deve* coletar ofertas primeiro e gerar `fio_condutor`, `gatilhos_mentais`, `copy_com_preco`, `copy_sem_preco` e `faixas` preservadas.
- **EARS-R2:** *Quando* executar seleção de ativos (`n02`), *o sistema deve* desmembrar unitários válidos, indexar FTS5 sem suprimir erros e gravar `mapa_pecas` (`peca -> codigos`) em `selecao-produtos.json`.
- **EARS-R3:** *Quando* gerar conceito (`n03`), *o sistema deve* separar DNA visual de composição única e entregar 3 rotas distintas em 1 PSD multi-prancheta com `overflow == 0`.
- **EARS-R4:** *Quando* produzir a campanha (`n04`), *o sistema deve* usar apenas os ativos da peça, alternar arquétipos de grid sem repetição consecutiva, renderizar `faixas` e aplicar copy de objetivo em `sem-preco`.
- **EARS-R5:** *Quando* refinar (`n05`), *o sistema deve* gerar diffs H4 e pranchas antes/depois compatíveis com arquétipos variáveis.
- **EARS-R6:** *Quando* empacotar (`n06`), *o sistema deve* incluir `arquetipo_grid`, `ativos_usados`, fio condutor e comparativo `com-preco` vs `sem-preco` no manifesto, storyboard e PDF 7 páginas.
- **EARS-R7:** *Quando* concluir retrospectiva (`n07`), *o sistema deve* promover ao FTS5 todos os novos arquétipos de grid e componentes aprovados.
- **EARS-R8:** *Quando* finalizar as alterações, *o sistema deve* passar nos testes unitários, `legoloop validate` e teste E2E com as fixtures preservadas.
