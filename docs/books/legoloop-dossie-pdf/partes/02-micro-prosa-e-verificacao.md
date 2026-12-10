# Parte 2 — Prosa e verificação

## O prosa.json
O script monta o que a DAG já diz. O agente escreve só o resto, por nó: `como` (obrigatório), `gate`, `atual`, `atencao`, `regras` e `linters`. As fases precisam cobrir todos os nós, senão o script recusa a prosa (exit 2).

## Gerar
```bash
python -I skills/legoloop-dossie-pdf/scripts/gerar_dossie.py --dag DAG.json --prosa prosa.json --saida AAAA-MM-DD_DOSSIE_slug.pdf
```

## Verificar
```bash
python -I skills/legoloop-dossie-pdf/scripts/verificar_dossie.py AAAA-MM-DD_DOSSIE_slug.pdf DAG.json
```
O verificador confere nós, rótulos, caracteres inválidos, cabeçalho, rodapé e fichas cortadas. Ele lê texto e geometria; não substitui olhar o PDF.

## Limites
O dossiê descreve o arquivo da DAG. Ele não prova que um executor roda o grafo.
