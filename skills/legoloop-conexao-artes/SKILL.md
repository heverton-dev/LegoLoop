---
name: legoloop-conexao-artes
description: Processo determinístico de artes promocionais da Conexão Implantes (pré-voo de fontes, seleção visual H3, conceito 3 rotas H2, 1 PSD com 3 pranchetas por peça, gates G01-G22, entrega por preço/formato, PDF executivo 7 páginas H8 e inventário FTS5).
---

# Processo de Artes Promocionais · Conexão Implantes

Funciona em CLI, Chat e Studio (`uv run python` + Pillow + openpyxl + PhotoCraft CLI). Toda parte determinística vive em `scripts/`; o agente conduz a criação e pausa nos Stop-Gates humanos.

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
- **1 Projeto = 1 Campanha = 1 Capa:** Todo projeto representa uma campanha inteira com capa única (`00_capa` em `com-preco` e `sem-preco`, 3 formatos) seguida de todos os promocionais da planilha.
- **1 PSD por peça com 3 pranchetas:** Cada peça gera um PSD em `03-producao/<versao>/<peca>/` contendo as pranchetas `9x16` (1080×1920), `4x5` (1080×1350) e `1x1` (1080×1080).
- **Desdobramento proporcional:** Nunca reduzir uniformemente para `4x5` ou `1x1`; preservar herói dominante (`>= 86%` no `4x5`, `>= 78%` no `1x1`), painéis compactos (`175 px` / `148 px`), botão centralizado (`align: center`) e margem superior segura (`>= 84 px` / `>= 102 px`).
- **Ordem cronológica do projeto (6 pastas):**
  1. `00-briefing/` (entrevista inicial, 0R sem aceitar texto de IA, planilha, textos e capa)
  2. `01-selecao-ativos/` (folha visual H3 com sugestão técnica, borda/etiqueta verde `#22C55E` sobre fundo `#0E1522`)
  3. `02-conceito/` (3 rotas via PhotoCraft usando os ativos escolhidos no H3 + prancha comparativa H2)
  4. `03-producao/<com-preco|sem-preco>/<00_capa|NN_promo>/` (oficina única por peça: `.psd` 3 pranchetas, specs, logs, auditoria G01-G22 + preservação H2, prancha comparativa antes/depois H4)
  5. `04-entrega/` (`com-preco/{9x16,4x5,1x1}/`, `sem-preco/{9x16,4x5,1x1}/` com PNG + JPG Q90, `01-folha-selecao/`, `02-psd/`, `03-storyboard/`, `04-auditoria/`, `AAAA-MM-DD_manifesto-entrega.json` único e `apresentacao-diretoria.pdf`)
  6. `05-processo/` (último diretório: memória, diffs, ferramentas, anticorpos e promoção FTS5)
- **Apresentação executiva H8 (7 páginas):** Zero termos internos de Processo na apresentação; página 6 com checklist de conferência (6 itens), parecer e assinaturas; página 7 dedicada em folha inteira pautada para anotações, ajustes ou motivo de reprovação.

## Nós do DAG (`processos/legoloop-conexao-artes/`)
| Nó | Script | Stop-Gate |
|---|---|---|
| `n00_entrevista` | Coleta CLI / Chat / Studio em `00-briefing/inputs-entrevista.json` | Confirmação inicial |
| `n01_briefing` | `2026-12-05_preparar-briefing.py` (fontes, 0R, planilha, capa) | H1 |
| `n02_selecao_ativos` | `2026-12-05_gerar-folha-ativos.py` (FTS5, folha visual + verde `#22C55E`) | H3 |
| `n03a_anatomia_arte` | `2026-12-06_anatomia-arte.py` (anatomia da arte 9:16, plantas e inventário FTS5) | H2a |
| `n03_conceito` | `2026-12-05_gerar-previa-conceito.py` (3 rotas via PhotoCraft + comparativo) | H2 |
| `n04_arte_final` | `2026-12-05_produzir-campanha.py` (herança, capa + todos combos, 3 pranchetas, G01-G22) | • |
| `n05_refinamento` | `2026-12-05_refinar-e-comparar.py` (diffs + prancha antes/depois obrigatória) | H4 |
| `n06_exportacao_entrega` | `2026-12-05_empacotar-entrega.py` (PNG+JPG, storyboard ampliado, manifesto, PDF 7 págs) | H8 |
| `n07_retrospectiva_processo` | `2026-12-05_retrospectiva-processo.py` (`05-processo/` + promoção FTS5 + leia-me) | • |
