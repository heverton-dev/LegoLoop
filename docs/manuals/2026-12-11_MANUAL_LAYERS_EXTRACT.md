# Manual Operacional — `legoloop-layers-extract` (v1.1.0)

## 1. Visão Geral
O processo `legoloop-layers-extract` extrai todas as camadas e grupos de arquivos PSD (único ou em lote) para PNGs com transparência. Ele entrega também um preview completo e um `manifest.json` com hierarquia, coordenadas, opacidade, modo de mistura e textos.

Ele é a segunda peça do macro processo de campanhas: `legoloop-conexao-artes` cria as artes, este processo extrai as camadas, `legoloop-layers-to-landing` constrói a aplicação e `legoloop-studio-deploy` publica.

## 2. Pré-requisitos
- Um arquivo `.psd` ou uma pasta com arquivos `.psd`.
- Uma pasta de destino com permissão de escrita.
- `uv` instalado. Ele traz `psd-tools`, `aggdraw`, `pillow` e `numpy` sob demanda.

## 3. Nós do Grafo (DAG em `processos/legoloop-layers-extract/`)
| Nó | Tipo | Descrição | Gate |
| :--- | :--- | :--- | :--- |
| `n01_e01_deps` | `script` | Verifica as quatro dependências do motor | `out/01_deps.json` com `exit_code` 0 |
| `n02_e02_extrair` | `script` | Extrai camadas, grupos, preview e `manifest.json` | `out/02_extracao.json` com `exit_code` 0 |
| `n03_e03_validar` | `script` | Confere `errors`, `non_empty_pngs` e `_preview_completo.png` | `out/03_validacao.json` com `exit_code` 0 |

## 4. Execução
```bash
legoloop validate "$DAG_DO_PROCESSO"
uv run --with psd-tools --with aggdraw --with pillow --with numpy python -I skills/legoloop-layers-extract/scripts/extract_psd.py --input <psd_ou_pasta> --output <destino> --saida out/02_extracao.json
uv run python -I skills/legoloop-layers-extract/scripts/validate_extract.py <destino> --saida out/03_validacao.json
```

A variável `$DAG_DO_PROCESSO` aponta para o DAG canônico em `processos/legoloop-layers-extract/`.

## 5. Guardrails
- Nunca chame `layer.composite()` sem `layer_filter` e `force=True`.
- Nunca rode o motor sem `aggdraw`.
- Nunca altere o PSD de origem.
- Nunca declare concluído sem `errors` igual a zero e `non_empty_pngs` maior que zero.
- `--clean` em pasta populada exige aprovação humana.

## 6. Limites conhecidos
- O motor não lê PSB nem arquivos protegidos por senha.
- Camadas de ajuste e efeitos de camada seguem a renderização do `psd-tools`. Confira o preview a olho nu.
- O validador confere contagens e arquivos. Ele não julga a fidelidade visual.
