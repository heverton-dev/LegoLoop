# Manual Operacional — `legoloop-dossie-pdf` (v1.0.0)

## 1. Visão Geral
O processo `legoloop-dossie-pdf` gera um PDF em prosa que explica um processo LegoLoop nó a nó, da invocação à finalização. Cada nó ganha a mesma ficha: o que recebe, gatilho, como processa, dependências, motor, regras, linters, gate, entrega e estado atual. Nasceu do dossiê da DAG v3 da Conexão (16 páginas, 23 nós).

## 2. Pré-requisitos
- Python 3.12 ou superior com PyMuPDF (`fitz`).
- Google Chrome ou Chromium com modo headless.
- Uma DAG em JSON como fonte única.

## 3. Nós do Grafo (`processos/legoloop-dossie-pdf/pipeline.dag.json`)
| Nó | Tipo | Descrição | Gate |
| :--- | :--- | :--- | :--- |
| `n01_prosa` | `skill` | O agente lê a DAG e escreve o `prosa.json` em linguagem humana | `prosa.json` existe |
| `n02_gerar_pdf` | `script` | `gerar_dossie.py` monta o HTML, imprime no Chrome e carimba cabeçalho e rodapé | PDF existe |
| `n03_aprovacao` | `stop_gate` | O humano abre o PDF e aprova | Confirmação explícita |

## 4. Execução
```bash
python -I skills/legoloop-dossie-pdf/scripts/gerar_dossie.py --dag DAG.json --prosa prosa.json --saida AAAA-MM-DD_DOSSIE_slug.pdf
python -I skills/legoloop-dossie-pdf/scripts/verificar_dossie.py AAAA-MM-DD_DOSSIE_slug.pdf DAG.json
```
O exemplo completo de prosa está em `skills/legoloop-dossie-pdf/modelos/prosa.exemplo-dag-v3.json`.

## 4.1 Novidades da versão 1.1
- Todo termo técnico é explicado na primeira vez que aparece e reaparece no glossário final (`modelos/glossario_base.json` mais o campo `glossario` do `prosa.json`).
- Cada ficha tem duas camadas: "Em uma frase" para leigos e "Aprofundando" para especialistas.
- O campo Motor diz quem executa, o que faz, onde vive e como entrega.
- Cada nó pode ter um exemplo ilustrativo de entrada e saída.
- O PDF ganha um mapa visual da DAG, uma seção de clusters com cada especialista explicado e a descrição de cada contrato.
- `gerar_dossie.py` roda `verificar_dossie.py` no fim e falha se houver termo sem definição.

## 5. Regras
- Nunca inventar linter, gate ou motor que a DAG não declare.
- Nunca afirmar aparência sem captura de tela.
- Nome de saída sempre datado. Nunca sobrescrever PDF aprovado.
- A DAG de origem é só leitura.

## 6. Solução de problemas
| Sintoma | Causa | Ação |
| :--- | :--- | :--- |
| `PROSA INCOMPLETA` (exit 2) | Falta `como` em algum nó | Completar o `prosa.json` |
| `CHROME NÃO ENCONTRADO` | Chrome fora dos caminhos padrão | Passar `--chrome` |
| Rótulo com contagem baixa | Quebra de linha na coluna estreita | O verificador já tolera espaço; conferir o texto |
