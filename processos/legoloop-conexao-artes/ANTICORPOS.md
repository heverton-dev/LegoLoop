---
schema: anticorpos.v1
processo: legoloop-conexao-artes
total_anticorpos: 11
globais: 2
dominio: 9
regras_inviolaveis:
  - AC-059
  - AC-060
  - AC-061
  - AC-062
  - AC-063
  - AC-064
  - AC-065
  - AC-066
  - AC-067
  - AC-068
  - AC-069
---

# Banco de Anticorpos — legoloop-conexao-artes

> Espelho executivo para leitura de agentes. O banco estruturado vive em `anticorpos.json` e o histórico completo da oficina fica em `skills/legoloop-conexao-artes/referencias/2026-12-04_anticorpos.jsonl`.

## Regras de Domínio (9)

- **AC-059 (`n01_briefing`)**: Etapa 0R descarta todo texto gerado em referências e aplica apenas os textos oficiais de `00-briefing/textos/`.
- **AC-060 (`n01_briefing`)**: Pré-voo verifica e instala fontes variáveis e estáticas de `Roboto` e `JetBrains Mono` no sistema antes do PhotoCraft.
- **AC-061 (`n02_selecao_ativos`)**: Seleção de ativos antecede o conceito e gera folha visual com sugestão técnica, borda e etiqueta verde sobre `#0E1522`.
- **AC-062 (`n03_conceito`)**: Rotas do conceito nascem pelo PhotoCraft com ativos escolhidos, gradiente 3 paradas, contraste `>= 8:1`, título destaque `>= 72 px` e painéis uniformes.
- **AC-063 (`n04_arte_final`)**: Etapa 4 herda a rota H2 com Gate de Preservação de Composição e G13 aceita o gradiente aprovado no H2.
- **AC-064 (`n04_arte_final`)**: 1 Projeto = 1 Campanha = 1 Capa obrigatória (`00_capa`) mais todos os promocionais da planilha, com 1 PSD de 3 pranchetas (`9:16`, `4:5`, `1:1`) por peça em `03-producao/`.
- **AC-065 (`n06_exportacao_entrega`)**: Desdobramento mantém herói dominante (`>= 86%` no `4:5` e `>= 78%` no `1:1`), painéis compactos, botão centralizado (`align: center`) e margem superior segura.
- **AC-066 (`n06_exportacao_entrega`)**: Entrega organizada em `com-preco/` e `sem-preco/` -> `9x16/`, `4x5/`, `1x1/` (PNG + JPG Q90), storyboard ampliado, manifesto único datado e PDF 7 páginas 100% executivo com folha pautada inteira na pág. 7.
- **AC-067 (`n07_retrospectiva_processo`)**: `05-processo` fecha o diretório do projeto; `n07` absorve edições e promove peças aprovadas para o inventário SQLite FTS5.

## Regras Globais (2)

- **AC-068 (`geral`)**: Zero caminhos Linux fixos ou campanhas anteriores em scripts; entradas dinâmicas via `--projeto`, briefing e detecção de SO.
- **AC-069 (`geral`)**: Cada nó atualiza `memoria_execucao.json` e o `leia-me` por pasta para garantir retomada imediata entre CLI, Chat e Studio.
