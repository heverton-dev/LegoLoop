# 1. Visão geral do macro processo

Uma campanha visual passa por quatro peças em ordem.

A primeira peça, `legoloop-conexao-artes`, cria as artes da campanha.

A segunda peça, `legoloop-layers-extract`, extrai cada camada do PSD para PNG e grava o `manifest.json`.

A terceira peça, `legoloop-layers-to-landing`, é o assunto deste livro. Ela recebe as camadas e entrega a aplicação.

A quarta peça, `legoloop-studio-deploy`, publica o pacote no Launcher empresarial ou pessoal.

Cada peça só começa quando a anterior entrega o artefato prometido. O contrato de cada passagem fica no DAG de cada Processo.
