# Visão Geral do Macro Processo

O macro processo de campanhas tem quatro peças em sequência.

A peça 1, `legoloop-conexao-artes`, cria as artes e entrega o PSD.

A peça 2, `legoloop-layers-extract`, extrai as camadas do PSD. É o assunto deste livro.

A peça 3, `legoloop-layers-to-landing`, constrói a aplicação a partir do `manifest.json`.

A peça 4, `legoloop-studio-deploy` ou `legoloop-kraften-deploy`, publica no Launcher.

O contrato entre as peças é o `manifest.json` com `errors` igual a zero. Sem ele, a peça 3 não começa.

O contrato de cada passagem fica no DAG de cada Processo.
