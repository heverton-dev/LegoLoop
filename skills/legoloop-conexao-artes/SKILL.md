---
name: legoloop-conexao-artes
description: Esteira determinística de artes promocionais premium da Conexão Implantes (PSD em camadas via PhotoCraft, gates G01–G22, anticorpos, memória de execução, pacote de entrega e PDF para a diretoria). Use para criar, desdobrar, auditar ou entregar qualquer peça ou campanha da marca.
---

# Esteira de artes premium · Conexão Implantes

Funciona em qualquer harness (Claude, AGY, Mimo Code, Open Code): só precisa de shell, Python 3 com Pillow + openpyxl, e o PhotoCraft CLI. Tudo que é determinístico está em `scripts/`; o agente decide apenas o que é criativo e para nos gates humanos.

## Idioma
Todo texto para o usuário (chat, relatórios, perguntas, legendas) em **português do Brasil**. Nunca responder em inglês, mesmo que instruções internas estejam em inglês.

## Antes de qualquer coisa (sempre)
1. Procure `AAAA-MM-DD_memoria-execucao.json` na pasta do projeto. Se existir, **retome de `proximo_passo`**; não recomece.
2. Leia `referencias/2026-12-04_anticorpos.jsonl` (regras aprendidas, AC-001…). Anticorpo vence qualquer intuição.
3. Leia `referencias/2026-12-04_processo-artes-premium.md` (tabela de etapas, camadas, legais, contraste, entrega).
4. Busca rápida no conhecimento: `sqlite3 06-processo/memoria/*indice-conhecimento.sqlite "select caminho,chave from doc where doc match 'termo'"`.

## Ambiente
| Variável | Padrão | Para que |
|---|---|---|
| `PHOTOCRAFT_CLI` | `~/pc/x/photocraft-0.23.1-linux-x86_64/bin/photocraft-cli` | motor headless que monta e lê PSD |
| `ESTEIRA_FONTES` | `~/.fonts` | pasta com `Roboto[wdth,wght].ttf` e `JetBrainsMono[wght].ttf` (Google Fonts, OFL; cópia em `00--skill-esteira-artes/fontes/`) |

Windows: o mesmo CLI existe como `photocraft-cli.exe` na pasta de instalação do PhotoCraft. Se o harness não tiver MCP do PhotoCraft, use o CLI: é o caminho oficial.

## Regras invioláveis
- **Nome de arquivo:** `AAAA-MM-DD_nome-do-arquivo.ext`, no máximo 4 palavras. Projetos em `F:\03--campanhas-e-design\artes--<projeto>\` (scaffold: `modelos/novo-projeto.sh`).
- **Formatos:** só 9:16 (1080×1920, principal/WhatsApp), 4:5 (1080×1350) e 1:1 (1080×1080).
- **Camadas:** `NN_NOME` (01_FUNDO … 08_LEGAL). Texto sempre vivo, Roboto / JetBrains Mono, sem itálico (exceto copyright).
- **Sem viúvas:** título ≥ 2–3 palavras por linha, subtítulo ≥ 3. Títulos medidos por run (Light + Bold) com folga ≥ 8%; eixos da Roboto na ordem `[peso, largura]`.
- **Contraste:** todo texto ≥ 8:1 contra o pior pixel do fundo; exceção única 08_LEGAL #393939. Tokens: #FFFFFF, #DCE3EC, dourado de texto #D9BC6E.
- **Dourado ≤ 5%** da peça: filetes e CTA. Fundo azul #0A3A7A → #0D0D0D uniforme, grão ~4%, marca-d'água do símbolo (−9,1°, opacidade 0,039, de filete a filete).
- **Produto:** sempre o arquivo oficial da biblioteca (pixel-hash idêntico, G11), nítido, sem reflexo, brilho ou desfoque (AC-044). Herói ≥ 55% da largura útil. Vários produtos: simétricos, piso comum, dois planos próximos sem tocar, uma sombra de contato por objeto, luz difusa única.
- **Legais:** `© Todos os direitos reservados a Conexão Sistema de Próteses LTDA.` + `<mês> • <ano>` (ex.: `dez • 2026`) + disclaimer sutil quando promoção.
- **Promoção:** duas versões por oferta, com preço e sem preço (benefício). Dados só da planilha; nunca digitar preço à mão.

## Etapas e comandos
| # | Etapa | Ferramenta | Gate |
|---|---|---|---|
| 0R | Criação a partir de referência | ficha de reinterpretação (ver processo) | H0 humano |
| 1 | Briefing + ficha de campanha (nome, assinatura, copy-mãe) | `00-briefing/textos/` | H1 humano |
| 2 | Conceito (piloto de 1 peça) | canvas/prévia | H2 humano |
| 3 | Key visual / seleção de produtos | catálogo FTS5 + folha de seleção | H3 humano |
| 4 | Arte final 9:16 | `gerar-spec-combo.py <xlsx> <n> <preco\|beneficio\|capa> <spec>` → `montar-psd.py <spec> <psd>` → `auditar-psd.py <psd> <regras> <saida>` · lote: `lote-combos.sh "<nums>"` | G01–G22 |
| 5 | Refinamento | humano edita o PSD → `comparar-psd.py` → `absorver-edicao.py` (edição vira spec + anticorpo) | H4 camada por camada |
| 6 | Desdobramento | `desdobrar-formato.py <spec-story> <feed\|quadrado> <out>` · `lote-formatos.sh <fmt> "<ids>"` · `exportar-canais.sh` | G01–G22 por formato |
| 7 | Pacote | `empacotar-entrega.py <projeto>` → `07-entrega/` (pasta é o pacote; zip só se < 200 MB, AC-055) + leia-me em cada pasta | todo item no manifesto; toda pasta com leia-me |
| 8 | Aprovação da diretoria | `montar-apresentacao.py <projeto>` → PDF 6 págs | H8 assinatura |

Execuções longas: cada chamada de shell pode ter limite de tempo (ex.: 180 s). Rode lotes em blocos de 2–4 peças; nada em segundo plano.

## Ciclo de aprendizado (obrigatório)
- Toda correção do usuário ou falha de gate vira anticorpo: `{"id":"AC-NNN","etapa","area","origem":"usuario|agente","sintoma","vacina","regra"}` em `06-processo/memoria/*anticorpos.jsonl`, e regra nova no JSON do gate quando for mensurável.
- Após cada etapa: rode `gerar-leia-me.py <projeto>` (os lotes, a exportação, o pacote e a apresentação já chamam sozinhos) para que toda pasta tenha um `AAAA-MM-DD_leia-me.md` dizendo para que serve e o que contém; atualize `memoria-execucao.json` (`estado`, `etapa_atual`, `proximo_passo` escrito para quem retoma sem contexto) e reindexe: `indexar-conhecimento.py <projeto> <saida.sqlite>`.
- Anticorpo revogado pelo usuário fica no arquivo marcado `"revogado_por"`; nunca apagar histórico.

## Arquivos desta skill
- `scripts/2026-12-04_gerar-leia-me.py <projeto>` · cria/atualiza um leia-me em cada pasta explicando o scaffold (rodar no fim de cada etapa).
- `scripts/` · todas as ferramentas (nomes com data para manter as chamadas entre si).
- `referencias/` · processo, regras de gate por formato (9:16, 4:5, 1:1), anticorpos, regra do dourado, manual da marca normalizado.
- `modelos/` · scaffold de projeto e modelo de memória.
- Fontes: fora do pacote (nome com colchetes); baixar do Google Fonts ou copiar de `00--skill-esteira-artes/fontes/`.

## Nós do DAG (`processos/legoloop-conexao-artes/pipeline.dag.json`)
- `n01_briefing`: Briefing e ficha de campanha com aprovação humana H1 (Stop-Gate).
- `n02_conceito`: Conceito visual com 3 rotas 1080x1920 e gate humano H2 (Stop-Gate).
- `n03_key_visual`: Key visual e seleção de produtos oficiais com gate humano H3 (Stop-Gate).
- `n04_arte_final`: Geração de spec, montagem de PSD 9:16 via PhotoCraft e auditoria G01-G22.
- `n05_refinamento`: Refinamento camada por camada e absorção de edições com gate humano H4 (Stop-Gate).
- `n06_desdobramento`: Desdobramento para 4:5 e 1:1 com exportação por canal e auditoria G01-G22.
- `n07_pacote`: Empacotamento final da entrega em 07-entrega com manifesto e leia-me.
- `n08_aprovacao_diretoria`: Geração do PDF de 6 páginas para aprovação da diretoria e gate H8 (Stop-Gate).
