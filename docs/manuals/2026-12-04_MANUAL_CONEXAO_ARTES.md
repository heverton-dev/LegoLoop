# Manual Operacional — `legoloop-conexao-artes` (v2.0.0)

> Processo determinístico auditado e refatorado em 05/12/2026 a partir da campanha piloto de novembro de 2026 e rito `legoloop-auditoria-processos`.

## 1. Visão Geral
O Processo `legoloop-conexao-artes` produz campanhas completas de artes promocionais da Conexão Implantes (capa institucional da campanha mais todos os promocionais da planilha), usando `photocraft-cli.exe` com 1 arquivo `.psd` de 3 pranchetas (`9x16`, `4x5`, `1x1`) por peça, auditoria determinística G01–G22, entrega organizada em `com-preco/` e `sem-preco/`, storyboard ampliado legível, apresentação executiva em PDF de 7 páginas e promoção de componentes aprovados ao inventário SQLite FTS5.

## 2. Pré-requisitos e Inventário
- `uv` (executa os scripts com `--with pillow --with openpyxl`).
- Binário `photocraft-cli.exe` / `photocraft-cli` (`PHOTOCRAFT_CLI` ou detecção automática).
- Fontes `Roboto[wdth,wght].ttf`, `JetBrainsMono[wght].ttf` e estáticas de peso no sistema (verificadas pelo pré-voo de `n01_briefing`).
- Catálogo oficial de produtos (`F:\02--imagens-de-produtos\2026-12-04_catalogo-produtos.sqlite`) e inventário de componentes (`F:\02--imagens-de-produtos\00--biblioteca-design\biblioteca-design.sqlite`).

## 3. Nós do Grafo (`processos/legoloop-conexao-artes/pipeline.dag.json`)
| Nó | Tipo | Descrição | Gate |
| :--- | :--- | :--- | :--- |
| `n00_entrevista` | `stop_gate` | Coleta inicial (CLI, Chat ou Studio) em `00-briefing/inputs-entrevista.json` | Confirmação inicial |
| `n01_briefing` | `script` | Pré-voo de fontes, reinterpretação 0R, planilha e capa única (`00_capa`) | Exit 0 + Stop-Gate H1 |
| `n02_selecao_ativos` | `script` | Catálogo FTS5 e folha visual com sugestão técnica e destaque verde `#22C55E` | Exit 0 + Stop-Gate H3 |
| `n03_conceito` | `script` | Renderização de 3 rotas via PhotoCraft com ativos aprovados em H3 + comparativo | Exit 0 + Stop-Gate H2 |
| `n04_arte_final` | `script` | Contrato de herança, capa + todos promocionais em 1 PSD de 3 pranchetas por peça | Exit 0 (G01–G22 + H2) |
| `n05_refinamento` | `script` | Comparação de edição manual + prancha comparativa antes/depois obrigatória | Exit 0 + Stop-Gate H4 |
| `n06_exportacao_entrega` | `script` | Exportação PNG + JPG Q90 em `com-preco/` e `sem-preco/`, storyboard ampliado e PDF 7 págs | Exit 0 + Stop-Gate H8 |
| `n07_retrospectiva_processo` | `script` | Registro final em `05-processo/`, anticorpos, índice local e promoção FTS5 | Exit 0 |

## 4. Estrutura Cronológica de Pastas do Projeto
1. `00-briefing/`: entrevista, 0R, dados/planilha e ficha + textos da capa única.
2. `01-selecao-ativos/`: folha de candidatos, sugestão técnica e folha aprovada (`#0E1522` + borda/etiqueta verde `#22C55E`).
3. `02-conceito/`: 3 rotas em PSD/PNG renderizadas com os ativos escolhidos no H3 e prancha comparativa H2.
4. `03-producao/<com-preco|sem-preco>/<00_capa|NN_promo>/`: oficina única por peça (`.psd` 3 pranchetas, specs, logs, auditoria, prancha antes/depois H4).
5. `04-entrega/`: `com-preco/{9x16,4x5,1x1}/`, `sem-preco/{9x16,4x5,1x1}/` (PNG + JPG Q90), `01-folha-selecao/`, `02-psd/`, `03-storyboard/`, `04-auditoria/`, `AAAA-MM-DD_manifesto-entrega.json` e `apresentacao-diretoria.pdf` (7 páginas, checklist pág. 6 + folha pautada inteira pág. 7).
6. `05-processo/`: último diretório com memória, diffs, scripts usados e promoção no inventário FTS5.

## 5. Execução e Validação
```bash
legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json
legoloop run processos/legoloop-conexao-artes/pipeline.dag.json --var PROJETO="F:/03--campanhas-e-design/campanha-novembro" --var DATA="2026-12-05"
```
