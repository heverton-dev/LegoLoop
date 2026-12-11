# Nós e Validação

## `n01_e01_deps`
O script `check_deps.py` tenta importar `psd_tools`, `aggdraw`, `PIL` e `numpy`. Ele grava `out/01_deps.json` com `exit_code` e a lista de pacotes ausentes. Sem `aggdraw`, as formas vetoriais falham. Por isso o gate barra o Processo aqui.

## `n02_e02_extrair`
O script `extract_psd.py` percorre a árvore de camadas. Cada camada vira um PNG. Cada grupo vira uma pasta mais um composto `__group.png`. A composição usa `layer_filter` aberto e `force=True`, porque grupos ocultos gerariam PNG transparente. O modo lote usa processos paralelos, um por PSD. A opção `--saida` grava `out/02_extracao.json` com o `exit_code`.

## `n03_e03_validar`
O script `validate_extract.py` lê cada `manifest.json`. Ele reprova se `errors` for diferente de zero, se `non_empty_pngs` for zero ou se faltar `_preview_completo.png`. O resultado vai para `out/03_validacao.json`.

## Limites
O validador confere contagens e arquivos. A fidelidade visual do preview continua com a inspeção humana.
