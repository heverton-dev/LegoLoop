# Prompt para outro agente: gerar o dossiê PDF de todos os Processos sem dossiê

Projeto: `C:\Users\trcnologia\Desktop\LegoLoop`. Responda em PT-BR, em STE-PT (uma frase por linha, até 20 palavras, sem título, tabela ou lista na resposta).

## Missão
Gere o dossiê PDF de cada Processo da lista `docs/canonizacao/2026-12-11_LISTA_SEM_DOSSIE.txt`.
A lista tem 77 Processos e 357 nós. Cada linha traz `slug` e número de nós.
Trabalhe em lotes de até 5 Processos. Comece pelos menores.

## Leia antes de agir
1. `skills/legoloop-dossie-pdf/SKILL.md` inteiro, incluindo as regras negativas.
2. `skills/legoloop-dossie-pdf/modelos/prosa.exemplo-dag-v3.json` (formato exato do `prosa.json`).
3. Um exemplo pronto e aprovado no formato: `docs/dags/2026-12-11_PROSA_layers-extract.json` (3 nós, DAG de scripts).

## Para cada Processo
1. Leia o DAG inteiro. Ele é o único arquivo `*.dag.json` em `processos/<slug>/` (chame de `<dag>`). Leia também a skill do Processo em `skills/<slug>/SKILL.md` e os scripts que os nós chamam. Sem ler, não escreva.
2. Escreva `docs/dags/2026-12-11_PROSA_<slug sem o prefixo legoloop->.json`. Cubra TODOS os nós. Use o id do nó como o DAG v5 traz (`n01_...`).
3. Gere: `uv run --with pymupdf python -I skills/legoloop-dossie-pdf/scripts/gerar_dossie.py --dag <dag> --prosa <prosa> --saida docs/dossies/2026-12-11_DOSSIE_<slug sem prefixo>.pdf`. O PDF fica em `docs/dossies/` e o HTML e o PDF bruto em `docs/dossies/dados/`.
4. O verificador roda no fim. Exit diferente de 0: corrija a prosa (em geral, termo sem definição entra em `glossario`) e gere de novo.
5. Anote o resultado: slug, páginas, nós, exit do verificador.

## Regras invioláveis
- NUNCA invente linter, gate, motor ou contrato que o DAG não declare. Escreva "nenhum declarado".
- NUNCA apresente exemplo como dado real. O campo `exemplo` é sempre ilustrativo.
- NUNCA edite, mova ou apague o DAG, a skill ou os scripts. São só leitura.
- NUNCA sobrescreva um PDF já existente. Se existir em `docs/dossies/`, gere nome novo com a data do dia.
- NUNCA faça commit nem push.
- NUNCA use subagentes.
- Todo comando de shell leva `timeout Ns` e `< /dev/null`. Um comando pequeno por vez. Sem heredoc de interpretador. Edite arquivos só com a ferramenta de edição.
- O texto não pode ter termos proibidos pelo `taxlinter` (ele lista cada um e o termo canônico). Rode `go run ./tools/taxlinter <arquivo>` na prosa de cada Processo.
- Não diga "não verificado" nem "pendência". Verifique ou corrija na mesma hora.

## Entrega
Ao fim de cada lote, escreva a tabela de resultado em `docs/canonizacao/2026-12-11_RELATORIO_DOSSIES_EM_LOTE.md` (slug, páginas, nós, verificador).
Depois do último lote, informe o total gerado e a lista dos que falharam, com o motivo.
O humano aprova cada PDF (Stop-Gate do `legoloop-dossie-pdf`). Não declare aprovado.
