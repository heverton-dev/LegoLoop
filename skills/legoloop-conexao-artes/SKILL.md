---
name: legoloop-conexao-artes
description: Processo determinístico de artes promocionais da Conexão Implantes (pré-voo de fontes, paradas humanas P1 a P7 em ordem cronológica, 1 PSD com 3 pranchetas por peça, gates G01-G22, entrega por versão/formato, PDF executivo 7 páginas e inventário FTS5).
---

# Processo de Artes Promocionais · Conexão Implantes

Funciona em CLI, Chat e Studio (`uv run python` + Pillow + openpyxl + PhotoCraft CLI). Toda parte determinística vive em `scripts/`; o agente conduz a criação e pausa nas paradas humanas (`P1 Entrada` até `P7 Entrega`).

## Idioma e Continuidade
- Responder sempre em **português do Brasil (pt-BR)**.
- Ler primeiro `<projeto>/AAAA-MM-DD_memoria-execucao.json` (e `processos/legoloop-conexao-artes/memoria_execucao.json`) para retomar de `proximo_passo`.
- Consultar `processos/legoloop-conexao-artes/ANTICORPOS.md`, `anticorpos.json` e `referencias/2026-12-04_anticorpos.jsonl` antes de cada etapa. Anticorpo vence intuição.

## Ambiente e Inventário
| Recurso | Padrão | Finalidade |
|---|---|---|
| `PHOTOCRAFT_CLI` | `C:\Program Files\ArtCraft\PhotoCraft\photocraft-cli.exe` (ou PATH / Linux) | Motor de PSD com pranchetas |
| `CONEXAO_FONTES` | Detectada automaticamente em `F:\03--campanhas-e-design\` | `Roboto[wdth,wght].ttf` + `JetBrainsMono[wght].ttf` + estáticas no SO |
| `CONEXAO_BIBLIOTECA_DESIGN` | `F:\02--imagens-de-produtos\00--biblioteca-design\biblioteca-design.sqlite` | Inventário SQLite FTS5 + SHA-256 de peças visuais aprovadas |

## Regras Invioláveis
- **1 Projeto = 1 Campanha = 1 Capa:** Todo projeto representa uma campanha inteira com capa única (`00_capa` nas versões solicitadas, 3 formatos) seguida de todos os promocionais da planilha.
- **Três Versões Oficiais + Elegibilidade Explícita de Parcelamento + Geração Incremental:** `com-preco/com-preco-cheio` (preço à vista), `com-preco/com-preco-parcelado` (**somente** para os promocionais com parcelamento explícito na planilha/briefing; nunca presumir nem gerar onde não há especificação) e `sem-preco` (benefício clínico). O usuário pode selecionar um subconjunto em `inputs-entrevista.json` (`versoes_solicitadas`) ou via `--versoes`, e gerar versões pendentes depois no mesmo projeto sem refazer etapas anteriores.
- **1 PSD por peça com 3 pranchetas:** Cada peça gera um PSD em `03-producao/<versao>/<peca>/` contendo as pranchetas `9x16` (1080×1920), `4x5` (1080×1350) e `1x1` (1080×1080).
- **Desdobramento proporcional:** Nunca reduzir uniformemente para `4x5` ou `1x1`; preservar herói dominante (`>= 86%` no `4x5`, `>= 78%` no `1x1`), painéis compactos (`175 px` / `148 px`), botão centralizado (`align: center`) e margem superior segura (`>= 84 px` / `>= 102 px`).
- **Ordem cronológica do projeto (6 pastas):**
  1. `00-briefing/` (entrevista inicial, 0R sem aceitar texto de IA, planilha, textos e capa)
  2. `01-selecao-ativos/` (folha visual `P3 · Ativos` com sugestão técnica, borda/etiqueta verde `#22C55E` sobre fundo `#0E1522`)
  3. `02-conceito/` (anatomia `P4 · Anatomia` + 3 rotas via PhotoCraft usando os ativos escolhidos em `P3 · Ativos` + prancha comparativa `P5 · Conceito`)
  4. `03-producao/<com-preco/com-preco-cheio|com-preco/com-preco-parcelado|sem-preco>/<00_capa|NN_promo>/` (oficina única por peça: `.psd` 3 pranchetas, specs, logs, auditoria G01-G22 + preservação `P5 · Conceito`, prancha comparativa antes/depois `P6 · Refinamento`)
  5. `04-entrega/` (`com-preco/{com-preco-cheio,com-preco-parcelado}/{9x16,4x5,1x1}/`, `sem-preco/{9x16,4x5,1x1}/` com PNG + JPG Q90, `01-folha-selecao/`, `02-psd/`, `03-storyboard/`, `04-auditoria/`, `AAAA-MM-DD_manifesto-entrega.json` único e `apresentacao-diretoria.pdf`)
  6. `05-processo/` (último diretório: memória, métricas de auditoria por etapa, diffs, ferramentas, anticorpos e promoção FTS5)
- **Documento de Métricas e Auditoria (desde o marco zero):** Ao invocar o processo (`n00_entrevista` / `garantir_scaffold`), é criado `05-processo/AAAA-MM-DD_metricas-auditoria.json` e `AAAA-MM-DD_METRICAS_AUDITORIA.md` via `2026-12-07_metricas-auditoria.py`, contabilizando por etapa erros, tokens (entrada/saída/total), previsão em US$/R$, determinismo vs probabilismo e percentual atual do macroprocesso, consolidado em `n07_retrospectiva_processo`.
- **Apresentação executiva `P7 · Entrega` (7 páginas):** Zero termos internos de Processo na apresentação; página 6 com checklist de conferência (6 itens), parecer e assinaturas; página 7 dedicada em folha inteira pautada para anotações, ajustes ou motivo de reprovação.

## Nós do DAG (`processos/legoloop-conexao-artes/`)
| Nó | Script | Parada Humana |
|---|---|---|
| `n00_entrevista` | Coleta CLI / Chat / Studio em `00-briefing/inputs-entrevista.json` + inicia métricas | `P1 · Entrada` |
| `n01_briefing` | `2026-12-05_preparar-briefing.py` (fontes, 0R, planilha, capa, auditoria positiva de termos genéricos por lote ou oferta) | `P2 · Briefing` |
| `n02_selecao_ativos` | `2026-12-05_gerar-folha-ativos.py` (whitelist positiva, recorte unitário automático, rejeição de fundo opaco + verde `#22C55E`) | `P3 · Ativos` |
| `n03a_anatomia_arte` | `2026-12-06_anatomia-arte.py` (anatomia da arte 9:16, plantas e inventário FTS5) | `P4 · Anatomia` |
| `n03_conceito` | `2026-12-05_gerar-previa-conceito.py` (3 rotas via PhotoCraft + comparativo) | `P5 · Conceito` |
| `n04_arte_final` | `2026-12-05_produzir-campanha.py` (herança, capa + todos combos, 3 pranchetas, G01-G22) | • |
| `n05_refinamento` | `2026-12-05_refinar-e-comparar.py` (diffs + prancha antes/depois obrigatória) | `P6 · Refinamento` |
| `n06_exportacao_entrega` | `2026-12-05_empacotar-entrega.py` (PNG+JPG, storyboard ampliado, manifesto, PDF 7 págs) | `P7 · Entrega` |
| `n07_retrospectiva_processo` | `2026-12-05_retrospectiva-processo.py` (`05-processo/`, consolidado de métricas + promoção FTS5 + leia-me) | • |
