# Layout do dossiê (versão 1.1)

Referência visual: `dossie_enterprise_you-music.pdf` (A4 retrato, 6 páginas).

## Página e tipografia
- A4 retrato, margens 20/14/17/14 mm. Texto de 8,5 pt, entrelinha 1,3.
- Fontes: Segoe UI (texto), Consolas (código).
- Título da capa 30 pt; título de Etapa 16 pt; rótulos de ficha 7,2 pt em maiúsculas.
- Definição de termo no texto: itálico 7,8 pt em verde-azulado, entre parênteses, logo após a primeira ocorrência.

## Paleta
- Fundo escuro de cabeçalho de ficha `#0F172A`; texto `#0F172A`; secundário `#475569`.
- Verde-azulado de destaque `#0B534C`; selo do nó `#99F6E4`; caixa de aviso `#EAF4F2`.
- Linhas `#E2E8F0`; fundo de rótulo `#F8FAFC`; atenção em âmbar `#FFF7E6` e `#7A4E00`.
- Linha "Em uma frase" com fundo `#EAF4F2`; linha "Aprofundando" com fundo `#F1F5F9`.

## Estrutura
1. Capa: eyebrow, título, subtítulo, 6 cartões de KPI, aviso de status, nota de como o texto foi escrito, fonte com SHA-256.
2. Seção 01: como ler, regras globais, invariantes.
3. Mapa do processo: SVG numa página, nós por camadas de dependência, paradas humanas em verde-água, grupos de agentes em branco, scripts em cinza, laço anotado.
4. Clusters: tabela com o que cada equipe faz, o líder e cada especialista explicado.
5. Contratos: o que cada um é, campos obrigatórios e produtores.
6. Uma seção por Etapa, com as fichas dos nós (sem corte entre páginas).
7. Leitura para a decisão e limite do dossiê.
8. Glossário: termo, frase curta e explicação com analogia.
9. Página 2 em diante: cabeçalho "LEGO LOOP · DOSSIÊ DE PROCESSO" e rodapé com SHA-256 e "Página N de M".

## Ficha de cada nó (11 campos fixos, mais Exemplo, Aprofundando e Atenção quando houver)
Em uma frase, O que recebe, Gatilho, Como processa, Dependências, Motor, Regras e validações, Linters, Gate da Etapa, O que entrega, No processo atual.
O campo Motor tem quatro linhas: Quem executa, O que faz, Onde vive, Como entrega.

## Lições
- Fonte 9,5 pt com uma ficha por página deu 26 páginas com espaço vazio. Com 8,5 pt e paddings de 3 px ficou em 16.
- O rótulo "Regras e validações" quebra linha na coluna estreita. Contar rótulos por regex que tolera espaço.
- A saída do `read_file` corta arquivo grande. Ler a DAG por script.
- O DAG v5 tem `clusters` como mapa e nós sem `type` nem `context_out`. O gerador falhava em `for c in d['clusters']` (`'str' object has no attribute 'get'`). O adaptador `scripts/dag_v5.py` converte o v5 para a lista de clusters e para os nós antigos antes de qualquer leitura.
- O padrão de região do glossador casou `<line>` do SVG como `<li>` e injetou definições no diagrama. Usar `<li` seguido de espaço ou `>`.
- SVG com altura maior que a página é cortado pelo Chrome. Fixar `height` em mm no SVG.
- O rodapé carimbado traz "SHA-256"; o verificador o remove antes de checar definições.
- O modelo pode escrever campo de prosa como lista em vez de texto. O gerador aceita os dois.
