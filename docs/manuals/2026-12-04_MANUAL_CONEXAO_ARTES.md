# Manual Operacional — `legoloop-conexao-artes`

> Processo canonizado a partir do pacote `esteira-artes-premium.skill` (Conexão Implantes).

## 1. Visão Geral
O Processo `legoloop-conexao-artes` produz artes promocionais da Conexão Implantes em PSD com camadas via PhotoCraft CLI, auditoria determinística G01–G22, desdobramento para 9:16, 4:5 e 1:1, empacotamento final e apresentação em PDF para a diretoria.

## 2. Pré-requisitos do Ambiente
- Python 3 com `Pillow` e `openpyxl`.
- Binário `photocraft-cli` (`PHOTOCRAFT_CLI`).
- Fontes `Roboto[wdth,wght].ttf` e `JetBrainsMono[wght].ttf` (`ESTEIRA_FONTES`).
- Biblioteca oficial de produtos (`F:\02--imagens-de-produtos\00--biblioteca-oficial`).

## 3. Nós do Grafo (`processos/legoloop-conexao-artes/pipeline.dag.json`)
| Nó | Tipo | Descrição | Gate |
| :--- | :--- | :--- | :--- |
| `n01_briefing` | `human_gate` | Briefing e ficha de campanha | Stop-Gate H1 |
| `n02_conceito` | `human_gate` | Conceito visual com 3 rotas 1080x1920 | Stop-Gate H2 |
| `n03_key_visual` | `human_gate` | Key visual e seleção de produtos oficiais | Stop-Gate H3 |
| `n04_arte_final` | `script` | Geração de spec, montagem PSD 9:16 e auditoria | Exit 0 (G01–G22) |
| `n05_refinamento` | `human_gate` | Refinamento camada por camada e absorção | Stop-Gate H4 |
| `n06_desdobramento` | `script` | Desdobramento 4:5 e 1:1 e exportação por canal | Exit 0 (G01–G22) |
| `n07_pacote` | `script` | Empacotamento final em `07-entrega/` | Exit 0 |
| `n08_aprovacao_diretoria` | `script` | PDF de 6 páginas para diretoria | Exit 0 + Stop-Gate H8 |

## 4. Execução
```bash
legoloop validate processos/legoloop-conexao-artes/pipeline.dag.json
legoloop run processos/legoloop-conexao-artes/pipeline.dag.json --var COMBOS="1 2" --var PROJETO="F:/03--campanhas-e-design/artes--campanha"
```

## 5. Referências do Processo
- Skill e instruções completas: `skills/legoloop-conexao-artes/SKILL.md`
- Manual da marca normalizado: `skills/legoloop-conexao-artes/referencias/2026-12-04_manual-marca-normalizado.md`
- Tokens de marca: `skills/legoloop-conexao-artes/referencias/2026-12-04_tokens-marca.json`
- Anticorpos: `skills/legoloop-conexao-artes/referencias/2026-12-04_anticorpos.jsonl`
